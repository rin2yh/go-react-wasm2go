package p91

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p90"
	"math"
	"unsafe"
)

func Fn30(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, c int32
	var d, j, k, l, n, o, p, q int64
	var r float64
	e = m.G0
	b = e - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(f-(b+64)) < 131073 {
		goto b
	}
	Fn1437(m, b+64)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	Fn3826(m, b+32, b+16, 94944, 1251152)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if l != 1 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_eq(r, float64(9)) != 0 {
		c = l1
		goto d
	}
c:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn3826(m, b+48, b, 155784, 1251224)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = b + 48
d:
	p = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2112
	return
a:
	return
}
func Fn122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y int64
	var z float64
	g = m.G0
	b = g - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+64)) < 131073 {
		goto b
	}
	Fn1437(m, b+64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681197143535386624
	Fn3743(m, l1)
	a = m.M
	Fn93(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn102(m, b+48, l1, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(z) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	v = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
f:
	m.G0 = b + 2112
	return
a:
	return
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w int64
	var x float64
	g = m.G0
	b = g - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+64)) < 131073 {
		goto b
	}
	Fn1437(m, b+64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681200991826083840
	Fn3743(m, l1)
	a = m.M
	Fn93(m, b+32, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn1359(m, b+48, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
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
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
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
	m.G0 = b + 2112
	return
a:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto f
}
func Fn127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w int64
	var x float64
	g = m.G0
	b = g - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+64)) < 131073 {
		goto b
	}
	Fn1437(m, b+64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681171854767947776
	Fn3743(m, l1)
	a = m.M
	Fn93(m, b+32, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn1360(m, b+48, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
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
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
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
	m.G0 = b + 2112
	return
a:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto f
}
func Fn129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A int64
	var B float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn1437(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681146016244695040
	Fn3743(m, l1)
	a = m.M
	Fn93(m, b+64, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn1354(m, b+80, l1, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(B) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2144
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y int64
	var z float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681194394756317184
	Fn3743(m, l1)
	a = m.M
	Fn93(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn1353(m, b+64, l1, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(z) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	v = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
f:
	m.G0 = b + 2128
	return
a:
	return
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w int64
	var x float64
	g = m.G0
	b = g - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+48)) < 131073 {
		goto b
	}
	Fn1437(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681143817221439488
	Fn3743(m, l1)
	a = m.M
	Fn93(m, b+32, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn113(m, b+32, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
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
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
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
a:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto f
}
func Fn132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y int64
	var z float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681170205500506112
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l1)
	Fn3743(m, l1)
	a = m.M
	Fn93(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn103(m, b+64, l1, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(z) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	v = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
f:
	m.G0 = b + 2128
	return
a:
	return
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A int64
	var B float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn1437(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681147665512136704
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l1)
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+64, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn106(m, b+80, l1, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(B) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2144
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A int64
	var B float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681161959163297792
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+64, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn97(m, b+64, l1, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(B) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2128
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A int64
	var B float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn1437(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681183949395853312
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+64, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn105(m, b+80, l1, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(B) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2144
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y int64
	var z float64
	g = m.G0
	b = g - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+64)) < 131073 {
		goto b
	}
	Fn1437(m, b+64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681197143535386624
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn102(m, b+48, l1, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(z) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	v = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
f:
	m.G0 = b + 2112
	return
a:
	return
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w int64
	var x float64
	g = m.G0
	b = g - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+48)) < 131073 {
		goto b
	}
	Fn1437(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681143817221439488
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+32, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn113(m, b+32, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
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
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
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
a:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto f
}
func Fn141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y int64
	var z float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681170205500506112
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l1)
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn103(m, b+64, l1, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(z) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	v = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
f:
	m.G0 = b + 2128
	return
a:
	return
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A int64
	var B float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn1437(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681147665512136704
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+64, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn107(m, b+80, l1, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(B) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2144
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w int64
	var x float64
	g = m.G0
	b = g - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+48)) < 131073 {
		goto b
	}
	Fn1437(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681200991826083840
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+32, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn111(m, b+32, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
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
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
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
a:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto f
}
func Fn151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y int64
	var z float64
	g = m.G0
	b = g - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+64)) < 131073 {
		goto b
	}
	Fn1437(m, b+64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681170205500506112
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn104(m, b+48, l1, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(z) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	v = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
f:
	m.G0 = b + 2112
	return
a:
	return
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A int64
	var B float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn1437(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681147665512136704
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+64, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn107(m, b+80, l1, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(B) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2144
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A int64
	var B float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681160309895856128
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+64, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn110(m, b+64, l1, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(B) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2128
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w int64
	var x float64
	g = m.G0
	b = g - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+48)) < 131073 {
		goto b
	}
	Fn1437(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681200991826083840
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+32, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn112(m, b+32, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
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
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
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
a:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto f
}
func Fn157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y int64
	var z float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681146016244695040
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l1)
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn101(m, b+64, l1, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(z) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	v = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
f:
	m.G0 = b + 2128
	return
a:
	return
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A int64
	var B float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn1437(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681194394756317184
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+64, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn99(m, b+80, l1, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(B) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2144
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y int64
	var z float64
	g = m.G0
	b = g - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+64)) < 131073 {
		goto b
	}
	Fn1437(m, b+64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681170205500506112
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn104(m, b+48, l1, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(z) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	v = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
f:
	m.G0 = b + 2112
	return
a:
	return
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w int64
	var x float64
	g = m.G0
	b = g - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+48)) < 131073 {
		goto b
	}
	Fn1437(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681143817221439488
	Fn3743(m, l1)
	a = m.M
	Fn93(m, b+32, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn113(m, b+32, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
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
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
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
a:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto f
}
func Fn237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j int32
	var k, l, n, o, p, q, r, s int64
	var c, d float64
	e = m.G0
	b = e - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(f-(b+48)) < 131073 {
		goto a
	}
	Fn1437(m, b+48)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn3826(m, l0, b+32, 88696, 1573496)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	i = Fn3806(m, b+16, 88712, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_convert_i32_s(i)
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	d = float64(0)
	if base.F64_gt(c, d)|base.F64_lt(c, d) != 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	j = Fn3806(m, b, 88728, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(j)
c:
	m.G0 = b + 2096
	return
b:
	return
}
func Fn315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n int32
	var o, p float64
	var d, e, q, r, s, t, u, v, f int64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+96)) < 131073 {
		goto a
	}
	Fn1437(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = j + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	p = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = p
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn288(m, b+48, k, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
d:
	m.G0 = b + 2144
	return
b:
	return
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto d
}
func Fn329(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, c, l int32
	var d, e, f, n, o, p, g int64
	var q float64
	h = m.G0
	b = h - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+96)) < 131073 {
		goto a
	}
	Fn1437(m, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	e = 2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = q
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1312)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn2476(m, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2144
		return
	}
b:
	return
}
func Fn330(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, c, n, d, o, e, p, f, q int32
	var g, r, h, s, t, u, v, w int64
	var x, y float64
	i = m.G0
	b = i - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g == 0 {
		goto d
	}
	if g != 7 {
		goto c
	}
	x = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(x) != 0 {
		goto c
	}
d:
	Fn3714(m, 42, 87936)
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
	c = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	d = n + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1488)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	y = *(*float64)(unsafe.Add(a, uint32(d)+1480))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = y
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	e = Fn3694(m, c, 6)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 294
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(e)
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn2496(m, l0, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = b + 2128
	return
}
func Fn395(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o int32
	var d, e, p, f, g, q, r, s int64
	var t, h, u float64
	i = m.G0
	b = i - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = t
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	p = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	Fn3826(m, b+48, b+16, 91560, 1590776)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+48))
	f = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if base.I32_wrap_i64(f) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
e:
	m.G0 = b + 2128
	return
a:
	return
d:
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	u = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	Fn3826(m, b+32, b, 175192, 1590848)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto e
}
func Fn401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o, d, e, f int32
	var p, q float64
	var g, r, s, t, u, v, w, x, y, z, A, B int64
	h = m.G0
	b = h - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+96)) < 131073 {
		goto a
	}
	Fn1437(m, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn398(m, b+64, l, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2144
	return
b:
	return
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto f
}
func Fn403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o, d, e, f int32
	var p, q float64
	var g, r, s, t, u, v, w, x, y, z, A, B int64
	h = m.G0
	b = h - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+96)) < 131073 {
		goto a
	}
	Fn1437(m, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn398(m, b+64, l, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2144
	return
b:
	return
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto f
}
func Fn448(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, c, n, d, o, e, p, f, q int32
	var g, r, h, s, t, u, v, w int64
	var x, y float64
	i = m.G0
	b = i - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g == 0 {
		goto d
	}
	if g != 7 {
		goto c
	}
	x = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(x) != 0 {
		goto c
	}
d:
	Fn3714(m, 42, 87936)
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
	c = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	d = n + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1840)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	y = *(*float64)(unsafe.Add(a, uint32(d)+1832))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = y
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	e = Fn3694(m, c, 6)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 335
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(e)
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn2496(m, l0, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = b + 2128
	return
}
func Fn536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, b, j, k, l, n, o, c, d, e int32
	var p, q, r, f, s, t, u, g, h, v, w, x, y int64
	var z float64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+112)) < 131073 {
		goto b
	}
	Fn1437(m, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn512(m, b+96, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = r
	f = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l4))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn522(m, b+96, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	g = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(z) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2160
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
}
func Fn615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j int32
	var k, l, n, o, p, q, c int64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto b
	}
	Fn1437(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g == 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn1569(m, b+32, b+16, 149840, b, 1276280, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
e:
	m.G0 = b + 2096
	return
a:
	return
c:
	Fn3714(m, 42, 85048)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto e
}
func Fn624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, d, n, f, o, p int32
	var q, r float64
	var c, g, h, s, t, u, v, i int64
	j = m.G0
	b = j - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+112)) < 131073 {
		goto a
	}
	Fn1437(m, b+112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + n
	q = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = r
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn2474(m, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto d
}
func Fn641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o int32
	var d, e, f, p, q, r, s, g int64
	var t float64
	h = m.G0
	b = h - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = k + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	t = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = t
	if d == 0 {
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn1569(m, b+48, b+16, 91560, b, 1390184, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
e:
	m.G0 = b + 2128
	return
a:
	return
c:
	Fn3714(m, 42, 85048)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto e
}
func Fn642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, d, e, f int32
	var c, l, n, o, p, q, r, s, t, u, v int64
	var w float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+96)) < 131073 {
		goto a
	}
	Fn1437(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	Fn2485(m, b+80, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(w) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	s = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
f:
	m.G0 = b + 2144
	return
b:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, g, n, o, d, e, f int32
	var p, q float64
	var c, h, r, s, t, u, v, w, x, y, z, A, B int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+128)) < 131073 {
		goto a
	}
	Fn1437(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	g = l + l1
	p = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	h = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn2474(m, b+96, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2176
	return
b:
	return
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto f
}
func Fn670(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var c, i, j int64
	d = m.G0
	a = d - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+160)) < 131073 {
		goto b
	}
	Fn1437(m, a+160)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn1519(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	Fn3712(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, f, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t, c int64
	d = m.G0
	b = d - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+96)) < 131073 {
		goto b
	}
	Fn1437(m, b+96)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	Fn3826(m, b+80, b+48, 148184, 1228472)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn2474(m, b+64, b+32, b+16, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
d:
	m.G0 = b + 2144
	return
a:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto d
}
func Fn684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var c, d, k, l, n, o, e int64
	f = m.G0
	b = f - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+64)) < 131073 {
		goto a
	}
	Fn1437(m, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	c = 2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	d = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn683(m, b+32, l1, b+16, b)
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
func Fn693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, A, B, i, j, h, d, C, D, E, F, c, G int32
	var e, k, l, H, n, I, o, p, J, f, K, L, q, N, r, O int32
	var s, t, u, v, g, P, w int64
	var Q, R float64
	x = m.G0
	b = x - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+80)) < 131073 {
		goto a
	}
	Fn1437(m, b+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[14]))))
	h = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	if uint32(C) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15]))) = d + j
	D = *(*int32)(unsafe.Add(a, _consts[17]))
	E = 37
	*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(d)>>4)))) = uint8(E)
	c = d
d:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(G+c))) = A
	e = c + 32
	k = 0
e:
	l = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	n = H + e
	*(*uint8)(unsafe.Add(a, uint32(n+-16))) = uint8(l)
	s = 0
	*(*int64)(unsafe.Add(a, uint32(n+-24))) = s
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	o = I + e
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(o+-8))) = s
	p = k + 2
	if 2 != p {
		e = e + 32
		k = p
		goto e
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(J+c)+4)) = 2
	f = B + c
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = Q
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn3743(m, c)
	a = m.M
f:
	R = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = R
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto g
	}
	Fn3743(m, c)
	a = m.M
g:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	q = Fn3694(m, K, 6)
	a = m.M
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	r = q + N
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 8
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(q)
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	P = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Fn2485(m, b+32, b+16, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		w = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
		*(*int64)(unsafe.Add(a, uint32(l0))) = w
		m.G0 = b + 2128
		return
	}
b:
	return
c:
	F = Fn3716(m, j, 37)
	a = m.M
	c = F
	goto d
}
func Fn709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j int32
	var k, l, n, o, p, q, c int64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto b
	}
	Fn1437(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g == 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn1569(m, b+32, b+16, 149840, b, 1283840, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
e:
	m.G0 = b + 2096
	return
a:
	return
c:
	Fn3714(m, 42, 85048)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto e
}
func Fn715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, o, d, c, p, q, e, r, f, s, t, u int32
	var g float64
	var h, v, w, x, y, z, i int64
	j = m.G0
	b = j - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	d = o + l1
	g = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = g
	c = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(c)
	if c == n {
		goto c
	}
	if c != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(g) == 0 {
		goto c
	}
d:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	e = Fn3694(m, p, 6)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1142
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(e)
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn2501(m, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2128
	return
a:
	return
c:
	Fn3714(m, 42, 87936)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto f
}
func Fn732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o int32
	var p float64
	var c, e, q, r, s, t, u, f int64
	g = m.G0
	b = g - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+128)) < 131073 {
		goto b
	}
	Fn1437(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = j + l1
	p = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn2485(m, b+96, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	Fn3714(m, 42, 85048)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn1569(m, b+64, b+16, 83944, b, 1469888, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2176
	return
}
func Fn753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, k, l, c, d, e, n int32
	var o, p, q, r, s, t, u, v, w, x, y, z, A, B, f int64
	var C float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
b:
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	j = Fn3806(m, b+48, 153592, 5)
	a = m.M
	if j == 0 {
		goto e
	}
	q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn750(m, b+64, l1, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto f
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	C = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(C) != 0) != 0 {
		e = c
		goto g
	}
d:
	e = b
g:
	w = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
a:
	m.G0 = b + 2128
	return
c:
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto h
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto a
f:
	y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto a
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto a
}
func Fn764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o, d, e, f int32
	var p, q float64
	var g, r, s, t, u, v, w, x, y, z, A, B int64
	h = m.G0
	b = h - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+96)) < 131073 {
		goto a
	}
	Fn1437(m, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Fn761(m, b+64, l, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2144
	return
b:
	return
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto f
}
func Fn788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j int32
	var k, l, n, o, p, q, c int64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto b
	}
	Fn1437(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g == 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn1569(m, b+32, b+16, 100320, b, 1413224, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
e:
	m.G0 = b + 2096
	return
a:
	return
c:
	Fn3714(m, 42, 85048)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto e
}
func Fn815(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, u, v, g, h, f, d, w, x, y, z, c, A int32
	var i, B, j, C, k, D, E, l, F, n, G int32
	var H float64
	var o, p, e, I, q int64
	r = m.G0
	b = r - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+80)) < 131073 {
		goto a
	}
	Fn1437(m, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	g = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[14]))))
	f = g * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	if uint32(w) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))) = d + h
	x = *(*int32)(unsafe.Add(a, _consts[17]))
	y = 37
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(d)>>4)))) = uint8(y)
	c = d
d:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(A+c))) = u
	i = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	j = B + c + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(i)
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(C+c)+4)) = 1
	k = v + c
	H = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = H
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto e
	}
	Fn3743(m, c)
	a = m.M
e:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	l = Fn3694(m, D, 6)
	a = m.M
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	n = l + F
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n))) = E + 145
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l)
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	I = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	Fn2485(m, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
		*(*int64)(unsafe.Add(a, uint32(l0))) = q
		m.G0 = b + 2128
		return
	}
b:
	return
c:
	z = Fn3716(m, h, 37)
	a = m.M
	c = z
	goto d
}
func Fn832(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, h, i, j, f, d, w, x, y, z, c, A, k int32
	var B, l, C, g, D, n, E, F, o, G, p, H int32
	var I, J float64
	var q, K, r, e, L, N, O, s int64
	t = m.G0
	b = t - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+112)) < 131073 {
		goto a
	}
	Fn1437(m, b+112)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[14]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	if uint32(w) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))) = d + j
	x = *(*int32)(unsafe.Add(a, _consts[17]))
	y = 37
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(d)>>4)))) = uint8(y)
	c = d
d:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(A+c))) = l1
	k = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	l = B + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(C+c)+4)) = 1
	g = h + c
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = I
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto e
	}
	Fn3743(m, c)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	n = h + D
	K = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	J = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = J
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	o = Fn3694(m, E, 6)
	a = m.M
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	p = o + G
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1025
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(o)
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	L = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	Fn2474(m, b+48, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		s = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
		*(*int64)(unsafe.Add(a, uint32(l0))) = s
		m.G0 = b + 2160
		return
	}
b:
	return
c:
	z = Fn3716(m, j, 37)
	a = m.M
	c = z
	goto d
}
func Fn859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o int32
	var p float64
	var c, e, q, r, s, t, u, f int64
	g = m.G0
	b = g - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+128)) < 131073 {
		goto b
	}
	Fn1437(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = j + l1
	p = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn2485(m, b+96, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	Fn3714(m, 42, 85048)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn1569(m, b+64, b+16, 83944, b, 1129256, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2176
	return
}
func Fn861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, g, h, f, d, v, w, x, y, c, z, i int32
	var A, j, B, k, C, D, l, E, n, F int32
	var G float64
	var o, p, e, H, q int64
	r = m.G0
	b = r - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+80)) < 131073 {
		goto a
	}
	Fn1437(m, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	g = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[14]))))
	f = g * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	if uint32(v) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))) = d + h
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	x = 37
	*(*uint8)(unsafe.Add(a, uint32(w+int32(uint32(d)>>4)))) = uint8(x)
	c = d
d:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(z+c))) = l1
	i = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	j = A + c + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(i)
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(B+c)+4)) = 1
	k = u + c
	G = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = G
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto e
	}
	Fn3743(m, c)
	a = m.M
e:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	l = Fn3694(m, C, 6)
	a = m.M
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	n = l + E
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 172
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l)
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	H = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	Fn2485(m, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
		*(*int64)(unsafe.Add(a, uint32(l0))) = q
		m.G0 = b + 2128
		return
	}
b:
	return
c:
	y = Fn3716(m, h, 37)
	a = m.M
	c = y
	goto d
}
func Fn864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l int32
	var c, e, n, o, p, q, r, f int64
	var s float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+96)) < 131073 {
		goto a
	}
	Fn1437(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = j + l1
	s = *(*float64)(unsafe.Add(a, uint32(d)+1320))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = s
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1328)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn2476(m, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
d:
	m.G0 = b + 2144
	return
b:
	return
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto d
}
func Fn876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, d, e, f int32
	var c, l, n, o, p, q, r, s, t, u, v int64
	var w float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+96)) < 131073 {
		goto a
	}
	Fn1437(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	Fn2485(m, b+80, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(w) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	s = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
f:
	m.G0 = b + 2144
	return
b:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, g, n, o, d, e, f int32
	var p, q float64
	var c, h, r, s, t, u, v, w, x, y, z, A, B int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+128)) < 131073 {
		goto a
	}
	Fn1437(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	g = l + l1
	p = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	h = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn2474(m, b+96, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2176
	return
b:
	return
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto f
}
func Fn885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A int64
	h = m.G0
	b = h - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+96)) < 131073 {
		goto a
	}
	Fn1437(m, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn2481(m, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2144
	return
b:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A int64
	var B float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn1437(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681146016244695040
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+64, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn1354(m, b+80, l1, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(B) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2144
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, p, c, d, e int32
	var q, r, s, t, u, v, w, x, y, z int64
	var A float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681197143535386624
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l1)
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn900(m, b+64, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn3826(m, b+48, b+32, 148144, 1411352)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(A) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	w = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
f:
	m.G0 = b + 2128
	return
a:
	return
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto f
}
func Fn925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, p, c, d, e int32
	var q, r, s, t, u, v, w, x, y, z int64
	var A float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681171854767947776
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l1)
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn900(m, b+64, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn3826(m, b+48, b+32, 148144, 1412792)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(A) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	w = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
f:
	m.G0 = b + 2128
	return
a:
	return
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto f
}
func Fn926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, p, c, d, e int32
	var q, r, s, t, u, v, w, x, y, z int64
	var A float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681143817221439488
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l1)
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn900(m, b+64, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn3826(m, b+48, b+32, 148144, 1413440)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(A) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	w = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
f:
	m.G0 = b + 2128
	return
a:
	return
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto f
}
func Fn929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, p, c, d, e int32
	var q, r, s, t, u, v, w, x, y, z int64
	var A float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681197143535386624
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l1)
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn900(m, b+64, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn3826(m, b+48, b+32, 148144, 1415672)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(A) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	w = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
f:
	m.G0 = b + 2128
	return
a:
	return
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto f
}
func Fn933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, p, c, d, e int32
	var q, r, s, t, u, v, w, x, y, z int64
	var A float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681171854767947776
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l1)
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn900(m, b+64, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn3826(m, b+48, b+32, 148144, 1416104)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(A) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	w = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
f:
	m.G0 = b + 2128
	return
a:
	return
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto f
}
func Fn934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, p, c, d, e int32
	var q, r, s, t, u, v, w, x, y, z int64
	var A float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681143817221439488
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l1)
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn900(m, b+64, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn3826(m, b+48, b+32, 148144, 1416680)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(A) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	w = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
f:
	m.G0 = b + 2128
	return
a:
	return
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto f
}
func Fn935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, p, c, d, e int32
	var q, r, s, t, u, v, w, x, y, z int64
	var A float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681143817221439488
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l1)
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn900(m, b+64, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn3826(m, b+48, b+32, 148144, 1418480)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(A) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	w = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
f:
	m.G0 = b + 2128
	return
a:
	return
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto f
}
func Fn936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, p, c, d, e int32
	var q, r, s, t, u, v, w, x, y, z int64
	var A float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681143817221439488
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l1)
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn900(m, b+64, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn3826(m, b+48, b+32, 148144, 1419344)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(A) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	w = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
f:
	m.G0 = b + 2128
	return
a:
	return
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto f
}
func Fn943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var c, d, k, l, n, o, e int64
	f = m.G0
	b = f - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+64)) < 131073 {
		goto a
	}
	Fn1437(m, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	d = 4680567123372670976
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn940(m, b+32, l1, b+16, b)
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
func Fn944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var c, d, k, l, n, o, e int64
	f = m.G0
	b = f - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+64)) < 131073 {
		goto a
	}
	Fn1437(m, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	d = 4680568222884298752
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn940(m, b+32, l1, b+16, b)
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
func Fn945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var c, d, k, l, n, o, e int64
	f = m.G0
	b = f - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+64)) < 131073 {
		goto a
	}
	Fn1437(m, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	d = 4680569322395926528
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn940(m, b+32, l1, b+16, b)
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
func Fn946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, d, e, f int32
	var c, l, n, o, p, q, r, s, t, u, v int64
	var w float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+96)) < 131073 {
		goto a
	}
	Fn1437(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	Fn2485(m, b+80, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(w) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	s = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
f:
	m.G0 = b + 2144
	return
b:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, g, h, f, d, v, w, x, y, c, z, i int32
	var A, j, B, k, C, D, l, E, n, F int32
	var G float64
	var o, p, e, H, q int64
	r = m.G0
	b = r - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+80)) < 131073 {
		goto a
	}
	Fn1437(m, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	g = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[14]))))
	f = g * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	if uint32(v) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))) = d + h
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	x = 37
	*(*uint8)(unsafe.Add(a, uint32(w+int32(uint32(d)>>4)))) = uint8(x)
	c = d
d:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(z+c))) = l1
	i = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	j = A + c + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(i)
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(B+c)+4)) = 1
	k = u + c
	G = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = G
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto e
	}
	Fn3743(m, c)
	a = m.M
e:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	l = Fn3694(m, C, 6)
	a = m.M
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	n = l + E
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 121
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l)
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	H = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	Fn2485(m, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
		*(*int64)(unsafe.Add(a, uint32(l0))) = q
		m.G0 = b + 2128
		return
	}
b:
	return
c:
	y = Fn3716(m, h, 37)
	a = m.M
	c = y
	goto d
}
func Fn950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, k, d, e, f int32
	var c, l, n, o, p, q, r, s, t, u, v, w, x int64
	var y float64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn1437(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	Fn2474(m, b+96, b+64, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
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
		goto e
	}
c:
	f = b
e:
	u = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
f:
	m.G0 = b + 2160
	return
b:
	return
d:
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto f
}
func Fn975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, g, n, o, d, e, f int32
	var p, q float64
	var c, h, r, s, t, u, v, w, x, y, z, A, B int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+128)) < 131073 {
		goto a
	}
	Fn1437(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	g = l + l1
	p = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	h = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn2474(m, b+96, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2176
	return
b:
	return
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto f
}
func Fn1010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o int32
	var p float64
	var c, e, q, r, s, t, u, f int64
	g = m.G0
	b = g - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+128)) < 131073 {
		goto b
	}
	Fn1437(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = j + l1
	p = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn2485(m, b+96, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	Fn3714(m, 42, 85048)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn1569(m, b+64, b+16, 83944, b, 1117952, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2176
	return
}
func Fn1013(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var c, i, j int64
	d = m.G0
	a = d - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+160)) < 131073 {
		goto b
	}
	Fn1437(m, a+160)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn1519(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	Fn3712(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn1030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, g, n, o, d, e, f int32
	var p, q float64
	var c, h, r, s, t, u, v, w, x, y, z, A, B int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+128)) < 131073 {
		goto a
	}
	Fn1437(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	g = l + l1
	p = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	h = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn2474(m, b+96, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2176
	return
b:
	return
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto f
}
func Fn1041(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var c, i, j int64
	d = m.G0
	a = d - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+160)) < 131073 {
		goto b
	}
	Fn1437(m, a+160)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn1519(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	Fn3712(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn1048(m *base.Module, l0 int32) {
	a := m.M
	var q, b, r, s, t, g, i, j, h, e, u, v, w, x, c, y int32
	var k, f, l, n, d, z, o, A, B int32
	var C float64
	var p, D, E, F int64
	q = m.G0
	b = q - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+64)) < 131073 {
		goto a
	}
	Fn1437(m, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	t = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[14]))))
	h = i * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	if uint32(u) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15]))) = e + j
	v = *(*int32)(unsafe.Add(a, _consts[17]))
	w = 72
	*(*uint8)(unsafe.Add(a, uint32(v+int32(uint32(e)>>4)))) = uint8(w)
	c = e
d:
	y = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	l = c + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	base.MemoryFill(m, k+l, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(g+c))) = 0
	n = 2
	Fn1521(m, l0, n)
	a = m.M
	C = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = g + base.I32_trunc_sat_f64_u(C)
	z = 18434
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(z)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(c)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	if o != 0 {
		goto e
	}
	A = Fn3794(m, 182672)
	a = m.M
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(A)
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn2030(m, b+32, b+16, 1070432, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
f:
	m.G0 = b + 2112
	return
b:
	return
c:
	x = Fn3716(m, j, 72)
	a = m.M
	c = x
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto f
}
func Fn1083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var c, d, n, o, p, q, e int64
	f = m.G0
	b = f - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+64)) < 131073 {
		goto b
	}
	Fn1437(m, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i == 0 {
		goto c
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	d = 7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn1569(m, b+48, b+16, 99264, b, 1133000, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
e:
	m.G0 = b + 2112
	return
a:
	return
c:
	Fn3714(m, 42, 85048)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto e
}
func Fn1118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A int64
	var B float64
	f = m.G0
	b = f - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+128)) < 131073 {
		goto b
	}
	Fn1437(m, b+128)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn1112(m, b+112, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	Fn3826(m, b+96, b+64, 93240, 1114280)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn2485(m, b+80, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(B) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2176
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn1119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j, k, c, d, e int32
	var l, n, o, p, q, r, s, t, u, v, w, x int64
	var y float64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+96)) < 131073 {
		goto b
	}
	Fn1437(m, b+96)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn1112(m, b+80, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	Fn2499(m, b+64, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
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
	u = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
f:
	m.G0 = b + 2144
	return
a:
	return
d:
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto f
}
func Fn1127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A int64
	var B float64
	f = m.G0
	b = f - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+128)) < 131073 {
		goto b
	}
	Fn1437(m, b+128)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn1112(m, b+112, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	Fn3826(m, b+96, b+64, 93648, 1115864)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn2485(m, b+80, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(B) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2176
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn1137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A int64
	var B float64
	f = m.G0
	b = f - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+128)) < 131073 {
		goto b
	}
	Fn1437(m, b+128)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn1112(m, b+112, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	Fn3826(m, b+96, b+64, 94072, 1117592)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn2485(m, b+80, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(B) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2176
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn1140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n int32
	var o, p float64
	var d, e, f, q, r, s, t, g int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn1437(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	p = *(*float64)(unsafe.Add(a, uint32(c)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn2474(m, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto d
}
func Fn1144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, c, d, e int32
	var l, n, f, o, p, q, r, s, t, u, v, w, x, g int64
	var y float64
	h = m.G0
	b = h - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+48)) < 131073 {
		goto b
	}
	Fn1437(m, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
b:
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	k = Fn3806(m, b+32, 153544, 6)
	a = m.M
	f = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if k == 0 {
		goto e
	}
	if f == 0 {
		goto f
	}
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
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
		goto g
	}
c:
	e = b
g:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
a:
	m.G0 = b + 2096
	return
d:
	return
e:
	if f == 0 {
		goto h
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto a
f:
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto a
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto a
}
func Fn1149(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, j int32
	var c, d, e, k, l int64
	f = m.G0
	a = f - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+160)) < 131073 {
		goto b
	}
	Fn1437(m, a+160)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	d = 4680733699384279040
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn1519(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = l
	Fn3712(m, a)
	b = m.M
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
func Fn1167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o int32
	var p float64
	var c, e, q, r, s, t, u, f int64
	g = m.G0
	b = g - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+128)) < 131073 {
		goto b
	}
	Fn1437(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = j + l1
	p = *(*float64)(unsafe.Add(a, uint32(d)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn2485(m, b+96, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	Fn3714(m, 42, 85048)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn1569(m, b+64, b+16, 83944, b, 1464272, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2176
	return
}
func Fn1168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, g, h, f, d, v, w, x, y, c, z, i int32
	var A, j, B, k, C, D, l, E, n, F int32
	var G float64
	var o, p, e, H, q int64
	r = m.G0
	b = r - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+80)) < 131073 {
		goto a
	}
	Fn1437(m, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	g = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[14]))))
	f = g * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	if uint32(v) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))) = d + h
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	x = 37
	*(*uint8)(unsafe.Add(a, uint32(w+int32(uint32(d)>>4)))) = uint8(x)
	c = d
d:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(z+c))) = l1
	i = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	j = A + c + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(i)
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(B+c)+4)) = 1
	k = u + c
	G = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = G
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto e
	}
	Fn3743(m, c)
	a = m.M
e:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	l = Fn3694(m, C, 6)
	a = m.M
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	n = l + E
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1369
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l)
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	H = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	Fn2485(m, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
		*(*int64)(unsafe.Add(a, uint32(l0))) = q
		m.G0 = b + 2128
		return
	}
b:
	return
c:
	y = Fn3716(m, h, 37)
	a = m.M
	c = y
	goto d
}
func Fn1173(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, d, c, q, e, r, f, s, g, t int32
	var h float64
	var i, u, v, w, j int64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	d = p + l1
	h = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = h
	c = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(c)
	if c == o {
		goto d
	}
	if c != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		goto c
	}
d:
	Fn3714(m, 42, 87936)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	e = 0
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	f = Fn3694(m, e, 6)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	g = f + s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 819
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(f)
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn2501(m, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2128
	return
}
func Fn1183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l int32
	var n, o float64
	var d, p, q, r, s, t, u, e int64
	f = m.G0
	b = f - 2096
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+32)) < 131073 {
		goto a
	}
	Fn1437(m, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	c = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = n
	if d != 1 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
d:
	o = *(*float64)(unsafe.Add(a, uint32(b)+16))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(o, float64(1))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
f:
	m.G0 = b + 2096
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn1524(m, b+16, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto d
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto f
}
func Fn1184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, v, i, j, e, d, w, x, y, z, c, A int32
	var k, B, l, C, n, D, E, o, F, p, G, f, g, h int32
	var H, I float64
	var q, J, K, L, N, O, P, Q, R int64
	r = m.G0
	b = r - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+48)) < 131073 {
		goto a
	}
	Fn1437(m, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
a:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[14]))))
	e = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	if uint32(w) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))) = d + j
	x = *(*int32)(unsafe.Add(a, _consts[17]))
	y = 37
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(d)>>4)))) = uint8(y)
	c = d
e:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(A+c))) = u
	k = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	l = B + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(C+c)+4)) = 1
	n = v + c
	H = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = H
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn3743(m, c)
	a = m.M
f:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	o = Fn3694(m, D, 6)
	a = m.M
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	p = o + F
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 85
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(o)
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G == 0 {
		goto g
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(I) != 0) != 0 {
		h = f
		goto h
	}
b:
	h = b
h:
	O = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
i:
	m.G0 = b + 2096
	return
c:
	return
d:
	z = Fn3716(m, j, 37)
	a = m.M
	c = z
	goto e
g:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto i
}
func Fn1201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n int32
	var o, p float64
	var d, e, q, r, s, t, u, v, f int64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+96)) < 131073 {
		goto a
	}
	Fn1437(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = j + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn1199(m, b+48, k, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
d:
	m.G0 = b + 2144
	return
b:
	return
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto d
}
func Fn1208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, d, o, e, p, f, q, g, r, s int32
	var t, h, c, u, v, w, x, y, i int64
	var z float64
	j = m.G0
	b = j - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+112)) < 131073 {
		goto a
	}
	Fn1437(m, b+112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	e = d + o
	t = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	z = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = z
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	f = Fn3694(m, n, 6)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	g = f + q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1026
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(f)
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn2474(m, b+48, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto d
}
func Fn1211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, g, n, o, d, e, f int32
	var p, q float64
	var c, h, r, s, t, u, v, w, x, y, z, A, B int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+128)) < 131073 {
		goto a
	}
	Fn1437(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	g = l + l1
	p = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	h = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn2474(m, b+96, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2176
	return
b:
	return
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto f
}
func Fn1215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, d, e, f int32
	var c, l, n, o, p, q, r, s, t, u, v int64
	var w float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+96)) < 131073 {
		goto a
	}
	Fn1437(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	Fn2485(m, b+80, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(w) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	s = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
f:
	m.G0 = b + 2144
	return
b:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn1219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, c, k int32
	var l, n float64
	var d, e, o, p, f int64
	g = m.G0
	b = g - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-b) < 131073 {
		goto a
	}
	Fn1437(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = j + l1
	l = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l
	d = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d)
	if uint32(base.I32_wrap_i64(d)) < 3 {
		goto c
	}
	Fn3743(m, l1)
	a = m.M
c:
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = n
	e = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto d
	}
	Fn3743(m, l1)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto e
	}
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
f:
	m.G0 = b + 2048
	return
b:
	return
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto f
}
func Fn1223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o int32
	var p float64
	var d, q, e, f, r, s, t, u, v, w, g int64
	h = m.G0
	b = h - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+128)) < 131073 {
		goto b
	}
	Fn1437(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn3826(m, b+96, b+48, 87248, 1132496)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	Fn2474(m, b+64, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
d:
	m.G0 = b + 2176
	return
a:
	return
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto d
}
func Fn1224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o int32
	var p float64
	var c, e, q, r, s, t, u, f int64
	g = m.G0
	b = g - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+128)) < 131073 {
		goto b
	}
	Fn1437(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = j + l1
	p = *(*float64)(unsafe.Add(a, uint32(d)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn2485(m, b+96, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	Fn3714(m, 42, 85048)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn1569(m, b+64, b+16, 83944, b, 1134224, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2176
	return
}
func Fn1235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l int32
	var n float64
	var c, e, o, p, q, r, s, f int64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+96)) < 131073 {
		goto a
	}
	Fn1437(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn2474(m, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
d:
	m.G0 = b + 2144
	return
b:
	return
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto d
}
func Fn1245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, c, d, e int32
	var l, n, o, p, q, r, s, t, u, v int64
	var f, w float64
	g = m.G0
	b = g - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+64)) < 131073 {
		goto a
	}
	Fn1437(m, b+64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	j = Fn3806(m, b+32, 87736, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 2
	if j != 0 {
		goto d
	}
	f = float64(1)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto f
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(w) != 0) != 0 {
		e = c
		goto g
	}
b:
	e = b
g:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
h:
	m.G0 = b + 2112
	return
c:
	return
d:
	f = float64(0)
	goto e
f:
	u = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto h
}
func Fn1251(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, j int32
	var c, d, e, k, l int64
	f = m.G0
	a = f - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+160)) < 131073 {
		goto b
	}
	Fn1437(m, a+160)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	d = 4681215835233058816
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn1519(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = l
	Fn3712(m, a)
	b = m.M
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
func Fn1266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var c, d, n, o, p, q, e int64
	f = m.G0
	b = f - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+64)) < 131073 {
		goto b
	}
	Fn1437(m, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i == 0 {
		goto c
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn1569(m, b+48, b+16, 149840, b, 1283768, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
e:
	m.G0 = b + 2112
	return
a:
	return
c:
	Fn3714(m, 42, 85048)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto e
}
func Fn1273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, c, d, e int32
	var n, o float64
	var g, p, q, r, s, t, u, v, w int64
	h = m.G0
	b = h - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+32)) < 131073 {
		goto a
	}
	Fn1437(m, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	n = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = n
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto d
	}
	Fn3743(m, l1)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto e
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(o) != 0) != 0 {
		e = c
		goto f
	}
b:
	e = b
f:
	t = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
g:
	m.G0 = b + 2080
	return
c:
	return
e:
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto g
}
func Fn1283(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n int32
	var o, d, e float64
	var f, p, q, r, g, s, t, u, v int64
	h = m.G0
	b = h - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+64)) < 131073 {
		goto b
	}
	Fn1437(m, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+1992))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = o
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2000)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn2491(m, l0, b+32, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = float64(0)
	if base.F64_gt(d, e)|base.F64_lt(d, e) != 1 {
		goto a
	}
d:
	m.G0 = b + 2112
	return
c:
	return
a:
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto d
e:
	if g == 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	n = Fn3700(m, b)
	a = m.M
	if n != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn1296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e, a, f, g, h, i int32
	var c, d, j, k, l, n, o, p int64
	e = m.G0
	a = e - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(f-(a+128)) < 131073 {
		goto a
	}
	Fn1437(m, a+128)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	c = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	j = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	l = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = n
	Fn894(m, a+80, l1, a+64, a+48, a+32, a+16)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = o
	p = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = p
	Fn471(m, l0, l1, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 2176
		return
	}
b:
	return
}
func Fn1316(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, d, e, c, f, l, n int32
	var o, p, q float64
	var r, s, g, t, u, v int64
	h = m.G0
	b = h - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+64)) < 131073 {
		goto b
	}
	Fn1437(m, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn397(m, b+48, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+48))
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d = 2
	Fn1521(m, l0, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = p
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	if f != 0 {
		goto c
	}
	l = Fn3794(m, 217576)
	a = m.M
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(l)
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn2030(m, b+48, b+16, 1084328, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	m.G0 = b + 2112
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
}
func Fn1345(m *base.Module, l0 int32) {
	a := m.M
	var i, b, j, k, e, f, c, g, l, n int32
	var o float64
	var d, h, p, q, r int64
	i = m.G0
	b = i - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+64)) < 131073 {
		goto a
	}
	Fn1437(m, b+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	e = 4
	Fn1521(m, l0, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = f + base.I32_trunc_sat_f64_u(o)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 117901063
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	if g != 0 {
		goto c
	}
	l = Fn3794(m, 186760)
	a = m.M
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(l)
	p = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn2030(m, b+32, b+16, 1071008, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	m.G0 = b + 2112
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
}
func Fn1365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l, n int32
	var o float64
	var d, p, q, r, s, t, u, v, e int64
	f = m.G0
	b = f - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	c = i + l1
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 4681174603547017216
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+64, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = o
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	p = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn1355(m, b+48, l1, float64(4), b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn1366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w int64
	var x float64
	g = m.G0
	b = g - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+64)) < 131073 {
		goto b
	}
	Fn1437(m, b+64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681200991826083840
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(l1)
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+32, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn1359(m, b+48, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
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
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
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
	m.G0 = b + 2112
	return
a:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto f
}
func Fn1367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w int64
	var x float64
	g = m.G0
	b = g - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+48)) < 131073 {
		goto b
	}
	Fn1437(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681171854767947776
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+32, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn1360(m, b+32, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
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
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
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
a:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto f
}
func Fn1368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y int64
	var z float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = 4681194394756317184
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l1)
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn1353(m, b+64, l1, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(z) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	v = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
f:
	m.G0 = b + 2128
	return
a:
	return
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn1369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l, n int32
	var o float64
	var d, p, q, r, s, t, u, v, e int64
	f = m.G0
	b = f - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	c = i + l1
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 4681161959163297792
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+64, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = o
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	p = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn1349(m, b+48, l1, float64(2048), b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn1373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l, n int32
	var o float64
	var d, p, q, r, s, t, u, v, e int64
	f = m.G0
	b = f - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	c = i + l1
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 4681161959163297792
	Fn3743(m, l1)
	a = m.M
	Fn899(m, b+64, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = o
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	p = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn1349(m, b+48, l1, float64(2048), b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn1382(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, c, f, o int32
	var g, h, p, i float64
	var d, q, r, s, t, u, e int64
	j = m.G0
	b = j - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+48)) < 131073 {
		goto b
	}
	Fn1437(m, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	c = n + l1
	g = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(f) & 255
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d == 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if d != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		goto a
	}
d:
	if f&255 != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(g) == 0 {
		e = d
		i = h
		goto f
	}
e:
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn2500(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	p = *(*float64)(unsafe.Add(a, uint32(b)+32))
	e = u
	i = p
f:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = uint8(e)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = i
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto a
	}
	Fn3743(m, l1)
	a = m.M
a:
	m.G0 = b + 2096
	return
c:
	return
}
func Fn1419(m *base.Module, l0 float64) float64 {
	F := m.M
	var aI, G, aJ, H, r, aa, I, k, aK, J, s, ab, K, l, aL, L int32
	var t, ac, N, n int32
	var j, a, ad, ae, y, z, af, f, O, ag, o, ah, ai, aj, u, ak float64
	var P, al, Q, am, g, b, an, ao, A, B, ap, h, R, aq, p, ar float64
	var as, at, v, au, S, av, T, aw, c, d, ax, ay, C, D, az, i float64
	var U, aA, q, aB, aC, aD, w, aE, V, aF, W, aG, e, x, aH float64
	var E, X, Y, Z int64
	aI = m.G0
	G = aI - 16
	m.G0 = G
	j = base.F64_abs(l0)
	E = base.I64_reinterpret_f64(j)
	if uint64(E) < 4603122931675955200 {
		goto k
	}
	if uint64(E) <= 4626322721511309311 {
		goto l
	}
	x = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), j), float64(1))
d:
	m.G0 = G + 16
	if base.I64_reinterpret_f64(l0) < 0 {
		goto m
	}
	aH = x
n:
	return aH
k:
	if 4598272728187797503 < uint64(E) {
		goto o
	}
	if uint64(E) < 4503599627370496 {
		goto p
	}
	b = base.F64_mul(j, float64(-2))
	aK = m.G0
	J = aK - 16
	m.G0 = J
	if base.F64_eq(b, b) != 0 {
		goto q
	}
	c = math.Float64frombits(uint64(0x7ff8000000000000))
a:
	m.G0 = J + 16
	x = base.F64_div(base.F64_neg(c), base.F64_add(c, float64(2)))
	goto d
l:
	a = base.F64_add(j, j)
	aJ = m.G0
	H = aJ - 16
	m.G0 = H
	if base.F64_eq(a, a) != 0 {
		goto r
	}
	g = math.Float64frombits(uint64(0x7ff8000000000000))
b:
	m.G0 = H + 16
	x = base.F64_sub(float64(1), base.F64_div(float64(2), base.F64_add(g, float64(2))))
	goto d
r:
	ad = float64(-1)
	if base.F64_eq(a, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		g = ad
		goto b
	}
	X = base.I64_reinterpret_f64(a)
	r = base.I32_wrap_i64(int64(uint64(X)>>32)) & 2147483647
	if 1078159481 < uint32(r) {
		goto s
	}
	if uint32(r) <= 1071001154 {
		goto t
	}
	if 1072734898 <= uint32(r) {
		goto e
	}
	if X <= -1 {
		goto u
	}
	y = base.F64_add(a, float64(-0.6931471803691238))
	I = 1
	z = float64(1.9082149292705877e-10)
f:
	af = base.F64_sub(y, z)
	f = af
	k = I
	O = base.F64_sub(base.F64_sub(y, af), z)
v:
	ag = base.F64_mul(f, float64(0.5))
	o = base.F64_mul(f, ag)
	ah = base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	ai = base.F64_sub(float64(3), base.F64_mul(ag, ah))
	aj = base.F64_mul(o, base.F64_div(base.F64_sub(ah, ai), base.F64_sub(float64(6), base.F64_mul(f, ai))))
	if k != 0 {
		goto w
	}
	g = base.F64_sub(f, base.F64_sub(base.F64_mul(f, aj), o))
	goto b
x:
	if uint32(r) <= 1048575 {
		goto y
	}
	g = a
	goto b
u:
	y = base.F64_add(a, float64(0.6931471803691238))
	I = -1
	z = float64(-1.9082149292705877e-10)
	goto f
e:
	aa = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	ae = base.F64_convert_i32_s(aa)
	y = base.F64_add(a, base.F64_mul(ae, float64(-0.6931471803691238)))
	I = aa
	z = base.F64_mul(ae, float64(1.9082149292705877e-10))
	goto f
t:
	if uint32(r) < 1016070144 {
		goto x
	}
	f = a
	k = 0
	O = float64(0)
	goto v
s:
	if !(uint32(r) <= 2146435072) {
		g = a
		goto b
	}
	if X < 0 {
		g = ad
		goto b
	}
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto e
	}
	g = math.Float64frombits(uint64(0x7ff0000000000000))
	goto b
y:
	*(*float32)(unsafe.Add(F, uint32(H)+12)) = base.F32_demote_f64(a)
	g = a
	goto b
w:
	u = base.F64_sub(base.F64_sub(base.F64_mul(f, base.F64_sub(aj, O)), O), o)
	switch k + 1 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	}
	P = base.F64_reinterpret_i64(base.I64_extend_i32_u(k+1023) << 52)
	if 56 < uint32(k) {
		goto B
	}
	al = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-k) << 52)
	if 19 < uint32(k) {
		goto C
	}
	g = base.F64_mul(base.F64_add(base.F64_sub(float64(1), al), base.F64_sub(f, u)), P)
	goto b
D:
	g = base.F64_mul(base.F64_sub(u, base.F64_add(f, float64(0.5))), float64(-2))
	goto b
A:
	if base.F64_lt(f, float64(-0.25)) != 0 {
		goto D
	}
	ak = base.F64_sub(f, u)
	g = base.F64_add(base.F64_add(ak, ak), float64(1))
	goto b
z:
	g = base.F64_add(base.F64_mul(base.F64_sub(f, u), float64(0.5)), float64(-0.5))
	goto b
B:
	Q = base.F64_add(base.F64_sub(f, u), float64(1))
	if k == 1024 {
		goto E
	}
	am = base.F64_mul(Q, P)
F:
	g = base.F64_add(am, float64(-1))
	goto b
C:
	g = base.F64_mul(base.F64_add(base.F64_sub(f, base.F64_add(u, al)), float64(1)), P)
	goto b
E:
	am = base.F64_mul(base.F64_add(Q, Q), float64(8.98846567431158e+307))
	goto F
o:
	d = base.F64_add(j, j)
	aL = m.G0
	L = aL - 16
	m.G0 = L
	if base.F64_eq(d, d) != 0 {
		goto G
	}
	e = math.Float64frombits(uint64(0x7ff8000000000000))
c:
	m.G0 = L + 16
	x = base.F64_div(e, base.F64_add(e, float64(2)))
	goto d
p:
	*(*float32)(unsafe.Add(F, uint32(G)+12)) = base.F32_demote_f64(j)
	x = j
	goto d
q:
	an = float64(-1)
	if base.F64_eq(b, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		c = an
		goto a
	}
	Y = base.I64_reinterpret_f64(b)
	s = base.I32_wrap_i64(int64(uint64(Y)>>32)) & 2147483647
	if 1078159481 < uint32(s) {
		goto H
	}
	if uint32(s) <= 1071001154 {
		goto I
	}
	if 1072734898 <= uint32(s) {
		goto g
	}
	if Y <= -1 {
		goto J
	}
	A = base.F64_add(b, float64(-0.6931471803691238))
	K = 1
	B = float64(1.9082149292705877e-10)
h:
	ap = base.F64_sub(A, B)
	h = ap
	l = K
	R = base.F64_sub(base.F64_sub(A, ap), B)
K:
	aq = base.F64_mul(h, float64(0.5))
	p = base.F64_mul(h, aq)
	ar = base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	as = base.F64_sub(float64(3), base.F64_mul(aq, ar))
	at = base.F64_mul(p, base.F64_div(base.F64_sub(ar, as), base.F64_sub(float64(6), base.F64_mul(h, as))))
	if l != 0 {
		goto L
	}
	c = base.F64_sub(h, base.F64_sub(base.F64_mul(h, at), p))
	goto a
M:
	if uint32(s) <= 1048575 {
		goto N
	}
	c = b
	goto a
J:
	A = base.F64_add(b, float64(0.6931471803691238))
	K = -1
	B = float64(-1.9082149292705877e-10)
	goto h
g:
	ab = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), b)))
	ao = base.F64_convert_i32_s(ab)
	A = base.F64_add(b, base.F64_mul(ao, float64(-0.6931471803691238)))
	K = ab
	B = base.F64_mul(ao, float64(1.9082149292705877e-10))
	goto h
I:
	if uint32(s) < 1016070144 {
		goto M
	}
	h = b
	l = 0
	R = float64(0)
	goto K
H:
	if !(uint32(s) <= 2146435072) {
		c = b
		goto a
	}
	if Y < 0 {
		c = an
		goto a
	}
	if base.F64_gt(b, float64(709.782712893384)) == 0 {
		goto g
	}
	c = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a
N:
	*(*float32)(unsafe.Add(F, uint32(J)+12)) = base.F32_demote_f64(b)
	c = b
	goto a
L:
	v = base.F64_sub(base.F64_sub(base.F64_mul(h, base.F64_sub(at, R)), R), p)
	switch l + 1 {
	case 0:
		goto O
	default:
	case 2:
		goto P
	}
	S = base.F64_reinterpret_i64(base.I64_extend_i32_u(l+1023) << 52)
	if 56 < uint32(l) {
		goto Q
	}
	av = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-l) << 52)
	if 19 < uint32(l) {
		goto R
	}
	c = base.F64_mul(base.F64_add(base.F64_sub(float64(1), av), base.F64_sub(h, v)), S)
	goto a
S:
	c = base.F64_mul(base.F64_sub(v, base.F64_add(h, float64(0.5))), float64(-2))
	goto a
P:
	if base.F64_lt(h, float64(-0.25)) != 0 {
		goto S
	}
	au = base.F64_sub(h, v)
	c = base.F64_add(base.F64_add(au, au), float64(1))
	goto a
O:
	c = base.F64_add(base.F64_mul(base.F64_sub(h, v), float64(0.5)), float64(-0.5))
	goto a
Q:
	T = base.F64_add(base.F64_sub(h, v), float64(1))
	if l == 1024 {
		goto T
	}
	aw = base.F64_mul(T, S)
U:
	c = base.F64_add(aw, float64(-1))
	goto a
R:
	c = base.F64_mul(base.F64_add(base.F64_sub(h, base.F64_add(v, av)), float64(1)), S)
	goto a
T:
	aw = base.F64_mul(base.F64_add(T, T), float64(8.98846567431158e+307))
	goto U
G:
	ax = float64(-1)
	if base.F64_eq(d, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		e = ax
		goto c
	}
	Z = base.I64_reinterpret_f64(d)
	t = base.I32_wrap_i64(int64(uint64(Z)>>32)) & 2147483647
	if 1078159481 < uint32(t) {
		goto V
	}
	if uint32(t) <= 1071001154 {
		goto W
	}
	if 1072734898 <= uint32(t) {
		goto i
	}
	if Z <= -1 {
		goto X
	}
	C = base.F64_add(d, float64(-0.6931471803691238))
	N = 1
	D = float64(1.9082149292705877e-10)
j:
	az = base.F64_sub(C, D)
	i = az
	n = N
	U = base.F64_sub(base.F64_sub(C, az), D)
Y:
	aA = base.F64_mul(i, float64(0.5))
	q = base.F64_mul(i, aA)
	aB = base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aC = base.F64_sub(float64(3), base.F64_mul(aA, aB))
	aD = base.F64_mul(q, base.F64_div(base.F64_sub(aB, aC), base.F64_sub(float64(6), base.F64_mul(i, aC))))
	if n != 0 {
		goto Z
	}
	e = base.F64_sub(i, base.F64_sub(base.F64_mul(i, aD), q))
	goto c
aa:
	if uint32(t) <= 1048575 {
		goto ab
	}
	e = d
	goto c
X:
	C = base.F64_add(d, float64(0.6931471803691238))
	N = -1
	D = float64(-1.9082149292705877e-10)
	goto j
i:
	ac = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), d)))
	ay = base.F64_convert_i32_s(ac)
	C = base.F64_add(d, base.F64_mul(ay, float64(-0.6931471803691238)))
	N = ac
	D = base.F64_mul(ay, float64(1.9082149292705877e-10))
	goto j
W:
	if uint32(t) < 1016070144 {
		goto aa
	}
	i = d
	n = 0
	U = float64(0)
	goto Y
V:
	if !(uint32(t) <= 2146435072) {
		e = d
		goto c
	}
	if Z < 0 {
		e = ax
		goto c
	}
	if base.F64_gt(d, float64(709.782712893384)) == 0 {
		goto i
	}
	e = math.Float64frombits(uint64(0x7ff0000000000000))
	goto c
ab:
	*(*float32)(unsafe.Add(F, uint32(L)+12)) = base.F32_demote_f64(d)
	e = d
	goto c
Z:
	w = base.F64_sub(base.F64_sub(base.F64_mul(i, base.F64_sub(aD, U)), U), q)
	switch n + 1 {
	case 0:
		goto ac
	default:
	case 2:
		goto ad
	}
	V = base.F64_reinterpret_i64(base.I64_extend_i32_u(n+1023) << 52)
	if 56 < uint32(n) {
		goto ae
	}
	aF = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-n) << 52)
	if 19 < uint32(n) {
		goto af
	}
	e = base.F64_mul(base.F64_add(base.F64_sub(float64(1), aF), base.F64_sub(i, w)), V)
	goto c
ag:
	e = base.F64_mul(base.F64_sub(w, base.F64_add(i, float64(0.5))), float64(-2))
	goto c
ad:
	if base.F64_lt(i, float64(-0.25)) != 0 {
		goto ag
	}
	aE = base.F64_sub(i, w)
	e = base.F64_add(base.F64_add(aE, aE), float64(1))
	goto c
ac:
	e = base.F64_add(base.F64_mul(base.F64_sub(i, w), float64(0.5)), float64(-0.5))
	goto c
ae:
	W = base.F64_add(base.F64_sub(i, w), float64(1))
	if n == 1024 {
		goto ah
	}
	aG = base.F64_mul(W, V)
ai:
	e = base.F64_add(aG, float64(-1))
	goto c
af:
	e = base.F64_mul(base.F64_add(base.F64_sub(i, base.F64_add(w, aF)), float64(1)), V)
	goto c
ah:
	aG = base.F64_mul(base.F64_add(W, W), float64(8.98846567431158e+307))
	goto ai
m:
	aH = base.F64_neg(x)
	goto n
}
func Fn1425(m *base.Module, l0 float64) float64 {
	var e, f, g int64
	var d, h, i, j, n int32
	var c, b, a, k, l float64
	e = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(e)>>32)) & 2147483647
	if !(uint32(d) < 2146435072) {
		return base.F64_add(l0, l0)
	}
	if uint32(d) < 1048576 {
		goto a
	}
	g = e
	i = d
	j = 715094163
b:
	n = base.I32_div_u_s(i, int32(3))
	c = base.F64_reinterpret_i64(base.I64_extend_i32_u(n+j)<<32 | g&int64(-9223372036854775807-1))
	b = base.F64_mul(base.F64_mul(c, c), base.F64_div(c, l0))
	a = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(b, base.F64_mul(b, b)), base.F64_add(base.F64_mul(b, float64(0.14599619288661245)), float64(-0.758397934778766))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(1.6214297201053545)), float64(-1.8849797954337717))), float64(1.87595182427177))), c))&-1073741824 + 2147483648)
	k = base.F64_div(l0, base.F64_mul(a, a))
	l = base.F64_add(base.F64_mul(base.F64_div(base.F64_sub(k, a), base.F64_add(base.F64_add(a, a), k)), a), a)
c:
	return l
a:
	f = base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))
	h = base.I32_wrap_i64(int64(uint64(f)>>32)) & 2147483647
	if h == 0 {
		l = l0
		goto c
	}
	g = f
	i = h
	j = 696219795
	goto b
}
func Fn1429(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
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
func Fn1430(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, d, n, e, o, p, q, r, s, t, f, A, u, v, g, c int32
	var h, B, i, w, j, C, x, y, k, z, b, D int32
	l = l0 + 20
	if uint32(l) < uint32(l0+16) {
		goto b
	}
	d = l
c:
	n = 16
	if uint32(n) < uint32(d) {
		goto d
	}
	e = n
e:
	o = base.I32_clz(e + -1)
	if o != 0 {
		goto f
	}
	z = 0
g:
	b = z
a:
	if b != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(l0)<<5 | 4
		return b + 16
	}
	D = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = 48
	return D
f:
	p = 32 - o
	q = p&65535 + -3
	if uint32(q) < 13 {
		goto h
	}
	r = 32 - base.I32_clz(int32(uint32(e+65539)>>16)+-1)
	s = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(r)&65535) % 64))
	t = r & 65535 << 2
	f = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[39])))
	if f == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(s<<16+f+-4)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[39]))) = A
	b = f
	goto a
b:
	d = -1
	goto c
d:
	e = d
	goto e
h:
	g = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(p)&65535) % 64))
	c = q << 2
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if h == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(g+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = B
	b = h
	goto a
i:
	u = base.MemoryGrow(m, s)
	a = m.M
	if u == -1 {
		goto k
	}
	v = u << 16
l:
	b = v
	goto a
k:
	v = 0
	goto l
j:
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if i&65535 != 0 {
		goto m
	}
	w = 0
	j = *(*int32)(unsafe.Add(a, _consts[39]))
	if j == w {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, _consts[39])) = C
	k = j
o:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = k + g
	b = k
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = i + g
	b = i
	goto a
n:
	x = 1
	y = base.MemoryGrow(m, x)
	a = m.M
	if uint32(y+x) < 2 {
		z = w
		goto g
	}
	k = y << 16
	goto o
}
func Fn1437(m *base.Module, l0 int32) {
	a := m.M
	var y, z, b, A, j, B, C, D, E, k, F, l, n, f, d, G int32
	var H, I, g, J, K, e, L, o, N, h, p, q, O int32
	var P, Q, r, s, t, u, v, i, w, R int64
	var c, S, x float64
	_, _, _, _ = y, C, D, J
	y = 0
	z = m.G0
	b = z - 48
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = l0
	if uint32(l0) <= uint32(A) {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(l0) < uint32(j) {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = j
a:
	m.G0 = b + 48
	return
g:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[42])) = E + -8388608
	k = 45
	F = 1
	l = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<(uint(F)%32))+uint32(_consts[14]))))
	f = l * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	if uint32(G) <= uint32(d) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))) = d + n
	H = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(H+int32(uint32(d)>>4)))) = uint8(k)
	g = d
i:
	P = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	J = 0
	Q = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	e = b + 16
	r = *(*int64)(unsafe.Add(a, uint32(e)+8))
	s = r + -1
	if 3 < uint64(s) {
		goto b
	}
	switch base.I32_wrap_i64(s) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto j
	}
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	if 18444492273895866367 < uint64(t) {
		goto k
	}
	u = t
l:
	i = u
c:
	*(*int64)(unsafe.Add(a, uint32(g+K))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(g)
	w = 45
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	Fn3712(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(l0) < uint32(B) {
		goto g
	}
	C = m.Host.Unwind(m)
	a = m.M
	goto a
h:
	I = Fn3716(m, n, k)
	a = m.M
	g = I
	goto i
d:
	i = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto c
b:
	S = *(*float64)(unsafe.Add(a, uint32(e)))
	x = S
	goto d
j:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ge(c, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		x = c
		goto d
	}
n:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	q = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
o:
	i = base.I64_extend_i32_u(q) | -2212217395085312
	goto c
k:
	u = 9221120237041090560
	goto l
e:
	L = 0
	o = Fn3694(m, L, 4)
	a = m.M
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	h = o + N
	v = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(c, float64(0))
	if uint64(v) < 4294967296 {
		goto p
	}
	p = 2
q:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	q = o
	goto o
p:
	p = 1
	goto q
m:
	return
}
func Fn1440(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, d, j int32
	var e, c, k, l int64
	var n float64
	f = m.G0
	b = f - 2064
	m.G0 = b
	if 33030144 <= uint32(b+16) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+16)) < 131073 {
		goto a
	}
	Fn1437(m, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	i = *(*int32)(unsafe.Add(a, _consts[47]))
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(n)
	if uint32(i) <= uint32(d) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[48]))
	c = *(*int64)(unsafe.Add(a, uint32(j+d<<3)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = c
c:
	k = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
b:
	m.G0 = b + 2064
	return
d:
	return
e:
	if c&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
}
func Fn1469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn1437(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn2078(m, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
f:
	m.G0 = b + 2160
	return
b:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn1478(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i int32
	var j, k, l, n int64
	var c, d float64
	e = m.G0
	b = e - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(f-(b+32)) < 131073 {
		goto a
	}
	Fn1437(m, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	h = Fn3806(m, b+16, 81936, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_convert_i32_s(h)
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	d = float64(0)
	if base.F64_gt(c, d)|base.F64_lt(c, d) != 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	i = Fn3806(m, b, 81952, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(i)
c:
	m.G0 = b + 2080
	return
b:
	return
}
func Fn1492(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l int32
	var c, n, o, p, q, d, e, r, s, t, u, f int64
	var v float64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+112)) < 131073 {
		goto b
	}
	Fn1437(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j != 0 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(v) != 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn2481(m, l0, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	m.G0 = b + 2160
	return
a:
	return
c:
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1442(m, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto d
}
func Fn1497(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, x, ad, ae, af, y, b, c, ag, z, ah, ai, A, j, aj, ak int32
	var B, C, al, d, k, am, e, an, ao, D, E, ap, F, l, aq, G int32
	var ar, as, n, H, I, o, J, at, f, g, au, K, av, aw, L, p int32
	var ax, ay, N, O, az, h, q, aA, i, aB, aC, P, Q, aD, R, r int32
	var aE, aF, aG, s, S, T, aH, U, t, aI, V, W, aJ, X, u, aK int32
	var aL, Y, v, aM, Z, aa, aN, ab, w int32
	_, _, _, _, _, _, _, _, _, _, _ = ai, ak, am, ao, aw, ay, aA, aC, aE, aH, aK
	ac = 0
	x = *(*int32)(unsafe.Add(a, _consts[51]))
	if x == ac {
		goto a
	}
	if l1 == 4 {
		goto a
	}
	if l1 == 67 {
		goto a
	}
	if l1 == 195 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(l0) < uint32(ad) {
		goto d
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[53]))
	y = af + int32(uint32(l0)>>3)&536870910
	if l2 == ae {
		goto e
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[51]))
	if b == c {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[54]))
	z = ag + b<<2
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	if ah == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	ai = 0
	A = *(*int32)(unsafe.Add(a, _consts[55]))
	j = *(*int32)(unsafe.Add(a, _consts[56]))
	aj = *(*int32)(unsafe.Add(a, _consts[57]))
	if j != aj {
		d = A
		k = j
		goto f
	}
	ak = 0
	B = j<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[57])) = B
	C = Fn1433(m, A, B<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[55])) = C
	al = *(*int32)(unsafe.Add(a, _consts[56]))
	d = C
	k = al
f:
	am = 0
	e = k + 1
	*(*int32)(unsafe.Add(a, _consts[56])) = e
	*(*int32)(unsafe.Add(a, uint32(d+k<<2))) = c
	an = *(*int32)(unsafe.Add(a, _consts[57]))
	if e != an {
		F = d
		l = e
		goto g
	}
	ao = 0
	D = e<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[57])) = D
	E = Fn1433(m, d, D<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[55])) = E
	ap = *(*int32)(unsafe.Add(a, _consts[56]))
	F = E
	l = ap
g:
	*(*int32)(unsafe.Add(a, _consts[56])) = l + 1
	*(*int32)(unsafe.Add(a, uint32(F+l<<2))) = b
b:
	return
h:
	aH = 34165784
	U = *(*int32)(unsafe.Add(a, _consts[58]))
	t = *(*int32)(unsafe.Add(a, _consts[59]))
	aI = *(*int32)(unsafe.Add(a, _consts[60]))
	if t != aI {
		X = U
		u = t
		goto i
	}
	V = t<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[60])) = V
	W = Fn1433(m, U, V<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[58])) = W
	aJ = *(*int32)(unsafe.Add(a, _consts[59]))
	X = W
	u = aJ
i:
	*(*int32)(unsafe.Add(a, _consts[59])) = u + 1
	*(*int32)(unsafe.Add(a, uint32(X+u<<2))) = l0
	aK = 34165784
	aL = *(*int32)(unsafe.Add(a, _consts[51]))
	Y = *(*int32)(unsafe.Add(a, _consts[58]))
	v = *(*int32)(unsafe.Add(a, _consts[59]))
	aM = *(*int32)(unsafe.Add(a, _consts[60]))
	if v != aM {
		ab = Y
		w = v
		goto j
	}
	Z = v<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[60])) = Z
	aa = Fn1433(m, Y, Z<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[58])) = aa
	aN = *(*int32)(unsafe.Add(a, _consts[59]))
	ab = aa
	w = aN
j:
	*(*int32)(unsafe.Add(a, _consts[59])) = w + 1
	*(*int32)(unsafe.Add(a, uint32(ab+w<<2))) = aL
	return
a:
	return
d:
	if l1 == 6 {
		goto a
	}
	if l2 == 0 {
		goto h
	}
	aq = 0
	G = *(*int32)(unsafe.Add(a, _consts[59]))
	if G == aq {
		goto a
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[58]))
	n = 4
	H = ar
	I = G
	o = as
k:
	J = o + n
	at = *(*int32)(unsafe.Add(a, uint32(J+-4)))
	if at != l0 {
		s = I
		S = o
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(J)))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[51]))
	if f == g {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, _consts[54]))
	K = au + f<<2
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	if av == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	aw = 0
	L = *(*int32)(unsafe.Add(a, _consts[55]))
	p = *(*int32)(unsafe.Add(a, _consts[56]))
	ax = *(*int32)(unsafe.Add(a, _consts[57]))
	if p != ax {
		h = L
		q = p
		goto m
	}
	ay = 0
	N = p<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[57])) = N
	O = Fn1433(m, L, N<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[55])) = O
	az = *(*int32)(unsafe.Add(a, _consts[56]))
	h = O
	q = az
m:
	aA = 0
	i = q + 1
	*(*int32)(unsafe.Add(a, _consts[56])) = i
	*(*int32)(unsafe.Add(a, uint32(h+q<<2))) = g
	aB = *(*int32)(unsafe.Add(a, _consts[57]))
	if i != aB {
		R = h
		r = i
		goto n
	}
	aC = 0
	P = i<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[57])) = P
	Q = Fn1433(m, h, P<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[55])) = Q
	aD = *(*int32)(unsafe.Add(a, _consts[56]))
	R = Q
	r = aD
n:
	*(*int32)(unsafe.Add(a, _consts[56])) = r + 1
	*(*int32)(unsafe.Add(a, uint32(R+r<<2))) = f
c:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[59]))
	aG = *(*int32)(unsafe.Add(a, _consts[58]))
	s = aF
	S = aG
l:
	T = H + 2
	if uint32(T) < uint32(s) {
		n = n + 8
		H = T
		I = s
		o = S
		goto k
	}
	goto a
e:
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(x)
	return
}
func Fn1498(m *base.Module, l0 int32) {
	a := m.M
	var b, p, h, q, r, i, e, s, t, j, k, u, c, f, v, d int32
	var w, x, l, n, y, o, g int32
	_, _, _, _ = r, t, v, x
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, _consts[51]))
		if l0 == b {
		} else {
			p = *(*int32)(unsafe.Add(a, _consts[54]))
			h = p + l0<<2
			q = *(*int32)(unsafe.Add(a, uint32(h)))
			if q == b {
			} else {
				*(*int32)(unsafe.Add(a, uint32(h))) = b
				r = 0
				i = *(*int32)(unsafe.Add(a, _consts[55]))
				e = *(*int32)(unsafe.Add(a, _consts[56]))
				s = *(*int32)(unsafe.Add(a, _consts[57]))
				if e != s {
					c = i
					f = e
				} else {
					t = 0
					j = e<<1 + 64
					*(*int32)(unsafe.Add(a, _consts[57])) = j
					k = Fn1433(m, i, j<<2)
					a = m.M
					*(*int32)(unsafe.Add(a, _consts[55])) = k
					u = *(*int32)(unsafe.Add(a, _consts[56]))
					c = k
					f = u
				}
				v = 0
				d = f + 1
				*(*int32)(unsafe.Add(a, _consts[56])) = d
				*(*int32)(unsafe.Add(a, uint32(c+f<<2))) = b
				w = *(*int32)(unsafe.Add(a, _consts[57]))
				if d != w {
					o = c
					g = d
				} else {
					x = 0
					l = d<<1 + 64
					*(*int32)(unsafe.Add(a, _consts[57])) = l
					n = Fn1433(m, c, l<<2)
					a = m.M
					*(*int32)(unsafe.Add(a, _consts[55])) = n
					y = *(*int32)(unsafe.Add(a, _consts[56]))
					o = n
					g = y
				}
				*(*int32)(unsafe.Add(a, _consts[56])) = g + 1
				*(*int32)(unsafe.Add(a, uint32(o+g<<2))) = l0
			}
		}
	}
	return
}
func Fn1500(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, d, q, b, r, f, s, t, u, c, v, w, x, y, g int32
	var z, h, A, i, B, C, D, j, E, k, l, F int32
	var e, n, G, H float64
	_, _ = z, E
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[51]))
	d = *(*int32)(unsafe.Add(a, _consts[53]))
	if d == o {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 4 {
		n = e
		goto e
	}
	if base.F64_lt(e, float64(2.251799813685248e+15)) != 0 {
		b = 0
		goto f
	}
	n = base.F64_add(e, float64(-2.251799813685248e+15))
e:
	b = base.I32_trunc_sat_f64_s(n)
f:
	r = 0
	f = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(b) < uint32(f) {
		c = r
		goto c
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(t) <= uint32(b) {
		c = s
		goto c
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d+int32(uint32(b)>>3)&536870910))))
	c = u
c:
	*(*int32)(unsafe.Add(a, _consts[51])) = c
	if uint32(l1) < uint32(f) {
		goto a
	}
	if c != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+int32(uint32(l1)>>3)&536870910))))
	*(*int32)(unsafe.Add(a, _consts[51])) = v
a:
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn3729(m, G, w)
	a = m.M
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[53]))
	if y == x {
		goto b
	}
d:
	g = *(*int32)(unsafe.Add(a, _consts[62]))
	if g < 1 {
		goto g
	}
	z = 0
	h = g + -1
	*(*int32)(unsafe.Add(a, _consts[62])) = h
	A = *(*int32)(unsafe.Add(a, _consts[63]))
	i = A + h<<3
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn3728(m, B, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, _consts[51])) = p
	return
g:
	D = 0
	j = *(*int32)(unsafe.Add(a, _consts[64]))
	if j == D {
		goto b
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = j + -1
	k = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = (k + 1) & 15
	l = k << 4
	H = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[66])))
	F = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	Fn3729(m, H, F)
	a = m.M
	goto d
	goto b
}
func Fn1518(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, c, d, j int32
	var e, f, k, l, n, o, p, q, g int64
	var r float64
	h = m.G0
	a = h - 112
	m.G0 = a
	e = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	k = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	Fn1787(m, a+96, a+48, a+32, 132808088)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)+104))
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+96))
	d = 0
	if base.B2i32(c != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != d) == d {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q
	Fn1796(m, a+64, a+16, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = a + 112
	return
b:
	return
}
func Fn1521(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, A, o, B, C, ag, b, e, ah, ai, aj, p, ak, D, q, h int32
	var al, am, E, an, ao, ap, aq, F, G, r, i, ar, as, at, H, au int32
	var c, f, av, aw, ax, s, ay, I, t, j, az, aA, J, aB, aC, aD int32
	var aE, g, aF, aG, k, K, L, N int32
	var aH, aI, O, u, aJ, aK, P, Q, v, R, w, S, T, l, U, V int64
	var W, aL, aM, aN, X, x, aO, aP, Y, Z, y, aa, z, ab, ac, n int64
	var ad, ae, af, aQ int64
	_, _, _, _, _, _ = ai, an, aq, aw, aB, aE
	if 8 < l1 {
		goto f
	}
	d = l1
g:
	A = 9
	if d < A {
		goto h
	}
	o = d * A
i:
	B = o + 16
	if uint32(B) < 8193 {
		goto j
	}
	C = 7
	ag = m.G0
	b = ag - 32
	m.G0 = b
	e = B
b:
	ah = *(*int32)(unsafe.Add(a, _consts[52]))
	if ah != 0 {
		goto k
	}
	Fn3718(m)
	a = m.M
	goto b
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	k = aG + g
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aF)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	K = g + 16
	L = 2147483647
	if uint32(K) < uint32(L) {
		goto l
	}
	N = L
m:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	return
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+23)>>3))+uint32(_consts[68]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[14]))))
	r = F * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	ar = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	if uint32(ar) <= uint32(i) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15]))) = i + G
	as = *(*int32)(unsafe.Add(a, _consts[17]))
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(i)>>4)))) = uint8(at)
	g = i
	goto a
f:
	d = (l1 + 7) & 2147483640
	goto g
h:
	o = d<<3 + 8
	goto i
o:
	g = E
	goto a
p:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ao
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	aL = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aL) >> 20)
	ap = *(*int32)(unsafe.Add(a, _consts[70]))
	aq = Fn3688(m, ap, 33562026, b)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15]))) = h + D
	am = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(h)>>4)))) = uint8(C)
	E = h
	goto c
k:
	ai = 0
	aH = *(*int64)(unsafe.Add(a, _consts[71]))
	aI = *(*int64)(unsafe.Add(a, _consts[72]))
	O = aH + aI
	u = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	aJ = *(*int64)(unsafe.Add(a, _consts[74]))
	if aJ < 51 {
		w = u
		goto r
	}
	aK = *(*int64)(unsafe.Add(a, _consts[75]))
	P = aK << 1
	Q = 134217728
	if P < Q {
		goto s
	}
	v = Q
t:
	if u < v {
		goto u
	}
	R = u
v:
	w = R
r:
	S = 134217728
	T = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(T) < uint64(S) {
		goto w
	}
	l = 0
x:
	U = 1048576
	if uint64(U) < uint64(l) {
		goto y
	}
	V = U
z:
	if uint64(l) < uint64(w) {
		goto A
	}
	W = w
B:
	if O < W {
		goto C
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn3737(m, O)
	a = m.M
C:
	if uint32(e) < 8193 {
		goto D
	}
	aj = Fn3738(m, e, C)
	a = m.M
	E = aj
	goto c
s:
	v = P
	goto t
u:
	R = v
	goto v
w:
	l = int64(uint64(S-T) >> 2)
	goto x
y:
	V = l
	goto z
A:
	W = V
	goto B
D:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[68]))))
	ak = Fn3736(m, p)
	a = m.M
	if ak == 0 {
		goto p
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[14]))))
	q = p * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	al = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	if uint32(al) <= uint32(h) {
		e = D
		goto b
	}
	goto q
n:
	H = 7
	au = m.G0
	c = au - 32
	m.G0 = c
	f = G
d:
	av = *(*int32)(unsafe.Add(a, _consts[52]))
	if av != 0 {
		goto E
	}
	Fn3718(m)
	a = m.M
	goto d
F:
	g = J
	goto a
G:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aC
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	aQ = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aQ) >> 20)
	aD = *(*int32)(unsafe.Add(a, _consts[70]))
	aE = Fn3688(m, aD, 33562026, c)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[15]))) = j + I
	aA = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(j)>>4)))) = uint8(H)
	J = j
	goto e
E:
	aw = 0
	aM = *(*int64)(unsafe.Add(a, _consts[71]))
	aN = *(*int64)(unsafe.Add(a, _consts[72]))
	X = aM + aN
	x = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	aO = *(*int64)(unsafe.Add(a, _consts[74]))
	if aO < 51 {
		z = x
		goto I
	}
	aP = *(*int64)(unsafe.Add(a, _consts[75]))
	Y = aP << 1
	Z = 134217728
	if Y < Z {
		goto J
	}
	y = Z
K:
	if x < y {
		goto L
	}
	aa = x
M:
	z = aa
I:
	ab = 134217728
	ac = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(ac) < uint64(ab) {
		goto N
	}
	n = 0
O:
	ad = 1048576
	if uint64(ad) < uint64(n) {
		goto P
	}
	ae = ad
Q:
	if uint64(n) < uint64(z) {
		goto R
	}
	af = z
S:
	if X < af {
		goto T
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn3737(m, X)
	a = m.M
T:
	if uint32(f) < 8193 {
		goto U
	}
	ax = Fn3738(m, f, H)
	a = m.M
	J = ax
	goto e
J:
	y = Y
	goto K
L:
	aa = y
	goto M
N:
	n = int64(uint64(ab-ac) >> 2)
	goto O
P:
	ae = n
	goto Q
R:
	af = ae
	goto S
U:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[68]))))
	ay = Fn3736(m, s)
	a = m.M
	if ay == 0 {
		goto G
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[14]))))
	t = s * 12
	j = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[15])))
	az = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[16])))
	if uint32(az) <= uint32(j) {
		f = I
		goto d
	}
	goto H
l:
	N = K
	goto m
}
func Fn1533(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i int32
	var j, k, c, d, l, n, o, p, q, r int64
	var s float64
	e = m.G0
	b = e - 80
	m.G0 = b
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 7 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto a
	}
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	d = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1775(m, b+48, b+32, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h != 1 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
c:
	m.G0 = b + 80
	return
b:
	return
d:
	q = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn1524(m, l0, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1560(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, e, f, l, d, n, g, h int32
	var o, i, p float64
	var c, j, q, r, s int64
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = e + base.I32_trunc_sat_f64_u(o)
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = e + l
	n = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if n != 0 {
		h = l2 << 3
		s = int64(*(*uint8)(unsafe.Add(a, uint32(d+l2+h&-64))))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
		p = *(*float64)(unsafe.Add(a, uint32(d+h+l2&-8+8)))
		*(*float64)(unsafe.Add(a, uint32(l0))) = p
	} else {
		g = d + l2*20
		i = *(*float64)(unsafe.Add(a, uint32(g)+8))
		c = int64(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
		if c != 58 {
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
			*(*float64)(unsafe.Add(a, uint32(l0))) = i
		} else {
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
			*(*float64)(unsafe.Add(a, uint32(b)+16)) = i
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
			j = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
			*(*int64)(unsafe.Add(a, uint32(b))) = j
			Fn3804(m, b+32, b)
			a = m.M
			q = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
			r = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(l0))) = r
		}
	}
	m.G0 = b + 48
	return
}
func Fn1611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, b, z, g, n, A, o, j, B, p, c, C, q, h, k int32
	var d, D, E, F, G, H, I, J, e, r, l, K, s, t, L, N int32
	var O, P, Q int32
	var R, f, u, S float64
	var i, T, U, v, w int64
	_, _ = x, L
	x = 0
	y = m.G0
	b = y - 64
	m.G0 = b
	R = *(*float64)(unsafe.Add(a, _consts[76]))
	z = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_s(z)
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	T = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	g = b + 48
	n = base.I32_trunc_sat_f64_u(R)
	Fn3799(m, g, n, b+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_s(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Fn3799(m, g, n, b)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[77]))
	o = A + 4
	j = *(*int32)(unsafe.Add(a, _consts[78]))
	if o <= j {
		goto d
	}
	if j != 0 {
		goto e
	}
	f = float64(4096)
f:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto b
	}
	p = base.I32_trunc_sat_f64_s(f)
g:
	c = p
h:
	if c < o {
		c = c << 1
		goto h
	}
	if uint32(c) < 8193 {
		goto i
	}
	C = Fn3716(m, c, 0)
	a = m.M
	e = C
a:
	r = 2147483647
	if uint32(e) < uint32(r) {
		goto j
	}
	l = r
k:
	u = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(u, float64(0)) != 0 {
		goto c
	}
	K = 0
	s = *(*int32)(unsafe.Add(a, _consts[77]))
	if s == K {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, t+l, t+base.I32_trunc_sat_f64_u(u), s)
c:
	*(*int64)(unsafe.Add(a, _consts[80])) = 195
	L = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(l)
	*(*int32)(unsafe.Add(a, _consts[78])) = c
d:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(g))) = v
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*float64)(unsafe.Add(a, _consts[79]))
	P = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(S)+P))) = N
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	Q = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = Q + 4
	m.G0 = b + 64
	return
b:
	B = Fn3703(m, f)
	a = m.M
	p = B
	goto g
e:
	f = base.F64_convert_i32_s(j)
	goto f
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+7)>>3))+uint32(_consts[68]))))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[14]))))
	k = q * 12
	d = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	D = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	if uint32(D) <= uint32(d) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15]))) = d + h
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	G = 254
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(d)>>4)))) = uint8(G)
	if h == E {
		e = d
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, I+d, H, h)
	e = d
	goto a
l:
	J = Fn3716(m, h, 0)
	a = m.M
	e = J
	goto a
j:
	l = e
	goto k
}
func Fn1672(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, g, h, l, n, o, p int32
	var q, r, s, c, e, i, j, d, f float64
	var t, u int64
	k = m.G0
	b = k - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.I32_trunc_sat_f64_u(q)
	l = *(*int32)(unsafe.Add(a, uint32(g+h)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n != 1 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = r
d:
	e = float64(0)
	if base.F64_gt(c, e)|base.F64_lt(c, e) != 1 {
		d = e
		goto a
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	d = c
a:
	if base.F64_lt(d, float64(0)) != 0 {
		f = e
		goto b
	}
	if base.F64_ge(d, base.F64_convert_i32_s(l)) != 0 {
		f = e
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(d, base.F64_convert_i32_u(h))))+4)))
	f = base.F64_convert_i32_u(p<<3 + 704)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 32
	return
c:
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn1524(m, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		s = *(*float64)(unsafe.Add(a, uint32(b)+16))
		c = s
		goto d
	}
	return
e:
	i = float64(0)
	j = base.F64_trunc(c)
	if base.F64_eq(j, i) != 0 {
		d = i
		goto a
	}
	d = j
	goto a
}
func Fn1692(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, j, e, t, f, g, k, c, l, n, d, o, h, p, q, r int32
	var i int32
	var u, b float64
	s = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = j + base.I32_trunc_sat_f64_u(u)
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(j+(t-f)+-4)))
	if !(s <= g) {
		return -1
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if -1 < k {
		i = k
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 83 <= c {
		goto d
	}
	d = 1
b:
	o = -1
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o < h {
		goto e
	}
	if g < f {
		i = o
		goto a
	}
	b = base.F64_floor(base.F64_div(base.F64_convert_i32_s(g-f), base.F64_convert_i32_u(d)))
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto c
	}
	return base.I32_trunc_sat_f64_s(b)
a:
	return i
d:
	if !(85 <= uint32(c)) {
		d = 2
		goto b
	}
	if !(87 <= uint32(c)) {
		d = 4
		goto b
	}
	if c == 90 {
		goto f
	}
	l = 8
g:
	if c == 89 {
		goto h
	}
	n = l
i:
	d = n
	goto b
f:
	l = 4
	goto g
h:
	n = 2
	goto i
e:
	if g < h*d+f {
		goto j
	}
	r = h
k:
	i = r
	goto a
c:
	if base.F64_lt(b, float64(0)) != 0 {
		goto l
	}
	p = 2147483647
m:
	if base.F64_ne(b, b) != 0 {
		goto n
	}
	q = p
o:
	return q
l:
	p = -2147483648
	goto m
n:
	q = 0
	goto o
j:
	r = -1
	goto k
}
func Fn1695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, c, s, t, u, I, v, h, J, i, j, w, f, x, y, g int32
	var p, K, q, r, L, z, A, N, B, C, D, E, O, P int32
	var k, d, Q, R, l, S, n, b, e, F, G, o float64
	var T, U, V int64
	H = m.G0
	c = H - 16
	m.G0 = c
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = base.F64_add(k, float64(1))
	Q = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(Q, float64(0)) != 0 {
		o = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = base.I32_trunc_sat_f64_u(R)
	u = *(*int32)(unsafe.Add(a, uint32(s+t)))
	if u != -1 {
		A = u
		goto h
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = U
	l = float64(0)
	I = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	h = v + base.I32_trunc_sat_f64_u(S)
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(v+(J-i)+-4)))
	if j < I {
		b = l
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if -1 < w {
		r = w
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	f = base.I32_wrap_i64(V)
	if 83 <= f {
		goto i
	}
	g = 1
c:
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < p {
		goto j
	}
	if j < i {
		b = l
		goto a
	}
	n = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(g)))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto e
	}
	q = base.I32_trunc_sat_f64_s(n)
k:
	if q < 0 {
		b = l
		goto a
	}
	r = q
d:
	b = base.F64_convert_i32_u(r)
a:
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto f
	}
	z = base.I32_trunc_sat_f64_s(b)
l:
	A = z
h:
	if base.F64_ge(d, base.F64_convert_i32_s(A)) != 0 {
		o = d
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N != 67 {
		o = d
		goto b
	}
	e = base.F64_add(base.F64_add(k, k), base.F64_convert_i32_u(t))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto g
	}
	D = base.I32_trunc_sat_f64_s(e)
m:
	E = s + D
	O = int32(*(*uint16)(unsafe.Add(a, uint32(E)+6)))
	if uint32((O+8192)&65535) < 64512 {
		goto n
	}
	F = base.F64_add(k, float64(2))
o:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if P&64512 != 55296 {
		goto p
	}
	G = F
q:
	o = G
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = c + 16
	return
i:
	if !(85 <= uint32(f)) {
		g = 2
		goto c
	}
	if !(87 <= uint32(f)) {
		g = 4
		goto c
	}
	if f == 90 {
		goto r
	}
	x = 8
s:
	if f == 89 {
		goto t
	}
	y = x
u:
	g = y
	goto c
r:
	x = 4
	goto s
t:
	y = 2
	goto u
e:
	K = Fn3703(m, n)
	a = m.M
	q = K
	goto k
j:
	if p*g+i <= j {
		r = p
		goto d
	}
	b = l
	goto a
f:
	L = Fn3703(m, b)
	a = m.M
	z = L
	goto l
g:
	if base.F64_lt(e, float64(0)) != 0 {
		goto v
	}
	B = 2147483647
w:
	if base.F64_ne(e, e) != 0 {
		goto x
	}
	C = B
y:
	D = C
	goto m
v:
	B = -2147483648
	goto w
x:
	C = 0
	goto y
n:
	F = d
	goto o
p:
	G = d
	goto q
}
func Fn1702(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, r, h, C, i, j, s, e, t, u, f, n, D int32
	var o, p, E, v int32
	var w, F, G, H, I, J int64
	var K, L, c, q, x, y, g, N, k, d, l float64
	z = m.G0
	b = z - 48
	m.G0 = b
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(w) != 1 {
		l = float64(0)
		goto b
	}
	if w != 1 {
		goto i
	}
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = K
j:
	q = float64(0)
	if base.F64_gt(c, q) == 0 {
		goto e
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto e
	}
	x = base.F64_trunc(c)
	if base.F64_eq(c, x) != 0 {
		goto c
	}
	if base.F64_eq(base.F64_copysign(base.F64_sub(c, x), c), float64(0)) != 0 {
		goto c
	}
	l = q
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 48
	return
i:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	Fn1533(m, b+32, b+16)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		L = *(*float64)(unsafe.Add(a, uint32(b)+32))
		c = L
		goto j
	}
	return
c:
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	g = float64(0)
	B = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	h = r + base.I32_trunc_sat_f64_u(N)
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(r+(C-i)+-4)))
	if j < B {
		d = g
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if -1 < s {
		p = s
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	e = base.I32_wrap_i64(J)
	if 83 <= e {
		goto k
	}
	f = 1
d:
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < n {
		goto l
	}
	if j < i {
		d = g
		goto a
	}
	k = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(f)))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto g
	}
	o = base.I32_trunc_sat_f64_s(k)
m:
	if o < 0 {
		d = g
		goto a
	}
	p = o
f:
	d = base.F64_convert_i32_u(p)
a:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto h
	}
	v = base.I32_trunc_sat_f64_s(d)
n:
	l = base.F64_convert_i32_u(base.F64_ge(y, g) & base.F64_lt(y, base.F64_convert_i32_s(v)))
	goto b
e:
	if base.F64_ne(base.F64_sub(c, base.F64_trunc(c)), float64(0)) != 0 {
		l = q
		goto b
	}
	goto c
k:
	if !(85 <= uint32(e)) {
		f = 2
		goto d
	}
	if !(87 <= uint32(e)) {
		f = 4
		goto d
	}
	if e == 90 {
		goto o
	}
	t = 8
p:
	if e == 89 {
		goto q
	}
	u = t
r:
	f = u
	goto d
o:
	t = 4
	goto p
q:
	u = 2
	goto r
g:
	D = Fn3703(m, k)
	a = m.M
	o = D
	goto m
l:
	if n*f+i <= j {
		p = n
		goto f
	}
	d = g
	goto a
h:
	E = Fn3703(m, d)
	a = m.M
	v = E
	goto n
}
func Fn1706(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, s, F, G, H, I, j, c, d, t, u, J, v, w, k int32
	var f, K, L, N, O, e, x, y, l, n, g, h, i, P, z, Q int32
	var A, R, S, o, p, B, q, r, C, T, D int32
	var U, V, W float64
	var X, Y, Z, aa, ab, ac, ad, ae, af int64
	E = m.G0
	b = E - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch s {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto g
	default:
	}
	if s == 67 {
		goto c
	}
b:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X&4294967167 != 67 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
i:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ad
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I != 195 {
		goto c
	}
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(V)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = *(*int32)(unsafe.Add(a, uint32(c+j)))
	t = d << 1
	u = t + 6
	if uint32(u) < 8193 {
		goto j
	}
	J = Fn3716(m, u, 67)
	a = m.M
	e = J
d:
	*(*int32)(unsafe.Add(a, uint32(c+e))) = d
	if d == 0 {
		goto e
	}
	x = d & 3
	if uint32(d) < 4 {
		p = 0
		goto k
	}
	y = 0
	l = e
	n = j
l:
	g = c + l
	h = 4
	i = c + n
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i+h))))
	*(*uint16)(unsafe.Add(a, uint32(g+h))) = uint16(P)
	z = 6
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+z))) = uint16(Q)
	A = 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i+z))))
	*(*uint16)(unsafe.Add(a, uint32(g+A))) = uint16(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(S)
	o = y + h
	if d&-4 != o {
		y = o
		l = l + A
		n = n + h
		goto l
	}
	if x == 0 {
		goto e
	}
	p = o
k:
	B = 4
	q = p + j + c + B
	r = e + p<<1 + c + B
	C = x
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(T)
	D = C + -1
	if D != 0 {
		q = q + 1
		r = r + 2
		C = D
		goto m
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(e)
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn1924(m, b+32, b, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 56
	W = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(W))
	m.G0 = b + 48
	return
g:
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(U) != 0 {
		goto b
	}
	Fn3714(m, 42, 54656)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3714(m, 42, 54656)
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
h:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn1516(m, b+32, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+13)>>3))+uint32(_consts[68]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[14]))))
	k = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	if !(uint32(K) <= uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15]))) = f + w
		L = *(*int32)(unsafe.Add(a, _consts[17]))
		N = 67
		*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(f)>>4)))) = uint8(N)
		e = f
		goto d
	}
	O = Fn3716(m, w, 67)
	a = m.M
	e = O
	goto d
}
func Fn1714(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, s, F, G, H, I, j, c, d, t, u, J, v, w, k int32
	var f, K, L, N, O, e, x, y, l, n, g, h, i, P, z, Q int32
	var A, R, S, o, p, B, q, r, C, T, D, U int32
	var V, W float64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	E = m.G0
	b = E - 64
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch s {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto g
	default:
	}
	if s == 67 {
		goto c
	}
b:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X&4294967167 != 67 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
i:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ad
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I != 195 {
		goto c
	}
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(W)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = *(*int32)(unsafe.Add(a, uint32(c+j)))
	t = d << 1
	u = t + 6
	if uint32(u) < 8193 {
		goto j
	}
	J = Fn3716(m, u, 67)
	a = m.M
	e = J
d:
	*(*int32)(unsafe.Add(a, uint32(c+e))) = d
	if d == 0 {
		goto e
	}
	x = d & 3
	if uint32(d) < 4 {
		p = 0
		goto k
	}
	y = 0
	l = e
	n = j
l:
	g = c + l
	h = 4
	i = c + n
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i+h))))
	*(*uint16)(unsafe.Add(a, uint32(g+h))) = uint16(P)
	z = 6
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+z))) = uint16(Q)
	A = 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i+z))))
	*(*uint16)(unsafe.Add(a, uint32(g+A))) = uint16(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(S)
	o = y + h
	if d&-4 != o {
		y = o
		l = l + A
		n = n + h
		goto l
	}
	if x == 0 {
		goto e
	}
	p = o
k:
	B = 4
	q = p + j + c + B
	r = e + p<<1 + c + B
	C = x
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(T)
	D = C + -1
	if D != 0 {
		q = q + 1
		r = r + 2
		C = D
		goto m
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(e)
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn1578(m, l0, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.G0 = b + 64
	return
g:
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(V) != 0 {
		goto b
	}
	Fn3714(m, 42, 50880)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3714(m, 42, 50880)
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
h:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn1516(m, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+13)>>3))+uint32(_consts[68]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[14]))))
	k = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	if !(uint32(K) <= uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15]))) = f + w
		L = *(*int32)(unsafe.Add(a, _consts[17]))
		N = 67
		*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(f)>>4)))) = uint8(N)
		e = f
		goto d
	}
	O = Fn3716(m, w, 67)
	a = m.M
	e = O
	goto d
}
func Fn1715(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, s, G, H, I, J, j, c, d, t, u, K, v, w, k int32
	var f, L, N, O, P, e, x, y, l, n, g, h, i, Q, z, R int32
	var A, S, T, o, p, B, q, r, C, U, D, V, W int32
	var X, Y float64
	var Z, aa, ab, ac, ad, ae, af, E, ag, ah, ai, aj int64
	F = m.G0
	b = F - 64
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch s {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto g
	default:
	}
	if s == 67 {
		goto c
	}
b:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z&4294967167 != 67 {
		goto h
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
i:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = af
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J != 195 {
		goto c
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(Y)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = *(*int32)(unsafe.Add(a, uint32(c+j)))
	t = d << 1
	u = t + 6
	if uint32(u) < 8193 {
		goto j
	}
	K = Fn3716(m, u, 67)
	a = m.M
	e = K
d:
	*(*int32)(unsafe.Add(a, uint32(c+e))) = d
	if d == 0 {
		goto e
	}
	x = d & 3
	if uint32(d) < 4 {
		p = 0
		goto k
	}
	y = 0
	l = e
	n = j
l:
	g = c + l
	h = 4
	i = c + n
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i+h))))
	*(*uint16)(unsafe.Add(a, uint32(g+h))) = uint16(Q)
	z = 6
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+z))) = uint16(R)
	A = 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+z))))
	*(*uint16)(unsafe.Add(a, uint32(g+A))) = uint16(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(T)
	o = y + h
	if d&-4 != o {
		y = o
		l = l + A
		n = n + h
		goto l
	}
	if x == 0 {
		goto e
	}
	p = o
k:
	B = 4
	q = p + j + c + B
	r = e + p<<1 + c + B
	C = x
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(U)
	D = C + -1
	if D != 0 {
		q = q + 1
		r = r + 2
		C = D
		goto m
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(e)
c:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V != 0 {
		goto n
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l2))) = E
n:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn1699(m, l0, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.G0 = b + 64
	return
g:
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(X) != 0 {
		goto b
	}
	Fn3714(m, 42, 7000)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3714(m, 42, 7000)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	Fn1516(m, b+48, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto i
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+13)>>3))+uint32(_consts[68]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[14]))))
	k = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	if !(uint32(L) <= uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15]))) = f + w
		N = *(*int32)(unsafe.Add(a, _consts[17]))
		O = 67
		*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(f)>>4)))) = uint8(O)
		e = f
		goto d
	}
	P = Fn3716(m, w, 67)
	a = m.M
	e = P
	goto d
}
func Fn1721(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, e, j, k, l, n, f, o, p, q int32
	var c, g, r, s, t, u, v, w, x, d int64
	var y, z, A, h float64
	i = m.G0
	b = i - 64
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto b
	}
	if c != 7 {
		goto e
	}
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(y) == 0 {
		goto b
	}
e:
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	e = base.I32_wrap_i64(g)
	if e == 7 {
		goto c
	}
	if e != 33 {
		goto f
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	Fn1779(m, b+32, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	z = *(*float64)(unsafe.Add(a, uint32(b)+32))
	d = u
	h = z
g:
	if base.I32_wrap_i64(d) == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
h:
	m.G0 = b + 64
	return
b:
	Fn3714(m, 42, 5120)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn1890(m, l0, base.I32_wrap_i64(c))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
c:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*float64)(unsafe.Add(a, uint32(b)+48))
	f = n + base.I32_trunc_sat_f64_u(A)
	x = int64(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = x
	h = base.F64_convert_i32_s(o)
	goto g
f:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn1777(m, b+48, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l != 7 {
		goto d
	}
	goto c
a:
	return
}
func Fn1730(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, am, b, C, D, E, i, an, ao, j, k, F, l, c, d, ap int32
	var aq, n, G, H, I, o, ar, as, p, q, J, r, e, f, at, K int32
	var L, N, O, s, g, P, t, Q, R, u, v, S, w, T, U, V int32
	var W, au, X, Y, Z, aa, x, h, ab, y, ac, ad, z, A, ae, B int32
	var af, ag, ah, ai int32
	var av, aw, ax, ay float64
	var aj, ak int64
	al = 0
	am = m.G0
	b = am - 16
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = C + l1*24
	av = *(*float64)(unsafe.Add(a, _consts[81]))
	E = base.I32_trunc_sat_f64_u(av)
	i = D + E
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if an != 6 {
		j = al
		k = 65535
	} else {
		ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
		j = 1
		k = ao
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F == -1 {
		B = j
		af = k
		ag = E
	} else {
		l = F
		c = j
		d = k
		for {
			ap = 0
			aq = m.G0
			n = aq - 16
			m.G0 = n
			G = *(*int32)(unsafe.Add(a, _consts[1]))
			H = G + l*24
			aw = *(*float64)(unsafe.Add(a, _consts[81]))
			I = base.I32_trunc_sat_f64_u(aw)
			o = H + I
			ar = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
			if ar != 6 {
				p = ap
				q = 65535
			} else {
				as = *(*int32)(unsafe.Add(a, uint32(o)+4))
				p = 1
				q = as
			}
			J = *(*int32)(unsafe.Add(a, uint32(o)+12))
			if J == -1 {
				w = p
				T = q
				U = I
			} else {
				r = J
				e = p
				f = q
				for {
					Fn1730(m, n, r)
					a = m.M
					at = 0
					ax = *(*float64)(unsafe.Add(a, _consts[81]))
					K = base.I32_trunc_sat_f64_u(ax)
					L = G + r*24 + K
					N = *(*int32)(unsafe.Add(a, uint32(L)+20))
					O = int32(uint32(N) >> 16)
					if O == at {
						u = e
						v = f
					} else {
						s = N & 65535
						if s < f {
							g = s
						} else {
							g = f
						}
						P = g + e
						t = s + O
						if t < P {
							Q = P
						} else {
							Q = t
						}
						if e != 0 {
							R = Q
						} else {
							R = t
						}
						u = R - g
						v = g
					}
					S = *(*int32)(unsafe.Add(a, uint32(L)+16))
					if S != -1 {
						r = S
						e = u
						f = v
						continue
					}
					break
					break
				}
				w = u
				T = v
				U = K
			}
			aj = 0
			*(*int64)(unsafe.Add(a, uint32(b))) = aj
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
			if w != 0 {
				V = T
			} else {
				V = 0
			}
			W = 16
			*(*int32)(unsafe.Add(a, uint32(H+U)+20)) = V | w<<(uint(W)%32)
			m.G0 = n + W
			au = 0
			ay = *(*float64)(unsafe.Add(a, _consts[81]))
			X = base.I32_trunc_sat_f64_u(ay)
			Y = C + l*24 + X
			Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
			aa = int32(uint32(Z) >> 16)
			if aa == au {
				z = c
				A = d
			} else {
				x = Z & 65535
				if x < d {
					h = x
				} else {
					h = d
				}
				ab = h + c
				y = x + aa
				if y < ab {
					ac = ab
				} else {
					ac = y
				}
				if c != 0 {
					ad = ac
				} else {
					ad = y
				}
				z = ad - h
				A = h
			}
			ae = *(*int32)(unsafe.Add(a, uint32(Y)+16))
			if ae != -1 {
				l = ae
				c = z
				d = A
				continue
			}
			break
			break
		}
		B = z
		af = A
		ag = X
	}
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	if B != 0 {
		ah = af
	} else {
		ah = 0
	}
	ai = 16
	*(*int32)(unsafe.Add(a, uint32(D+ag)+20)) = ah | B<<(uint(ai)%32)
	m.G0 = b + ai
	return
}
func Fn1734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, bC, w, x, Z, b, y, aa, bD, ab, g, ac, ad, ae, af, ag int32
	var ah, ai, bE, aj, ak, z, al, am, an, ao, ap, A, bF, i, j, aq int32
	var k, c, ar, B, C, as, at, au, bG, av, aw, ax, ay, az, aA, aB int32
	var aC, l, aD, D, n, bH, aE, bI, d, bJ, aF, aG, bK, E, F, aH int32
	var e, G, aI, bL, aJ, h, aK, aL, aM, aN, aO, aP, aQ, bM, aR, aS int32
	var H, aT, aU, aV, aW, aX, I, bN, o, p, aY, q, f, aZ, J, K int32
	var a0, a1, a2, bO, a3, a4, a5, a6, a7, a8, a9, ba, r, bb, L, N int32
	var O, bP, bQ, s, P, bR, bc, t, Q, R, bd, be, bf, bS, bT, bg int32
	var bh, bi, bj, bk, bU, bV, bl, u, bm, bn, S, v, T, bW, bX, bY int32
	var bo, bp, bq, br, bZ, b0, bs, bt, U, bu, bv, bw, V, W, bx, b1 int32
	var b2, b3, b4, b5, by, bz int32
	var b6, b7, b8, b9, ca, cb, X, bA, bB, cc, cd, ce, cf float64
	_, _, _, _, _, _, _, _ = bC, bF, bK, bN, bS, bU, bW, bZ
	Y = l1 + l0
	if l1 < 2 {
		goto j
	}
	bC = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	b6 = *(*float64)(unsafe.Add(a, _consts[82]))
	x = base.I32_trunc_sat_f64_u(b6)
	Z = w + x
	b = l0 + 1
k:
	y = b << 3
	aa = Z + y
	bD = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if b <= l0 {
		z = y
		goto b
	}
	g = y
	ac = b + -1
l:
	ad = Z + g
	ae = *(*int32)(unsafe.Add(a, uint32(ad+-8)))
	if ae <= ab {
		z = g
		goto b
	}
	af = x + g
	ag = 2147483647
	if uint32(af) < uint32(ag) {
		goto m
	}
	ah = ag
n:
	ai = w + ah
	bE = *(*int32)(unsafe.Add(a, uint32(ad+-4)))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(ai))) = ae
	aj = g + -8
	ak = ac + -1
	if l0 <= ak {
		g = aj
		ac = ak
		goto l
	}
	z = aj
b:
	al = z + x
	am = 2147483647
	if uint32(al) < uint32(am) {
		goto o
	}
	an = am
p:
	ao = w + an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(ao))) = ab
	ap = b + 1
	if ap < b {
		goto q
	}
	A = ap
r:
	if A < Y {
		b = A
		goto k
	}
j:
	if l1 < 1 {
		D = l0
		goto s
	}
	bF = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = *(*float64)(unsafe.Add(a, _consts[82]))
	j = base.I32_trunc_sat_f64_u(b7)
	aq = i + j
	k = i + (j + l0<<3)
	c = l0
	ar = l0
t:
	B = c << 3
	C = *(*int32)(unsafe.Add(a, uint32(k+4)))
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if c <= l0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(aq+B+-4)))
	if at+1 < as {
		goto c
	}
	if C <= at {
		l = c
		goto d
	}
	au = B + -8
	bG = *(*int32)(unsafe.Add(a, uint32(aq+au)))
	av = au + j
	aw = 2147483647
	if uint32(av) < uint32(aw) {
		goto u
	}
	ax = aw
v:
	ay = i + ax
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(ay))) = bG
	l = c
d:
	aD = ar + 1
	if aD < Y {
		k = k + 8
		c = l
		ar = aD
		goto t
	}
	D = l
s:
	*(*int32)(unsafe.Add(a, _consts[83])) = D
	n = D - l0
	bH = 0
	aE = *(*int32)(unsafe.Add(a, _consts[84]))
	if aE&2 == bH {
		d = n
		goto e
	}
	if n < 1 {
		d = n
		goto e
	}
	bI = Fn1732(m, l0, n, base.B2i32(aE&144 == 0))
	a = m.M
	d = bI
e:
	b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ne(b8, float64(0)) != 0 {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	V = d
	W = bJ
x:
	if V != 1 {
		goto a
	}
	ce = *(*float64)(unsafe.Add(a, _consts[82]))
	bx = W + base.I32_trunc_sat_f64_u(ce) + l0<<3
	b1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if b2 < 1114111 {
		goto a
	}
	b3 = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = l0
	b4 = Fn1617(m, 3, b3)
	a = m.M
	return b4
m:
	ah = af
	goto n
o:
	an = al
	goto p
q:
	A = 2147483647
	goto r
c:
	az = B + j
	aA = 2147483647
	if uint32(az) < uint32(aA) {
		goto y
	}
	aB = aA
z:
	aC = i + aB
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(aC))) = as
	l = c + 1
	goto d
u:
	ax = av
	goto v
y:
	aB = az
	goto z
w:
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = d + l0
	if d < 2 {
		goto A
	}
	bK = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	b9 = *(*float64)(unsafe.Add(a, _consts[82]))
	F = base.I32_trunc_sat_f64_u(b9)
	aH = E + F
	e = l0 + 1
B:
	G = e << 3
	aI = aH + G
	bL = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if e <= l0 {
		H = G
		goto f
	}
	h = G
	aK = e + -1
C:
	aL = aH + h
	aM = *(*int32)(unsafe.Add(a, uint32(aL+-8)))
	if aM <= aJ {
		H = h
		goto f
	}
	aN = F + h
	aO = 2147483647
	if uint32(aN) < uint32(aO) {
		goto D
	}
	aP = aO
E:
	aQ = E + aP
	bM = *(*int32)(unsafe.Add(a, uint32(aL+-4)))
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aM
	aR = h + -8
	aS = aK + -1
	if l0 <= aS {
		h = aR
		aK = aS
		goto C
	}
	H = aR
f:
	aT = H + F
	aU = 2147483647
	if uint32(aT) < uint32(aU) {
		goto F
	}
	aV = aU
G:
	aW = E + aV
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aW))) = aJ
	aX = e + 1
	if aX < e {
		goto H
	}
	I = aX
I:
	if I < aG {
		e = I
		goto B
	}
A:
	if d < 1 {
		L = l0
		goto J
	}
	bN = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	ca = *(*float64)(unsafe.Add(a, _consts[82]))
	p = base.I32_trunc_sat_f64_u(ca)
	aY = o + p
	q = o + (p + l0<<3)
	f = l0
	aZ = l0
K:
	J = f << 3
	K = *(*int32)(unsafe.Add(a, uint32(q+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if f <= l0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aY+J+-4)))
	if a1+1 < a0 {
		goto g
	}
	if K <= a1 {
		r = f
		goto h
	}
	a2 = J + -8
	bO = *(*int32)(unsafe.Add(a, uint32(aY+a2)))
	a3 = a2 + p
	a4 = 2147483647
	if uint32(a3) < uint32(a4) {
		goto L
	}
	a5 = a4
M:
	a6 = o + a5
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(a6))) = bO
	r = f
h:
	bb = aZ + 1
	if bb < aG {
		q = q + 8
		f = r
		aZ = bb
		goto K
	}
	L = r
J:
	*(*int32)(unsafe.Add(a, _consts[83])) = L
	N = L - l0
	O = 1114111
	bP = 0
	bQ = m.G0
	s = bQ - 16
	m.G0 = s
	P = *(*int32)(unsafe.Add(a, _consts[83]))
	if N < 1 {
		v = bP
		T = P
		goto i
	}
	bR = 0
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = *(*float64)(unsafe.Add(a, _consts[82]))
	t = bc + l0<<3
	Q = l0 + 1
	R = bR
	bd = P
	X = cb
N:
	be = base.I32_trunc_sat_f64_u(X)
	bf = *(*int32)(unsafe.Add(a, uint32(t+be)))
	if bf <= R {
		u = bd
		bB = X
		bm = be
		goto O
	}
	Fn1619(m, s, 1)
	a = m.M
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[83]))
	bA = *(*float64)(unsafe.Add(a, _consts[82]))
	bg = base.I32_trunc_sat_f64_u(bA)
	bh = bT<<3 + bg
	bi = 2147483647
	if uint32(bh) < uint32(bi) {
		goto P
	}
	bj = bi
Q:
	bk = bc + bj
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bf + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = R
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[83]))
	bl = bV + 1
	*(*int32)(unsafe.Add(a, _consts[83])) = bl
	u = bl
	bB = bA
	bm = bg
O:
	bn = *(*int32)(unsafe.Add(a, uint32(t+bm+4)))
	S = bn + 1
	if O <= bn {
		v = S
		T = u
		goto i
	}
	if Q < N+l0 {
		t = t + 8
		Q = Q + 1
		R = S
		bd = u
		X = bB
		goto N
	}
	v = S
	T = u
i:
	if O < v {
		bt = T
		goto R
	}
	Fn1619(m, s, 1)
	a = m.M
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	bY = *(*int32)(unsafe.Add(a, _consts[83]))
	cc = *(*float64)(unsafe.Add(a, _consts[82]))
	bo = bY<<3 + base.I32_trunc_sat_f64_u(cc)
	bp = 2147483647
	if uint32(bo) < uint32(bp) {
		goto S
	}
	bq = bp
T:
	br = bX + bq
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(br))) = v
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[83]))
	bs = b0 + 1
	*(*int32)(unsafe.Add(a, _consts[83])) = bs
	bt = bs
R:
	m.G0 = s + 16
	U = bt - P
	bu = U << 3
	if bu == 0 {
		goto U
	}
	cd = *(*float64)(unsafe.Add(a, _consts[82]))
	bv = aF + base.I32_trunc_sat_f64_u(cd)
	bw = 3
	base.MemoryCopy(m, bv+l0<<(uint(bw)%32), bv+(N+l0)<<(uint(bw)%32), bu)
U:
	*(*int32)(unsafe.Add(a, _consts[83])) = U + l0
	V = U
	W = aF
	goto x
D:
	aP = aN
	goto E
F:
	aV = aT
	goto G
H:
	I = 2147483647
	goto I
g:
	a7 = J + p
	a8 = 2147483647
	if uint32(a7) < uint32(a8) {
		goto V
	}
	a9 = a8
W:
	ba = o + a9
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ba))) = a0
	r = f + 1
	goto h
L:
	a5 = a3
	goto M
V:
	a9 = a7
	goto W
P:
	bj = bh
	goto Q
S:
	bq = bo
	goto T
a:
	b5 = 0
	by = Fn1617(m, 2, b5)
	a = m.M
	cf = *(*float64)(unsafe.Add(a, _consts[81]))
	bz = W + by*24 + base.I32_trunc_sat_f64_u(cf)
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = l0
	return by
}
func Fn1760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, f, g, v, w, x, n, o, y, z, A, B, C, D, p, h int32
	var i, X, q, Y, Z, E, r, aa, F, b, ab, G, j, s, c, ac int32
	var ad, ae, af, ag, ah, ai, d, H, t, aj, ak, I, J, al, am, an int32
	var K, L, N, O, ao, ap, P, k, Q, R, l int32
	var aq, u, e, S, T, U float64
	var V int64
	_, _, _, _ = Y, al, am, ao
	W = m.G0
	f = W - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, _consts[83]))
	if l1 < 1 {
		l = g
		goto a
	}
	if l3 < 1 {
		l = g
		goto a
	}
	v = 0
	aq = *(*float64)(unsafe.Add(a, _consts[82]))
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = g
	u = aq
	n = v
	o = v
e:
	y = w + base.I32_trunc_sat_f64_u(u)
	z = 3
	A = y + (o+l0)<<(uint(z)%32)
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = y + (n+l2)<<(uint(z)%32)
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D < B {
		goto f
	}
	p = D
g:
	h = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = *(*int32)(unsafe.Add(a, uint32(C)+4))
	X = base.B2i32(h < i)
	if h < i {
		goto h
	}
	q = i
i:
	if q < p {
		k = x
		U = u
		goto j
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[83]))
	E = (Z + 1) << 3
	r = *(*int32)(unsafe.Add(a, _consts[85]))
	if E <= r {
		goto k
	}
	if r != 0 {
		goto l
	}
	e = float64(4096)
m:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto c
	}
	F = base.I32_trunc_sat_f64_s(e)
n:
	b = F
o:
	if b < E {
		b = b << 1
		goto o
	}
	if uint32(b) < 8193 {
		goto p
	}
	ab = Fn3716(m, b, 0)
	a = m.M
	d = ab
b:
	H = 2147483647
	if uint32(d) < uint32(H) {
		goto q
	}
	t = H
r:
	S = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(S, float64(0)) != 0 {
		goto d
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[83]))
	I = ak << 3
	if I == aj {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, J+t, J+base.I32_trunc_sat_f64_u(S), I)
d:
	*(*int64)(unsafe.Add(a, _consts[86])) = 195
	al = 0
	*(*float64)(unsafe.Add(a, _consts[82])) = base.F64_convert_i32_u(t)
	*(*int32)(unsafe.Add(a, _consts[85])) = b
k:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(f))) = V
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[83]))
	T = *(*float64)(unsafe.Add(a, _consts[82]))
	K = an<<3 + base.I32_trunc_sat_f64_u(T)
	L = 2147483647
	if uint32(K) < uint32(L) {
		goto s
	}
	N = L
t:
	O = w + N
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[83]))
	P = ap + 1
	*(*int32)(unsafe.Add(a, _consts[83])) = P
	k = P
	U = T
j:
	Q = o + X
	if l1 <= Q {
		l = k
		goto a
	}
	R = n + base.B2i32(i <= h)
	if R < l3 {
		x = k
		u = U
		n = R
		o = Q
		goto e
	}
	l = k
a:
	m.G0 = f + 16
	return l - g
f:
	p = B
	goto g
h:
	q = h
	goto i
c:
	aa = Fn3703(m, e)
	a = m.M
	F = aa
	goto n
l:
	e = base.F64_convert_i32_s(r)
	goto m
p:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[68]))))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[14]))))
	s = G * 12
	c = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[16])))
	if uint32(ac) <= uint32(c) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15]))) = c + j
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[17]))
	af = 254
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(c)>>4)))) = uint8(af)
	if j == ad {
		d = c
		goto b
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ah+c, ag, j)
	d = c
	goto b
u:
	ai = Fn3716(m, j, 0)
	a = m.M
	d = ai
	goto b
q:
	t = d
	goto r
s:
	N = K
	goto t
}
func Fn1778(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var k, c float64
	var d, e, l, n int64
	f = m.G0
	b = f - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 195 {
		h = *(*int32)(unsafe.Add(a, _consts[1]))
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
			j = Fn3807(m, b+16, b)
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
func Fn1807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, f, i, e, g, j, k, h, l, r, s, t, u, v, n int32
	var o, w, p, x, y, q, c int32
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(b+l0)+8))
	i = b + l1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if -1 < j {
		goto c
	}
	if j == -2 {
		k = l0
		goto b
	}
	if g != f {
		goto d
	}
	k = g
b:
	h = b + k
	l = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if l != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r <= e {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = b + s
	o = 20
f:
	w = *(*int32)(unsafe.Add(a, uint32(n+o*e)))
	if w == l2 {
		goto g
	}
	p = 0
h:
	return p
a:
	return c
c:
	x = *(*int32)(unsafe.Add(a, _consts[87]))
	if j != x {
		c = d
		goto a
	}
	if f == 0 {
		goto i
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+f)+4)))
	if y&16 == 0 {
		c = d
		goto a
	}
i:
	if g != 0 {
		goto j
	}
	q = -1
k:
	c = q
	goto a
d:
	if f != 0 {
		c = d
		goto a
	}
	k = g
	goto b
e:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(t) <= uint32(e) {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[88]))
	v = *(*int32)(unsafe.Add(a, uint32(b+u+l*24)+8))
	n = b + v + 8
	o = 12
	goto f
g:
	p = e + 1
	goto h
j:
	q = e + 1
	goto k
}
func Fn1813(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, c, d, k, l int32
	var e, f, n float64
	var o, p, g, q, r, s, h int64
	i = m.G0
	b = i - 80
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = j + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	e = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(d) & 255
	if 1 < uint32((d+-1)&255) {
		goto c
	}
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) != 1 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 80
	return
a:
	l = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4607182418800017408
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	n = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn1640(m, b+64, b+16, b)
	a = m.M
	goto b
c:
	if d&255 == 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	k = Fn3700(m, b+32)
	a = m.M
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1860(m *base.Module) int32 {
	b := m.M
	var g, a, h, i, j, k, l int32
	var c, d, e, f, n, o, p, q, r int64
	g = m.G0
	a = g - 144
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = *(*int32)(unsafe.Add(b, _consts[89]))
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[89])) = 1
	d = 4679811758884388864
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	Fn1777(m, a+128, a+48)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4645322278144311296
	j = Fn1861(m)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+80)) = base.F64_convert_i32_u(j)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
	n = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = r
	Fn1541(m, a+64, a+32, a+16, a, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = a + 144
	return 73856
a:
	return 0
}
func Fn1863(m *base.Module) int32 {
	b := m.M
	var g, a, h, i, j, k, l int32
	var c, d, e, f, n, o, p, q, r int64
	g = m.G0
	a = g - 144
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = *(*int32)(unsafe.Add(b, _consts[90]))
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[90])) = 1
	d = 4679812858396016640
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	Fn1777(m, a+128, a+48)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4645322278144311296
	j = Fn1864(m)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+80)) = base.F64_convert_i32_u(j)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
	n = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = r
	Fn1541(m, a+64, a+32, a+16, a, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = a + 144
	return 73872
a:
	return 0
}
func Fn1873(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, I, b, J, l, n, j, e, K, L, N, O, c, P, f, o int32
	var p, Q, q, R, r, s, S, g, T, t, u, k, h, U, V, W int32
	var X, d, Y, v, i, w, Z, x, y, aa, z, A, B, ab, C int32
	var D, E, F, ac, G, ad int64
	var ae float64
	H = 0
	I = m.G0
	b = I - 48
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[14]))))
	j = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	if uint32(K) <= uint32(e) {
		O = Fn3716(m, n, 37)
		a = m.M
		c = O
	} else {
		*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))) = e + n
		L = *(*int32)(unsafe.Add(a, _consts[17]))
		N = 37
		*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(e)>>4)))) = uint8(N)
		c = e
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(P+c))) = H
	f = c + 32
	o = 0
	for {
		p = 0
		Q = *(*int32)(unsafe.Add(a, _consts[1]))
		q = Q + f
		*(*uint8)(unsafe.Add(a, uint32(q+-16))) = uint8(p)
		D = 0
		*(*int64)(unsafe.Add(a, uint32(q+-24))) = D
		R = *(*int32)(unsafe.Add(a, _consts[1]))
		r = R + f
		*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(p)
		*(*int64)(unsafe.Add(a, uint32(r+-8))) = D
		s = o + 2
		if 2 != s {
			f = f + 32
			o = s
			continue
		}
		break
		break
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(S+c)+4)) = 2
	g = J + c
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = ae
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < 3 {
	} else {
		Fn3743(m, c)
		a = m.M
	}
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	t = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[14]))))
	k = t * 12
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	U = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	if uint32(U) <= uint32(h) {
		X = Fn3716(m, u, 72)
		a = m.M
		d = X
	} else {
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15]))) = h + u
		V = *(*int32)(unsafe.Add(a, _consts[17]))
		W = 72
		*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(h)>>4)))) = uint8(W)
		d = h
	}
	Y = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	i = v + d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	w = d + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	base.MemoryFill(m, v+w, int32(0), int32(32))
	Z = 0
	x = *(*int32)(unsafe.Add(a, _consts[91]))
	y = Fn3694(m, Z, 6)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	z = y + aa
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(z))) = x + 2
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(y)
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	A = 0
	Fn3791(m, d, A, b+16)
	a = m.M
	B = Fn3694(m, A, 6)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	C = B + ab
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C))) = x + 3
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(B)
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	ad = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	Fn3791(m, d, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 48
	return
}
func Fn1880(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, h, i, j, k, d, l, n int32
	var e, o, p, q, r, s, t, u int64
	var v, w float64
	f = m.G0
	b = f - 64
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	c = base.I32_wrap_i64(e)
	if c == 7 {
		goto c
	}
	if c != 33 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	Fn1879(m, b+48, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_ne(v, float64(0)) != 0 {
		goto b
	}
	Fn3714(m, 42, 72984)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 64
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*float64)(unsafe.Add(a, uint32(b)+32))
	d = k + base.I32_trunc_sat_f64_u(w)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	n = l | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(n)
	goto b
d:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn1777(m, b+32, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if j != 7 {
		goto b
	}
	goto c
a:
	return
}
func Fn1883(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, d, i, j, k, l, n, o int32
	var p, q, e, r, s, t, u, v, w int64
	var f, g, x, c float64
	h = m.G0
	b = h - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 7 {
		goto b
	}
	if d != 33 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn1827(m, b+48, b+32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if 1 < uint64(e+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+48))
	g = float64(0)
	c = base.F64_convert_i32_u(base.F64_gt(f, g) | base.F64_lt(f, g) ^ 1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 64
	return
b:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(x))+4)))
	c = base.F64_convert_i32_u(o & 1)
	goto a
d:
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn1777(m, b+48, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 7 {
		c = float64(0)
		goto a
	}
	goto b
c:
	return
e:
	if base.B2i32(e == 0) != 0 {
		c = base.F64_convert_i32_u(int32(1))
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	j = Fn3700(m, b+16)
	a = m.M
	c = base.F64_convert_i32_u(base.B2i32(j == 0))
	goto a
}
func Fn1914(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, c, d, k, l, n int32
	var e, f, o float64
	var p, q, g, r, s, t, h int64
	i = m.G0
	b = i - 80
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = j + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	e = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(d) & 255
	if 1 < uint32((d+-1)&255) {
		goto c
	}
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) != 1 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 80
	return
a:
	l = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4607182418800017408
	o = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn1571(m, b+48, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	goto b
c:
	if d&255 == 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	k = Fn3700(m, b+32)
	a = m.M
	if k != 0 {
		goto b
	}
	goto a
d:
	return
}
func Fn1916(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, d int32
	var e, f, n, o int64
	var g, c, h, i, j float64
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f = e & 4294967295
	if f == 1 {
		goto b
	}
	g = float64(0)
c:
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	if f != 1 {
		goto d
	}
	if e == 1 {
		d = l1
		goto e
	}
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn1533(m, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	d = b + 16
e:
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_gt(c, float64(0)) == 0 {
		goto a
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto a
	}
	if base.F64_eq(c, base.F64_trunc(c)) != 0 {
		j = float64(1)
		goto g
	}
a:
	h = float64(0)
	if base.F64_eq(base.F64_sub(c, base.F64_trunc(c)), h) != 0 {
		goto h
	}
	i = h
i:
	j = i
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
d:
	m.G0 = b + 32
	return
b:
	g = float64(1)
	goto c
f:
	return
h:
	i = float64(1)
	goto i
}
func Fn1948(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h int32
	var e, c, i, j, k, l, n, o int64
	var p float64
	f = m.G0
	b = f - 80
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto a
	}
	if e != 7 {
		goto d
	}
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto a
	}
d:
	d = base.I32_wrap_i64(e)
	if uint32(d+-1) < 2 {
		goto b
	}
	if d == 195 {
		goto b
	}
	if d != 67 {
		goto e
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	i = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn1919(m, l0, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
f:
	m.G0 = b + 80
	return
a:
	Fn3714(m, 42, 4816)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto f
c:
	return
}
func Fn1949(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h int32
	var i, j, e float64
	var c, k, l int64
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 2 {
		goto b
	}
	if d != 34 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*int64)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(i))))
	if 18444492273895866367 < uint64(c) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = c
a:
	k = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = l
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto e
	}
	e = float64(568)
f:
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 16
	return
c:
	Fn3714(m, 42, 48272)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto g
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
	e = float64(560)
	goto f
g:
	return
}
func Fn1950(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h int32
	var i, j, e float64
	var c, k, l int64
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 2 {
		goto b
	}
	if d != 34 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*int64)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(i))))
	if 18444492273895866367 < uint64(c) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = c
a:
	k = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = l
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto e
	}
	e = float64(0)
f:
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 16
	return
c:
	Fn3714(m, 42, 50024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto g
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
	e = float64(1)
	goto f
g:
	return
}
func Fn1952(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, h, i, o, p, q, r int32
	var s, t, u, c, e, j, k, d, f float64
	var v, w, l, g int64
	n = m.G0
	b = n - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.I32_trunc_sat_f64_u(s)
	o = *(*int32)(unsafe.Add(a, uint32(h+i)))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 1 {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = t
d:
	e = float64(0)
	if base.F64_gt(c, e)|base.F64_lt(c, e) != 1 {
		d = e
		goto a
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	d = c
a:
	l = 0
	if base.F64_lt(d, float64(0)) != 0 {
		f = e
		g = l
		goto b
	}
	if base.F64_ge(d, base.F64_convert_i32_s(o)) != 0 {
		f = e
		g = l
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(base.F64_add(d, base.F64_convert_i32_u(i))))+4)))
	f = base.F64_convert_i32_u(r)
	g = 1
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 32
	return
c:
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn1524(m, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		u = *(*float64)(unsafe.Add(a, uint32(b)+16))
		c = u
		goto d
	}
	return
e:
	j = float64(0)
	k = base.F64_trunc(c)
	if base.F64_eq(k, j) != 0 {
		d = j
		goto a
	}
	d = k
	goto a
}
func Fn1971(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, c int32
	var n, o, p, q, r int64
	var f, d, g, e, h, i float64
	j = m.G0
	b = j - 32
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if n == 1 {
		c = l1
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 1 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	c = b + 16
a:
	f = *(*float64)(unsafe.Add(a, uint32(c)))
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		i = float64(32)
		goto c
	}
	d = base.F64_trunc(f)
	g = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), g)), d)
	if base.F64_lt(e, float64(0)) != 0 {
		goto d
	}
	h = e
e:
	i = base.F64_convert_i32_u(base.I32_clz(base.I32_trunc_sat_f64_u(h)))
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 32
	return
b:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn1524(m, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = b + 16
		goto a
	}
	return
d:
	h = base.F64_add(e, g)
	goto e
}
func Fn1982(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h int32
	var e, c, i, j, k, l, n, o int64
	var p float64
	f = m.G0
	b = f - 80
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto a
	}
	if e != 7 {
		goto d
	}
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto a
	}
d:
	d = base.I32_wrap_i64(e)
	if uint32(d+-1) < 2 {
		goto b
	}
	if d == 195 {
		goto b
	}
	if d != 67 {
		goto e
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	i = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn1919(m, l0, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
f:
	m.G0 = b + 80
	return
a:
	Fn3714(m, 42, 4816)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto f
c:
	return
}
func Fn1997(m *base.Module) int32 {
	a := m.M
	var h, d, g, i, j, k, l, n, o, b, p, q, e, r, s, t int32
	var u, v, w, f, c int32
	var x, y, z, A, B, C float64
	_, _, _, _, _ = h, i, l, r, u
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[92]))
	g = *(*int32)(unsafe.Add(a, _consts[93]))
	if g <= d {
		b = -1
	} else {
		x = *(*float64)(unsafe.Add(a, _consts[94]))
		if base.F64_eq(x, float64(0)) != 0 {
			l = 0
			n = *(*int32)(unsafe.Add(a, _consts[1]))
			z = *(*float64)(unsafe.Add(a, _consts[95]))
			o = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(z)+d)+4)))
			b = o
		} else {
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[1]))
			y = *(*float64)(unsafe.Add(a, _consts[95]))
			k = int32(*(*uint16)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(y)+d<<1)+4)))
			b = k
		}
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 1
	if b&-1024 != 55296 {
		c = b
	} else {
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[84]))
		if q&144 == p {
			c = b
		} else {
			e = d + 1
			if g <= e {
				c = b
			} else {
				A = *(*float64)(unsafe.Add(a, _consts[94]))
				if base.F64_eq(A, float64(0)) != 0 {
					u = 0
					v = *(*int32)(unsafe.Add(a, _consts[1]))
					C = *(*float64)(unsafe.Add(a, _consts[95]))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(C)+e)+4)))
					f = w
				} else {
					r = 0
					s = *(*int32)(unsafe.Add(a, _consts[1]))
					B = *(*float64)(unsafe.Add(a, _consts[95]))
					t = int32(*(*uint16)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(B)+e<<1)+4)))
					f = t
				}
				if f&64512 != 56320 {
					c = b
				} else {
					*(*int32)(unsafe.Add(a, _consts[96])) = 2
					c = b<<10 + f + -56613888
				}
			}
		}
	}
	return c
}
func Fn2020(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, i, j, d, u, v, k, l, w, n, x, o, e int32
	var y, f, z, g, A, B, C, p, h, q, D int32
	var E, F float64
	var c, G, H, I int64
	_, _, _ = v, x, A
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s != 28 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.I32_trunc_sat_f64_u(E)
	j = 2147483647
	if uint32(i) < uint32(j) {
		goto d
	}
	d = j
e:
	c = *(*int64)(unsafe.Add(a, uint32(t+d)))
	if 18444492273895866367 < uint64(c) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = c
a:
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 0 {
		goto g
	}
	F = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(F) == 0 {
		goto b
	}
g:
	v = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = k + d
	w = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = *(*int32)(unsafe.Add(a, _consts[97]))
	if w == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	x = 0
	o = *(*int32)(unsafe.Add(a, _consts[98]))
	e = *(*int32)(unsafe.Add(a, _consts[99]))
	y = *(*int32)(unsafe.Add(a, _consts[100]))
	if e != y {
		p = k
		h = e
		q = o
		goto h
	}
	if e != 0 {
		goto i
	}
	f = 64
j:
	*(*int32)(unsafe.Add(a, _consts[100])) = f
	z = 0
	g = Fn1433(m, o, f<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[98])) = g
	if g == z {
		goto k
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[99]))
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	p = C
	h = B
	q = g
h:
	*(*int32)(unsafe.Add(a, _consts[99])) = h + 1
	I = *(*int64)(unsafe.Add(a, uint32(p+d)))
	*(*int64)(unsafe.Add(a, uint32(q+h<<3))) = I
b:
	m.G0 = b + 16
	return
c:
	Fn3714(m, 42, 53312)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if c&4398046511104 == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	goto a
d:
	d = i
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
k:
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f = e << 1
	goto j
l:
	return
}
func Fn2038(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, j, v, w, k, l, p, q, h, e, i int32
	var x, y, z, A, B, C, D, E, F, G, r, n int64
	var d, f, H, I, J, g, K, o, c float64
	s = m.G0
	b = s - 48
	m.G0 = b
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 1 {
		j = l1
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 1 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	j = b + 32
b:
	d = *(*float64)(unsafe.Add(a, uint32(j)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C == 1 {
		k = l2
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 1 {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	k = b + 32
c:
	f = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	if base.F64_eq(f, f)&base.F64_eq(d, d) != 0 {
		goto g
	}
	c = base.F64_add(d, f)
a:
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 48
	return
e:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	Fn1524(m, b+32, b+16)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		j = b + 32
		goto b
	}
h:
	return
f:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn1524(m, b+32, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	k = b + 32
	goto c
g:
	r = base.I64_reinterpret_f64(f)
	l = base.I32_wrap_i64(int64(uint64(r) >> 32))
	p = base.I32_wrap_i64(r)
	if l+-1072693248|p == 0 {
		H = Fn1426(m, d)
		a = m.M
		c = H
		goto a
	}
	q = int32(uint32(l)>>30) & 2
	n = base.I64_reinterpret_f64(d)
	h = q | base.I32_wrap_i64(int64(uint64(n)>>63))
	e = base.I32_wrap_i64(int64(uint64(n)>>32)) & 2147483647
	if e|base.I32_wrap_i64(n) != 0 {
		goto i
	}
	switch h {
	default:
		o = d
	case 2:
		goto j
	case 3:
		goto k
	}
d:
	c = o
	goto a
i:
	i = l & 2147483647
	if i|p != 0 {
		goto l
	}
	c = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
k:
	c = float64(-3.141592653589793)
	goto a
j:
	c = float64(3.141592653589793)
	goto a
l:
	if i != 2146435072 {
		goto m
	}
	if e == 2146435072 {
		I = *(*float64)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[101])))
		c = I
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[102])))
	o = K
	goto d
m:
	if e == 2146435072 {
		goto n
	}
	if uint32(e) <= uint32(i+67108864) {
		goto o
	}
n:
	c = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
o:
	if q == 0 {
		goto p
	}
	if uint32(e+67108864) < uint32(i) {
		g = float64(0)
		goto q
	}
p:
	J = Fn1426(m, base.F64_abs(base.F64_div(d, f)))
	a = m.M
	g = J
q:
	switch h {
	default:
		o = g
		goto d
	case 1:
		goto r
	case 2:
		goto s
	case 3:
	}
	c = base.F64_add(base.F64_add(g, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
s:
	c = base.F64_sub(float64(3.141592653589793), base.F64_add(g, float64(-1.2246467991473532e-16)))
	goto a
r:
	c = base.F64_neg(g)
	goto a
}
func Fn2053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, j, t, J, ak, u, K, L, N, al, b, g, am, an, ao, v int32
	var ap, k, w, c, aq, ar, as, at, au, x, av, aw, ax, ay, O, l int32
	var y, d, az, aA, aB, aC, aD, e, h, aE, aF, aG, z, aH, n, A int32
	var f, aI, aJ, aK, aL, aM, B, aN, aO, aP, aQ, i, P, o, p, Q int32
	var R, C int32
	var aR, aS, S, D, aT, aU, T, U, E, V, F, W, X, q, Y, Z int64
	var aa, aV, aW, aX, ab, G, aY, aZ, ac, ad, H, ae, I, af, ag, r int64
	var ah, ai, aj, a0 int64
	_, _, _, _, _, _ = an, av, ay, aF, aN, aQ
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	j = s + l0
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	J = t + l1
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if J <= ak {
		C = l0
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	K = J << 1
	L = K << (uint(u) % 32)
	N = int32(int64(L) + int64(int32(12)))
	if uint32(N) < 8193 {
		goto g
	}
	al = m.G0
	b = al - 32
	m.G0 = b
	g = N
e:
	am = *(*int32)(unsafe.Add(a, _consts[52]))
	if am != 0 {
		goto h
	}
	Fn3718(m)
	a = m.M
	goto e
b:
	return C
a:
	P = 2147483647
	if uint32(i) < uint32(P) {
		goto i
	}
	o = P
j:
	p = s + o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(p))) = t
	Q = t << (uint(u&31) % 32)
	if Q == 0 {
		C = o
		goto b
	}
	R = 12
	base.MemoryCopy(m, p+R, j+R, Q)
	C = o
	goto b
g:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(L)+int64(int32(19))))>>3))+uint32(_consts[68]))))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[14]))))
	y = O * 12
	d = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	az = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	if uint32(az) <= uint32(d) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15]))) = d + l
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[17]))
	aC = 254
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(d)>>4)))) = uint8(aC)
	if l == aA {
		i = d
		goto a
	}
	base.MemoryFill(m, s+d, int32(0), l)
	i = d
	goto a
l:
	i = x
	goto a
m:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aw
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aV = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aV) >> 20)
	ax = *(*int32)(unsafe.Add(a, _consts[70]))
	ay = Fn3688(m, ax, 33562026, b)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15]))) = c + k
	ar = *(*int32)(unsafe.Add(a, _consts[17]))
	as = -2
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(c)>>4)))) = uint8(as)
	if k == 0 {
		x = c
		goto c
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, au+c, at, k)
	x = c
	goto c
h:
	an = 0
	aR = *(*int64)(unsafe.Add(a, _consts[71]))
	aS = *(*int64)(unsafe.Add(a, _consts[72]))
	S = aR + aS
	D = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	aT = *(*int64)(unsafe.Add(a, _consts[74]))
	if aT < 51 {
		F = D
		goto o
	}
	aU = *(*int64)(unsafe.Add(a, _consts[75]))
	T = aU << 1
	U = 134217728
	if T < U {
		goto p
	}
	E = U
q:
	if D < E {
		goto r
	}
	V = D
s:
	F = V
o:
	W = 134217728
	X = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(X) < uint64(W) {
		goto t
	}
	q = 0
u:
	Y = 1048576
	if uint64(Y) < uint64(q) {
		goto v
	}
	Z = Y
w:
	if uint64(q) < uint64(F) {
		goto x
	}
	aa = F
y:
	if S < aa {
		goto z
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn3737(m, S)
	a = m.M
z:
	if uint32(g) < 8193 {
		goto A
	}
	ao = Fn3738(m, g, 0)
	a = m.M
	x = ao
	goto c
p:
	E = T
	goto q
r:
	V = E
	goto s
t:
	q = int64(uint64(W-X) >> 2)
	goto u
v:
	Z = q
	goto w
x:
	aa = Z
	goto y
A:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[68]))))
	ap = Fn3736(m, v)
	a = m.M
	if ap == 0 {
		goto m
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[14]))))
	w = v * 12
	c = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15])))
	aq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
	if uint32(aq) <= uint32(c) {
		g = k
		goto e
	}
	goto n
k:
	aD = m.G0
	e = aD - 32
	m.G0 = e
	h = l
f:
	aE = *(*int32)(unsafe.Add(a, _consts[52]))
	if aE != 0 {
		goto B
	}
	Fn3718(m)
	a = m.M
	goto f
C:
	i = B
	goto a
D:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aO
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	a0 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a0) >> 20)
	aP = *(*int32)(unsafe.Add(a, _consts[70]))
	aQ = Fn3688(m, aP, 33562026, e)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = e + 32
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15]))) = f + n
	aJ = *(*int32)(unsafe.Add(a, _consts[17]))
	aK = -2
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(f)>>4)))) = uint8(aK)
	if n == 0 {
		B = f
		goto d
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aM+f, aL, n)
	B = f
	goto d
B:
	aF = 0
	aW = *(*int64)(unsafe.Add(a, _consts[71]))
	aX = *(*int64)(unsafe.Add(a, _consts[72]))
	ab = aW + aX
	G = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	aY = *(*int64)(unsafe.Add(a, _consts[74]))
	if aY < 51 {
		I = G
		goto F
	}
	aZ = *(*int64)(unsafe.Add(a, _consts[75]))
	ac = aZ << 1
	ad = 134217728
	if ac < ad {
		goto G
	}
	H = ad
H:
	if G < H {
		goto I
	}
	ae = G
J:
	I = ae
F:
	af = 134217728
	ag = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(ag) < uint64(af) {
		goto K
	}
	r = 0
L:
	ah = 1048576
	if uint64(ah) < uint64(r) {
		goto M
	}
	ai = ah
N:
	if uint64(r) < uint64(I) {
		goto O
	}
	aj = I
P:
	if ab < aj {
		goto Q
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn3737(m, ab)
	a = m.M
Q:
	if uint32(h) < 8193 {
		goto R
	}
	aG = Fn3738(m, h, 0)
	a = m.M
	B = aG
	goto d
G:
	H = ac
	goto H
I:
	ae = H
	goto J
K:
	r = int64(uint64(af-ag) >> 2)
	goto L
M:
	ai = r
	goto N
O:
	aj = ai
	goto P
R:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[68]))))
	aH = Fn3736(m, z)
	a = m.M
	if aH == 0 {
		goto D
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[14]))))
	A = z * 12
	f = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	aI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[16])))
	if uint32(aI) <= uint32(f) {
		h = n
		goto f
	}
	goto E
i:
	o = i
	goto j
}
func Fn2128(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, h, i, z, j, k, A, B, l, d, e, c, n, C, D int32
	var o, E, p, F, q, r, s, G, H, t, u, f, v, w, I, g int32
	var J, K, L int32
	var N, O, P, x int64
	_, _, _, _ = z, B, C, K
	y = m.G0
	b = y - 48
	m.G0 = b
	h = -1
	i = 0
e:
	if h == 1 {
		s = i
		goto a
	}
	z = 0
	j = *(*int32)(unsafe.Add(a, _consts[103]))
	k = j + 1
	*(*int32)(unsafe.Add(a, _consts[103])) = k
	A = *(*int32)(unsafe.Add(a, _consts[104]))
	if j < A {
		p = k
		goto b
	}
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[103]))
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	if l <= d {
		n = d
		goto f
	}
	e = d
g:
	if e != 0 {
		goto h
	}
	c = 8
i:
	if c < l {
		e = c
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = c
	n = c
f:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[105]))
	o = Fn1433(m, D, n*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[105])) = o
	if o != 0 {
		goto j
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = L + -1
	m.G0 = b + 48
	return
c:
	goto k
l:
	H = int32(m.ExcTag)
	P = int64(m.ExcVals[0])
	m.ExcPending = 0
	if H == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return
a:
	if s != 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn1599(m, b+32, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto l
	}
	goto c
b:
	F = *(*int32)(unsafe.Add(a, _consts[105]))
	q = F + p*164 + -164
	r = b + 28
	if r == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	s = 0
	goto a
j:
	E = *(*int32)(unsafe.Add(a, _consts[103]))
	p = E
	goto b
h:
	c = e << 1
	goto i
o:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	t = int32(P)
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	v = b + 28
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w == 0 {
		goto d
	}
	if v == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I == v {
		goto p
	}
	g = 0
q:
	if g != 0 {
		goto r
	}
	Fn21(m, f, u)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	h = g
	i = u
	goto e
d:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g = w
	goto q
}
func Fn2136(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, e, n, o, f, p, q, r int32
	var g, s, h, c float64
	var t, u, i, v, w, x, y, z int64
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 12 {
		goto c
	}
	g = float64(0)
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(s))+8))
	if e == l {
		c = g
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	n = Fn2111(m, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_s(n)
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	f = Fn2112(m, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == -1 {
		c = g
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+e+f<<2)))
	if q != 0 {
		goto d
	}
	h = float64(0)
e:
	c = h
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 80
	return
c:
	Fn3714(m, 42, 25320)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	h = float64(1)
	goto e
}
func Fn2173(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var j, a, f, g, c, k, l, n int32
	var o, e float64
	var h, p, d, q, r, s, t, i int64
	j = m.G0
	a = j - 144
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = 72
	o = *(*float64)(unsafe.Add(b, _consts[106]))
	f = base.I32_trunc_sat_f64_u(o)
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(f)
	e = base.F64_convert_i32_s(l1)
	if -1 < l1 {
		c = l1
		goto b
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto c
	}
	g = 0
d:
	c = g
b:
	if 2147483646 < uint32(c) {
		goto a
	}
	if base.F64_ne(e, base.F64_convert_i32_u(c)) != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[77]))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = base.F64_convert_i32_s(k)
	h = 1
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = h
	p = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	Fn3791(m, f, c, a)
	b = m.M
e:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(l0))) = i
	m.G0 = a + 144
	return
c:
	g = -1
	goto d
a:
	*(*float64)(unsafe.Add(b, uint32(a)+80)) = e
	l = *(*int32)(unsafe.Add(b, _consts[77]))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = base.F64_convert_i32_s(l)
	d = 1
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	q = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	s = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	Fn1774(m, a+96, a+48, a+32, a+16)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		goto e
	}
	return
}
func Fn2217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, e, n, o, f, p, q, r int32
	var g, s, h, c float64
	var t, u, i, v, w, x, y, z int64
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 11 {
		goto c
	}
	g = float64(0)
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(s))+8))
	if e == l {
		c = g
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	n = Fn2111(m, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_s(n)
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	f = Fn2112(m, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == -1 {
		c = g
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+e+f<<2)))
	if q != 0 {
		goto d
	}
	h = float64(0)
e:
	c = h
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 80
	return
c:
	Fn3714(m, 42, 54920)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	h = float64(1)
	goto e
}
func Fn2239(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, d, n, e, f, o, p, g, q, r, s int32
	var t, h, i, c float64
	var u, v, j, w, x, y, z, A int64
	k = m.G0
	b = k - 96
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 30 {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 11
	d = base.I32_trunc_sat_f64_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(d)
	h = float64(0)
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(e+d)+8))
	if f == n {
		c = h
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	o = Fn2111(m, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	w = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_s(o)
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	g = Fn2112(m, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == -1 {
		c = h
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+f+g<<2)))
	if r != 0 {
		goto d
	}
	i = float64(0)
e:
	c = i
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 96
	return
c:
	Fn3714(m, 42, 54968)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	i = float64(1)
	goto e
}
func Fn2249(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l int32
	var c, n, o, p, q, r, s, t, u, d int64
	var v float64
	e = m.G0
	b = e - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(f-(b+96)) < 131073 {
		goto a
	}
	Fn1437(m, b+96)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 72 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(v))))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(j)
c:
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn2476(m, b+64, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(l0))) = d
		m.G0 = b + 2144
		return
	}
b:
	return
d:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	Fn2475(m, b+80, b+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn2304(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h, i int32
	var j, k, l, n, c, d, o, p int64
	e = m.G0
	a = e - 2144
	m.G0 = a
	if 33030144 <= uint32(a+96) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(f-(a+96)) < 131073 {
		goto a
	}
	Fn1437(m, a+96)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	j = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = k
	l = *(*int64)(unsafe.Add(b, _consts[107]))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	n = *(*int64)(unsafe.Add(b, _consts[108]))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	Fn2282(m, a+80, a+48, a+32)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = 2
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	d = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	o = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = p
	Fn2387(m, l0, a+16, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 2144
		return
	}
b:
	return
}
func Fn2306(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t int64
	c = m.G0
	a = c - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(d-(a+128)) < 131073 {
		goto b
	}
	Fn1437(m, a+128)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	j = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	l = *(*int64)(unsafe.Add(b, _consts[107]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	n = *(*int64)(unsafe.Add(b, _consts[108]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = n
	Fn2282(m, a+112, a+64, a+48)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = p
	Fn3826(m, a+96, a+32, 401648, 1713536)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	Fn2294(m, a+80, a+16)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	Fn2295(m, l0, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 2176
		return
	}
a:
	return
}
func Fn2314(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t int64
	c = m.G0
	a = c - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(d-(a+128)) < 131073 {
		goto b
	}
	Fn1437(m, a+128)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	j = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	l = *(*int64)(unsafe.Add(b, _consts[107]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	n = *(*int64)(unsafe.Add(b, _consts[108]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = n
	Fn2282(m, a+112, a+64, a+48)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = p
	Fn3826(m, a+96, a+32, 401648, 1714112)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	Fn2294(m, a+80, a+16)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	Fn3826(m, l0, a, 370984, 1714184)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 2176
		return
	}
a:
	return
}
func Fn2334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var g, a, h, i, j, k int32
	var c, d, l, n, e, f, o, p, q, r int64
	g = m.G0
	a = g - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(h-(a+128)) < 131073 {
		goto a
	}
	Fn1437(m, a+128)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	d = 4692260292095115264
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	l = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = l
	Fn2333(m, a+112, a+64, a+48)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	e = 2
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	o = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	r = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	Fn2414(m, l0, a+32, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 2176
		return
	}
b:
	return
}
func Fn2339(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, c, g, q, h, r, d int32
	var i, s, j, t, e float64
	var k, f, u int64
	l = m.G0
	b = l - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+80)) < 131073 {
		goto b
	}
	Fn1437(m, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	c = p + l1
	i = *(*float64)(unsafe.Add(a, uint32(c)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if g != 0 {
		e = i
		d = g
		goto a
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		e = i
		d = g
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = s
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	Fn2485(m, b+48, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+48))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = j
	if uint32(h) < 3 {
		e = j
		d = h
		goto a
	}
	Fn3743(m, l1)
	a = m.M
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	e = t
	d = r
a:
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(d) & 255
	m.G0 = b + 2128
	return
c:
	return
}
func Fn2354(m *base.Module, l0 int32) {
	b := m.M
	var h, a, i, j, k int32
	var d, e, c, f, g int64
	h = m.G0
	a = h - 2144
	m.G0 = a
	if 33030144 <= uint32(a+96) {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+96)) < 131073 {
		goto a
	}
	Fn1437(m, a+96)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = 67
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	e = 4689992411923873792
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	f = 4689993373996548096
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	g = 4691222078240587776
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	Fn2337(m, l0, a+32, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 2144
		return
	}
b:
	return
}
func Fn2356(m *base.Module, l0 int32) {
	b := m.M
	var h, a, i, j, k int32
	var d, e, c, f, g int64
	h = m.G0
	a = h - 2144
	m.G0 = a
	if 33030144 <= uint32(a+96) {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+96)) < 131073 {
		goto a
	}
	Fn1437(m, a+96)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = 67
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	e = 4689992411923873792
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	f = 4689993373996548096
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	g = 4691270456752209920
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	Fn2337(m, l0, a+32, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 2144
		return
	}
b:
	return
}
func Fn2360(m *base.Module, l0 int32) {
	b := m.M
	var h, a, i, j, k int32
	var d, e, c, f, g int64
	h = m.G0
	a = h - 2144
	m.G0 = a
	if 33030144 <= uint32(a+96) {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+96)) < 131073 {
		goto a
	}
	Fn1437(m, a+96)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = 67
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	e = 4689992411923873792
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	f = 4689993373996548096
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	g = 4691788464167845888
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	Fn2337(m, l0, a+32, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 2144
		return
	}
b:
	return
}
func Fn2361(m *base.Module, l0 int32) {
	b := m.M
	var h, a, i, j, k int32
	var d, e, c, f, g int64
	h = m.G0
	a = h - 2144
	m.G0 = a
	if 33030144 <= uint32(a+96) {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+96)) < 131073 {
		goto a
	}
	Fn1437(m, a+96)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = 67
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	e = 4689992411923873792
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	f = 4689993373996548096
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	g = 4692004655641657344
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	Fn2337(m, l0, a+32, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 2144
		return
	}
b:
	return
}
func Fn2425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, c, L, g, l, d, n, N, e, s, t, o, O, u, v, w int32
	var p, x, f, y, P, z, h, q, A, B, Q, C, D, E, R, b int32
	var S, F, r, i, T, j, k, U, G, V, W, H int32
	var I, J int64
	_ = K
	switch l0 + 2 {
	case 0, 1:
		goto c
	default:
	}
	if l1 == 0 {
		goto c
	}
	K = 0
	c = *(*int32)(unsafe.Add(a, _consts[109]))
	L = *(*int32)(unsafe.Add(a, _consts[110]))
	if c != L {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[111]))
	if c != 0 {
		goto g
	}
	l = 4
h:
	I = base.I64_extend_i32_u(int32(8)) * base.I64_extend_i32_u(l)
	if base.I32_wrap_i64(int64(uint64(I)>>32)) != 0 {
		goto i
	}
	d = base.I32_wrap_i64(I)
	n = Fn1431(m, d+16, 4)
	a = m.M
	if n != 0 {
		goto j
	}
i:
	N = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = 48
	f = N
a:
	if f != 0 {
		goto k
	}
	return -1
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = l1
b:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch S + -46 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
n:
	r = 0
o:
	i = r + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	if T != 0 {
		r = i
		goto o
	}
	j = Fn1430(m, i)
	a = m.M
	if j == 0 {
		goto e
	}
	if i == 0 {
		goto e
	}
	k = 0
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b+k))))
	*(*uint8)(unsafe.Add(a, uint32(j+k))) = uint8(U)
	G = k + 1
	if uint32(G) < uint32(i) {
		k = G
		goto p
	}
e:
	if j != 0 {
		goto q
	}
	return -1
k:
	y = c << 3
	if y == 0 {
		goto r
	}
	base.MemoryCopy(m, f, g, y)
r:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = l
	*(*int32)(unsafe.Add(a, _consts[111])) = f
	if g == P {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(g+-8)))
	z = int32(1) << (uint(base.I32_wrap_i64(J)) % 32)
	h = g - z
	q = int32(int64(base.I32_wrap_i64(int64(uint64(J)>>5))) + int64(z))
	if 32768 < uint32(q+4) {
		goto s
	}
	A = 32 - base.I32_clz(q+3)
	B = A & 65535 << 2
	Q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(A)&65535)%64))+-4))) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[112]))) = h
t:
	goto d
g:
	l = c << 1
	goto h
j:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(d)<<5 | 4
	e = n + 16
	if d == 0 {
		f = e
		goto a
	}
	s = d & 7
	if s == 0 {
		w = e
		goto u
	}
	t = s
	o = e
v:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(O)
	u = o + 1
	v = t + -1
	if v != 0 {
		t = v
		o = u
		goto v
	}
	w = u
u:
	if uint32(d) < 8 {
		f = e
		goto a
	}
	p = w
w:
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	x = p + 8
	if x != e+d {
		p = x
		goto w
	}
	f = e
	goto a
f:
	goto t
s:
	C = 16
	D = 32 - base.I32_clz(int32(uint32(q+65543)>>(uint(C)%32))+-1)
	E = D & 65535 << 2
	R = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(D)&65535)%64))<<(uint(C)%32)+-4))) = R
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[39]))) = h
	goto f
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if F == 0 {
		b = b + 1
		goto b
	}
	if F != 47 {
		goto n
	}
	b = b + 2
	goto b
m:
	b = b + 1
	goto b
q:
	V = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = c + 1
	W = *(*int32)(unsafe.Add(a, _consts[111]))
	H = W + c<<3
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	return V
}
func Fn2428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, e, f, g, h, i, j, p, c int32
	var d, k, l, n int64
	o = m.G0
	b = o - 32
	m.G0 = b
	e = int32(uint32(l2&503316480+-33554432) >> 25)
	if 9 < uint32(e) {
		goto c
	}
	f = int32(1) << (uint(e) % 32)
	if f&642 != 0 {
		goto d
	}
	if f&9 != 0 {
		l = -4211012
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[41])) = 28
	c = -1
a:
	m.G0 = b + 32
	return c
b:
	g = Fn1646(m, l0, b+8)
	a = m.M
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = g
	c = -1
	goto a
d:
	if l2&67108864 != 0 {
		goto f
	}
	d = -4211012
g:
	if l2&268435456 != 0 {
		goto h
	}
	k = d
i:
	l = k
	goto b
f:
	d = -4194626
	goto g
h:
	k = d | 4194625
	goto i
e:
	h = -1
	i = 4095
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	j = Fn1653(m, l0, int32(uint32(l2^h)>>24)&1, l1, int32(uint32(l2)>>12)&i, n&l, n, l2&i, b+4)
	a = m.M
	if j != 0 {
		*(*int32)(unsafe.Add(a, _consts[41])) = j
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = p
	goto a
}
func Fn2431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, c, e, d, j, f, b int32
	var g, h int64
	i = m.G0
	c = i - 32
	m.G0 = c
	switch l1 + -1 {
	case 0:
		b = l1
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 28
b:
	b = -1
a:
	m.G0 = c + 32
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 4
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = Fn1647(m, l0, j&4095)
	a = m.M
	if f != 0 {
		goto f
	}
	b = 0
	goto a
d:
	e = Fn1646(m, l0, c+8)
	a = m.M
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = e
	goto b
c:
	b = 0
	goto a
g:
	g = *(*int64)(unsafe.Add(a, uint32(c)+16))
	h = g & 64
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if g&16386 == 0 {
		goto h
	}
	if h == 0 {
		goto i
	}
	b = d | 335544320
	goto a
h:
	if h == 0 {
		goto j
	}
	b = d | 268435456
	goto a
i:
	b = d | 67108864
	goto a
j:
	b = d | 134217728
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[41])) = f
	goto b
}
func Fn2436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, p, b, q, G, r, s, H, I, f, t, J, j, u, c, d int32
	var k, v, w, K, L, e, N, x, g, O, y, z, A, B, P, C int32
	var Q, l, R, h, D, E, S, i, n, T, o int32
	F = m.G0
	p = 16
	b = F - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = G - q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = 2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = m.G0
	f = I - p
	m.G0 = f
	t = Fn1652(m, H, b, s, f+12)
	a = m.M
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = t
	j = -1
e:
	m.G0 = f + 16
	u = r + l2
	if j == u {
		goto a
	}
	c = j
	d = b
	k = s
	v = u
f:
	if -1 < c {
		goto g
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = K | 32
	if k == 2 {
		o = w
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = l2 - L
b:
	m.G0 = b + 16
	return o
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n + T
	o = l2
	goto b
d:
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = J
	goto e
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = base.B2i32(uint32(e) < uint32(c))
	if uint32(e) < uint32(c) {
		goto h
	}
	x = 0
i:
	g = d + x
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(e) < uint32(c) {
		goto j
	}
	y = 0
k:
	z = c - y
	*(*int32)(unsafe.Add(a, uint32(g))) = O + z
	if uint32(e) < uint32(c) {
		goto l
	}
	A = 4
m:
	B = d + A
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = P - z
	C = v - c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = k - N
	R = m.G0
	h = R - 16
	m.G0 = h
	D = -1
	if D < l {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 28
	i = D
c:
	m.G0 = h + 16
	if C != i {
		c = i
		d = g
		k = l
		v = C
		goto f
	}
	goto a
h:
	x = 8
	goto i
j:
	y = e
	goto k
l:
	A = 12
	goto m
n:
	E = Fn1652(m, Q, g, l, h+12)
	a = m.M
	if E != 0 {
		*(*int32)(unsafe.Add(a, _consts[41])) = E
		i = -1
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = S
	goto c
}
func Fn2439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, v, b, g, k, l, n, w, e, o, x, p, y, c, h, q int32
	var z, r, d, s, A, t, u, f, B, C, i int32
	j = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = l2 - base.B2i32(g != j)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l == j {
		y = m.G0
		c = y - 16
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
		h = Fn1650(m, n, c+8, 1, c+4)
		a = m.M
		if h == 0 {
			z = *(*int32)(unsafe.Add(a, uint32(c)+4))
			r = z
		} else {
			if h == 76 {
				q = 8
			} else {
				q = h
			}
			*(*int32)(unsafe.Add(a, _consts[41])) = q
			r = -1
		}
		m.G0 = c + 16
		d = r
	} else {
		w = m.G0
		e = w - 16
		m.G0 = e
		o = Fn1650(m, n, b, 2, e+12)
		a = m.M
		if o == 0 {
			x = *(*int32)(unsafe.Add(a, uint32(e)+12))
			p = x
		} else {
			*(*int32)(unsafe.Add(a, _consts[41])) = o
			p = -1
		}
		m.G0 = e + 16
		d = p
	}
	s = 0
	if s < d {
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(u) < uint32(d) {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f + (d - u)
			B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			if B == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 1
				C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				*(*uint8)(unsafe.Add(a, uint32(l1+l2+-1))) = uint8(C)
			}
			i = l2
		} else {
			i = d
		}
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(l0)))
		if d != 0 {
			t = 32
		} else {
			t = 16
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = A | t
		i = s
	}
	m.G0 = b + 16
	return i
}
func Fn2449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, g, d, v, l, n, h, w, E, x, e, o, b, F, i int32
	var j, p, G, H, y, k, z, A, I, B, q, r, s, C, f, D int32
	var J, t int32
	if 1 < l1 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = u + -1 | u
	if l1 == 1 {
		D = l0
		goto d
	}
	return 0
b:
	return t
d:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(J)
	t = l0
	goto b
h:
	c = l1 + -1
	g = l0
i:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == v {
		y = c
		k = g
		goto e
	}
	l = v - d
	n = 0
	if l == n {
		e = n
		goto c
	}
	h = d
	w = l
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if E == 10 {
		goto k
	}
	x = w + -1
	if x == 0 {
		e = n
		goto c
	}
	h = h + 1
	w = x
	goto j
a:
	if l0 != 0 {
		D = f
		goto d
	}
	return 0
l:
	f = s
	goto a
f:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(r)
	s = q + 1
	if r&255 == 10 {
		f = s
		goto a
	}
	C = B + -1
	if C != 0 {
		c = C
		g = s
		goto i
	}
	goto l
e:
	z = Fn2448(m, l2)
	a = m.M
	if -1 < z {
		B = y
		q = k
		r = z
		goto f
	}
	A = 0
	if k == l0 {
		t = A
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if I&16 == 0 {
		t = A
		goto b
	}
	f = k
	goto a
g:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = F + b
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i
	j = g + b
	if e != 0 {
		f = j
		goto a
	}
	p = c - b
	if p == 0 {
		f = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == G {
		y = p
		k = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	B = p
	q = j
	r = H
	goto f
m:
	if e != 0 {
		goto n
	}
	o = l
o:
	if uint32(o) < uint32(c) {
		goto p
	}
	b = c
q:
	if b == 0 {
		goto g
	}
	base.MemoryCopy(m, g, d, b)
	goto g
c:
	goto m
k:
	e = h
	goto c
n:
	o = e - d + 1
	goto o
p:
	b = o
	goto q
}
func Fn2451(m *base.Module, l0 int32) int32 {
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
	d = Fn2448(m, l0)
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
func Fn2473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, g, s, e, h, i, t, u int32
	var c float64
	var j, k, l, n, o, f, d, v, w, x, y int64
	p = m.G0
	b = p - 80
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q != 33 {
		goto e
	}
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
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
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	Fn2523(m, l0, b+40, b+24, b+8, 1, b+72)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	m.G0 = b + 80
	return
e:
	Fn3714(m, 42, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto b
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
	goto b
g:
	n = 9221120237041090560
	goto h
d:
	r = 0
	g = Fn3694(m, r, 4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	e = g + s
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
c:
	return
}
func Fn2475(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, o, B, C, D, p, q, E, r, f, F, g, h int32
	var s, d, t, u, e, k, G, l, n, H, v, w, I int32
	var x, J, K, L, N, O int64
	var P, Q, i, R, j, c float64
	y = m.G0
	b = y - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+32)) < 131073 {
		goto c
	}
	Fn1437(m, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
c:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 72 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(P))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(C)
e:
	m.G0 = b + 2080
	return
d:
	return
i:
	if o&64 == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(Q))))
	if p != -1 {
		w = p
		goto k
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	q = b + 16
	i = float64(0)
	E = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*float64)(unsafe.Add(a, uint32(q)))
	f = r + base.I32_trunc_sat_f64_u(R)
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = *(*int32)(unsafe.Add(a, uint32(r+(F-g)+-4)))
	if h < E {
		c = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < s {
		n = s
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(q)+8))
	d = base.I32_wrap_i64(L)
	if 83 <= d {
		goto l
	}
	e = 1
b:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if -1 < k {
		goto m
	}
	if h < g {
		c = i
		goto a
	}
	j = base.F64_floor(base.F64_div(base.F64_convert_i32_s(h-g), base.F64_convert_i32_u(e)))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto g
	}
	l = base.I32_trunc_sat_f64_s(j)
n:
	if l < 0 {
		c = i
		goto a
	}
	n = l
f:
	c = base.F64_convert_i32_u(n)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto h
	}
	v = base.I32_trunc_sat_f64_s(c)
o:
	w = v
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(w)
	goto e
j:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	Fn3826(m, l0, b, 352, 1722472)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	goto e
l:
	if !(85 <= uint32(d)) {
		e = 2
		goto b
	}
	if !(87 <= uint32(d)) {
		e = 4
		goto b
	}
	if d == 90 {
		goto p
	}
	t = 8
q:
	if d == 89 {
		goto r
	}
	u = t
s:
	e = u
	goto b
p:
	t = 4
	goto q
r:
	u = 2
	goto s
g:
	G = Fn3703(m, j)
	a = m.M
	l = G
	goto n
m:
	if k*e+g <= h {
		n = k
		goto f
	}
	c = i
	goto a
h:
	H = Fn3703(m, c)
	a = m.M
	v = H
	goto o
}
func Fn2891(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 176
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn280(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn2904(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s int64
	f = m.G0
	b = f - 128
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn849(m, l0, b+80, h, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 128
	return
}
func Fn3004(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 144
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn1012(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn3005(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 144
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn1085(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn3006(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s int64
	f = m.G0
	b = f - 128
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn1225(m, l0, b+80, h, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 128
	return
}
func Fn3017(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 144
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn511(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn3053(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 144
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn990(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn3069(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 176
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn358(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn3070(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 144
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn360(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn3071(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s int64
	f = m.G0
	b = f - 128
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn1297(m, l0, b+80, h, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 128
	return
}
func Fn3090(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s int64
	f = m.G0
	b = f - 128
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn1388(m, l0, b+80, h, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 128
	return
}
func Fn3091(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 144
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn1389(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn3092(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 176
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn1390(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn3093(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 144
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn1263(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn3097(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 144
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn1392(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn3110(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 144
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn296(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn3120(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 144
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn904(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn3145(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 144
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn374(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn3146(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 144
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn375(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn3148(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 176
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn607(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn3166(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 176
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn1205(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn3185(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s int64
	f = m.G0
	b = f - 128
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn501(m, l0, b+80, h, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 128
	return
}
func Fn3324(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 144
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn878(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn3666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, p, i, u, q, v, r, d, w, x, j, y, c, z int32
	var s, e, A, t, B, f, b, g, h, C, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l != 0 {
		r = l
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = o + -1 | o
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p&8 == n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p | 32
	q = -1
e:
	if q != 0 {
		k = n
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	r = v
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(l1) <= uint32(r-d) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, l1)
	a = m.M
	return x
a:
	return k
d:
	*(*int64)(unsafe.Add(a, uint32(l2)+4)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = i + u
	q = 0
	goto e
f:
	j = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	if y < j {
		f = l0
		b = l1
		g = d
		h = j
		goto b
	}
	if l1 == 0 {
		f = l0
		b = l1
		g = d
		h = j
		goto b
	}
	c = 0
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1+c+-1))))
	if z == 10 {
		goto h
	}
	s = c + -1
	if l1+s != 0 {
		c = s
		goto g
	}
	f = l0
	b = l1
	g = d
	h = 0
b:
	if b == 0 {
		goto i
	}
	base.MemoryCopy(m, g, f, b)
i:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = C + b
	k = h + b
	goto a
h:
	e = l1 + c
	A = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	t = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, e)
	a = m.M
	if uint32(t) < uint32(e) {
		k = t
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	f = e + l0
	b = 0 - c
	g = B
	h = e
	goto b
}
func Fn3667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, n, o, p, k, x, q, y, r, f, z, A, s, t, B int32
	var d, C, u, g, D, v, E, h, c, i, j, F, e, w, G int32
	b = l2 * l1
	l = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if l != 0 {
		r = l
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = o + -1 | o
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if p&8 == n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = p | 32
	q = -1
e:
	if q != 0 {
		e = n
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	r = y
c:
	f = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(b) <= uint32(r-f) {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, b)
	a = m.M
	e = A
a:
	if e != b {
		goto g
	}
	if l1 != 0 {
		goto h
	}
	w = 0
i:
	return w
d:
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = k
	x = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = k + x
	q = 0
	goto e
f:
	s = 0
	if b != 0 {
		goto j
	}
	h = l0
	c = b
	i = f
	j = s
b:
	if c == 0 {
		goto k
	}
	base.MemoryCopy(m, i, h, c)
k:
	F = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = F + c
	e = j + c
	goto a
j:
	t = 0
	B = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	if !(t <= B) {
		h = l0
		c = b
		i = f
		j = s
		goto b
	}
	d = t
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b+d+-1))))
	if C == 10 {
		goto m
	}
	u = d + -1
	if b+u != 0 {
		d = u
		goto l
	}
	h = l0
	c = b
	i = f
	j = 0
	goto b
m:
	g = b + d
	D = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	v = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, g)
	a = m.M
	if uint32(v) < uint32(g) {
		e = v
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	h = g + l0
	c = 0 - d
	i = E
	j = g
	goto b
g:
	G = base.I32_div_u_s(e, l1)
	return G
h:
	w = l2
	goto i
}
func Fn3693(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, g, h, i, j int64
	var b, q, k float64
	var r, l, n, c, s, t, u, d, v, e, o, p int32
	_ = r
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	g = f + -1
	if 3 < uint64(g) {
		goto a
	}
	switch base.I32_wrap_i64(g) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto d
	}
	h = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 18444492273895866367 < uint64(h) {
		goto e
	}
	i = h
f:
	return i
b:
	return f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
a:
	q = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = q
	goto b
d:
	b = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ge(b, float64(0)) == 0 {
		goto g
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		k = b
		goto b
	}
g:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	p = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
h:
	return base.I64_extend_i32_u(p) | -2212217395085312
e:
	i = 9221120237041090560
	goto f
c:
	r = 0
	l = 4
	n = int32(*(*uint16)(unsafe.Add(a, _consts[14])))
	c = *(*int32)(unsafe.Add(a, _consts[15]))
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	if uint32(s) <= uint32(c) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = c + n
	t = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(t+int32(uint32(c)>>4)))) = uint8(l)
	d = c
j:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + v
	j = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = base.F64_lt(b, float64(0))
	if uint64(j) < 4294967296 {
		goto k
	}
	o = 2
l:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	p = d
	goto h
i:
	u = Fn3716(m, n, l)
	a = m.M
	d = u
	goto j
k:
	o = 1
	goto l
}
func Fn3710(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var w, b, g, j, x, k, l, n, o, p, d, q, e, y, r, s int32
	var z, A, B, C, h, t, c, u, i, v, f, D int32
	var E float64
	w = m.G0
	b = w - 32
	m.G0 = b
	E = Fn3708(m, l0, b)
	a = m.M
	g = base.I32_trunc_sat_f64_s(base.F64_div(E, float64(60000)))
	if g < 0 {
		goto b
	}
	j = 43
c:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(j)
	x = 10272
	*(*uint16)(unsafe.Add(a, uint32(l1)+5)) = uint16(x)
	k = g >> 31
	l = g ^ k - k
	n = 60
	o = base.I32_div_u_s(l, n)
	p = base.I32_rem_u_s(o, int32(100))
	d = 10
	q = base.I32_div_u_s(p, d)
	e = 48
	y = q | e
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(y)
	r = l - o*n
	s = base.I32_div_u_s(r&255, d)
	z = s | e
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(z)
	A = p - q*d | e
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(A)
	B = r - s*d | e
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if C != 0 {
		goto d
	}
	h = 33561827
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if t != 0 {
		goto f
	}
	f = 7
a:
	D = 41
	*(*uint8)(unsafe.Add(a, uint32(l1+f))) = uint8(D)
	m.G0 = b + 32
	return f + 1
b:
	j = 45
	goto c
f:
	c = 7
	u = t
g:
	*(*uint8)(unsafe.Add(a, uint32(l1+c))) = uint8(u)
	i = c + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h+c+-6))))
	if v == 0 {
		f = i
		goto a
	}
	if uint32(c) < 45 {
		c = i
		u = v
		goto g
	}
	f = i
	goto a
d:
	h = b
	goto e
}
func Fn3726(m *base.Module, l0 float64, l1 int32) {
	a := m.M
	var h, c, g, i, d, e, b, j, k, l, f int32
	var n float64
	_ = i
	h = *(*int32)(unsafe.Add(a, _consts[113]))
	if h == 0 {
		Fn3729(m, l0, l1)
		a = m.M
		return
	}
	c = base.I32_trunc_sat_f64_s(l0)
	if c != 0 {
		goto b
	}
	if l1 != 4 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, _consts[52]))
	if l1&-129 != 67 {
		goto c
	}
	if uint32(c) < uint32(g) {
		goto a
	}
c:
	if c < 1 {
		goto d
	}
	if !(uint32(c) < uint32(g)) {
	}
d:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[65]))
	e = *(*int32)(unsafe.Add(a, _consts[64]))
	if e != 16 {
		goto e
	}
	b = d << 4
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = l1
	n = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l0
	*(*int32)(unsafe.Add(a, _consts[65])) = (d + 1) & 15
	Fn3729(m, n, k)
	a = m.M
	return
a:
	return
e:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = e + 1
	f = (d + e) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114]))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67]))) = l1
	*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[66]))) = l0
	goto a
}
func Fn3727(m *base.Module) {
	a := m.M
	var w, c, x, h, i, y, b, j, z, A, f, B, C, D, E, F int32
	var k, G, H, l, I, e, g, J, n, o, p, K, q, L, r, N int32
	var O, P, s, Q, t, u, R int32
	var d, S, v int64
	var T, U float64
	_, _, _ = B, K, Q
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	x = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(x) <= uint32(c+8) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = c + 8
d:
	h = *(*int32)(unsafe.Add(a, _consts[103]))
	if h < 1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[105]))
	Fn3781(m, i, i+h*164)
	a = m.M
e:
	y = m.G0
	b = y - 16
	m.G0 = b
	d = *(*int64)(unsafe.Add(a, _consts[116]))
	if uint64(d) < 18444492273895866368 {
		goto b
	}
	if d&4398046511104 == 0 {
		goto f
	}
	Fn3695(m, b, d)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = S
g:
	j = base.I32_wrap_i64(v)
	if uint32(j) < 3 {
		goto b
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)))
	Fn3726(m, T, j)
	a = m.M
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[117]))
	if A == z {
		goto h
	}
	f = 0
i:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[118]))
	D = *(*int32)(unsafe.Add(a, _consts[119]))
	E = *(*int32)(unsafe.Add(a, _consts[120]))
	F = *(*int32)(unsafe.Add(a, uint32(C+(D+-1)&(f+E)<<2)))
	Fn3756(m, F)
	a = m.M
	k = f + 1
	G = *(*int32)(unsafe.Add(a, _consts[117]))
	if uint32(k) < uint32(G) {
		f = k
		goto i
	}
h:
	m.G0 = b + 16
	H = 0
	l = *(*int32)(unsafe.Add(a, _consts[121]))
	if l == H {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	e = l
j:
	g = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if g == 0 {
		n = e
		goto k
	}
	J = Fn3749(m, g)
	a = m.M
	if J == 0 {
		goto l
	}
	n = I + g
k:
	Fn3835(m, n)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if o != 0 {
		e = o
		goto j
	}
a:
	p = *(*int32)(unsafe.Add(a, _consts[62]))
	if p < 1 {
		goto m
	}
	K = 0
	q = p + -1
	*(*int32)(unsafe.Add(a, _consts[62])) = q
	L = *(*int32)(unsafe.Add(a, _consts[63]))
	r = L + q<<3
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	O = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn3728(m, N, O)
	a = m.M
	goto a
f:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	v = int64(uint64(d)>>43) & 255
	goto g
c:
	m.G0 = c + 16
	return
m:
	P = 0
	s = *(*int32)(unsafe.Add(a, _consts[64]))
	if s == P {
		goto c
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = s + -1
	t = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = (t + 1) & 15
	u = t << 4
	U = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[66])))
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[67])))
	Fn3729(m, U, R)
	a = m.M
	goto a
	goto c
}
func Fn3734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, s, t, c, i, j, k, e, u, v, b, l, n, f, o int32
	var p, d int32
	var w, q, x, y, r int64
	g = int32(uint32(l0) >> 4)
	h = l1 << 1
	if 23 < uint32(l1+-32) {
		goto b
	}
	if uint32(l3) <= uint32(l2) {
		d = l2
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))))
	t = *(*int32)(unsafe.Add(a, _consts[122]))
	c = l2
c:
	i = g + c
	j = 1
	k = int32(uint32(i) >> (uint(j) % 32))
	w = *(*int64)(unsafe.Add(a, uint32(t+k&2147483392+k&224)))
	if base.I32_wrap_i64(int64(uint64(w)>>(uint(base.I64_extend_i32_u(i))%64)))&j == l4 {
		d = c
		goto a
	}
	e = c + int32(uint32(s)>>4)
	if uint32(e) < uint32(l3) {
		c = e
		goto c
	}
	d = e
a:
	return d
b:
	if !(uint32(l2) < uint32(l3)) {
		return l3
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[123]))))
	if l4 != 0 {
		goto d
	}
	q = -1
e:
	v = *(*int32)(unsafe.Add(a, _consts[122]))
	b = l2 & -64
	l = l2
f:
	x = *(*int64)(unsafe.Add(a, uint32(u<<3+34152224+int32(uint32(b)>>3))))
	n = int32(uint32(g+b) >> 1)
	y = *(*int64)(unsafe.Add(a, uint32(v+n&2147483392+n&224)))
	r = x & (int64(-1) << (uint(base.I64_extend_i32_u(l)) % 64)) & (y ^ q)
	if r != 0 {
		goto g
	}
	f = b + 64
	if uint32(f) < uint32(l3) {
		b = f
		l = f
		goto f
	}
	return l3
d:
	q = 0
	goto e
g:
	o = base.I32_wrap_i64(base.I64_ctz(r)) + b
	if uint32(o) < uint32(l3) {
		goto h
	}
	p = l3
i:
	d = p
	goto a
h:
	p = o
	goto i
}
func Fn3740(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, e, l, f, g, n, o, p, h, i, q, c, r, s, t int32
	var d, u, v, j, w, x int32
	var y, z int64
	b = l1
	if l0 == 0 {
		goto a
	}
	k = 0
	e = *(*int32)(unsafe.Add(a, _consts[52]))
	if e == k {
		goto a
	}
	if uint32(l0) < uint32(e) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[122]))
	f = int32(uint32(l0) >> 5)
	g = l + f&134217472 + f&224
	y = *(*int64)(unsafe.Add(a, uint32(g)))
	z = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if y&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&(z^-1) == 0 {
		goto d
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[124]))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(n+int32(uint32(l0)>>9)))) = uint8(o)
d:
	if b < 1 {
		goto a
	}
	if uint32(b+-196) < 52 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[17]))
	h = p + int32(uint32(l0)>>4)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i == b&255 {
		goto a
	}
	if i == 246 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[125]))
	c = int32(uint32(l0) >> 13)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+c))))
	switch r + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
b:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(b)
	goto a
f:
	if l0&8191 != 0 {
		goto a
	}
	goto b
e:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[126]))
	d = t + c*12
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if u&8 == s {
		j = c
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = v
g:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	x = base.I32_rem_u_s(l0-j<<13, w)
	if x == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3742(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, d, l, n, o, e, p, q, h, r, s, t, u, v int32
	var w, b, x, f, y, z, A, g, B, C, i, D, E, F, G int32
	_ = t
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c == j {
		goto a
	}
	if l1 < 1 {
		b = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[125]))
	d = int32(uint32(l1) >> 13)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k+d))))
	switch l + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		b = c
	}
b:
	if uint32(l0) < uint32(b) {
		goto a
	}
	if l0 < 1 {
		goto a
	}
	if b == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[125]))
	f = int32(uint32(l0) >> 13)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+f))))
	switch y + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
a:
	return
c:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	v = 250
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(l1)>>4)))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, _consts[52]))
	b = w
	goto b
f:
	if l1&8191 != 0 {
		b = c
		goto b
	}
	goto c
e:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[126]))
	e = o + d*12
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if p&8 == n {
		h = d
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = q
i:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	s = base.I32_rem_u_s(l1-h<<13, r)
	if s == 0 {
		goto c
	}
	b = c
	goto b
d:
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	G = 254
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(l0)>>4)))) = uint8(G)
	goto a
h:
	if l0&8191 != 0 {
		goto a
	}
	goto d
g:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[126]))
	g = A + f*12
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if B&8 == z {
		i = f
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	i = C
j:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	E = base.I32_rem_u_s(l0-i<<13, D)
	if E == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn3745(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, g, h, c, n, o, i, d, p, e, q, r, s, t, u, f int32
	var j, b int32
	var v, k, w int64
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = g + l0
	c = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if c < 1 {
		b = l
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[122]))
	i = int32(uint32(c) >> 5)
	v = *(*int64)(unsafe.Add(a, uint32(o+i&67108608+i&224)))
	if int64(uint64(v)>>(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&1 == 0 {
		b = n
		goto a
	}
	d = 0
	p = *(*int32)(unsafe.Add(a, _consts[125]))
	e = int32(uint32(c) >> 13)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+e))))
	switch q + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		b = d
	}
a:
	return b
b:
	if uint32(f) < 80 {
		b = d
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g+c)+19)))
	if j&224 != 160 {
		b = d
		goto a
	}
	k = base.I64_extend_i32_u(j & 31)
	w = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	b = base.B2i32(uint64(w) <= uint64(int64(1)<<(uint(k)%64))) & base.B2i32(uint64(int64(20)<<(uint(k)%64)) <= uint64(base.I64_extend_i32_u(f)))
	goto a
d:
	t = *(*int32)(unsafe.Add(a, _consts[126]))
	u = *(*int32)(unsafe.Add(a, uint32(t+e*12)+8))
	f = u << 13
	goto b
c:
	r = *(*int32)(unsafe.Add(a, _consts[126]))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r+e*12))))
	f = s
	goto b
}
func Fn3751(m *base.Module) {
	a := m.M
	var O, e, f, g, c, j, P, d, p, q, k, Q, r, s, t, l int32
	var u, b, R, v, n, w, x, y, z, A, B, C, D, h, o, E int32
	var F, S, G, H, I, T int32
	var J, i, K, L, U, V, N int64
	_ = O
	O = 0
	e = *(*int32)(unsafe.Add(a, _consts[127]))
	f = *(*int32)(unsafe.Add(a, _consts[128]))
	if f != 0 {
		goto d
	}
	g = 1024
e:
	J = base.I64_extend_i32_u(g) * base.I64_extend_i32_u(int32(8))
	if base.I32_wrap_i64(int64(uint64(J)>>32)) != 0 {
		goto f
	}
	c = base.I32_wrap_i64(J)
	j = Fn1431(m, c+16, 4)
	a = m.M
	if j != 0 {
		goto g
	}
f:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = 48
	b = P
a:
	if b == 0 {
		goto h
	}
	R = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = g
	*(*int32)(unsafe.Add(a, _consts[127])) = b
	if e == R {
		goto b
	}
	if f < 1 {
		goto i
	}
	v = g + -1
	n = 0
j:
	i = *(*int64)(unsafe.Add(a, uint32(e+n<<3)))
	if i == 0 {
		goto k
	}
	K = 33
	L = (int64(uint64(i)>>(uint(K)%64)) ^ i) * -49064778989728563
	w = v & base.I32_wrap_i64(int64(uint64(L)>>(uint(K)%64))^L)
	x = b + w<<3
	U = *(*int64)(unsafe.Add(a, uint32(x)))
	if U == 0 {
		B = x
		goto l
	}
	y = w
m:
	z = (y + 1) & v
	A = b + z<<3
	V = *(*int64)(unsafe.Add(a, uint32(A)))
	if V != 0 {
		y = z
		goto m
	}
	B = A
l:
	*(*int64)(unsafe.Add(a, uint32(B))) = i
k:
	C = n + 1
	if C != f {
		n = C
		goto j
	}
i:
	if e == 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(e+-8)))
	D = int32(1) << (uint(base.I32_wrap_i64(N)) % 32)
	h = e - D
	o = int32(int64(base.I32_wrap_i64(int64(uint64(N)>>5))) + int64(D))
	if 32768 < uint32(o+4) {
		goto n
	}
	E = 32 - base.I32_clz(o+3)
	F = E & 65535 << 2
	S = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(E)&65535)%64))+-4))) = S
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[112]))) = h
b:
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = f << 1
	goto e
g:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(c)<<5 | 4
	d = j + 16
	if c == 0 {
		b = d
		goto a
	}
	p = c & 7
	if p == 0 {
		t = d
		goto o
	}
	q = p
	k = d
p:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Q)
	r = k + 1
	s = q + -1
	if s != 0 {
		q = s
		k = r
		goto p
	}
	t = r
o:
	if uint32(c) < 8 {
		b = d
		goto a
	}
	l = t
q:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	u = l + 8
	if u != d+c {
		l = u
		goto q
	}
	b = d
	goto a
c:
	goto b
n:
	G = 16
	H = 32 - base.I32_clz(int32(uint32(o+65543)>>(uint(G)%32))+-1)
	I = H & 65535 << 2
	T = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(H)&65535)%64))<<(uint(G)%32)+-4))) = T
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[39]))) = h
	goto c
}
func Fn3758(m *base.Module) {
	a := m.M
	var z, c, d, A, h, s, B, k, l, e, C, D, E, n, F, G int32
	var o, H, I, J, K, b, t, u, p, i, L, N, O, P, Q, R int32
	var S, q, T, U, V, r, W, X, v, Y, Z, aa, ab, w, ac int32
	var f, ad, x, ae, g, af, ag, y int64
	var j, ah float64
	_, _ = B, H
	z = m.G0
	c = z - 16
	m.G0 = c
	f = *(*int64)(unsafe.Add(a, _consts[116]))
	if uint64(f) < 18444492273895866368 {
		goto b
	}
	if f&4398046511104 == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
	x = ad
h:
	d = base.I32_wrap_i64(x)
	if uint32(d) < 3 {
		goto b
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, _consts[113]))
	if A != 0 {
		goto i
	}
	Fn3729(m, j, d)
	a = m.M
b:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[117]))
	if G == F {
		goto j
	}
	o = 0
k:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[118]))
	J = *(*int32)(unsafe.Add(a, _consts[119]))
	K = *(*int32)(unsafe.Add(a, _consts[120]))
	b = *(*int32)(unsafe.Add(a, uint32(I+(J+-1)&(o+K)<<2)))
	if b < 1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[122]))
	u = int32(uint32(b) >> 5)
	ae = *(*int64)(unsafe.Add(a, uint32(t+u&67108608+u&224)))
	p = int32(uint32(b) >> 4)
	g = int64(1) << (uint(base.I64_extend_i32_u(p)) % 64)
	if ae&g == 0 {
		goto c
	}
	i = t + int32(uint32(b)>>8)&8388604<<3
	af = *(*int64)(unsafe.Add(a, uint32(i)))
	if af&g == 0 {
		goto d
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[129]))
	if N == L {
		goto l
	}
	ag = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if ag&g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = 1
l:
	y = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if y&g != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = y | g
m:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[52]))
	if R == Q {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[125]))
	q = int32(uint32(b) >> 13)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+q))))
	switch T + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	Fn3757(m, b)
	a = m.M
c:
	w = o + 1
	ac = *(*int32)(unsafe.Add(a, _consts[117]))
	if uint32(w) < uint32(ac) {
		o = w
		goto k
	}
j:
	m.G0 = c + 16
	return
g:
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	x = int64(uint64(f)>>43) & 255
	goto h
i:
	h = base.I32_trunc_sat_f64_s(j)
	if h != 0 {
		goto p
	}
	if d != 4 {
		goto e
	}
p:
	s = *(*int32)(unsafe.Add(a, _consts[52]))
	if d&-129 != 67 {
		goto q
	}
	if uint32(h) < uint32(s) {
		goto e
	}
q:
	if h < 1 {
		goto r
	}
	if !(uint32(h) < uint32(s)) {
	}
r:
	B = 0
	k = *(*int32)(unsafe.Add(a, _consts[65]))
	l = *(*int32)(unsafe.Add(a, _consts[64]))
	if l != 16 {
		goto s
	}
	e = k << 4
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114]))) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67]))) = d
	ah = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[66]))) = j
	*(*int32)(unsafe.Add(a, _consts[65])) = (k + 1) & 15
	Fn3729(m, ah, D)
	a = m.M
	goto b
e:
	goto b
s:
	E = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = l + 1
	n = (k + l) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114]))) = E
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67]))) = d
	*(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[66]))) = j
	goto e
d:
	O = *(*int32)(unsafe.Add(a, _consts[17]))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+p))))
	if P == 248 {
		goto c
	}
	goto m
f:
	aa = *(*int32)(unsafe.Add(a, _consts[17]))
	ab = 248
	*(*uint8)(unsafe.Add(a, uint32(aa+p))) = uint8(ab)
	goto a
o:
	if b&8191 != 0 {
		goto a
	}
	goto f
n:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[126]))
	r = V + q*12
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if W&8 == U {
		v = q
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)+8))
	v = X
t:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	Z = base.I32_rem_u_s(b-v<<13, Y)
	if Z == 0 {
		goto f
	}
	goto a
	goto a
}
func Fn3761(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, g, h, F, l, n, G, H, o, I, J, p, K, q, r, b int32
	var U, V, L, N, O, s, W, t, X, Y, u, v, c, Z, aa, ab int32
	var w, x, ac, y, ad, ae, z, A, d, af, ag, ah, B, ai, i, P int32
	var aj, C, D, e, ak, al, am, E, Q, R, S int32
	var j, an, k, ao, f, ap float64
	_, _, _ = Y, ae, aj
	if uint32(l2) <= uint32(l1) {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, _consts[52]))
	g = l1
f:
	h = g & 7
	F = g & -8
	l = F + 8
	if uint32(l2) < uint32(l) {
		goto g
	}
	n = l
h:
	G = n - F
	if uint32(G) <= uint32(h) {
		goto i
	}
	H = 3
	o = int32(uint32(g)>>(uint(H)%32)) * 72
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = h << (uint(H) % 32)
	p = I + l0 + h
	K = h
	q = I + (l0 + 8) + J
	r = l0 + J
j:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(p+o))))
	if uint32(b) < 3 {
		goto a
	}
	if b != 255 {
		goto k
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	L = V + o + r
	N = *(*int32)(unsafe.Add(a, uint32(L+12)))
	O = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if O == U {
		goto b
	}
	j = base.F64_convert_i32_u(O)
	s = 6
	W = *(*int32)(unsafe.Add(a, _consts[113]))
	if W != 0 {
		goto l
	}
	Fn3729(m, j, s)
	a = m.M
b:
	if N == 0 {
		goto a
	}
	k = base.F64_convert_i32_u(N)
	x = 6
	ac = *(*int32)(unsafe.Add(a, _consts[113]))
	if ac != 0 {
		goto m
	}
	Fn3729(m, k, x)
	a = m.M
a:
	Q = 1
	R = 8
	S = K + Q
	if uint32(S) < uint32(G) {
		p = p + Q
		K = S
		q = q + R
		r = r + R
		goto j
	}
i:
	if uint32(l) < uint32(l2) {
		g = n
		goto f
	}
e:
	return
g:
	n = l2
	goto h
k:
	f = *(*float64)(unsafe.Add(a, uint32(q+o)))
	if b&127 != 67 {
		goto n
	}
	if uint32(base.I32_trunc_sat_f64_u(f)) < uint32(T) {
		goto a
	}
n:
	ai = *(*int32)(unsafe.Add(a, _consts[113]))
	if ai != 0 {
		goto o
	}
	Fn3729(m, f, b)
	a = m.M
d:
	goto a
l:
	t = base.I32_trunc_sat_f64_s(j)
	if t != 0 {
		goto p
	}
q:
	goto b
p:
	X = *(*int32)(unsafe.Add(a, _consts[52]))
	if t < 1 {
		goto r
	}
	if !(uint32(t) < uint32(X)) {
	}
r:
	Y = 0
	u = *(*int32)(unsafe.Add(a, _consts[65]))
	v = *(*int32)(unsafe.Add(a, _consts[64]))
	if v == 16 {
		c = u << 4
		Z = 0
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = Z
		aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = s
		an = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
		*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = j
		*(*int32)(unsafe.Add(a, _consts[65])) = (u + 1) & 15
		Fn3729(m, an, aa)
		a = m.M
		goto b
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = v + 1
	w = (u + v) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[114]))) = ab
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[67]))) = s
	*(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[66]))) = j
	goto q
m:
	y = base.I32_trunc_sat_f64_s(k)
	if y != 0 {
		goto s
	}
t:
	goto a
s:
	ad = *(*int32)(unsafe.Add(a, _consts[52]))
	if y < 1 {
		goto u
	}
	if !(uint32(y) < uint32(ad)) {
	}
u:
	ae = 0
	z = *(*int32)(unsafe.Add(a, _consts[65]))
	A = *(*int32)(unsafe.Add(a, _consts[64]))
	if A == 16 {
		d = z << 4
		af = 0
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114]))) = af
		ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))) = x
		ao = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
		*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))) = k
		*(*int32)(unsafe.Add(a, _consts[65])) = (z + 1) & 15
		Fn3729(m, ao, ag)
		a = m.M
		goto a
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = A + 1
	B = (z + A) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[114]))) = ah
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[67]))) = x
	*(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[66]))) = k
	goto t
o:
	i = base.I32_trunc_sat_f64_s(f)
	if i != 0 {
		goto v
	}
	if b != 4 {
		goto c
	}
v:
	P = *(*int32)(unsafe.Add(a, _consts[52]))
	if b&-129 != 67 {
		goto w
	}
	if uint32(i) < uint32(P) {
		goto c
	}
w:
	if i < 1 {
		goto x
	}
	if !(uint32(i) < uint32(P)) {
	}
x:
	aj = 0
	C = *(*int32)(unsafe.Add(a, _consts[65]))
	D = *(*int32)(unsafe.Add(a, _consts[64]))
	if D != 16 {
		goto y
	}
	e = C << 4
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67]))) = b
	ap = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[66]))) = f
	*(*int32)(unsafe.Add(a, _consts[65])) = (C + 1) & 15
	Fn3729(m, ap, al)
	a = m.M
	goto d
c:
	goto d
y:
	am = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = D + 1
	E = (C + D) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[114]))) = am
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[67]))) = b
	*(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[66]))) = f
	goto c
}
func Fn3762(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, I, R, q, J, K, S, b, T, j, L, U, r, s, d, V int32
	var W, X, t, Y, u, e, Z, N, O, v, aa, w, ab, ac, x, y int32
	var f, ad, ae, af, z, A, ag, B, ah, ai, C, D, g, aj, ak, al int32
	var E, c, am, k, P, an, F, G, h, ao, ap, aq, H, Q int32
	var l, ar, n, as, o, at, p, au float64
	_, _, _, _, _ = R, U, ac, ai, an
	if uint32(l2) <= uint32(l1) {
		goto h
	}
	i = l0 + l1*20
	I = l2 - l1
i:
	R = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	J = q + i
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	S = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(K) < uint32(S) {
		u = q
		goto e
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(J+18))))
	if uint32(b) < 3 {
		u = q
		goto e
	}
	l = base.F64_convert_i32_u(K)
	T = *(*int32)(unsafe.Add(a, _consts[113]))
	if T != 0 {
		goto j
	}
	Fn3729(m, l, b)
	a = m.M
f:
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Y
e:
	e = u + i
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if Z&1 == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+12)))
	O = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if O == 0 {
		goto b
	}
	n = base.F64_convert_i32_u(O)
	v = 6
	aa = *(*int32)(unsafe.Add(a, _consts[113]))
	if aa != 0 {
		goto l
	}
	Fn3729(m, n, v)
	a = m.M
b:
	if N == 0 {
		goto a
	}
	o = base.F64_convert_i32_u(N)
	A = 6
	ag = *(*int32)(unsafe.Add(a, _consts[113]))
	if ag != 0 {
		goto m
	}
	Fn3729(m, o, A)
	a = m.M
a:
	Q = I + -1
	if Q != 0 {
		i = i + 20
		I = Q
		goto i
	}
h:
	return
j:
	j = base.I32_trunc_sat_f64_s(l)
	if j != 0 {
		goto n
	}
	if b != 4 {
		goto c
	}
n:
	L = *(*int32)(unsafe.Add(a, _consts[52]))
	if b&-129 != 67 {
		goto o
	}
	if uint32(j) < uint32(L) {
		goto c
	}
o:
	if j < 1 {
		goto p
	}
	if !(uint32(j) < uint32(L)) {
	}
p:
	U = 0
	r = *(*int32)(unsafe.Add(a, _consts[65]))
	s = *(*int32)(unsafe.Add(a, _consts[64]))
	if s != 16 {
		goto q
	}
	d = r << 4
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))) = b
	ar = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, _consts[65])) = (r + 1) & 15
	Fn3729(m, ar, W)
	a = m.M
	goto f
c:
	goto f
q:
	X = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = s + 1
	t = (r + s) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[114]))) = X
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[67]))) = b
	*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[66]))) = l
	goto c
k:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	if uint32(c) < 3 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(e+8)))
	am = *(*int32)(unsafe.Add(a, _consts[113]))
	if am != 0 {
		goto r
	}
	Fn3729(m, p, c)
	a = m.M
g:
	goto a
l:
	w = base.I32_trunc_sat_f64_s(n)
	if w != 0 {
		goto s
	}
t:
	goto b
s:
	ab = *(*int32)(unsafe.Add(a, _consts[52]))
	if w < 1 {
		goto u
	}
	if !(uint32(w) < uint32(ab)) {
	}
u:
	ac = 0
	x = *(*int32)(unsafe.Add(a, _consts[65]))
	y = *(*int32)(unsafe.Add(a, _consts[64]))
	if y == 16 {
		f = x << 4
		ad = 0
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114]))) = ad
		ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67]))) = v
		as = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
		*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[66]))) = n
		*(*int32)(unsafe.Add(a, _consts[65])) = (x + 1) & 15
		Fn3729(m, as, ae)
		a = m.M
		goto b
	}
	af = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = y + 1
	z = (x + y) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[114]))) = af
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[67]))) = v
	*(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[66]))) = n
	goto t
m:
	B = base.I32_trunc_sat_f64_s(o)
	if B != 0 {
		goto v
	}
w:
	goto a
v:
	ah = *(*int32)(unsafe.Add(a, _consts[52]))
	if B < 1 {
		goto x
	}
	if !(uint32(B) < uint32(ah)) {
	}
x:
	ai = 0
	C = *(*int32)(unsafe.Add(a, _consts[65]))
	D = *(*int32)(unsafe.Add(a, _consts[64]))
	if D == 16 {
		g = C << 4
		aj = 0
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114]))) = aj
		ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67]))) = A
		at = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
		*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[66]))) = o
		*(*int32)(unsafe.Add(a, _consts[65])) = (C + 1) & 15
		Fn3729(m, at, ak)
		a = m.M
		goto a
	}
	al = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = D + 1
	E = (C + D) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[114]))) = al
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[67]))) = A
	*(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[66]))) = o
	goto w
r:
	k = base.I32_trunc_sat_f64_s(p)
	if k != 0 {
		goto y
	}
	if c != 4 {
		goto d
	}
y:
	P = *(*int32)(unsafe.Add(a, _consts[52]))
	if c&-129 != 67 {
		goto z
	}
	if uint32(k) < uint32(P) {
		goto d
	}
z:
	if k < 1 {
		goto A
	}
	if !(uint32(k) < uint32(P)) {
	}
A:
	an = 0
	F = *(*int32)(unsafe.Add(a, _consts[65]))
	G = *(*int32)(unsafe.Add(a, _consts[64]))
	if G != 16 {
		goto B
	}
	h = F << 4
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67]))) = c
	au = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[66]))) = p
	*(*int32)(unsafe.Add(a, _consts[65])) = (F + 1) & 15
	Fn3729(m, au, ap)
	a = m.M
	goto g
d:
	goto g
B:
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = G + 1
	H = (F + G) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[114]))) = aq
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[67]))) = c
	*(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[66]))) = p
	goto d
}
func Fn3769(m *base.Module, l0 int32) {
	a := m.M
	var b, K, B, L, N, O, n, P, f, C, Q, o, p, c, R, S int32
	var T, q, U, V, W, r, X, g, D, Y, s, t, d, Z, aa, ab int32
	var u, E, F, v, ac, h, ad, ae, G, w, af, x, ag, ah, y, z int32
	var e, ai, aj, ak, A, al, H, I int32
	var am, an, i, ao, J int64
	var j, ap, k, aq, l, ar float64
	_, _, _, _, _ = L, Q, U, Y, ah
	if l0 < 1 {
		goto b
	}
	b = l0
h:
	K = *(*int32)(unsafe.Add(a, _consts[122]))
	B = int32(uint32(b) >> 5)
	am = *(*int64)(unsafe.Add(a, uint32(K+B&67108608+B&224)))
	if int64(uint64(am)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto b
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(N+b)+4))
	j = base.F64_convert_i32_u(O)
	n = 195
	P = *(*int32)(unsafe.Add(a, _consts[113]))
	if P != 0 {
		goto i
	}
	Fn3729(m, j, n)
	a = m.M
c:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(V+b)+8))
	k = base.F64_convert_i32_u(W)
	r = 195
	X = *(*int32)(unsafe.Add(a, _consts[113]))
	if X != 0 {
		goto j
	}
	Fn3729(m, k, r)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = E + b
	v = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if v < 1 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[122]))
	h = ac + int32(uint32(v)>>5)&67108832
	an = *(*int64)(unsafe.Add(a, uint32(h)))
	i = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(v)>>4))) % 64)
	if an&i == 0 {
		goto a
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[129]))
	if ae == ad {
		goto k
	}
	ao = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if ao&i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = 1
k:
	J = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if J&i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = J | i
a:
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if G == 0 {
		H = E
		goto l
	}
	l = base.F64_convert_i32_s(G)
	w = 72
	af = *(*int32)(unsafe.Add(a, _consts[113]))
	if af != 0 {
		goto m
	}
	Fn3729(m, l, w)
	a = m.M
e:
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	H = al
l:
	I = *(*int32)(unsafe.Add(a, uint32(H+b)))
	if 0 < I {
		b = I
		goto h
	}
b:
	return
i:
	f = base.I32_trunc_sat_f64_s(j)
	if f != 0 {
		goto n
	}
f:
	goto c
n:
	C = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(f) < uint32(C) {
		goto f
	}
	if f < 1 {
		goto o
	}
	if !(uint32(f) < uint32(C)) {
	}
o:
	Q = 0
	o = *(*int32)(unsafe.Add(a, _consts[65]))
	p = *(*int32)(unsafe.Add(a, _consts[64]))
	if p == 16 {
		c = o << 4
		R = 0
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = R
		S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = n
		ap = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
		*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = j
		*(*int32)(unsafe.Add(a, _consts[65])) = (o + 1) & 15
		Fn3729(m, ap, S)
		a = m.M
		goto c
	}
	T = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = p + 1
	q = (o + p) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[114]))) = T
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[67]))) = n
	*(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[66]))) = j
	goto f
j:
	g = base.I32_trunc_sat_f64_s(k)
	if g != 0 {
		goto p
	}
g:
	goto d
p:
	D = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(g) < uint32(D) {
		goto g
	}
	if g < 1 {
		goto q
	}
	if !(uint32(g) < uint32(D)) {
	}
q:
	Y = 0
	s = *(*int32)(unsafe.Add(a, _consts[65]))
	t = *(*int32)(unsafe.Add(a, _consts[64]))
	if t == 16 {
		d = s << 4
		Z = 0
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114]))) = Z
		aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))) = r
		aq = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
		*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))) = k
		*(*int32)(unsafe.Add(a, _consts[65])) = (s + 1) & 15
		Fn3729(m, aq, aa)
		a = m.M
		goto d
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = t + 1
	u = (s + t) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[114]))) = ab
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[67]))) = r
	*(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[66]))) = k
	goto g
m:
	x = base.I32_trunc_sat_f64_s(l)
	if x != 0 {
		goto r
	}
s:
	goto e
r:
	ag = *(*int32)(unsafe.Add(a, _consts[52]))
	if x < 1 {
		goto t
	}
	if !(uint32(x) < uint32(ag)) {
	}
t:
	ah = 0
	y = *(*int32)(unsafe.Add(a, _consts[65]))
	z = *(*int32)(unsafe.Add(a, _consts[64]))
	if z == 16 {
		e = y << 4
		ai = 0
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114]))) = ai
		aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67]))) = w
		ar = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
		*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[66]))) = l
		*(*int32)(unsafe.Add(a, _consts[65])) = (y + 1) & 15
		Fn3729(m, ar, aj)
		a = m.M
		goto e
	}
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = z + 1
	A = (y + z) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[114]))) = ak
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[67]))) = w
	*(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[66]))) = l
	goto s
}
func Fn3785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, C, h, i, D, E, ai, b, d, aj, ak, al, q, am, F, r int32
	var j, an, ao, G, ap, aq, ar, as, H, I, s, k, at, au, av, J int32
	var aw, c, e, ax, ay, az, t, aA, K, u, l, aB, aC, L, aD, aE int32
	var aF, aG, f, N, O, n, P, aH, v, aI, aJ int32
	var aK, aL, Q, w, aM, aN, R, S, x, T, y, U, V, o, W, X int64
	var Y, aO, aP, aQ, Z, z, aR, aS, aa, ab, A, ac, B, ad, ae, p int64
	var af, ag, ah, aT int64
	_, _, _, _, _, _, _ = ak, ap, as, ay, aD, aG, aJ
	if l0 < l1 {
		goto g
	}
	g = l0
h:
	C = 4
	if C < g {
		goto i
	}
	h = C
j:
	if 16777217 <= g {
		goto k
	}
	i = h << 3
	D = i + 16
	if uint32(D) < 8193 {
		goto l
	}
	E = 72
	ai = m.G0
	b = ai - 32
	m.G0 = b
	d = D
b:
	aj = *(*int32)(unsafe.Add(a, _consts[52]))
	if aj != 0 {
		goto m
	}
	Fn3718(m)
	a = m.M
	goto b
g:
	g = l1
	goto h
i:
	h = g
	goto j
k:
	aH = m.G0
	v = aH - 16
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(h)
	aI = *(*int32)(unsafe.Add(a, _consts[70]))
	aJ = Fn3688(m, aI, 33562151, v)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	n = O + f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = h
	P = f + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(n))) = l0
	if i == N {
		goto n
	}
	base.MemoryFill(m, O+P, int32(0), i)
n:
	return f
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+23)>>3))+uint32(_consts[68]))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[14]))))
	s = H * 12
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[16])))
	if uint32(at) <= uint32(k) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15]))) = k + I
	au = *(*int32)(unsafe.Add(a, _consts[17]))
	av = 72
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(k)>>4)))) = uint8(av)
	f = k
	goto a
p:
	f = G
	goto a
q:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aq
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aO = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aO) >> 20)
	ar = *(*int32)(unsafe.Add(a, _consts[70]))
	as = Fn3688(m, ar, 33562026, b)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15]))) = j + F
	ao = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(j)>>4)))) = uint8(E)
	G = j
	goto c
m:
	ak = 0
	aK = *(*int64)(unsafe.Add(a, _consts[71]))
	aL = *(*int64)(unsafe.Add(a, _consts[72]))
	Q = aK + aL
	w = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	aM = *(*int64)(unsafe.Add(a, _consts[74]))
	if aM < 51 {
		y = w
		goto s
	}
	aN = *(*int64)(unsafe.Add(a, _consts[75]))
	R = aN << 1
	S = 134217728
	if R < S {
		goto t
	}
	x = S
u:
	if w < x {
		goto v
	}
	T = w
w:
	y = T
s:
	U = 134217728
	V = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(V) < uint64(U) {
		goto x
	}
	o = 0
y:
	W = 1048576
	if uint64(W) < uint64(o) {
		goto z
	}
	X = W
A:
	if uint64(o) < uint64(y) {
		goto B
	}
	Y = y
C:
	if Q < Y {
		goto D
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn3737(m, Q)
	a = m.M
D:
	if uint32(d) < 8193 {
		goto E
	}
	al = Fn3738(m, d, E)
	a = m.M
	G = al
	goto c
t:
	x = R
	goto u
v:
	T = x
	goto w
x:
	o = int64(uint64(U-V) >> 2)
	goto y
z:
	X = o
	goto A
B:
	Y = X
	goto C
E:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[68]))))
	am = Fn3736(m, q)
	a = m.M
	if am == 0 {
		goto q
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[14]))))
	r = q * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	an = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	if uint32(an) <= uint32(j) {
		d = F
		goto b
	}
	goto r
o:
	J = 72
	aw = m.G0
	c = aw - 32
	m.G0 = c
	e = I
d:
	ax = *(*int32)(unsafe.Add(a, _consts[52]))
	if ax != 0 {
		goto F
	}
	Fn3718(m)
	a = m.M
	goto d
G:
	f = L
	goto a
H:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aE
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aT = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aT) >> 20)
	aF = *(*int32)(unsafe.Add(a, _consts[70]))
	aG = Fn3688(m, aF, 33562026, c)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto G
f:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15]))) = l + K
	aC = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(l)>>4)))) = uint8(J)
	L = l
	goto e
F:
	ay = 0
	aP = *(*int64)(unsafe.Add(a, _consts[71]))
	aQ = *(*int64)(unsafe.Add(a, _consts[72]))
	Z = aP + aQ
	z = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	aR = *(*int64)(unsafe.Add(a, _consts[74]))
	if aR < 51 {
		B = z
		goto I
	}
	aS = *(*int64)(unsafe.Add(a, _consts[75]))
	aa = aS << 1
	ab = 134217728
	if aa < ab {
		goto J
	}
	A = ab
K:
	if z < A {
		goto L
	}
	ac = z
M:
	B = ac
I:
	ad = 134217728
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(ae) < uint64(ad) {
		goto N
	}
	p = 0
O:
	af = 1048576
	if uint64(af) < uint64(p) {
		goto P
	}
	ag = af
Q:
	if uint64(p) < uint64(B) {
		goto R
	}
	ah = B
S:
	if Z < ah {
		goto T
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn3737(m, Z)
	a = m.M
T:
	if uint32(e) < 8193 {
		goto U
	}
	az = Fn3738(m, e, J)
	a = m.M
	L = az
	goto e
J:
	A = aa
	goto K
L:
	ac = A
	goto M
N:
	p = int64(uint64(ad-ae) >> 2)
	goto O
P:
	ag = p
	goto Q
R:
	ah = ag
	goto S
U:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[68]))))
	aA = Fn3736(m, t)
	a = m.M
	if aA == 0 {
		goto H
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[14]))))
	u = t * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
	if uint32(aB) <= uint32(l) {
		e = K
		goto d
	}
	goto f
	goto f
}
func Fn3794(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, b, B, c, o, e, f, p, C, q, r, i, g, D, E, F int32
	var G, d, s, t, h, u, v, j, H, I, J, k, l, n, K, L int32
	var w, x int32
	var y, z, N int64
	A = m.G0
	b = A - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	c = *(*int32)(unsafe.Add(a, uint32(B+l0)))
	o = 4
	if o < c {
		e = c
	} else {
		e = o
	}
	if 16777217 <= c {
		Fn3784(m, base.I64_extend_i32_u(e))
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = e << 3
		p = f + 16
		if uint32(p) < 8193 {
			q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+23)>>3))+uint32(_consts[68]))))
			r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[14]))))
			i = q * 12
			g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
			D = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
			if uint32(D) <= uint32(g) {
				G = Fn3716(m, r, 72)
				a = m.M
				d = G
			} else {
				*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15]))) = g + r
				E = *(*int32)(unsafe.Add(a, _consts[17]))
				F = 72
				*(*uint8)(unsafe.Add(a, uint32(E+int32(uint32(g)>>4)))) = uint8(F)
				d = g
			}
		} else {
			C = Fn3716(m, p, 72)
			a = m.M
			d = C
		}
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[1]))
		h = t + d
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
		u = d + 16
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
		*(*int32)(unsafe.Add(a, uint32(h))) = c
		if f == s {
		} else {
			base.MemoryFill(m, t+u, int32(0), f)
		}
		v = c << 3
		if v == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, _consts[1]))
			H = *(*int32)(unsafe.Add(a, uint32(j+d)+4))
			base.MemoryCopy(m, j+H, j+l0+16, v)
		}
		if c < 1 {
		} else {
			I = 0
			J = *(*int32)(unsafe.Add(a, _consts[1]))
			k = l0 + 16
			l = I
			n = J
			for {
				y = *(*int64)(unsafe.Add(a, uint32(n+k)))
				if y&-8796093022208 != -1618481116086272 {
					w = n
				} else {
					K = Fn3794(m, base.I32_wrap_i64(y))
					a = m.M
					*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(K)
					z = 72
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
					N = *(*int64)(unsafe.Add(a, uint32(b)+16))
					*(*int64)(unsafe.Add(a, uint32(b))) = N
					Fn3791(m, d, l, b)
					a = m.M
					L = *(*int32)(unsafe.Add(a, _consts[1]))
					w = L
				}
				x = l + 1
				if c != x {
					k = k + 8
					l = x
					n = w
					continue
				}
				break
				break
			}
		}
		m.G0 = b + 32
		return d
	}
}
func Fn3796(m *base.Module) {
	a := m.M
	var h, i, b, e, d, j, k, l, n int32
	var o float64
	var f, c, g, p, q int64
	_, _ = h, n
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*float64)(unsafe.Add(a, _consts[131]))
	d = e + base.I32_trunc_sat_f64_u(o)
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(j) < 5 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 4 < uint32(k) {
		goto c
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
a:
	n = 0
	p = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, _consts[132])) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, _consts[131])) = q
	m.G0 = b + 16
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int64)(unsafe.Add(a, uint32(e+l)+32))
	if c == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(b))) = g
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		goto a
	}
	if c&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
}
func Fn3801(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	b = *(*int32)(unsafe.Add(a, _consts[133]))
	if b != l0 {
	} else {
		c = 0
		*(*int32)(unsafe.Add(a, _consts[134])) = c
	}
	d = *(*int32)(unsafe.Add(a, _consts[135]))
	if d != l0 {
	} else {
		e = 0
		*(*int32)(unsafe.Add(a, _consts[136])) = e
	}
	f = *(*int32)(unsafe.Add(a, _consts[137]))
	if f != l0 {
	} else {
		g = 0
		*(*int32)(unsafe.Add(a, _consts[138])) = g
	}
	h = *(*int32)(unsafe.Add(a, _consts[139]))
	if h != l0 {
	} else {
		i = 0
		*(*int32)(unsafe.Add(a, _consts[140])) = i
	}
	j = *(*int32)(unsafe.Add(a, _consts[141]))
	if j != l0 {
	} else {
		k = 0
		*(*int32)(unsafe.Add(a, _consts[142])) = k
	}
	l = *(*int32)(unsafe.Add(a, _consts[143]))
	if l != l0 {
	} else {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[144])) = n
	}
	o = *(*int32)(unsafe.Add(a, _consts[145]))
	if o != l0 {
	} else {
		p = 0
		*(*int32)(unsafe.Add(a, _consts[146])) = p
	}
	q = *(*int32)(unsafe.Add(a, _consts[147]))
	if q != l0 {
	} else {
		r = 0
		*(*int32)(unsafe.Add(a, _consts[148])) = r
	}
	return
}
func Fn3806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, C, D, E, F int64
	var G float64
	var d, H, l, n, I, o, p, e, f, q, J, K, r, s, t, u int32
	var v, b, c, w, L, N, x, O, P, g, h, i, y, z, A, B int32
	var j int32
	k = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if k&-129 != 67 {
		return 0
	}
	G = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = base.I32_trunc_sat_f64_u(G)
	if l1 == d {
		return 1
	}
	H = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = l + d
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if I != l2 {
		j = H
		goto a
	}
	if k == 195 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	u = 1
e:
	return u
a:
	return j
c:
	v = 4
	b = n + v
	c = l + l1 + v
	if 8 < uint32(l2+-8) {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	D = *(*int64)(unsafe.Add(a, uint32(c)))
	w = -8
	E = *(*int64)(unsafe.Add(a, uint32(b+l2+w)))
	F = *(*int64)(unsafe.Add(a, uint32(c+l2+w)))
	return base.B2i32(C == D) & base.B2i32(E == F)
d:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = 4
	e = o + l1 + p
	f = o + d + p
	q = l2
g:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if J != K {
		goto h
	}
	r = 1
	s = q + -1
	if s == 0 {
		t = r
		goto b
	}
	e = e + r
	f = f + 2
	q = s
	goto g
b:
	u = t
	goto e
h:
	t = 0
	goto b
f:
	if l2&-4 == 4 {
		goto i
	}
	if l2 == 0 {
		return 1
	}
	g = b
	h = c
	i = l2 + -1
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	A = base.B2i32(y == z)
	if y != z {
		j = A
		goto a
	}
	B = 1
	if i != 0 {
		g = g + B
		h = h + B
		i = i + -1
		goto j
	}
	j = A
	goto a
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	x = -4
	O = *(*int32)(unsafe.Add(a, uint32(b+l2+x)))
	P = *(*int32)(unsafe.Add(a, uint32(c+l2+x)))
	return base.B2i32(L == N) & base.B2i32(O == P)
}
func Fn3822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, e, f, g, h, d, i, j, q, r, s, c int32
	var t, u, v, w, k, l, n, o int64
	var x, y, z, A, B, C float64
	p = m.G0
	b = p - 32
	m.G0 = b
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	e = Fn3821(m, b+16, b)
	a = m.M
	if e != 2 {
		c = e
		goto a
	}
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if k != 2 {
		l = k
		goto d
	}
	x = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(x))
	l = 1
d:
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if n != 2 {
		o = n
		goto e
	}
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(y))
	o = 1
e:
	f = base.I32_wrap_i64(o)
	g = base.I32_wrap_i64(l)
	if g&-129 != 67 {
		goto b
	}
	if f != 1 {
		goto b
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_eq(z, float64(0)) != 0 {
		goto f
	}
	c = 0
a:
	m.G0 = b + 32
	return c
c:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(r+j)))
	c = base.B2i32(s == q)
	goto a
b:
	d = 0
	if g != 1 {
		c = d
		goto a
	}
	if f&-129 != 67 {
		c = d
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ne(B, float64(0)) != 0 {
		c = d
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.I32_trunc_sat_f64_u(C)
	if i != 0 {
		j = i
		goto c
	}
	c = 1
	goto a
f:
	A = *(*float64)(unsafe.Add(a, uint32(l0)))
	h = base.I32_trunc_sat_f64_u(A)
	if h != 0 {
		j = h
		goto c
	}
	c = 1
	goto a
}
func Fn3825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, k, b, c, d, l, e, f, n, h, i, j, o int32
	var p, q float64
	var r, s, t, u int64
	g = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[1]))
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
	m.T0[l4].(func(*base.Module, int32, int32, int32, int32))(m, l0, b, l2, l3)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto e
	}
	return
}
func Fn3842(m *base.Module, l0 int32) {
	a := m.M
	var j, k, l, b, c, n, o, p, q, r, d, e, s, t, u, f int32
	var g, v, w, x, h, i, y, z int32
	j = *(*int32)(unsafe.Add(a, _consts[149]))
	if uint32(l0) < uint32(j) {
	} else {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[150]))
		b = l0<<1 + 1024
		c = 3
		n = Fn1433(m, l, b<<(uint(c)%32))
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[150])) = n
		o = *(*int32)(unsafe.Add(a, _consts[151]))
		p = Fn1433(m, o, b)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[151])) = p
		q = *(*int32)(unsafe.Add(a, _consts[152]))
		r = Fn1433(m, q, b<<2)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[152])) = r
		d = *(*int32)(unsafe.Add(a, _consts[149]))
		e = (b - d) << (uint(c) % 32)
		if e == k {
		} else {
			s = 0
			t = *(*int32)(unsafe.Add(a, _consts[150]))
			base.MemoryFill(m, t+d<<3, s, e)
		}
		u = 0
		f = *(*int32)(unsafe.Add(a, _consts[149]))
		g = b - f
		if g == u {
		} else {
			v = 0
			w = *(*int32)(unsafe.Add(a, _consts[151]))
			base.MemoryFill(m, w+f, v, g)
		}
		x = 0
		h = *(*int32)(unsafe.Add(a, _consts[149]))
		i = (b - h) << 2
		if i == x {
		} else {
			y = 0
			z = *(*int32)(unsafe.Add(a, _consts[152]))
			base.MemoryFill(m, z+h<<2, y, i)
		}
		*(*int32)(unsafe.Add(a, _consts[149])) = b
	}
	return
}
func Fn3850(m *base.Module) {
	a := m.M
	var h, i, g, c, l, n, o, p, d, q, j, r, k, s, t, u int32
	var e, f, b int64
	_, _ = t, u
	h = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[14]))))
	g = h * 12
	c = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	if uint32(l) <= uint32(c) {
		p = Fn3716(m, i, 37)
		a = m.M
		d = p
	} else {
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = c + i
		n = *(*int32)(unsafe.Add(a, _consts[17]))
		o = 37
		*(*uint8)(unsafe.Add(a, uint32(n+int32(uint32(c)>>4)))) = uint8(o)
		d = c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(q+d))) = 0
	j = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	k = r + d + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(j)
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(s+d)+4)) = 1
	t = 8
	e = 195
	*(*int64)(unsafe.Add(a, _consts[153])) = e
	u = 0
	*(*int64)(unsafe.Add(a, _consts[154])) = 4687521809296261120
	f = 7
	*(*int64)(unsafe.Add(a, _consts[155])) = f
	b = 0
	*(*int64)(unsafe.Add(a, _consts[156])) = b
	*(*int64)(unsafe.Add(a, _consts[157])) = f
	*(*int64)(unsafe.Add(a, _consts[158])) = b
	*(*int64)(unsafe.Add(a, _consts[159])) = f
	*(*int64)(unsafe.Add(a, _consts[160])) = b
	*(*int64)(unsafe.Add(a, _consts[161])) = f
	*(*int64)(unsafe.Add(a, _consts[162])) = b
	*(*int64)(unsafe.Add(a, _consts[163])) = b
	*(*int64)(unsafe.Add(a, _consts[164])) = b
	*(*int64)(unsafe.Add(a, _consts[165])) = e
	*(*int64)(unsafe.Add(a, _consts[166])) = 4687524283197423616
	*(*int64)(unsafe.Add(a, _consts[167])) = e
	*(*int64)(unsafe.Add(a, _consts[168])) = 4687529505877655552
	*(*int64)(unsafe.Add(a, _consts[169])) = e
	*(*int64)(unsafe.Add(a, _consts[170])) = 4687894818615984128
	return
}
func Fn3873(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	p := m.M
	var d, e, f, g, h, i, j, a, k int32
	var b, l, c, n, o int64
	d = 34165360
	b = l1 & 9223372036854775807
	l = 9223090561878065152
	if b == l {
		e = base.B2i32(l0 != 0)
	} else {
		e = base.B2i32(uint64(l) < uint64(b))
	}
	if e != 0 {
		a = d
	} else {
		c = l3 & 9223372036854775807
		n = 9223090561878065152
		if c == n {
			f = base.B2i32(l2 != 0)
		} else {
			f = base.B2i32(uint64(n) < uint64(c))
		}
		if f != 0 {
			a = d
		} else {
			if base.B2i32(l2|l0|(c|b) == 0) == 0 {
				if l3&l1 < 0 {
					if l1 == l3 {
						h = base.B2i32(uint64(l2) < uint64(l0))
					} else {
						h = base.B2i32(l3 < l1)
					}
					if h == 0 {
						if l0^l2|(l1^l3) == 0 {
							j = 34165368
						} else {
							j = 34165384
						}
						a = j
					} else {
						a = 34165376
					}
				} else {
					if l1 == l3 {
						g = base.B2i32(uint64(l0) < uint64(l2))
					} else {
						g = base.B2i32(l1 < l3)
					}
					if g == 0 {
						if l0^l2|(l1^l3) == 0 {
							i = 34165368
						} else {
							i = 34165384
						}
						a = i
					} else {
						a = 34165376
					}
				}
			} else {
				a = 34165368
			}
		}
	}
	o = *(*int64)(unsafe.Add(p, uint32(a)))
	if o&4294967296 == 0 {
		k = -1
	} else {
		k = base.I32_wrap_i64(o)
	}
	return k
}
func Fn3874(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	p := m.M
	var d, e, f, g, h, i, j, a, k int32
	var b, l, c, n, o int64
	d = 34165360
	b = l1 & 9223372036854775807
	l = 9223090561878065152
	if b == l {
		e = base.B2i32(l0 != 0)
	} else {
		e = base.B2i32(uint64(l) < uint64(b))
	}
	if e != 0 {
		a = d
	} else {
		c = l3 & 9223372036854775807
		n = 9223090561878065152
		if c == n {
			f = base.B2i32(l2 != 0)
		} else {
			f = base.B2i32(uint64(n) < uint64(c))
		}
		if f != 0 {
			a = d
		} else {
			if base.B2i32(l2|l0|(c|b) == 0) == 0 {
				if l3&l1 < 0 {
					if l1 == l3 {
						h = base.B2i32(uint64(l2) < uint64(l0))
					} else {
						h = base.B2i32(l3 < l1)
					}
					if h == 0 {
						if l0^l2|(l1^l3) == 0 {
							j = 34165368
						} else {
							j = 34165384
						}
						a = j
					} else {
						a = 34165376
					}
				} else {
					if l1 == l3 {
						g = base.B2i32(uint64(l0) < uint64(l2))
					} else {
						g = base.B2i32(l1 < l3)
					}
					if g == 0 {
						if l0^l2|(l1^l3) == 0 {
							i = 34165368
						} else {
							i = 34165384
						}
						a = i
					} else {
						a = 34165376
					}
				}
			} else {
				a = 34165368
			}
		}
	}
	o = *(*int64)(unsafe.Add(p, uint32(a)))
	if o&4294967296 == 0 {
		k = 1
	} else {
		k = base.I32_wrap_i64(o)
	}
	return k
}
func Fn3881(m *base.Module, l0 int32, l1 float64) {
	c := m.M
	var o, b, i, d int32
	var j, a, k, l, n, g, h, p, q, e, f int64
	o = m.G0
	b = o - 16
	m.G0 = b
	j = base.I64_reinterpret_f64(l1)
	a = j & 9223372036854775807
	if 9214364837600034815 < uint64(a+-4503599627370496) {
		if uint64(a) < 9218868437227405312 {
			if base.B2i32(a == 0) == 0 {
				l = 0
				i = base.I32_wrap_i64(base.I64_clz(a))
				d = i + 49
				if d <= 63 {
					if d == 0 {
						g = a
						h = l
					} else {
						n = base.I64_extend_i32_u(d)
						g = a << (uint(n) % 64)
						h = int64(uint64(a)>>(uint(base.I64_extend_i32_u(0-d))%64)) | l<<(uint(n)%64)
					}
				} else {
					g = 0
					h = a << (uint(base.I64_extend_i32_u(d)) % 64)
				}
				*(*int64)(unsafe.Add(c, uint32(b))) = g
				*(*int64)(unsafe.Add(c, uint32(b)+8)) = h
				p = *(*int64)(unsafe.Add(c, uint32(b)+8))
				q = *(*int64)(unsafe.Add(c, uint32(b)))
				e = base.I64_extend_i32_u(15361-(i+117)&127)<<48 | (p ^ 281474976710656)
				f = q
			} else {
				k = 0
				e = k
				f = k
			}
		} else {
			e = int64(uint64(a)>>4) | 9223090561878065152
			f = a << 60
		}
	} else {
		e = int64(uint64(a)>>4) + 4323455642275676160
		f = a << 60
	}
	*(*int64)(unsafe.Add(c, uint32(l0))) = f
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = e | j&int64(-9223372036854775807-1)
	m.G0 = b + 16
	return
}
func Fn3882(m *base.Module, l0 int32, l1 float32) {
	c := m.M
	var q, b, j, a, k, l, d int32
	var n, e, o, p, h, i, r, s, f, g int64
	q = m.G0
	b = q - 16
	m.G0 = b
	j = base.I32_reinterpret_f32(l1)
	a = j & 2147483647
	if 2130706431 < uint32(a+-8388608) {
		if uint32(a) < 2139095040 {
			if a != 0 {
				e = base.I64_extend_i32_u(a)
				o = 0
				k = 63
				l = (base.I32_clz(a) + 56) & k
				d = l + 89
				if d <= k {
					if d == 0 {
						h = e
						i = o
					} else {
						p = base.I64_extend_i32_u(d)
						h = e << (uint(p) % 64)
						i = int64(uint64(e)>>(uint(base.I64_extend_i32_u(0-d))%64)) | o<<(uint(p)%64)
					}
				} else {
					h = 0
					i = e << (uint(base.I64_extend_i32_u(d)) % 64)
				}
				*(*int64)(unsafe.Add(c, uint32(b))) = h
				*(*int64)(unsafe.Add(c, uint32(b)+8)) = i
				r = *(*int64)(unsafe.Add(c, uint32(b)+8))
				s = *(*int64)(unsafe.Add(c, uint32(b)))
				f = r ^ 281474976710656 | base.I64_extend_i32_u(16257-l)<<48
				g = s
			} else {
				n = 0
				f = n
				g = n
			}
		} else {
			f = base.I64_extend_i32_u(a)<<25 | 9223090561878065152
			g = 0
		}
	} else {
		f = base.I64_extend_i32_u(a)<<25 + 4575657221408423936
		g = 0
	}
	*(*int64)(unsafe.Add(c, uint32(l0))) = g
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = f | base.I64_extend_i32_u(j&-2147483648)<<32
	m.G0 = b + 16
	return
}
