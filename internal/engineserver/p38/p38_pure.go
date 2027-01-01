package p38

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p37"
	"math"
	"unsafe"
)

func Fn24(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l int32
	var n, o float64
	var f, g, p, q int64
	h = m.G0
	b = h - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+64)) < 131073 {
		goto a
	}
	Fn474(m, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = n
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	o = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = o
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	Fn1301(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
}
func Fn25(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, c, d, e int32
	var f, g, l, n, o, p int64
	var q float64
	h = m.G0
	b = h - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+48)) < 131073 {
		goto a
	}
	Fn474(m, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	o = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
f:
	m.G0 = b + 2096
	return
c:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
}
func Fn40(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h, i, c int64
	d = m.G0
	b = d - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-b) < 131073 {
		goto a
	}
	Fn474(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
d:
	m.G0 = b + 2048
	return
b:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn42(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, f, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v int64
	var w, x float64
	g = m.G0
	b = g - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+48)) < 131073 {
		goto a
	}
	Fn474(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2768)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	w = *(*float64)(unsafe.Add(a, uint32(f)+2760))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = w
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == j {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
f:
	m.G0 = b + 2096
	return
c:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn62(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h, i, c int64
	d = m.G0
	b = d - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-b) < 131073 {
		goto a
	}
	Fn474(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
d:
	m.G0 = b + 2048
	return
b:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn68(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h, c, i int32
	var j float64
	var d, k int64
	e = m.G0
	a = e - 2080
	m.G0 = a
	if 33030144 <= uint32(a+32) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(f-(a+32)) < 131073 {
		goto a
	}
	Fn474(m, a+32)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	c = h + l1
	j = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+16)) = j
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	k = *(*int64)(unsafe.Add(b, uint32(a)+16))
	*(*int64)(unsafe.Add(b, uint32(a))) = k
	Fn2110(m, l0, a, 74376, 1248696)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 2080
		return
	}
b:
	return
}
func Fn73(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, t, u, v, f, g, e, d, w, x, y, z, b, A int32
	var h, B, i, C, j, D, k, E, l, n, F, G, H, I, o, J int32
	var p int32
	var K float64
	var q, L, N int64
	r = m.G0
	c = r - 2048
	m.G0 = c
	if 33030144 <= uint32(c) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-c) < 131073 {
		goto b
	}
	Fn474(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
b:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	f = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[3]))))
	e = f * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	if uint32(w) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))) = d + g
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = 37
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(d)>>4)))) = uint8(y)
	b = d
e:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(A+b))) = u
	h = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	i = B + b + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(h)
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(C+b)+4)) = 1
	j = v + b
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = K
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto a
	}
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	if k == D {
		goto a
	}
	if uint32(b) < uint32(k) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	l = int32(uint32(b) >> 5)
	n = E + l&134217472 + l&224
	L = *(*int64)(unsafe.Add(a, uint32(n)))
	N = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if L&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(N^-1) == 0 {
		goto a
	}
f:
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(b)>>9)))) = uint8(G)
a:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	o = Fn1981(m, H, 6)
	a = m.M
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	p = o + J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 419
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	m.G0 = c + 2048
	return
c:
	return
d:
	z = Fn2003(m, g, 37)
	a = m.M
	b = z
	goto e
}
func Fn74(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, p, q, c, r int32
	var f, d, s, t, u int64
	var g, h, i, j, e float64
	k = m.G0
	b = k - 2064
	m.G0 = b
	if 33030144 <= uint32(b+16) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+16)) < 131073 {
		goto c
	}
	Fn474(m, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
c:
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(f+-1) {
		goto e
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) != 1 {
		goto a
	}
f:
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2064
	return
d:
	return
a:
	Fn2001(m, 42, 107584)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if f == 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	if d != 1 {
		goto g
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)))
	j = float64(0)
	c = base.F64_gt(i, j) | base.F64_lt(i, j)
b:
	if c != 0 {
		goto f
	}
	goto a
g:
	e = *(*float64)(unsafe.Add(a, uint32(b)))
	if d&-129 == 67 {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[0]))
		q = *(*int32)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(e))))
		c = base.B2i32(q != o)
		goto b
	}
	if d == 4 {
		c = base.F64_ne(e, float64(0))
		goto b
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(e) != 0)
	goto b
}
func Fn77(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h, i, c int64
	d = m.G0
	b = d - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-b) < 131073 {
		goto a
	}
	Fn474(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
d:
	m.G0 = b + 2048
	return
b:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, l, f, n, c, d, e int32
	var o, p, q, r, s, t, u, v, w int64
	var x, y float64
	g = m.G0
	b = g - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+48)) < 131073 {
		goto a
	}
	Fn474(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn98(m, b+32, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	f = l + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	x = *(*float64)(unsafe.Add(a, uint32(f)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = x
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == k {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(y) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	t = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
f:
	m.G0 = b + 2096
	return
b:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto f
}
func Fn110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, f, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v int64
	var w, x float64
	g = m.G0
	b = g - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+48)) < 131073 {
		goto a
	}
	Fn474(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2784)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	w = *(*float64)(unsafe.Add(a, uint32(f)+2776))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = w
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == j {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
f:
	m.G0 = b + 2096
	return
c:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn119(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h, i, c int64
	d = m.G0
	b = d - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-b) < 131073 {
		goto a
	}
	Fn474(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
d:
	m.G0 = b + 2048
	return
b:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn133(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h, i, c int64
	d = m.G0
	b = d - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-b) < 131073 {
		goto a
	}
	Fn474(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
d:
	m.G0 = b + 2048
	return
b:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, d, e int32
	var j, k, l, n, o, p, q, r int64
	var s float64
	f = m.G0
	b = f - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+32)) < 131073 {
		goto a
	}
	Fn474(m, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	o = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
f:
	m.G0 = b + 2080
	return
c:
	return
d:
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto f
}
func Fn149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i int32
	var j float64
	var d, k int64
	e = m.G0
	b = e - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(f-(b+32)) < 131073 {
		goto a
	}
	Fn474(m, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = j
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	k = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	Fn1999(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, p, q, c, r, d, s, e, f, t, u, v, g, w int32
	var h, i, x, y, z int32
	var A, B float64
	var j, C, D, k, E, F, G, H, l int64
	n = m.G0
	b = n - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-b) < 131073 {
		goto c
	}
	Fn474(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	c = q + l1
	A = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = A
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto a
	}
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	if d == r {
		goto a
	}
	if uint32(l1) < uint32(d) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	e = int32(uint32(l1) >> 5)
	f = s + e&134217472 + e&224
	C = *(*int64)(unsafe.Add(a, uint32(f)))
	D = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if C&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(D^-1) == 0 {
		goto a
	}
e:
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(t+int32(uint32(l1)>>9)))) = uint8(u)
a:
	B = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = B
	k = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto b
	}
	v = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	if g == v {
		goto b
	}
	if uint32(l1) < uint32(g) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	h = int32(uint32(l1) >> 5)
	i = w + h&134217472 + h&224
	E = *(*int64)(unsafe.Add(a, uint32(i)))
	F = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if E&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(F^-1) == 0 {
		goto b
	}
f:
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(l1)>>9)))) = uint8(y)
b:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto g
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
h:
	m.G0 = b + 2048
	return
d:
	return
g:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto h
}
func Fn177(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h, c, i int32
	var j float64
	var d, k int64
	e = m.G0
	a = e - 2080
	m.G0 = a
	if 33030144 <= uint32(a+32) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(f-(a+32)) < 131073 {
		goto a
	}
	Fn474(m, a+32)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	c = h + l1
	j = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+16)) = j
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	k = *(*int64)(unsafe.Add(b, uint32(a)+16))
	*(*int64)(unsafe.Add(b, uint32(a))) = k
	Fn2110(m, l0, a, 75792, 1248624)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 2080
		return
	}
b:
	return
}
func Fn178(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, g, h int32
	var c, i, j, k, l, d int64
	e = m.G0
	a = e - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(f-(a+80)) < 131073 {
		goto a
	}
	Fn474(m, a+80)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	i = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	k = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = k
	l = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	Fn1300(m, a+48, a+32, a+16, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		d = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d
		*(*int64)(unsafe.Add(b, uint32(l0))) = d
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn182(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h, i, c int64
	d = m.G0
	b = d - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-b) < 131073 {
		goto a
	}
	Fn474(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
d:
	m.G0 = b + 2048
	return
b:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h, i, c int64
	d = m.G0
	b = d - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-b) < 131073 {
		goto a
	}
	Fn474(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
d:
	m.G0 = b + 2048
	return
b:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn194(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h, i, c int64
	d = m.G0
	b = d - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-b) < 131073 {
		goto a
	}
	Fn474(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
d:
	m.G0 = b + 2048
	return
b:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i int32
	var c, d, e, j, k, l, n int64
	var o float64
	f = m.G0
	b = f - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+32)) < 131073 {
		goto a
	}
	Fn474(m, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d == c {
		goto e
	}
	if d != 7 {
		goto c
	}
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(o) != 0 {
		goto c
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
d:
	m.G0 = b + 2080
	return
b:
	return
c:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn1301(m, l0, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn220(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h, c, i int32
	var j float64
	var d, k int64
	e = m.G0
	a = e - 2080
	m.G0 = a
	if 33030144 <= uint32(a+32) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(f-(a+32)) < 131073 {
		goto a
	}
	Fn474(m, a+32)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	c = h + l1
	j = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+16)) = j
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	k = *(*int64)(unsafe.Add(b, uint32(a)+16))
	*(*int64)(unsafe.Add(b, uint32(a))) = k
	Fn2110(m, l0, a, 74304, 1248552)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 2080
		return
	}
b:
	return
}
func Fn278(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, n, e, f, o, p int32
	var q, r, s int64
	var t float64
	g = m.G0
	b = g - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-b) < 131073 {
		goto a
	}
	Fn474(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2448)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	t = *(*float64)(unsafe.Add(a, uint32(c)+2440))
	*(*float64)(unsafe.Add(a, uint32(l0))) = t
	l = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2448)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+2440)) = 0
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	if d == j {
		goto b
	}
	if uint32(l1) < uint32(d) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	e = int32(uint32(l1) >> 5)
	f = n + e&134217472 + e&224
	r = *(*int64)(unsafe.Add(a, uint32(f)))
	s = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if r&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(s^-1) == 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(o+int32(uint32(l1)>>9)))) = uint8(p)
b:
	m.G0 = b + 2048
	return
c:
	return
}
func Fn326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f int32
	var g, h, i, j int64
	c = m.G0
	b = c - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(d-(b+48)) < 131073 {
		goto a
	}
	Fn474(m, b+48)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn150(m, b+32, l1, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
		m.G0 = b + 2096
		return
	}
b:
	return
}
func Fn343(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h, i, c int64
	d = m.G0
	b = d - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-b) < 131073 {
		goto a
	}
	Fn474(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
d:
	m.G0 = b + 2048
	return
b:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, d, e int32
	var j, k, l, n, o, p, q, r int64
	var s float64
	f = m.G0
	b = f - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+32)) < 131073 {
		goto a
	}
	Fn474(m, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	o = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
f:
	m.G0 = b + 2080
	return
c:
	return
d:
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto f
}
func Fn355(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, c, d, e int32
	var f, g, l, n, o, p int64
	var q float64
	h = m.G0
	b = h - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+48)) < 131073 {
		goto a
	}
	Fn474(m, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	o = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
f:
	m.G0 = b + 2096
	return
c:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
}
func Fn359(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h, i, c int64
	d = m.G0
	b = d - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-b) < 131073 {
		goto a
	}
	Fn474(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
d:
	m.G0 = b + 2048
	return
b:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, f, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v int64
	var w, x float64
	g = m.G0
	b = g - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+48)) < 131073 {
		goto a
	}
	Fn474(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	w = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = w
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == j {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
f:
	m.G0 = b + 2096
	return
c:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn390(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j int32
	var c, d, e, f, k, l int64
	g = m.G0
	a = g - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+80)) < 131073 {
		goto a
	}
	Fn474(m, a+80)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	c = 7
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	e = 4678805705744973824
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	k = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = k
	l = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	Fn1011(m, l0, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn412(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h, i, c int64
	d = m.G0
	b = d - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-b) < 131073 {
		goto a
	}
	Fn474(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
d:
	m.G0 = b + 2048
	return
b:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn419(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h, i, c int64
	d = m.G0
	b = d - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-b) < 131073 {
		goto a
	}
	Fn474(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
d:
	m.G0 = b + 2048
	return
b:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, p, q, c, r, d, s, e, f, t, u, v, g, w int32
	var h, i, x, y, z int32
	var A, B float64
	var j, C, D, k, E, F, G, H, l int64
	n = m.G0
	b = n - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-b) < 131073 {
		goto c
	}
	Fn474(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	c = q + l1
	A = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = A
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto a
	}
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	if d == r {
		goto a
	}
	if uint32(l1) < uint32(d) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	e = int32(uint32(l1) >> 5)
	f = s + e&134217472 + e&224
	C = *(*int64)(unsafe.Add(a, uint32(f)))
	D = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if C&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(D^-1) == 0 {
		goto a
	}
e:
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(t+int32(uint32(l1)>>9)))) = uint8(u)
a:
	B = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = B
	k = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto b
	}
	v = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	if g == v {
		goto b
	}
	if uint32(l1) < uint32(g) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	h = int32(uint32(l1) >> 5)
	i = w + h&134217472 + h&224
	E = *(*int64)(unsafe.Add(a, uint32(i)))
	F = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if E&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(F^-1) == 0 {
		goto b
	}
f:
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(l1)>>9)))) = uint8(y)
b:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto g
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
h:
	m.G0 = b + 2048
	return
d:
	return
g:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto h
}
func Fn441(m *base.Module, l0 float64, l1 int32) float64 {
	var c, d, a float64
	var e, f, g, h, b int32
	if l1 < 1024 {
		if -1023 < l1 {
			a = l0
			b = l1
		} else {
			d = base.F64_mul(l0, float64(2.004168360008973e-292))
			if uint32(l1) <= 4294965304 {
				g = -2960
				if uint32(g) < uint32(l1) {
					h = l1
				} else {
					h = g
				}
				a = base.F64_mul(d, float64(2.004168360008973e-292))
				b = h + 1938
			} else {
				a = d
				b = l1 + 969
			}
		}
	} else {
		c = base.F64_mul(l0, float64(8.98846567431158e+307))
		if 2047 <= uint32(l1) {
			e = 3069
			if uint32(l1) < uint32(e) {
				f = l1
			} else {
				f = e
			}
			a = base.F64_mul(c, float64(8.98846567431158e+307))
			b = f + -2046
		} else {
			a = c
			b = l1 + -1023
		}
	}
	return base.F64_mul(a, base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023)<<52))
}
func Fn444(m *base.Module, l0 int32, l1 int32) int32 {
	l := m.M
	var a, e, n, c, b, o, f, g, h, i, j int32
	var k, d int64
	a = 0
a:
	e = a + 1
	n = int32(*(*uint8)(unsafe.Add(l, uint32(l0+a))))
	if n != 0 {
		a = e
		goto a
	}
	j = 0
	c = a + j
	if l1 == j {
		i = c
		goto b
	}
	if e == 1 {
		d = 0
		goto c
	}
	b = 0
d:
	o = int32(*(*uint8)(unsafe.Add(l, uint32(l0+b))))
	if o != l1&255 {
		goto e
	}
	g = b
	k = 4294967296
f:
	d = k | base.I64_extend_i32_u(g)
c:
	if d&4294967296 == 0 {
		goto g
	}
	h = base.I32_wrap_i64(d)
h:
	i = h
b:
	return l0 + i
i:
	g = 0
	k = 0
	goto f
e:
	f = b + 1
	if c != f {
		b = f
		goto d
	}
	goto i
g:
	h = c
	goto h
}
func Fn447(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, h, q, i, c, j, r, d, s, f, t, k, l, n, o, p int32
	var g, a int64
	b = 0
b:
	h = b + 1
	q = int32(*(*uint8)(unsafe.Add(e, uint32(l0+b))))
	if q != 0 {
		b = h
		goto b
	}
	o = 0
	i = b + o
	c = o
c:
	j = c + 1
	r = int32(*(*uint8)(unsafe.Add(e, uint32(l1+c))))
	if r != 0 {
		c = j
		goto c
	}
	g = 0
	if h == 1 {
		a = g
		goto a
	}
	if j == 1 {
		a = g
		goto a
	}
	p = 0
	d = p
d:
	s = int32(*(*uint8)(unsafe.Add(e, uint32(l0+d))))
	f = 0
e:
	t = int32(*(*uint8)(unsafe.Add(e, uint32(l1+f))))
	if s&255 == t {
		goto f
	}
	k = f + 1
	if c+p == k {
		goto g
	}
	f = k
	goto e
a:
	if a&4294967296 == 0 {
		goto h
	}
	n = base.I32_wrap_i64(a)
i:
	return n
j:
	a = g
	goto a
g:
	l = d + 1
	if i != l {
		d = l
		goto d
	}
	goto j
f:
	a = base.I64_extend_i32_u(d) | 4294967296
	goto a
h:
	n = i
	goto i
}
func Fn449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, e, f, a, g, h, d, i, j, k, l, n, o int32
	if l0 == l1 {
		return 0
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if c == e {
		goto a
	}
	j = 0
	k = c
	l = e
b:
	if uint32(l2) <= uint32(j) {
		o = 0
		goto c
	}
	if uint32(k) < uint32(l) {
		goto d
	}
	n = 1
e:
	o = n
c:
	return o
a:
	f = 1
	a = 0
	g = c
f:
	if g&255 != 0 {
		goto g
	}
	return 0
h:
	j = h
	k = d
	l = i
	goto b
g:
	if !(uint32(a) < uint32(l2)) {
		return 0
	}
	h = a + 1
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0+f+a))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1+f+a))))
	if d == i {
		a = h
		g = d
		goto f
	}
	goto h
d:
	n = -1
	goto e
}
func Fn460(m *base.Module, l0 float64, l1 int32) float64 {
	j := m.M
	var e, f, g, h, d, b int32
	var a, i, c int64
	if base.F64_eq(l0, l0) != 0 {
		e = 0
		a = base.I64_reinterpret_f64(l0)
		f = base.I32_wrap_i64(int64(uint64(a) >> 52))
		g = 2047
		h = f & g
		if h == g {
			b = e
			c = a
		} else {
			if h != 0 {
				b = f&2047 + -1022
				c = a&-9218868437227405313 | 4602678819172646912
			} else {
				if a&4503599627370495 == 0 {
					b = e
					c = a
				} else {
					d = base.I32_wrap_i64(base.I64_clz(a << 12))
					if uint32(d&63) < 51 {
						i = a << (uint(base.I64_extend_i32_u(d+1)) % 64) & 4503599627370495
					} else {
						i = 0
					}
					b = -1022 - d
					c = a&int64(-9223372036854775807-1) | i | 4602678819172646912
				}
			}
		}
		*(*int32)(unsafe.Add(j, uint32(l1))) = b
		return base.F64_reinterpret_i64(c)
	}
	*(*int32)(unsafe.Add(j, uint32(l1))) = 0
	return l0
}
func Fn461(m *base.Module, l0 float64) float64 {
	q := m.M
	var K, a, L, N, r, s, O, c, w, P, e, Q, R, S, g, T float64
	var x, U, y, V, b, W, X, d, aq, Y, Z, aa, ab, ac, i, j float64
	var ad, ae, ar, t, u, af, z, as, ag, ah, ai, aj, ak, k, l, al float64
	var am, at, v, n float64
	var A, au, B, h, an, C, f, D, E, F, G, H, I int32
	var J, ao, o, ap, p int64
	K = float64(1)
	if base.F64_eq(l0, float64(0)) != 0 {
		z = K
		goto d
	}
	a = base.F64_abs(l0)
	A = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if 1072049729 < uint32(A) {
		goto i
	}
	if uint32(A) < 1045430272 {
		z = K
		goto d
	}
	au = m.G0
	B = au - 16
	m.G0 = B
	if base.F64_eq(a, a) != 0 {
		goto j
	}
	b = math.Float64frombits(uint64(0x7ff8000000000000))
a:
	m.G0 = B + 16
	W = float64(1)
	X = base.F64_add(b, W)
	return base.F64_add(base.F64_div(base.F64_mul(b, b), base.F64_add(X, X)), W)
k:
	if base.F64_ne(a, a) != 0 {
		v = a
		goto b
	}
	ap = base.I64_reinterpret_f64(a)
	G = base.I32_wrap_i64(int64(uint64(ap) >> 63))
	p = int64(uint64(ap)>>32) & 2147483647
	if 1082532650 < uint64(p) {
		goto l
	}
	if uint64(p) <= 1071001154 {
		goto m
	}
	if uint64(p) <= 1072734898 {
		goto n
	}
o:
	as = *(*float64)(unsafe.Add(q, uint32(G<<3)+uint32(_consts[11])))
	H = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), as))
p:
	ag = base.F64_convert_i32_s(H)
	ah = base.F64_add(a, base.F64_mul(ag, float64(-0.6931471803691238)))
	ai = base.F64_mul(ag, float64(1.9082149292705877e-10))
	aj = ah
	I = H
	ak = ai
	k = base.F64_sub(ah, ai)
q:
	l = base.F64_mul(k, k)
	al = base.F64_sub(k, base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	am = base.F64_add(base.F64_add(aj, base.F64_sub(base.F64_div(base.F64_mul(k, al), base.F64_sub(float64(2), al)), ak)), float64(1))
	if I == 0 {
		v = am
		goto b
	}
	at = Fn2137(m, am, I)
	q = m.M
	n = at
e:
	return base.F64_mul(base.F64_add(n, base.F64_div(float64(1), n)), float64(0.5))
d:
	return z
i:
	if uint32(A) < 1082535490 {
		goto k
	}
	d = base.F64_add(a, float64(-1416.0996898839683))
	if base.F64_ne(d, d) != 0 {
		t = d
		goto c
	}
	ao = base.I64_reinterpret_f64(d)
	D = base.I32_wrap_i64(int64(uint64(ao) >> 63))
	o = int64(uint64(ao)>>32) & 2147483647
	if 1082532650 < uint64(o) {
		goto r
	}
	if uint64(o) <= 1071001154 {
		goto s
	}
	if uint64(o) <= 1072734898 {
		goto t
	}
u:
	aq = *(*float64)(unsafe.Add(q, uint32(D<<3)+uint32(_consts[11])))
	E = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d, float64(1.4426950408889634)), aq))
v:
	Y = base.F64_convert_i32_s(E)
	Z = base.F64_add(d, base.F64_mul(Y, float64(-0.6931471803691238)))
	aa = base.F64_mul(Y, float64(1.9082149292705877e-10))
	ab = Z
	F = E
	ac = aa
	i = base.F64_sub(Z, aa)
w:
	j = base.F64_mul(i, i)
	ad = base.F64_sub(i, base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	ae = base.F64_add(base.F64_add(ab, base.F64_sub(base.F64_div(base.F64_mul(i, ad), base.F64_sub(float64(2), ad)), ac)), float64(1))
	if F == 0 {
		t = ae
		goto c
	}
	ar = Fn2137(m, ae, F)
	q = m.M
	u = ar
f:
	af = float64(2.247116418577895e+307)
	z = base.F64_mul(base.F64_mul(u, af), af)
	goto d
j:
	L = float64(-1)
	if base.F64_eq(a, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		b = L
		goto a
	}
	J = base.I64_reinterpret_f64(a)
	h = base.I32_wrap_i64(int64(uint64(J)>>32)) & 2147483647
	if 1078159481 < uint32(h) {
		goto x
	}
	if uint32(h) <= 1071001154 {
		goto y
	}
	if 1072734898 <= uint32(h) {
		goto g
	}
	if J <= -1 {
		goto z
	}
	r = base.F64_add(a, float64(-0.6931471803691238))
	C = 1
	s = float64(1.9082149292705877e-10)
h:
	O = base.F64_sub(r, s)
	c = O
	f = C
	w = base.F64_sub(base.F64_sub(r, O), s)
A:
	P = base.F64_mul(c, float64(0.5))
	e = base.F64_mul(c, P)
	Q = base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	R = base.F64_sub(float64(3), base.F64_mul(P, Q))
	S = base.F64_mul(e, base.F64_div(base.F64_sub(Q, R), base.F64_sub(float64(6), base.F64_mul(c, R))))
	if f != 0 {
		goto B
	}
	b = base.F64_sub(c, base.F64_sub(base.F64_mul(c, S), e))
	goto a
C:
	if uint32(h) <= 1048575 {
		goto D
	}
	b = a
	goto a
z:
	r = base.F64_add(a, float64(0.6931471803691238))
	C = -1
	s = float64(-1.9082149292705877e-10)
	goto h
g:
	an = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	N = base.F64_convert_i32_s(an)
	r = base.F64_add(a, base.F64_mul(N, float64(-0.6931471803691238)))
	C = an
	s = base.F64_mul(N, float64(1.9082149292705877e-10))
	goto h
y:
	if uint32(h) < 1016070144 {
		goto C
	}
	c = a
	f = 0
	w = float64(0)
	goto A
x:
	if !(uint32(h) <= 2146435072) {
		b = a
		goto a
	}
	if J < 0 {
		b = L
		goto a
	}
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto g
	}
	b = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a
D:
	*(*float32)(unsafe.Add(q, uint32(B)+12)) = base.F32_demote_f64(a)
	b = a
	goto a
B:
	g = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(S, w)), w), e)
	switch f + 1 {
	case 0:
		goto E
	default:
	case 2:
		goto F
	}
	x = base.F64_reinterpret_i64(base.I64_extend_i32_u(f+1023) << 52)
	if 56 < uint32(f) {
		goto G
	}
	U = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-f) << 52)
	if 19 < uint32(f) {
		goto H
	}
	b = base.F64_mul(base.F64_add(base.F64_sub(float64(1), U), base.F64_sub(c, g)), x)
	goto a
I:
	b = base.F64_mul(base.F64_sub(g, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
F:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto I
	}
	T = base.F64_sub(c, g)
	b = base.F64_add(base.F64_add(T, T), float64(1))
	goto a
E:
	b = base.F64_add(base.F64_mul(base.F64_sub(c, g), float64(0.5)), float64(-0.5))
	goto a
G:
	y = base.F64_add(base.F64_sub(c, g), float64(1))
	if f == 1024 {
		goto J
	}
	V = base.F64_mul(y, x)
K:
	b = base.F64_add(V, float64(-1))
	goto a
H:
	b = base.F64_mul(base.F64_add(base.F64_sub(c, base.F64_add(g, U)), float64(1)), x)
	goto a
J:
	V = base.F64_mul(base.F64_add(y, y), float64(8.98846567431158e+307))
	goto K
c:
	u = t
	goto f
L:
	t = base.F64_add(d, float64(1))
	goto c
t:
	E = D ^ 1 - D
	goto v
s:
	if uint64(o) <= 1043333120 {
		goto L
	}
	ab = d
	F = 0
	ac = float64(0)
	i = d
	goto w
r:
	if 2146435072 < uint64(o) {
		t = d
		goto c
	}
	if base.F64_gt(d, float64(709.782712893384)) != 0 {
		u = math.Float64frombits(uint64(0x7ff0000000000000))
		goto f
	}
	if base.F64_lt(d, float64(-745.1332191019411)) == 0 {
		goto u
	}
	u = float64(0)
	goto f
b:
	n = v
	goto e
M:
	v = base.F64_add(a, float64(1))
	goto b
n:
	H = G ^ 1 - G
	goto p
m:
	if uint64(p) <= 1043333120 {
		goto M
	}
	aj = a
	I = 0
	ak = float64(0)
	k = a
	goto q
l:
	if 2146435072 < uint64(p) {
		v = a
		goto b
	}
	if base.F64_gt(a, float64(709.782712893384)) != 0 {
		n = math.Float64frombits(uint64(0x7ff0000000000000))
		goto e
	}
	if base.F64_lt(a, float64(-745.1332191019411)) == 0 {
		goto o
	}
	n = float64(0)
	goto e
}
func Fn469(m *base.Module, l0 int32) {
	a := m.M
	var d int64
	var e, b, c, f, g, k, h, i, j, l int32
	if l0 == 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	e = int32(1) << (uint(base.I32_wrap_i64(d)) % 32)
	b = l0 - e
	c = int32(int64(base.I32_wrap_i64(int64(uint64(d)>>5))) + int64(e))
	if 32768 < uint32(c+4) {
		goto b
	}
	f = 32 - base.I32_clz(c+3)
	g = f & 65535 << 2
	k = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(f)&65535)%64))+-4))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = b
	return
a:
	return
b:
	h = 16
	i = 32 - base.I32_clz(int32(uint32(c+65543)>>(uint(h)%32))+-1)
	j = i & 65535 << 2
	l = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(i)&65535)%64))<<(uint(h)%32)+-4))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12]))) = b
	goto a
}
func Fn471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r int64
	var c, s, g, t, h, u, v, w, x, y, z, i, N, A, B, j int32
	var e, k, O, l, C, n, P, D, E, o, F, b, Q, d, G, H int32
	var p, R, I, J, K, q, L, f int32
	r = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
	if base.I32_wrap_i64(int64(uint64(r)>>32)) != 0 {
		goto c
	}
	c = base.I32_wrap_i64(r)
	s = c + 20
	if uint32(s) < uint32(c+16) {
		goto d
	}
	g = s
e:
	t = 16
	if uint32(t) < uint32(g) {
		goto f
	}
	h = t
g:
	u = base.I32_clz(h + -1)
	if u != 0 {
		goto h
	}
	F = 0
i:
	b = F
a:
	if b != 0 {
		goto j
	}
c:
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = 48
	f = Q
b:
	return f
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(c)<<5 | 4
	d = b + 16
	if c == 0 {
		f = d
		goto b
	}
	G = c & 7
	if G == 0 {
		K = d
		goto k
	}
	H = G
	p = d
l:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(R)
	I = p + 1
	J = H + -1
	if J != 0 {
		H = J
		p = I
		goto l
	}
	K = I
k:
	if uint32(c) < 8 {
		f = d
		goto b
	}
	q = K
m:
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	L = q + 8
	if L != d+c {
		q = L
		goto m
	}
	f = d
	goto b
h:
	v = 32 - u
	w = v&65535 + -3
	if uint32(w) < 13 {
		goto n
	}
	x = 32 - base.I32_clz(int32(uint32(h+65539)>>16)+-1)
	y = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(x)&65535) % 64))
	z = x & 65535 << 2
	i = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[12])))
	if i == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(y<<16+i+-4)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[12]))) = N
	b = i
	goto a
d:
	g = -1
	goto e
f:
	h = g
	goto g
n:
	j = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(v)&65535) % 64))
	e = w << 2
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	if k == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(j+k+-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))) = O
	b = k
	goto a
o:
	A = base.MemoryGrow(m, y)
	a = m.M
	if A == -1 {
		goto q
	}
	B = A << 16
r:
	b = B
	goto a
q:
	B = 0
	goto r
p:
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	if l&65535 != 0 {
		goto s
	}
	C = 0
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	if n == C {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, _consts[12])) = P
	o = n
u:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))) = o + j
	b = o
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))) = l + j
	b = l
	goto a
t:
	D = 1
	E = base.MemoryGrow(m, D)
	a = m.M
	if uint32(E+D) < 2 {
		F = C
		goto i
	}
	o = E << 16
	goto u
}
func Fn475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, d, t, u, g, v, e, h, i, w, x, y int32
	var z, A, c float64
	var B, C, j, k, l, n, o, f, p int64
	_ = w
	q = m.G0
	b = q - 2064
	m.G0 = b
	if 33030144 <= uint32(b+16) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+16)) < 131073 {
		goto b
	}
	Fn474(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
b:
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	d = base.I32_trunc_sat_f64_u(z)
	t = base.I32_trunc_sat_f64_u(A)
	Fn2126(m, d)
	a = m.M
	c = *(*float64)(unsafe.Add(a, uint32(b)))
	j = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k = j + -1
	if 3 < uint64(k) {
		goto a
	}
	switch base.I32_wrap_i64(k) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto f
	}
	l = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(l) {
		goto g
	}
	n = l
h:
	f = n
c:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(x+d<<3))) = f
	y = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(y+d))) = uint8(t)
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2064
	return
e:
	return
a:
	f = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto c
f:
	if base.F64_ge(c, float64(0)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
i:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto d
	}
	i = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
j:
	f = base.I64_extend_i32_u(i) | -2212217395085312
	goto c
g:
	n = 9221120237041090560
	goto h
d:
	u = 0
	g = Fn1981(m, u, 4)
	a = m.M
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	e = g + v
	o = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = base.F64_lt(c, float64(0))
	if uint64(o) < 4294967296 {
		goto k
	}
	h = 2
l:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	i = g
	goto j
k:
	h = 1
	goto l
}
func Fn487(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, j, k, d, y, l, n, z, A, e, f, g int32
	var o, p, q, r, h, c int32
	var s, t, B, C, i, D int64
	var E float64
	u = m.G0
	b = u - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+80)) < 131073 {
		goto c
	}
	Fn474(m, b+80)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
c:
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	Fn1301(m, b+64, b+32, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	j = 69336
	k = 1
	if i&-129 == 67 {
		goto e
	}
	c = 0
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = b + 2128
	return
d:
	return
e:
	E = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.I32_trunc_sat_f64_u(E)
	if j == d {
		c = 1
		goto a
	}
	y = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = l + d
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z != k {
		h = y
		goto b
	}
	if i == 195 {
		goto f
	}
	A = Fn2091(m, j, d, k)
	a = m.M
	c = A
	goto a
b:
	c = h
	goto a
f:
	e = n + 4
	f = l + 69340
	g = 0
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	q = base.B2i32(o == p)
	if o != p {
		h = q
		goto b
	}
	r = 1
	if g != 0 {
		e = e + r
		f = f + r
		g = g + -1
		goto g
	}
	h = q
	goto b
}
func Fn502(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, j, k, d, y, l, n, z, A, e, f, g int32
	var o, p, q, r, h, c int32
	var s, t, B, C, i, D int64
	var E float64
	u = m.G0
	b = u - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+80)) < 131073 {
		goto c
	}
	Fn474(m, b+80)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
c:
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	Fn1301(m, b+64, b+32, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	j = 69336
	k = 1
	if i&-129 == 67 {
		goto e
	}
	c = 0
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = b + 2128
	return
d:
	return
e:
	E = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.I32_trunc_sat_f64_u(E)
	if j == d {
		c = 1
		goto a
	}
	y = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = l + d
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z != k {
		h = y
		goto b
	}
	if i == 195 {
		goto f
	}
	A = Fn2091(m, j, d, k)
	a = m.M
	c = A
	goto a
b:
	c = h
	goto a
f:
	e = n + 4
	f = l + 69340
	g = 0
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	q = base.B2i32(o == p)
	if o != p {
		h = q
		goto b
	}
	r = 1
	if g != 0 {
		e = e + r
		f = f + r
		g = g + -1
		goto g
	}
	h = q
	goto b
}
func Fn514(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h, i, c int64
	d = m.G0
	b = d - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-b) < 131073 {
		goto a
	}
	Fn474(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
d:
	m.G0 = b + 2048
	return
b:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn518(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, t, u, v, f, g, e, d, w, x, y, z, b, A int32
	var h, B, i, C, j, D, k, E, l, n, F, G, H, I, o, J int32
	var p int32
	var K float64
	var q, L, N int64
	r = m.G0
	c = r - 2048
	m.G0 = c
	if 33030144 <= uint32(c) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-c) < 131073 {
		goto b
	}
	Fn474(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
b:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	f = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[3]))))
	e = f * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	if uint32(w) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))) = d + g
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = 37
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(d)>>4)))) = uint8(y)
	b = d
e:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(A+b))) = u
	h = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	i = B + b + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(h)
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(C+b)+4)) = 1
	j = v + b
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = K
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto a
	}
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	if k == D {
		goto a
	}
	if uint32(b) < uint32(k) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	l = int32(uint32(b) >> 5)
	n = E + l&134217472 + l&224
	L = *(*int64)(unsafe.Add(a, uint32(n)))
	N = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if L&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(N^-1) == 0 {
		goto a
	}
f:
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(b)>>9)))) = uint8(G)
a:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[20]))
	o = Fn1981(m, H, 6)
	a = m.M
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	p = o + J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 52
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	m.G0 = c + 2048
	return
c:
	return
d:
	z = Fn2003(m, g, 37)
	a = m.M
	b = z
	goto e
}
func Fn519(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, c, i int32
	var j float64
	var d, k, l, n int64
	e = m.G0
	b = e - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(f-(b+48)) < 131073 {
		goto a
	}
	Fn474(m, b+48)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = j
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	k = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn520(m, l0, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = b + 2096
		return
	}
b:
	return
}
func Fn524(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f int32
	var c, g, h int64
	d = m.G0
	b = d - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-b) < 131073 {
		goto a
	}
	Fn474(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, _consts[21])) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, _consts[22])) = h
	m.G0 = b + 2048
	return
b:
	return
}
func Fn525(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f int32
	var c, g, h int64
	d = m.G0
	b = d - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-b) < 131073 {
		goto a
	}
	Fn474(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, _consts[23])) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, _consts[24])) = h
	m.G0 = b + 2048
	return
b:
	return
}
func Fn542(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, p, q, e, r, s, f, t, u, g, b, h, v, w, c int32
	var i, x, y, j, k, z, l, A, B, n, C, D int32
	_ = B
	if l0 != 0 {
		x = *(*int32)(unsafe.Add(a, _consts[25]))
		if uint32(x) <= uint32(l1) {
		} else {
			y = *(*int32)(unsafe.Add(a, _consts[26]))
			j = y + l1<<2
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			if k < 1 {
			} else {
				z = *(*int32)(unsafe.Add(a, _consts[27]))
				l = z + k<<2
				A = *(*int32)(unsafe.Add(a, uint32(l)))
				*(*int32)(unsafe.Add(a, uint32(l))) = A + -1
			}
			*(*int32)(unsafe.Add(a, uint32(j))) = -1
			B = 0
			n = *(*int32)(unsafe.Add(a, _consts[28]))
			*(*int32)(unsafe.Add(a, _consts[28])) = n + 1
			C = *(*int32)(unsafe.Add(a, _consts[29]))
			*(*int64)(unsafe.Add(a, uint32(C+l1<<3))) = 0
			D = *(*int32)(unsafe.Add(a, _consts[30]))
			*(*int32)(unsafe.Add(a, uint32(D+n<<2))) = l1
		}
		return
	}
	d = 0
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(o+l1<<3))) = 0
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(p+l1))) = uint8(d)
	q = *(*int32)(unsafe.Add(a, _consts[27]))
	e = q + l1<<2
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == d {
	} else {
		s = 0
		f = *(*int32)(unsafe.Add(a, _consts[25]))
		if f == s {
		} else {
			t = 0
			u = *(*int32)(unsafe.Add(a, _consts[26]))
			g = f
			b = u
			h = t
			for {
				v = *(*int32)(unsafe.Add(a, uint32(b)))
				if v != l1 {
					c = g
				} else {
					*(*int32)(unsafe.Add(a, uint32(b))) = -1
					w = *(*int32)(unsafe.Add(a, _consts[25]))
					c = w
				}
				i = h + 1
				if uint32(i) < uint32(c) {
					g = c
					b = b + 4
					h = i
					continue
				}
				break
				break
			}
		}
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
	}
	return
}
func Fn543(m *base.Module) {
	a := m.M
	var f, g, b, h, c, d, e, i, j, k, l int32
	_, _ = f, i
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.Host.Unwind(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[31])) = 1
	if h != 0 {
		goto b
	}
	c = -4194304
c:
	d = c + b
	*(*int32)(unsafe.Add(a, _consts[32])) = d
	e = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = d
	i = Fn1947(m, e, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn859(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = l
	m.G0 = b + 16
	return
b:
	c = -16777216
	goto c
a:
	return
}
func Fn545(m *base.Module) {
	a := m.M
	var f, b, g, h, i, j, k, c, d, e, l, n int32
	_ = l
	f = m.G0
	b = f - 512
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[31]))
	if g != 0 {
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[34]))
		*(*int32)(unsafe.Add(a, _consts[34])) = i + 1
		*(*int32)(unsafe.Add(a, _consts[35])) = h
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[36]))
		if k == j {
		} else {
			c = 0
			*(*int32)(unsafe.Add(a, _consts[37])) = 1
			*(*int32)(unsafe.Add(a, _consts[36])) = c
			*(*int32)(unsafe.Add(a, _consts[38])) = c
			d = 33810352
			e = 512
			base.MemoryCopy(m, b, d, e)
			Fn2011(m, c)
			a = m.M
			base.MemoryCopy(m, d, b, e)
			*(*int32)(unsafe.Add(a, _consts[37])) = c
		}
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = n + 1
	m.G0 = b + 512
	return
}
func Fn546(m *base.Module) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	var j, k, l, n int64
	_, _ = d, g
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[31]))
	c = f + -1
	*(*int32)(unsafe.Add(a, _consts[31])) = c
	if c != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = 1
	j = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	Fn859(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = 0
	l = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[40])) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[39])) = n
	*(*int32)(unsafe.Add(a, _consts[31])) = i
a:
	m.G0 = b + 32
	return
b:
	return
}
func Fn548(m *base.Module) {
	b := m.M
	var d, e, a, f, g, h, i int32
	var c, j, k int64
	_, _ = d, h
	d = 0
	e = m.G0
	a = e - 112
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[31]))
	*(*int32)(unsafe.Add(b, _consts[31])) = f + 1
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = -4611686018427387904
	j = *(*int64)(unsafe.Add(b, _consts[22]))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	k = *(*int64)(unsafe.Add(b, _consts[21]))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	Fn1336(m, a+48, a+32, a+16, a, 2, a+96)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = 0
	i = *(*int32)(unsafe.Add(b, _consts[31]))
	*(*int32)(unsafe.Add(b, _consts[31])) = i + -1
	m.G0 = a + 112
	return
}
func Fn564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, c, d, e int32
	var f, g, h, k int64
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn553(m, j, 1, b+8)
	a = m.M
	if c == 0 {
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
		f = *(*int64)(unsafe.Add(a, uint32(b)+8))
		g = 1000000000
		h = base.I64_div_u_s(f, g)
		*(*int64)(unsafe.Add(a, uint32(l1))) = h
		k = f - h*g
		*(*uint32)(unsafe.Add(a, uint32(l1)+8)) = uint32(k)
		e = d
	} else {
		*(*int32)(unsafe.Add(a, _consts[14])) = c
		e = -1
	}
	m.G0 = b + 16
	return e
}
func Fn595(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, l, h, e, C, c, n, D, i, o, p, j, q int32
	var r, E, F, G, d, H, I int32
	var J, s, t, u, f, v, K float64
	var k, L, w, g, N, O, P, x, y, Q int64
	_ = D
	z = m.G0
	b = z - 64
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A != 10 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = *(*float64)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(J))))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	L = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	l = 32
	h = b + l
	e = b + 16
	C = m.G0
	c = C - l
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	w = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	if w == k {
		goto f
	}
	t = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(h))) = t
	if w != 1 {
		goto h
	}
	u = *(*float64)(unsafe.Add(a, uint32(e)))
	g = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	n = Fn2106(m, c+16, c)
	a = m.M
	if n != 2 {
		d = n
		goto a
	}
	D = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto i
	}
	f = u
j:
	if base.I32_wrap_i64(g) == 2 {
		goto k
	}
	x = g
l:
	i = base.I32_wrap_i64(x)
	o = i & -129
	if o != 67 {
		goto b
	}
	if i != 1 {
		goto b
	}
	if base.F64_eq(f, float64(0)) != 0 {
		goto m
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if d != 0 {
		goto n
	}
	v = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(h))) = v
h:
	m.G0 = c + 32
	K = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_ne(K, float64(0)) == 0 {
		*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
		y = 1
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
		Q = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(b))) = Q
		Fn893(m, l0, b)
		a = m.M
		m.G0 = b + 64
		return
	}
	Fn2001(m, 45, 44944)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2001(m, 42, 30520)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = float64(1)
	goto g
i:
	f = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(u))
	goto j
d:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(F+r)))
	d = base.B2i32(G == E)
	goto a
b:
	j = 0
	if i != 1 {
		d = j
		goto a
	}
	if o != 67 {
		d = j
		goto a
	}
	if base.F64_ne(f, float64(0)) != 0 {
		d = j
		goto a
	}
	q = base.I32_trunc_sat_f64_u(f)
	if q != 0 {
		r = q
		goto d
	}
	d = 1
	goto a
k:
	x = 1
	goto l
m:
	p = base.I32_trunc_sat_f64_u(f)
	if p != 0 {
		r = p
		goto d
	}
	d = 1
	goto a
n:
	v = float64(0)
	goto o
c:
	return
}
func Fn596(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h, i float64
	var c, j int64
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 10 {
		g = *(*int32)(unsafe.Add(a, _consts[0]))
		h = *(*float64)(unsafe.Add(a, uint32(l1)))
		i = *(*float64)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(h))))
		*(*float64)(unsafe.Add(a, uint32(b)+16)) = i
		c = 1
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		j = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(b))) = j
		Fn568(m, l0, b)
		a = m.M
		m.G0 = b + 32
		return
	}
	Fn2001(m, 42, 30520)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l int32
	var c, n, o, p, q int64
	var d, r, s, e, f, g, h, i float64
	j = m.G0
	b = j - 64
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(c) != 1 {
		i = float64(0)
		goto a
	}
	if c != 1 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = d
	f = d
c:
	g = base.F64_sub(f, e)
	if base.F64_eq(g, g) != 0 {
		goto d
	}
	h = float64(0)
e:
	i = h
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 64
	return
b:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	Fn782(m, b+48, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+48))
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn782(m, b+32, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		s = *(*float64)(unsafe.Add(a, uint32(b)+32))
		e = s
		f = r
		goto c
	}
f:
	return
d:
	h = float64(1)
	goto e
}
func Fn607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, f, g, h, i, j, k, e int64
	var l, b, n int32
	c = 0
	l = m.G0
	b = l - 96
	m.G0 = b
	d = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn608(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 96
	return
}
func Fn609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g int32
	var c, d, h, i, j, k, l, n, e int64
	f = m.G0
	b = f - 96
	m.G0 = b
	c = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	d = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	Fn608(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 96
	return
}
func Fn618(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, d int32
	var e float64
	var c, f, i, j int64
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = h + l1
	e = *(*float64)(unsafe.Add(a, uint32(d)+8))
	c = int64(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if c != 58 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
		*(*float64)(unsafe.Add(a, uint32(l0))) = e
	} else {
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*float64)(unsafe.Add(a, uint32(b)+16)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		f = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
		*(*int64)(unsafe.Add(a, uint32(b))) = f
		Fn2090(m, b+32, b)
		a = m.M
		i = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
	}
	m.G0 = b + 48
	return
}
func Fn629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, F, g, h, l, r, G, n, s, t, u, H, v, i, o int32
	var b, I, J, K, L, N, d, w, j, k, x, y, e, f, p, O int32
	var P, Q, z, A, B, C, R, D, q int32
	var S float64
	var T, U int64
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F != 0 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(S) == 0 {
		q = l0
		goto b
	}
d:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = g + l0
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	r = l + 1
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if r <= G {
		e = l0
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	s = r << 1
	t = s << (uint(n) % 32)
	u = int32(int64(t) + int64(int32(12)))
	if uint32(u) < 8193 {
		goto e
	}
	H = Fn2003(m, u, 0)
	a = m.M
	d = H
a:
	w = 2147483647
	if uint32(d) < uint32(w) {
		goto f
	}
	j = w
g:
	k = g + j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	x = l << (uint(n&31) % 32)
	if x == 0 {
		e = j
		goto c
	}
	y = 12
	base.MemoryCopy(m, k+y, h+y, x)
	e = j
c:
	f = g + e
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if O == 0 {
		goto h
	}
	P = 10
	*(*uint16)(unsafe.Add(a, uint32(f+p<<1)+12)) = uint16(P)
i:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = p + z
	if l1 < z {
		q = e
		goto b
	}
	A = e
	B = l1
j:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = U
	C = Fn623(m, A, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto k
	}
	D = B + -1
	if D != 0 {
		A = C
		B = D
		goto j
	}
	q = C
b:
	m.G0 = c + 16
	return q
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(t)+int64(int32(19))))>>3))+uint32(_consts[41]))))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[3]))))
	o = v * 12
	b = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	I = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if uint32(I) <= uint32(b) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4]))) = b + i
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = 254
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(b)>>4)))) = uint8(L)
	if i == J {
		d = b
		goto a
	}
	base.MemoryFill(m, g+b, int32(0), i)
	d = b
	goto a
l:
	N = Fn2003(m, i, 0)
	a = m.M
	d = N
	goto a
f:
	j = d
	goto g
h:
	Q = 10
	*(*uint8)(unsafe.Add(a, uint32(f+p)+12)) = uint8(Q)
	goto i
k:
	return 0
}
func Fn633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, h, i, j, d, k int32
	var l, n, o, p, q, r, e, s int64
	var t float64
	f = m.G0
	b = f - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == 7 {
		goto a
	}
	if c != 33 {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	Fn664(m, l0, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
c:
	m.G0 = b + 48
	return
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = j + base.I32_trunc_sat_f64_u(t)
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(k)
	goto c
d:
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn662(m, b+32, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = r
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 7 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto c
b:
	return
}
func Fn636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var G, o, H, I, J, b, d, K, L, N, i, O, f, j, c, P int32
	var Q, R, S, T, g, U, V, W, X, Y, p, Z, q, r, s, t int32
	var u, v, e int32
	var aa, ab, w, k, ac, ad, x, y, l, z, n, A, B, h, C, D int64
	var E, ae, F int64
	_, _, _ = L, U, X
	G = 0
	o = *(*int32)(unsafe.Add(a, _consts[42]))
	if o == G {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	q = o
	r = H
e:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	s = 15
	t = l2 ^ l1<<(uint(s)%32)
	u = (int32(uint32(t)>>(uint(s)%32)) ^ t) * -2048144777
	v = (int32(uint32(u)>>13) ^ u) * -1028477379
	e = r + q + (int32(uint32(v)>>16)^v)&4095*20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	return
d:
	I = 0
	J = m.G0
	b = J - 32
	m.G0 = b
	d = 81920
b:
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	if K != 0 {
		goto f
	}
	Fn2005(m)
	a = m.M
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[42])) = g
	Y = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, g+p, Y, int32(81920))
	Z = *(*int32)(unsafe.Add(a, _consts[42]))
	q = Z
	r = p
	goto e
h:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = V
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	ae = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(ae) >> 20)
	W = *(*int32)(unsafe.Add(a, _consts[45]))
	X = Fn1975(m, W, 33561946, b)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))) = c + f
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	R = -2
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(c)>>4)))) = uint8(R)
	if f == 0 {
		g = c
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, T+c, S, f)
	g = c
	goto a
f:
	L = 0
	aa = *(*int64)(unsafe.Add(a, _consts[46]))
	ab = *(*int64)(unsafe.Add(a, _consts[47]))
	w = aa + ab
	k = int64(*(*uint32)(unsafe.Add(a, _consts[48])))
	ac = *(*int64)(unsafe.Add(a, _consts[49]))
	if ac < 51 {
		n = k
		goto i
	}
	ad = *(*int64)(unsafe.Add(a, _consts[50]))
	x = ad << 1
	y = 134217728
	if x < y {
		goto j
	}
	l = y
k:
	if k < l {
		goto l
	}
	z = k
m:
	n = z
i:
	A = 134217728
	B = int64(*(*uint32)(unsafe.Add(a, _consts[43])))
	if uint64(B) < uint64(A) {
		goto n
	}
	h = 0
o:
	C = 1048576
	if uint64(C) < uint64(h) {
		goto p
	}
	D = C
q:
	if uint64(h) < uint64(n) {
		goto r
	}
	E = n
s:
	if w < E {
		goto t
	}
	*(*int64)(unsafe.Add(a, _consts[46])) = 0
	Fn2024(m, w)
	a = m.M
t:
	if uint32(d) < 8193 {
		goto u
	}
	N = Fn2025(m, d, I)
	a = m.M
	g = N
	goto a
j:
	l = x
	goto k
l:
	z = l
	goto m
n:
	h = int64(uint64(A-B) >> 2)
	goto o
p:
	D = h
	goto q
r:
	E = D
	goto s
u:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[41]))))
	O = Fn2023(m, i)
	a = m.M
	if O == 0 {
		goto h
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[3]))))
	j = i * 12
	c = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	if uint32(P) <= uint32(c) {
		d = f
		goto b
	}
	goto c
	goto c
}
func Fn645(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, d, c int32
	var g, h, i, j, k, l int64
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 58 {
		c = l1
	} else {
		g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
		h = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
		i = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
		d = b + 16
		Fn2090(m, d, b)
		a = m.M
		c = d
	}
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 32
	return
}
func Fn646(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h float64
	var i, j, k, l, n, o, p, c int64
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 6 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(h) != 62408 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i&4294967167 != 67 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
c:
	o = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[51])) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[52])) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 32
	return
a:
	Fn2001(m, 42, 49456)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	Fn575(m, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
d:
	return
}
func Fn647(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h float64
	var i, j, k, l, n, o, p, c int64
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 6 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(h) != 62408 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i&4294967167 != 67 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
c:
	o = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[51])) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[52])) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 32
	return
a:
	Fn2001(m, 42, 49456)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	Fn575(m, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
d:
	return
}
func Fn663(m *base.Module, l0 int32, l1 int32) {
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
			e = 4644055640749113344
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
			l = *(*int64)(unsafe.Add(a, uint32(l1)))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
			n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
			*(*int64)(unsafe.Add(a, uint32(b))) = e
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
			j = Fn2093(m, b+16, b)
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
func Fn685(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, e, f, c, i, j int32
	var d, k, l, n, o, g int64
	var p float64
	h = m.G0
	b = h - 48
	m.G0 = b
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(p)
	if d != 7 {
		goto d
	}
	if e == 0 {
		goto b
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f < 6 {
		goto a
	}
	if f&-129 == 67 {
		goto a
	}
	c = base.I32_wrap_i64(d)
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	if base.B2i32(c == 7)&base.B2i32(e == 0) != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn666(m, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 48
	return
b:
	Fn2001(m, 42, 45056)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn689(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f int32
	var g, h, c, d, i, j, k int64
	var l float64
	e = m.G0
	b = e - 80
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	Fn667(m, b+64, b+32)
	a = m.M
	l = *(*float64)(unsafe.Add(a, uint32(b)+64))
	if base.F64_eq(l, float64(0)) != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
b:
	m.G0 = b + 80
	return
a:
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_s(l2)
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn656(m, l0, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
	return
}
func Fn706(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f int32
	var c, g, h, i, j int64
	var k float64
	d = m.G0
	b = d - 32
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto b
	}
	if c != 7 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(k) != 0 {
		goto a
	}
b:
	Fn2001(m, 42, 39504)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn686(m, l0, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 32
		return
	}
c:
	return
}
func Fn755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f int32
	var g, h, i, j, k, l, n, o int64
	c = m.G0
	b = c - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 12 {
		goto a
	}
	Fn2001(m, 42, 7792)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn854(m, b+48, b+32, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		o = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = o
		m.G0 = b + 64
		return
	}
b:
	return
}
func Fn784(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, g int32
	var h float64
	var d, i, j int64
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h) == 0) != 0 {
		goto a
	}
	if 4294967286 < uint32(c+-49) {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
c:
	m.G0 = b + 16
	return
a:
	Fn2001(m, 42, 43352)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	Fn785(m, l0, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
d:
	return
}
func Fn789(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, c, d, f, g int32
	var h float64
	var i, j, k, l int64
	e = m.G0
	b = e - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = 0
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h) == d) == d {
		goto b
	}
a:
	Fn2001(m, 42, 40064)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn673(m, l0, b+16, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 32
		return
	}
c:
	return
}
func Fn794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g int32
	var h float64
	var i, j, k, l int64
	d = m.G0
	b = d - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h) == 0) != 0 {
		goto a
	}
	if c != 33 {
		goto c
	}
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	Fn860(m, l0, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
d:
	m.G0 = b + 32
	return
a:
	Fn2001(m, 42, 31784)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	Fn678(m, l0, b+16, 3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto d
	}
b:
	return
}
func Fn806(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, C, l, c, n, o, h, p, g, q, D, b, f, E, F, r int32
	var G int32
	var e, H, I, J, K, L, N, s, i, t, O, P, Q, u int64
	var j, v, w, x, y, z, A, d, B float64
	k = 0
	C = m.G0
	l = 96
	c = C - l
	m.G0 = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = e
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	n = c + 80
	o = 32
	h = c + o
	p = 16
	g = c + p
	q = 1
	D = m.G0
	b = D - l
	m.G0 = b
	f = Fn2071(m, k, 6)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn2077(m, f, k, b+48)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	Fn2077(m, f, q, b+o)
	a = m.M
	s = 2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	Fn2077(m, f, 2, b+p)
	a = m.M
	i = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
	j = *(*float64)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	switch E + -53 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
		d = float64(0)
	}
a:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto b
	}
	r = base.I32_trunc_sat_f64_s(d)
f:
	if r&1 != 0 {
		goto g
	}
	B = base.F64_convert_i32_s(q)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = B
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	O = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	Fn2077(m, f, 3, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(f)
	m.G0 = b + 96
	P = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	Fn1161(m, c+48, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = c + 96
	return
c:
	if base.I32_trunc_sat_f64_u(j) == 63800 {
		goto j
	}
	z = float64(0)
k:
	if i == 6 {
		goto l
	}
	A = float64(0)
m:
	d = A
	goto a
e:
	if base.I32_trunc_sat_f64_u(j) == 63848 {
		goto n
	}
	x = float64(0)
o:
	if i == 6 {
		goto p
	}
	y = float64(0)
q:
	d = y
	goto a
d:
	if base.I32_trunc_sat_f64_u(j) == 63832 {
		goto r
	}
	v = float64(0)
s:
	if i == 6 {
		goto t
	}
	w = float64(0)
u:
	d = w
	goto a
r:
	v = float64(1)
	goto s
t:
	w = v
	goto u
n:
	x = float64(1)
	goto o
p:
	y = x
	goto q
j:
	z = float64(1)
	goto k
l:
	A = z
	goto m
b:
	F = Fn1990(m, d)
	a = m.M
	r = F
	goto f
g:
	B = float64(4)
	goto h
i:
	return
}
func Fn830(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, d, f, g int32
	var h float64
	var i, j int64
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = 0
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h) == d) == d {
		goto b
	}
a:
	Fn2001(m, 42, 40416)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	Fn795(m, l0, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 16
		return
	}
c:
	return
}
func Fn831(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, c, d, f, g int32
	var h float64
	var i, j, k, l int64
	e = m.G0
	b = e - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = 0
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h) == d) == d {
		goto b
	}
a:
	Fn2001(m, 42, 40160)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn613(m, l0, b+16, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 32
		return
	}
c:
	return
}
func Fn832(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, d, f, g int32
	var h float64
	var i, j int64
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = 0
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h) == d) == d {
		goto b
	}
a:
	Fn2001(m, 42, 40312)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	Fn788(m, l0, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 16
		return
	}
c:
	return
}
func Fn833(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	var h float64
	var i, j int64
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 9 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(h))+4)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(f)>>3) & 1)
b:
	m.G0 = b + 16
	return
a:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	Fn821(m, l0, b, 8)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto b
	}
	return
}
func Fn842(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, c, d, i, j int32
	var k, l float64
	var e, f, n, o, p int64
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 31 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c&-129 == 67 {
		goto a
	}
	if c < 5 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = 0
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(k) == d) == d {
		goto c
	}
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
d:
	m.G0 = b + 48
	return
b:
	Fn2001(m, 42, 3824)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(l))
	f = 12
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn602(m, l0, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto d
	}
e:
	return
}
func Fn847(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c int32
	var g, h, i, j, k int64
	var l float64
	d = m.G0
	b = d - 32
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == 1 {
		c = l1
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 1 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	c = b + 16
a:
	l = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_abs(l)
	m.G0 = b + 32
	return
b:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	Fn749(m, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = b + 16
		goto a
	}
	return
}
func Fn848(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c int32
	var g, h, i, j, k int64
	var l float64
	d = m.G0
	b = d - 32
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == 1 {
		c = l1
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 1 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	c = b + 16
a:
	l = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_floor(l)
	m.G0 = b + 32
	return
b:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	Fn749(m, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = b + 16
		goto a
	}
	return
}
func Fn900(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e int32
	var f float64
	var b int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != 5 {
		Fn2001(m, 42, 5136)
		a = m.M
		e = m.ExcPending
		if e != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[0]))
		f = *(*float64)(unsafe.Add(a, uint32(l1)))
		b = *(*int64)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(f))))
		if 18444492273895866367 < uint64(b) {
			if b&4398046511104 == 0 {
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(b)>>43) & 255
				*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_wrap_i64(b))
				return
			}
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
			*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(b)), float64(2.251799813685248e+15))
			return
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = b
		return
	}
}
func Fn902(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i int32
	var c, d, e, f, j, k, l, n int64
	g = m.G0
	a = g - 144
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	e = 4678814501837996032
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	j = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn761(m, a+128, a+64, a+48, a+32, a+16)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn1999(m, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn942(m *base.Module, l0 float64) float64 {
	e := m.M
	var d, Q, a, R, s, S, T, U, t, u, C, av, V, W, aw, ax float64
	var ay, f, X, D, o, Y, p, Z, b, aa, v, ab, ac, ad, w, x float64
	var E, az, ae, af, aA, aB, aC, g, ag, F, q, ah, ai, c, y, aj float64
	var ak, j, al, G, H, am, I, k, l, r, an float64
	var ao, h, ap, J, K, i, aq, L, N, n, z int64
	var O, A, ar, B, as, aD, P, at, au int32
	d = base.F64_abs(l0)
	ao = base.I64_reinterpret_f64(l0)
	O = base.I32_wrap_i64(int64(uint64(ao)>>52)) & 2047
	if uint32(O) < 1049 {
		goto k
	}
	h = base.I64_reinterpret_f64(d)
	if 854320534781951 < uint64(h+-4606619468846596096) {
		goto l
	}
	if h != 4607182418800017408 {
		goto m
	}
	o = float64(0)
b:
	r = base.F64_add(o, float64(0.6931471805599453))
d:
	if ao < 0 {
		goto n
	}
	an = r
o:
	return an
k:
	if uint32(O) < 1024 {
		goto p
	}
	Y = float64(1)
	p = base.F64_add(base.F64_add(d, d), base.F64_div(Y, base.F64_add(d, base.F64_sqrt(base.F64_add(base.F64_mul(l0, l0), Y)))))
	i = base.I64_reinterpret_f64(p)
	if 854320534781951 < uint64(i+-4606619468846596096) {
		goto q
	}
	if i != 4607182418800017408 {
		goto r
	}
	q = float64(0)
c:
	r = q
	goto d
g:
	K = J + -4604367669032910848
	A = base.I32_wrap_i64(int64(uint64(K)>>45)) & 127 << 4
	av = *(*float64)(unsafe.Add(e, uint32(A)+uint32(_consts[53])))
	ar = 20
	V = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(K)>>52)) << (uint(ar) % 32) >> (uint(ar) % 32))
	W = base.F64_add(av, base.F64_mul(V, float64(0.6931471805598903)))
	aw = *(*float64)(unsafe.Add(e, uint32(A)+uint32(_consts[54])))
	ax = *(*float64)(unsafe.Add(e, uint32(A)+uint32(_consts[55])))
	ay = *(*float64)(unsafe.Add(e, uint32(A)+uint32(_consts[56])))
	f = base.F64_mul(aw, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(J-K&-4503599627370496), ax), ay))
	X = base.F64_add(W, f)
	D = base.F64_mul(f, f)
	o = base.F64_add(X, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(V, float64(5.497923018708371e-14)), base.F64_add(f, base.F64_sub(W, X))), base.F64_mul(D, float64(-0.5000000000000001))), base.F64_mul(base.F64_mul(f, D), base.F64_add(base.F64_add(base.F64_mul(f, float64(-0.2499999999622955)), float64(0.33333333331825593)), base.F64_mul(D, base.F64_add(base.F64_mul(f, float64(-0.16667054827627667)), float64(0.20000304511814496)))))))
	goto b
e:
	o = C
	goto b
m:
	a = base.F64_add(d, float64(-1))
	R = base.F64_mul(a, float64(1.34217728e+08))
	s = base.F64_sub(base.F64_add(a, R), R)
	S = float64(-0.5)
	T = base.F64_mul(base.F64_mul(s, s), S)
	U = base.F64_add(a, T)
	t = base.F64_mul(a, a)
	u = base.F64_mul(a, t)
	C = base.F64_add(U, base.F64_add(base.F64_mul(u, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(-0.24999999999998432)), float64(0.3333333333333352)), base.F64_mul(t, float64(0.19999999999320328))), base.F64_mul(u, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(0.14285715076560868)), float64(-0.16666666669929706)), base.F64_mul(t, float64(-0.12499997863982555))), base.F64_mul(u, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(-0.10000486757818193)), float64(0.11110712032936046)), base.F64_mul(t, float64(0.09181994006195467))), base.F64_mul(u, float64(-0.08328363062289341)))))))), base.F64_add(base.F64_add(T, base.F64_sub(a, U)), base.F64_mul(base.F64_add(a, s), base.F64_mul(base.F64_sub(a, s), S)))))
	goto e
l:
	if 9232379236109516800 <= uint64(h+-9218868437227405312) {
		J = h
		goto g
	}
	if base.F64_ne(d, float64(0)) == 0 {
		o = math.Float64frombits(uint64(0xfff0000000000000))
		goto b
	}
	if h == 9218868437227405312 {
		o = d
		goto b
	}
	Q = math.Float64frombits(uint64(0x7ff8000000000000))
	if h < 0 {
		C = Q
		goto e
	}
	ap = 9218868437227405312
	if h&ap == ap {
		C = Q
		goto e
	}
	J = base.I64_reinterpret_f64(base.F64_mul(d, float64(4.503599627370496e+15))) + -234187180623265792
	goto g
p:
	if uint32(O) < 997 {
		r = d
		goto d
	}
	ah = base.F64_mul(l0, l0)
	ai = float64(1)
	c = base.F64_add(d, base.F64_div(ah, base.F64_add(base.F64_sqrt(base.F64_add(ah, ai)), ai)))
	aD = m.G0
	P = aD - 16
	m.G0 = P
	n = base.I64_reinterpret_f64(c)
	if 4601133429810003968 <= n {
		goto s
	}
	if n != -4616189618054758400 {
		goto t
	}
	l = base.F64_div(c, float64(0))
a:
	m.G0 = P + 16
	r = l
	goto d
h:
	N = L + -4604367669032910848
	B = base.I32_wrap_i64(int64(uint64(N)>>45)) & 127 << 4
	az = *(*float64)(unsafe.Add(e, uint32(B)+uint32(_consts[53])))
	as = 20
	ae = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(N)>>52)) << (uint(as) % 32) >> (uint(as) % 32))
	af = base.F64_add(az, base.F64_mul(ae, float64(0.6931471805598903)))
	aA = *(*float64)(unsafe.Add(e, uint32(B)+uint32(_consts[54])))
	aB = *(*float64)(unsafe.Add(e, uint32(B)+uint32(_consts[55])))
	aC = *(*float64)(unsafe.Add(e, uint32(B)+uint32(_consts[56])))
	g = base.F64_mul(aA, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(L-N&-4503599627370496), aB), aC))
	ag = base.F64_add(af, g)
	F = base.F64_mul(g, g)
	q = base.F64_add(ag, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(ae, float64(5.497923018708371e-14)), base.F64_add(g, base.F64_sub(af, ag))), base.F64_mul(F, float64(-0.5000000000000001))), base.F64_mul(base.F64_mul(g, F), base.F64_add(base.F64_add(base.F64_mul(g, float64(-0.2499999999622955)), float64(0.33333333331825593)), base.F64_mul(F, base.F64_add(base.F64_mul(g, float64(-0.16667054827627667)), float64(0.20000304511814496)))))))
	goto c
f:
	q = E
	goto c
r:
	b = base.F64_add(p, float64(-1))
	aa = base.F64_mul(b, float64(1.34217728e+08))
	v = base.F64_sub(base.F64_add(b, aa), aa)
	ab = float64(-0.5)
	ac = base.F64_mul(base.F64_mul(v, v), ab)
	ad = base.F64_add(b, ac)
	w = base.F64_mul(b, b)
	x = base.F64_mul(b, w)
	E = base.F64_add(ad, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(b, float64(-0.24999999999998432)), float64(0.3333333333333352)), base.F64_mul(w, float64(0.19999999999320328))), base.F64_mul(x, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(b, float64(0.14285715076560868)), float64(-0.16666666669929706)), base.F64_mul(w, float64(-0.12499997863982555))), base.F64_mul(x, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(b, float64(-0.10000486757818193)), float64(0.11110712032936046)), base.F64_mul(w, float64(0.09181994006195467))), base.F64_mul(x, float64(-0.08328363062289341)))))))), base.F64_add(base.F64_add(ac, base.F64_sub(b, ad)), base.F64_mul(base.F64_add(b, v), base.F64_mul(base.F64_sub(b, v), ab)))))
	goto f
q:
	if 9232379236109516800 <= uint64(i+-9218868437227405312) {
		L = i
		goto h
	}
	if base.F64_ne(p, float64(0)) == 0 {
		q = math.Float64frombits(uint64(0xfff0000000000000))
		goto c
	}
	if i == 9218868437227405312 {
		q = p
		goto c
	}
	Z = math.Float64frombits(uint64(0x7ff8000000000000))
	if i < 0 {
		E = Z
		goto f
	}
	aq = 9218868437227405312
	if i&aq == aq {
		E = Z
		goto f
	}
	L = base.I64_reinterpret_f64(base.F64_mul(p, float64(4.503599627370496e+15))) + -234187180623265792
	goto h
i:
	H = base.F64_div(j, base.F64_add(j, float64(2)))
	am = base.F64_mul(j, base.F64_mul(j, float64(0.5)))
	I = base.F64_mul(H, H)
	k = base.F64_mul(I, I)
	l = base.F64_add(base.F64_mul(G, float64(0.6931471803691238)), base.F64_add(j, base.F64_sub(base.F64_add(base.F64_add(al, base.F64_mul(G, float64(1.9082149292705877e-10))), base.F64_mul(H, base.F64_add(am, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(I, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))))), am)))
	goto a
j:
	y = base.F64_add(c, float64(1))
	z = base.I64_reinterpret_f64(y)
	au = base.I32_wrap_i64(int64(uint64(z)>>32)) + 614242
	if 4847738649376194560 <= uint64(z) {
		ak = float64(0)
		goto u
	}
	if 4613551468752928767 < uint64(z) {
		goto v
	}
	aj = base.F64_sub(c, base.F64_add(y, float64(-1)))
w:
	ak = base.F64_div(aj, y)
u:
	j = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(au&1048575+1072079006)<<32|z&4294967295), float64(-1))
	al = ak
	G = base.F64_convert_i32_s(int32(uint32(au)>>20) + -1023)
	goto i
t:
	if uint64(n) < 13830554455654793216 {
		goto x
	}
	l = base.F64_div(base.F64_sub(c, c), float64(0))
	goto a
s:
	if 9218868437227405311 < uint64(n) {
		l = c
		goto a
	}
	goto j
x:
	at = base.I32_wrap_i64(int64(uint64(n) >> 32))
	if 2034237439 < uint32(at<<1) {
		goto y
	}
	if at&2146435072 != 0 {
		l = c
		goto a
	}
	*(*float32)(unsafe.Add(e, uint32(P)+12)) = base.F32_demote_f64(c)
	l = c
	goto a
y:
	if 13822319959671308288 <= uint64(n) {
		goto j
	}
	j = c
	al = float64(0)
	G = float64(0)
	goto i
v:
	aj = base.F64_add(base.F64_sub(c, y), float64(1))
	goto w
n:
	an = base.F64_neg(r)
	goto o
}
func Fn945(m *base.Module, l0 float64) float64 {
	var g, a, r, h, i, s, c, k, t, d, u, v, w, f, x, y float64
	var l, z, A, B, n, b, F, C, D float64
	var o, p int64
	var j, E, q, e int32
	g = base.F64_copysign(float64(0.5), l0)
	a = base.F64_abs(l0)
	o = base.I64_reinterpret_f64(a)
	if 4649454526309335039 < uint64(o) {
		goto g
	}
	p = base.I64_reinterpret_f64(a)
	j = base.I32_wrap_i64(int64(uint64(p)>>32)) & 2147483647
	if uint32(j) < 1078159482 {
		goto h
	}
	if base.F64_ne(a, a) != 0 {
		n = a
		goto b
	}
	if 0 <= p {
		goto i
	}
	b = float64(-1)
a:
	if 4607182418800017407 < uint64(o) {
		goto j
	}
	if uint64(o) < 4490088828488384512 {
		D = l0
		goto d
	}
	return base.F64_mul(g, base.F64_sub(base.F64_add(b, b), base.F64_div(base.F64_mul(b, b), base.F64_add(b, float64(1)))))
d:
	return D
g:
	F = Fn2148(m, base.F64_add(a, float64(-1416.0996898839683)))
	C = float64(2.247116418577895e+307)
	D = base.F64_mul(base.F64_add(g, g), base.F64_mul(base.F64_mul(F, C), C))
	goto d
b:
	b = n
	goto a
e:
	t = base.F64_mul(c, float64(0.5))
	d = base.F64_mul(c, t)
	u = base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	v = base.F64_sub(float64(3), base.F64_mul(u, t))
	w = base.F64_mul(d, base.F64_div(base.F64_sub(u, v), base.F64_sub(float64(6), base.F64_mul(c, v))))
	if e != 0 {
		goto k
	}
	b = base.F64_sub(c, base.F64_sub(base.F64_mul(c, w), d))
	goto a
l:
	if uint32(j) < 1016070144 {
		n = a
		goto b
	}
	c = a
	e = 0
	k = float64(0)
	goto e
c:
	s = base.F64_sub(h, i)
	c = s
	e = q
	k = base.F64_sub(base.F64_sub(h, s), i)
	goto e
f:
	E = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	r = base.F64_convert_i32_s(E)
	q = E
	h = base.F64_add(a, base.F64_mul(r, float64(-0.6931471803691238)))
	i = base.F64_mul(r, float64(1.9082149292705877e-10))
	goto c
h:
	if uint32(j) < 1071001155 {
		goto l
	}
	if 1072734897 < uint32(j) {
		goto f
	}
	if p < 0 {
		goto m
	}
	q = 1
	h = base.F64_add(a, float64(-0.6931471803691238))
	i = float64(1.9082149292705877e-10)
	goto c
i:
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto f
	}
	b = base.F64_mul(a, float64(8.98846567431158e+307))
	goto a
m:
	q = -1
	h = base.F64_add(a, float64(0.6931471803691238))
	i = float64(-1.9082149292705877e-10)
	goto c
k:
	f = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(w, k)), k), d)
	switch e + 1 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	y = base.F64_reinterpret_i64(base.I64_extend_i32_u(e+1023) << 52)
	if uint32(e) < 57 {
		goto p
	}
	l = base.F64_add(base.F64_sub(c, f), float64(1))
	if e == 1024 {
		goto q
	}
	z = base.F64_mul(l, y)
r:
	b = base.F64_add(z, float64(-1))
	goto a
o:
	if base.F64_lt(c, float64(-0.25)) == 0 {
		goto s
	}
	b = base.F64_mul(base.F64_sub(f, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
n:
	b = base.F64_add(base.F64_mul(base.F64_sub(c, f), float64(0.5)), float64(-0.5))
	goto a
s:
	x = base.F64_sub(c, f)
	b = base.F64_add(base.F64_add(x, x), float64(1))
	goto a
p:
	A = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-e) << 52)
	if 19 < uint32(e) {
		goto t
	}
	B = base.F64_add(base.F64_sub(float64(1), A), base.F64_sub(c, f))
u:
	n = base.F64_mul(B, y)
	goto b
q:
	z = base.F64_mul(base.F64_add(l, l), float64(8.98846567431158e+307))
	goto r
t:
	B = base.F64_add(base.F64_sub(c, base.F64_add(f, A)), float64(1))
	goto u
j:
	return base.F64_mul(g, base.F64_add(b, base.F64_div(b, base.F64_add(b, float64(1)))))
}
func Fn1018(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h int32
	var c, i, j, k, l, n, o, p, d int64
	e = m.G0
	b = e - 96
	m.G0 = b
	f = Fn968(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(f)
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	l = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn713(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		d = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(l0))) = d
		m.G0 = b + 96
		return
	}
a:
	return
}
func Fn1019(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j int32
	var c, d, e, k, l, n, o, p, f int64
	g = m.G0
	b = g - 112
	m.G0 = b
	h = Fn968(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	d = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(h)
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn713(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		f = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn1022(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, c, x, y, k, g int32
	var z, A, B, C, D, j int64
	var d, l, b, n, f, o, p, q, r, h, s, t, u, e, v, i float64
	w = m.G0
	c = w - 32
	m.G0 = c
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if z == 1 {
		k = l1
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x != 1 {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	k = c + 16
b:
	d = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	j = base.I64_reinterpret_f64(d)
	g = base.I32_wrap_i64(int64(uint64(j)>>32)) & 2147483647
	if uint32(g) < 1072693248 {
		goto e
	}
	if g+-1072693248|base.I32_wrap_i64(j) != 0 {
		goto f
	}
	i = base.F64_add(base.F64_mul(d, float64(1.5707963267948966)), float64(7.52316384526264e-37))
a:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = c + 32
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	Fn749(m, c+16, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		k = c + 16
		goto b
	}
	return
e:
	if uint32(g) < 1071644672 {
		goto g
	}
	l = float64(1)
	b = base.F64_mul(base.F64_sub(l, base.F64_abs(d)), float64(0.5))
	n = base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), l))
	f = base.F64_sqrt(b)
	if uint32(g) <= 1072640818 {
		goto h
	}
	o = base.F64_add(f, base.F64_mul(f, n))
	p = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(o, o), float64(-6.123233995736766e-17)))
	if j < 0 {
		goto i
	}
	q = p
j:
	i = q
	goto a
f:
	i = base.F64_div(float64(0), base.F64_sub(d, d))
	goto a
c:
	i = v
	goto a
g:
	if uint32(g+-1048576) < 1044381696 {
		v = d
		goto c
	}
	e = base.F64_mul(d, d)
	i = base.F64_add(d, base.F64_mul(d, base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))))
	goto a
h:
	r = float64(0.7853981633974483)
	h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(f) & -4294967296)
	s = base.F64_div(base.F64_sub(b, base.F64_mul(h, h)), base.F64_add(f, h))
	t = base.F64_add(base.F64_add(base.F64_sub(r, base.F64_add(h, h)), base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_add(s, s)), base.F64_mul(base.F64_add(f, f), n))), r)
	if j < 0 {
		goto k
	}
	u = t
l:
	v = u
	goto c
i:
	q = base.F64_neg(p)
	goto j
k:
	u = base.F64_neg(t)
	goto l
}
func Fn1023(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, f, g int32
	var q, r, s, t, u, h int64
	var c, d, v, i, w, j, k, x, e, l float64
	n = m.G0
	b = n - 32
	m.G0 = b
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if q == 1 {
		f = l1
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 1 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	f = b + 16
b:
	c = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	d = base.F64_abs(c)
	h = base.I64_reinterpret_f64(c)
	g = base.I32_wrap_i64(int64(uint64(h)>>52)) & 2047
	if uint32(g) < 1049 {
		goto d
	}
	v = Fn2143(m, d)
	a = m.M
	e = base.F64_add(v, float64(0.6931471805599453))
a:
	if h < 0 {
		goto e
	}
	l = e
f:
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 32
	return
c:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn749(m, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		f = b + 16
		goto b
	}
	return
d:
	if !(uint32(g) < 1024) {
		i = float64(1)
		w = Fn2143(m, base.F64_add(base.F64_add(d, d), base.F64_div(i, base.F64_add(d, base.F64_sqrt(base.F64_add(base.F64_mul(c, c), i))))))
		a = m.M
		e = w
		goto a
	}
	if uint32(g) < 997 {
		e = d
		goto a
	}
	j = base.F64_mul(c, c)
	k = float64(1)
	x = Fn458(m, base.F64_add(d, base.F64_div(j, base.F64_add(base.F64_sqrt(base.F64_add(j, k)), k))))
	a = m.M
	e = x
	goto a
e:
	l = base.F64_neg(e)
	goto f
}
func Fn1024(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c int32
	var g, h, i, j, k int64
	var l float64
	d = m.G0
	b = d - 32
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == 1 {
		c = l1
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 1 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	c = b + 16
a:
	l = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_ceil(l)
	m.G0 = b + 32
	return
b:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	Fn749(m, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = b + 16
		goto a
	}
	return
}
func Fn1025(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c int32
	var g, h, i, j, k int64
	var l, n float64
	d = m.G0
	b = d - 32
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == 1 {
		c = l1
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 1 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	c = b + 16
a:
	l = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	n = Fn2149(m, l)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 32
	return
b:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	Fn749(m, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = b + 16
		goto a
	}
	return
}
func Fn1027(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, h, t, u, i, v int32
	var G, H, I, J, K, c, j, k, l, n int64
	var f, o, g, w, x, d, p, q, y, z, A, r, s, e, B, C float64
	D = m.G0
	b = D - 32
	m.G0 = b
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if G == 1 {
		h = l1
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E != 1 {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	h = b + 16
b:
	f = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = base.I64_reinterpret_f64(f)
	if 4503599627370496 <= c {
		goto e
	}
	t = base.F64_eq(f, float64(0))
	if t != 0 {
		goto f
	}
	o = math.Float64frombits(uint64(0x7ff8000000000000))
g:
	if t != 0 {
		g = o
		goto a
	}
	if c < 0 {
		g = o
		goto a
	}
	l = int64(uint64(base.I64_reinterpret_f64(base.F64_mul(f, float64(1.8014398509481984e+16)))) >> 32)
	i = -1077
	n = c & 4294967295
c:
	v = base.I32_wrap_i64(l) + 614242
	w = base.F64_convert_i32_s(int32(uint32(v)>>20) + i)
	x = base.F64_mul(w, float64(0.30102999566361177))
	d = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(v&1048575+1072079006)<<32|n), float64(-1))
	p = base.F64_mul(d, base.F64_mul(d, float64(0.5)))
	q = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(d, p)) & -4294967296)
	y = float64(0.4342944818781689)
	z = base.F64_mul(q, y)
	A = base.F64_add(x, z)
	r = base.F64_div(d, base.F64_add(d, float64(2)))
	s = base.F64_mul(r, r)
	e = base.F64_mul(s, s)
	B = base.F64_add(base.F64_sub(base.F64_sub(d, q), p), base.F64_mul(r, base.F64_add(p, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(s, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))))
	C = base.F64_add(A, base.F64_add(base.F64_add(z, base.F64_sub(x, A)), base.F64_add(base.F64_mul(B, y), base.F64_add(base.F64_mul(w, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(B, q), float64(2.5082946711645275e-11))))))
h:
	*(*float64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 32
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn749(m, b+16, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		h = b + 16
		goto b
	}
	return
a:
	C = g
	goto h
e:
	if 9218868437227405311 < uint64(c) {
		g = f
		goto a
	}
	j = c & 4294967295
	u = -1023
	k = int64(uint64(c) >> 32)
	if k != 1072693248 {
		l = k
		i = u
		n = j
		goto c
	}
	if j != 0 {
		l = k
		i = u
		n = j
		goto c
	}
	g = float64(0)
	goto a
f:
	o = math.Float64frombits(uint64(0xfff0000000000000))
	goto g
}
func Fn1028(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, c int32
	var j, k, l, n, o int64
	var d, e, f float64
	g = m.G0
	b = g - 32
	m.G0 = b
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j == 1 {
		c = l1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 1 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	c = b + 16
a:
	d = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	e = base.F64_floor(d)
	if base.F64_ge(base.F64_sub(d, e), float64(0.5)) != 0 {
		goto c
	}
	f = e
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_copysign(f, d)
	m.G0 = b + 32
	return
b:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn749(m, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		c = b + 16
		goto a
	}
	return
c:
	f = base.F64_add(e, float64(1))
	goto d
}
func Fn1029(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, d int32
	var j, k, l, n, o int64
	var c, e, f float64
	g = m.G0
	b = g - 32
	m.G0 = b
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j == 1 {
		d = l1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 1 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	d = b + 16
a:
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	e = float64(0)
	if base.F64_gt(c, e)|base.F64_lt(c, e) != 0 {
		goto c
	}
	f = c
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 32
	return
b:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn749(m, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = b + 16
		goto a
	}
	return
c:
	f = base.F64_copysign(float64(1), c)
	goto d
}
func Fn1030(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c int32
	var g, h, i, j, k int64
	var l, n float64
	d = m.G0
	b = d - 32
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == 1 {
		c = l1
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 1 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	c = b + 16
a:
	l = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	n = Fn2140(m, l)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 32
	return
b:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	Fn749(m, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = b + 16
		goto a
	}
	return
}
func Fn1031(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, e int32
	var o, p, q, r, s, f int64
	var g, d, h, c, t, j, i float64
	k = m.G0
	b = k - 32
	m.G0 = b
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if o == 1 {
		e = l1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 1 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	e = b + 16
a:
	g = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	d = base.F64_copysign(float64(0.5), g)
	h = base.F64_abs(g)
	f = base.I64_reinterpret_f64(h)
	if 4649454526309335039 < uint64(f) {
		goto e
	}
	c = Fn943(m, h)
	a = m.M
	if 4607182418800017407 < uint64(f) {
		goto f
	}
	if uint64(f) < 4490088828488384512 {
		j = g
		goto b
	}
	i = base.F64_mul(d, base.F64_sub(base.F64_add(c, c), base.F64_div(base.F64_mul(c, c), base.F64_add(c, float64(1)))))
c:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 32
	return
d:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn749(m, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		e = b + 16
		goto a
	}
	return
b:
	i = j
	goto c
e:
	t = Fn944(m, h)
	a = m.M
	j = base.F64_mul(base.F64_add(d, d), t)
	goto b
f:
	i = base.F64_mul(d, base.F64_add(c, base.F64_div(c, base.F64_add(c, float64(1)))))
	goto c
}
func Fn1033(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	var l, n float64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto a
	}
	if c != 7 {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(l) == 0 {
		goto a
	}
c:
	if base.I32_wrap_i64(c) != 33 {
		goto d
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn858(m, b+32, b, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
e:
	n = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(n))
	m.G0 = b + 48
	return
a:
	Fn2001(m, 42, 5680)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	Fn678(m, b+32, b+16, 1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
b:
	return
}
func Fn1034(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f int32
	var c, d, g, h, i, j int64
	e = m.G0
	a = e - 64
	m.G0 = a
	c = 2
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	g = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = j
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	Fn811(m, l0, a+32, a+16, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h, i, j, k, c, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e == 72 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	Fn889(m, b+96, b+64)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l3))) = k
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn1946(m, l0, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 112
		return
	}
b:
	return
}
func Fn1050(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d float64
	var e, f, g int64
	var b, j, k, h, i, l, n, o int32
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b = base.I32_wrap_i64(e)
	if b != 9 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(c))+4)))
	if int32(uint32(k&4)>>2) != 0 {
		goto d
	}
	d = float64(0)
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	return
c:
	if b&-129 == 67 {
		goto a
	}
	if b < 6 {
		goto a
	}
	f = e & 4294967295
	h = base.I32_trunc_sat_f64_u(c)
	i = 0
	if base.B2i32(f != 7)|base.B2i32(h != i) == i {
		goto a
	}
	l = Fn984(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f != 7 {
		goto a
	}
	if l != h {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	return
d:
	d = float64(1)
	goto e
a:
	Fn2001(m, 42, 39944)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn1051(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d float64
	var e, f, g int64
	var b, j, k, h, i, l, n, o int32
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b = base.I32_wrap_i64(e)
	if b != 9 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(c))+4)))
	if int32(uint32(k&128)>>7) != 0 {
		goto d
	}
	d = float64(0)
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	return
c:
	if b&-129 == 67 {
		goto a
	}
	if b < 6 {
		goto a
	}
	f = e & 4294967295
	h = base.I32_trunc_sat_f64_u(c)
	i = 0
	if base.B2i32(f != 7)|base.B2i32(h != i) == i {
		goto a
	}
	l = Fn984(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f != 7 {
		goto a
	}
	if l != h {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	return
d:
	d = float64(1)
	goto e
a:
	Fn2001(m, 42, 39944)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn1055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f int32
	var c, g, h, i, j, k, l int64
	var n float64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto b
	}
	if c != 7 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(n) != 0 {
		goto a
	}
b:
	Fn2001(m, 42, 31888)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn937(m, l0, b+32, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 48
		return
	}
c:
	return
}
func Fn1059(m *base.Module, l0 float64) float64 {
	d := m.M
	var O, aq, B, P, Q, r, R, s, S int32
	var n, a, t, T, U, i, V, C, D, W, E, j, k, X, o, Y float64
	var b, Z, u, aa, ab, ac, v, w, F, ar, ad, ae, as, at, au, e float64
	var af, G, p, ag, c, ah, x, ai, aj, ak, y, z, H, av, al, am float64
	var aw, ax, ay, f, an, I, q float64
	var l, A, g, ao, J, K, h, ap, L, N int64
	O = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>52)) & 2047
	if 1023 < uint32(O) {
		goto j
	}
	n = base.F64_add(l0, float64(-1))
	a = base.F64_add(n, base.F64_sqrt(base.F64_add(base.F64_mul(n, n), base.F64_add(n, n))))
	aq = m.G0
	B = aq - 16
	m.G0 = B
	l = base.I64_reinterpret_f64(a)
	if 4601133429810003968 <= l {
		goto k
	}
	if l != -4616189618054758400 {
		goto l
	}
	k = base.F64_div(a, float64(0))
a:
	m.G0 = B + 16
	return k
j:
	if 1048 < uint32(O) {
		goto m
	}
	X = float64(-1)
	o = base.F64_add(base.F64_add(l0, l0), base.F64_div(X, base.F64_add(l0, base.F64_sqrt(base.F64_add(base.F64_mul(l0, l0), X)))))
	g = base.I64_reinterpret_f64(o)
	if 854320534781951 < uint64(g+-4606619468846596096) {
		goto n
	}
	if g != 4607182418800017408 {
		goto o
	}
	p = float64(0)
b:
	return p
f:
	D = base.F64_div(i, base.F64_add(i, float64(2)))
	W = base.F64_mul(i, base.F64_mul(i, float64(0.5)))
	E = base.F64_mul(D, D)
	j = base.F64_mul(E, E)
	k = base.F64_add(base.F64_mul(C, float64(0.6931471803691238)), base.F64_add(i, base.F64_sub(base.F64_add(base.F64_add(V, base.F64_mul(C, float64(1.9082149292705877e-10))), base.F64_mul(D, base.F64_add(W, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(E, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))))), W)))
	goto a
g:
	t = base.F64_add(a, float64(1))
	A = base.I64_reinterpret_f64(t)
	Q = base.I32_wrap_i64(int64(uint64(A)>>32)) + 614242
	if 4847738649376194560 <= uint64(A) {
		U = float64(0)
		goto p
	}
	if 4613551468752928767 < uint64(A) {
		goto q
	}
	T = base.F64_sub(a, base.F64_add(t, float64(-1)))
r:
	U = base.F64_div(T, t)
p:
	i = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(Q&1048575+1072079006)<<32|A&4294967295), float64(-1))
	V = U
	C = base.F64_convert_i32_s(int32(uint32(Q)>>20) + -1023)
	goto f
l:
	if uint64(l) < 13830554455654793216 {
		goto s
	}
	k = base.F64_div(base.F64_sub(a, a), float64(0))
	goto a
k:
	if 9218868437227405311 < uint64(l) {
		k = a
		goto a
	}
	goto g
s:
	P = base.I32_wrap_i64(int64(uint64(l) >> 32))
	if 2034237439 < uint32(P<<1) {
		goto t
	}
	if P&2146435072 != 0 {
		k = a
		goto a
	}
	*(*float32)(unsafe.Add(d, uint32(B)+12)) = base.F32_demote_f64(a)
	k = a
	goto a
t:
	if 13822319959671308288 <= uint64(l) {
		goto g
	}
	i = a
	V = float64(0)
	C = float64(0)
	goto f
q:
	T = base.F64_add(base.F64_sub(a, t), float64(1))
	goto r
m:
	h = base.I64_reinterpret_f64(l0)
	if 854320534781951 < uint64(h+-4606619468846596096) {
		goto u
	}
	if h != 4607182418800017408 {
		goto v
	}
	q = float64(0)
c:
	return base.F64_add(q, float64(0.6931471805599453))
h:
	K = J + -4604367669032910848
	r = base.I32_wrap_i64(int64(uint64(K)>>45)) & 127 << 4
	ar = *(*float64)(unsafe.Add(d, uint32(r)+uint32(_consts[53])))
	R = 20
	ad = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(K)>>52)) << (uint(R) % 32) >> (uint(R) % 32))
	ae = base.F64_add(ar, base.F64_mul(ad, float64(0.6931471805598903)))
	as = *(*float64)(unsafe.Add(d, uint32(r)+uint32(_consts[54])))
	at = *(*float64)(unsafe.Add(d, uint32(r)+uint32(_consts[55])))
	au = *(*float64)(unsafe.Add(d, uint32(r)+uint32(_consts[56])))
	e = base.F64_mul(as, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(J-K&-4503599627370496), at), au))
	af = base.F64_add(ae, e)
	G = base.F64_mul(e, e)
	p = base.F64_add(af, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(ad, float64(5.497923018708371e-14)), base.F64_add(e, base.F64_sub(ae, af))), base.F64_mul(G, float64(-0.5000000000000001))), base.F64_mul(base.F64_mul(e, G), base.F64_add(base.F64_add(base.F64_mul(e, float64(-0.2499999999622955)), float64(0.33333333331825593)), base.F64_mul(G, base.F64_add(base.F64_mul(e, float64(-0.16667054827627667)), float64(0.20000304511814496)))))))
	goto b
d:
	p = F
	goto b
o:
	b = base.F64_add(o, float64(-1))
	Z = base.F64_mul(b, float64(1.34217728e+08))
	u = base.F64_sub(base.F64_add(b, Z), Z)
	aa = float64(-0.5)
	ab = base.F64_mul(base.F64_mul(u, u), aa)
	ac = base.F64_add(b, ab)
	v = base.F64_mul(b, b)
	w = base.F64_mul(b, v)
	F = base.F64_add(ac, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(b, float64(-0.24999999999998432)), float64(0.3333333333333352)), base.F64_mul(v, float64(0.19999999999320328))), base.F64_mul(w, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(b, float64(0.14285715076560868)), float64(-0.16666666669929706)), base.F64_mul(v, float64(-0.12499997863982555))), base.F64_mul(w, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(b, float64(-0.10000486757818193)), float64(0.11110712032936046)), base.F64_mul(v, float64(0.09181994006195467))), base.F64_mul(w, float64(-0.08328363062289341)))))))), base.F64_add(base.F64_add(ab, base.F64_sub(b, ac)), base.F64_mul(base.F64_add(b, u), base.F64_mul(base.F64_sub(b, u), aa)))))
	goto d
n:
	if 9232379236109516800 <= uint64(g+-9218868437227405312) {
		J = g
		goto h
	}
	if base.F64_ne(o, float64(0)) == 0 {
		p = math.Float64frombits(uint64(0xfff0000000000000))
		goto b
	}
	if g == 9218868437227405312 {
		p = o
		goto b
	}
	Y = math.Float64frombits(uint64(0x7ff8000000000000))
	if g < 0 {
		F = Y
		goto d
	}
	ao = 9218868437227405312
	if g&ao == ao {
		F = Y
		goto d
	}
	J = base.I64_reinterpret_f64(base.F64_mul(o, float64(4.503599627370496e+15))) + -234187180623265792
	goto h
i:
	N = L + -4604367669032910848
	s = base.I32_wrap_i64(int64(uint64(N)>>45)) & 127 << 4
	av = *(*float64)(unsafe.Add(d, uint32(s)+uint32(_consts[53])))
	S = 20
	al = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(N)>>52)) << (uint(S) % 32) >> (uint(S) % 32))
	am = base.F64_add(av, base.F64_mul(al, float64(0.6931471805598903)))
	aw = *(*float64)(unsafe.Add(d, uint32(s)+uint32(_consts[54])))
	ax = *(*float64)(unsafe.Add(d, uint32(s)+uint32(_consts[55])))
	ay = *(*float64)(unsafe.Add(d, uint32(s)+uint32(_consts[56])))
	f = base.F64_mul(aw, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(L-N&-4503599627370496), ax), ay))
	an = base.F64_add(am, f)
	I = base.F64_mul(f, f)
	q = base.F64_add(an, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(al, float64(5.497923018708371e-14)), base.F64_add(f, base.F64_sub(am, an))), base.F64_mul(I, float64(-0.5000000000000001))), base.F64_mul(base.F64_mul(f, I), base.F64_add(base.F64_add(base.F64_mul(f, float64(-0.2499999999622955)), float64(0.33333333331825593)), base.F64_mul(I, base.F64_add(base.F64_mul(f, float64(-0.16667054827627667)), float64(0.20000304511814496)))))))
	goto c
e:
	q = H
	goto c
v:
	c = base.F64_add(l0, float64(-1))
	ah = base.F64_mul(c, float64(1.34217728e+08))
	x = base.F64_sub(base.F64_add(c, ah), ah)
	ai = float64(-0.5)
	aj = base.F64_mul(base.F64_mul(x, x), ai)
	ak = base.F64_add(c, aj)
	y = base.F64_mul(c, c)
	z = base.F64_mul(c, y)
	H = base.F64_add(ak, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(c, float64(-0.24999999999998432)), float64(0.3333333333333352)), base.F64_mul(y, float64(0.19999999999320328))), base.F64_mul(z, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(c, float64(0.14285715076560868)), float64(-0.16666666669929706)), base.F64_mul(y, float64(-0.12499997863982555))), base.F64_mul(z, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(c, float64(-0.10000486757818193)), float64(0.11110712032936046)), base.F64_mul(y, float64(0.09181994006195467))), base.F64_mul(z, float64(-0.08328363062289341)))))))), base.F64_add(base.F64_add(aj, base.F64_sub(c, ak)), base.F64_mul(base.F64_add(c, x), base.F64_mul(base.F64_sub(c, x), ai)))))
	goto e
u:
	if 9232379236109516800 <= uint64(h+-9218868437227405312) {
		L = h
		goto i
	}
	if base.F64_ne(l0, float64(0)) == 0 {
		q = math.Float64frombits(uint64(0xfff0000000000000))
		goto c
	}
	if h == 9218868437227405312 {
		q = l0
		goto c
	}
	ag = math.Float64frombits(uint64(0x7ff8000000000000))
	if h < 0 {
		H = ag
		goto e
	}
	ap = 9218868437227405312
	if h&ap == ap {
		H = ag
		goto e
	}
	L = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) + -234187180623265792
	goto i
}
func Fn1067(m *base.Module, l0 float64, l1 int64, l2 int64) float64 {
	var d, c, e, a, b, f, g, h, i float64
	var j int64
	if l2&2147483648 != 0 {
		j = l1 + 4602678819172646912
		c = base.F64_reinterpret_i64(j)
		e = base.F64_mul(c, l0)
		a = base.F64_add(e, c)
		if base.F64_lt(base.F64_abs(a), float64(1)) == 0 {
			i = a
		} else {
			if base.F64_lt(a, float64(0)) != 0 {
				b = float64(-1)
			} else {
				b = float64(1)
			}
			f = base.F64_add(a, b)
			g = base.F64_sub(base.F64_add(f, base.F64_add(base.F64_add(e, base.F64_sub(c, a)), base.F64_add(a, base.F64_sub(b, f)))), b)
			if base.F64_eq(g, float64(0)) != 0 {
				h = base.F64_reinterpret_i64(j & int64(-9223372036854775807-1))
			} else {
				h = g
			}
			i = h
		}
		return base.F64_mul(i, float64(2.2250738585072014e-308))
	}
	d = base.F64_reinterpret_i64(l1 + -4544132024016830464)
	return base.F64_mul(base.F64_add(base.F64_mul(d, l0), d), float64(5.486124068793689e+303))
}
func Fn1072(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var c, d, e, k, l, n, o int64
	f = m.G0
	b = f - 64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 13 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 0 {
		goto c
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l2))) = c
c:
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	e = -4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn710(m, l0, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.G0 = b + 64
	return
b:
	Fn2001(m, 42, 47320)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn1076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, d, f, g int32
	var c, h, i, j, k, l, n int64
	e = m.G0
	b = e - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 6 {
		goto a
	}
	if d == 33 {
		goto a
	}
	Fn2001(m, 42, 43408)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn1946(m, l0, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 80
		return
	}
b:
	return
}
func Fn1081(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, d, v, w, k, h int32
	var x, y, z, A, B, i int64
	var f, n, o, c, p, q, e, r, b, l, j, s, t, g float64
	u = m.G0
	d = u - 32
	m.G0 = d
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 1 {
		k = l1
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 1 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = z
	k = d + 16
b:
	f = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	i = base.I64_reinterpret_f64(f)
	h = base.I32_wrap_i64(int64(uint64(i)>>32)) & 2147483647
	if uint32(h) < 1072693248 {
		goto e
	}
	if h+-1072693248|base.I32_wrap_i64(i) != 0 {
		goto f
	}
	if -1 < i {
		goto g
	}
	n = float64(3.141592653589793)
h:
	g = n
a:
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = d + 32
	return
d:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = B
	Fn749(m, d+16, d)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		k = d + 16
		goto b
	}
	return
e:
	if uint32(h) < 1071644672 {
		goto i
	}
	if -1 < i {
		goto j
	}
	o = float64(1)
	c = base.F64_mul(base.F64_add(f, o), float64(0.5))
	p = base.F64_sqrt(c)
	q = base.F64_sub(float64(1.5707963267948966), base.F64_add(p, base.F64_add(base.F64_mul(p, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), o))), float64(-6.123233995736766e-17))))
	g = base.F64_add(q, q)
	goto a
f:
	g = base.F64_div(float64(0), base.F64_sub(f, f))
	goto a
g:
	n = float64(0)
	goto h
c:
	g = t
	goto a
j:
	r = float64(1)
	b = base.F64_mul(base.F64_sub(r, f), float64(0.5))
	l = base.F64_sqrt(b)
	j = base.F64_reinterpret_i64(base.I64_reinterpret_f64(l) & -4294967296)
	s = base.F64_add(base.F64_add(base.F64_div(base.F64_sub(b, base.F64_mul(j, j)), base.F64_add(l, j)), base.F64_mul(l, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), r)))), j)
	t = base.F64_add(s, s)
	goto c
i:
	if uint32(h) < 1012924417 {
		t = float64(1.5707963267948966)
		goto c
	}
	e = base.F64_mul(f, f)
	g = base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(f, base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), f), float64(1.5707963267948966))
	goto a
}
func Fn1082(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, e, g int32
	var l, n, o, p, q int64
	var c, d, r, h, s, t, f float64
	i = m.G0
	b = i - 32
	m.G0 = b
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if l == 1 {
		e = l1
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 1 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	e = b + 16
a:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	g = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>52)) & 2047
	if 1023 < uint32(g) {
		goto d
	}
	d = base.F64_add(c, float64(-1))
	r = Fn458(m, base.F64_add(d, base.F64_sqrt(base.F64_add(base.F64_mul(d, d), base.F64_add(d, d)))))
	a = m.M
	f = r
b:
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 32
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	Fn749(m, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		e = b + 16
		goto a
	}
	return
d:
	if !(1048 < uint32(g)) {
		h = float64(-1)
		s = Fn2143(m, base.F64_add(base.F64_add(c, c), base.F64_div(h, base.F64_add(c, base.F64_sqrt(base.F64_add(base.F64_mul(c, c), h))))))
		a = m.M
		f = s
		goto b
	}
	t = Fn2143(m, c)
	a = m.M
	f = base.F64_add(t, float64(0.6931471805599453))
	goto b
}
func Fn1084(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, g, h, i, j, k, v int32
	var w, x, y, z, A, l, n, o int64
	var c, f, e, d, p, q, r float64
	s = m.G0
	b = s - 32
	m.G0 = b
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 1 {
		g = l1
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 1 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	g = b + 16
a:
	c = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	l = base.I64_reinterpret_f64(c)
	h = base.I32_wrap_i64(int64(uint64(l)>>32)) & 2147483647
	if uint32(h) < 2146435072 {
		goto c
	}
	r = base.F64_add(c, c)
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 32
	return
b:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn749(m, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		g = b + 16
		goto a
	}
	return
c:
	if uint32(h) < 1048576 {
		goto e
	}
	o = l
	j = h
	k = 715094163
f:
	v = base.I32_div_u_s(j, int32(3))
	f = base.F64_reinterpret_i64(base.I64_extend_i32_u(v+k)<<32 | o&int64(-9223372036854775807-1))
	e = base.F64_mul(base.F64_mul(f, f), base.F64_div(f, c))
	d = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(e, base.F64_mul(e, e)), base.F64_add(base.F64_mul(e, float64(0.14599619288661245)), float64(-0.758397934778766))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(1.6214297201053545)), float64(-1.8849797954337717))), float64(1.87595182427177))), f))&-1073741824 + 2147483648)
	p = base.F64_div(c, base.F64_mul(d, d))
	q = base.F64_add(base.F64_mul(base.F64_div(base.F64_sub(p, d), base.F64_add(base.F64_add(d, d), p)), d), d)
g:
	r = q
	goto d
e:
	n = base.I64_reinterpret_f64(base.F64_mul(c, float64(1.8014398509481984e+16)))
	i = base.I32_wrap_i64(int64(uint64(n)>>32)) & 2147483647
	if i == 0 {
		q = c
		goto g
	}
	o = n
	j = i
	k = 696219795
	goto f
}
func Fn1085(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var E, d, F, G, l, i, s, n, e int32
	var H, I, J, K, L, o int64
	var c, t, j, k, u, a, p, v, f, w, x, y, h, z, A, q float64
	var B, C, D, r, g float64
	E = m.G0
	d = E - 32
	m.G0 = d
	H = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if H == 1 {
		l = l1
		goto d
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if F != 1 {
		goto g
	}
	I = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = J
	l = d + 16
d:
	c = *(*float64)(unsafe.Add(b, uint32(l)))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	o = base.I64_reinterpret_f64(c)
	i = base.I32_wrap_i64(int64(uint64(o)>>32)) & 2147483647
	if uint32(i) < 1078159482 {
		goto h
	}
	if base.F64_ne(c, c) != 0 {
		r = c
		goto b
	}
	if 0 <= o {
		goto i
	}
	g = float64(-1)
a:
	*(*float64)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = d + 32
	return
g:
	K = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(d))) = L
	Fn749(m, d+16, d)
	b = m.M
	G = m.ExcPending
	if G == 0 {
		l = d + 16
		goto d
	}
	return
b:
	g = r
	goto a
e:
	v = base.F64_mul(a, float64(0.5))
	f = base.F64_mul(a, v)
	w = base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	x = base.F64_sub(float64(3), base.F64_mul(w, v))
	y = base.F64_mul(f, base.F64_div(base.F64_sub(w, x), base.F64_sub(float64(6), base.F64_mul(a, x))))
	if e != 0 {
		goto j
	}
	g = base.F64_sub(a, base.F64_sub(base.F64_mul(a, y), f))
	goto a
k:
	if uint32(i) < 1016070144 {
		r = c
		goto b
	}
	a = c
	e = 0
	p = float64(0)
	goto e
c:
	u = base.F64_sub(j, k)
	a = u
	e = n
	p = base.F64_sub(base.F64_sub(j, u), k)
	goto e
f:
	s = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(c, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), c)))
	t = base.F64_convert_i32_s(s)
	n = s
	j = base.F64_add(c, base.F64_mul(t, float64(-0.6931471803691238)))
	k = base.F64_mul(t, float64(1.9082149292705877e-10))
	goto c
h:
	if uint32(i) < 1071001155 {
		goto k
	}
	if 1072734897 < uint32(i) {
		goto f
	}
	if o < 0 {
		goto l
	}
	n = 1
	j = base.F64_add(c, float64(-0.6931471803691238))
	k = float64(1.9082149292705877e-10)
	goto c
i:
	if base.F64_gt(c, float64(709.782712893384)) == 0 {
		goto f
	}
	g = base.F64_mul(c, float64(8.98846567431158e+307))
	goto a
l:
	n = -1
	j = base.F64_add(c, float64(0.6931471803691238))
	k = float64(-1.9082149292705877e-10)
	goto c
j:
	h = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(y, p)), p), f)
	switch e + 1 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	A = base.F64_reinterpret_i64(base.I64_extend_i32_u(e+1023) << 52)
	if uint32(e) < 57 {
		goto o
	}
	q = base.F64_add(base.F64_sub(a, h), float64(1))
	if e == 1024 {
		goto p
	}
	B = base.F64_mul(q, A)
q:
	g = base.F64_add(B, float64(-1))
	goto a
n:
	if base.F64_lt(a, float64(-0.25)) == 0 {
		goto r
	}
	g = base.F64_mul(base.F64_sub(h, base.F64_add(a, float64(0.5))), float64(-2))
	goto a
m:
	g = base.F64_add(base.F64_mul(base.F64_sub(a, h), float64(0.5)), float64(-0.5))
	goto a
r:
	z = base.F64_sub(a, h)
	g = base.F64_add(base.F64_add(z, z), float64(1))
	goto a
o:
	C = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-e) << 52)
	if 19 < uint32(e) {
		goto s
	}
	D = base.F64_add(base.F64_sub(float64(1), C), base.F64_sub(a, h))
t:
	r = base.F64_mul(D, A)
	goto b
p:
	B = base.F64_mul(base.F64_add(q, q), float64(8.98846567431158e+307))
	goto q
s:
	D = base.F64_add(base.F64_sub(a, base.F64_add(h, C)), float64(1))
	goto t
}
func Fn1087(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, c, C, D, l, h, r int32
	var E, F, G, H, I, d, s, n, o int64
	var f, t, b, u, i, v, w, x, j, k, p, J, y, z, K, L float64
	var N, e, A, q, g float64
	B = m.G0
	c = B - 32
	m.G0 = c
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if E == 1 {
		l = l1
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 1 {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	l = c + 16
c:
	f = *(*float64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	d = base.I64_reinterpret_f64(f)
	if 854320534781951 < uint64(d+-4606619468846596096) {
		goto f
	}
	if d != 4607182418800017408 {
		goto g
	}
	g = float64(0)
a:
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = c + 32
	return
e:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	Fn749(m, c+16, c)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		l = c + 16
		goto c
	}
	return
d:
	o = n + -4604367669032910848
	h = base.I32_wrap_i64(int64(uint64(o)>>45)) & 127 << 4
	J = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	r = 20
	y = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(o)>>52)) << (uint(r) % 32) >> (uint(r) % 32))
	z = base.F64_add(J, base.F64_mul(y, float64(0.6931471805598903)))
	K = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	L = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	N = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	e = base.F64_mul(K, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(n-o&-4503599627370496), L), N))
	A = base.F64_add(z, e)
	q = base.F64_mul(e, e)
	g = base.F64_add(A, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(y, float64(5.497923018708371e-14)), base.F64_add(e, base.F64_sub(z, A))), base.F64_mul(q, float64(-0.5000000000000001))), base.F64_mul(base.F64_mul(e, q), base.F64_add(base.F64_add(base.F64_mul(e, float64(-0.2499999999622955)), float64(0.33333333331825593)), base.F64_mul(q, base.F64_add(base.F64_mul(e, float64(-0.16667054827627667)), float64(0.20000304511814496)))))))
	goto a
b:
	g = p
	goto a
g:
	b = base.F64_add(f, float64(-1))
	u = base.F64_mul(b, float64(1.34217728e+08))
	i = base.F64_sub(base.F64_add(b, u), u)
	v = float64(-0.5)
	w = base.F64_mul(base.F64_mul(i, i), v)
	x = base.F64_add(b, w)
	j = base.F64_mul(b, b)
	k = base.F64_mul(b, j)
	p = base.F64_add(x, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(b, float64(-0.24999999999998432)), float64(0.3333333333333352)), base.F64_mul(j, float64(0.19999999999320328))), base.F64_mul(k, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(b, float64(0.14285715076560868)), float64(-0.16666666669929706)), base.F64_mul(j, float64(-0.12499997863982555))), base.F64_mul(k, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(b, float64(-0.10000486757818193)), float64(0.11110712032936046)), base.F64_mul(j, float64(0.09181994006195467))), base.F64_mul(k, float64(-0.08328363062289341)))))))), base.F64_add(base.F64_add(w, base.F64_sub(b, x)), base.F64_mul(base.F64_add(b, i), base.F64_mul(base.F64_sub(b, i), v)))))
	goto b
f:
	if 9232379236109516800 <= uint64(d+-9218868437227405312) {
		n = d
		goto d
	}
	if base.F64_ne(f, float64(0)) == 0 {
		g = math.Float64frombits(uint64(0xfff0000000000000))
		goto a
	}
	if d == 9218868437227405312 {
		g = f
		goto a
	}
	t = math.Float64frombits(uint64(0x7ff8000000000000))
	if d < 0 {
		p = t
		goto b
	}
	s = 9218868437227405312
	if d&s == s {
		p = t
		goto b
	}
	n = base.I64_reinterpret_f64(base.F64_mul(f, float64(4.503599627370496e+15))) + -234187180623265792
	goto d
}
func Fn1088(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, h, t, u, i, v int32
	var F, G, H, I, J, c, j, k, l, n int64
	var f, o, g, d, p, q, w, x, y, z, r, s, e, A, B float64
	C = m.G0
	b = C - 32
	m.G0 = b
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if F == 1 {
		h = l1
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D != 1 {
		goto d
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	h = b + 16
b:
	f = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = base.I64_reinterpret_f64(f)
	if 4503599627370496 <= c {
		goto e
	}
	t = base.F64_eq(f, float64(0))
	if t != 0 {
		goto f
	}
	o = math.Float64frombits(uint64(0x7ff8000000000000))
g:
	if t != 0 {
		g = o
		goto a
	}
	if c < 0 {
		g = o
		goto a
	}
	l = int64(uint64(base.I64_reinterpret_f64(base.F64_mul(f, float64(1.8014398509481984e+16)))) >> 32)
	i = -1077
	n = c & 4294967295
c:
	v = base.I32_wrap_i64(l) + 614242
	d = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(v&1048575+1072079006)<<32|n), float64(-1))
	p = base.F64_mul(d, base.F64_mul(d, float64(0.5)))
	q = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(d, p)) & -4294967296)
	w = float64(1.4426950407214463)
	x = base.F64_mul(q, w)
	y = base.F64_convert_i32_s(int32(uint32(v)>>20) + i)
	z = base.F64_add(x, y)
	r = base.F64_div(d, base.F64_add(d, float64(2)))
	s = base.F64_mul(r, r)
	e = base.F64_mul(s, s)
	A = base.F64_add(base.F64_sub(base.F64_sub(d, q), p), base.F64_mul(r, base.F64_add(p, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(s, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))))
	B = base.F64_add(z, base.F64_add(base.F64_add(x, base.F64_sub(y, z)), base.F64_add(base.F64_mul(A, w), base.F64_mul(base.F64_add(A, q), float64(1.6751713164886512e-10)))))
h:
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 32
	return
d:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn749(m, b+16, b)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		h = b + 16
		goto b
	}
	return
a:
	B = g
	goto h
e:
	if 9218868437227405311 < uint64(c) {
		g = f
		goto a
	}
	j = c & 4294967295
	u = -1023
	k = int64(uint64(c) >> 32)
	if k != 1072693248 {
		l = k
		i = u
		n = j
		goto c
	}
	if j != 0 {
		l = k
		i = u
		n = j
		goto c
	}
	g = float64(0)
	goto a
f:
	o = math.Float64frombits(uint64(0xfff0000000000000))
	goto g
}
func Fn1090(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, f, q, g int32
	var r, s, t, u, v, e int64
	var h, c, i, w, j, k, d, l float64
	n = m.G0
	b = n - 32
	m.G0 = b
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r == 1 {
		f = l1
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 1 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	f = b + 16
b:
	h = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	q = m.G0
	g = q - 16
	m.G0 = g
	c = base.F64_abs(h)
	e = base.I64_reinterpret_f64(c)
	if uint64(e) < 4603122931675955200 {
		goto d
	}
	if uint64(e) <= 4626322721511309311 {
		goto e
	}
	d = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), c), float64(1))
a:
	m.G0 = g + 16
	if base.I64_reinterpret_f64(h) < 0 {
		goto f
	}
	l = d
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 32
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn749(m, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		f = b + 16
		goto b
	}
	return
d:
	if 4598272728187797503 < uint64(e) {
		goto h
	}
	if uint64(e) < 4503599627370496 {
		goto i
	}
	j = Fn457(m, base.F64_mul(c, float64(-2)))
	a = m.M
	d = base.F64_div(base.F64_neg(j), base.F64_add(j, float64(2)))
	goto a
e:
	i = float64(2)
	w = Fn457(m, base.F64_add(c, c))
	a = m.M
	d = base.F64_sub(float64(1), base.F64_div(i, base.F64_add(w, i)))
	goto a
h:
	k = Fn457(m, base.F64_add(c, c))
	a = m.M
	d = base.F64_div(k, base.F64_add(k, float64(2)))
	goto a
i:
	*(*float32)(unsafe.Add(a, uint32(g)+12)) = base.F32_demote_f64(c)
	d = c
	goto a
f:
	l = base.F64_neg(d)
	goto g
}
func Fn1091(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	var l, n float64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto a
	}
	if c != 7 {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(l) == 0 {
		goto a
	}
c:
	if base.I32_wrap_i64(c) != 33 {
		goto d
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn858(m, b+32, b, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
e:
	n = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(n))
	m.G0 = b + 48
	return
a:
	Fn2001(m, 42, 5760)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	Fn678(m, b+32, b+16, 5)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
b:
	return
}
func Fn1092(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	var j, k float64
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto a
	}
	if c != 7 {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto a
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 0 {
		goto b
	}
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(k) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4674575884512919552
d:
	m.G0 = b + 16
	return
a:
	Fn2001(m, 42, 45160)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	Fn898(m, l0, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto d
	}
e:
	return
}
func Fn1095(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, d, c, g, h, i, j int32
	var k float64
	var l, e, n, o int64
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = d + base.I32_trunc_sat_f64_u(k)
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(g) <= uint32(l2) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(h) <= uint32(l2) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+i+l2<<3)))
	if l == 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
b:
	m.G0 = b + 16
	return
a:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn689(m, l0, b, l2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
	return
}
func Fn1103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, c, f, g, h, i, e, d, j, k, l int32
	var o float64
	_ = n
	if l4 <= l0 {
		l = l4
	} else {
		n = 0
		b = *(*int32)(unsafe.Add(a, _consts[0]))
		o = *(*float64)(unsafe.Add(a, _consts[59]))
		c = base.I32_trunc_sat_f64_u(o) + l4<<3 + -8
		f = l4
		for {
			g = 2147483647
			if uint32(c) < uint32(g) {
				h = c
			} else {
				h = g
			}
			i = b + h
			e = *(*int32)(unsafe.Add(a, uint32(i)+4))
			d = *(*int32)(unsafe.Add(a, uint32(i)))
			if 65535 < d {
				j = d << 2
				if 131071 < uint32(d) {
					*(*int32)(unsafe.Add(a, uint32(b+l3+j)+uint32(_consts[60]))) = e
				} else {
					*(*int32)(unsafe.Add(a, uint32(b+l2+j)+uint32(_consts[61]))) = e
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(b+l1+d<<2))) = e
			}
			k = f + -1
			if l0 < k {
				c = c + -8
				f = k
				continue
			}
			break
			break
		}
		l = l0
	}
	return l
}
func Fn1109(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, b int32
	_ = f
	switch l0 + -68 {
	case 0, 15, 19, 32, 47, 51:
		goto b
	default:
	}
	c = -1
	if l0&-33 != 80 {
		b = c
		goto a
	}
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[63]))
	if e&144 == d {
		b = c
		goto a
	}
b:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = g + 1
	h = Fn910(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	b = h
a:
	return b
c:
	return 0
}
func Fn1116(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h int32
	var i, c float64
	var j, k int64
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 9 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(i))+4)))
	if int32(uint32(g&64)>>6) != 0 {
		goto b
	}
	c = float64(0)
c:
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
d:
	m.G0 = b + 16
	return
a:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	Fn821(m, l0, b, 64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	goto d
b:
	c = float64(1)
	goto c
e:
	return
}
func Fn1117(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h int32
	var i, c float64
	var j, k int64
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 9 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(i))+4)))
	if int32(uint32(g&16)>>4) != 0 {
		goto b
	}
	c = float64(0)
c:
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
d:
	m.G0 = b + 16
	return
a:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	Fn821(m, l0, b, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	goto d
b:
	c = float64(1)
	goto c
e:
	return
}
func Fn1125(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g int32
	var h, i, j, k int64
	var c, d float64
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 1 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
b:
	c = *(*float64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if base.F64_ne(c, c) != 0 {
		goto c
	}
	d = float64(0)
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 32
	return
a:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	Fn749(m, b+16, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto b
	}
	return
c:
	d = float64(1)
	goto d
}
func Fn1126(m *base.Module, l0 float64) float64 {
	A := m.M
	var b, o, p, a, g, q, r, c, s, i, j, t, k, d, e, l float64
	var u float64
	var v, f, h int64
	var w, z, n, x, y int32
	b = base.F64_abs(l0)
	v = base.I64_reinterpret_f64(l0)
	w = base.I32_wrap_i64(int64(uint64(v)>>52)) & 2047
	if 1021 < uint32(w) {
		goto d
	}
	if uint32(w) < 991 {
		l = b
		goto e
	}
	o = base.F64_add(b, b)
	a = base.F64_add(o, base.F64_div(base.F64_mul(b, o), base.F64_sub(float64(1), b)))
f:
	z = m.G0
	n = z - 16
	m.G0 = n
	f = base.I64_reinterpret_f64(a)
	if 4601133429810003968 <= f {
		goto g
	}
	if f != -4616189618054758400 {
		goto h
	}
	e = base.F64_div(a, float64(0))
a:
	m.G0 = n + 16
	l = base.F64_mul(e, float64(0.5))
e:
	if v < 0 {
		goto i
	}
	u = l
j:
	return u
d:
	p = base.F64_div(b, base.F64_sub(float64(1), b))
	a = base.F64_add(p, p)
	goto f
b:
	j = base.F64_div(c, base.F64_add(c, float64(2)))
	t = base.F64_mul(c, base.F64_mul(c, float64(0.5)))
	k = base.F64_mul(j, j)
	d = base.F64_mul(k, k)
	e = base.F64_add(base.F64_mul(i, float64(0.6931471803691238)), base.F64_add(c, base.F64_sub(base.F64_add(base.F64_add(s, base.F64_mul(i, float64(1.9082149292705877e-10))), base.F64_mul(j, base.F64_add(t, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(k, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))))), t)))
	goto a
c:
	g = base.F64_add(a, float64(1))
	h = base.I64_reinterpret_f64(g)
	y = base.I32_wrap_i64(int64(uint64(h)>>32)) + 614242
	if 4847738649376194560 <= uint64(h) {
		r = float64(0)
		goto k
	}
	if 4613551468752928767 < uint64(h) {
		goto l
	}
	q = base.F64_sub(a, base.F64_add(g, float64(-1)))
m:
	r = base.F64_div(q, g)
k:
	c = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(y&1048575+1072079006)<<32|h&4294967295), float64(-1))
	s = r
	i = base.F64_convert_i32_s(int32(uint32(y)>>20) + -1023)
	goto b
h:
	if uint64(f) < 13830554455654793216 {
		goto n
	}
	e = base.F64_div(base.F64_sub(a, a), float64(0))
	goto a
g:
	if 9218868437227405311 < uint64(f) {
		e = a
		goto a
	}
	goto c
n:
	x = base.I32_wrap_i64(int64(uint64(f) >> 32))
	if 2034237439 < uint32(x<<1) {
		goto o
	}
	if x&2146435072 != 0 {
		e = a
		goto a
	}
	*(*float32)(unsafe.Add(A, uint32(n)+12)) = base.F32_demote_f64(a)
	e = a
	goto a
o:
	if 13822319959671308288 <= uint64(f) {
		goto c
	}
	c = a
	s = float64(0)
	i = float64(0)
	goto b
l:
	q = base.F64_add(base.F64_sub(a, g), float64(1))
	goto m
i:
	u = base.F64_neg(l)
	goto j
}
func Fn1137(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 11 {
		goto a
	}
	Fn2001(m, 42, 33800)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn854(m, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		n = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 80
		return
	}
b:
	return
}
func Fn1141(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, n, d, e, o, f, g, h, c, i, p int32
	var q, b, j float64
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 13 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = n + base.I32_trunc_sat_f64_u(q)
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if l <= e {
		goto c
	}
	j = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	return
b:
	Fn2001(m, 42, 44768)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = o & 2147483647
	if 2147483645 < uint32(f) {
		goto f
	}
	b = base.F64_convert_i32_u(f)
g:
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto a
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto a
	}
	c = base.I32_trunc_sat_f64_s(b)
h:
	if c < 0 {
		goto i
	}
	i = c
j:
	j = base.F64_convert_i32_u(i)
	goto d
a:
	if base.F64_lt(b, float64(0)) != 0 {
		goto k
	}
	g = 2147483647
l:
	if base.F64_ne(b, b) != 0 {
		goto m
	}
	h = g
n:
	c = h
	goto h
f:
	b = float64(-1)
	goto g
k:
	g = -2147483648
	goto l
m:
	h = 0
	goto n
i:
	i = e
	goto j
e:
	return
}
func Fn1142(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, i, j, c, d, e, f, k int32
	var l, a, g float64
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if h != 13 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	l = *(*float64)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(i+base.I32_trunc_sat_f64_u(l))+4))
	c = j & 2147483647
	if 2147483645 < uint32(c) {
		goto c
	}
	a = base.F64_convert_i32_u(c)
d:
	if base.F64_gt(a, float64(-2.147483649e+09)) == 0 {
		goto a
	}
	if base.F64_lt(a, float64(2.147483648e+09)) == 0 {
		goto a
	}
	f = base.I32_trunc_sat_f64_s(a)
e:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	if -1 < f {
		goto f
	}
	g = float64(0)
g:
	*(*float64)(unsafe.Add(b, uint32(l0))) = g
	return
b:
	Fn2001(m, 42, 46528)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if base.F64_lt(a, float64(0)) != 0 {
		goto i
	}
	d = 2147483647
j:
	if base.F64_ne(a, a) != 0 {
		goto k
	}
	e = d
l:
	f = e
	goto e
c:
	a = float64(-1)
	goto d
i:
	d = -2147483648
	goto j
k:
	e = 0
	goto l
f:
	g = float64(1)
	goto g
h:
	return
}
func Fn1146(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h int32
	var c, d, i, j, k, l int64
	e = m.G0
	b = e - 64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 13 {
		goto a
	}
	Fn2001(m, 42, 47200)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	d = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn710(m, l0, b+32, b+16, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 64
		return
	}
b:
	return
}
func Fn1147(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g int64
	var h, i float64
	d = m.G0
	b = d - 32
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto b
	}
	if c != 7 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(h) != 0 {
		goto a
	}
b:
	Fn2001(m, 42, 38984)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn1148(m, b+16, b, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 53
	i = *(*float64)(unsafe.Add(a, uint32(b)+16))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(i))
	m.G0 = b + 32
	return
c:
	return
}
func Fn1149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g int64
	var h, i float64
	d = m.G0
	b = d - 32
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto b
	}
	if c != 7 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(h) != 0 {
		goto a
	}
b:
	Fn2001(m, 42, 38984)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn1148(m, b+16, b, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 53
	i = *(*float64)(unsafe.Add(a, uint32(b)+16))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(i))
	m.G0 = b + 32
	return
c:
	return
}
func Fn1167(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, j, y, k, f, h, o int32
	var z, A, B, C, D, l int64
	var e, p, q, g, c, n, d, r, s, E, F, t, u, i float64
	v = m.G0
	b = v - 32
	m.G0 = b
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if z == 1 {
		j = l1
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w != 1 {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	j = b + 16
c:
	e = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	y = m.G0
	k = y - 16
	m.G0 = k
	l = base.I64_reinterpret_f64(e)
	f = base.I32_wrap_i64(int64(uint64(l)>>32)) & 2147483647
	if uint32(f) < 1141899264 {
		goto e
	}
	if -1 < l {
		goto f
	}
	p = float64(-1.5707963267948966)
g:
	if base.F64_ne(e, e) != 0 {
		goto h
	}
	q = p
i:
	i = q
a:
	m.G0 = k + 16
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 32
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Fn749(m, b+16, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		j = b + 16
		goto c
	}
	return
e:
	if 1071382527 < uint32(f) {
		goto j
	}
	if uint32(f) < 1044381696 {
		goto k
	}
	c = e
	h = 0
b:
	n = base.F64_mul(c, c)
	d = base.F64_mul(n, n)
	r = base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	s = base.F64_mul(n, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(f) <= 1071382527 {
		goto l
	}
	o = h << 3
	E = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
	F = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	t = base.F64_sub(E, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(r, s)), F), c))
	if -1 < l {
		goto m
	}
	u = base.F64_neg(t)
n:
	i = u
	goto a
f:
	p = float64(1.5707963267948966)
	goto g
h:
	q = e
	goto i
j:
	g = base.F64_abs(e)
	if uint32(f) < 1072889856 {
		goto o
	}
	if 1073971200 <= uint32(f) {
		goto p
	}
	c = base.F64_div(base.F64_add(g, float64(-1.5)), base.F64_add(base.F64_mul(g, float64(1.5)), float64(1)))
	h = 2
	goto b
k:
	if 1048575 < uint32(f) {
		i = e
		goto a
	}
	*(*float32)(unsafe.Add(a, uint32(k)+12)) = base.F32_demote_f64(e)
	i = e
	goto a
q:
	c = base.F64_div(base.F64_add(base.F64_add(g, g), float64(-1)), base.F64_add(g, float64(2)))
	h = 0
	goto b
p:
	c = base.F64_div(float64(-1), g)
	h = 3
	goto b
o:
	if uint32(f) < 1072037888 {
		goto q
	}
	c = base.F64_div(base.F64_add(g, float64(-1)), base.F64_add(g, float64(1)))
	h = 1
	goto b
l:
	i = base.F64_sub(c, base.F64_mul(c, base.F64_add(r, s)))
	goto a
m:
	u = t
	goto n
}
func Fn1168(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, d, f int32
	var q, r, s, t, u, g int64
	var h, c, i, j, k, v, e, l float64
	n = m.G0
	b = n - 32
	m.G0 = b
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if q == 1 {
		d = l1
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 1 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	d = b + 16
a:
	h = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = base.F64_abs(h)
	g = base.I64_reinterpret_f64(h)
	f = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	if 1021 < uint32(f) {
		goto c
	}
	if uint32(f) < 991 {
		e = c
		goto d
	}
	i = base.F64_add(c, c)
	k = base.F64_add(i, base.F64_div(base.F64_mul(c, i), base.F64_sub(float64(1), c)))
e:
	v = Fn458(m, k)
	a = m.M
	e = base.F64_mul(v, float64(0.5))
d:
	if g < 0 {
		goto f
	}
	l = e
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 32
	return
b:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn749(m, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		d = b + 16
		goto a
	}
	return
c:
	j = base.F64_div(c, base.F64_sub(float64(1), c))
	k = base.F64_add(j, j)
	goto e
f:
	l = base.F64_neg(e)
	goto g
}
func Fn1170(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, c, d int32
	var s, t, u, v, w int64
	var e, j, f, g, k, l, x, n, h, o, i float64
	p = m.G0
	b = p - 32
	m.G0 = b
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if s == 1 {
		c = l1
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q != 1 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	c = b + 16
b:
	e = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	j = float64(1)
	if base.F64_eq(e, float64(0)) != 0 {
		h = j
		goto a
	}
	f = base.F64_abs(e)
	d = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072049729 < uint32(d) {
		goto e
	}
	if uint32(d) < 1045430272 {
		h = j
		goto a
	}
	g = Fn457(m, f)
	a = m.M
	k = float64(1)
	l = base.F64_add(g, k)
	i = base.F64_add(base.F64_div(base.F64_mul(g, g), base.F64_add(l, l)), k)
c:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 32
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn749(m, b+16, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = b + 16
		goto b
	}
	return
f:
	o = Fn2148(m, f)
	a = m.M
	i = base.F64_mul(base.F64_add(o, base.F64_div(float64(1), o)), float64(0.5))
	goto c
a:
	i = h
	goto c
e:
	if uint32(d) < 1082535490 {
		goto f
	}
	x = Fn2148(m, base.F64_add(f, float64(-1416.0996898839683)))
	a = m.M
	n = float64(2.247116418577895e+307)
	h = base.F64_mul(base.F64_mul(x, n), n)
	goto a
}
func Fn1171(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, c, w, x, i, j, k, l int32
	var y, z, A, B, C, n, d int64
	var b, D, o, p, q, r, s, e, f, t, u, E, g, h float64
	v = m.G0
	c = v - 32
	m.G0 = c
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y == 1 {
		i = l1
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w != 1 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	i = c + 16
c:
	b = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	if base.F64_ne(b, b) != 0 {
		g = b
		goto a
	}
	n = base.I64_reinterpret_f64(b)
	j = base.I32_wrap_i64(int64(uint64(n) >> 63))
	d = int64(uint64(n)>>32) & 2147483647
	if 1082532650 < uint64(d) {
		goto e
	}
	if uint64(d) <= 1071001154 {
		goto f
	}
	if uint64(d) <= 1072734898 {
		goto g
	}
h:
	D = *(*float64)(unsafe.Add(a, uint32(j<<3)+uint32(_consts[11])))
	k = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b, float64(1.4426950408889634)), D))
i:
	o = base.F64_convert_i32_s(k)
	p = base.F64_add(b, base.F64_mul(o, float64(-0.6931471803691238)))
	q = base.F64_mul(o, float64(1.9082149292705877e-10))
	r = p
	l = k
	s = q
	e = base.F64_sub(p, q)
j:
	f = base.F64_mul(e, e)
	t = base.F64_sub(e, base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	u = base.F64_add(base.F64_add(r, base.F64_sub(base.F64_div(base.F64_mul(e, t), base.F64_sub(float64(2), t)), s)), float64(1))
	if l == 0 {
		g = u
		goto a
	}
	E = Fn2137(m, u, l)
	a = m.M
	h = E
b:
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = c + 32
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	Fn749(m, c+16, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		i = c + 16
		goto c
	}
	return
a:
	h = g
	goto b
k:
	g = base.F64_add(b, float64(1))
	goto a
g:
	k = j ^ 1 - j
	goto i
f:
	if uint64(d) <= 1043333120 {
		goto k
	}
	r = b
	l = 0
	s = float64(0)
	e = b
	goto j
e:
	if 2146435072 < uint64(d) {
		g = b
		goto a
	}
	if base.F64_gt(b, float64(709.782712893384)) != 0 {
		h = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	if base.F64_lt(b, float64(-745.1332191019411)) == 0 {
		goto h
	}
	h = float64(0)
	goto b
}
func Fn1172(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c int32
	var g, h, i, j, k int64
	var l float64
	d = m.G0
	b = d - 32
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == 1 {
		c = l1
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 1 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	c = b + 16
a:
	l = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_promote_f32(base.F32_demote_f64(l))
	m.G0 = b + 32
	return
b:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	Fn749(m, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = b + 16
		goto a
	}
	return
}
func Fn1174(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, c, w, x, j, y, k, p, q int32
	var z, A, B, C, D, d, h int64
	var b, i, r, s, e, t, l, n, u, o, f, g float64
	v = m.G0
	c = v - 32
	m.G0 = c
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if z == 1 {
		j = l1
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w != 1 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	j = c + 16
b:
	b = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	y = m.G0
	k = y - 16
	m.G0 = k
	d = base.I64_reinterpret_f64(b)
	if 4601133429810003968 <= d {
		goto f
	}
	if d != -4616189618054758400 {
		goto g
	}
	g = base.F64_div(b, float64(0))
a:
	m.G0 = k + 16
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = c + 32
	return
e:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	Fn749(m, c+16, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		j = c + 16
		goto b
	}
	return
c:
	n = base.F64_div(e, base.F64_add(e, float64(2)))
	u = base.F64_mul(e, base.F64_mul(e, float64(0.5)))
	o = base.F64_mul(n, n)
	f = base.F64_mul(o, o)
	g = base.F64_add(base.F64_mul(l, float64(0.6931471803691238)), base.F64_add(e, base.F64_sub(base.F64_add(base.F64_add(t, base.F64_mul(l, float64(1.9082149292705877e-10))), base.F64_mul(n, base.F64_add(u, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(o, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))))), u)))
	goto a
d:
	i = base.F64_add(b, float64(1))
	h = base.I64_reinterpret_f64(i)
	q = base.I32_wrap_i64(int64(uint64(h)>>32)) + 614242
	if 4847738649376194560 <= uint64(h) {
		s = float64(0)
		goto h
	}
	if 4613551468752928767 < uint64(h) {
		goto i
	}
	r = base.F64_sub(b, base.F64_add(i, float64(-1)))
j:
	s = base.F64_div(r, i)
h:
	e = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(q&1048575+1072079006)<<32|h&4294967295), float64(-1))
	t = s
	l = base.F64_convert_i32_s(int32(uint32(q)>>20) + -1023)
	goto c
g:
	if uint64(d) < 13830554455654793216 {
		goto k
	}
	g = base.F64_div(base.F64_sub(b, b), float64(0))
	goto a
f:
	if 9218868437227405311 < uint64(d) {
		g = b
		goto a
	}
	goto d
k:
	p = base.I32_wrap_i64(int64(uint64(d) >> 32))
	if 2034237439 < uint32(p<<1) {
		goto l
	}
	if p&2146435072 != 0 {
		g = b
		goto a
	}
	*(*float32)(unsafe.Add(a, uint32(k)+12)) = base.F32_demote_f64(b)
	g = b
	goto a
l:
	if 13822319959671308288 <= uint64(d) {
		goto d
	}
	e = b
	t = float64(0)
	l = float64(0)
	goto c
i:
	r = base.F64_add(base.F64_sub(b, i), float64(1))
	goto j
}
func Fn1175(m *base.Module) float64 {
	a := m.M
	var i, c, d, j, k int32
	var g, h, l, n, e, b, f int64
	_, _, _ = i, j, k
	i = 0
	g = *(*int64)(unsafe.Add(a, _consts[66]))
	h = *(*int64)(unsafe.Add(a, _consts[67]))
	if g|h != 0 {
		e = g
		b = h
		goto b
	}
	c = Fn563(m, 33742400, 8)
	a = m.M
	if c != 0 {
		goto c
	}
d:
	if c != 0 {
		goto a
	}
	d = Fn563(m, 33742408, 8)
	a = m.M
	if d != 0 {
		goto e
	}
f:
	if d != 0 {
		goto a
	}
	j = 0
	l = *(*int64)(unsafe.Add(a, _consts[66]))
	n = *(*int64)(unsafe.Add(a, _consts[67]))
	e = l | 1
	b = n
b:
	k = 0
	f = e ^ b
	*(*int64)(unsafe.Add(a, _consts[66])) = base.I64_rotl(f, int64(37))
	*(*int64)(unsafe.Add(a, _consts[67])) = base.I64_rotl(b, int64(24)) ^ f<<16 ^ f
	return base.F64_mul(base.F64_convert_i64_u(int64(uint64(e+b)>>11)), float64(1.1102230246251565e-16))
a:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[14])) = c
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[14])) = d
	goto f
}
func Fn1176(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c int32
	var g, h, i, j, k int64
	var l float64
	d = m.G0
	b = d - 32
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == 1 {
		c = l1
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 1 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	c = b + 16
a:
	l = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sqrt(l)
	m.G0 = b + 32
	return
b:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	Fn749(m, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = b + 16
		goto a
	}
	return
}
func Fn1177(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c int32
	var g, h, i, j, k int64
	var l, n float64
	d = m.G0
	b = d - 32
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == 1 {
		c = l1
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 1 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	c = b + 16
a:
	l = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	n = Fn2138(m, l)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 32
	return
b:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	Fn749(m, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		c = b + 16
		goto a
	}
	return
}
func Fn1178(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, d, f, g int32
	var h, i float64
	var c, j, k int64
	e = m.G0
	b = e - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 1 {
		goto b
	}
	if d != 35 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*int64)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(h))))
	if 18444492273895866367 < uint64(c) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = c
a:
	j = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = k
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 16
	return
c:
	Fn2001(m, 42, 42856)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
e:
	return
}
func Fn1179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f int32
	var c, d, g, h, i, j int64
	e = m.G0
	a = e - 64
	m.G0 = a
	c = 2
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	d = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	g = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = j
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	Fn811(m, l0, a+32, a+16, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1222(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h int32
	var i, c float64
	var j, k int64
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 9 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(i))+4)))
	if int32(uint32(g&2)>>1) != 0 {
		goto b
	}
	c = float64(0)
c:
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
d:
	m.G0 = b + 16
	return
a:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	Fn821(m, l0, b, 2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	goto d
b:
	c = float64(1)
	goto c
e:
	return
}
func Fn1223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k int32
	var l float64
	var d, e, n, o int64
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = h + base.I32_trunc_sat_f64_u(l)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if i == f {
		goto a
	}
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	e = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn656(m, l0, b+16, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
c:
	m.G0 = b + 48
	return
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(k)
	goto c
b:
	return
}
func Fn1224(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h int32
	var i, c float64
	var j, k int64
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 9 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(i))+4)))
	if int32(uint32(g&32)>>5) != 0 {
		goto b
	}
	c = float64(0)
c:
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
d:
	m.G0 = b + 16
	return
a:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	Fn821(m, l0, b, 32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	goto d
b:
	c = float64(1)
	goto c
e:
	return
}
func Fn1230(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, d, k, e, f, g, c, l, n int32
	var o, b, h float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 14 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = j + base.I32_trunc_sat_f64_u(o)
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = k & 2147483647
	if 2147483645 < uint32(e) {
		goto c
	}
	b = base.F64_convert_i32_u(e)
d:
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto a
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto a
	}
	c = base.I32_trunc_sat_f64_s(b)
e:
	if c < 0 {
		goto f
	}
	h = base.F64_convert_i32_u(c)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	return
b:
	Fn2001(m, 42, 44848)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if base.F64_lt(b, float64(0)) != 0 {
		goto i
	}
	f = 2147483647
j:
	if base.F64_ne(b, b) != 0 {
		goto k
	}
	g = f
l:
	c = g
	goto e
c:
	b = float64(-1)
	goto d
i:
	f = -2147483648
	goto j
k:
	g = 0
	goto l
f:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	h = base.F64_convert_i32_s(l)
	goto g
h:
	return
}
func Fn1245(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, d, e, f int64
	var g, a, h int32
	var i float64
	c = 0
	g = m.G0
	a = g - 64
	m.G0 = a
	d = 2
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	Fn1203(m, a+48, a+16, 67069826, -2013265922, 1207959550, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	i = *(*float64)(unsafe.Add(b, uint32(a)+48))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(i))
	m.G0 = a + 64
	return
}
func Fn1246(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f int32
	var c, d, g, h int64
	var i float64
	e = m.G0
	a = e - 64
	m.G0 = a
	c = 2
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	d = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	g = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	Fn1203(m, a+48, a+16, 67103744, -2013265921, 134217726, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	i = *(*float64)(unsafe.Add(b, uint32(a)+48))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(i))
	m.G0 = a + 64
	return
}
func Fn1247(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	if 250 < uint32(l0) {
		goto a
	}
	a = int32(*(*int16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[68]))))
	if a != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(c, _consts[14])) = 28
	return -1
b:
	if -2 < a {
		goto c
	}
	switch a&255 + -1 {
	case 0:
		b = 200809
		goto d
	case 1:
		goto e
	default:
	case 3:
		goto f
	case 5, 6:
		goto g
	case 9:
		goto h
	case 10:
		goto i
	}
c:
	b = a
d:
	return b
h:
	return 0
g:
	return 1
i:
	return 2147483647
f:
	return 65536
e:
	return 131072
}
func Fn1250(m *base.Module) {
	a := m.M
	var B, d, C, D, e, o, E, F, h, i, G, b, H, I, J, K int32
	var f, L, p, j, k, q, N, c, O, r, s, P, Q, t, l, u int32
	var g, n, v, w, R, x, y, z, S int32
	var A int64
	_, _ = K, N
	B = m.G0
	d = B - 16
	m.G0 = d
	C = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if C&1 != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if D&1 != 0 {
		goto b
	}
	e = 3
j:
	o = Fn556(m, e, d+8)
	a = m.M
	if o == 0 {
		goto k
	}
	if o != 8 {
		goto c
	}
	E = 1
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(E)
b:
	m.G0 = d + 16
	return
d:
	Fn562(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn562(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = Fn468(m, h+17, 4)
	a = m.M
	if i == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(h+1)<<5 | 4
	b = i + 16
m:
	if b == 0 {
		goto d
	}
	H = Fn557(m, e, b, h)
	a = m.M
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b+I))) = uint8(J)
	switch e + 2 {
	case 0, 1:
		goto f
	default:
	}
	if b == 0 {
		goto f
	}
	K = 0
	f = *(*int32)(unsafe.Add(a, _consts[70]))
	L = *(*int32)(unsafe.Add(a, _consts[71]))
	if f != L {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, _consts[72]))
	if f != 0 {
		goto n
	}
	j = 4
o:
	k = Fn471(m, 8, j)
	a = m.M
	if k != 0 {
		goto p
	}
	l = -1
h:
	if l != 0 {
		goto d
	}
	if b == 0 {
		goto i
	}
	A = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	u = int32(1) << (uint(base.I32_wrap_i64(A)) % 32)
	g = b - u
	n = int32(int64(base.I32_wrap_i64(int64(uint64(A)>>5))) + int64(u))
	if 32768 < uint32(n+4) {
		goto q
	}
	v = 32 - base.I32_clz(n+3)
	w = v & 65535 << 2
	R = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(v)&65535)%64))+-4))) = R
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[13]))) = g
e:
	e = e + 1
	goto j
l:
	G = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = 48
	b = G
	goto m
f:
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c = b
a:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch O + -46 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
t:
	s = Fn446(m, c)
	a = m.M
	if s != 0 {
		goto u
	}
	l = -1
	goto h
p:
	q = f << 3
	if q == 0 {
		goto v
	}
	base.MemoryCopy(m, k, p, q)
v:
	N = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = j
	*(*int32)(unsafe.Add(a, _consts[72])) = k
	Fn469(m, p)
	a = m.M
	goto g
n:
	j = f << 1
	goto o
r:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if r == 0 {
		c = c + 1
		goto a
	}
	if r != 47 {
		goto t
	}
	c = c + 2
	goto a
s:
	c = c + 1
	goto a
u:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = f + 1
	Q = *(*int32)(unsafe.Add(a, _consts[72]))
	t = Q + f<<3
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	l = P
	goto h
i:
	goto e
q:
	x = 16
	y = 32 - base.I32_clz(int32(uint32(n+65543)>>(uint(x)%32))+-1)
	z = y & 65535 << 2
	S = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(y)&65535)%64))<<(uint(x)%32)+-4))) = S
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[12]))) = g
	goto i
}
func Fn1255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, d, u, v, e, f, h, w, x, b, i, j, k, l, n, o int32
	var y, c, p int32
	var g, q, r, s int64
	t = m.G0
	d = t - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, _consts[73]))
	v = m.G0
	e = v - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	f = Fn1253(m, l0, d+12, 33740212)
	a = m.M
	m.G0 = e + 16
	h = -1
	if f != h {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 44
	p = h
d:
	m.G0 = d + 16
	return p
c:
	w = *(*int32)(unsafe.Add(a, _consts[74]))
	x = m.G0
	b = x - 32
	m.G0 = b
	i = int32(uint32(l1&503316480+-33554432) >> 25)
	if 9 < uint32(i) {
		goto e
	}
	j = int32(1) << (uint(i) % 32)
	if j&642 != 0 {
		goto f
	}
	if j&9 != 0 {
		r = -4211012
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, _consts[14])) = 28
	c = -1
a:
	m.G0 = b + 32
	p = c
	goto d
b:
	k = Fn554(m, f, b+8)
	a = m.M
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = k
	c = -1
	goto a
f:
	if l1&67108864 != 0 {
		goto h
	}
	g = -4211012
i:
	if l1&268435456 != 0 {
		goto j
	}
	q = g
k:
	r = q
	goto b
h:
	g = -4194626
	goto i
j:
	q = g | 4194625
	goto k
g:
	l = -1
	n = 4095
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	o = Fn561(m, f, int32(uint32(l1^l)>>24)&1, w, int32(uint32(l1)>>12)&n, s&r, s, l1&n, b+4)
	a = m.M
	if o != 0 {
		*(*int32)(unsafe.Add(a, _consts[14])) = o
		c = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = y
	goto a
}
func Fn1256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, u, v, e, f, h, w, x, b, i, j, k, l, n, o int32
	var y, c, p int32
	var g, q, r, s int64
	t = m.G0
	d = t - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, _consts[73]))
	v = m.G0
	e = v - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	f = Fn1253(m, l0, d+12, 33740212)
	a = m.M
	m.G0 = e + 16
	h = -1
	if f != h {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 44
	p = h
d:
	m.G0 = d + 16
	return p
c:
	w = *(*int32)(unsafe.Add(a, _consts[74]))
	x = m.G0
	b = x - 32
	m.G0 = b
	i = int32(uint32(l1&503316480+-33554432) >> 25)
	if 9 < uint32(i) {
		goto e
	}
	j = int32(1) << (uint(i) % 32)
	if j&642 != 0 {
		goto f
	}
	if j&9 != 0 {
		r = -4211012
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, _consts[14])) = 28
	c = -1
a:
	m.G0 = b + 32
	p = c
	goto d
b:
	k = Fn554(m, f, b+8)
	a = m.M
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = k
	c = -1
	goto a
f:
	if l1&67108864 != 0 {
		goto h
	}
	g = -4211012
i:
	if l1&268435456 != 0 {
		goto j
	}
	q = g
k:
	r = q
	goto b
h:
	g = -4194626
	goto i
j:
	q = g | 4194625
	goto k
g:
	l = -1
	n = 4095
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	o = Fn561(m, f, int32(uint32(l1^l)>>24)&1, w, int32(uint32(l1)>>12)&n, s&r, s, l1&n, b+4)
	a = m.M
	if o != 0 {
		*(*int32)(unsafe.Add(a, _consts[14])) = o
		c = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = y
	goto a
}
func Fn1273(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, d, i, j, e, b, k, l, f int32
	_ = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c + -1 | c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == h {
	} else {
		d = 0
		i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, d)
		a = m.M
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&4 == e {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		f = k + l
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
		return b << 27 >> 31
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b | 32
	return -1
}
func Fn1277(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c, h, i, j, k int64
	var l, n, d, r, s, e, o, b, f, g, p int32
	q = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = q + base.I64_extend_i32_s(l-n)
	h = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		goto b
	}
	if h <= c {
		e = l
		o = n
		goto c
	}
b:
	d = Fn1274(m, l0)
	a = m.M
	if -1 < d {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = r
	o = s
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = c + base.I64_extend_i32_s(o-e)
	return -1
d:
	i = c + 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if j == 0 {
		g = f
		goto a
	}
	k = j - i
	if base.I64_extend_i32_s(f-b) <= k {
		g = f
		goto a
	}
	g = b + base.I32_wrap_i64(k)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = i + base.I64_extend_i32_s(p-b)
	if uint32(p) < uint32(b) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b+-1))) = uint8(d)
e:
	return d
}
func Fn1290(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, z, A, B, b, e, C, f, i, c, g, j, k, D, l int32
	var n, o, E, p, d, h, q, r, F, s, t, u, G int32
	var v, w int64
	_ = B
	x = Fn1288(m, l0)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A&1 != 0 {
		goto a
	}
	B = 33740220
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = b
d:
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
e:
	C = *(*int32)(unsafe.Add(a, _consts[75]))
	if C != l0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if f == 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(f+-8)))
	i = int32(1) << (uint(base.I32_wrap_i64(v)) % 32)
	c = f - i
	g = int32(int64(base.I32_wrap_i64(int64(uint64(v)>>5))) + int64(i))
	if 32768 < uint32(g+4) {
		goto g
	}
	j = 32 - base.I32_clz(g+3)
	k = j & 65535 << 2
	D = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(j)&65535)%64))+-4))) = D
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13]))) = c
h:
	if l0 == 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	p = int32(1) << (uint(base.I32_wrap_i64(w)) % 32)
	d = l0 - p
	h = int32(int64(base.I32_wrap_i64(int64(uint64(w)>>5))) + int64(p))
	if 32768 < uint32(h+4) {
		goto i
	}
	q = 32 - base.I32_clz(h+3)
	r = q & 65535 << 2
	F = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(q)&65535)%64))+-4))) = F
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13]))) = d
a:
	return z | x
b:
	goto h
g:
	l = 16
	n = 32 - base.I32_clz(int32(uint32(g+65543)>>(uint(l)%32))+-1)
	o = n & 65535 << 2
	E = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(n)&65535)%64))<<(uint(l)%32)+-4))) = E
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12]))) = c
	goto b
c:
	goto a
i:
	s = 16
	t = 32 - base.I32_clz(int32(uint32(h+65543)>>(uint(s)%32))+-1)
	u = t & 65535 << 2
	G = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(t)&65535)%64))<<(uint(s)%32)+-4))) = G
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12]))) = d
	goto c
}
func Fn1310(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 33 {
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Fn1336(m, l0, b+40, b+24, b+8, 0, b+72)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.G0 = b + 80
	return
b:
	Fn2001(m, 42, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn1347(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k, l, n int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn746(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1348(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn748(m, l0, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1349(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn1132(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1350(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn751(m, l0, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1353(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn753(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1354(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn756(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1355(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn1133(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1356(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn1011(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1357(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn844(m, l0, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1358(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn757(m, l0, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1359(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn758(m, l0, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1360(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn578(m, l0, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1361(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn1134(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1362(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn1138(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1363(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn761(m, l0, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1364(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn762(m, l0, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1366(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn763(m, l0, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1367(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k, l, n int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn1139(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1368(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn764(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1369(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn766(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1383(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, d int32
	var e, f, g, h, i, j, k, l int64
	c = m.G0
	b = c - 64
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn702(m, l0, b+48, b+32, b+16, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1537(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, d int32
	var e, f, g, h, i, j, k, l int64
	c = m.G0
	b = c - 64
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn733(m, l0, b+48, b+32, b+16, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1637(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn492(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1638(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, d int32
	var e, f, g, h, i, j, k, l, n, o int64
	c = m.G0
	b = c - 80
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn495(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1641(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, d int32
	var e, f, g, h, i, j, k, l int64
	c = m.G0
	b = c - 64
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn498(m, l0, b+48, b+32, b+16, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1647(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, d int32
	var e, f, g, h, i, j, k, l int64
	c = m.G0
	b = c - 64
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn504(m, l0, b+48, b+32, b+16, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1653(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, d int32
	var e, f, g, h, i, j, k, l int64
	c = m.G0
	b = c - 64
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn512(m, l0, b+48, b+32, b+16, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1663(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn132(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1664(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, d, e, f int32
	var g, h, i, j, k, l, n, o int64
	c = m.G0
	b = c - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(l1))+4))
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn75(m, l0, e, b+48, b+32, b+16, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1671(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn76(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1672(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn393(m, l0, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1673(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn394(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1675(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn395(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1677(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn26(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1678(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn27(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1679(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn134(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1680(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn184(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1682(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn135(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1683(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn350(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1684(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn396(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1685(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn136(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1686(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn185(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1687(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn397(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1688(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn186(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1689(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn351(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1691(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn78(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1692(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn28(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1693(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn137(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1694(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn79(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1695(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn352(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1696(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn353(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1697(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn188(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1698(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn189(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1700(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn190(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1702(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn138(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1703(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn81(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1704(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn399(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1705(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn400(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1706(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn139(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1707(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn358(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1708(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn140(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1709(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn191(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1711(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn82(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1712(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn360(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1713(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn361(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1714(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn29(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1715(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn362(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1716(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn192(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1717(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn83(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1718(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn30(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1719(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn31(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1720(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn141(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1721(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn401(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1722(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn142(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1723(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn84(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1724(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn85(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1725(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, d, e, f int32
	var g, h, i, j, k, l int64
	c = m.G0
	b = c - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(l1))+4))
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn193(m, l0, e, b+32, b+16, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1728(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn144(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1729(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn195(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1730(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn403(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1731(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn196(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1732(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn32(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1733(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn86(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1734(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn87(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1735(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn88(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1736(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn89(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1737(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn33(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1738(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn90(m, l0, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1739(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn197(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1740(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn147(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1741(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, d, e, f int32
	var g, h, i, j, k, l int64
	c = m.G0
	b = c - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(l1))+4))
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn363(m, l0, e, b+32, b+16, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1742(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var f, a, d, g, h, i int32
	var e, c, j, k, l int64
	f = m.G0
	a = f - 80
	m.G0 = a
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = base.F64_convert_i32_u(d)
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	h = *(*int32)(unsafe.Add(b, uint32(g+d)+4))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	j = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = l
	Fn404(m, l0, a+32, h, a+16, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = a + 80
	return
}
func Fn1744(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn198(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1745(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn148(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1746(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn149(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1747(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn34(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1748(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn405(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1749(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	Fn35(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn1750(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn36(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1751(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn243(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1752(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn94(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1753(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	Fn199(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn1754(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn37(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1755(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn38(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1756(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn333(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1757(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn367(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1758(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn155(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1759(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn156(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1760(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn157(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1761(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn158(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1762(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn95(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1763(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn238(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1764(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn298(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1765(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn96(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1766(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn408(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1767(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn39(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1768(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn239(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1769(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn368(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1770(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn370(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1771(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn161(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1772(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn371(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1773(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn200(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1774(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn410(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1775(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn201(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1776(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q int64
	f = m.G0
	b = f - 112
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn248(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn1777(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn249(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1778(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn250(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1779(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q int64
	f = m.G0
	b = f - 112
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn251(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn1780(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q int64
	f = m.G0
	b = f - 112
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn252(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn1781(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn162(m, l0, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1782(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn372(m, l0, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1784(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn163(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1786(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn202(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1787(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn97(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1788(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn414(m, l0, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1789(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn373(m, l0, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1790(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn99(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1791(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn100(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1792(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn260(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1793(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn261(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1794(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn262(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1795(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn263(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1796(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn101(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1797(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn415(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1798(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn102(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1799(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn103(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1800(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn264(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1801(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn416(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1802(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn301(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1803(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn104(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1804(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn105(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1805(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn417(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1806(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn41(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1807(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn374(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1808(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn106(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1809(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn107(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1810(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn319(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1811(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn265(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1812(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn108(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1813(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn109(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1814(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn375(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1815(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn42(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1816(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn110(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1817(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn266(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1818(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn267(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1819(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn43(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1824(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn206(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1825(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn44(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1827(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn207(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1828(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn113(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1829(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn421(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1830(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn376(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1831(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn114(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1832(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn51(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1833(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn208(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1836(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn377(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1838(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q int64
	f = m.G0
	b = f - 112
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn424(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn1839(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn425(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1841(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn115(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1842(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn378(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1843(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q int64
	f = m.G0
	b = f - 112
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn54(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn1846(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn427(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1847(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn428(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1848(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn379(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1849(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn429(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1850(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn57(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1851(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn430(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1852(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn291(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1854(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn209(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1855(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn310(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1856(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn381(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1857(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn59(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1858(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn311(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1859(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn116(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1860(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn431(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1861(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn312(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1862(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn432(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1863(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn117(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1864(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn118(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1865(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn167(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1866(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn433(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1867(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn382(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1869(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn168(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1870(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn313(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1871(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn169(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1872(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i int64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn60(m, l0, f, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1873(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn383(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1874(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn61(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1875(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn170(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1877(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn210(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1878(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn314(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1880(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn211(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1881(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	d = m.G0
	b = d - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn171(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1883(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn384(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1884(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, d, e, f int32
	var g, h, i, j, k, l int64
	c = m.G0
	b = c - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(l1))+4))
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn172(m, l0, e, b+32, b+16, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1891(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn173(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1900(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, d, e, f int32
	var g, h, i, j, k, l, n, o int64
	c = m.G0
	b = c - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(l1))+4))
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn65(m, l0, e, b+48, b+32, b+16, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1902(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, d, e, f int32
	var g, h, i, j, k, l int64
	c = m.G0
	b = c - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(l1))+4))
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn66(m, l0, e, b+32, b+16, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1905(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, d, e, f int32
	var g, h, i, j, k, l int64
	c = m.G0
	b = c - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(l1))+4))
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn436(m, l0, e, b+32, b+16, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1919(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, d, e, f int32
	var g, h, i, j, k, l, n, o int64
	c = m.G0
	b = c - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(l1))+4))
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn221(m, l0, e, b+48, b+32, b+16, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn1935(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn1332(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1936(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i int64
	d = m.G0
	a = d - 64
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn1333(m, l0, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 64
	return
}
func Fn1950(m *base.Module) {
	a := m.M
	var Y, d, Z, r, s, t, j, aa, b, e, k, ab, f, u, v, l int32
	var ac, w, x, y, n, z, c, A, g, o, B, C, ad, D, E, F int32
	var ae, af, G, h, p, H, I, ag, J, K, L, ah, N, i, q, O int32
	var P, ai, Q, R, S, aj, T int32
	var U, V, W, X int64
	Y = m.G0
	d = Y - 16
	m.G0 = d
	Z = Fn552(m, d+12, d+8)
	a = m.M
	if Z != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r != 0 {
		goto g
	}
	T = 33742416
h:
	*(*int32)(unsafe.Add(a, _consts[76])) = T
	m.G0 = d + 16
	return
c:
	Fn562(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	s = r + 1
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = Fn468(m, t+16, 4)
	a = m.M
	if j == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(t)<<5 | 4
	b = j + 16
j:
	if b == 0 {
		goto a
	}
	U = base.I64_extend_i32_u(s) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(U)>>32)) != 0 {
		goto k
	}
	e = base.I32_wrap_i64(U)
	k = Fn468(m, e+16, 4)
	a = m.M
	if k != 0 {
		goto l
	}
k:
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = 48
	c = ab
b:
	if c != 0 {
		goto m
	}
	if b == 0 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	A = int32(1) << (uint(base.I32_wrap_i64(V)) % 32)
	g = b - A
	o = int32(int64(base.I32_wrap_i64(int64(uint64(V)>>5))) + int64(A))
	if 32768 < uint32(o+4) {
		goto n
	}
	B = 32 - base.I32_clz(o+3)
	C = B & 65535 << 2
	ad = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(B)&65535)%64))+-4))) = ad
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[13]))) = g
a:
	Fn562(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	af = Fn551(m, c, b)
	a = m.M
	if af == 0 {
		T = c
		goto h
	}
	if b == 0 {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	G = int32(1) << (uint(base.I32_wrap_i64(W)) % 32)
	h = b - G
	p = int32(int64(base.I32_wrap_i64(int64(uint64(W)>>5))) + int64(G))
	if 32768 < uint32(p+4) {
		goto o
	}
	H = 32 - base.I32_clz(p+3)
	I = H & 65535 << 2
	ag = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(H)&65535)%64))+-4))) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[13]))) = h
p:
	if c == 0 {
		goto f
	}
	X = *(*int64)(unsafe.Add(a, uint32(c+-8)))
	N = int32(1) << (uint(base.I32_wrap_i64(X)) % 32)
	i = c - N
	q = int32(int64(base.I32_wrap_i64(int64(uint64(X)>>5))) + int64(N))
	if 32768 < uint32(q+4) {
		goto q
	}
	O = 32 - base.I32_clz(q+3)
	P = O & 65535 << 2
	ai = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(O)&65535)%64))+-4))) = ai
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13]))) = i
r:
	goto c
i:
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = 48
	b = aa
	goto j
l:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(e)<<5 | 4
	f = k + 16
	if e == 0 {
		c = f
		goto b
	}
	u = e & 7
	if u == 0 {
		y = f
		goto s
	}
	v = u
	l = f
t:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ac)
	w = l + 1
	x = v + -1
	if x != 0 {
		v = x
		l = w
		goto t
	}
	y = w
s:
	if uint32(e) < 8 {
		c = f
		goto b
	}
	n = y
u:
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	z = n + 8
	if z != f+e {
		n = z
		goto u
	}
	c = f
	goto b
d:
	goto a
n:
	D = 16
	E = 32 - base.I32_clz(int32(uint32(o+65543)>>(uint(D)%32))+-1)
	F = E & 65535 << 2
	ae = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(E)&65535)%64))<<(uint(D)%32)+-4))) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[12]))) = g
	goto d
e:
	goto p
o:
	J = 16
	K = 32 - base.I32_clz(int32(uint32(p+65543)>>(uint(J)%32))+-1)
	L = K & 65535 << 2
	ah = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(K)&65535)%64))<<(uint(J)%32)+-4))) = ah
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[12]))) = h
	goto e
f:
	goto r
q:
	Q = 16
	R = 32 - base.I32_clz(int32(uint32(q+65543)>>(uint(Q)%32))+-1)
	S = R & 65535 << 2
	aj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(R)&65535)%64))<<(uint(Q)%32)+-4))) = aj
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[12]))) = i
	goto f
}
func Fn1951(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, e, p, K, q, f, L, r, s, t, u, g, h, N, O, j int32
	var v, b, k, l, w, x, c, y, z, n, A, B, C, D, E, F int32
	var i, G, P, H, d int32
	var I, o int64
	J = *(*int32)(unsafe.Add(a, _consts[76]))
	if J != -1 {
		goto c
	}
	Fn1950(m)
	a = m.M
c:
	e = 0
d:
	p = e + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
	if K != 0 {
		e = p
		goto d
	}
	q = e + 0
	if p == 1 {
		o = 0
		goto e
	}
	f = 0
f:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f))))
	if L != 61 {
		goto g
	}
	s = f
	I = 4294967296
h:
	o = I | base.I64_extend_i32_u(s)
e:
	if o&4294967296 == 0 {
		goto i
	}
	t = base.I32_wrap_i64(o)
j:
	u = l0 + t
	if u == l0 {
		return 0
	}
	g = 0
	h = u - l0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h))))
	if N != 0 {
		d = g
		goto a
	}
	O = 0
	j = *(*int32)(unsafe.Add(a, _consts[76]))
	if j == O {
		d = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if v == 0 {
		d = g
		goto a
	}
	b = v
	k = j + 4
k:
	if l0 != b {
		goto l
	}
	i = 0
b:
	if i != 0 {
		goto m
	}
	G = b + h
	P = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if P == 61 {
		goto n
	}
m:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if H != 0 {
		b = H
		k = k + 4
		goto k
	}
	d = g
a:
	return d
o:
	s = 0
	I = 0
	goto h
g:
	r = f + 1
	if q != r {
		f = r
		goto f
	}
	goto o
i:
	t = q
	goto j
n:
	d = G + 1
	goto a
l:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l == w {
		goto p
	}
	B = 0
	C = l
	D = w
q:
	if uint32(h) <= uint32(B) {
		F = 0
		goto r
	}
	if uint32(C) < uint32(D) {
		goto s
	}
	E = 1
t:
	F = E
r:
	i = F
	goto b
p:
	x = 1
	c = 0
	y = l
u:
	if y&255 != 0 {
		goto v
	}
	i = 0
	goto b
w:
	B = z
	C = n
	D = A
	goto q
v:
	if !(uint32(c) < uint32(h)) {
		i = 0
		goto b
	}
	z = c + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+x+c))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b+x+c))))
	if n == A {
		c = z
		y = n
		goto u
	}
	goto w
s:
	E = -1
	goto t
}
func Fn1963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	d := m.M
	var i, b, a, c, j, e, g, k, l, f, h, n, o int32
	_, _, _ = j, l, o
	i = m.G0
	b = i - 256
	m.G0 = b
	if l2 <= l3 {
	} else {
		if l4&73728 != 0 {
		} else {
			a = l2 - l3
			c = 256
			j = base.B2i32(uint32(a) < uint32(c))
			if uint32(a) < uint32(c) {
				e = a
			} else {
				e = c
			}
			if e == 0 {
			} else {
				base.MemoryFill(m, b, l1, e)
			}
			if uint32(a) < uint32(c) {
				h = a
			} else {
				g = a
				for {
					k = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
					if k&32 != 0 {
					} else {
						l = Fn1953(m, b, 256, l0)
						d = m.M
					}
					f = g + -256
					if 255 < uint32(f) {
						g = f
						continue
					}
					break
					break
				}
				h = f
			}
			n = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
			if n&32 != 0 {
			} else {
				o = Fn1953(m, b, h, l0)
				d = m.M
			}
		}
	}
	m.G0 = b + 256
	return
}
func Fn1964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, c, d, f int32
	e = m.G0
	a = e - 128
	m.G0 = a
	if l1 != 0 {
		c = l0
	} else {
		c = a + 126
	}
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = c
	d = 0
	*(*int32)(unsafe.Add(b, uint32(a)+120)) = l1 - base.B2i32(l1 != d)
	base.MemoryFill(m, a, d, int32(112))
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(d)
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = -1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 893
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 116
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 127
	f = Fn1960(m, a, l2, l3)
	b = m.M
	m.G0 = a + 128
	return f
}
func Fn1965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, q, i, j, c, r, k, s, l, f, g, d, t, n int32
	var u, o, v, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = q - i
	if uint32(e) < uint32(j) {
		c = e
	} else {
		c = j
	}
	if c == 0 {
		f = h
		g = e
	} else {
		if c == 0 {
		} else {
			base.MemoryCopy(m, h, i, c)
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		k = r + c
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = s - c
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
		f = k
		g = l
	}
	if uint32(g) < uint32(l2) {
		d = g
	} else {
		d = l2
	}
	if d == 0 {
		o = f
	} else {
		if d == 0 {
		} else {
			base.MemoryCopy(m, f, l1, d)
		}
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		n = t + d
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = u - d
		o = n
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(v)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	return l2
}
func Fn1967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, c, d, j, k, b, l, f, n, g, e, p, q, h, r, o int32
	i = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = i + -1 | i
	c = l2 * l1
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d != j {
		goto b
	}
	l = l0
	f = c
c:
	if l1 != 0 {
		goto d
	}
	n = 0
e:
	if f == 0 {
		goto a
	}
	g = l
	e = f
f:
	p = Fn1273(m, l3)
	a = m.M
	if p != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	h = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l3, g, e)
	a = m.M
	if h != 0 {
		goto h
	}
g:
	r = base.I32_div_u_s(c-e, l1)
	return r
b:
	k = j - d
	if uint32(k) < uint32(c) {
		goto i
	}
	b = c
j:
	if b == 0 {
		goto k
	}
	base.MemoryCopy(m, l0, d, b)
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d + b
	l = l0 + b
	f = c - b
	goto c
i:
	b = k
	goto j
d:
	n = l2
	goto e
a:
	return n
h:
	o = e - h
	if o != 0 {
		g = g + h
		e = o
		goto f
	}
	goto a
	goto a
}
func Fn1971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, b, g, h, i, e, p, j, q, k, f, r, l, n, s int32
	var t, u, c int32
	d = l1
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		k = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = h + -1 | h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i&8 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i | 32
	j = -1
e:
	if j == 0 {
		goto f
	}
	c = -1
a:
	m.G0 = b + 16
	return c
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == k {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	l = d & 255
	if r == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(d)
	c = l
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = q
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + p
	j = 0
	goto e
c:
	n = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+15, n)
	a = m.M
	if t != n {
		c = -1
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	c = u
	goto a
}
func Fn1976(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var v, b, f, w, x, y, k, z, A, B, C, d, l, n, o int32
	var i, g, e, j, p, q, r, s, t, D, h, E, F, u, c int64
	v = m.G0
	b = v - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	f = b + 16
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(f)+40))
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+96)) = base.I64_extend_i32_s(w - x)
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = y
	k = 1
	Fn1279(m, b, b+16, k, k)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+8))
	g = *(*int64)(unsafe.Add(a, uint32(b)))
	if l1 == 0 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(b)+20))
		A = *(*int32)(unsafe.Add(a, uint32(b)+56))
		B = *(*int32)(unsafe.Add(a, uint32(b)+112))
		*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + (z - A) + B
	}
	C = m.G0
	d = C - 32
	m.G0 = d
	e = i & 9223372036854775807
	if uint64(e+-4899634919602388992) <= uint64(e+-4323737117252386816) {
		r = 9223090561878065152
		if e == r {
			l = base.B2i32(g != 0)
		} else {
			l = base.B2i32(uint64(r) < uint64(e))
		}
		if l != 0 {
			c = (int64(uint64(g)>>60)|e<<4)&2251799813685247 | 9221120237041090560
		} else {
			if uint64(e) <= 4899634919602388991 {
				n = base.I32_wrap_i64(int64(uint64(e) >> 48))
				o = 15361 - n
				if uint32(o) <= 112 {
					s = i&281474976710655 | 281474976710656
					Fn2168(m, d+16, g, s, (n+-1)&127)
					a = m.M
					Fn2167(m, d, g, s, o)
					a = m.M
					t = *(*int64)(unsafe.Add(a, uint32(d)))
					D = *(*int64)(unsafe.Add(a, uint32(d)+8))
					h = int64(uint64(t)>>60) | D<<4
					E = *(*int64)(unsafe.Add(a, uint32(d)+16))
					F = *(*int64)(unsafe.Add(a, uint32(d)+24))
					u = t&1152921504606846975 | base.I64_extend_i32_u(base.B2i32(E|F != 0))
					if uint64(u) < 576460752303423489 {
						if u != 576460752303423488 {
							c = h
						} else {
							c = h&1 + h
						}
					} else {
						c = h + 1
					}
				} else {
					c = 0
				}
			} else {
				c = 9218868437227405312
			}
		}
	} else {
		j = int64(uint64(g)>>60) | e<<4
		p = g & 1152921504606846975
		if uint64(p) <= 576460752303423488 {
			q = j + 4611686018427387904
			if p != 576460752303423488 {
				c = q
			} else {
				c = q + j&1
			}
		} else {
			c = j + 4611686018427387905
		}
	}
	m.G0 = d + 32
	m.G0 = b + 128
	return base.F64_reinterpret_i64(c | i&int64(-9223372036854775807-1))
}
func Fn1979(m *base.Module, l0 float64, l1 float64) float64 {
	var a, b, c, d, e int64
	var f, g float64
	if base.F64_eq(l0, l0)&base.F64_eq(l1, l1) == 0 {
		return base.F64_add(l0, l1)
	}
	a = base.I64_reinterpret_f64(l0)
	b = base.I64_reinterpret_f64(l1)
	if a == b {
		g = l1
		goto a
	}
	c = 9223372036854775807
	d = b & c
	e = a & c
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	f = base.F64_copysign(float64(5e-324), l1)
d:
	return f
a:
	return g
b:
	if uint64(d) < uint64(e) {
		goto e
	}
	if -1 < b^a {
		goto f
	}
e:
	return base.F64_reinterpret_i64(a + -1)
c:
	f = l1
	goto d
f:
	g = base.F64_reinterpret_i64(a + 1)
	goto a
}
func Fn1981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, b, G, H, I, r, s, t, J, K, L, d, e, N, O int32
	var P, k, Q, g, l, c, R, S, T, u, v, w, U, V, h, W int32
	var X, Y, Z, n int32
	var aa, ab, x, o, ac, ad, y, z, p, A, q, B, C, i, D, E int64
	var F, ae int64
	_, _, _ = O, W, Z
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[3]))))
	j = l0 * 12
	b = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	G = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	if uint32(G) <= uint32(b) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))) = b + f
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	if l1 == 250 {
		goto e
	}
	r = H
f:
	if uint32(l1) < 196 {
		goto g
	}
	s = r
h:
	if l1 != 0 {
		goto i
	}
	t = -2
j:
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(b)>>4)))) = uint8(t)
	if l1 != 0 {
		n = b
		goto b
	}
	if f == 0 {
		n = b
		goto b
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, K+b, J, f)
	return b
b:
	return n
d:
	L = m.G0
	d = L - 32
	m.G0 = d
	e = f
c:
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	if N != 0 {
		goto k
	}
	Fn2005(m)
	a = m.M
	goto c
e:
	r = l1
	goto f
g:
	s = l1
	goto h
i:
	t = s
	goto j
l:
	n = h
	goto b
m:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = X
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	ae = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(ae) >> 20)
	Y = *(*int32)(unsafe.Add(a, _consts[45]))
	Z = Fn1975(m, Y, 33561946, d)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 32
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4]))) = c + g
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	if l1 == 250 {
		goto o
	}
	u = S
p:
	if uint32(l1) < 196 {
		goto q
	}
	v = u
r:
	if l1 != 0 {
		goto s
	}
	w = -2
t:
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(c)>>4)))) = uint8(w)
	if l1 != 0 {
		h = c
		goto a
	}
	if g == 0 {
		h = c
		goto a
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, V+c, U, g)
	h = c
	goto a
k:
	O = 0
	aa = *(*int64)(unsafe.Add(a, _consts[46]))
	ab = *(*int64)(unsafe.Add(a, _consts[47]))
	x = aa + ab
	o = int64(*(*uint32)(unsafe.Add(a, _consts[48])))
	ac = *(*int64)(unsafe.Add(a, _consts[49]))
	if ac < 51 {
		q = o
		goto u
	}
	ad = *(*int64)(unsafe.Add(a, _consts[50]))
	y = ad << 1
	z = 134217728
	if y < z {
		goto v
	}
	p = z
w:
	if o < p {
		goto x
	}
	A = o
y:
	q = A
u:
	B = 134217728
	C = int64(*(*uint32)(unsafe.Add(a, _consts[43])))
	if uint64(C) < uint64(B) {
		goto z
	}
	i = 0
A:
	D = 1048576
	if uint64(D) < uint64(i) {
		goto B
	}
	E = D
C:
	if uint64(i) < uint64(q) {
		goto D
	}
	F = q
E:
	if x < F {
		goto F
	}
	*(*int64)(unsafe.Add(a, _consts[46])) = 0
	Fn2024(m, x)
	a = m.M
F:
	if uint32(e) < 8193 {
		goto G
	}
	P = Fn2025(m, e, l1)
	a = m.M
	h = P
	goto a
v:
	p = y
	goto w
x:
	A = p
	goto y
z:
	i = int64(uint64(B-C) >> 2)
	goto A
B:
	E = i
	goto C
D:
	F = E
	goto E
G:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[41]))))
	Q = Fn2023(m, k)
	a = m.M
	if Q == 0 {
		goto m
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[3]))))
	l = k * 12
	c = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	R = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	if uint32(R) <= uint32(c) {
		e = g
		goto c
	}
	goto n
o:
	u = l1
	goto p
q:
	v = l1
	goto r
s:
	w = v
	goto t
}
func Fn1988(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, p, c, e int32
	var g, d, q int64
	var h, i, j, k, f float64
	l = m.G0
	b = l - 16
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(g+-1) {
		if base.B2i32(g == 0) == 0 {
			d = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
			q = *(*int64)(unsafe.Add(a, uint32(l0)))
			*(*int64)(unsafe.Add(a, uint32(b))) = q
			if d != 1 {
				f = *(*float64)(unsafe.Add(a, uint32(b)))
				if d&-129 != 67 {
					if d != 4 {
						c = base.B2i32(base.I32_trunc_sat_f64_u(f) != 0)
					} else {
						c = base.F64_ne(f, float64(0))
					}
				} else {
					n = 0
					o = *(*int32)(unsafe.Add(a, _consts[0]))
					p = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(f))))
					c = base.B2i32(p != n)
				}
			} else {
				j = *(*float64)(unsafe.Add(a, uint32(b)))
				k = float64(0)
				c = base.F64_gt(j, k) | base.F64_lt(j, k)
			}
			e = c
		} else {
			e = 0
		}
	} else {
		h = *(*float64)(unsafe.Add(a, uint32(l0)))
		i = float64(0)
		e = base.F64_gt(h, i) | base.F64_lt(h, i)
	}
	m.G0 = b + 16
	return e
}
func Fn1994(m *base.Module, l0 float64, l1 int32) float64 {
	a := m.M
	var E, b, F, c, r, j, f, G, s, d, k, H, t, I, u, v int32
	var w, J, g, x, K, L, N, O, l, P, Q, R, e, n, y, S int32
	var T, z, A, o, h, U, B, C, i, V, W int32
	var p, X int64
	var D, q float64
	_, _ = J, Q
	E = m.G0
	b = E - 64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(l0, float64(1000))))
	F = m.G0
	c = F - 1040
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, _consts[77]))
	if -1 < r {
		e = r
		goto a
	}
	j = 1
	f = Fn1951(m, 33561726)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = j
	if f == G {
		e = j
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if s == 0 {
		e = j
		goto a
	}
	if s != 58 {
		d = f
		goto d
	}
	d = f + 1
d:
	k = Fn1951(m, 33561729)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H == 47 {
		goto e
	}
	t = 33561493
f:
	if k != 0 {
		goto g
	}
	v = 33561501
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	w = c + 16
	J = Fn1966(m, w, 1024, t, c)
	a = m.M
	g = Fn1271(m, w, 33561703)
	a = m.M
	if g == 0 {
		goto b
	}
	x = 4
	K = Fn1967(m, c+12, 1, x, g)
	a = m.M
	if K != x {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != 1718180436 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 1
i:
	Q = Fn1290(m, g)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[77]))
	e = R
a:
	m.G0 = c + 1040
	if e == 0 {
		goto j
	}
	n = b + 8
	p = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if uint64(p+-67908586878892801) < 18310926899920143615 {
		goto k
	}
	y = 0
	Fn1968(m, p, y, b+40, b+44, y, b+48)
	a = m.M
	X = int64(*(*int32)(unsafe.Add(a, uint32(n)+36)))
	S = Fn1969(m, p+X, n)
	a = m.M
	if -1 < S {
		z = n
		goto l
	}
k:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = 61
	z = T
l:
	if z != 0 {
		goto m
	}
j:
	D = float64(0)
	if l1 == 0 {
		q = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 4412501
	q = D
c:
	m.G0 = b + 64
	return q
m:
	if l1 == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A != 0 {
		goto o
	}
	o = 33562119
p:
	h = 0
q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o+h))))
	if U != 0 {
		h = h + 1
		goto q
	}
	B = h + 0
	C = 31
	if uint32(B) < uint32(C) {
		goto r
	}
	i = C
s:
	if i == 0 {
		goto t
	}
	base.MemoryCopy(m, l1, o, i)
t:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+i))) = uint8(V)
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q = base.F64_mul(base.F64_convert_i32_s(W), float64(1000))
	goto c
e:
	t = 33561477
	goto f
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I != 0 {
		goto u
	}
	u = 33561501
v:
	v = u
	goto h
u:
	u = k
	goto v
b:
	N = Fn448(m, d, 44)
	a = m.M
	if N != 0 {
		l = 0
		goto w
	}
	O = Fn448(m, d, 47)
	a = m.M
	l = base.B2i32(O == 0)
w:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = l
	if g == P {
		e = l
		goto a
	}
	goto i
o:
	o = A
	goto p
r:
	i = B
	goto s
}
func Fn2002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, e, g, ag, ah, ai, q, aj, i, r, b, ak, al, am, C, D int32
	var E, an, ao, j, ap, aq, ar, as, F, k, s, c, at, au, av, G int32
	var H, I, aw, ax, ay, f, h, az, aA, aB, t, aC, l, u, d, aD int32
	var aE, aF, J, K, L, aG, aH, n, aI, aJ, aK, aL, v int32
	var aM, aN, N, w, aO, aP, O, P, x, Q, y, R, S, o, T, U int64
	var V, aQ, aR, aS, W, z, aT, aU, X, Y, A, Z, B, aa, ab, p int64
	var ac, ad, ae, aV int64
	_, _, _, _, _, _ = ah, ap, as, aA, aI, aL
	if uint32(l0) < 8193 {
		goto f
	}
	af = m.G0
	e = af - 32
	m.G0 = e
	g = l0
d:
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	if ag != 0 {
		goto g
	}
	Fn2005(m)
	a = m.M
	goto d
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0+7)>>3))+uint32(_consts[41]))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[3]))))
	s = F * 12
	c = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if uint32(at) <= uint32(c) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = c + k
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	if l1 == 250 {
		goto i
	}
	G = au
j:
	if uint32(l1) < 196 {
		goto k
	}
	H = G
l:
	if l1 != 0 {
		goto m
	}
	I = -2
n:
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(c)>>4)))) = uint8(I)
	if l1 != 0 {
		v = c
		goto c
	}
	if k == 0 {
		v = c
		goto c
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ax+c, aw, k)
	return c
o:
	return j
p:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aq
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	aQ = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(aQ) >> 20)
	ar = *(*int32)(unsafe.Add(a, _consts[45]))
	as = Fn1975(m, ar, 33561946, e)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 32
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = b + i
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	if l1 == 250 {
		goto r
	}
	C = al
s:
	if uint32(l1) < 196 {
		goto t
	}
	D = C
u:
	if l1 != 0 {
		goto v
	}
	E = -2
w:
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(b)>>4)))) = uint8(E)
	if l1 != 0 {
		j = b
		goto a
	}
	if i == 0 {
		j = b
		goto a
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ao+b, an, i)
	j = b
	goto a
g:
	ah = 0
	aM = *(*int64)(unsafe.Add(a, _consts[46]))
	aN = *(*int64)(unsafe.Add(a, _consts[47]))
	N = aM + aN
	w = int64(*(*uint32)(unsafe.Add(a, _consts[48])))
	aO = *(*int64)(unsafe.Add(a, _consts[49]))
	if aO < 51 {
		y = w
		goto x
	}
	aP = *(*int64)(unsafe.Add(a, _consts[50]))
	O = aP << 1
	P = 134217728
	if O < P {
		goto y
	}
	x = P
z:
	if w < x {
		goto A
	}
	Q = w
B:
	y = Q
x:
	R = 134217728
	S = int64(*(*uint32)(unsafe.Add(a, _consts[43])))
	if uint64(S) < uint64(R) {
		goto C
	}
	o = 0
D:
	T = 1048576
	if uint64(T) < uint64(o) {
		goto E
	}
	U = T
F:
	if uint64(o) < uint64(y) {
		goto G
	}
	V = y
H:
	if N < V {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[46])) = 0
	Fn2024(m, N)
	a = m.M
I:
	if uint32(g) < 8193 {
		goto J
	}
	ai = Fn2025(m, g, l1)
	a = m.M
	j = ai
	goto a
y:
	x = O
	goto z
A:
	Q = x
	goto B
C:
	o = int64(uint64(R-S) >> 2)
	goto D
E:
	U = o
	goto F
G:
	V = U
	goto H
J:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[41]))))
	aj = Fn2023(m, q)
	a = m.M
	if aj == 0 {
		goto p
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[3]))))
	r = q * 12
	b = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if uint32(ak) <= uint32(b) {
		g = i
		goto d
	}
	goto q
r:
	C = l1
	goto s
t:
	D = l1
	goto u
v:
	E = D
	goto w
c:
	return v
h:
	ay = m.G0
	f = ay - 32
	m.G0 = f
	h = k
e:
	az = *(*int32)(unsafe.Add(a, _consts[7]))
	if az != 0 {
		goto K
	}
	Fn2005(m)
	a = m.M
	goto e
i:
	G = l1
	goto j
k:
	H = l1
	goto l
m:
	I = H
	goto n
L:
	v = n
	goto c
M:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aJ
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	aV = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(aV) >> 20)
	aK = *(*int32)(unsafe.Add(a, _consts[45]))
	aL = Fn1975(m, aK, 33561946, f)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = d + l
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	if l1 == 250 {
		goto O
	}
	J = aE
P:
	if uint32(l1) < 196 {
		goto Q
	}
	K = J
R:
	if l1 != 0 {
		goto S
	}
	L = -2
T:
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(d)>>4)))) = uint8(L)
	if l1 != 0 {
		n = d
		goto b
	}
	if l == 0 {
		n = d
		goto b
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aH+d, aG, l)
	n = d
	goto b
K:
	aA = 0
	aR = *(*int64)(unsafe.Add(a, _consts[46]))
	aS = *(*int64)(unsafe.Add(a, _consts[47]))
	W = aR + aS
	z = int64(*(*uint32)(unsafe.Add(a, _consts[48])))
	aT = *(*int64)(unsafe.Add(a, _consts[49]))
	if aT < 51 {
		B = z
		goto U
	}
	aU = *(*int64)(unsafe.Add(a, _consts[50]))
	X = aU << 1
	Y = 134217728
	if X < Y {
		goto V
	}
	A = Y
W:
	if z < A {
		goto X
	}
	Z = z
Y:
	B = Z
U:
	aa = 134217728
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[43])))
	if uint64(ab) < uint64(aa) {
		goto Z
	}
	p = 0
aa:
	ac = 1048576
	if uint64(ac) < uint64(p) {
		goto ab
	}
	ad = ac
ac:
	if uint64(p) < uint64(B) {
		goto ad
	}
	ae = B
ae:
	if W < ae {
		goto af
	}
	*(*int64)(unsafe.Add(a, _consts[46])) = 0
	Fn2024(m, W)
	a = m.M
af:
	if uint32(h) < 8193 {
		goto ag
	}
	aB = Fn2025(m, h, l1)
	a = m.M
	n = aB
	goto b
V:
	A = X
	goto W
X:
	Z = A
	goto Y
Z:
	p = int64(uint64(aa-ab) >> 2)
	goto aa
ab:
	ad = p
	goto ac
ad:
	ae = ad
	goto ae
ag:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[41]))))
	aC = Fn2023(m, t)
	a = m.M
	if aC == 0 {
		goto M
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[3]))))
	u = t * 12
	d = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if uint32(aD) <= uint32(d) {
		h = l
		goto e
	}
	goto N
O:
	J = l1
	goto P
Q:
	K = l1
	goto R
S:
	L = K
	goto T
}
func Fn2007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, h, b, i, j, k, c, l, n, d, o, p, q int32
	e = l1
	if l0 < 1 {
		goto a
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	if g == f {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[78]))
	b = int32(uint32(l0) >> 13)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+b))))
	switch i + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	return
b:
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(q+int32(uint32(l0)>>4)))) = uint8(e)
	goto a
d:
	if l0&8191 != 0 {
		goto a
	}
	goto b
c:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[79]))
	c = k + b*12
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if l&8 == j {
		d = b
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = n
e:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	p = base.I32_rem_u_s(l0-d<<13, o)
	if p == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2026(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, h, i, c, j, k, d, l, n, o int32
	e = l1
	f = *(*int32)(unsafe.Add(a, _consts[78]))
	b = int32(uint32(l0) >> 13)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f+b))))
	switch g + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	return
b:
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(o+int32(uint32(l0)>>4)))) = uint8(e)
	goto a
d:
	if l0&8191 != 0 {
		goto a
	}
	goto b
c:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[79]))
	c = i + b*12
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if j&8 == h {
		d = b
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = k
e:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	n = base.I32_rem_u_s(l0-d<<13, l)
	if n == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2034(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, f, b, j, c, d, k, l, g, e, h int32
	_, _ = i, k
	i = 0
	f = *(*int32)(unsafe.Add(a, _consts[80]))
	b = *(*int32)(unsafe.Add(a, _consts[81]))
	j = *(*int32)(unsafe.Add(a, _consts[82]))
	if b != j {
		g = f
		e = b
		goto a
	}
	if b != 0 {
		goto b
	}
	c = 4096
c:
	d = Fn470(m, f, c<<3)
	a = m.M
	if d == 0 {
		goto d
	}
	k = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = c
	*(*int32)(unsafe.Add(a, _consts[80])) = d
	l = *(*int32)(unsafe.Add(a, _consts[81]))
	g = d
	e = l
a:
	*(*int32)(unsafe.Add(a, _consts[81])) = e + 1
	h = g + e<<3
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = l0
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = b << 1
	goto c
}
func Fn2035(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, e, i, c int32
	var j, d, k, f int64
	if !(1 <= l0) {
		return 0
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	b = h + int32(uint32(l0)>>5)&67108832
	j = *(*int64)(unsafe.Add(a, uint32(b)))
	d = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l0)>>4))) % 64)
	if j&d == 0 {
		c = g
		goto a
	}
	e = 0
	i = *(*int32)(unsafe.Add(a, _consts[83]))
	if i == e {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if k&d == 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = 1
b:
	f = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if f&d != 0 {
		c = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f | d
	c = 1
a:
	return c
}
func Fn2041(m *base.Module, l0 int64) {
	a := m.M
	var l, b, c, n, e, j, o, g, h, d, p, q, r, i int32
	var s, k int64
	var f, t float64
	_ = o
	l = m.G0
	b = l - 16
	m.G0 = b
	if uint64(l0) < 18444492273895866368 {
		goto a
	}
	if l0&4398046511104 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l0)), float64(2.251799813685248e+15))
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k = s
d:
	c = base.I32_wrap_i64(k)
	if uint32(c) < 3 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, _consts[85]))
	if n != 0 {
		goto e
	}
	Fn2016(m, f, c)
	a = m.M
a:
	m.G0 = b + 16
	return
c:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(l0))
	k = int64(uint64(l0)>>43) & 255
	goto d
e:
	e = base.I32_trunc_sat_f64_s(f)
	if e != 0 {
		goto f
	}
	if c != 4 {
		goto b
	}
f:
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	if c&-129 != 67 {
		goto g
	}
	if uint32(e) < uint32(j) {
		goto b
	}
g:
	if e < 1 {
		goto h
	}
	if !(uint32(e) < uint32(j)) {
	}
h:
	o = 0
	g = *(*int32)(unsafe.Add(a, _consts[86]))
	h = *(*int32)(unsafe.Add(a, _consts[87]))
	if h != 16 {
		goto i
	}
	d = g << 4
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88]))) = p
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))) = c
	t = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[90]))) = f
	*(*int32)(unsafe.Add(a, _consts[86])) = (g + 1) & 15
	Fn2016(m, t, q)
	a = m.M
	goto a
b:
	goto a
i:
	r = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = h + 1
	i = (g + h) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88]))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89]))) = c
	*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[90]))) = f
	goto b
}
func Fn2051(m *base.Module) {
	a := m.M
	var b, h, c, i, d, j, k, l, e, n, f, g, o int32
	var p float64
	_, _ = h, n
	for {
		b = *(*int32)(unsafe.Add(a, _consts[81]))
		if b < 1 {
		} else {
			h = 0
			c = b + -1
			*(*int32)(unsafe.Add(a, _consts[81])) = c
			i = *(*int32)(unsafe.Add(a, _consts[80]))
			d = i + c<<3
			j = *(*int32)(unsafe.Add(a, uint32(d)))
			k = *(*int32)(unsafe.Add(a, uint32(d)+4))
			Fn2015(m, j, k)
			a = m.M
			continue
		}
		l = 0
		e = *(*int32)(unsafe.Add(a, _consts[87]))
		if e == l {
			break
		}
		n = 0
		*(*int32)(unsafe.Add(a, _consts[87])) = e + -1
		f = *(*int32)(unsafe.Add(a, _consts[86]))
		*(*int32)(unsafe.Add(a, _consts[86])) = (f + 1) & 15
		g = f << 4
		p = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
		o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
		Fn2016(m, p, o)
		a = m.M
		continue
		break
	}
	return
}
func Fn2058(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, e, g, h, i, b, l, c, n, o int32
	var p, d, q, j int64
	if l0 == 0 {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		return f
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	e = k + l0
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(g) < uint32(h) {
		goto b
	}
	i = h
c:
	b = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b == l0+16 {
		goto a
	}
	if b < 1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	c = l + int32(uint32(b)>>5)&67108832
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	d = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(b)>>4))) % 64)
	if p&d == 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[83]))
	if o == n {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if q&d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = 1
d:
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if j&d != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j | d
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	return b
b:
	i = g
	goto c
}
func Fn2062(m *base.Module, l0 int32) {
	a := m.M
	var l, f, g, n, h, o, i, b, p, c, q, d, r, s, t, j int32
	var e, k int32
	var u int64
	_, _, _ = l, o, r
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + l0
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = *(*int32)(unsafe.Add(a, _consts[34]))
	if n == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	o = 0
	i = *(*int32)(unsafe.Add(a, _consts[91]))
	b = *(*int32)(unsafe.Add(a, _consts[35]))
	p = *(*int32)(unsafe.Add(a, _consts[92]))
	if b != p {
		j = f
		e = b
		k = i
		goto b
	}
	if b != 0 {
		goto c
	}
	c = 64
d:
	*(*int32)(unsafe.Add(a, _consts[92])) = c
	q = 0
	d = Fn470(m, i, c<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[91])) = d
	if d == q {
		goto e
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[35]))
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	j = t
	e = s
	k = d
b:
	*(*int32)(unsafe.Add(a, _consts[35])) = e + 1
	u = *(*int64)(unsafe.Add(a, uint32(j+l0)))
	*(*int64)(unsafe.Add(a, uint32(k+e<<3))) = u
a:
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = b << 1
	goto d
}
func Fn2072(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, ab, b, d, ac, ad, ae, n, af, A, o, g, ag, ah, B, ai int32
	var aj, ak, al, C, D, p, h, am, an, ao, E, ap, c, e, aq, ar int32
	var as, q, at, F, r, i, au, av, G, aw, ax, ay, az, f, H, aA int32
	var j, aB, s, aC, aD int32
	var aE, aF, I, t, aG, aH, J, K, u, L, v, N, O, k, P, Q int64
	var R, aI, aJ, aK, S, w, aL, aM, T, U, x, V, y, W, X, l int64
	var Y, Z, aa, aN int64
	_, _, _, _, _, _, _ = ad, ai, al, ar, aw, az, aD
	if 16777217 <= uint32(l0) {
		goto g
	}
	if uint32(l0) < 1023 {
		goto h
	}
	z = 72
	ab = m.G0
	b = ab - 32
	m.G0 = b
	d = l0<<3 + 16
b:
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	if ac != 0 {
		goto i
	}
	Fn2005(m)
	a = m.M
	goto b
g:
	aB = m.G0
	s = aB - 16
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_s(l0)
	aC = *(*int32)(unsafe.Add(a, _consts[45]))
	aD = Fn1975(m, aC, 33562071, s)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	H = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	j = aA + f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	return f
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[3]))))
	p = C * 12
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	if uint32(am) <= uint32(h) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4]))) = h + D
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = 72
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(h)>>4)))) = uint8(ao)
	f = h
	goto a
k:
	f = B
	goto a
l:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aI = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aI) >> 20)
	ak = *(*int32)(unsafe.Add(a, _consts[45]))
	al = Fn1975(m, ak, 33561946, b)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4]))) = g + A
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(g)>>4)))) = uint8(z)
	B = g
	goto c
i:
	ad = 0
	aE = *(*int64)(unsafe.Add(a, _consts[46]))
	aF = *(*int64)(unsafe.Add(a, _consts[47]))
	I = aE + aF
	t = int64(*(*uint32)(unsafe.Add(a, _consts[48])))
	aG = *(*int64)(unsafe.Add(a, _consts[49]))
	if aG < 51 {
		v = t
		goto n
	}
	aH = *(*int64)(unsafe.Add(a, _consts[50]))
	J = aH << 1
	K = 134217728
	if J < K {
		goto o
	}
	u = K
p:
	if t < u {
		goto q
	}
	L = t
r:
	v = L
n:
	N = 134217728
	O = int64(*(*uint32)(unsafe.Add(a, _consts[43])))
	if uint64(O) < uint64(N) {
		goto s
	}
	k = 0
t:
	P = 1048576
	if uint64(P) < uint64(k) {
		goto u
	}
	Q = P
v:
	if uint64(k) < uint64(v) {
		goto w
	}
	R = v
x:
	if I < R {
		goto y
	}
	*(*int64)(unsafe.Add(a, _consts[46])) = 0
	Fn2024(m, I)
	a = m.M
y:
	if uint32(d) < 8193 {
		goto z
	}
	ae = Fn2025(m, d, z)
	a = m.M
	B = ae
	goto c
o:
	u = J
	goto p
q:
	L = u
	goto r
s:
	k = int64(uint64(N-O) >> 2)
	goto t
u:
	Q = k
	goto v
w:
	R = Q
	goto x
z:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[41]))))
	af = Fn2023(m, n)
	a = m.M
	if af == 0 {
		goto l
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[3]))))
	o = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if uint32(ag) <= uint32(g) {
		d = A
		goto b
	}
	goto m
j:
	E = 72
	ap = m.G0
	c = ap - 32
	m.G0 = c
	e = D
d:
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	if aq != 0 {
		goto A
	}
	Fn2005(m)
	a = m.M
	goto d
B:
	f = G
	goto a
C:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ax
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aN = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aN) >> 20)
	ay = *(*int32)(unsafe.Add(a, _consts[45]))
	az = Fn1975(m, ay, 33561946, c)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = i + F
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(i)>>4)))) = uint8(E)
	G = i
	goto e
A:
	ar = 0
	aJ = *(*int64)(unsafe.Add(a, _consts[46]))
	aK = *(*int64)(unsafe.Add(a, _consts[47]))
	S = aJ + aK
	w = int64(*(*uint32)(unsafe.Add(a, _consts[48])))
	aL = *(*int64)(unsafe.Add(a, _consts[49]))
	if aL < 51 {
		y = w
		goto D
	}
	aM = *(*int64)(unsafe.Add(a, _consts[50]))
	T = aM << 1
	U = 134217728
	if T < U {
		goto E
	}
	x = U
F:
	if w < x {
		goto G
	}
	V = w
H:
	y = V
D:
	W = 134217728
	X = int64(*(*uint32)(unsafe.Add(a, _consts[43])))
	if uint64(X) < uint64(W) {
		goto I
	}
	l = 0
J:
	Y = 1048576
	if uint64(Y) < uint64(l) {
		goto K
	}
	Z = Y
L:
	if uint64(l) < uint64(y) {
		goto M
	}
	aa = y
N:
	if S < aa {
		goto O
	}
	*(*int64)(unsafe.Add(a, _consts[46])) = 0
	Fn2024(m, S)
	a = m.M
O:
	if uint32(e) < 8193 {
		goto P
	}
	as = Fn2025(m, e, E)
	a = m.M
	G = as
	goto e
E:
	x = T
	goto F
G:
	V = x
	goto H
I:
	l = int64(uint64(W-X) >> 2)
	goto J
K:
	Z = l
	goto L
M:
	aa = Z
	goto N
P:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[41]))))
	at = Fn2023(m, q)
	a = m.M
	if at == 0 {
		goto C
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[3]))))
	r = q * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	au = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if uint32(au) <= uint32(i) {
		e = F
		goto d
	}
	goto f
	goto f
}
func Fn2075(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, g, h, i int32
	var e, b, f int64
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(g) <= uint32(l2) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l2) < uint32(h) {
		goto b
	}
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = *(*int64)(unsafe.Add(a, uint32(d+i+l2<<3)))
	if b == 0 {
		f = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(l0))) = f
		return
	}
	if !(18444492273895866367 < uint64(b)) {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = b
		return
	}
	if b&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(b)), float64(2.251799813685248e+15))
		return
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(b)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_wrap_i64(b))
	return
}
func Fn2081(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, b, d, h, i int32
	var j float64
	var k, l, e, n, o, p int64
	_ = f
	f = 0
	g = m.G0
	c = 48
	b = g - c
	m.G0 = b
	j = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	d = base.I32_trunc_sat_f64_u(j)
	Fn2077(m, d, 4, b+16)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[96]))
	i = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_s(h - i)
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	Fn2077(m, d, 5, b)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, _consts[94])) = o
	p = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, _consts[95])) = p
	m.G0 = b + c
	return
}
func Fn2087(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	b = *(*int32)(unsafe.Add(a, _consts[98]))
	if b != l0 {
	} else {
		c = 0
		*(*int32)(unsafe.Add(a, _consts[99])) = c
	}
	d = *(*int32)(unsafe.Add(a, _consts[100]))
	if d != l0 {
	} else {
		e = 0
		*(*int32)(unsafe.Add(a, _consts[101])) = e
	}
	f = *(*int32)(unsafe.Add(a, _consts[102]))
	if f != l0 {
	} else {
		g = 0
		*(*int32)(unsafe.Add(a, _consts[103])) = g
	}
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	if h != l0 {
	} else {
		i = 0
		*(*int32)(unsafe.Add(a, _consts[105])) = i
	}
	j = *(*int32)(unsafe.Add(a, _consts[106]))
	if j != l0 {
	} else {
		k = 0
		*(*int32)(unsafe.Add(a, _consts[107])) = k
	}
	l = *(*int32)(unsafe.Add(a, _consts[108]))
	if l != l0 {
	} else {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[109])) = n
	}
	o = *(*int32)(unsafe.Add(a, _consts[110]))
	if o != l0 {
	} else {
		p = 0
		*(*int32)(unsafe.Add(a, _consts[111])) = p
	}
	q = *(*int32)(unsafe.Add(a, _consts[112]))
	if q != l0 {
	} else {
		r = 0
		*(*int32)(unsafe.Add(a, _consts[113])) = r
	}
	return
}
func Fn2094(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, aa, b, d, ab, ac, ad, l, ae, z, n, f, af, ag, A int32
	var ah, ai, aj, ak, B, C, o, g, al, am, an, D, ao, c, e, ap int32
	var aq, ar, p, as, E, q, h, at, au, F, av, aw, ax, ay, i, az int32
	var aA, G int32
	var aB, aC, H, r, aD, aE, I, J, s, K, t, L, N, j, O, P int64
	var Q, aF, aG, aH, R, u, aI, aJ, S, T, v, U, w, V, W, k int64
	var X, Y, Z, aK int64
	_, _, _, _, _, _ = ac, ah, ak, aq, av, ay
	x = l2 + 4
	if uint32(x) < 8193 {
		goto g
	}
	y = 195
	aa = m.G0
	b = aa - 32
	m.G0 = b
	d = x
b:
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	if ab != 0 {
		goto h
	}
	Fn2005(m)
	a = m.M
	goto b
a:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aA + i
	*(*int32)(unsafe.Add(a, uint32(G))) = l2
	if l2 == az {
		goto i
	}
	base.MemoryCopy(m, G+4, l1, l2)
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(i)
	return
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l2+11)>>3))+uint32(_consts[41]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[3]))))
	o = B * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if uint32(al) <= uint32(g) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4]))) = g + C
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	an = 195
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(g)>>4)))) = uint8(an)
	i = g
	goto a
k:
	i = A
	goto a
l:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aF = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aF) >> 20)
	aj = *(*int32)(unsafe.Add(a, _consts[45]))
	ak = Fn1975(m, aj, 33561946, b)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4]))) = f + z
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(f)>>4)))) = uint8(y)
	A = f
	goto c
h:
	ac = 0
	aB = *(*int64)(unsafe.Add(a, _consts[46]))
	aC = *(*int64)(unsafe.Add(a, _consts[47]))
	H = aB + aC
	r = int64(*(*uint32)(unsafe.Add(a, _consts[48])))
	aD = *(*int64)(unsafe.Add(a, _consts[49]))
	if aD < 51 {
		t = r
		goto n
	}
	aE = *(*int64)(unsafe.Add(a, _consts[50]))
	I = aE << 1
	J = 134217728
	if I < J {
		goto o
	}
	s = J
p:
	if r < s {
		goto q
	}
	K = r
r:
	t = K
n:
	L = 134217728
	N = int64(*(*uint32)(unsafe.Add(a, _consts[43])))
	if uint64(N) < uint64(L) {
		goto s
	}
	j = 0
t:
	O = 1048576
	if uint64(O) < uint64(j) {
		goto u
	}
	P = O
v:
	if uint64(j) < uint64(t) {
		goto w
	}
	Q = t
x:
	if H < Q {
		goto y
	}
	*(*int64)(unsafe.Add(a, _consts[46])) = 0
	Fn2024(m, H)
	a = m.M
y:
	if uint32(d) < 8193 {
		goto z
	}
	ad = Fn2025(m, d, y)
	a = m.M
	A = ad
	goto c
o:
	s = I
	goto p
q:
	K = s
	goto r
s:
	j = int64(uint64(L-N) >> 2)
	goto t
u:
	P = j
	goto v
w:
	Q = P
	goto x
z:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[41]))))
	ae = Fn2023(m, l)
	a = m.M
	if ae == 0 {
		goto l
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[3]))))
	n = l * 12
	f = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	af = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	if uint32(af) <= uint32(f) {
		d = z
		goto b
	}
	goto m
j:
	D = 195
	ao = m.G0
	c = ao - 32
	m.G0 = c
	e = C
d:
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	if ap != 0 {
		goto A
	}
	Fn2005(m)
	a = m.M
	goto d
B:
	i = F
	goto a
C:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aw
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aK = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aK) >> 20)
	ax = *(*int32)(unsafe.Add(a, _consts[45]))
	ay = Fn1975(m, ax, 33561946, c)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4]))) = h + E
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(h)>>4)))) = uint8(D)
	F = h
	goto e
A:
	aq = 0
	aG = *(*int64)(unsafe.Add(a, _consts[46]))
	aH = *(*int64)(unsafe.Add(a, _consts[47]))
	R = aG + aH
	u = int64(*(*uint32)(unsafe.Add(a, _consts[48])))
	aI = *(*int64)(unsafe.Add(a, _consts[49]))
	if aI < 51 {
		w = u
		goto D
	}
	aJ = *(*int64)(unsafe.Add(a, _consts[50]))
	S = aJ << 1
	T = 134217728
	if S < T {
		goto E
	}
	v = T
F:
	if u < v {
		goto G
	}
	U = u
H:
	w = U
D:
	V = 134217728
	W = int64(*(*uint32)(unsafe.Add(a, _consts[43])))
	if uint64(W) < uint64(V) {
		goto I
	}
	k = 0
J:
	X = 1048576
	if uint64(X) < uint64(k) {
		goto K
	}
	Y = X
L:
	if uint64(k) < uint64(w) {
		goto M
	}
	Z = w
N:
	if R < Z {
		goto O
	}
	*(*int64)(unsafe.Add(a, _consts[46])) = 0
	Fn2024(m, R)
	a = m.M
O:
	if uint32(e) < 8193 {
		goto P
	}
	ar = Fn2025(m, e, D)
	a = m.M
	F = ar
	goto e
E:
	v = S
	goto F
G:
	U = v
	goto H
I:
	k = int64(uint64(V-W) >> 2)
	goto J
K:
	Y = k
	goto L
M:
	Z = Y
	goto N
P:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[41]))))
	as = Fn2023(m, p)
	a = m.M
	if as == 0 {
		goto C
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[3]))))
	q = p * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	at = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	if uint32(at) <= uint32(h) {
		e = E
		goto d
	}
	goto f
	goto f
}
func Fn2102(m *base.Module, l0 float64) int64 {
	a := m.M
	var j, e, f, b, k, l, n, c, o, d, g, h int32
	var i int64
	_ = j
	if base.F64_ge(l0, float64(2.251799813685248e+15)) == 0 {
		goto a
	}
	if base.F64_lt(l0, float64(2.251804108652544e+15)) == 0 {
		goto a
	}
	h = base.I32_trunc_sat_f64_u(base.F64_add(l0, float64(-2.251799813685248e+15)))
b:
	return base.I64_extend_i32_u(h) | -2212217395085312
a:
	j = 0
	e = 4
	f = int32(*(*uint16)(unsafe.Add(a, _consts[3])))
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(k) <= uint32(b) {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = b + f
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(l+int32(uint32(b)>>4)))) = uint8(e)
	c = b
d:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + o
	i = base.I64_trunc_sat_f64_u(base.F64_abs(l0))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = base.F64_lt(l0, float64(0))
	if uint64(i) < 4294967296 {
		goto e
	}
	g = 2
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	h = c
	goto b
c:
	n = Fn2003(m, f, e)
	a = m.M
	c = n
	goto d
e:
	g = 1
	goto f
}
func Fn2105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, d int32
	var h, i, j, k, l, n, o, p int64
	e = m.G0
	b = e - 64
	m.G0 = b
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	c = Fn2104(m, b+48, b+32)
	a = m.M
	if c != 3 {
		d = c
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	f = Fn805(m, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = f
a:
	m.G0 = b + 64
	return d
b:
	return 0
}
func Fn2108(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, a int32
	var c, d int64
	var h, e, i, f float64
	g = m.G0
	a = g - 16
	m.G0 = a
	c = *(*int64)(unsafe.Add(b, uint32(l0)))
	if 18444492273895866367 < uint64(c) {
		if c&4398046511104 == 0 {
			e = base.F64_convert_i32_u(base.I32_wrap_i64(c))
		} else {
			*(*int64)(unsafe.Add(b, uint32(a)+8)) = 4
			*(*float64)(unsafe.Add(b, uint32(a))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
			h = *(*float64)(unsafe.Add(b, uint32(a)))
			e = h
		}
	} else {
		e = base.F64_reinterpret_i64(c)
	}
	d = *(*int64)(unsafe.Add(b, uint32(l1)))
	if 18444492273895866367 < uint64(d) {
		if d&4398046511104 == 0 {
			f = base.F64_convert_i32_u(base.I32_wrap_i64(d))
		} else {
			*(*int64)(unsafe.Add(b, uint32(a)+8)) = 4
			*(*float64)(unsafe.Add(b, uint32(a))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
			i = *(*float64)(unsafe.Add(b, uint32(a)))
			f = i
		}
	} else {
		f = base.F64_reinterpret_i64(d)
	}
	m.G0 = a + 16
	return base.F64_gt(e, f) - base.F64_lt(e, f)
}
func Fn2109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, e, h, c int32
	var f, i, j, k, l, n int64
	var o, p, q, r float64
	g = m.G0
	b = g - 32
	m.G0 = b
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if f != 1 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	o = *(*float64)(unsafe.Add(a, uint32(l0)))
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.B2i32(i == 1) & base.F64_eq(o, p)
a:
	m.G0 = b + 32
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(f)
	if e&-129 != 67 {
		goto c
	}
	if d&-129 == 67 {
		j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
		k = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
		l = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b))) = l
		n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
		h = Fn2093(m, b+16, b)
		a = m.M
		c = h
		goto a
	}
c:
	if e != d {
		c = 0
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(l0)))
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.B2i32(base.I32_trunc_sat_f64_u(q) == base.I32_trunc_sat_f64_u(r))
	goto a
}
func Fn2110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, k, b, c, d, l, e, f, n, h, i, j, o int32
	var p, q float64
	var r, s, t, u int64
	g = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r == 7 {
		goto b
	}
	d = g
c:
	if d == 0 {
		e = g
		goto d
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = l
d:
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+l3+e<<2&28)))
	if int32(uint32(f)>>16) != e {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + n
	i = f & 65535
	j = i << 3
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	q = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
e:
	m.G0 = b + 16
	return
b:
	d = base.I32_trunc_sat_f64_u(p)
	goto c
a:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn725(m, l0, b, l2, l3)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto e
	}
	return
}
func Fn2112(m *base.Module, l0 int32) {
	a := m.M
	var f, g, j, d, k, l, n, b, e, o, c, p, q int32
	var h, i int64
	_ = j
	f = 32
	g = int32(*(*uint16)(unsafe.Add(a, _consts[114])))
	j = 24
	d = *(*int32)(unsafe.Add(a, _consts[115]))
	k = *(*int32)(unsafe.Add(a, _consts[116]))
	if uint32(k) <= uint32(d) {
		n = Fn2003(m, g, f)
		a = m.M
		b = n
	} else {
		*(*int32)(unsafe.Add(a, _consts[115])) = d + g
		l = *(*int32)(unsafe.Add(a, _consts[6]))
		*(*uint8)(unsafe.Add(a, uint32(l+int32(uint32(d)>>4)))) = uint8(f)
		b = d
	}
	e = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	c = b + o
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(e)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	i = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*uint8)(unsafe.Add(a, uint32(b+p)+33)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 32
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(b)
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*uint8)(unsafe.Add(a, uint32(b+q)+34)) = uint8(e)
	return
}
func Fn2121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, i, j, b, k, d, l, e, f, n, o, p int32
	var q, r, s, t int64
	_ = j
	g = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch g {
	case 0:
		goto a
	default:
	case 2:
		goto b
	}
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33561643
	*(*int32)(unsafe.Add(a, uint32(c))) = 33561770
	i = *(*int32)(unsafe.Add(a, _consts[45]))
	j = Fn1975(m, i, 33561788, c)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = Fn2120(m, l0)
	a = m.M
	return p
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = l2
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = r
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if b == 0 {
		goto a
	}
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	if d == k {
		goto a
	}
	if uint32(b) < uint32(d) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	e = int32(uint32(b) >> 5)
	f = l + e&134217472 + e&224
	s = *(*int64)(unsafe.Add(a, uint32(f)))
	t = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if s&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(t^-1) == 0 {
		goto a
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(n+int32(uint32(b)>>9)))) = uint8(o)
	goto a
}
func Fn2122(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, b, i, c, j, d, e, k, l int32
	var n, o, p, q, r, s int64
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, _consts[117])) = g
	n = *(*int64)(unsafe.Add(a, _consts[95]))
	o = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, _consts[95])) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = n
	p = *(*int64)(unsafe.Add(a, _consts[94]))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, _consts[94])) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, _consts[97])) = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if b == f {
		goto a
	}
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	if c == i {
		goto a
	}
	if uint32(b) < uint32(c) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	d = int32(uint32(b) >> 5)
	e = j + d&134217472 + d&224
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	s = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if r&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(s^-1) == 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(k+int32(uint32(b)>>9)))) = uint8(l)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = 3
	return
}
func Fn2128(m *base.Module, l0 int32) {
	a := m.M
	var d, j, k, l, e, n, o, f, p, q, g, b, h, r, s, c int32
	var i int32
	d = 0
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(j+l0<<3))) = 0
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*uint8)(unsafe.Add(a, uint32(k+l0))) = uint8(d)
	l = *(*int32)(unsafe.Add(a, _consts[27]))
	e = l + l0<<2
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == d {
	} else {
		o = 0
		f = *(*int32)(unsafe.Add(a, _consts[25]))
		if f == o {
		} else {
			p = 0
			q = *(*int32)(unsafe.Add(a, _consts[26]))
			g = f
			b = q
			h = p
			for {
				r = *(*int32)(unsafe.Add(a, uint32(b)))
				if r != l0 {
					c = g
				} else {
					*(*int32)(unsafe.Add(a, uint32(b))) = -1
					s = *(*int32)(unsafe.Add(a, _consts[25]))
					c = s
				}
				i = h + 1
				if uint32(i) < uint32(c) {
					g = c
					b = b + 4
					h = i
					continue
				}
				break
				break
			}
		}
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
	}
	return
}
func Fn2130(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var k, e, b, l, n, f, g, o, c, h, i, d, p, j int32
	_, _, _ = k, n, p
	k = 0
	e = *(*int32)(unsafe.Add(a, _consts[118]))
	b = *(*int32)(unsafe.Add(a, _consts[119]))
	l = *(*int32)(unsafe.Add(a, _consts[120]))
	if b != l {
		c = e
		h = b
	} else {
		n = 0
		f = b<<1 + 64
		*(*int32)(unsafe.Add(a, _consts[120])) = f
		g = Fn470(m, e, f<<4)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[118])) = g
		o = *(*int32)(unsafe.Add(a, _consts[119]))
		c = g
		h = o
	}
	i = 4
	d = c + h<<(uint(i)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = l2
	p = 0
	j = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = j + 1
	return c + j<<(uint(i)%32)
}
func Fn2152(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	b := m.M
	var d, c, a int32
	var e, f int64
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	Fn2153(m, a, l1, l2, l3, l4^int64(-9223372036854775807-1))
	b = m.M
	e = *(*int64)(unsafe.Add(b, uint32(a)+8))
	f = *(*int64)(unsafe.Add(b, uint32(a)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
	m.G0 = a + c
	return
}
func Fn2158(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var n, a, g, c int32
	var h, d, i, j, e, f, o, p, k, l int64
	n = m.G0
	a = n - 16
	m.G0 = a
	if l1 != 0 {
		d = base.I64_extend_i32_u(l1)
		i = 0
		g = base.I32_clz(l1) ^ 31
		c = 112 - g
		if c <= 63 {
			if c == 0 {
				e = d
				f = i
			} else {
				j = base.I64_extend_i32_u(c)
				e = d << (uint(j) % 64)
				f = int64(uint64(d)>>(uint(base.I64_extend_i32_u(0-c))%64)) | i<<(uint(j)%64)
			}
		} else {
			e = 0
			f = d << (uint(base.I64_extend_i32_u(c)) % 64)
		}
		*(*int64)(unsafe.Add(b, uint32(a))) = e
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
		o = *(*int64)(unsafe.Add(b, uint32(a)+8))
		p = *(*int64)(unsafe.Add(b, uint32(a)))
		k = p
		l = base.I64_extend_i32_u(g)<<48 + (o ^ 281474976710656) + 4611404543450677248
	} else {
		h = 0
		k = h
		l = h
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = k
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = l
	m.G0 = a + 16
	return
}
func Fn2159(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var r, a, g, h, i, j, c int32
	var k, d, l, n, e, f, s, o, t, p, q int64
	r = m.G0
	a = r - 16
	m.G0 = a
	if l1 != 0 {
		g = 31
		h = l1 >> (uint(g) % 32)
		i = l1 ^ h - h
		d = base.I64_extend_i32_u(i)
		l = 0
		j = base.I32_clz(i) ^ g
		c = 112 - j
		if c <= 63 {
			if c == 0 {
				e = d
				f = l
			} else {
				n = base.I64_extend_i32_u(c)
				e = d << (uint(n) % 64)
				f = int64(uint64(d)>>(uint(base.I64_extend_i32_u(0-c))%64)) | l<<(uint(n)%64)
			}
		} else {
			e = 0
			f = d << (uint(base.I64_extend_i32_u(c)) % 64)
		}
		*(*int64)(unsafe.Add(b, uint32(a))) = e
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
		s = *(*int64)(unsafe.Add(b, uint32(a)+8))
		if l1 < 0 {
			o = int64(-9223372036854775807 - 1)
		} else {
			o = 0
		}
		t = *(*int64)(unsafe.Add(b, uint32(a)))
		p = t
		q = base.I64_extend_i32_u(j)<<48 + (s ^ 281474976710656) + 4611404543450677248 | o
	} else {
		k = 0
		p = k
		q = k
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = p
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = q
	m.G0 = a + 16
	return
}
func Fn2160(m *base.Module, l0 int64, l1 int64) int32 {
	g := m.M
	var h, l, a, i, j, b, n, c int32
	var d, k, e, f int64
	h = 0
	l = m.G0
	a = l - 16
	m.G0 = a
	if l1 < 0 {
		c = h
	} else {
		i = base.I32_wrap_i64(int64(uint64(l1) >> 48))
		j = i & 32767
		if uint32(j) < 16383 {
			c = h
		} else {
			if uint32(j+-16415) < 4294967264 {
				c = -1
			} else {
				d = l1&281474976710655 | 281474976710656
				b = (111 - i) & 127
				if b <= 63 {
					if b == 0 {
						e = l0
						f = d
					} else {
						k = base.I64_extend_i32_u(b)
						e = d<<(uint(base.I64_extend_i32_u(0-b))%64) | int64(uint64(l0)>>(uint(k)%64))
						f = int64(uint64(d) >> (uint(k) % 64))
					}
				} else {
					e = int64(uint64(d) >> (uint(base.I64_extend_i32_u(b)) % 64))
					f = 0
				}
				*(*int64)(unsafe.Add(g, uint32(a))) = e
				*(*int64)(unsafe.Add(g, uint32(a)+8)) = f
				n = *(*int32)(unsafe.Add(g, uint32(a)))
				c = n
			}
		}
	}
	m.G0 = a + 16
	return c
}
func Fn2161(m *base.Module, l0 int64, l1 int64) int32 {
	g := m.M
	var n, a, h, i, b, j, k, d int32
	var c, l, e, f int64
	n = m.G0
	a = n - 16
	m.G0 = a
	h = base.I32_wrap_i64(int64(uint64(l1) >> 48))
	i = h & 32767
	if uint32(i) < 16383 {
		d = 0
	} else {
		if 4294967264 < uint32(i+-16414) {
			c = l1&281474976710655 | 281474976710656
			b = (111 - h) & 127
			if b <= 63 {
				if b == 0 {
					e = l0
					f = c
				} else {
					l = base.I64_extend_i32_u(b)
					e = c<<(uint(base.I64_extend_i32_u(0-b))%64) | int64(uint64(l0)>>(uint(l)%64))
					f = int64(uint64(c) >> (uint(l) % 64))
				}
			} else {
				e = int64(uint64(c) >> (uint(base.I64_extend_i32_u(b)) % 64))
				f = 0
			}
			*(*int64)(unsafe.Add(g, uint32(a))) = e
			*(*int64)(unsafe.Add(g, uint32(a)+8)) = f
			j = *(*int32)(unsafe.Add(g, uint32(a)))
			if -1 < l1 {
				k = j
			} else {
				k = 0 - j
			}
			d = k
		} else {
			d = base.I32_wrap_i64(l1>>63) ^ 2147483647
		}
	}
	m.G0 = a + 16
	return d
}
func Fn2166(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	j := m.M
	var a, c, d, b, e, f, g, h, i int64
	a = 32
	c = int64(uint64(l3) >> (uint(a) % 64))
	d = int64(uint64(l1) >> (uint(a) % 64))
	b = 4294967295
	e = l3 & b
	f = l1 & b
	g = e * f
	h = int64(uint64(g)>>(uint(a)%64)) + e*d
	i = h&b + c*f
	*(*int64)(unsafe.Add(j, uint32(l0)+8)) = l4*l1 + l2*l3 + c*d + int64(uint64(h)>>(uint(a)%64)) + int64(uint64(i)>>(uint(a)%64))
	*(*int64)(unsafe.Add(j, uint32(l0))) = i<<(uint(a)%64) | g&b
	return
}
