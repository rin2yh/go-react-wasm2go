package p315

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p314"
	"unsafe"
)

func Fn47(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, t, u, f, d, v, g, w, x, c int32
	var e, h, y, z, A, B, i, C, D, E, j, F, G, H, I, J int64
	var k, l, n, o, K, L float64
	p = m.G0
	b = p - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+128)) < 131073 {
		goto d
	}
	Fn8678(m, b+128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(h+-1) {
		goto f
	}
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto e
	}
a:
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Fn9120(m, b+112, 2)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = f + base.I32_trunc_sat_f64_u(L)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = K
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(v)
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[1])))
	if g != 0 {
		goto g
	}
	w = Fn10115(m, 587296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(w)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn9394(m, b+80, b+16, 2343912, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = b + 112
c:
	I = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2176
	return
b:
	return
e:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn10157(m, l0, b+48, 96784, 4513992)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(i+-1) {
		goto h
	}
	n = *(*float64)(unsafe.Add(a, uint32(l0)))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto a
	}
	c = l1
	goto c
f:
	if h == 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	s = Fn10003(m, b+64)
	a = m.M
	if s == 0 {
		goto a
	}
	goto e
h:
	if i == 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	u = Fn10003(m, b+32)
	a = m.M
	if u != 0 {
		c = l1
		goto c
	}
	goto a
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(g)
	c = b + 112
	goto c
}
func Fn247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, g, u, v, h, w, c, i, x, d, e, j, y int32
	var f, k, z int32
	var l, n, A, B, C, D, E, o, F, G, H, I, J, K, L, N int64
	var O, P int64
	var p, q, Q, R float64
	r = m.G0
	b = r - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(s-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(n+-1) {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		c = g
		goto d
	}
	f = g
a:
	k = f + l1
	I = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	R = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = R
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2192
	return
c:
	return
d:
	i = c + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	Q = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = Q
	x = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	d = Fn10049(m, x, 72)
	a = m.M
	e = c + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 16
	j = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn10109(m, d, j, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(d)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	Fn9309(m, b+96, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	f = c
	goto a
e:
	if n == 0 {
		u = *(*int32)(unsafe.Add(a, _consts[0]))
		f = u
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	v = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	w = Fn10003(m, b+80)
	a = m.M
	if w == v {
		f = h
		goto a
	}
	c = h
	goto d
f:
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto g
}
func Fn453(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, h, c, d, t, e, f, u, i, j, k, v, w int32
	var x, y, l int32
	var n, z, o, A, B, C, g, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, p, R float64
	q = m.G0
	b = q - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if z == 7 {
		goto d
	}
	d = h
e:
	if d == 0 {
		e = h
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[6])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = f & 65535
	k = j << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	P = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = P
g:
	g = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	if base.I32_wrap_i64(o) == 4 {
		goto h
	}
	if g&4294967295 != 4 {
		goto i
	}
h:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn9070(m, l0, 1, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
j:
	m.G0 = b + 2176
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(N)
	goto e
c:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn9162(m, b+96, b+64, 262312, 2989032)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
i:
	if o == 1 {
		p = O
		goto k
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	Fn9067(m, b+96, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+96))
	p = Q
k:
	if g == 1 {
		l = b + 112
		goto l
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	Fn9067(m, b+80, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = b + 80
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	R = *(*float64)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(p, R)
	goto j
}
func Fn604(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, d, e, c, o, f, p, q, r, s, t, u, v int32
	var w, x int32
	var y, z, g, A, B, C, h, i, D, E, F, G, H, I, J, K int64
	var j int64
	var L float64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	d = 2
	Fn9120(m, b+160, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = e + base.I32_trunc_sat_f64_u(L)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if f != 0 {
		goto c
	}
	p = Fn10115(m, 112104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(p)
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn9394(m, b+144, b+96, 2100408, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn9304(m, b+144, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = Fn10113(m, t+333, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(u)
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
e:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9166(m, b+176, b+16, 6328, b, 2692248, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2240
	return
}
func Fn629(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, i, j, k, l, n, o, p, q, r, s int32
	var c, d, e, t, u, v, w, x, y, z, A, B, C, D, E, F int64
	var G, H, I, J, K int64
	var L float64
	f = m.G0
	a = f - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(g-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	d = 4676504427908038656
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	Fn9888(m, a+208, a+128, a+112)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+216))
	if j != 72 {
		goto d
	}
	k = 0
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	L = *(*float64)(unsafe.Add(b, uint32(a)+208))
	n = *(*int32)(unsafe.Add(b, uint32(l+base.I32_trunc_sat_f64_u(L))+12))
	if n == k {
		goto e
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	Fn10157(m, a+176, a+48, 212544, 4448760)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = A
	Fn9881(m, a+192, a+32, a+16)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	D = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(l0))) = E
f:
	m.G0 = a + 2272
	return
a:
	return
d:
	F = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	Fn10157(m, a+160, a+96, 212544, 6251640)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = K
	Fn9881(m, l0, a+80, a+64)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
e:
	B = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	Fn8734(m, a+192, a)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn748(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, u, v, g, c, d, w, e, f, x, h, i, j int32
	var y, z int32
	var A, B, C, D, k, E, F, G, H, I, J, l, n, K, L, o int64
	var p, q, N, O float64
	r = m.G0
	b = r - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(s-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn9906(m, b+112, b+80, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if 1 < uint64(k+-1) {
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+112))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto c
	}
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
h:
	m.G0 = b + 2192
	return
a:
	return
c:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if G == 7 {
		goto i
	}
	d = g
j:
	if d == 0 {
		e = g
		goto k
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = w
k:
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[9])))
	if int32(uint32(f)>>16) != e {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + x
	i = f & 65535
	j = i << 3
	H = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	O = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = O
f:
	l = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9881(m, l0, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
g:
	if k == 0 {
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	v = Fn10003(m, b+48)
	a = m.M
	if v == 0 {
		goto d
	}
	goto c
i:
	d = base.I32_trunc_sat_f64_u(N)
	goto j
e:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	Fn9162(m, b+96, b+32, 307888, 3538104)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn833(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s int32
	var c, t, u, f, v, w, x, y, z, A, B, C, D, g, h, d int64
	var e int64
	var i, j, k float64
	l = m.G0
	a = l - 2256
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(n-(a+208)) < 131073 {
		goto c
	}
	Fn8678(m, a+208)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	Fn10157(m, a+192, a+48, 128088, 6176400)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if 1 < uint64(f+-1) {
		goto e
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+192))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) != 1 {
		goto b
	}
f:
	k = float64(246696)
g:
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	Fn10157(m, a+176, a+16, 111688, 6176472)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if z&4294967167 != 67 {
		goto h
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = B
d:
	g = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+80)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	Fn10143(m, l0, 5, a+64)
	b = m.M
	m.G0 = a + 2256
	return
a:
	return
b:
	k = float64(111648)
	goto g
e:
	if f == 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = w
	q = Fn10003(m, a+32)
	b = m.M
	if q != 0 {
		goto f
	}
	goto b
h:
	C = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	Fn9072(m, a+144, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, d, e, u, f, v, w int32
	var g, x, y, z, A, h, B, C, i, c, D, E, F, G, H, I int64
	var J, K, L, j int64
	var k, l, N float64
	n = m.G0
	b = n - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+176)) < 131073 {
		goto c
	}
	Fn8678(m, b+176)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if q != 9 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	Fn8799(m, b+160, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	h = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(h+-1) {
		goto f
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+160))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto b
	}
g:
	d = 16
	e = 8
h:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	f = u + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f+d))))
	N = *(*float64)(unsafe.Add(a, uint32(f+e)))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = N
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn9933(m, b+128, b+64, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto i
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
j:
	m.G0 = b + 2224
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn10157(m, b+160, b+112, 46288, 2723640)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
b:
	d = 32
	e = 24
	goto h
f:
	if h == 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	t = Fn10003(m, b+80)
	a = m.M
	if t != 0 {
		goto g
	}
	goto b
i:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto j
}
func Fn1047(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, g, d, e, t, c, h, u, v, w, x, y int32
	var z, A, B int32
	var f, i, C, D, E, F, G, j, H, I, J, K, L, N, O, P int64
	var k, l, Q, R int64
	var S, T, n, o float64
	p = m.G0
	b = p - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	g = s + l1
	S = *(*float64)(unsafe.Add(a, uint32(g)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = S
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	d = b + 160
	e = b + 120
	t = m.G0
	c = t - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h == 6 {
		goto e
	}
	if h != 33 {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	Fn8721(m, c+32, c+16)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	Fn8779(m, d, c)
	a = m.M
d:
	m.G0 = c + 48
	j = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(j+-1) {
		goto g
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+160))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto b
	}
h:
	Fn9120(m, b+192, 2)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn10157(m, b+176, b+88, 376, 3329880)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9306(m, b+144, b+72, b+56)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 4607182418800017408
	k = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	Fn9895(m, l0, b+40, b+24, b+8, 1, b+136)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*float64)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(T))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(int32(uint32(w)>>4) & 1)
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto d
b:
	Fn10017(m, 42, 243456)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if j == 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	x = Fn10003(m, b+104)
	a = m.M
	if x != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn1048(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, g, d, e, t, c, h, u, v, w, x, y int32
	var z, A, B int32
	var f, i, C, D, E, F, G, j, H, I, J, K, L, N, O, P int64
	var k, l, Q, R int64
	var S, T, n, o float64
	p = m.G0
	b = p - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	g = s + l1
	S = *(*float64)(unsafe.Add(a, uint32(g)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = S
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	d = b + 160
	e = b + 120
	t = m.G0
	c = t - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h == 6 {
		goto e
	}
	if h != 33 {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	Fn8721(m, c+32, c+16)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	Fn8779(m, d, c)
	a = m.M
d:
	m.G0 = c + 48
	j = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(j+-1) {
		goto g
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+160))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto b
	}
h:
	Fn9120(m, b+192, 2)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn10157(m, b+176, b+88, 376, 3302880)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9306(m, b+144, b+72, b+56)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 4611686018427387904
	k = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	Fn9895(m, l0, b+40, b+24, b+8, 1, b+136)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*float64)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(T))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(int32(uint32(w)>>4) & 1)
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto d
b:
	Fn10017(m, 42, 243456)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if j == 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	x = Fn10003(m, b+104)
	a = m.M
	if x != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn1078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, f, e, c, r, g, s, t, h, d, u, i, v int32
	var w int32
	var j, x, y, k, z, A, B, C, D, l, E, F, G int64
	var H, I, n, J, K float64
	o = m.G0
	b = o - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	H = *(*float64)(unsafe.Add(a, uint32(l3)))
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = 3
	Fn9120(m, b+112, f)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*float64)(unsafe.Add(a, uint32(b)+112))
	c = e + base.I32_trunc_sat_f64_u(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(y)
	r = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695650911077269504
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = I
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	if g != 0 {
		goto c
	}
	s = Fn10115(m, 864640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	Fn9394(m, b+80, b+48, 2571864, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	J = *(*float64)(unsafe.Add(a, uint32(l4)))
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	h = 3
	Fn9120(m, l0, h)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = e + base.I32_trunc_sat_f64_u(K)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(D)
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4695665067289477120
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = n
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = J
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	if i != 0 {
		goto e
	}
	v = Fn10115(m, 864680)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(v)
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9394(m, b+80, b+16, 2571936, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = b + 2176
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(i)
	goto f
}
func Fn1082(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s int32
	var c, t, u, f, v, w, x, y, z, A, B, C, D, g, h, d int64
	var e int64
	var i, j, k float64
	l = m.G0
	a = l - 2256
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(n-(a+208)) < 131073 {
		goto c
	}
	Fn8678(m, a+208)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	Fn10157(m, a+192, a+48, 128088, 5326728)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if 1 < uint64(f+-1) {
		goto e
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+192))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) != 1 {
		goto b
	}
f:
	k = float64(246664)
g:
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	Fn10157(m, a+176, a+16, 111688, 5326800)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if z&4294967167 != 67 {
		goto h
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = B
d:
	g = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+80)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	Fn10143(m, l0, 5, a+64)
	b = m.M
	m.G0 = a + 2256
	return
a:
	return
b:
	k = float64(0)
	goto g
e:
	if f == 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = w
	q = Fn10003(m, a+32)
	b = m.M
	if q != 0 {
		goto f
	}
	goto b
h:
	C = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	Fn9072(m, a+144, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var l, a, n, o, e, c, p, q, r, s, t, u, v, w int32
	var d, f, g, x, y, z, A, B, h, i, j, C, D, E, F, G int64
	var H, I, k int64
	l = m.G0
	a = l - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(n-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	e = 0
	c = *(*int32)(unsafe.Add(b, _consts[8]))
	p = Fn10113(m, c+4188, e)
	b = m.M
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = base.F64_convert_i32_u(p)
	q = Fn10113(m, c+4189, e)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	f = 4692110346196877312
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	x = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = z
	Fn9183(m, a+144, a+112, a+96, a+80, -108267978)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = B
	s = Fn10113(m, c+4190, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = base.F64_convert_i32_u(s)
	h = 6
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	i = 4692031043920723968
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = h
	C = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = E
	Fn9183(m, a+144, a+64, a+48, a+32, -121258034)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if u != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	F = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = I
	Fn9166(m, a+192, a+16, 96504, a, 4347168, 1)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(l0))) = k
	m.G0 = a + 2272
	return
}
func Fn1238(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, h, c, d, t, e, g, u, i, j, k, v, w int32
	var x, y, z, l int32
	var f, A, B, C, D, n, o, E, F, p, G, H, I, J, K int64
	var L, N, O float64
	q = m.G0
	b = q - 2192
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if A == 7 {
		goto d
	}
	d = h
e:
	if d == 0 {
		e = h
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[13])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = g & 65535
	k = j << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = B
	N = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = N
g:
	n = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	Fn10157(m, b+96, b+48, 263112, 3370632)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	Fn10157(m, b+80, b+32, 263128, 3370704)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 4607182418800017408
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = p
	G = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if G != p {
		goto h
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+80))
	l = base.F64_ge(O, float64(1))
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	m.G0 = b + 2192
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(L)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	Fn9162(m, b+2176, b+64, 245536, 3370560)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	H = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	y = Fn10149(m, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = base.B2i32(uint32(y) < 2)
	goto i
}
func Fn1349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p int32
	var c, q, r, s, t, d, u, v, w, x, y, z, A, B, C, D int64
	var E, F, G, H, I, J, K, L int64
	var e, f float64
	g = m.G0
	b = g - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+176)) < 131073 {
		goto d
	}
	Fn8678(m, b+176)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Fn9878(m, b+160, b+128, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(d+-1) {
		goto f
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+160))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) != 1 {
		goto b
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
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
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2224
	return
a:
	return
b:
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	l = Fn10129(m, b+80, 489032, 7)
	a = m.M
	if l == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn10157(m, b+144, b+64, 489000, 4372296)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto h
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto c
f:
	if d == 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	k = Fn10003(m, b+96)
	a = m.M
	if k != 0 {
		goto e
	}
	goto b
h:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto c
g:
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto c
}
func Fn1829(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, e, f, o, g, c, p, h, q, r, s, t int32
	var i, u, v, w, x, j, y, z, A, B, C, d, D, E, F, G int64
	var H, I int64
	var J, K, L float64
	k = m.G0
	b = k - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	J = *(*float64)(unsafe.Add(a, uint32(f)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = J
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	Fn10157(m, b+192, b+112, 111736, 5153640)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+192))
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	g = 2
	Fn9120(m, b+192, g)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+192))
	c = e + base.I32_trunc_sat_f64_u(L)
	p = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4691091098917928960
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	if h != 0 {
		goto c
	}
	q = Fn10115(m, 677928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(q)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn9394(m, b+144, b+96, 2434416, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10157(m, b+176, b+64, 244576, 5153712)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto d
}
func Fn1940(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, u, c, d, e, j, f, v, g, i, w, k, l int32
	var n, x, y, z, A int32
	var h, o, p, B, C, D, E, F, G, q, H, I, J, K, L int64
	var N, O, P, Q float64
	r = m.G0
	b = r - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(s-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, u, 2)
	a = m.M
	e = c + d
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = N
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = O
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	j = 0
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if B == 7 {
		goto g
	}
	f = j
h:
	if f == 0 {
		g = j
		goto i
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = v
i:
	if g == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[15])))
	if int32(uint32(i)>>16) != g {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	k = c + w
	l = i & 65535
	n = l << 3
	C = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Q = *(*float64)(unsafe.Add(a, uint32(k+n+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = Q
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = Fn10113(m, y+2281, d)
	a = m.M
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	H = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(z)
	I = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	L = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
g:
	f = base.I32_trunc_sat_f64_u(P)
	goto h
c:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn9162(m, b+64, b+48, 307448, 3524856)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t int32
	var d, e, u, v, w, x, y, z, A, B, C, D, f, c, g, h int64
	var E, F, G, H, i int64
	var j, k float64
	l = m.G0
	b = l - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(e+-1) {
		goto d
	}
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2304
	return
a:
	return
b:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	Fn10155(m, b+240, b+128, 487344, 4347960, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9870(m, b+224, b+112, b+96, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	h = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	E = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	Fn9118(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn10015(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if e == 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	p = Fn10003(m, b+144)
	a = m.M
	if p != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn2011(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, l, n, o, p, q int32
	var c, e, d, r, s, f, t, u, v, w, x, y, z, A, B, C int64
	var D, E, F, G int64
	var g, h float64
	i = m.G0
	a = i - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(j-(a+240)) < 131073 {
		goto c
	}
	Fn8678(m, a+240)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	e = 4691255888223141888
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	Fn9329(m, a+224, a+144, a+128)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn8778(m, a+160, a+112)
	b = m.M
	f = *(*int64)(unsafe.Add(b, uint32(a)+168))
	if 1 < uint64(f+-1) {
		goto e
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+160))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) == 1 {
		goto b
	}
d:
	D = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	G = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = G
	Fn8800(m, l0, a+16, a)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	m.G0 = a + 2288
	return
a:
	return
b:
	v = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = w
	Fn10157(m, a+208, a+80, 97168, 3753888)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	Fn9870(m, l0, a+64, a+48, a+32)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
e:
	if f == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = u
	n = Fn10003(m, a+96)
	b = m.M
	if n == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn2103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, c, q, r, s int32
	var t, u, v, w float64
	var d, g, h, x, y, z, A, e, B, C, i, f, j, D, E, F int64
	var G, H, I, k int64
	l = m.G0
	b = l - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	c = p + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = t
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	u = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = u
	x = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	A = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn9876(m, b+272, b+160, b+144, b+128, b+112)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	Fn9881(m, b+192, b+96, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = v
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	w = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	D = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn9933(m, b+192, b+64, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2336
		return
	}
a:
	return
}
func Fn2128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, c, i, d, t, e, g, u, j, k, l, v int32
	var w, x int32
	var n, y, z, A, B, C, o, p, f, D, E, F, G, H, I, J int64
	var K, L, N int64
	var O, P, Q float64
	q = m.G0
	b = q - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	O = *(*float64)(unsafe.Add(a, uint32(i)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if z == 7 {
		goto d
	}
	d = h
e:
	if d == 0 {
		e = h
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[18])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + u
	k = g & 65535
	l = k << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	Q = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = Q
g:
	o = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn9876(m, b+144, b+80, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto h
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2240
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(P)
	goto e
c:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn9162(m, b+128, b+96, 214592, 4164000)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto i
}
func Fn2163(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, q, r int32
	var c, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H int64
	var d, e, f float64
	g = m.G0
	b = g - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Fn10157(m, b+160, b+112, 97528, 3428592)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	k = Fn10129(m, b+96, 102208, 10)
	a = m.M
	if k == 0 {
		d = float64(0)
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	Fn10157(m, l0, b+80, 368, 3428664)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	n = Fn10129(m, b+64, 80, 11)
	a = m.M
	d = base.F64_convert_i32_s(n)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	e = float64(0)
	if base.F64_gt(d, e)|base.F64_lt(d, e) != 0 {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn10157(m, b+144, b+48, 97528, 3428736)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	p = Fn10129(m, b+32, 102240, 13)
	a = m.M
	if p != 0 {
		goto e
	}
	f = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
d:
	m.G0 = b + 2224
	return
a:
	return
e:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	Fn10157(m, b+128, b+16, 3152, 3428808)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	r = Fn10129(m, b, 80, 11)
	a = m.M
	f = base.F64_convert_i32_s(r)
	goto f
}
func Fn2173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var q, b, r, s, h, c, i, d, t, e, g, u, j, k, l, v int32
	var w, x int32
	var y, z, A, B, C, n, o, f, D, E, F, G, H, I, J, K int64
	var L, N, p int64
	var O, P, Q float64
	q = m.G0
	b = q - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	O = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = O
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if z == 7 {
		goto d
	}
	d = h
e:
	if d == 0 {
		e = h
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[19])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + u
	k = g & 65535
	l = k << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	Q = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = Q
g:
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn9924(m, b+128, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
i:
	m.G0 = b + 2224
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(P)
	goto e
c:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn9162(m, b+128, b+96, 214592, 4165296)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn2378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, h, c, d, p, e, g, q, i, j, k, r, s int32
	var t, u int32
	var f, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int64
	var K, L, N, O, P int64
	var Q, R float64
	l = m.G0
	b = l - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if v == 7 {
		goto d
	}
	d = h
e:
	if d == 0 {
		e = h
		goto f
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = p
f:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[20])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + q
	j = g & 65535
	k = j << 3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	R = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = R
g:
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	Fn9918(m, b+144, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	Fn9870(m, b+128, b+64, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2224
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(Q)
	goto e
c:
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	Fn9162(m, b+112, b+96, 468728, 4222896)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto i
}
func Fn2422(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, e, c, u, v, w, x, y, f, z int32
	var g, h, A, i, B, C, j, k, D, E, l, n, d, F, o int64
	var G, p, q, H, I float64
	r = m.G0
	b = r - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(s-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	G = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = G
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn10157(m, b+160, b+80, 265936, 4336440)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(i+-1) {
		goto e
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+160))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + y
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	I = *(*float64)(unsafe.Add(a, uint32(f)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = I
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	Fn9881(m, b+144, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2240
	return
a:
	return
c:
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	H = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = H
	if j == 0 {
		goto g
	}
	k = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	l = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	Fn9166(m, b+128, b+48, 265936, b+32, 4336512, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
e:
	if i == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	v = Fn10003(m, b+64)
	a = m.M
	if v == 0 {
		goto d
	}
	goto c
g:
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
func Fn2539(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, c, l, n, o, p, q, r int32
	var s, t, u float64
	var d, v, e, w, f, x, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L, g int64
	h = m.G0
	a = h - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(i-(a+304)) < 131073 {
		goto b
	}
	Fn8678(m, a+304)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	c = k + l1
	s = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = s
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	v = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = v
	Fn10157(m, a+272, a+144, 112280, 2759784)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = t
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	w = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = w
	Fn10157(m, a+240, a+128, 112280, 2759856)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = u
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	x = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = x
	Fn10157(m, a+208, a+112, 177664, 2759928)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = B
	Fn9878(m, a+192, a+96, a+80)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = F
	Fn9878(m, a+176, a+64, a+48)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	J = *(*int64)(unsafe.Add(b, uint32(l2)))
	K = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	Fn9873(m, a+160, a+32, a+16, a)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		g = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(b, uint32(l0))) = g
		m.G0 = a + 2352
		return
	}
a:
	return
}
func Fn2596(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, c, u, i, v, d, w, e, h, x, j, k int32
	var l, y, z, A int32
	var f, n, B, C, D, E, F, o, p, g, G, H, I, J int64
	var K, L, N float64
	q = m.G0
	b = q - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	i = c + u
	K = *(*float64)(unsafe.Add(a, uint32(i)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = K
	n = int64(*(*uint8)(unsafe.Add(a, uint32(i)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	Fn10157(m, b+160, b+80, 6328, 4172352)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C == 7 {
		goto e
	}
	d = 0
f:
	if d == 0 {
		e = t
		goto g
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = w
g:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[21])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + x
	k = h & 65535
	l = k << 3
	D = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	N = *(*float64)(unsafe.Add(a, uint32(j+l+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = N
d:
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	Fn9870(m, b+128, b+48, b+32, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn10157(m, l0, b, 125304, 4172496)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = b + 2240
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(L)
	goto f
c:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	Fn9162(m, b+112, b+64, 214592, 4172424)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2689(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, d, e, c, o, f, p, q, r, s, t, u, v int32
	var w, x int32
	var y, z, g, A, B, C, h, i, D, E, F, G, H, I, J, K int64
	var j int64
	var L float64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	d = 2
	Fn9120(m, b+160, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = e + base.I32_trunc_sat_f64_u(L)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	if f != 0 {
		goto c
	}
	p = Fn10115(m, 215384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(p)
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn9394(m, b+144, b+96, 2192424, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn9304(m, b+144, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = Fn10113(m, t+1182, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(u)
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
e:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9166(m, b+176, b+16, 6328, b, 2940216, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2240
	return
}
func Fn2769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, v, d, c, w, x, g, h, y, e, f, z int32
	var A, B int32
	var C, D, E, F, G, i, j float64
	var k, l, n, H, I, o, J, K, p, q, L, N int64
	r = m.G0
	b = r - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(s-(b+64)) < 131073 {
		goto d
	}
	Fn8678(m, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, u, 4)
	a = m.M
	c = v + d
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = C
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	D = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = D
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if n == 0 {
		goto e
	}
	if n != 7 {
		goto h
	}
	E = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(E) == 0 {
		goto e
	}
h:
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn10157(m, b+48, b+32, 513416, 4403040)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+48))
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = F
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	Fn10157(m, b+48, b+16, 482192, 4403112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+48))
	p = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = G
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(q+-1) {
		goto k
	}
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto b
	}
	e = 4457
	f = 0
c:
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	A = Fn10113(m, z+e, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(A)
	m.G0 = b + 2112
	return
a:
	return
e:
	Fn10017(m, 42, 96968)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = 4458
	f = d
	goto c
k:
	g = 0
	h = 4457
	if q == 0 {
		e = h
		f = g
		goto c
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	y = Fn10003(m, b)
	a = m.M
	if y == 0 {
		e = h
		f = g
		goto c
	}
	goto b
	goto b
}
func Fn3001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p int32
	var c, q, r, d, e, s, t, u, v, w, x, y, z, A, B, C int64
	var D, E, F, G, H, I, J, f int64
	var K float64
	g = m.G0
	b = g - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	Fn10157(m, b+208, b+112, 368, 4793712)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if d == 0 {
		goto d
	}
	if d != 7 {
		goto c
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(K) != 0 {
		goto c
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
e:
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	l = Fn10129(m, b+80, 469880, 5)
	a = m.M
	if l == 0 {
		goto f
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn10157(m, b+160, b+64, 368, 4793856)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn10157(m, b+144, b+48, 3152, 4793928)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn9901(m, b+128, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2272
	return
a:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+176, b+96, 139696, 4793784)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	goto e
}
func Fn3015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, n, o, d, p, q, r, s int32
	var c, t, u, v, w, e, x, y, z, f, g, A, B, C, D, E int64
	var F, G, H, I, J, h int64
	var K float64
	i = m.G0
	b = i - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	Fn10157(m, b+256, b+144, 97528, 2971320)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	n = Fn10129(m, b+128, 101960, 16)
	a = m.M
	if n != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	d = o + l1
	K = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = K
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	x = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	Fn10157(m, b+224, b+112, 376, 2971392)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn8763(m, b+192, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = 4687674916290428928
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	Fn9218(m, b+208, b+80, b+64, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn9870(m, b+160, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2320
	return
a:
	return
}
func Fn3060(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, d, f, o, p, q, c, r, s, g, t, u int32
	var h, v, w, x, y, z, A, B, C, D, e, i, E, F, G, H int64
	var I int64
	var J, j, K float64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	f = d + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	J = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = J
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	Fn10157(m, b+160, b+80, 183536, 5018784)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn10157(m, b+144, b+64, 111736, 5018856)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn9900(m, b+112, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if e == 0 {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if e != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
e:
	m.G0 = b + 2240
	return
a:
	return
c:
	Fn9120(m, b+128, 2)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = d + base.I32_trunc_sat_f64_u(K)
	r = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4693975942551306240
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(s)
	g = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	if g != 0 {
		goto f
	}
	t = Fn10115(m, 667384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(t)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn9394(m, b+112, b+16, 2423904, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
g:
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto g
}
func Fn3226(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, d, e, c, o, f, p, q, r, s, t, u, v int32
	var w, x int32
	var y, z, g, A, B, C, h, i, D, E, F, G, H, I, J, K int64
	var j int64
	var L float64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	d = 2
	Fn9120(m, b+160, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = e + base.I32_trunc_sat_f64_u(L)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	if f != 0 {
		goto c
	}
	p = Fn10115(m, 470176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(p)
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn9394(m, b+144, b+96, 2288472, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn9304(m, b+144, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = Fn10113(m, t+3877, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(u)
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
e:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9166(m, b+176, b+16, 6328, b, 4248024, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2240
	return
}
func Fn3251(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s int32
	var c, t, u, f, v, w, x, y, z, A, B, C, D, g, h, d int64
	var e int64
	var i, j, k float64
	l = m.G0
	a = l - 2256
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(n-(a+208)) < 131073 {
		goto c
	}
	Fn8678(m, a+208)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	Fn10157(m, a+192, a+48, 128088, 4696872)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if 1 < uint64(f+-1) {
		goto e
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+192))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) != 1 {
		goto b
	}
f:
	k = float64(246696)
g:
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	Fn10157(m, a+176, a+16, 111688, 4696944)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if z&4294967167 != 67 {
		goto h
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = B
d:
	g = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+80)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	Fn10143(m, l0, 5, a+64)
	b = m.M
	m.G0 = a + 2256
	return
a:
	return
b:
	k = float64(111648)
	goto g
e:
	if f == 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = w
	q = Fn10003(m, a+32)
	b = m.M
	if q != 0 {
		goto f
	}
	goto b
h:
	C = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	Fn9072(m, a+144, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3476(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, t, u, f, d, v, g, w, x, c int32
	var e, h, y, z, A, B, i, C, D, E, j, F, G, H, I, J int64
	var k, l, n, o, K, L float64
	p = m.G0
	b = p - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+128)) < 131073 {
		goto d
	}
	Fn8678(m, b+128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(h+-1) {
		goto f
	}
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto e
	}
a:
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Fn9120(m, b+112, 2)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = f + base.I32_trunc_sat_f64_u(L)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = K
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(v)
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	if g != 0 {
		goto g
	}
	w = Fn10115(m, 590064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(w)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn9394(m, b+80, b+16, 2345496, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = b + 112
c:
	I = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2176
	return
b:
	return
e:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn10157(m, l0, b+48, 96784, 4531056)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(i+-1) {
		goto h
	}
	n = *(*float64)(unsafe.Add(a, uint32(l0)))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto a
	}
	c = l1
	goto c
f:
	if h == 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	s = Fn10003(m, b+64)
	a = m.M
	if s == 0 {
		goto a
	}
	goto e
h:
	if i == 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	u = Fn10003(m, b+32)
	a = m.M
	if u != 0 {
		c = l1
		goto c
	}
	goto a
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(g)
	c = b + 112
	goto c
}
func Fn3575(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, g, c, d, w, e, f, x, h, i, j, y, z int32
	var A int32
	var B, C, k, l float64
	var D, E, F, G, n, o, p, q, H, I, r, J, K, L, N, s int64
	t = m.G0
	b = t - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(u-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if D == 7 {
		goto f
	}
	d = g
g:
	if d == 0 {
		e = g
		goto h
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = w
h:
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[26])))
	if int32(uint32(f)>>16) != e {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + x
	i = f & 65535
	j = i << 3
	E = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	C = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = C
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn9870(m, b+96, b+48, b+32, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if 1 < uint64(r+-1) {
		goto j
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+96))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto b
	}
e:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
k:
	m.G0 = b + 2192
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(B)
	goto g
d:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	Fn9162(m, b+112, b+64, 264544, 3334848)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto i
b:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto k
j:
	if r == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	A = Fn10003(m, b)
	a = m.M
	if A == 0 {
		goto e
	}
	goto b
	goto b
}
func Fn3618(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, d, e, c, o, f, p, q, r, s, t, u, v int32
	var w, x int32
	var y, z, g, A, B, C, h, i, D, E, F, G, H, I, J, K int64
	var j int64
	var L float64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	d = 2
	Fn9120(m, b+160, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = e + base.I32_trunc_sat_f64_u(L)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	if f != 0 {
		goto c
	}
	p = Fn10115(m, 212520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(p)
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn9394(m, b+144, b+96, 2190192, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn9304(m, b+144, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = Fn10113(m, t+1158, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(u)
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
e:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9166(m, b+176, b+16, 6328, b, 2930928, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2240
	return
}
func Fn3679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v, w int32
	var k, x, y, z, A, B, C, l, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q int64
	var R, S float64
	n = m.G0
	b = n - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(l3)))
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if x == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[28])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	S = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = S
g:
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = Fn10113(m, t+3435, l1)
	a = m.M
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(u)
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto h
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2208
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(R)
	goto e
c:
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	Fn9162(m, b+128, b+96, 453208, 4034040)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
h:
	P = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto i
}
func Fn3685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, r int32
	var s, e, f, t float64
	var d, g, u, v, w, x, y, h, z, A, i, B, C, D, E, F int64
	var G, H, I, J, K, L int64
	j = m.G0
	b = j - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = s
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	u = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	Fn9876(m, b+192, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(h+-1) {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+192))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) != 1 {
		goto b
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2272
	return
a:
	return
b:
	t = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = t
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn9886(m, b+144, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	goto d
e:
	if h == 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	p = Fn10003(m, b+64)
	a = m.M
	if p != 0 {
		goto d
	}
	goto b
f:
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto g
}
func Fn3760(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, d, e, q, r, f, g, h, s, t, u int32
	var v, w, i float64
	var j, x, y, k, z, A, B, c, l, C, D, E, F, G, H, I int64
	var J, K int64
	n = m.G0
	a = n - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(o-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	e = d + l1
	v = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = v
	j = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	x = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	Fn10157(m, a+256, a+144, 721656, 5813592)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	f = d + r
	y = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	w = *(*float64)(unsafe.Add(b, uint32(f)+4088))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = w
	g = Fn10106(m, 0, 2)
	b = m.M
	h = d + g
	*(*int32)(unsafe.Add(b, uint32(h))) = 1
	*(*int64)(unsafe.Add(b, uint32(h)+16)) = 4607182418800017408
	i = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = i
	k = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	Fn9212(m, a+224, a+128, a+112)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	Fn9894(m, a+224, a+96, a+80, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = K
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = a + 2336
		return
	}
a:
	return
}
func Fn3762(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p, q, r, c int32
	var d, s, t, u, v, w, x, e, y, z, f, A, B, C, D, E int64
	var F, G, H int64
	var I, J, g, K float64
	h = m.G0
	a = h - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(i-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(l0))) = d
	s = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	Fn10157(m, a+208, a+112, 244576, 5148960)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = v
	Fn10157(m, a+192, a+96, 128016, 5149032)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = x
	I = *(*float64)(unsafe.Add(b, uint32(a)+192))
	e = *(*int64)(unsafe.Add(b, uint32(a)+200))
	Fn10157(m, a+176, a+80, 244576, 5149104)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = z
	Fn10157(m, a+160, a+64, 128016, 5149176)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if base.I32_wrap_i64(e) == 4 {
		goto c
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+168))
	if f&4294967295 != 4 {
		goto d
	}
c:
	A = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9070(m, l0, 1, a+16, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	m.G0 = a + 2272
	return
a:
	return
d:
	if e == 1 {
		g = I
		goto f
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = F
	Fn9067(m, a+144, a+48)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(b, uint32(a)+144))
	g = J
f:
	if f == 1 {
		c = a + 160
		goto g
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = H
	Fn9067(m, a+128, a+32)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = a + 128
g:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	K = *(*float64)(unsafe.Add(b, uint32(c)))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_sub(g, K)
	goto e
}
func Fn3830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, c, i, d, t, e, g, u, j, k, l, v int32
	var w, x int32
	var n, y, z, A, B, C, o, p, f, D, E, F, G, H, I, J int64
	var K, L, N int64
	var O, P, Q float64
	q = m.G0
	b = q - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	O = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if z == 7 {
		goto d
	}
	d = h
e:
	if d == 0 {
		e = h
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[30])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + u
	k = g & 65535
	l = k << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	Q = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = Q
g:
	o = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn9876(m, b+144, b+80, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto h
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2240
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(P)
	goto e
c:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn9162(m, b+128, b+96, 214592, 4180992)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto i
}
func Fn3870(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o int32
	var c, e, p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var f, g, d, D, E int64
	var F float64
	h = m.G0
	a = h - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(i-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto e
	}
	F = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(F) == 0 {
		goto c
	}
e:
	p = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	Fn10157(m, a+176, a+32, 300064, 3484176)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if r&4294967167 != 67 {
		goto f
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = t
g:
	w = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if y&4294967167 != 67 {
		goto h
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = A
d:
	f = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = g
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = 4688899085049004032
	D = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = 4688899634804817920
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = 4688900596877492224
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	Fn10143(m, l0, 5, a+48)
	b = m.M
	m.G0 = a + 2240
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = v
	Fn9072(m, a+128, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
h:
	B = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	Fn9072(m, a+128, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3885(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, q, r, e, s, f, d, t, u, v, w, x int32
	var c, y, z, g, h, A, B, C, D, E, F, i, j, G, H, I int64
	var J, k int64
	var l float64
	n = m.G0
	a = n - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(o-(a+240)) < 131073 {
		goto b
	}
	Fn8678(m, a+240)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = z
	Fn3881(m, a+224, a+112)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	s = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	f = e + s
	l = *(*float64)(unsafe.Add(b, uint32(f)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = l
	d = int32(*(*uint8)(unsafe.Add(b, uint32(f)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = base.I64_extend_i32_u(d)
	if d == r {
		goto d
	}
	if d != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(l) != 0 {
		goto c
	}
d:
	Fn10017(m, 42, 97192)
	b = m.M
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
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	h = 4684309586075713536
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	Fn9900(m, a+208, a+96, a+80)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	Fn10157(m, a+192, a+64, 214592, 4288128)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = F
	Fn10157(m, a+176, a+48, 368, 4288200)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	j = 4684135863238524928
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = j
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	G = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = J
	Fn9901(m, a+128, a+32, a+16, a)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(l0))) = k
	m.G0 = a + 2288
	return
}
func Fn3997(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p, q, r, c int32
	var d, s, t, u, v, w, x, e, y, z, f, A, B, C, D, E int64
	var F, G, H int64
	var I, J, g, K float64
	h = m.G0
	a = h - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(i-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(l0))) = d
	s = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	Fn10157(m, a+208, a+112, 244576, 5149680)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = v
	Fn10157(m, a+192, a+96, 128040, 5149752)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = x
	I = *(*float64)(unsafe.Add(b, uint32(a)+192))
	e = *(*int64)(unsafe.Add(b, uint32(a)+200))
	Fn10157(m, a+176, a+80, 244576, 5149824)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = z
	Fn10157(m, a+160, a+64, 128040, 5149896)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if base.I32_wrap_i64(e) == 4 {
		goto c
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+168))
	if f&4294967295 != 4 {
		goto d
	}
c:
	A = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9070(m, l0, 1, a+16, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	m.G0 = a + 2272
	return
a:
	return
d:
	if e == 1 {
		g = I
		goto f
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = F
	Fn9067(m, a+144, a+48)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(b, uint32(a)+144))
	g = J
f:
	if f == 1 {
		c = a + 160
		goto g
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = H
	Fn9067(m, a+128, a+32)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = a + 128
g:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	K = *(*float64)(unsafe.Add(b, uint32(c)))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_sub(g, K)
	goto e
}
func Fn4007(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, d, e, c, o, f, p, q, r, s, t, u, v int32
	var w, x int32
	var y, z, g, A, B, C, h, i, D, E, F, G, H, I, J, K int64
	var j int64
	var L float64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	d = 2
	Fn9120(m, b+160, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = e + base.I32_trunc_sat_f64_u(L)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if f != 0 {
		goto c
	}
	p = Fn10115(m, 96800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(p)
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn9394(m, b+144, b+96, 2099400, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn9304(m, b+144, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = Fn10113(m, t+10, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(u)
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
e:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9166(m, b+176, b+16, 6328, b, 2622048, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2240
	return
}
func Fn4023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, f, d, l, n, o, g, p, q, r, s, t int32
	var c, e, u, h, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L int64
	var N, O float64
	i = m.G0
	b = i - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = f + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if e != c {
		goto c
	}
	Fn10017(m, 43, 262008)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	N = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	Fn10155(m, b+224, b+144, 245448, 2211288, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	g = f + o
	O = *(*float64)(unsafe.Add(a, uint32(g)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = O
	h = int64(*(*uint8)(unsafe.Add(a, uint32(g)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	v = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	Fn10157(m, b+192, b+128, 238232, 3008040)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn4019(m, b+176, q, b+112, b+96, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn9876(m, b+160, b+64, b+48, b+32, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn10015(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, f, e, c, r, g, s, t, h, d, u, i, v int32
	var w int32
	var j, x, y, k, z, A, B, C, D, l, E, F, G int64
	var H, I, n, J, K float64
	o = m.G0
	b = o - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	H = *(*float64)(unsafe.Add(a, uint32(l3)))
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = 3
	Fn9120(m, b+112, f)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*float64)(unsafe.Add(a, uint32(b)+112))
	c = e + base.I32_trunc_sat_f64_u(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(y)
	r = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4676843077489393664
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = I
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	if g != 0 {
		goto c
	}
	s = Fn10115(m, 864560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	Fn9394(m, b+80, b+48, 2571720, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	J = *(*float64)(unsafe.Add(a, uint32(l4)))
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	h = 3
	Fn9120(m, l0, h)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = e + base.I32_trunc_sat_f64_u(K)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(D)
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4695665067289477120
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = n
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = J
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	if i != 0 {
		goto e
	}
	v = Fn10115(m, 864600)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(v)
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9394(m, b+80, b+16, 2571792, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = b + 2176
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(i)
	goto f
}
func Fn4116(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s int32
	var c, t, u, f, v, w, x, y, z, A, B, C, D, g, h, d int64
	var e int64
	var i, j, k float64
	l = m.G0
	a = l - 2256
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(n-(a+208)) < 131073 {
		goto c
	}
	Fn8678(m, a+208)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	Fn10157(m, a+192, a+48, 128088, 5327376)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if 1 < uint64(f+-1) {
		goto e
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+192))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) != 1 {
		goto b
	}
f:
	k = float64(246664)
g:
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	Fn10157(m, a+176, a+16, 111688, 5327448)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if z&4294967167 != 67 {
		goto h
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = B
d:
	g = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+80)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	Fn10143(m, l0, 5, a+64)
	b = m.M
	m.G0 = a + 2256
	return
a:
	return
b:
	k = float64(0)
	goto g
e:
	if f == 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = w
	q = Fn10003(m, a+32)
	b = m.M
	if q != 0 {
		goto f
	}
	goto b
h:
	C = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	Fn9072(m, a+144, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4200(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, t, u, f, d, v, g, w, x, c int32
	var e, h, y, z, A, B, i, C, D, E, j, F, G, H, I, J int64
	var k, l, n, o, K, L float64
	p = m.G0
	b = p - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+128)) < 131073 {
		goto d
	}
	Fn8678(m, b+128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(h+-1) {
		goto f
	}
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto e
	}
a:
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Fn9120(m, b+112, 2)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = f + base.I32_trunc_sat_f64_u(L)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = K
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(v)
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	if g != 0 {
		goto g
	}
	w = Fn10115(m, 586392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(w)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn9394(m, b+80, b+16, 2343192, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = b + 112
c:
	I = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2176
	return
b:
	return
e:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn10157(m, l0, b+48, 96784, 4505640)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(i+-1) {
		goto h
	}
	n = *(*float64)(unsafe.Add(a, uint32(l0)))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto a
	}
	c = l1
	goto c
f:
	if h == 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	s = Fn10003(m, b+64)
	a = m.M
	if s == 0 {
		goto a
	}
	goto e
h:
	if i == 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	u = Fn10003(m, b+32)
	a = m.M
	if u != 0 {
		c = l1
		goto c
	}
	goto a
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(g)
	c = b + 112
	goto c
}
func Fn4335(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, d, e, c, o, f, p, q, r, s, t, u, v int32
	var w, x int32
	var y, z, g, A, B, C, h, i, D, E, F, G, H, I, J, K int64
	var j int64
	var L float64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	d = 2
	Fn9120(m, b+160, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = e + base.I32_trunc_sat_f64_u(L)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	if f != 0 {
		goto c
	}
	p = Fn10115(m, 482720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(p)
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn9394(m, b+144, b+96, 2294448, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn9304(m, b+144, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = Fn10113(m, t+4065, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(u)
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
e:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9166(m, b+176, b+16, 482744, b, 4334208, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2240
	return
}
func Fn4464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, g, c, d, s, e, f, t, h, i, j, u, v int32
	var k, w, x int32
	var l, y, z, A, B, C, D, n, E, F, G, H, I, J, K, L int64
	var N, O, P, o int64
	var Q, R, S float64
	p = m.G0
	b = p - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if y == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = s
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[36])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + t
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	R = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = R
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	v = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	k = c + v
	S = *(*float64)(unsafe.Add(a, uint32(k)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = S
	n = int64(*(*uint8)(unsafe.Add(a, uint32(k)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	Fn10157(m, b+128, b+80, 275296, 3233904)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn9933(m, b+112, b+64, b+48, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(l0))) = o
		m.G0 = b + 2224
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(Q)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	Fn9162(m, b+144, b+96, 245448, 3233832)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4530(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, c, q, r, s, t, u int32
	var f, g, v, d, w, x, y, z, h, A, B, i, C, e, D, E int64
	var F, G, H, I int64
	var J, j, k, K float64
	l = m.G0
	b = l - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	c = p + l1
	J = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = J
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	Fn10157(m, b+224, b+128, 105616, 2690664)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn9870(m, l0, b+112, b+96, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(h+-1) {
		goto e
	}
	j = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
d:
	m.G0 = b + 2304
	return
a:
	return
b:
	K = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = K
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn10157(m, b+192, b+48, 105640, 2690736)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9870(m, b+160, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto d
e:
	if h == 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	s = Fn10003(m, b+64)
	a = m.M
	if s != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn4681(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, d, e, c, o, f, p, q, r, s, t, u, v int32
	var w, x int32
	var y, z, g, A, B, C, h, i, D, E, F, G, H, I, J, K int64
	var j int64
	var L float64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	d = 2
	Fn9120(m, b+160, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = e + base.I32_trunc_sat_f64_u(L)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	if f != 0 {
		goto c
	}
	p = Fn10115(m, 208024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(p)
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn9394(m, b+144, b+96, 2186664, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn9304(m, b+144, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = Fn10113(m, t+1106, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(u)
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
e:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9166(m, b+176, b+16, 6328, b, 2904720, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2240
	return
}
func Fn4789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p, q, r int32
	var c, s, t, u, v, w, x, y, z, A, B, C, D, d, E, F int64
	var G, H, I, J, K, L, e int64
	var f, g float64
	h = m.G0
	a = h - 2304
	m.G0 = a
	if 33030144 <= uint32(a+256) {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(i-(a+256)) < 131073 {
		goto d
	}
	Fn8678(m, a+256)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	s = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = t
	Fn10157(m, a+240, a+144, 268120, 4139232)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = v
	Fn10157(m, a+224, a+128, 435008, 4139304)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = x
	Fn10157(m, a+208, a+112, 368, 4139376)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = D
	Fn9870(m, a+176, a+96, a+80, a+64)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if 1 < uint64(d+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(b, uint32(a)+176))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto b
	}
c:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(l0))) = e
	m.G0 = a + 2304
	return
a:
	return
b:
	G = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = H
	Fn10157(m, a+192, a+32, 211104, 4139448)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	Fn9881(m, a+160, a+16, a)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
e:
	if d == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = F
	p = Fn10003(m, a+48)
	b = m.M
	if p == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn4871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, u, c, d, e, j, f, v, g, i, w, k, l int32
	var n, x, y, z, A int32
	var h, o, p, B, C, D, E, F, G, q, H, I, J, K, L int64
	var N, O, P, Q float64
	r = m.G0
	b = r - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(s-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, u, 2)
	a = m.M
	e = c + d
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = N
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = O
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	j = 0
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if B == 7 {
		goto g
	}
	f = j
h:
	if f == 0 {
		g = j
		goto i
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = v
i:
	if g == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[38])))
	if int32(uint32(i)>>16) != g {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	k = c + w
	l = i & 65535
	n = l << 3
	C = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Q = *(*float64)(unsafe.Add(a, uint32(k+n+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = Q
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = Fn10113(m, y+2308, d)
	a = m.M
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	H = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(z)
	I = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	L = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
g:
	f = base.I32_trunc_sat_f64_u(P)
	goto h
c:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn9162(m, b+64, b+48, 307448, 3538176)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn4912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, r int32
	var s, e, f, t float64
	var d, g, u, v, w, x, y, h, z, A, i, B, C, D, E, F int64
	var G, H, I, J, K, L int64
	j = m.G0
	b = j - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = s
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	u = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	Fn9876(m, b+192, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(h+-1) {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+192))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) != 1 {
		goto b
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2272
	return
a:
	return
b:
	t = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = t
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn9886(m, b+144, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	goto d
e:
	if h == 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	p = Fn10003(m, b+64)
	a = m.M
	if p != 0 {
		goto d
	}
	goto b
f:
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto g
}
func Fn4981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, d, q, r, s, t, u int32
	var e, f, v, w, x, y, z, A, B, C, D, E, F, G, H, I int64
	var g, h, i, c, j, k float64
	l = m.G0
	b = l - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(f+-1) {
		goto d
	}
	g = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = float64(0)
	d = base.F64_gt(g, h) | base.F64_lt(g, h)
e:
	if d != 0 {
		goto f
	}
	c = base.F64_convert_i32_u(d)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = c
	j = float64(0)
	if base.F64_gt(c, j)|base.F64_lt(c, j) != 1 {
		goto g
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn9290(m, b+96, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 2
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 6 {
		goto h
	}
	k = float64(0)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = k
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		goto j
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
k:
	m.G0 = b + 2176
	return
a:
	return
d:
	if base.B2i32(f == 0) != 0 {
		c = float64(0)
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	p = Fn10003(m, b+80)
	a = m.M
	d = p
	goto e
f:
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	Fn10157(m, b+112, b+64, 5336, 4338168)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 6 {
		goto l
	}
	i = float64(0)
m:
	c = i
	goto c
l:
	i = float64(1)
	goto m
h:
	k = float64(1)
	goto i
j:
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto k
}
func Fn5083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, c, t, i, d, u, e, g, v, j, k, l int32
	var w, x, y int32
	var n, z, A, B, C, D, o, p, E, F, G, H, I, J, f, K int64
	var L, N, O int64
	var P, Q, R float64
	q = m.G0
	b = q - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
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
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	i = c + t
	z = int64(*(*uint8)(unsafe.Add(a, uint32(i)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	P = *(*float64)(unsafe.Add(a, uint32(i)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = P
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto e
	}
	d = h
f:
	if d == 0 {
		e = h
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = u
g:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[41])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + v
	k = g & 65535
	l = k << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	R = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = R
d:
	o = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn9876(m, b+160, b+96, b+80, b+64, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2256
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(Q)
	goto f
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn9162(m, b+144, b+112, 433920, 3717024)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5192(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, e, u, v, w, x, d, y int32
	var f, z, g, h, i, j, A, c, B, C, D, E, F, G, k, H int64
	var I int64
	var l, J, K, n, o float64
	p = m.G0
	b = p - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g = z & 4294967167
	if g == 67 {
		goto e
	}
	l = float64(0)
f:
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	if g != 67 {
		goto g
	}
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto c
	}
	if i != 7 {
		goto h
	}
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(J) == 0 {
		goto c
	}
h:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	e = t + l1
	K = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = K
	j = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn10157(m, b+144, b+80, 6328, 4511400)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn9881(m, b+128, b+64, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn9906(m, b+96, b+32, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if 1 < uint64(k+-1) {
		goto i
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+96))
	o = float64(0)
	d = base.F64_gt(n, o) | base.F64_lt(n, o)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
g:
	m.G0 = b + 2224
	return
a:
	return
e:
	l = float64(1)
	goto f
c:
	Fn10017(m, 42, 97192)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if k == 0 {
		d = s
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	x = Fn10003(m, b)
	a = m.M
	d = x
	goto d
}
func Fn5264(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, c, t, d, u, v, w, x int32
	var e, y, z, A, B, C, D, E, F, f, g, G, H, I, h, J int64
	var K, L, i int64
	var N, O, j float64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	Fn10157(m, b+160, b+112, 127232, 2991624)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if p != 0 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9166(m, b+176, b+16, 127232, b, 2991696, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2240
	return
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn10157(m, b+176, b+96, 127232, 2991768)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if f == 0 {
		goto e
	}
	if f != 7 {
		goto g
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto e
	}
g:
	c = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10106(m, c, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+d))) = c
	j = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = j
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn9212(m, b+160, b+80, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = j
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	Fn9893(m, b+160, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5265(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, c, t, d, u, v, w, x int32
	var e, y, z, A, B, C, D, E, F, f, g, G, H, I, h, J int64
	var K, L, i int64
	var N, O, j float64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	Fn10157(m, b+160, b+112, 127208, 2991984)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if p != 0 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9166(m, b+176, b+16, 127208, b, 2992056, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2240
	return
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn10157(m, b+176, b+96, 127208, 2992128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if f == 0 {
		goto e
	}
	if f != 7 {
		goto g
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto e
	}
g:
	c = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10106(m, c, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+d))) = c
	j = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = j
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn9212(m, b+160, b+80, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = j
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	Fn9893(m, b+160, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5266(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, c, t, d, u, v, w, x int32
	var e, y, z, A, B, C, D, E, F, f, g, G, H, I, h, J int64
	var K, L, i int64
	var N, O, j float64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	Fn10157(m, b+160, b+112, 127256, 2992776)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if p != 0 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9166(m, b+176, b+16, 127256, b, 2992848, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2240
	return
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn10157(m, b+176, b+96, 127256, 2992920)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if f == 0 {
		goto e
	}
	if f != 7 {
		goto g
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto e
	}
g:
	c = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10106(m, c, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+d))) = c
	j = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = j
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn9212(m, b+160, b+80, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = j
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	Fn9893(m, b+160, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5311(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, n, o, p, e, q, r, s int32
	var d, f, t, g, u, h, i, v, w, x, y, z, A int64
	var c float64
	j = m.G0
	a = j - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(k-(a+160)) < 131073 {
		goto c
	}
	Fn8678(m, a+160)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
c:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	n = Fn9404(m)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = base.F64_convert_i32_u(n)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	Fn10157(m, a+96, a+64, 96568, 2098968)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+104))
	switch e {
	case 0:
		goto e
	case 1:
		c = float64(216)
		goto a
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
	if e == 67 {
		goto j
	}
	if e != 195 {
		goto d
	}
j:
	c = float64(2856)
a:
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = c
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	q = Fn10129(m, a+48, 536, 9)
	b = m.M
	if q != 0 {
		goto k
	}
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	i = 4681372515640016896
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = h
	Fn9239(m, a+112, a+32, 1310672564)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
l:
	x = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
	Fn9878(m, l0, a+16, a)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = a + 2208
		return
	}
b:
	return
f:
	c = float64(96584)
	goto a
d:
	c = float64(111656)
	goto a
g:
	c = float64(96632)
	goto a
h:
	c = float64(96616)
	goto a
i:
	c = float64(96600)
	goto a
e:
	c = float64(536)
	goto a
k:
	v = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = w
	goto l
}
func Fn5340(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, d, e, c, o, f, p, q, r, s, t, u, v int32
	var w, x int32
	var y, z, g, A, B, C, h, i, D, E, F, G, H, I, J, K int64
	var j int64
	var L float64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	d = 2
	Fn9120(m, b+160, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = e + base.I32_trunc_sat_f64_u(L)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	if f != 0 {
		goto c
	}
	p = Fn10115(m, 587032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(p)
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn9394(m, b+144, b+96, 2343696, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn9304(m, b+144, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = Fn10113(m, t+5080, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(u)
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
e:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9166(m, b+176, b+16, 6328, b, 4513488, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2240
	return
}
func Fn5652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s int32
	var t, u, v, w, d, h, i, c, j, x, e, y, z, A, B, C int64
	var D, E, F, G, H, I, k int64
	var f, J, g float64
	l = m.G0
	a = l - 2304
	m.G0 = a
	if 33030144 <= uint32(a+256) {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(n-(a+256)) < 131073 {
		goto b
	}
	Fn8678(m, a+256)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = w
	Fn9900(m, a+240, a+160, a+144)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+248))
	if d == 0 {
		goto d
	}
	f = *(*float64)(unsafe.Add(b, uint32(a)+240))
	if d != 7 {
		e = d
		g = f
		goto c
	}
	if base.I32_trunc_sat_f64_u(f) != 0 {
		e = d
		g = f
		goto c
	}
d:
	h = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	j = 7
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	Fn9121(m, a+240, a+128, a+112, a+96)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+248))
	J = *(*float64)(unsafe.Add(b, uint32(a)+240))
	e = x
	g = J
c:
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	y = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = C
	Fn9901(m, a+176, a+80, a+64, a+48)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a))) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = I
	Fn9901(m, a+176, a+32, a+16, a)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		k = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(b, uint32(l0))) = k
		m.G0 = a + 2304
		return
	}
a:
	return
}
func Fn5661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var j, a, k, l, n, o, p, q, r, s int32
	var t, u, g, v, w, x, y, z, A, h, B, C, D, E, F, i int64
	var G, H, c, d int64
	var I, J, f, e float64
	j = m.G0
	a = j - 2256
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(k-(a+144)) < 131073 {
		goto d
	}
	Fn8678(m, a+144)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	t = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = u
	Fn10157(m, a+128, a+112, 97528, 4816104)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = g
	v = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = w
	Fn10157(m, a+2240, a+96, 139696, 4741368)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = y
	p = Fn10129(m, a+80, 135696, 8)
	b = m.M
	if p == 0 {
		d = 7
		e = float64(0)
		goto b
	}
	z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = A
	Fn10157(m, a+2192, a+64, 633496, 4741440)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = I
	h = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = h
	B = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	E = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	Fn9870(m, a+2224, a+48, a+32, a+16)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	if i == 0 {
		goto c
	}
	if i != 7 {
		goto e
	}
	J = *(*float64)(unsafe.Add(b, uint32(a)+2224))
	if base.I32_trunc_sat_f64_u(J) == 0 {
		goto c
	}
e:
	G = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a))) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = H
	Fn10157(m, a+2192, a, 633520, 4741512)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	if c == 0 {
		goto c
	}
	f = *(*float64)(unsafe.Add(b, uint32(a)+2192))
	if c != 7 {
		d = c
		e = f
		goto b
	}
	if base.I32_trunc_sat_f64_u(f) != 0 {
		d = c
		e = f
		goto b
	}
c:
	d = 7
	e = float64(0)
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(b, uint32(l0))) = e
	m.G0 = a + 2256
	return
a:
	return
}
func Fn5854(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, l, n, o, p, q int32
	var c, e, d, r, s, f, t, u, v, w, x, y, z, A, B, C int64
	var D, E, F, G int64
	var g, h float64
	i = m.G0
	a = i - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(j-(a+240)) < 131073 {
		goto c
	}
	Fn8678(m, a+240)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	e = 4693740578343485440
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	Fn9329(m, a+224, a+144, a+128)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	Fn8778(m, a+160, a+112)
	b = m.M
	f = *(*int64)(unsafe.Add(b, uint32(a)+168))
	if 1 < uint64(f+-1) {
		goto e
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+160))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) == 1 {
		goto b
	}
d:
	D = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	G = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = G
	Fn8800(m, l0, a+16, a)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	m.G0 = a + 2288
	return
a:
	return
b:
	v = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = w
	Fn10157(m, a+208, a+80, 97168, 4813944)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	Fn9870(m, l0, a+64, a+48, a+32)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
e:
	if f == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = u
	n = Fn10003(m, a+96)
	b = m.M
	if n == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn5940(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p int32
	var c, q, r, s, t, u, v, w, x, y, z, A, d, e, f, B int64
	var C, D, E, F, G, g int64
	h = m.G0
	a = h - 2304
	m.G0 = a
	if 33030144 <= uint32(a+256) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(i-(a+256)) < 131073 {
		goto b
	}
	Fn8678(m, a+256)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	q = *(*int64)(unsafe.Add(b, _consts[43]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = q
	r = *(*int64)(unsafe.Add(b, _consts[44]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	Fn10157(m, a+240, a+96, 97312, 4490088)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	Fn10157(m, a+224, a+80, 97328, 4490160)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	Fn5931(m, a+208, a+64)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if w&4294967167 != 67 {
		goto d
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = y
c:
	d = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	e = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = 4693149041087741952
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4693149178526695424
	Fn10143(m, a+176, 3, a+112)
	b = m.M
	B = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = G
	Fn9870(m, a+160, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		g = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(b, uint32(l0))) = g
		m.G0 = a + 2304
		return
	}
a:
	return
d:
	z = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	Fn9072(m, a+160, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5974(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, c, p, q, r, s, t, u, v, w, x, y int32
	var d, e, z, A, B, f, C, g, h, i, D, E, F, j, G, H int64
	var I, J, K float64
	k = m.G0
	b = k - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	c = o + l1
	I = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = I
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn10157(m, b+176, b+96, 97528, 4491096)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	q = Fn10129(m, b+80, 249552, 3)
	a = m.M
	if q != 0 {
		goto e
	}
	J = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = J
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn10157(m, b+160, b+48, 97528, 4491168)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	s = Fn10129(m, b+32, 315504, 10)
	a = m.M
	if s == 0 {
		goto c
	}
	K = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = K
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	Fn10157(m, b+144, b+16, 3152, 4491240)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	u = Fn10129(m, b, 25632, 1)
	a = m.M
	if u == 0 {
		goto c
	}
	Fn5937(m, b+112, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2256
	return
a:
	return
e:
	Fn5938(m, b+128, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	Fn10015(m, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn5936(m, b+112, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, c, i, d, t, e, g, u, j, k, l, v int32
	var w, x int32
	var n, y, z, A, B, C, o, p, f, D, E, F, G, H, I, J int64
	var K, L, N int64
	var O, P, Q float64
	q = m.G0
	b = q - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	O = *(*float64)(unsafe.Add(a, uint32(i)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if z == 7 {
		goto d
	}
	d = h
e:
	if d == 0 {
		e = h
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[45])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + u
	k = g & 65535
	l = k << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	Q = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = Q
g:
	o = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn9876(m, b+144, b+80, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto h
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2240
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(P)
	goto e
c:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn9162(m, b+128, b+96, 214592, 4159032)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto i
}
func Fn6071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, q, r, c, s, t, u, v int32
	var d, e, j, k, w, x, y, z, l, A, B, C, D, E, F, f int64
	var g int64
	var G, H, I, i, h float64
	n = m.G0
	b = n - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 5 {
		g = 7
		h = float64(0)
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	c = r + l1
	G = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = G
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	H = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = H
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	Fn9876(m, b+160, b+96, b+80, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if l == 0 {
		goto d
	}
	if l != 7 {
		goto e
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto d
	}
e:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	Fn6065(m, b+144, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn9900(m, b+112, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if f == 0 {
		goto f
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if f != 7 {
		g = f
		h = i
		goto b
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		g = f
		h = i
		goto b
	}
f:
	g = 7
	h = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2256
	return
a:
	return
d:
	Fn10017(m, 42, 97192)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, f, e, c, r, g, s, t, h, d, u, i, v int32
	var w int32
	var j, x, y, k, z, A, B, C, D, l, E, F, G int64
	var H, I, n, J, K float64
	o = m.G0
	b = o - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	H = *(*float64)(unsafe.Add(a, uint32(l3)))
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = 3
	Fn9120(m, b+112, f)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*float64)(unsafe.Add(a, uint32(b)+112))
	c = e + base.I32_trunc_sat_f64_u(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(y)
	r = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4693722986157441024
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = I
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	if g != 0 {
		goto c
	}
	s = Fn10115(m, 864480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	Fn9394(m, b+80, b+48, 2571576, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	J = *(*float64)(unsafe.Add(a, uint32(l4)))
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	h = 3
	Fn9120(m, l0, h)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = e + base.I32_trunc_sat_f64_u(K)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(D)
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4695665067289477120
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = n
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = J
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	if i != 0 {
		goto e
	}
	v = Fn10115(m, 864520)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(v)
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9394(m, b+80, b+16, 2571648, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = b + 2176
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(i)
	goto f
}
func Fn6747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, r int32
	var s, e, f, t float64
	var d, g, u, v, w, x, y, h, z, A, i, B, C, D, E, F int64
	var G, H, I, J, K, L int64
	j = m.G0
	b = j - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(c)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = s
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	u = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	Fn9876(m, b+192, b+128, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(h+-1) {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+192))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) != 1 {
		goto b
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2272
	return
a:
	return
b:
	t = *(*float64)(unsafe.Add(a, uint32(c)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = t
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn9886(m, b+144, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	goto d
e:
	if h == 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	p = Fn10003(m, b+64)
	a = m.M
	if p != 0 {
		goto d
	}
	goto b
f:
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto g
}
func Fn6794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, j, d, e, B, f, g, C, k, l, n, D, E int32
	var F, o, p, q int32
	var G, H, I, c, r, h, s, t, u, v float64
	var J, K, L, N, i, O, w, x, P, Q, R, S int64
	y = m.G0
	b = y - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(z-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 7 {
		goto d
	}
	e = j
e:
	if e == 0 {
		f = j
		goto f
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = B
f:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[50])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	k = d + C
	l = g & 65535
	n = l << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	H = *(*float64)(unsafe.Add(a, uint32(k+n+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = H
g:
	i = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	O = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	if base.I32_wrap_i64(i) != 4 {
		goto h
	}
	w = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	P = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9070(m, b+80, 6, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+80))
	t = I
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	u = float64(0)
	if base.F64_gt(t, u) != 0 {
		goto j
	}
	v = u
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2160
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(G)
	goto e
c:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	Fn9162(m, b+80, b+48, 454912, 4169040)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
h:
	if i == 1 {
		o = b + 96
		goto l
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	Fn9067(m, b+80, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = b + 80
l:
	c = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
n:
	t = base.F64_convert_i32_u(q & 1)
	goto i
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		p = 0
		goto o
	}
	r = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), r)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	s = h
q:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
o:
	q = p
	goto n
p:
	s = base.F64_add(h, r)
	goto q
j:
	v = float64(1)
	goto k
}
func Fn6880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, f, e, c, r, g, s, t, h, d, u, i, v int32
	var w int32
	var j, x, y, k, z, A, B, C, D, l, E, F, G int64
	var H, I, n, J, K float64
	o = m.G0
	b = o - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	H = *(*float64)(unsafe.Add(a, uint32(l3)))
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = 3
	Fn9120(m, b+112, f)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*float64)(unsafe.Add(a, uint32(b)+112))
	c = e + base.I32_trunc_sat_f64_u(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(y)
	r = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695675100333080576
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = I
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	if g != 0 {
		goto c
	}
	s = Fn10115(m, 864736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	Fn9394(m, b+80, b+48, 2572008, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	J = *(*float64)(unsafe.Add(a, uint32(l4)))
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	h = 3
	Fn9120(m, l0, h)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = e + base.I32_trunc_sat_f64_u(K)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(D)
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4695665067289477120
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = n
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = J
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	if i != 0 {
		goto e
	}
	v = Fn10115(m, 864776)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(v)
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9394(m, b+80, b+16, 2572080, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = b + 2176
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(i)
	goto f
}
func Fn6898(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, u, v int32
	var f, g, w, x, y, z, i, A, B, C, D, E, F, G, H, c int64
	var I, J, K, d int64
	var L, j, h, N, e float64
	k = m.G0
	b = k - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == f {
		goto d
	}
	if g != 7 {
		goto f
	}
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(L) == 0 {
		goto d
	}
f:
	if base.I32_wrap_i64(g) != 81 {
		goto g
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	Fn9177(m, b+128, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
h:
	j = *(*float64)(unsafe.Add(a, uint32(b)+128))
	i = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = j
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn10157(m, l0, b+64, 125312, 3751080)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	Fn9890(m, b+112, b+48, b+32, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+112))
	c = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if c == 1 {
		goto i
	}
	if base.I32_wrap_i64(c) == 1 {
		goto e
	}
	d = c
	e = h
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2192
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn10157(m, b+128, b+96, 436512, 3751008)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
e:
	if base.I32_wrap_i64(i) != 72 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(j))))
	d = 1
	e = base.F64_convert_i32_u(t)
	goto b
i:
	if base.F64_ne(h, float64(-1)) != 0 {
		d = c
		e = h
		goto b
	}
	goto e
j:
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn9872(m, b+112, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+120))
	N = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = K
	e = N
	goto b
}
func Fn7033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, r, s, t, u int32
	var v float64
	var d, w, x, y, e, f, z, A, B, C, D, E, F, G, H, I int64
	var J, K, g, h, L, N, i int64
	j = m.G0
	b = j - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = v
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	Fn10157(m, b+256, b+160, 376, 2962752)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	Fn8763(m, b+224, b+144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	f = 4687644129964851200
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn9218(m, b+240, b+128, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	Fn9876(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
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
	g = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	Fn9166(m, b+192, b+16, 133880, b, 2962824, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2336
	return
}
func Fn7088(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, i, c, d, e, z, f, h, A, j, k, l int32
	var B, C int32
	var D, n, g, o, p, E, F float64
	var q, r, G, H, I, s, t, u, J, K, L, N, O int64
	v = m.G0
	b = v - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(w-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	D = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(D) != 0 {
		goto e
	}
	n = float64(1)
f:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 7 {
		goto g
	}
	g = float64(0)
h:
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	o = float64(0)
	if base.F64_gt(g, o)|base.F64_lt(g, o) != 0 {
		goto i
	}
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	p = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = p
	if r == 7 {
		goto j
	}
	e = i
k:
	if e == 0 {
		f = i
		goto l
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = z
l:
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[53])))
	if int32(uint32(h)>>16) != f {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	j = c + A
	k = h & 65535
	l = k << 3
	G = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	E = *(*float64)(unsafe.Add(a, uint32(j+l+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = E
d:
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	F = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	O = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	m.G0 = b + 2192
	return
a:
	return
e:
	n = float64(0)
	goto f
g:
	g = n
	goto h
j:
	e = base.I32_trunc_sat_f64_u(p)
	goto k
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	Fn9162(m, b+80, b+64, 245336, 3104232)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7097(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var q, a, r, s, g, h, t, c, u, v, i, w, x int32
	var y, z, A float64
	var d, j, k, B, l, C, e, n, o, p, D, f, E, F, G, H int64
	var I, J int64
	q = m.G0
	a = q - 2368
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(r-(a+320)) < 131073 {
		goto b
	}
	Fn8678(m, a+320)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	h = g + l1
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	c = g + t
	y = *(*float64)(unsafe.Add(b, uint32(c)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = y
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	k = 4683245533697933312
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = k
	B = int64(*(*uint8)(unsafe.Add(b, uint32(c)+320)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = B
	z = *(*float64)(unsafe.Add(b, uint32(c)+312))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = z
	l = int64(*(*uint8)(unsafe.Add(b, uint32(c)+160)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = l
	C = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	Fn9870(m, a+272, a+144, a+128, a+112)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(h)))
	i = g + v
	A = *(*float64)(unsafe.Add(b, uint32(i)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = A
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	n = 4684376381407100928
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = o
	p = int64(*(*uint8)(unsafe.Add(b, uint32(i)+160)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = o
	D = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	Fn9870(m, a+240, a+96, a+80, a+64)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	E = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a))) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = J
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = a + 2368
		return
	}
a:
	return
}
func Fn7153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var i, b, j, k, l, n, d, o, p, q, r int32
	var c, e, s, t, u, f, g, v, w, x, y, z, A, B, C, D int64
	var E, F, G, H, I, J, K, h int64
	var L, N float64
	i = m.G0
	b = i - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l != 0 {
		goto c
	}
	L = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(L) == 0 {
		goto d
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	d = n + l1
	N = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = N
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	s = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	Fn10157(m, b+240, b+160, 376, 3636456)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	Fn8763(m, b+208, b+144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	g = 4688567857171136512
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	Fn9218(m, b+224, b+128, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9924(m, b+176, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2320
	return
a:
	return
}
func Fn7301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var k, y, z, A, B, l, n, o, p, C, D, E, F, G, H, I int64
	var J, K, L int64
	var N, O float64
	q = m.G0
	b = q - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if y == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[54])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	O = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = O
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	p = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	Fn9924(m, b+160, b+96, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn7300(m, l0, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 2240
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(N)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	Fn9162(m, b+144, b+112, 305488, 3489936)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7302(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var o, a, p, q, d, c, r, e, s, t, u, v int32
	var w, x, y float64
	var z, f, A, B, C, g, h, D, E, F, G, i, j, k, l, n int64
	var H, I, J, K, L int64
	o = m.G0
	a = o - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(p-(a+304)) < 131073 {
		goto b
	}
	Fn8678(m, a+304)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	c = d + l1
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	e = d + r
	w = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = w
	z = int64(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = z
	x = *(*float64)(unsafe.Add(b, uint32(c)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = x
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = f
	A = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	Fn10157(m, a+256, a+144, 376, 3554088)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = C
	Fn8763(m, a+208, a+128)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	h = 4688576103508344832
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	D = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = G
	Fn9218(m, a+240, a+112, a+96, a+80)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = y
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = i
	j = 7
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	k = 2
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = k
	l = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = l
	n = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = n
	H = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = i
	L = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(a))) = l
	Fn9933(m, l0, a+64, a+48, a+32, a+16, a)
	b = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = a + 2352
		return
	}
a:
	return
}
func Fn7308(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t int32
	var c, d, u, v, e, f, w, x, y, g, z, A, h, i, j, B int64
	var C, D, E int64
	var k, l, F float64
	n = m.G0
	b = n - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(d+-1) {
		goto e
	}
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto b
	}
f:
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	f = 4683504468686274560
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	Fn9883(m, b+192, b+96, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if y != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	F = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_add(F, float64(1))
d:
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9874(m, l0, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
h:
	m.G0 = b + 2256
	return
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
e:
	if d == 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	q = Fn10003(m, b+112)
	a = m.M
	if q != 0 {
		goto f
	}
	goto b
g:
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	h = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	Fn9558(m, b+176, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, h, c, d, q, e, g, r, i, j, k, s, t int32
	var u, v int32
	var f, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, l int64
	var P, Q float64
	n = m.G0
	b = n - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto e
	}
	d = h
f:
	if d == 0 {
		e = h
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
g:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[55])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + r
	j = g & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	Q = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = Q
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn10157(m, b+144, b+80, 128032, 3095304)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	Fn10157(m, b+128, b+64, 128016, 3095376)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	N = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	Fn9876(m, b+112, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.G0 = b + 2224
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(P)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn9162(m, b+112, b+96, 245576, 3095232)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v, w int32
	var x, y, k float64
	var z, A, B, C, l, n, D, E, F, G, H, I, J, K, L, N int64
	var O, P int64
	o = m.G0
	b = o - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if z == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[56])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	y = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = y
g:
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn9870(m, b+112, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	v = Fn10129(m, b+32, 461576, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 2
	if v != 0 {
		goto h
	}
	k = float64(1)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = k
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto j
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn10004(m, l0, b+16, b)
	a = m.M
k:
	m.G0 = b + 2208
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(x)
	goto e
c:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn9162(m, b+128, b+96, 453696, 4154496)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto g
h:
	k = float64(0)
	goto i
j:
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto k
}
func Fn7725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, g, c, d, s, e, f, t, h, i, j, u, v int32
	var k, w, x int32
	var l, y, z, A, B, C, D, n, E, F, G, H, I, J, K, L int64
	var N, O, P, o int64
	var Q, R, S float64
	p = m.G0
	b = p - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if y == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = s
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[57])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + t
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	R = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = R
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	v = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	k = c + v
	S = *(*float64)(unsafe.Add(a, uint32(k)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = S
	n = int64(*(*uint8)(unsafe.Add(a, uint32(k)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	Fn10157(m, b+128, b+80, 275336, 3234048)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn9933(m, b+112, b+64, b+48, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(l0))) = o
		m.G0 = b + 2224
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(Q)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	Fn9162(m, b+144, b+96, 245448, 3233976)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, f, e, c, r, g, s, t, h, d, u, i, v int32
	var w int32
	var j, x, y, k, z, A, B, C, D, l, E, F, G int64
	var H, I, n, J, K float64
	o = m.G0
	b = o - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	H = *(*float64)(unsafe.Add(a, uint32(l3)))
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = 3
	Fn9120(m, b+112, f)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*float64)(unsafe.Add(a, uint32(b)+112))
	c = e + base.I32_trunc_sat_f64_u(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(y)
	r = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4676865067721949184
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = I
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	if g != 0 {
		goto c
	}
	s = Fn10115(m, 864312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	Fn9394(m, b+80, b+48, 2571288, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	J = *(*float64)(unsafe.Add(a, uint32(l4)))
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	h = 3
	Fn9120(m, l0, h)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = e + base.I32_trunc_sat_f64_u(K)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(D)
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4695665067289477120
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = n
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = J
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	if i != 0 {
		goto e
	}
	v = Fn10115(m, 864352)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(v)
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9394(m, b+80, b+16, 2571360, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = b + 2176
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(i)
	goto f
}
func Fn7913(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, h, c, f, d, v, e, g, w, i, j, k, x int32
	var y, l, z, A int32
	var n, o, B, C, D, E, F, p, G, H, I, J, K, L, N, O int64
	var P, q int64
	var r, Q, R float64
	s = m.G0
	b = s - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[2]))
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
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = c + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	r = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = r
	if o == 7 {
		goto e
	}
	d = h
f:
	if d == 0 {
		e = h
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = v
g:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[60])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + w
	j = g & 65535
	k = j << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	Q = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = Q
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	l = c + y
	R = *(*float64)(unsafe.Add(a, uint32(l)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = R
	p = int64(*(*uint8)(unsafe.Add(a, uint32(l)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	Fn10157(m, b+112, b+64, 235240, 3336720)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn9876(m, b+96, b+48, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
		*(*int64)(unsafe.Add(a, uint32(l0))) = q
		m.G0 = b + 2224
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(r)
	goto f
c:
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	Fn9162(m, b+128, b+80, 245448, 3336648)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, c, f, p, h, q, d, r, i, s, t, u int32
	var j, v, w, x float64
	var g, y, z, A, k, B, C, D, E, F, e, G, H, I, J, K int64
	var L, N, O int64
	l = m.G0
	b = l - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = c + l1
	j = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = j
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	h = c + p
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[61]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	v = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = v
	z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	Fn10157(m, b+192, b+128, 244040, 5808552)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	Fn9120(m, b+192, 2)
	a = m.M
	x = *(*float64)(unsafe.Add(a, uint32(b)+192))
	d = c + base.I32_trunc_sat_f64_u(x)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = w
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(r)
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if i != 0 {
		goto c
	}
	s = Fn10115(m, 838664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn9394(m, b+160, b+112, 2535360, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn9924(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(i)
	goto d
}
func Fn8079(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, d, e, c, o, f, p, q, r, s, t, u, v int32
	var w, x int32
	var y, z, g, A, B, C, h, i, D, E, F, G, H, I, J, K int64
	var j int64
	var L float64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	d = 2
	Fn9120(m, b+160, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = e + base.I32_trunc_sat_f64_u(L)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	if f != 0 {
		goto c
	}
	p = Fn10115(m, 208304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(p)
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn9394(m, b+144, b+96, 2187024, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn9304(m, b+144, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = Fn10113(m, t+1110, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(u)
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
e:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9166(m, b+176, b+16, 6328, b, 2905080, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2240
	return
}
func Fn8337(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, d, e, c, o, f, p, q, r, s, t, u, v int32
	var w, x int32
	var y, z, g, A, B, C, h, i, D, E, F, G, H, I, J, K int64
	var j int64
	var L float64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	d = 2
	Fn9120(m, b+160, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = e + base.I32_trunc_sat_f64_u(L)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	if f != 0 {
		goto c
	}
	p = Fn10115(m, 522784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(p)
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn9394(m, b+144, b+96, 2317992, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn9304(m, b+144, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = Fn10113(m, t+4679, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(u)
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
e:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9166(m, b+176, b+16, 6328, b, 4454016, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2240
	return
}
func Fn8411(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o int32
	var c, e, p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var f, g, d, D, E int64
	var F float64
	h = m.G0
	a = h - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(i-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto e
	}
	F = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(F) == 0 {
		goto c
	}
e:
	p = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	Fn10157(m, a+176, a+32, 222320, 2956776)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if r&4294967167 != 67 {
		goto f
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = t
g:
	w = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if y&4294967167 != 67 {
		goto h
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = A
d:
	f = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = g
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = 4687140003883515904
	D = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = 4687142202906771456
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = 4687143577296306176
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	Fn10143(m, l0, 5, a+48)
	b = m.M
	m.G0 = a + 2240
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = v
	Fn9072(m, a+128, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
h:
	B = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	Fn9072(m, a+128, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8493(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s int32
	var c, t, u, f, v, w, x, y, z, A, B, C, D, g, h, d int64
	var e int64
	var i, j, k float64
	l = m.G0
	a = l - 2256
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(n-(a+208)) < 131073 {
		goto c
	}
	Fn8678(m, a+208)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	Fn10157(m, a+192, a+48, 128088, 4683624)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if 1 < uint64(f+-1) {
		goto e
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+192))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) != 1 {
		goto b
	}
f:
	k = float64(246696)
g:
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	Fn10157(m, a+176, a+16, 111688, 4683696)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if z&4294967167 != 67 {
		goto h
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = B
d:
	g = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+80)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	Fn10143(m, l0, 5, a+64)
	b = m.M
	m.G0 = a + 2256
	return
a:
	return
b:
	k = float64(111648)
	goto g
e:
	if f == 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = w
	q = Fn10003(m, a+32)
	b = m.M
	if q != 0 {
		goto f
	}
	goto b
h:
	C = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	Fn9072(m, a+144, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8561(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, i, c, d, v, e, g, w, j, k, l, x, y int32
	var z, A int32
	var B, C, h, n, o, f float64
	var D, E, F, G, p, q, H, I, J, K, r, L, N, O, P int64
	s = m.G0
	b = s - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(t-(b+144)) < 131073 {
		goto d
	}
	Fn8678(m, b+144)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if D == 7 {
		goto f
	}
	d = i
g:
	if d == 0 {
		e = i
		goto h
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = v
h:
	if e == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[66])))
	if int32(uint32(g)>>16) != e {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + w
	k = g & 65535
	l = k << 3
	E = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	C = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = C
i:
	p = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn9870(m, b+96, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if 1 < uint64(r+-1) {
		goto j
	}
	h = float64(0)
	n = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_gt(n, h)|base.F64_lt(n, h) == 1 {
		goto b
	}
	f = h
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2192
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(B)
	goto g
e:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	Fn9162(m, b+112, b+80, 267832, 3080472)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto i
b:
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn9907(m, b+112, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = float64(1)
	goto c
j:
	o = float64(0)
	if r == 0 {
		f = o
		goto c
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	z = Fn10003(m, b+16)
	a = m.M
	if z == 0 {
		f = o
		goto c
	}
	goto b
	goto b
}
func Fn8609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, b, j, k, l, d, n, o, p, q int32
	var c, e, r, s, t, u, v, f, w, x, y, z, A, B, C, D int64
	var E, F, G, H int64
	var I, g, h float64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	d = l + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	I = *(*float64)(unsafe.Add(a, uint32(d)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn9876(m, b+176, b+112, b+96, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(f+-1) {
		goto e
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+176))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) == 1 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto g
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2240
	return
a:
	return
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn10157(m, b+144, b+32, 312776, 4206840)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	goto f
e:
	if f == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	o = Fn10003(m, b+48)
	a = m.M
	if o == 0 {
		goto d
	}
	goto c
g:
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto h
}
func Fn8667(m *base.Module, l0 float64) float64 {
	j := m.M
	var s, g, c, e, k int32
	var h int64
	var l, n, d, a, i, b, o, p, t, u, q, r, f float64
	s = m.G0
	g = s - 16
	m.G0 = g
	h = base.I64_reinterpret_f64(l0)
	c = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if uint32(c) < 1141899264 {
		goto c
	}
	if -1 < h {
		goto d
	}
	l = float64(-1.5707963267948966)
e:
	if base.F64_ne(l0, l0) != 0 {
		goto f
	}
	n = l
g:
	f = n
a:
	m.G0 = g + 16
	return f
c:
	if 1071382527 < uint32(c) {
		goto h
	}
	if uint32(c) < 1044381696 {
		goto i
	}
	a = l0
	e = 0
b:
	i = base.F64_mul(a, a)
	b = base.F64_mul(i, i)
	o = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	p = base.F64_mul(i, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(c) <= 1071382527 {
		goto j
	}
	k = e << 3
	t = *(*float64)(unsafe.Add(j, uint32(k)+uint32(_consts[67])))
	u = *(*float64)(unsafe.Add(j, uint32(k)+uint32(_consts[68])))
	q = base.F64_sub(t, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(o, p)), u), a))
	if -1 < h {
		goto k
	}
	r = base.F64_neg(q)
l:
	f = r
	goto a
d:
	l = float64(1.5707963267948966)
	goto e
f:
	n = l0
	goto g
h:
	d = base.F64_abs(l0)
	if uint32(c) < 1072889856 {
		goto m
	}
	if 1073971200 <= uint32(c) {
		goto n
	}
	a = base.F64_div(base.F64_add(d, float64(-1.5)), base.F64_add(base.F64_mul(d, float64(1.5)), float64(1)))
	e = 2
	goto b
i:
	if 1048575 < uint32(c) {
		f = l0
		goto a
	}
	*(*float32)(unsafe.Add(j, uint32(g)+12)) = base.F32_demote_f64(l0)
	f = l0
	goto a
o:
	a = base.F64_div(base.F64_add(base.F64_add(d, d), float64(-1)), base.F64_add(d, float64(2)))
	e = 0
	goto b
n:
	a = base.F64_div(float64(-1), d)
	e = 3
	goto b
m:
	if uint32(c) < 1072037888 {
		goto o
	}
	a = base.F64_div(base.F64_add(d, float64(-1)), base.F64_add(d, float64(1)))
	e = 1
	goto b
j:
	f = base.F64_sub(a, base.F64_mul(a, base.F64_add(o, p)))
	goto a
k:
	r = q
	goto l
}
func Fn8735(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, l, n, o, p, e, q, f, C, D, E, r, s, g int32
	var t, i, F, G, H, I, J, u, K, L int32
	var N, c, j, O, h float64
	var P, k, v, w, Q, R, S, d, T, U, V, W, x, y, X, Y int64
	var z int64
	A = m.G0
	b = A - 112
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B != 72 {
		goto e
	}
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = base.I32_trunc_sat_f64_u(N)
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = base.F64_gt(c, float64(-2.147483649e+09)) & base.F64_lt(c, float64(2.147483648e+09))
	if n != 1 {
		goto g
	}
	e = base.I32_trunc_sat_f64_s(c)
h:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = q + l
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(C) <= uint32(e) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(D) <= uint32(e) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int64)(unsafe.Add(a, uint32(q+E+e<<3)))
	if P == 0 {
		goto b
	}
	if n == 0 {
		goto i
	}
	g = base.I32_trunc_sat_f64_s(c)
j:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	i = t + l
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(F) <= uint32(g) {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(G) <= uint32(g) {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(t+H+g<<3))) = 0
a:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 112
	return
e:
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(k) != 7 {
		h = j
		d = k
		goto f
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		h = j
		d = k
		goto f
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	Fn9293(m, b+80, b+64, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+80))
	S = *(*int64)(unsafe.Add(a, uint32(b)+88))
	h = O
	d = S
f:
	u = base.I32_wrap_i64(d)
	if u != 5 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = h
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn8736(m, b+80, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	goto a
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto l
	}
	o = 2147483647
m:
	if base.F64_ne(c, c) != 0 {
		goto n
	}
	p = o
o:
	e = p
	goto h
l:
	o = -2147483648
	goto m
n:
	p = 0
	goto o
b:
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if I == 0 {
		goto a
	}
	goto e
i:
	if base.F64_lt(c, float64(0)) != 0 {
		goto p
	}
	r = 2147483647
q:
	if base.F64_ne(c, c) != 0 {
		goto r
	}
	s = r
s:
	g = s
	goto j
p:
	r = -2147483648
	goto q
r:
	s = 0
	goto s
c:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = h
	if u&-129 == 67 {
		T = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
		U = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	Fn9072(m, b+80, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn8794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, n, o, e, p, q, r, s, t, u, j, v, w, x int64
	var y, z, A, B, C int64
	var D, b, E, f, k, F, d, G, c, l, H, I, J, K, L int32
	var N, O, P, Q, R float64
	g = 0
	D = m.G0
	b = D - 160
	m.G0 = b
	h = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	Fn8791(m, b+144, b+80, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+144))
	f = base.I32_trunc_sat_f64_u(N)
	e = int64(*(*uint32)(unsafe.Add(a, uint32(b)+152)))
	if e != 0 {
		goto d
	}
	if f != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680774381314506752
b:
	m.G0 = b + 160
	return
a:
	return
h:
	Fn10017(m, 42, 86768)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 86720)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = base.I32_wrap_i64(e)
	if k&-129 == 67 {
		goto c
	}
	if k < 6 {
		goto c
	}
	if base.B2i32(e == 7)&base.B2i32(f == 0) != 0 {
		goto c
	}
	if e != 6 {
		goto e
	}
	if f != 87864 {
		goto e
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	Fn8778(m, b+96, b+48)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.I32_trunc_sat_f64_u(O) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4680774381314506752
		goto b
	}
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	Fn9290(m, b+128, b+32, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if j == 0 {
		goto i
	}
	if j != 7 {
		goto f
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.I32_trunc_sat_f64_u(P) != 0 {
		goto f
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680774381314506752
	goto b
f:
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	d = b + 96
	G = m.G0
	c = G - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 6 {
		goto j
	}
	if l != 33 {
		goto k
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	Fn8721(m, c+32, c+16)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	Fn8779(m, d, c)
	a = m.M
g:
	m.G0 = c + 48
	R = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_eq(R, float64(0)) != 0 {
		goto h
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*float64)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(Q))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(int32(uint32(J)>>4) & 1)
	goto g
k:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto g
}
func Fn8823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, g, h, c, i, s, j, k, t, u, l, e, n, d, v int32
	var w, x int32
	var y, f float64
	var z, A, o, B, C, D, E, F, G, H, p, I, J, K, L, N int64
	var O, P, Q, R, S, T, q int64
	_ = w
	r = m.G0
	b = r - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = g + base.I32_trunc_sat_f64_u(y)
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(c)
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	i = Fn9426(m, b+160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if j == 0 {
		goto c
	}
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(i)
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	k = Fn8756(m, b+144, b+128, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k == -1 {
		goto c
	}
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g+j+k<<2)))
	l = -1
	e = u + l
	f = base.F64_convert_i32_s(e)
	if l < e {
		d = e
		goto e
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto f
	}
	n = 0
g:
	d = n
e:
	if 2147483646 < uint32(d) {
		goto d
	}
	if base.F64_ne(f, base.F64_convert_i32_u(d)) != 0 {
		goto d
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	Fn10112(m, c, d, b+48)
	a = m.M
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 240
	return
a:
	return
c:
	if c == 0 {
		goto h
	}
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn10120(m, b+224, c, b+32)
	a = m.M
h:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	w = Fn8822(m, b+16, b, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	n = -1
	goto g
d:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	Fn9292(m, b+224, b+96, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8885(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, l, O, n, P, p, o, q, g, r, s, Q, d, h, t int32
	var R, S, u, v, w, x, y, z, A, B, T, C, c, f, U, V int32
	var W, X int32
	var Y, Z, aa, D, E, ab, i, F, ac float64
	var G, H, I, ad, ae, af, ag, ah, ai, j, aj, ak, al, am, J, an int64
	var ao, K, ap, L, e, k, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE int64
	N = m.G0
	b = N - 240
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l&-129 == 67 {
		goto b
	}
	if l < 6 {
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Y) == 0) != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O != 6 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4680900825151700992
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	if n&-129 == 67 {
		goto c
	}
	if n < 6 {
		goto c
	}
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Z) == 0) != 0 {
		goto c
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	I = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	Fn9303(m, b+224, b+112, b+96, 1083501751)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	p = b + 192
	o = b + 80
	q = 64
	g = b + q
	r = 1
	s = 0
	Q = m.G0
	d = Q - 128
	m.G0 = d
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = j
	h = Fn10106(m, s, 6)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ak
	Fn10112(m, h, s, d+q)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = am
	Fn10112(m, h, r, d+48)
	a = m.M
	J = 2
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = J
	Fn10112(m, h, 2, d+32)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if t != 54 {
		goto f
	}
	aa = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.I32_trunc_sat_f64_u(aa) == 89768 {
		goto g
	}
	D = float64(0)
h:
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if R == 6 {
		goto i
	}
	E = float64(0)
j:
	i = E
k:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto d
	}
	u = base.I32_trunc_sat_f64_s(i)
l:
	if u&1 != 0 {
		goto m
	}
	F = base.F64_convert_i32_s(r)
n:
	*(*float64)(unsafe.Add(a, uint32(d)+112)) = F
	K = 1
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	ap = *(*int64)(unsafe.Add(a, uint32(d)+112))
	*(*int64)(unsafe.Add(a, uint32(d))) = ap
	Fn10112(m, h, 3, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(h)
	m.G0 = d + 128
	ac = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ac))
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	aq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	v = 48
	w = b + v
	x = 32
	y = b + x
	z = 16
	A = b + z
	B = 0
	T = m.G0
	C = 160
	c = T - C
	m.G0 = c
	f = Fn10106(m, B, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = k
	Fn10112(m, f, B, c+96)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = aw
	Fn10112(m, f, 1, c+80)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ay
	Fn10112(m, f, 2, c+64)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aA
	Fn10112(m, f, 3, c+v)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aC
	Fn10112(m, f, 4, c+x)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	Fn10112(m, f, 5, c+z)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	Fn10112(m, f, 6, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 51
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	m.G0 = c + C
	m.G0 = b + 240
	return
c:
	Fn10017(m, 42, 60800)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	Fn8980(m, b+224, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn10017(m, 42, 60752)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn10017(m, 42, 60712)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	an = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ao
	Fn9024(m, d+80, t, d+16)
	a = m.M
	ab = *(*float64)(unsafe.Add(a, uint32(d)+80))
	i = ab
	goto k
g:
	D = float64(1)
	goto h
i:
	E = D
	goto j
d:
	S = Fn10005(m, i)
	a = m.M
	u = S
	goto l
m:
	F = float64(4)
	goto n
}
func Fn8887(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, l, O, n, P, p, o, q, g, r, s, Q, d, h, t int32
	var R, S, u, v, w, x, y, z, A, B, T, C, c, f, U, V int32
	var W, X int32
	var Y, Z, aa, D, E, ab, i, F, ac float64
	var G, H, I, ad, ae, af, ag, ah, ai, j, aj, ak, al, am, J, an int64
	var ao, K, ap, L, e, k, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE int64
	N = m.G0
	b = N - 240
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l&-129 == 67 {
		goto b
	}
	if l < 6 {
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Y) == 0) != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O != 6 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4680901374907514880
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	if n&-129 == 67 {
		goto c
	}
	if n < 6 {
		goto c
	}
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Z) == 0) != 0 {
		goto c
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	I = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	Fn9303(m, b+224, b+112, b+96, 1083501751)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	p = b + 192
	o = b + 80
	q = 64
	g = b + q
	r = 1
	s = 0
	Q = m.G0
	d = Q - 128
	m.G0 = d
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = j
	h = Fn10106(m, s, 6)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ak
	Fn10112(m, h, s, d+q)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = am
	Fn10112(m, h, r, d+48)
	a = m.M
	J = 2
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = J
	Fn10112(m, h, 2, d+32)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if t != 54 {
		goto f
	}
	aa = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.I32_trunc_sat_f64_u(aa) == 89768 {
		goto g
	}
	D = float64(0)
h:
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if R == 6 {
		goto i
	}
	E = float64(0)
j:
	i = E
k:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto d
	}
	u = base.I32_trunc_sat_f64_s(i)
l:
	if u&1 != 0 {
		goto m
	}
	F = base.F64_convert_i32_s(r)
n:
	*(*float64)(unsafe.Add(a, uint32(d)+112)) = F
	K = 1
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	ap = *(*int64)(unsafe.Add(a, uint32(d)+112))
	*(*int64)(unsafe.Add(a, uint32(d))) = ap
	Fn10112(m, h, 3, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(h)
	m.G0 = d + 128
	ac = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ac))
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	aq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	v = 48
	w = b + v
	x = 32
	y = b + x
	z = 16
	A = b + z
	B = 0
	T = m.G0
	C = 160
	c = T - C
	m.G0 = c
	f = Fn10106(m, B, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = k
	Fn10112(m, f, B, c+96)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = aw
	Fn10112(m, f, 1, c+80)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ay
	Fn10112(m, f, 2, c+64)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aA
	Fn10112(m, f, 3, c+v)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aC
	Fn10112(m, f, 4, c+x)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	Fn10112(m, f, 5, c+z)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	Fn10112(m, f, 6, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 51
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	m.G0 = c + C
	m.G0 = b + 240
	return
c:
	Fn10017(m, 42, 60800)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	Fn8980(m, b+224, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn10017(m, 42, 60752)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn10017(m, 42, 60712)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	an = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ao
	Fn9024(m, d+80, t, d+16)
	a = m.M
	ab = *(*float64)(unsafe.Add(a, uint32(d)+80))
	i = ab
	goto k
g:
	D = float64(1)
	goto h
i:
	E = D
	goto j
d:
	S = Fn10005(m, i)
	a = m.M
	u = S
	goto l
m:
	F = float64(4)
	goto n
}
func Fn8888(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, l, O, n, P, p, o, q, g, r, s, Q, d, h, t int32
	var R, S, u, v, w, x, y, z, A, B, T, C, c, f, U, V int32
	var W, X int32
	var Y, Z, aa, D, E, ab, i, F, ac float64
	var G, H, I, ad, ae, af, ag, ah, ai, j, aj, ak, al, am, J, an int64
	var ao, K, ap, L, e, k, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE int64
	N = m.G0
	b = N - 240
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l&-129 == 67 {
		goto b
	}
	if l < 6 {
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Y) == 0) != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O != 6 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4680901924663328768
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	if n&-129 == 67 {
		goto c
	}
	if n < 6 {
		goto c
	}
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Z) == 0) != 0 {
		goto c
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	I = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	Fn9303(m, b+224, b+112, b+96, 1083501751)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	p = b + 192
	o = b + 80
	q = 64
	g = b + q
	r = 1
	s = 0
	Q = m.G0
	d = Q - 128
	m.G0 = d
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = j
	h = Fn10106(m, s, 6)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ak
	Fn10112(m, h, s, d+q)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = am
	Fn10112(m, h, r, d+48)
	a = m.M
	J = 2
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = J
	Fn10112(m, h, 2, d+32)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if t != 54 {
		goto f
	}
	aa = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.I32_trunc_sat_f64_u(aa) == 89768 {
		goto g
	}
	D = float64(0)
h:
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if R == 6 {
		goto i
	}
	E = float64(0)
j:
	i = E
k:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto d
	}
	u = base.I32_trunc_sat_f64_s(i)
l:
	if u&1 != 0 {
		goto m
	}
	F = base.F64_convert_i32_s(r)
n:
	*(*float64)(unsafe.Add(a, uint32(d)+112)) = F
	K = 1
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	ap = *(*int64)(unsafe.Add(a, uint32(d)+112))
	*(*int64)(unsafe.Add(a, uint32(d))) = ap
	Fn10112(m, h, 3, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(h)
	m.G0 = d + 128
	ac = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ac))
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	aq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	v = 48
	w = b + v
	x = 32
	y = b + x
	z = 16
	A = b + z
	B = 0
	T = m.G0
	C = 160
	c = T - C
	m.G0 = c
	f = Fn10106(m, B, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = k
	Fn10112(m, f, B, c+96)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = aw
	Fn10112(m, f, 1, c+80)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ay
	Fn10112(m, f, 2, c+64)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aA
	Fn10112(m, f, 3, c+v)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aC
	Fn10112(m, f, 4, c+x)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	Fn10112(m, f, 5, c+z)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	Fn10112(m, f, 6, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 51
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	m.G0 = c + C
	m.G0 = b + 240
	return
c:
	Fn10017(m, 42, 60800)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	Fn8980(m, b+224, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn10017(m, 42, 60752)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn10017(m, 42, 60712)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	an = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ao
	Fn9024(m, d+80, t, d+16)
	a = m.M
	ab = *(*float64)(unsafe.Add(a, uint32(d)+80))
	i = ab
	goto k
g:
	D = float64(1)
	goto h
i:
	E = D
	goto j
d:
	S = Fn10005(m, i)
	a = m.M
	u = S
	goto l
m:
	F = float64(4)
	goto n
}
func Fn9003(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, c, i, q, r, j, d, k, l, n, s, t, u, v int64
	var w, b, x, f, e, y, z, A, o, B, C, D, E, p, F, G int32
	var H int32
	var I float64
	g = 0
	w = m.G0
	b = w - 64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x != 52 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = f + base.I32_trunc_sat_f64_u(I)
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(y) < 2 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(z) {
		goto f
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
a:
	q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B != 6 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D != 0 {
		goto i
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
b:
	l = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	s = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9881(m, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 64
	return
d:
	Fn10017(m, 42, 68624)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(f+A)+8))
	if c == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		o = b + 32
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
g:
	Fn10017(m, 42, 68688)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(f+E)))
	if d == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		p = b + 32
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
c:
	return
}
func Fn9161(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, d, b, Q, k, z, R, S, l, e, A, B, C, T, U, r int32
	var s, t, u, D, ae, f, n, af, ag, ah, E, ai, v, F, g, aj int32
	var ak, al, am, an, G, ao, ap, aq, ar, V, w, H, h, as, at, au int32
	var av, aw, i, o, ax, ay, az, I, aA, x, J, j, aB, aC, aD, aE int32
	var aF, K, aG, aH, aI, aJ, p, W, q, X, L, y, N, O, Y, P int32
	var aK, Z, aa, aL, aM int32
	var aN, c, aO float64
	var aP, aQ, ab, aR, aS, aT, aU, ac, aV, aW int64
	_, _, _, _, _, _ = ag, ao, ar, ay, aG, aJ
	ad = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)))
	b = d + base.I32_trunc_sat_f64_u(aN)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 5 <= uint32(k) {
		goto g
	}
	r = ad
	s = 162
	t = 80
	u = 0
b:
	D = r + t
	if uint32(D) < 8193 {
		goto h
	}
	ae = m.G0
	f = ae - 32
	m.G0 = f
	n = D
e:
	af = *(*int32)(unsafe.Add(a, _consts[71]))
	if af != 0 {
		goto i
	}
	Fn10023(m)
	a = m.M
	goto e
g:
	z = 2
j:
	R = 1
	S = z + R
	if S < z {
		goto k
	}
	l = S
l:
	if R<<(uint(l)%32) < k {
		z = l
		goto j
	}
	e = l & 31
	A = int32(20) << (uint(e) % 32)
	B = base.B2i32(3 < uint32(e))
	C = l | -96
	if 4 <= uint32(e) {
		goto m
	}
	r = 0
	s = C
	t = A
	u = B
	goto b
k:
	l = 2147483647
	goto l
m:
	if 15 < uint32(e) {
		goto n
	}
	c = base.F64_convert_i32_u(int32(5) << (uint(e) % 32))
o:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(c, float64(2.147483648e+09)) != 0 {
		r = base.I32_trunc_sat_f64_s(c)
		s = C
		t = A
		u = B
		goto b
	}
p:
	if base.F64_lt(c, float64(0)) != 0 {
		goto q
	}
	T = 2147483647
r:
	if base.F64_ne(c, c) != 0 {
		goto s
	}
	U = T
t:
	r = U
	s = C
	t = A
	u = B
	goto b
n:
	c = base.F64_convert_i32_s(int32(10) << (uint(e) % 32))
	goto o
q:
	T = -2147483648
	goto r
s:
	U = 0
	goto t
a:
	W = 2147483647
	if uint32(p) < uint32(W) {
		goto u
	}
	q = W
v:
	*(*uint8)(unsafe.Add(a, uint32(d+q)+19)) = uint8(s)
	if k == 0 {
		goto w
	}
	X = 0
	L = Q + 8
	y = X
	N = X
	O = q
x:
	Y = d + O
	P = 8
	aO = *(*float64)(unsafe.Add(a, uint32(d+(L+y&-8))))
	*(*float64)(unsafe.Add(a, uint32(Y+P))) = aO
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+(y+(Q+N&-64))))))
	*(*uint8)(unsafe.Add(a, uint32(Y+17))) = uint8(aK)
	Z = y + 1
	if k != Z {
		L = L + P
		y = Z
		N = N + P
		O = O + 20
		goto x
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(aa)
	if u == aa {
		goto y
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aM = aL | 40
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aM)
y:
	return q
h:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+7)>>3))+uint32(_consts[72]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[73]))))
	H = V * 12
	h = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[74])))
	as = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[75])))
	if uint32(as) <= uint32(h) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[74]))) = h + w
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[76]))
	av = 254
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(h)>>4)))) = uint8(av)
	if w == at {
		p = h
		goto a
	}
	base.MemoryFill(m, d+h, int32(0), w)
	p = h
	goto a
A:
	p = G
	goto a
B:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = ap
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	aS = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(aS) >> 20)
	aq = *(*int32)(unsafe.Add(a, _consts[79]))
	ar = Fn9991(m, aq, 33555012, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = f + 32
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[74]))) = g + v
	ak = *(*int32)(unsafe.Add(a, _consts[76]))
	al = -2
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(g)>>4)))) = uint8(al)
	if v == 0 {
		G = g
		goto c
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, an+g, am, v)
	G = g
	goto c
i:
	ag = 0
	aP = *(*int64)(unsafe.Add(a, _consts[80]))
	aQ = *(*int64)(unsafe.Add(a, _consts[81]))
	ab = aP + aQ
	aR = Fn10050(m)
	a = m.M
	if ab < aR {
		goto D
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, ab)
	a = m.M
D:
	if !(uint32(n) < 8193) {
		ah = Fn10052(m, n, 0)
		a = m.M
		G = ah
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[72]))))
	ai = Fn10048(m, E)
	a = m.M
	if ai == 0 {
		goto B
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[73]))))
	F = E * 12
	g = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[74])))
	aj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[75])))
	if uint32(aj) <= uint32(g) {
		n = v
		goto e
	}
	goto C
z:
	aw = m.G0
	i = aw - 32
	m.G0 = i
	o = w
f:
	ax = *(*int32)(unsafe.Add(a, _consts[71]))
	if ax != 0 {
		goto E
	}
	Fn10023(m)
	a = m.M
	goto f
F:
	p = K
	goto a
G:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = aH
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	aW = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(aW) >> 20)
	aI = *(*int32)(unsafe.Add(a, _consts[79]))
	aJ = Fn9991(m, aI, 33555012, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = i + 32
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[74]))) = j + x
	aC = *(*int32)(unsafe.Add(a, _consts[76]))
	aD = -2
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(j)>>4)))) = uint8(aD)
	if x == 0 {
		K = j
		goto d
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aF+j, aE, x)
	K = j
	goto d
E:
	ay = 0
	aT = *(*int64)(unsafe.Add(a, _consts[80]))
	aU = *(*int64)(unsafe.Add(a, _consts[81]))
	ac = aT + aU
	aV = Fn10050(m)
	a = m.M
	if ac < aV {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, ac)
	a = m.M
I:
	if !(uint32(o) < 8193) {
		az = Fn10052(m, o, 0)
		a = m.M
		K = az
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[72]))))
	aA = Fn10048(m, I)
	a = m.M
	if aA == 0 {
		goto G
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[73]))))
	J = I * 12
	j = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[74])))
	aB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[75])))
	if uint32(aB) <= uint32(j) {
		o = x
		goto f
	}
	goto H
u:
	q = p
	goto v
}
func Fn9296(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var k, c float64
	var d, e, l, n int64
	f = m.G0
	b = f - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 195 {
		h = *(*int32)(unsafe.Add(a, _consts[0]))
		k = *(*float64)(unsafe.Add(a, uint32(l1)))
		i = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(k))))
		if i == 6 {
			d = 195
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
			e = 4644900065679245312
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
			l = *(*int64)(unsafe.Add(a, uint32(l1)))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
			n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
			*(*int64)(unsafe.Add(a, uint32(b))) = e
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
			j = Fn10130(m, b+16, b)
			a = m.M
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
			if j != 0 {
				c = float64(1)
			} else {
				c = float64(0)
			}
			*(*float64)(unsafe.Add(a, uint32(l0))) = c
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
			*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		}
	} else {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	}
	m.G0 = b + 48
	return
}
func Fn9352(m *base.Module) int32 {
	b := m.M
	var p, a, q, r, s, t, u, v, w int32
	var c, d, e, f, g, h, i, x, y, j, k, l, n, z, A, o int64
	var B, C, D, E, F int64
	p = m.G0
	a = p - 304
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	q = *(*int32)(unsafe.Add(b, _consts[82]))
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[82])) = 1
	d = 4680768334000553984
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	Fn9295(m, a+288, a+144)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	g = 4679341167907700736
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g
	h = 4680823309581942784
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	x = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	Fn9136(m, a+224, a+128, a+112, a+96, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 4679341717663514624
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	l = 4680823859337756672
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = l
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = n
	z = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = A
	Fn9136(m, a+224, a+80, a+64, a+48, 10)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = 4645322278144311296
	u = Fn9353(m)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = base.F64_convert_i32_u(u)
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	B = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	Fn9136(m, a+224, a+32, a+16, a, 0)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = a + 304
	return 87776
a:
	return 0
}
func Fn9356(m *base.Module) int32 {
	b := m.M
	var p, a, q, r, s, t, u, v, w int32
	var c, d, e, f, g, h, i, x, y, j, k, l, n, z, A, o int64
	var B, C, D, E, F int64
	p = m.G0
	a = p - 304
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	q = *(*int32)(unsafe.Add(b, _consts[83]))
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[83])) = 1
	d = 4680769983267995648
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	Fn9295(m, a+288, a+144)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	g = 4679187236279812096
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g
	h = 4680834304698220544
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	x = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	Fn9136(m, a+224, a+128, a+112, a+96, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 4679356561070489600
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	l = 4680833754942406656
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = l
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = n
	z = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = A
	Fn9136(m, a+224, a+80, a+64, a+48, 10)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = 4645322278144311296
	u = Fn9357(m)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = base.F64_convert_i32_u(u)
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	B = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	Fn9136(m, a+224, a+32, a+16, a, 0)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = a + 304
	return 87800
a:
	return 0
}
func Fn9480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, f, k, b, C, c, l, D, n, o, E, p, q, F, G int32
	var H, I, J, K, g, L, N, O, h, P, Q, r, R, S, T int32
	var d, e float64
	var s, t, u, v, U, i, w, x, y, z, V, j, W, X, Y int64
	A = l2
	B = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	f = Fn10049(m, B, 0)
	a = m.M
	k = 2147483647
	if uint32(f) < uint32(k) {
		goto g
	}
	b = k
h:
	d = *(*float64)(unsafe.Add(a, uint32(l0)))
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	t = s + -1
	if 3 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto i
	}
	u = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(u) {
		goto j
	}
	v = u
k:
	i = v
d:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	c = C + b
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto c
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto l
	}
	y = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(y) {
		goto m
	}
	z = y
n:
	j = z
e:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	W = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = W
	if f == l {
		goto a
	}
	D = 0
	n = *(*int32)(unsafe.Add(a, _consts[71]))
	if n == D {
		goto a
	}
	o = int32(uint32(b) >> 4)
	if uint32(b) < uint32(n) {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, _consts[86]))
	p = int32(uint32(b) >> 5)
	q = E + p&67108608 + p&224
	X = *(*int64)(unsafe.Add(a, uint32(q)))
	Y = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if X&(int64(1)<<(uint(base.I64_extend_i32_u(o))%64))&(Y^-1) == 0 {
		goto p
	}
o:
	F = *(*int32)(unsafe.Add(a, _consts[87]))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(b)>>9)))) = uint8(G)
p:
	H = *(*int32)(unsafe.Add(a, _consts[76]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+o))))
	switch I + -246 {
	case 0, 2:
		goto a
	default:
	}
	J = 248
	K = *(*int32)(unsafe.Add(a, _consts[88]))
	g = int32(uint32(b) >> 13)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+g))))
	switch L + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
a:
	return b
g:
	b = f
	goto h
b:
	i = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto d
i:
	if base.F64_ge(d, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
s:
	U = Fn9997(m, d)
	a = m.M
	i = U
	goto d
j:
	v = 9221120237041090560
	goto k
c:
	j = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto e
l:
	if base.F64_ge(e, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
t:
	V = Fn9997(m, e)
	a = m.M
	j = V
	goto e
m:
	z = 9221120237041090560
	goto n
f:
	T = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(b)>>4)))) = uint8(J)
	goto a
r:
	if b&8191 != 0 {
		goto a
	}
	goto f
q:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[89]))
	h = O + g*12
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if P&8 == N {
		r = g
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = Q
u:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	S = base.I32_rem_u_s(b-r<<13, R)
	if S == 0 {
		goto f
	}
	goto a
	goto a
}
func Fn9490(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, g, e, q, r, s, h, t, u, v, w, i int32
	var x, y, j, c, k, z, A, f, B, C, D, E, l, d, n, F int64
	var G int64
	var H float64
	o = m.G0
	b = o - 96
	m.G0 = b
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn8769(m, b+80, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*float64)(unsafe.Add(a, uint32(b)+80))
	e = g + base.I32_trunc_sat_f64_u(H)
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(q) < 3 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 2 < uint32(r) {
		goto e
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
a:
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	B = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v != 0 {
		goto g
	}
f:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
b:
	F = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 96
	return
c:
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(g+s)+16))
	if c == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		h = b + 80
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
g:
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+w)))
	if d == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		i = b + 80
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
}
func Fn9505(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, u, b, f, v, d, e, g, h, i, w, c, x, y, z int32
	var j, k, l, A, B, C, n, o, p, D, E, F, q, G, H, I int64
	var r, J, s int64
	var K, L, N float64
	t = 0
	u = m.G0
	b = u - 224
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	d = Fn10049(m, v, 7)
	a = m.M
	e = f + d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = 281474976841728
	g = d + 16
	h = 2147483647
	if uint32(g) < uint32(h) {
		goto b
	}
	i = h
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(d)
	j = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn9183(m, b+192, b+128, b+112, b+96, 344506837)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = f + l1
	K = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = K
	n = 4662782522793394176
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn9183(m, b+144, b+80, b+64, b+48, 931225541)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = L
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	Fn9167(m, b+144, b+32, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = N
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn9506(m, b+144, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 224
	return
b:
	i = g
	goto c
a:
	return
}
func Fn9638(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, y, S, T, r, U, V, g, z, s, e, A, B, C, d int32
	var t, l, u, D, E, h, i, F, n, G, W, o, p, j, H, I int32
	var k, v, J, K, w, L, N, O, x int32
	var P, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, q, f, c, aj, Q float64
	R = m.G0
	b = R - 64
	m.G0 = b
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 195 {
		goto j
	}
	if y != 67 {
		goto k
	}
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Fn9619(m, b+48, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
l:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ae
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = F + base.I32_trunc_sat_f64_u(ai)
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if G != -1 {
		x = G
		goto f
	}
	q = float64(0)
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	p = *(*int32)(unsafe.Add(a, uint32(F+(W-o)+-4)))
	if p < 0 {
		c = q
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= j {
		goto m
	}
	k = 1
c:
	v = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if -1 < v {
		goto n
	}
	if p < o {
		c = q
		goto a
	}
	f = base.F64_floor(base.F64_div(base.F64_convert_i32_s(p-o), base.F64_convert_i32_u(k)))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto g
	}
	w = base.I32_trunc_sat_f64_s(f)
o:
	if w < 0 {
		c = q
		goto a
	}
	L = w
p:
	c = base.F64_convert_i32_u(L)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto h
	}
	x = base.I32_trunc_sat_f64_s(c)
f:
	if x != 0 {
		goto q
	}
	Q = float64(0)
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 64
	return
j:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	r = b + 32
	U = 0
	V = m.G0
	g = V - 16
	m.G0 = g
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*float64)(unsafe.Add(a, uint32(r)))
	s = base.I32_trunc_sat_f64_u(ah)
	e = *(*int32)(unsafe.Add(a, uint32(z+s)))
	if e < 1 {
		h = U
		i = e
		goto b
	}
	A = 2147483647
	if uint32(s) < uint32(A) {
		goto s
	}
	B = A
t:
	C = B + z
	d = 0
u:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(C+4+d))))
	if uint32(t+-9) < 5 {
		goto d
	}
	if t == 32 {
		goto d
	}
	if t == 160 {
		goto d
	}
	if e <= d {
		h = d
		i = e
		goto b
	}
	l = e
v:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(C+3+l))))
	if uint32(u+-9) < 5 {
		goto i
	}
	if u == 160 {
		goto i
	}
	if u != 32 {
		h = d
		i = l
		goto b
	}
i:
	D = l + -1
	if d < D {
		l = D
		goto v
	}
	h = d
	i = d
b:
	ab = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ac
	Fn9529(m, b+48, g, h, i)
	a = m.M
	m.G0 = g + 16
	goto l
k:
	Fn10017(m, 42, 144)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
s:
	B = s
	goto t
w:
	h = e
	i = e
	goto b
d:
	E = d + 1
	if e != E {
		d = E
		goto u
	}
	goto w
m:
	if !(85 <= uint32(j)) {
		k = 2
		goto c
	}
	if !(87 <= uint32(j)) {
		k = 4
		goto c
	}
	if j == 90 {
		goto x
	}
	H = 8
y:
	if j == 89 {
		goto z
	}
	I = H
A:
	k = I
	goto c
x:
	H = 4
	goto y
z:
	I = 2
	goto A
g:
	if base.F64_lt(f, float64(0)) != 0 {
		goto B
	}
	J = 2147483647
C:
	if base.F64_ne(f, f) != 0 {
		goto D
	}
	K = J
E:
	w = K
	goto o
n:
	if v*k+o <= p {
		L = v
		goto p
	}
	c = q
	goto a
B:
	J = -2147483648
	goto C
D:
	K = 0
	goto E
h:
	if base.F64_lt(c, float64(0)) != 0 {
		goto F
	}
	N = 2147483647
G:
	if base.F64_ne(c, c) != 0 {
		goto H
	}
	O = N
I:
	x = O
	goto f
F:
	N = -2147483648
	goto G
H:
	O = 0
	goto I
q:
	af = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	aj = Fn10140(m, b, 1)
	a = m.M
	Q = aj
	goto r
}
func Fn9714(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, d, k, l, n, e, o, p, q, r, s int32
	var c, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int64
	var I, f, J int64
	var K float64
	g = m.G0
	a = g - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(h-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = u
	v = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = v
	w = *(*int64)(unsafe.Add(b, _consts[92]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = w
	Fn9677(m, a+176, a+112, a+96)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = Fn10106(m, 0, 2)
	b = m.M
	x = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = y
	Fn10157(m, a+128, a+80, 1141408, 6343872)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)+136))
	if l != 0 {
		goto d
	}
	K = *(*float64)(unsafe.Add(b, uint32(a)+128))
	if base.I32_trunc_sat_f64_u(K) == 0 {
		goto c
	}
d:
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = A
	Fn10157(m, a+160, a+64, 1141408, 6343944)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
	e = 0
	o = Fn10129(m, a+48, e, e)
	b = m.M
	if o != 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = E
	Fn10157(m, a+144, a+32, 1141408, 6344016)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = G
e:
	H = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = I
	q = 0
	Fn10112(m, d, q, a+16)
	b = m.M
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, uint32(r+d))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = base.F64_convert_i32_u(d)
	f = 72
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
	J = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	Fn9675(m, l0, a)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
c:
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = 4697533790380097536
	goto e
}
func Fn9715(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, d, k, l, n, e, o, p, q, r, s int32
	var c, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int64
	var I, f, J int64
	var K float64
	g = m.G0
	a = g - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(h-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = u
	v = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = v
	w = *(*int64)(unsafe.Add(b, _consts[92]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = w
	Fn9677(m, a+176, a+112, a+96)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = Fn10106(m, 0, 2)
	b = m.M
	x = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = y
	Fn10157(m, a+128, a+80, 1141416, 6344088)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)+136))
	if l != 0 {
		goto d
	}
	K = *(*float64)(unsafe.Add(b, uint32(a)+128))
	if base.I32_trunc_sat_f64_u(K) == 0 {
		goto c
	}
d:
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = A
	Fn10157(m, a+160, a+64, 1141416, 6344160)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
	e = 0
	o = Fn10129(m, a+48, e, e)
	b = m.M
	if o != 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = E
	Fn10157(m, a+144, a+32, 1141416, 6344232)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = G
e:
	H = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = I
	q = 0
	Fn10112(m, d, q, a+16)
	b = m.M
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, uint32(r+d))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = base.F64_convert_i32_u(d)
	f = 72
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
	J = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	Fn9675(m, l0, a)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
c:
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = 4697535130409893888
	goto e
}
func Fn9717(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, d, k, l, n, e, o, p, q, r, s int32
	var c, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int64
	var I, f, J int64
	var K float64
	g = m.G0
	a = g - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(h-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = u
	v = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = v
	w = *(*int64)(unsafe.Add(b, _consts[92]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = w
	Fn9677(m, a+176, a+112, a+96)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = Fn10106(m, 0, 2)
	b = m.M
	x = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = y
	Fn10157(m, a+128, a+80, 1141456, 6344880)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)+136))
	if l != 0 {
		goto d
	}
	K = *(*float64)(unsafe.Add(b, uint32(a)+128))
	if base.I32_trunc_sat_f64_u(K) == 0 {
		goto c
	}
d:
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = A
	Fn10157(m, a+160, a+64, 1141456, 6344952)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
	e = 0
	o = Fn10129(m, a+48, e, e)
	b = m.M
	if o != 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = E
	Fn10157(m, a+144, a+32, 1141456, 6345024)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = G
e:
	H = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = I
	q = 0
	Fn10112(m, d, q, a+16)
	b = m.M
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, uint32(r+d))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = base.F64_convert_i32_u(d)
	f = 72
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
	J = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	Fn9675(m, l0, a)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
c:
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = 4697657657236914176
	goto e
}
