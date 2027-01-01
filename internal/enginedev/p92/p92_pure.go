package p92

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p91"
	"math"
	"unsafe"
)

func Fn54(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, i, j, d, b, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B int32
	var e float64
	var f int64
	g = m.G0
	c = g - 2048
	m.G0 = c
	if 33030144 <= uint32(c) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(h-c) < 131073 {
		goto a
	}
	Fn1438(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	e = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))))
	if f&127 != 67 {
		goto b
	}
	b = base.I32_trunc_sat_f64_u(e)
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	if k != b {
		goto d
	}
	l = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = l
d:
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	if n != b {
		goto e
	}
	o = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = o
e:
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	if p != b {
		goto f
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = q
f:
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	if r != b {
		goto g
	}
	s = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = s
g:
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	if t != b {
		goto h
	}
	u = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = u
h:
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	if v != b {
		goto i
	}
	w = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = w
i:
	x = *(*int32)(unsafe.Add(a, _consts[15]))
	if x != b {
		goto j
	}
	y = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = y
j:
	z = *(*int32)(unsafe.Add(a, _consts[17]))
	if z != b {
		goto b
	}
	A = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = A
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[1]))) = 0
	m.G0 = c + 2048
	return
c:
	return
}
func Fn55(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, i, j, k, d, b, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B int32
	var e, C float64
	var f, g int64
	h = m.G0
	c = h - 2048
	m.G0 = c
	if 33030144 <= uint32(c) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(i-c) < 131073 {
		goto a
	}
	Fn1438(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	d = k + l1
	e = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))))
	if f&127 != 67 {
		goto b
	}
	b = base.I32_trunc_sat_f64_u(e)
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	if l != b {
		goto d
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = n
d:
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	if o != b {
		goto e
	}
	p = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = p
e:
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	if q != b {
		goto f
	}
	r = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = r
f:
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	if s != b {
		goto g
	}
	t = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = t
g:
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	if u != b {
		goto h
	}
	v = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = v
h:
	w = *(*int32)(unsafe.Add(a, _consts[13]))
	if w != b {
		goto i
	}
	x = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = x
i:
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	if y != b {
		goto j
	}
	z = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = z
j:
	A = *(*int32)(unsafe.Add(a, _consts[17]))
	if A != b {
		goto b
	}
	B = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = B
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[1]))) = C
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto k
	}
	Fn3745(m, l1)
	a = m.M
k:
	m.G0 = c + 2048
	return
c:
	return
}
func Fn123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k int32
	var l, n, d int64
	e = m.G0
	b = e - 2064
	m.G0 = b
	if 33030144 <= uint32(b+16) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(f-(b+16)) < 131073 {
		goto a
	}
	Fn1438(m, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	i = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = 4681158660628414464
	Fn3745(m, l1)
	a = m.M
	Fn93(m, b, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
d:
	m.G0 = b + 2064
	return
b:
	return
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	goto d
}
func Fn391(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, d, h, i, j, b, e, f int32
	var c int64
	g = m.G0
	d = g - 2048
	m.G0 = d
	if 33030144 <= uint32(d) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(h-d) < 131073 {
		goto a
	}
	Fn1438(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	b = j + l1
	e = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+3728)) = uint8(e)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = c
	Fn3745(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+3760)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = c
	Fn3745(m, l1)
	a = m.M
	f = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+3648)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+3600)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	m.G0 = d + 2048
	return
b:
	return
}
func Fn469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var c, d, k, l, n, o, e int64
	f = m.G0
	b = f - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(g-(b+64)) < 131073 {
		goto a
	}
	Fn1438(m, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	c = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn470(m, b+32, l1, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
d:
	m.G0 = b + 2112
	return
b:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(g-(b+32)) < 131073 {
		goto a
	}
	Fn1438(m, b+32)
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
func Fn631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(h-(b+48)) < 131073 {
		goto a
	}
	Fn1438(m, b+48)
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
func Fn663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, c, j int32
	var k float64
	var d, l, n, e int64
	f = m.G0
	b = f - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(g-b) < 131073 {
		goto a
	}
	Fn1438(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	k = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = k
	d = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = uint8(d)
	if uint32(base.I32_wrap_i64(d)) < 3 {
		goto c
	}
	Fn3745(m, l1)
	a = m.M
c:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
e:
	m.G0 = b + 2048
	return
b:
	return
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto e
}
func Fn687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var c, d, k, l, n, o, e int64
	f = m.G0
	b = f - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(g-(b+64)) < 131073 {
		goto a
	}
	Fn1438(m, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	c = 2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn685(m, b+32, l1, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
d:
	m.G0 = b + 2112
	return
b:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(h-(b+48)) < 131073 {
		goto a
	}
	Fn1438(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2336)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	w = *(*float64)(unsafe.Add(a, uint32(f)+2328))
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
func Fn772(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(i-(b+48)) < 131073 {
		goto a
	}
	Fn1438(m, b+48)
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
func Fn818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(g-(b+32)) < 131073 {
		goto a
	}
	Fn1438(m, b+32)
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
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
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
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto f
}
func Fn837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, f, g, h int32
	var i, j, k, l, c int64
	d = m.G0
	b = d - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(e-(b+32)) < 131073 {
		goto a
	}
	Fn1438(m, b+32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn763(m, b+16, l1, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
d:
	m.G0 = b + 2080
	return
b:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn842(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(b, _consts[19]))
	if uint32(f-(a+32)) < 131073 {
		goto a
	}
	Fn1438(m, a+32)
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
	Fn3828(m, l0, a, 94096, 1472336)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 2080
		return
	}
b:
	return
}
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, f, g, h int32
	var i, j, k, l, c int64
	d = m.G0
	b = d - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(e-(b+32)) < 131073 {
		goto a
	}
	Fn1438(m, b+32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn763(m, b+16, l1, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
d:
	m.G0 = b + 2080
	return
b:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn881(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(b, _consts[19]))
	if uint32(f-(a+32)) < 131073 {
		goto a
	}
	Fn1438(m, a+32)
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
	Fn3828(m, l0, a, 86256, 1472408)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 2080
		return
	}
b:
	return
}
func Fn882(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, g, h int32
	var c, i, j, k, l, d int64
	e = m.G0
	a = e - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[19]))
	if uint32(f-(a+80)) < 131073 {
		goto a
	}
	Fn1438(m, a+80)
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
	Fn2475(m, a+48, a+32, a+16, a)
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
func Fn885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(h-(b+48)) < 131073 {
		goto a
	}
	Fn1438(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	w = *(*float64)(unsafe.Add(a, uint32(f)+136))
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
func Fn887(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(i-(b+48)) < 131073 {
		goto a
	}
	Fn1438(m, b+48)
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
func Fn906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, f, g, h int32
	var i, j, k, l, c int64
	d = m.G0
	b = d - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(e-(b+32)) < 131073 {
		goto a
	}
	Fn1438(m, b+32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn763(m, b+16, l1, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
d:
	m.G0 = b + 2080
	return
b:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k int32
	var l, n, d int64
	e = m.G0
	b = e - 2064
	m.G0 = b
	if 33030144 <= uint32(b+16) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(f-(b+16)) < 131073 {
		goto a
	}
	Fn1438(m, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	i = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = 4681158660628414464
	Fn3745(m, l1)
	a = m.M
	Fn897(m, b, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
d:
	m.G0 = b + 2064
	return
b:
	return
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	goto d
}
func Fn922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k int32
	var l, n, d int64
	e = m.G0
	b = e - 2064
	m.G0 = b
	if 33030144 <= uint32(b+16) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(f-(b+16)) < 131073 {
		goto a
	}
	Fn1438(m, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	i = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = 4681158660628414464
	Fn3745(m, l1)
	a = m.M
	Fn897(m, b, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
d:
	m.G0 = b + 2064
	return
b:
	return
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	goto d
}
func Fn930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k int32
	var l, n, d int64
	e = m.G0
	b = e - 2064
	m.G0 = b
	if 33030144 <= uint32(b+16) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(f-(b+16)) < 131073 {
		goto a
	}
	Fn1438(m, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	i = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = 4681158660628414464
	Fn3745(m, l1)
	a = m.M
	Fn897(m, b, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
d:
	m.G0 = b + 2064
	return
b:
	return
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	goto d
}
func Fn939(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(i-(b+64)) < 131073 {
		goto a
	}
	Fn1438(m, b+64)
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
	Fn2482(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
}
func Fn959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(g-(b+32)) < 131073 {
		goto a
	}
	Fn1438(m, b+32)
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
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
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
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto f
}
func Fn963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, i, c, j, k int32
	var l, n, d int64
	e = m.G0
	b = e - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(f-b) < 131073 {
		goto a
	}
	Fn1438(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	j = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4607182418800017408
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == h {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
d:
	m.G0 = b + 2048
	return
b:
	return
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	goto d
}
func Fn973(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(i-(b+48)) < 131073 {
		goto a
	}
	Fn1438(m, b+48)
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
func Fn978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, i, c, j, k int32
	var l, n, d int64
	e = m.G0
	b = e - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(f-b) < 131073 {
		goto a
	}
	Fn1438(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	j = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4607182418800017408
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == h {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
d:
	m.G0 = b + 2048
	return
b:
	return
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	goto d
}
func Fn1010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, c, j int32
	var k float64
	var d, l, n, e int64
	f = m.G0
	b = f - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(g-b) < 131073 {
		goto a
	}
	Fn1438(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	k = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = k
	d = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(d)
	if uint32(base.I32_wrap_i64(d)) < 3 {
		goto c
	}
	Fn3745(m, l1)
	a = m.M
c:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
e:
	m.G0 = b + 2048
	return
b:
	return
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto e
}
func Fn1020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, c, d, e int32
	var k, l, n, o, p, q, r, s, t, u int64
	var v float64
	f = m.G0
	b = f - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(g-(b+64)) < 131073 {
		goto a
	}
	Fn1438(m, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn2484(m, b+48, b+32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(v) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	r = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
f:
	m.G0 = b + 2112
	return
b:
	return
d:
	t = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto f
}
func Fn1025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(h-(b+48)) < 131073 {
		goto a
	}
	Fn1438(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	w = *(*float64)(unsafe.Add(a, uint32(f)+920))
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
func Fn1029(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(i-(b+48)) < 131073 {
		goto a
	}
	Fn1438(m, b+48)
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
func Fn1043(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(i-(b+48)) < 131073 {
		goto a
	}
	Fn1438(m, b+48)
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
	g = 4607182418800017408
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
}
func Fn1044(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(i-(b+48)) < 131073 {
		goto a
	}
	Fn1438(m, b+48)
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
func Fn1085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(h-(b+48)) < 131073 {
		goto a
	}
	Fn1438(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	w = *(*float64)(unsafe.Add(a, uint32(f)+24))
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
func Fn1108(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j int32
	var c, d, e, f, k, l int64
	g = m.G0
	a = g - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[19]))
	if uint32(h-(a+80)) < 131073 {
		goto a
	}
	Fn1438(m, a+80)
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
	e = 4679805711570436096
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
	Fn1873(m, l0, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn1163(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(b, _consts[19]))
	if uint32(f-(a+32)) < 131073 {
		goto a
	}
	Fn1438(m, a+32)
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
	Fn3828(m, l0, a, 86208, 1472264)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 2080
		return
	}
b:
	return
}
func Fn1180(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(i-(b+48)) < 131073 {
		goto a
	}
	Fn1438(m, b+48)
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
func Fn1202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, c, d, e int32
	var f, g, n, o, p, q int64
	var r float64
	h = m.G0
	b = h - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(i-(b+64)) < 131073 {
		goto a
	}
	Fn1438(m, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	Fn1200(m, b+48, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto d
	}
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	p = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
f:
	m.G0 = b + 2112
	return
b:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
}
func Fn1213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(h-(b+48)) < 131073 {
		goto a
	}
	Fn1438(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	w = *(*float64)(unsafe.Add(a, uint32(f)+920))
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
func Fn1220(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(i-(b+48)) < 131073 {
		goto a
	}
	Fn1438(m, b+48)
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
func Fn1244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, i, c, j, k int32
	var l, n, d int64
	e = m.G0
	b = e - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(f-b) < 131073 {
		goto a
	}
	Fn1438(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	j = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = 4607182418800017408
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == h {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
d:
	m.G0 = b + 2048
	return
b:
	return
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	goto d
}
func Fn1248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(g-(b+32)) < 131073 {
		goto a
	}
	Fn1438(m, b+32)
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
func Fn1253(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(i-(b+48)) < 131073 {
		goto a
	}
	Fn1438(m, b+48)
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
func Fn1255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(h-(b+48)) < 131073 {
		goto a
	}
	Fn1438(m, b+48)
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
func Fn1258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j, c, d, e int32
	var k, l, n, o, p, q, r, s, t, u int64
	var v float64
	f = m.G0
	b = f - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(g-(b+64)) < 131073 {
		goto a
	}
	Fn1438(m, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn2490(m, b+48, b+32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(v) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	r = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
f:
	m.G0 = b + 2112
	return
b:
	return
d:
	t = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto f
}
func Fn1281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, c, j int32
	var k float64
	var d, l, n, e int64
	f = m.G0
	b = f - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(g-b) < 131073 {
		goto a
	}
	Fn1438(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	k = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = k
	d = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = uint8(d)
	if uint32(base.I32_wrap_i64(d)) < 3 {
		goto c
	}
	Fn3745(m, l1)
	a = m.M
c:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
e:
	m.G0 = b + 2048
	return
b:
	return
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto e
}
func Fn1294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var c, d, k, l, n, o, e int64
	f = m.G0
	b = f - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(g-(b+64)) < 131073 {
		goto a
	}
	Fn1438(m, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn1283(m, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
d:
	m.G0 = b + 2112
	return
b:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn1331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l int32
	var n float64
	var d, o, p, q, e int64
	f = m.G0
	b = f - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(g-(b+48)) < 131073 {
		goto a
	}
	Fn1438(m, b+48)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = n
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	o = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn1328(m, b+16, j, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn1332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l int32
	var n float64
	var d, o, p, q, e int64
	f = m.G0
	b = f - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(g-(b+48)) < 131073 {
		goto a
	}
	Fn1438(m, b+48)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = n
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	o = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn1328(m, b+16, j, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn1382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, c, h, i, j int32
	var k float64
	var l, n, o, p, q, r int64
	d = m.G0
	b = d - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(e-(b+64)) < 131073 {
		goto a
	}
	Fn1438(m, b+64)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3840)))
	if h != 7 {
		goto c
	}
	k = *(*float64)(unsafe.Add(a, uint32(c)+3832))
	if base.I32_trunc_sat_f64_u(k) != 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	Fn394(m, b+48, l1, b+32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
c:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn704(m, l0, l1, b+16, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
}
func Fn1405(m *base.Module, l0 float64, l1 int32) float64 {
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
func Fn1408(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1411(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1424(m *base.Module, l0 float64, l1 int32) float64 {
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
func Fn1425(m *base.Module, l0 float64) float64 {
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
	as = *(*float64)(unsafe.Add(q, uint32(G<<3)+uint32(_consts[28])))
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
	at = Fn3856(m, am, I)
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
	aq = *(*float64)(unsafe.Add(q, uint32(D<<3)+uint32(_consts[28])))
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
	ar = Fn3856(m, ae, F)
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
func Fn1433(m *base.Module, l0 int32) {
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
	k = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(f)&65535)%64))+-4))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))) = b
	return
a:
	return
b:
	h = 16
	i = 32 - base.I32_clz(int32(uint32(c+65543)>>(uint(h)%32))+-1)
	j = i & 65535 << 2
	l = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(i)&65535)%64))<<(uint(h)%32)+-4))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29]))) = b
	goto a
}
func Fn1435(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[31])) = 48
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
	i = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[29])))
	if i == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(y<<16+i+-4)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[29]))) = N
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
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	if k == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(j+k+-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))) = O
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
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	if l&65535 != 0 {
		goto s
	}
	C = 0
	n = *(*int32)(unsafe.Add(a, _consts[29]))
	if n == C {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, _consts[29])) = P
	o = n
u:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))) = o + j
	b = o
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))) = l + j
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
func Fn1451(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h, i int32
	var c, d, j, k, l, n int64
	e = m.G0
	a = e - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[19]))
	if uint32(f-(a+80)) < 131073 {
		goto a
	}
	Fn1438(m, a+80)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	c = 1
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	j = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn2482(m, a+64, a+32, a+16)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		l = *(*int64)(unsafe.Add(b, uint32(a)+72))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
		n = *(*int64)(unsafe.Add(b, uint32(a)+64))
		*(*int64)(unsafe.Add(b, uint32(a))) = n
		i = Fn3808(m, a, 81048, 1)
		b = m.M
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
		*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(i)
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn1466(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h, i int32
	var c, d, j, k, l, n int64
	e = m.G0
	a = e - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[19]))
	if uint32(f-(a+80)) < 131073 {
		goto a
	}
	Fn1438(m, a+80)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	c = 1
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	j = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn2482(m, a+64, a+32, a+16)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		l = *(*int64)(unsafe.Add(b, uint32(a)+72))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
		n = *(*int64)(unsafe.Add(b, uint32(a)+64))
		*(*int64)(unsafe.Add(b, uint32(a))) = n
		i = Fn3808(m, a, 81048, 1)
		b = m.M
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
		*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(i)
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn1482(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, p, q, r, s, f, g, e, d, t, u, v, w, b, x int32
	var h, y, i, z, j, A, B, k, C, l int32
	var D float64
	var n int64
	o = m.G0
	c = o - 2048
	m.G0 = c
	if 33030144 <= uint32(c) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(p-c) < 131073 {
		goto a
	}
	Fn1438(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	f = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[36]))))
	e = f * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	if uint32(t) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))) = d + g
	u = *(*int32)(unsafe.Add(a, _consts[39]))
	v = 37
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(d)>>4)))) = uint8(v)
	b = d
d:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(x+b))) = r
	h = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	i = y + b + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(h)
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(z+b)+4)) = 1
	j = s + b
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = D
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto e
	}
	Fn3745(m, b)
	a = m.M
e:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[40]))
	k = Fn3696(m, A, 6)
	a = m.M
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	l = k + C
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 52
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	m.G0 = c + 2048
	return
b:
	return
c:
	w = Fn3718(m, g, 37)
	a = m.M
	b = w
	goto d
}
func Fn1483(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(f-(b+48)) < 131073 {
		goto a
	}
	Fn1438(m, b+48)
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
	Fn1484(m, l0, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = b + 2096
		return
	}
b:
	return
}
func Fn1506(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, p, q, e, r, s, f, t, u, g, b, h, v, w, c int32
	var i, x, y, j, k, z, l, A, B, n, C, D int32
	_ = B
	if l0 != 0 {
		x = *(*int32)(unsafe.Add(a, _consts[41]))
		if uint32(x) <= uint32(l1) {
		} else {
			y = *(*int32)(unsafe.Add(a, _consts[42]))
			j = y + l1<<2
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			if k < 1 {
			} else {
				z = *(*int32)(unsafe.Add(a, _consts[43]))
				l = z + k<<2
				A = *(*int32)(unsafe.Add(a, uint32(l)))
				*(*int32)(unsafe.Add(a, uint32(l))) = A + -1
			}
			*(*int32)(unsafe.Add(a, uint32(j))) = -1
			B = 0
			n = *(*int32)(unsafe.Add(a, _consts[44]))
			*(*int32)(unsafe.Add(a, _consts[44])) = n + 1
			C = *(*int32)(unsafe.Add(a, _consts[45]))
			*(*int64)(unsafe.Add(a, uint32(C+l1<<3))) = 0
			D = *(*int32)(unsafe.Add(a, _consts[46]))
			*(*int32)(unsafe.Add(a, uint32(D+n<<2))) = l1
		}
		return
	}
	d = 0
	o = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(o+l1<<3))) = 0
	p = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(p+l1))) = uint8(d)
	q = *(*int32)(unsafe.Add(a, _consts[43]))
	e = q + l1<<2
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == d {
	} else {
		s = 0
		f = *(*int32)(unsafe.Add(a, _consts[41]))
		if f == s {
		} else {
			t = 0
			u = *(*int32)(unsafe.Add(a, _consts[42]))
			g = f
			b = u
			h = t
			for {
				v = *(*int32)(unsafe.Add(a, uint32(b)))
				if v != l1 {
					c = g
				} else {
					*(*int32)(unsafe.Add(a, uint32(b))) = -1
					w = *(*int32)(unsafe.Add(a, _consts[41]))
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
func Fn1509(m *base.Module) {
	a := m.M
	var f, b, g, h, i, j, k, c, d, e, l, n int32
	_ = l
	f = m.G0
	b = f - 512
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[49]))
	if g != 0 {
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[50]))
		*(*int32)(unsafe.Add(a, _consts[50])) = i + 1
		*(*int32)(unsafe.Add(a, _consts[51])) = h
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[52]))
		if k == j {
		} else {
			c = 0
			*(*int32)(unsafe.Add(a, _consts[53])) = 1
			*(*int32)(unsafe.Add(a, _consts[52])) = c
			*(*int32)(unsafe.Add(a, _consts[54])) = c
			d = 34237680
			e = 512
			base.MemoryCopy(m, b, d, e)
			Fn3726(m, c)
			a = m.M
			base.MemoryCopy(m, d, b, e)
			*(*int32)(unsafe.Add(a, _consts[53])) = c
		}
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = n + 1
	m.G0 = b + 512
	return
}
func Fn1512(m *base.Module) {
	b := m.M
	var d, e, a, f, g, h, i int32
	var c, j, k int64
	_, _ = d, h
	d = 0
	e = m.G0
	a = e - 112
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[49]))
	*(*int32)(unsafe.Add(b, _consts[49])) = f + 1
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = -4611686018427387904
	j = *(*int64)(unsafe.Add(b, _consts[55]))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	k = *(*int64)(unsafe.Add(b, _consts[56]))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	Fn2524(m, a+48, a+32, a+16, a, 2, a+96)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = 0
	i = *(*int32)(unsafe.Add(b, _consts[49]))
	*(*int32)(unsafe.Add(b, _consts[49])) = i + -1
	m.G0 = a + 112
	return
}
func Fn1679(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn3823(m, c+16, c)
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
		Fn1643(m, l0, b)
		a = m.M
		m.G0 = b + 64
		return
	}
	Fn3716(m, 45, 55440)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn3716(m, 42, 46400)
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
func Fn1729(m *base.Module, l0 int32, l1 int32) {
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
	e = 4679810109616947200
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
	Fn1528(m, a+128, a+64, a+48, a+32, a+16)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn3714(m, a)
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
func Fn1801(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1782(m, b+32, b+16, b)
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
	Fn3716(m, 42, 55552)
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
func Fn1805(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1783(m, b+64, b+32)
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
	Fn1770(m, l0, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
	return
}
func Fn1876(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h int32
	var c, i, j, k, l, n, o, p, d int64
	e = m.G0
	b = e - 96
	m.G0 = b
	f = Fn1834(m)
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
	Fn1556(m, b+64, b+48, b+32, b+16, b)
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
func Fn1877(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j int32
	var c, d, e, k, l, n, o, p, f int64
	g = m.G0
	b = g - 112
	m.G0 = b
	h = Fn1834(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	d = 4635329916471083008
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
	Fn1556(m, b+64, b+48, b+32, b+16, b)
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
func Fn1892(m *base.Module, l0 int32, l1 int32) {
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
	Fn1780(m, l0, b+16)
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
	Fn1778(m, b+32, b)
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
func Fn1895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var G, o, H, I, J, b, d, K, L, N, i, O, f, j, c, P int32
	var Q, R, S, T, g, U, V, W, X, Y, p, Z, q, r, s, t int32
	var u, v, e int32
	var aa, ab, w, k, ac, ad, x, y, l, z, n, A, B, h, C, D int64
	var E, ae, F int64
	_, _, _ = L, U, X
	G = 0
	o = *(*int32)(unsafe.Add(a, _consts[59]))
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
	K = *(*int32)(unsafe.Add(a, _consts[60]))
	if K != 0 {
		goto f
	}
	Fn3720(m)
	a = m.M
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[59])) = g
	Y = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, g+p, Y, int32(81920))
	Z = *(*int32)(unsafe.Add(a, _consts[59]))
	q = Z
	r = p
	goto e
h:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = V
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	ae = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(ae) >> 20)
	W = *(*int32)(unsafe.Add(a, _consts[63]))
	X = Fn3690(m, W, 33562026, b)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37]))) = c + f
	Q = *(*int32)(unsafe.Add(a, _consts[39]))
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
	aa = *(*int64)(unsafe.Add(a, _consts[64]))
	ab = *(*int64)(unsafe.Add(a, _consts[65]))
	w = aa + ab
	k = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	ac = *(*int64)(unsafe.Add(a, _consts[67]))
	if ac < 51 {
		n = k
		goto i
	}
	ad = *(*int64)(unsafe.Add(a, _consts[68]))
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
	B = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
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
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn3739(m, w)
	a = m.M
t:
	if uint32(d) < 8193 {
		goto u
	}
	N = Fn3740(m, d, I)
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
	i = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[69]))))
	O = Fn3738(m, i)
	a = m.M
	if O == 0 {
		goto h
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[36]))))
	j = i * 12
	c = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	if uint32(P) <= uint32(c) {
		d = f
		goto b
	}
	goto c
	goto c
}
func Fn1959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn3716(m, 42, 54784)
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
	Fn3661(m, l0, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 80
		return
	}
b:
	return
}
func Fn1977(m *base.Module, l0 int32, l1 int32) {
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
	Fn1525(m, b+16, b)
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
func Fn1979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1980(m, b+64, b+48, b+32, b+16, b)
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
func Fn1981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1980(m, b+64, b+48, b+32, b+16, b)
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
func Fn1990(m *base.Module, l0 int32, l1 int32) {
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
		Fn3806(m, b+32, b)
		a = m.M
		i = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
	}
	m.G0 = b + 48
	return
}
func Fn2019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn3716(m, 42, 47752)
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
	Fn1765(m, l0, b+32, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 48
		return
	}
c:
	return
}
func Fn2022(m *base.Module, l0 int32, l1 int32) {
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
	Fn1704(m, a+48, a+16, 67103744, -2013265921, 134217726, a)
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
func Fn2046(m *base.Module, l0 int32, l1 int32) {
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
	Fn1525(m, b+16, b)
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
func Fn2049(m *base.Module, l0 int32, l1 int32) {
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
	Fn3716(m, 42, 53792)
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
func Fn2051(m *base.Module, l0 int32, l1 int32) {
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
	Fn1606(m, b+32, b, 0)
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
	Fn3716(m, 42, 6888)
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
	Fn1795(m, b+32, b+16, 5)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
b:
	return
}
func Fn2052(m *base.Module, l0 int32, l1 int32) {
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
	Fn1606(m, b+32, b, 1)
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
	Fn3716(m, 42, 25744)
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
	Fn1795(m, b+32, b+16, 1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
b:
	return
}
func Fn2059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = Fn3718(m, u, 0)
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
	C = Fn1694(m, A, c)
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(t)+int64(int32(19))))>>3))+uint32(_consts[69]))))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[36]))))
	o = v * 12
	b = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	I = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	if uint32(I) <= uint32(b) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37]))) = b + i
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[39]))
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
	N = Fn3718(m, i, 0)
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
func Fn2067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, c, f, g, h, i, e, d, j, k, l int32
	var o float64
	_ = n
	if l4 <= l0 {
		l = l4
	} else {
		n = 0
		b = *(*int32)(unsafe.Add(a, _consts[0]))
		o = *(*float64)(unsafe.Add(a, _consts[70]))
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
					*(*int32)(unsafe.Add(a, uint32(b+l3+j)+uint32(_consts[71]))) = e
				} else {
					*(*int32)(unsafe.Add(a, uint32(b+l2+j)+uint32(_consts[72]))) = e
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
func Fn2079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1638(m, b+96, b+64)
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
	Fn3661(m, l0, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 112
		return
	}
b:
	return
}
func Fn2091(m *base.Module, l0 float64) float64 {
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
	av = *(*float64)(unsafe.Add(e, uint32(A)+uint32(_consts[73])))
	ar = 20
	V = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(K)>>52)) << (uint(ar) % 32) >> (uint(ar) % 32))
	W = base.F64_add(av, base.F64_mul(V, float64(0.6931471805598903)))
	aw = *(*float64)(unsafe.Add(e, uint32(A)+uint32(_consts[74])))
	ax = *(*float64)(unsafe.Add(e, uint32(A)+uint32(_consts[75])))
	ay = *(*float64)(unsafe.Add(e, uint32(A)+uint32(_consts[76])))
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
	az = *(*float64)(unsafe.Add(e, uint32(B)+uint32(_consts[73])))
	as = 20
	ae = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(N)>>52)) << (uint(as) % 32) >> (uint(as) % 32))
	af = base.F64_add(az, base.F64_mul(ae, float64(0.6931471805598903)))
	aA = *(*float64)(unsafe.Add(e, uint32(B)+uint32(_consts[74])))
	aB = *(*float64)(unsafe.Add(e, uint32(B)+uint32(_consts[75])))
	aC = *(*float64)(unsafe.Add(e, uint32(B)+uint32(_consts[76])))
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
func Fn2098(m *base.Module, l0 float64, l1 int64, l2 int64) float64 {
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
func Fn2102(m *base.Module, l0 float64) float64 {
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
	F = Fn3867(m, base.F64_add(a, float64(-1416.0996898839683)))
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
func Fn2107(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn3716(m, 42, 49120)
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
	Fn1602(m, b+48, b+32, b+16, b)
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
func Fn2138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn3716(m, 42, 26840)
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
	Fn1602(m, b+48, b+32, b+16, b)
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
func Fn2150(m *base.Module) float64 {
	a := m.M
	var i, c, d, j, k int32
	var g, h, l, n, e, b, f int64
	_, _, _ = i, j, k
	i = 0
	g = *(*int64)(unsafe.Add(a, _consts[77]))
	h = *(*int64)(unsafe.Add(a, _consts[78]))
	if g|h != 0 {
		e = g
		b = h
		goto b
	}
	c = Fn1656(m, 34169720, 8)
	a = m.M
	if c != 0 {
		goto c
	}
d:
	if c != 0 {
		goto a
	}
	d = Fn1656(m, 34169728, 8)
	a = m.M
	if d != 0 {
		goto e
	}
f:
	if d != 0 {
		goto a
	}
	j = 0
	l = *(*int64)(unsafe.Add(a, _consts[77]))
	n = *(*int64)(unsafe.Add(a, _consts[78]))
	e = l | 1
	b = n
b:
	k = 0
	f = e ^ b
	*(*int64)(unsafe.Add(a, _consts[77])) = base.I64_rotl(f, int64(37))
	*(*int64)(unsafe.Add(a, _consts[78])) = base.I64_rotl(b, int64(24)) ^ f<<16 ^ f
	return base.F64_mul(base.F64_convert_i64_u(int64(uint64(e+b)>>11)), float64(1.1102230246251565e-16))
a:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[31])) = c
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[31])) = d
	goto f
}
func Fn2153(m *base.Module, l0 int32, l1 int32) {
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
	Fn1534(m, b+48, b+16)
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
	Fn1534(m, b+32, b)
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
func Fn2155(m *base.Module, l0 int32, l1 int32) {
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4676803495070793728
d:
	m.G0 = b + 16
	return
a:
	Fn3716(m, 42, 55656)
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
	Fn1724(m, l0, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto d
	}
e:
	return
}
func Fn2191(m *base.Module, l0 int32, l1 int32) {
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
	Fn1608(m, l0, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
d:
	m.G0 = b + 32
	return
a:
	Fn3716(m, 42, 5040)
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
	Fn1795(m, l0, b+16, 3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto d
	}
b:
	return
}
func Fn2204(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	if base.I32_trunc_sat_f64_u(h) != 73800 {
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
	*(*int64)(unsafe.Add(a, _consts[79])) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[80])) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 32
	return
a:
	Fn3716(m, 42, 60832)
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
	Fn1517(m, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
d:
	return
}
func Fn2205(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	if base.I32_trunc_sat_f64_u(h) != 73800 {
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
	*(*int64)(unsafe.Add(a, _consts[79])) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[80])) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 32
	return
a:
	Fn3716(m, 42, 60832)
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
	Fn1517(m, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
d:
	return
}
func Fn2211(m *base.Module, l0 int32, l1 int32) {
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
	e = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn1770(m, l0, b+16, b)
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
func Fn2226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn3716(m, 42, 52392)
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
	Fn1593(m, l0, b+32, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = b + 48
		return
	}
c:
	return
}
func Fn2235(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn3716(m, 42, 6784)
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
	Fn2135(m, l0, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto d
	}
e:
	return
}
func Fn2306(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	var h, i, j, k, l, n int64
	c = m.G0
	a = c - 2112
	m.G0 = a
	if 33030144 <= uint32(a+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[19]))
	if uint32(d-(a+64)) < 131073 {
		goto a
	}
	Fn1438(m, a+64)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	h = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	j = *(*int64)(unsafe.Add(b, _consts[81]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	k = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	Fn2283(m, a+48, a+32, a+16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn3828(m, l0, a, 401624, 1713392)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 2112
		return
	}
b:
	return
}
func Fn2308(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	var h, i, j, k, l, n int64
	c = m.G0
	a = c - 2112
	m.G0 = a
	if 33030144 <= uint32(a+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[19]))
	if uint32(d-(a+64)) < 131073 {
		goto a
	}
	Fn1438(m, a+64)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	h = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	j = *(*int64)(unsafe.Add(b, _consts[81]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	k = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	Fn2283(m, a+48, a+32, a+16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn3828(m, l0, a, 402056, 1713536)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 2112
		return
	}
b:
	return
}
func Fn2309(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	var h, i, j, k, l, n int64
	c = m.G0
	a = c - 2112
	m.G0 = a
	if 33030144 <= uint32(a+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[19]))
	if uint32(d-(a+64)) < 131073 {
		goto a
	}
	Fn1438(m, a+64)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	h = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	j = *(*int64)(unsafe.Add(b, _consts[81]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	k = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	Fn2283(m, a+48, a+32, a+16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn3828(m, l0, a, 402088, 1713608)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 2112
		return
	}
b:
	return
}
func Fn2310(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	var h, i, j, k, l, n int64
	c = m.G0
	a = c - 2112
	m.G0 = a
	if 33030144 <= uint32(a+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[19]))
	if uint32(d-(a+64)) < 131073 {
		goto a
	}
	Fn1438(m, a+64)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	h = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	j = *(*int64)(unsafe.Add(b, _consts[81]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	k = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	Fn2283(m, a+48, a+32, a+16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn3828(m, l0, a, 402064, 1713680)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 2112
		return
	}
b:
	return
}
func Fn2311(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	var h, i, j, k, l, n int64
	c = m.G0
	a = c - 2112
	m.G0 = a
	if 33030144 <= uint32(a+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[19]))
	if uint32(d-(a+64)) < 131073 {
		goto a
	}
	Fn1438(m, a+64)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	h = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	j = *(*int64)(unsafe.Add(b, _consts[81]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	k = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	Fn2283(m, a+48, a+32, a+16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn3828(m, l0, a, 402072, 1713752)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 2112
		return
	}
b:
	return
}
func Fn2312(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	var h, i, j, k, l, n int64
	c = m.G0
	a = c - 2112
	m.G0 = a
	if 33030144 <= uint32(a+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[19]))
	if uint32(d-(a+64)) < 131073 {
		goto a
	}
	Fn1438(m, a+64)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	h = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	j = *(*int64)(unsafe.Add(b, _consts[81]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	k = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	Fn2283(m, a+48, a+32, a+16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn3828(m, l0, a, 402080, 1713824)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 2112
		return
	}
b:
	return
}
func Fn2314(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	var h, i, j, k, l, n int64
	c = m.G0
	a = c - 2112
	m.G0 = a
	if 33030144 <= uint32(a+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[19]))
	if uint32(d-(a+64)) < 131073 {
		goto a
	}
	Fn1438(m, a+64)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	h = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	j = *(*int64)(unsafe.Add(b, _consts[81]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	k = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	Fn2283(m, a+48, a+32, a+16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn3828(m, l0, a, 402104, 1713968)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 2112
		return
	}
b:
	return
}
func Fn2339(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, c, v, w, x, y, h, i, g, d, z, A, B, C, b, D int32
	var e, j, k, E, l, F, n, o, G, f, p, H, q, I, r int32
	var s, t int64
	var J float64
	u = m.G0
	c = u - 2048
	m.G0 = c
	if 33030144 <= uint32(c) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(v-c) < 131073 {
		goto a
	}
	Fn1438(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[36]))))
	g = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	if uint32(z) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37]))) = d + i
	A = *(*int32)(unsafe.Add(a, _consts[39]))
	B = 37
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(B)
	b = d
d:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(D+b))) = x
	e = b + 32
	j = 0
e:
	k = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	l = E + e
	*(*uint8)(unsafe.Add(a, uint32(l+-16))) = uint8(k)
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l+-24))) = s
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	n = F + e
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(n+-8))) = s
	o = j + 2
	if 2 != o {
		e = e + 32
		j = o
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(G+b)+4)) = 2
	f = y + b
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = J
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn3745(m, b)
	a = m.M
f:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	H = *(*int32)(unsafe.Add(a, _consts[84]))
	q = Fn3696(m, p, 6)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	r = q + I
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 16
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	m.G0 = c + 2048
	return
b:
	return
c:
	C = Fn3718(m, i, 37)
	a = m.M
	b = C
	goto d
}
func Fn2350(m *base.Module, l0 int32) {
	b := m.M
	var d, a, e, f, g int32
	var c, h, i int64
	d = m.G0
	a = d - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[19]))
	if uint32(e-(a+80)) < 131073 {
		goto a
	}
	Fn1438(m, a+80)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	h = *(*int64)(unsafe.Add(b, _consts[85]))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = h
	i = *(*int64)(unsafe.Add(b, _consts[86]))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	Fn2338(m, l0, a+32, a+16, a)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn2351(m *base.Module, l0 int32) {
	b := m.M
	var f, a, g, h, i int32
	var d, c, e int64
	f = m.G0
	a = f - 2144
	m.G0 = a
	if 33030144 <= uint32(a+96) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[19]))
	if uint32(g-(a+96)) < 131073 {
		goto a
	}
	Fn1438(m, a+96)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	e = 4690197608281407488
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	Fn2338(m, l0, a+32, a+16, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 2144
		return
	}
b:
	return
}
func Fn2430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, d, u, v, e, f, h, w, x, b, i, j, k, l, n, o int32
	var y, c, p int32
	var g, q, r, s int64
	t = m.G0
	d = t - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, _consts[87]))
	v = m.G0
	e = v - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	f = Fn2428(m, l0, d+12, 34165828)
	a = m.M
	m.G0 = e + 16
	h = -1
	if f != h {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 44
	p = h
d:
	m.G0 = d + 16
	return p
c:
	w = *(*int32)(unsafe.Add(a, _consts[88]))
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
	*(*int32)(unsafe.Add(a, _consts[31])) = 28
	c = -1
a:
	m.G0 = b + 32
	p = c
	goto d
b:
	k = Fn1647(m, f, b+8)
	a = m.M
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = k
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
	o = Fn1654(m, f, int32(uint32(l1^l)>>24)&1, w, int32(uint32(l1)>>12)&n, s&r, s, l1&n, b+4)
	a = m.M
	if o != 0 {
		*(*int32)(unsafe.Add(a, _consts[31])) = o
		c = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = y
	goto a
}
func Fn2431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, u, v, e, f, h, w, x, b, i, j, k, l, n, o int32
	var y, c, p int32
	var g, q, r, s int64
	t = m.G0
	d = t - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, _consts[87]))
	v = m.G0
	e = v - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	f = Fn2428(m, l0, d+12, 34165828)
	a = m.M
	m.G0 = e + 16
	h = -1
	if f != h {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 44
	p = h
d:
	m.G0 = d + 16
	return p
c:
	w = *(*int32)(unsafe.Add(a, _consts[88]))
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
	*(*int32)(unsafe.Add(a, _consts[31])) = 28
	c = -1
a:
	m.G0 = b + 32
	p = c
	goto d
b:
	k = Fn1647(m, f, b+8)
	a = m.M
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = k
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
	o = Fn1654(m, f, int32(uint32(l1^l)>>24)&1, w, int32(uint32(l1)>>12)&n, s&r, s, l1&n, b+4)
	a = m.M
	if o != 0 {
		*(*int32)(unsafe.Add(a, _consts[31])) = o
		c = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = y
	goto a
}
func Fn2485(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2524(m, l0, b+40, b+24, b+8, 0, b+72)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.G0 = b + 80
	return
b:
	Fn3716(m, 42, 0)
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
func Fn2536(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1516(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2849(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1459(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2875(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn883(m, l0, e, b+48, b+32, b+16, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn2880(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn802(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2882(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn940(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2884(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn844(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2894(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn669(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2897(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn846(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2902(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn804(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2919(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn854(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2927(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1222(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2932(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn942(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2943(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1254(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2948(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1116(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2949(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1117(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2951(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1119(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2952(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1120(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2953(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1121(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2956(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1124(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2957(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1125(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2958(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1126(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2959(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1127(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2960(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1128(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2961(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1129(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2964(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1132(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2973(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn809(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2974(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn811(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2975(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn812(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2976(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn813(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2977(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn814(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn2980(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1035(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2986(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn952(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2999(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn979(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3000(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn953(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3013(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn504(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3014(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn506(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3016(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn774(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3019(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1257(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3020(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1038(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3022(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn355(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3023(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn66(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3041(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn544(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3043(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn552(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3045(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn558(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3046(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn559(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3063(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn820(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3065(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn753(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3066(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn754(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3068(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn955(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3069(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn821(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3073(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn893(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3074(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn867(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3086(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn868(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3088(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn896(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3089(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn74(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3090(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn789(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3099(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn1304(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3100(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn828(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3101(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn829(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3108(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn1309(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3109(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1093(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3125(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn298(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3126(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn308(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3130(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn76(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3132(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn77(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3138(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn371(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3139(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn29(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3141(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1270(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3144(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn1060(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3145(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn1271(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3150(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn566(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3151(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn568(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3152(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn569(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3153(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn572(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3154(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn573(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3155(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn574(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3156(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn575(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3157(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn576(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3158(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn577(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3160(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn578(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3163(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn496(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3164(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn581(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3166(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn681(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3183(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn314(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3185(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1324(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3187(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1364(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3192(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn525(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3196(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1204(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3204(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1101(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3206(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn684(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3208(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn613(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3217(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn708(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3229(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn527(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3230(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn528(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3231(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn529(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3233(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn531(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3234(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn532(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3235(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn533(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3237(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn534(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3238(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn536(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3241(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn580(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3249(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn617(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3250(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn588(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3253(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1103(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3254(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn652(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3261(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1277(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3264(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn1026(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3265(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn1278(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3266(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn1329(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3269(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1027(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3298(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn969(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3302(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn619(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3308(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn839(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3316(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn798(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3322(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn971(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3324(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1158(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3327(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1212(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3329(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1030(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3332(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn972(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3335(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn114(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3337(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn116(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3338(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn117(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3339(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn118(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3340(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn119(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3341(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn120(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3342(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn121(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3346(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn124(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3348(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn126(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3350(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn128(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3351(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn129(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3356(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn133(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3358(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn134(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3359(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1365(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3360(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1366(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3361(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn135(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3362(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn136(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3363(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn915(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3367(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn138(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3369(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn918(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3371(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn919(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3372(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn139(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3377(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn142(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3379(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1370(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3380(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1371(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3381(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1372(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3382(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1373(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3383(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn143(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3384(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn144(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3388(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn146(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3390(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn923(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3394(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn150(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3398(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn152(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3400(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1374(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3401(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1375(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3402(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1376(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3403(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1377(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3404(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn153(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3405(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn927(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3409(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn154(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3411(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn931(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3415(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn158(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3420(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn161(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3422(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn163(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3423(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn164(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3424(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn165(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3425(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn166(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3426(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn167(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3427(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
func Fn3431(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn172(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3433(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn174(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3435(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn176(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3436(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn177(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3443(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn183(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3445(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn185(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3446(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn186(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3447(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn187(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3448(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn188(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3449(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn189(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3450(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn190(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3454(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn194(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3456(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn196(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3460(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn200(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3466(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn204(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3468(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn206(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3469(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn207(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3470(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn208(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3471(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
func Fn3472(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn210(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3473(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn211(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3477(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn215(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3479(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn217(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3483(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn221(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3487(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn321(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3488(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn322(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3489(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn323(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3495(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1031(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3498(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn46(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3500(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn47(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3515(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn349(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3516(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
func Fn3518(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn351(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3519(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn352(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3520(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn353(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3521(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn878(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3524(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn354(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3525(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn1334(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3526(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1335(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3527(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn1336(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3528(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1337(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3529(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1338(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3530(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1339(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3539(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn326(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn3540(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn327(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3544(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn720(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3551(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn731(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3552(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn732(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn3557(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn664(m, l0, e, b+48, b+32, b+16, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn3577(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn665(m, l0, e, b+48, b+32, b+16, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn3636(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var e, a, f int32
	var d, c, g, h, i, j, k, l, n int64
	e = m.G0
	a = e - 112
	m.G0 = a
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = base.F64_convert_i32_u(base.I32_wrap_i64(l1))
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	g = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn2329(m, l0, a+64, a+48, a+32, a+16, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 112
	return
}
func Fn3665(m *base.Module) {
	a := m.M
	var Y, d, Z, r, s, t, j, aa, b, e, k, ab, f, u, v, l int32
	var ac, w, x, y, n, z, c, A, g, o, B, C, ad, D, E, F int32
	var ae, af, G, h, p, H, I, ag, J, K, L, ah, N, i, q, O int32
	var P, ai, Q, R, S, aj, T int32
	var U, V, W, X int64
	Y = m.G0
	d = Y - 16
	m.G0 = d
	Z = Fn1645(m, d+12, d+8)
	a = m.M
	if Z != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r != 0 {
		goto g
	}
	T = 34169736
h:
	*(*int32)(unsafe.Add(a, _consts[89])) = T
	m.G0 = d + 16
	return
c:
	Fn1655(m, 71)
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
	j = Fn1432(m, t+16, 4)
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
	k = Fn1432(m, e+16, 4)
	a = m.M
	if k != 0 {
		goto l
	}
k:
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = 48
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
	ad = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(B)&65535)%64))+-4))) = ad
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[30]))) = g
a:
	Fn1655(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	af = Fn1644(m, c, b)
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
	ag = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(H)&65535)%64))+-4))) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[30]))) = h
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
	ai = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(O)&65535)%64))+-4))) = ai
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[30]))) = i
r:
	goto c
i:
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = 48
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
	ae = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(E)&65535)%64))<<(uint(D)%32)+-4))) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[29]))) = g
	goto d
e:
	goto p
o:
	J = 16
	K = 32 - base.I32_clz(int32(uint32(p+65543)>>(uint(J)%32))+-1)
	L = K & 65535 << 2
	ah = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(K)&65535)%64))<<(uint(J)%32)+-4))) = ah
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[29]))) = h
	goto e
f:
	goto r
q:
	Q = 16
	R = 32 - base.I32_clz(int32(uint32(q+65543)>>(uint(Q)%32))+-1)
	S = R & 65535 << 2
	aj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(R)&65535)%64))<<(uint(Q)%32)+-4))) = aj
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[29]))) = i
	goto f
}
func Fn3678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
						l = Fn3668(m, b, 256, l0)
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
				o = Fn3668(m, b, h, l0)
				d = m.M
			}
		}
	}
	m.G0 = b + 256
	return
}
func Fn3680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	p = Fn2448(m, l3)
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
func Fn3686(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	d = Fn3679(m, l0, 2147483647, l1, l2)
	b = m.M
	m.G0 = a + 16
	return d
}
func Fn3709(m *base.Module, l0 float64, l1 int32) float64 {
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
	r = *(*int32)(unsafe.Add(a, _consts[90]))
	if -1 < r {
		e = r
		goto a
	}
	j = 1
	f = Fn3666(m, 33561806)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = j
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
	k = Fn3666(m, 33561809)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H == 47 {
		goto e
	}
	t = 33561573
f:
	if k != 0 {
		goto g
	}
	v = 33561581
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	w = c + 16
	J = Fn3681(m, w, 1024, t, c)
	a = m.M
	g = Fn2446(m, w, 33561783)
	a = m.M
	if g == 0 {
		goto b
	}
	x = 4
	K = Fn3682(m, c+12, 1, x, g)
	a = m.M
	if K != x {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != 1718180436 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = 1
i:
	Q = Fn2465(m, g)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[90]))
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
	Fn3683(m, p, y, b+40, b+44, y, b+48)
	a = m.M
	X = int64(*(*int32)(unsafe.Add(a, uint32(n)+36)))
	S = Fn3684(m, p+X, n)
	a = m.M
	if -1 < S {
		z = n
		goto l
	}
k:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = 61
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
	o = 33562199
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
	t = 33561557
	goto f
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I != 0 {
		goto u
	}
	u = 33561581
v:
	v = u
	goto h
u:
	u = k
	goto v
b:
	N = Fn1412(m, d, 44)
	a = m.M
	if N != 0 {
		l = 0
		goto w
	}
	O = Fn1412(m, d, 47)
	a = m.M
	l = base.B2i32(O == 0)
w:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = l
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
func Fn3717(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, _consts[60]))
	if ag != 0 {
		goto g
	}
	Fn3720(m)
	a = m.M
	goto d
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0+7)>>3))+uint32(_consts[69]))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[36]))))
	s = F * 12
	c = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[37])))
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	if uint32(at) <= uint32(c) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[37]))) = c + k
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[39]))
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
	aq = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aq
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	aQ = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(aQ) >> 20)
	ar = *(*int32)(unsafe.Add(a, _consts[63]))
	as = Fn3690(m, ar, 33562026, e)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 32
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[37]))) = b + i
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[39]))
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
	aM = *(*int64)(unsafe.Add(a, _consts[64]))
	aN = *(*int64)(unsafe.Add(a, _consts[65]))
	N = aM + aN
	w = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aO = *(*int64)(unsafe.Add(a, _consts[67]))
	if aO < 51 {
		y = w
		goto x
	}
	aP = *(*int64)(unsafe.Add(a, _consts[68]))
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
	S = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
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
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn3739(m, N)
	a = m.M
I:
	if uint32(g) < 8193 {
		goto J
	}
	ai = Fn3740(m, g, l1)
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
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[69]))))
	aj = Fn3738(m, q)
	a = m.M
	if aj == 0 {
		goto p
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[36]))))
	r = q * 12
	b = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[37])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[38])))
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
	az = *(*int32)(unsafe.Add(a, _consts[60]))
	if az != 0 {
		goto K
	}
	Fn3720(m)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aJ
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	aV = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(aV) >> 20)
	aK = *(*int32)(unsafe.Add(a, _consts[63]))
	aL = Fn3690(m, aK, 33562026, f)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[37]))) = d + l
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[39]))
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
	aR = *(*int64)(unsafe.Add(a, _consts[64]))
	aS = *(*int64)(unsafe.Add(a, _consts[65]))
	W = aR + aS
	z = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aT = *(*int64)(unsafe.Add(a, _consts[67]))
	if aT < 51 {
		B = z
		goto U
	}
	aU = *(*int64)(unsafe.Add(a, _consts[68]))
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
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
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
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn3739(m, W)
	a = m.M
af:
	if uint32(h) < 8193 {
		goto ag
	}
	aB = Fn3740(m, h, l1)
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[69]))))
	aC = Fn3738(m, t)
	a = m.M
	if aC == 0 {
		goto M
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[36]))))
	u = t * 12
	d = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[37])))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[38])))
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
func Fn3767(m *base.Module) {
	a := m.M
	var b, h, c, i, d, j, k, l, e, n, f, g, o int32
	var p float64
	_, _ = h, n
	for {
		b = *(*int32)(unsafe.Add(a, _consts[91]))
		if b < 1 {
		} else {
			h = 0
			c = b + -1
			*(*int32)(unsafe.Add(a, _consts[91])) = c
			i = *(*int32)(unsafe.Add(a, _consts[92]))
			d = i + c<<3
			j = *(*int32)(unsafe.Add(a, uint32(d)))
			k = *(*int32)(unsafe.Add(a, uint32(d)+4))
			Fn3730(m, j, k)
			a = m.M
			continue
		}
		l = 0
		e = *(*int32)(unsafe.Add(a, _consts[93]))
		if e == l {
			break
		}
		n = 0
		*(*int32)(unsafe.Add(a, _consts[93])) = e + -1
		f = *(*int32)(unsafe.Add(a, _consts[94]))
		*(*int32)(unsafe.Add(a, _consts[94])) = (f + 1) & 15
		g = f << 4
		p = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
		o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
		Fn3731(m, p, o)
		a = m.M
		continue
		break
	}
	return
}
func Fn3774(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[97]))
	c = l + int32(uint32(b)>>5)&67108832
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	d = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(b)>>4))) % 64)
	if p&d == 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[98]))
	if o == n {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if q&d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 1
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
func Fn3778(m *base.Module, l0 int32) {
	a := m.M
	var l, f, g, n, h, o, i, b, p, c, q, d, r, s, t, j int32
	var e, k int32
	var u int64
	_, _, _ = l, o, r
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + l0
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = *(*int32)(unsafe.Add(a, _consts[50]))
	if n == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	o = 0
	i = *(*int32)(unsafe.Add(a, _consts[100]))
	b = *(*int32)(unsafe.Add(a, _consts[51]))
	p = *(*int32)(unsafe.Add(a, _consts[101]))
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
	*(*int32)(unsafe.Add(a, _consts[101])) = c
	q = 0
	d = Fn1434(m, i, c<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[100])) = d
	if d == q {
		goto e
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[51]))
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	j = t
	e = s
	k = d
b:
	*(*int32)(unsafe.Add(a, _consts[51])) = e + 1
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
func Fn3788(m *base.Module, l0 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, _consts[60]))
	if ac != 0 {
		goto i
	}
	Fn3720(m)
	a = m.M
	goto b
g:
	aB = m.G0
	s = aB - 16
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_s(l0)
	aC = *(*int32)(unsafe.Add(a, _consts[63]))
	aD = Fn3690(m, aC, 33562151, s)
	a = m.M
	Fn2100(m)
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
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[36]))))
	p = C * 12
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[37])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	if uint32(am) <= uint32(h) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[37]))) = h + D
	an = *(*int32)(unsafe.Add(a, _consts[39]))
	ao = 72
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(h)>>4)))) = uint8(ao)
	f = h
	goto a
k:
	f = B
	goto a
l:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aI = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aI) >> 20)
	ak = *(*int32)(unsafe.Add(a, _consts[63]))
	al = Fn3690(m, ak, 33562026, b)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37]))) = g + A
	ah = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(g)>>4)))) = uint8(z)
	B = g
	goto c
i:
	ad = 0
	aE = *(*int64)(unsafe.Add(a, _consts[64]))
	aF = *(*int64)(unsafe.Add(a, _consts[65]))
	I = aE + aF
	t = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aG = *(*int64)(unsafe.Add(a, _consts[67]))
	if aG < 51 {
		v = t
		goto n
	}
	aH = *(*int64)(unsafe.Add(a, _consts[68]))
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
	O = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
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
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn3739(m, I)
	a = m.M
y:
	if uint32(d) < 8193 {
		goto z
	}
	ae = Fn3740(m, d, z)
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
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[69]))))
	af = Fn3738(m, n)
	a = m.M
	if af == 0 {
		goto l
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[36]))))
	o = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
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
	aq = *(*int32)(unsafe.Add(a, _consts[60]))
	if aq != 0 {
		goto A
	}
	Fn3720(m)
	a = m.M
	goto d
B:
	f = G
	goto a
C:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ax
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aN = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aN) >> 20)
	ay = *(*int32)(unsafe.Add(a, _consts[63]))
	az = Fn3690(m, ay, 33562026, c)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[37]))) = i + F
	av = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(i)>>4)))) = uint8(E)
	G = i
	goto e
A:
	ar = 0
	aJ = *(*int64)(unsafe.Add(a, _consts[64]))
	aK = *(*int64)(unsafe.Add(a, _consts[65]))
	S = aJ + aK
	w = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aL = *(*int64)(unsafe.Add(a, _consts[67]))
	if aL < 51 {
		y = w
		goto D
	}
	aM = *(*int64)(unsafe.Add(a, _consts[68]))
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
	X = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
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
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn3739(m, S)
	a = m.M
O:
	if uint32(e) < 8193 {
		goto P
	}
	as = Fn3740(m, e, E)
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
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[69]))))
	at = Fn3738(m, q)
	a = m.M
	if at == 0 {
		goto C
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[36]))))
	r = q * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[37])))
	au = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[38])))
	if uint32(au) <= uint32(i) {
		e = F
		goto d
	}
	goto f
	goto f
}
func Fn3791(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn3797(m *base.Module, l0 int32) {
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
	k = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	d = base.I32_trunc_sat_f64_u(j)
	Fn3793(m, d, 4, b+16)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[105]))
	i = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_s(h - i)
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	Fn3793(m, d, 5, b)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, _consts[103])) = o
	p = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, _consts[104])) = p
	m.G0 = b + c
	return
}
func Fn3810(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ab = *(*int32)(unsafe.Add(a, _consts[60]))
	if ab != 0 {
		goto h
	}
	Fn3720(m)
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l2+11)>>3))+uint32(_consts[69]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[36]))))
	o = B * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	if uint32(al) <= uint32(g) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37]))) = g + C
	am = *(*int32)(unsafe.Add(a, _consts[39]))
	an = 195
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(g)>>4)))) = uint8(an)
	i = g
	goto a
k:
	i = A
	goto a
l:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aF = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aF) >> 20)
	aj = *(*int32)(unsafe.Add(a, _consts[63]))
	ak = Fn3690(m, aj, 33562026, b)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37]))) = f + z
	ag = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(f)>>4)))) = uint8(y)
	A = f
	goto c
h:
	ac = 0
	aB = *(*int64)(unsafe.Add(a, _consts[64]))
	aC = *(*int64)(unsafe.Add(a, _consts[65]))
	H = aB + aC
	r = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aD = *(*int64)(unsafe.Add(a, _consts[67]))
	if aD < 51 {
		t = r
		goto n
	}
	aE = *(*int64)(unsafe.Add(a, _consts[68]))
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
	N = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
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
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn3739(m, H)
	a = m.M
y:
	if uint32(d) < 8193 {
		goto z
	}
	ad = Fn3740(m, d, y)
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
	l = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[69]))))
	ae = Fn3738(m, l)
	a = m.M
	if ae == 0 {
		goto l
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[36]))))
	n = l * 12
	f = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	af = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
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
	ap = *(*int32)(unsafe.Add(a, _consts[60]))
	if ap != 0 {
		goto A
	}
	Fn3720(m)
	a = m.M
	goto d
B:
	i = F
	goto a
C:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aw
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aK = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aK) >> 20)
	ax = *(*int32)(unsafe.Add(a, _consts[63]))
	ay = Fn3690(m, ax, 33562026, c)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[37]))) = h + E
	au = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(h)>>4)))) = uint8(D)
	F = h
	goto e
A:
	aq = 0
	aG = *(*int64)(unsafe.Add(a, _consts[64]))
	aH = *(*int64)(unsafe.Add(a, _consts[65]))
	R = aG + aH
	u = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aI = *(*int64)(unsafe.Add(a, _consts[67]))
	if aI < 51 {
		w = u
		goto D
	}
	aJ = *(*int64)(unsafe.Add(a, _consts[68]))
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
	W = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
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
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn3739(m, R)
	a = m.M
O:
	if uint32(e) < 8193 {
		goto P
	}
	ar = Fn3740(m, e, D)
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
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[69]))))
	as = Fn3738(m, p)
	a = m.M
	if as == 0 {
		goto C
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[36]))))
	q = p * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[37])))
	at = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[38])))
	if uint32(at) <= uint32(h) {
		e = E
		goto d
	}
	goto f
	goto f
}
func Fn3825(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3826(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn3809(m, b+16, b)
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
func Fn3828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1565(m, l0, b, l2, l3)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto e
	}
	return
}
func Fn3839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33561723
	*(*int32)(unsafe.Add(a, uint32(c))) = 33561850
	i = *(*int32)(unsafe.Add(a, _consts[63]))
	j = Fn3690(m, i, 33561868, c)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = Fn3838(m, l0)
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
	d = *(*int32)(unsafe.Add(a, _consts[60]))
	if d == k {
		goto a
	}
	if uint32(b) < uint32(d) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[97]))
	e = int32(uint32(b) >> 5)
	f = l + e&134217472 + e&224
	s = *(*int64)(unsafe.Add(a, uint32(f)))
	t = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if s&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(t^-1) == 0 {
		goto a
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[107]))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(n+int32(uint32(b)>>9)))) = uint8(o)
	goto a
}
func Fn3840(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, b, i, c, j, d, e, k, l int32
	var n, o, p, q, r, s int64
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, _consts[108])) = g
	n = *(*int64)(unsafe.Add(a, _consts[104]))
	o = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, _consts[104])) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = n
	p = *(*int64)(unsafe.Add(a, _consts[103]))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, _consts[103])) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, _consts[106])) = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if b == f {
		goto a
	}
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[60]))
	if c == i {
		goto a
	}
	if uint32(b) < uint32(c) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[97]))
	d = int32(uint32(b) >> 5)
	e = j + d&134217472 + d&224
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	s = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if r&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(s^-1) == 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[107]))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(k+int32(uint32(b)>>9)))) = uint8(l)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = 3
	return
}
func Fn3846(m *base.Module, l0 int32) {
	a := m.M
	var d, j, k, l, e, n, o, f, p, q, g, b, h, r, s, c int32
	var i int32
	d = 0
	j = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(j+l0<<3))) = 0
	k = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(k+l0))) = uint8(d)
	l = *(*int32)(unsafe.Add(a, _consts[43]))
	e = l + l0<<2
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == d {
	} else {
		o = 0
		f = *(*int32)(unsafe.Add(a, _consts[41]))
		if f == o {
		} else {
			p = 0
			q = *(*int32)(unsafe.Add(a, _consts[42]))
			g = f
			b = q
			h = p
			for {
				r = *(*int32)(unsafe.Add(a, uint32(b)))
				if r != l0 {
					c = g
				} else {
					*(*int32)(unsafe.Add(a, uint32(b))) = -1
					s = *(*int32)(unsafe.Add(a, _consts[41]))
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
func Fn3878(m *base.Module, l0 int32, l1 int32) {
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
