package p55

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p54"
	"math"
	"unsafe"
)

func Fn23(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e, a, f, g int32
	var c, d, h, i, j, k, l, n int64
	e = m.G0
	a = e - 128
	m.G0 = a
	c = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	h = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	j = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	Fn367(m, a+80, l1, a+64, a+48, a+32, a+16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = n
	Fn681(m, l0, l1, a)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 128
		return
	}
a:
	return
}
func Fn32(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var d, k, l, n, o, p, q, r, s int64
	var c, e float64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	Fn2612(m, b+80, b+48, 73896, 1391408)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	h = Fn2593(m, b+32, 94016, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_convert_i32_s(h)
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	e = float64(0)
	if base.F64_gt(c, e)|base.F64_lt(c, e) != 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	Fn2612(m, b+64, b+16, 73896, 1391480)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	j = Fn2593(m, b, 94024, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(j)
b:
	m.G0 = b + 96
	return
a:
	return
}
func Fn46(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, b, h, i, j, k int32
	var l, n, c, o, p, q, r, s, t, u, v, d int64
	var e, f float64
	g = m.G0
	b = g - 80
	m.G0 = b
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	Fn45(m, b+64, l1, b+48)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if 1 < uint64(c+-1) {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+64))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) == 1 {
		goto c
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto e
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
f:
	m.G0 = b + 80
	return
b:
	return
c:
	q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn1701(m, b+64, b+16, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
d:
	if c == 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	i = Fn2487(m, b+32)
	a = m.M
	if i == 0 {
		goto a
	}
	goto c
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	goto f
}
func Fn48(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, c, j, k, l int32
	var n, o, p float64
	var d, q, e, r, f, s, g int64
	h = m.G0
	b = h - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = n
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	Fn95(m, b+48, l1, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = o
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	Fn95(m, b+48, l1, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn95(m, b+48, l1, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 80
		return
	}
a:
	return
}
func Fn53(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, c, i, j, k, l, n int32
	var o, p float64
	var d, q, r, s, t, u, e, v, f int64
	g = m.G0
	b = g - 128
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+2120))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2128)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn2612(m, b+80, b+48, 69792, 1138400)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	Fn2501(m, 42, 67560)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	Fn1531(m, b+112, b+32, 69528, b+16, 1138472, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+2120))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2128)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn95(m, b+64, l1, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 128
	return
}
func Fn54(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, n, f, o, p, g, q, h, r, i int64
	var s, b, t, c, u, v, j, w, k, l, x, y, z, A int32
	var B, C, D, E float64
	d = 0
	s = m.G0
	b = s - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	c = t + l1
	B = *(*float64)(unsafe.Add(a, uint32(c)+2632))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = B
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2640)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	n = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	Fn2612(m, b+48, b+32, 69792, 1138976)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+48))
	f = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(c)+2624)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+2616)) = C
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto a
	}
	v = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j == v {
		goto a
	}
	if uint32(l1) < uint32(j) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	k = int32(uint32(l1) >> 5)
	l = w + k&134217472 + k&224
	o = *(*int64)(unsafe.Add(a, uint32(l)))
	p = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if o&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(p^-1) == 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(l1)>>9)))) = uint8(y)
a:
	D = *(*float64)(unsafe.Add(a, uint32(c)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = D
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2656)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	Fn95(m, b+48, l1, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	E = *(*float64)(unsafe.Add(a, uint32(c)+2632))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = E
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2640)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn95(m, b+48, l1, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l0))) = i
		m.G0 = b + 96
		return
	}
b:
	return
}
func Fn66(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, c int32
	var d, h, i, j, k, l, n, o int64
	var p float64
	e = m.G0
	b = e - 64
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	Fn2612(m, b+32, b+16, 72672, 1200608)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if j != 1 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_eq(p, float64(9)) != 0 {
		c = l1
		goto c
	}
b:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	Fn2612(m, b+48, b, 94816, 1200680)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = b + 48
c:
	n = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 64
	return
a:
	return
}
func Fn73(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h int32
	var i, j, k, l, n, o, p, q int64
	var c, d float64
	e = m.G0
	b = e - 48
	m.G0 = b
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	Fn2612(m, l0, b+32, 68536, 1400840)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	k = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	g = Fn2593(m, b+16, 68552, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	d = float64(0)
	if base.F64_gt(c, d)|base.F64_lt(c, d) != 0 {
	} else {
		p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
		q = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b))) = q
		h = Fn2593(m, b, 68568, 8)
		a = m.M
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(h)
	}
	m.G0 = b + 48
	return
}
func Fn182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	h = m.G0
	b = h - 160
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn2612(m, b+128, b+80, 67832, 1086704)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	Fn2612(m, b+112, b+64, 70328, 1086776)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn1693(m, b+96, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	B = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
e:
	m.G0 = b + 160
	return
a:
	return
c:
	D = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto e
}
func Fn186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f int32
	var c, g, h int64
	d = m.G0
	a = d - 160
	m.G0 = a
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
	Fn984(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	Fn2499(m, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, h, i, j, k, l, n, o, p, q, r, s, t int64
	var u, b, v, d, w, x, e, f, g int32
	var y, z, A float64
	c = 0
	u = m.G0
	b = u - 144
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	d = v + l1
	y = *(*float64)(unsafe.Add(a, uint32(d)+3288))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*float64)(unsafe.Add(a, uint32(d)+3064))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3296)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3072)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	Fn1682(m, b+96, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto a
	}
	if f&2147483519 == 67 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(A) != 0) != 0 {
		g = e
		goto d
	}
a:
	g = b
d:
	q = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
e:
	m.G0 = b + 144
	return
b:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto e
}
func Fn192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, g, h, i, j, k, e int64
	var l, b, n, f, o, p int32
	var q float64
	c = 0
	l = m.G0
	b = l - 96
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	f = n + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+3320))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	d = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3328)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	g = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn1682(m, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		e = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
		*(*int64)(unsafe.Add(a, uint32(l0))) = e
	} else {
		j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		k = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
	}
	m.G0 = b + 96
	return
}
func Fn194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, c, j, k int32
	var l, n, o float64
	var d, e, f, p, q, r, s, t, g int64
	h = m.G0
	b = h - 112
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	n = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = o
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn193(m, b+48, b+32, b+16, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
	} else {
		s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
		t = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = t
	}
	m.G0 = b + 112
	return
}
func Fn203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, e, f, j, k, l, n, g int64
	var o, b, h, d, p, i, q, r int32
	var s, t float64
	c = 0
	o = m.G0
	b = o - 112
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = h + l1
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	i = h + p
	s = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1682(m, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
	} else {
		l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		n = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
	}
	m.G0 = b + 112
	return
}
func Fn209(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, d, g, h, i int32
	var j, k, l, n, o, c, p, q, r, s, t, u int64
	var v float64
	e = m.G0
	a = e - 160
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	d = f + l1
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	v = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = v
	k = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = l
	Fn2612(m, a+128, a+80, 72256, 1318400)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	Fn2612(m, a+112, a+64, 72416, 1318472)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	p = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	Fn1689(m, l0, a+48, a+32, a+16, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 160
		return
	}
a:
	return
}
func Fn232(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, i, j, g, e, I, J, K, L, b, N, f, k, l, O, n int32
	var P, o, h, Q, R, p, S, c, T, q, U, r, s, V, W, d int32
	var X, Y, Z, aa, t, ab, u, v, ac, ad, ae, af, ag, ah, w, ai int32
	var x, y, aj, ak, al, am, an, ao, z, ap, A, B, aq, ar, as, at int32
	var au, av, C, aw, D, E, ax, ay, az, aA int32
	var F, G, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL float64
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[7]))))
	g = i * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	if uint32(I) <= uint32(e) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = e + j
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	K = 37
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(e)>>4)))) = uint8(K)
	b = e
h:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(N+b))) = l1
	f = b + 32
	k = 0
i:
	l = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	n = O + f
	*(*uint8)(unsafe.Add(a, uint32(n+-16))) = uint8(l)
	F = 0
	*(*int64)(unsafe.Add(a, uint32(n+-24))) = F
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	o = P + f
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(o+-8))) = F
	h = k + 2
	if 4 != h {
		f = f + 32
		k = h
		goto i
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	p = R + b + h<<4
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(Q)
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(S+b)+4)) = 5
	c = H + b
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aL
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(G)
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto b
	}
	T = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if q == T {
		goto b
	}
	if uint32(b) < uint32(q) {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	r = int32(uint32(b) >> 5)
	s = U + r&134217472 + r&224
	aB = *(*int64)(unsafe.Add(a, uint32(s)))
	aC = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if aB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(aC^-1) == 0 {
		goto b
	}
j:
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(b)>>9)))) = uint8(W)
b:
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	X = Fn2579(m, d+359, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(X)
	aa = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if t == aa {
		goto c
	}
	if uint32(b) < uint32(t) {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	u = int32(uint32(b) >> 5)
	v = ab + u&134217472 + u&224
	aD = *(*int64)(unsafe.Add(a, uint32(v)))
	aE = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if aD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(aE^-1) == 0 {
		goto c
	}
k:
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(b)>>9)))) = uint8(ad)
c:
	ae = Fn2579(m, d+360, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(ae)
	ah = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if w == ah {
		goto d
	}
	if uint32(b) < uint32(w) {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	x = int32(uint32(b) >> 5)
	y = ai + x&134217472 + x&224
	aF = *(*int64)(unsafe.Add(a, uint32(y)))
	aG = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if aF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(aG^-1) == 0 {
		goto d
	}
l:
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(b)>>9)))) = uint8(ak)
d:
	al = Fn2579(m, d+361, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(an)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(al)
	ao = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if z == ao {
		goto e
	}
	if uint32(b) < uint32(z) {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	A = int32(uint32(b) >> 5)
	B = ap + A&134217472 + A&224
	aH = *(*int64)(unsafe.Add(a, uint32(B)))
	aI = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if aH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(aI^-1) == 0 {
		goto e
	}
m:
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(b)>>9)))) = uint8(ar)
e:
	as = Fn2579(m, d+366, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(as)
	av = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if C == av {
		goto f
	}
	if uint32(b) < uint32(C) {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	D = int32(uint32(b) >> 5)
	E = aw + D&134217472 + D&224
	aJ = *(*int64)(unsafe.Add(a, uint32(E)))
	aK = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if aJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(aK^-1) == 0 {
		goto f
	}
n:
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(b)>>9)))) = uint8(ay)
f:
	az = Fn2579(m, d+367, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(az)
	return
g:
	L = Fn2503(m, j, 37)
	a = m.M
	b = L
	goto h
a:
	return
}
func Fn234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h int32
	var i, j, k, l, n, o, p, q, r, s, t, u, c int64
	d = m.G0
	b = d - 128
	m.G0 = b
	i = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	Fn2612(m, b+112, b+64, 68208, 1309760)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	Fn2612(m, b+96, b+48, 68008, 1309832)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn1682(m, b+80, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
c:
	m.G0 = b + 128
	return
a:
	return
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto c
}
func Fn236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, c, i, j int32
	var k, l float64
	var d, e, n, o, p, q, f int64
	g = m.G0
	b = g - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	l = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = l
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	n = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn235(m, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		f = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(l0))) = f
	} else {
		p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
		q = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = q
	}
	m.G0 = b + 80
	return
}
func Fn237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, h, i, j, k, l, n, o, p, q, r, s, t int64
	var u, b, v, d, w, x, e, f, g int32
	var y, z, A float64
	c = 0
	u = m.G0
	b = u - 144
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	d = v + l1
	y = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	Fn1682(m, b+96, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto a
	}
	if f&2147483519 == 67 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(A) != 0) != 0 {
		g = e
		goto d
	}
a:
	g = b
d:
	q = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
e:
	m.G0 = b + 144
	return
b:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto e
}
func Fn255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, g, i, j, k, l, n, o, p, q, r, s, t int64
	var u, b, v, h, w, x, d, e, f int32
	var y, z float64
	c = 0
	u = m.G0
	b = u - 128
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	h = v + l1
	y = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	i = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	Fn1682(m, b+96, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto a
	}
	if e&2147483519 == 67 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(z) != 0) != 0 {
		f = d
		goto d
	}
a:
	f = b
d:
	q = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
e:
	m.G0 = b + 128
	return
b:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto e
}
func Fn258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, f, j, k, c, d, e int32
	var l, n float64
	var g, o, p, q, r, s, t, u, v, w, x, y int64
	h = m.G0
	b = h - 96
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	l = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = l
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn1683(m, b+64, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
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
		goto a
	}
	if d&2147483519 == 67 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(n) != 0) != 0 {
		e = c
		goto d
	}
a:
	e = b
d:
	v = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
e:
	m.G0 = b + 96
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto e
}
func Fn260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, c, h, i, j, k int32
	var l float64
	var d, n, o, p, q, r, s, t, u, v, w, x, e int64
	f = m.G0
	b = f - 144
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = l
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	n = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	Fn2612(m, b+112, b+64, 72408, 1101104)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	Fn2612(m, b+96, b+48, 72264, 1101176)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn1682(m, b+80, b+32, b+16, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
c:
	m.G0 = b + 144
	return
a:
	return
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto c
}
func Fn261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, d, e, f int32
	var c, j, k, l, n, o, p, q, r, s, t, u, v int64
	var w float64
	g = m.G0
	b = g - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	Fn1682(m, b+96, b+64, b+48, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto a
	}
	if e&2147483519 == 67 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(w) != 0) != 0 {
		f = d
		goto d
	}
a:
	f = b
d:
	s = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
e:
	m.G0 = b + 112
	return
b:
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto e
}
func Fn269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, f, j, k, c, d, e int32
	var l, n float64
	var g, o, p, q, r, s, t, u, v, w, x, y int64
	h = m.G0
	b = h - 96
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	l = *(*float64)(unsafe.Add(a, uint32(f)+2136))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = l
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2144)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn270(m, b+64, l1, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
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
		goto a
	}
	if d&2147483519 == 67 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(n) != 0) != 0 {
		e = c
		goto d
	}
a:
	e = b
d:
	v = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
e:
	m.G0 = b + 96
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto e
}
func Fn273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, c, j, k, l int32
	var d, e, f, n, o, p, q, g int64
	var r float64
	h = m.G0
	b = h - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	r = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = r
	if d == 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	n = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn1531(m, b+48, b+16, 69792, b, 1135736, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
d:
	m.G0 = b + 80
	return
b:
	Fn2501(m, 42, 67560)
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
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto d
}
func Fn295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, f, j, k, l, c, d, e int32
	var n, o float64
	var g, p, q, r, s, t, u, v, w, x, y, z, A, B int64
	h = m.G0
	b = h - 128
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = n
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	Fn2612(m, b+96, b+64, 67832, 1085192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn1697(m, b+80, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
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
		goto d
	}
b:
	e = b
d:
	y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
e:
	m.G0 = b + 128
	return
a:
	return
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto e
}
func Fn300(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f int32
	var c, g, h int64
	d = m.G0
	a = d - 160
	m.G0 = a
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
	Fn984(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	Fn2499(m, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, f, k, l, c, d, e int32
	var n, o float64
	var g, p, q, r, s, t, u, v, w, x, y, z, A, B int64
	h = m.G0
	b = h - 128
	m.G0 = b
	Fn319(m, b+112, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(f)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2848)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn323(m, b+80, l1, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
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
		goto d
	}
b:
	e = b
d:
	y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
e:
	m.G0 = b + 128
	return
a:
	return
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto e
}
func Fn325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, d, e int32
	var j, k, l, n, o, p, q, r, s, t int64
	var u float64
	f = m.G0
	b = f - 80
	m.G0 = b
	Fn319(m, b+64, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	Fn2612(m, b+48, b+32, 87936, 1277216)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(u) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
e:
	m.G0 = b + 80
	return
a:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto e
}
func Fn326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, d, e int32
	var j, k, l, n, o, p, q, r, s, t int64
	var u float64
	f = m.G0
	b = f - 80
	m.G0 = b
	Fn319(m, b+64, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	Fn2612(m, b+48, b+32, 87936, 1278296)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(u) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
e:
	m.G0 = b + 80
	return
a:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto e
}
func Fn327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, d, e int32
	var j, k, l, n, o, p, q, r, s, t int64
	var u float64
	f = m.G0
	b = f - 80
	m.G0 = b
	Fn319(m, b+64, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	Fn2612(m, b+48, b+32, 87936, 1278944)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(u) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
e:
	m.G0 = b + 80
	return
a:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto e
}
func Fn355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	h = m.G0
	b = h - 160
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn2612(m, b+128, b+80, 67832, 1088864)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	Fn2612(m, b+112, b+64, 70528, 1088936)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn1693(m, b+96, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	B = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
e:
	m.G0 = b + 160
	return
a:
	return
c:
	D = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto e
}
func Fn357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, f, j, k, l, c, d, e int32
	var n, o float64
	var g, p, q, r, s, t, u, v, w, x, y, z, A, B int64
	h = m.G0
	b = h - 128
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = n
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	Fn2612(m, b+96, b+64, 70968, 1090088)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn1693(m, b+80, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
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
		goto d
	}
b:
	e = b
d:
	y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
e:
	m.G0 = b + 128
	return
a:
	return
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto e
}
func Fn360(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f int32
	var c, g, h int64
	d = m.G0
	a = d - 160
	m.G0 = a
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
	Fn984(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	Fn2499(m, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, g, h, i, j, k, e int64
	var l, b, n, f, o, p int32
	var q float64
	c = 0
	l = m.G0
	b = l - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	f = n + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = q
	d = int64(*(*uint8)(unsafe.Add(a, uint32(f)+800)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	g = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn1685(m, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		e = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
		*(*int64)(unsafe.Add(a, uint32(l0))) = e
	} else {
		j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		k = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
	}
	m.G0 = b + 96
	return
}
func Fn398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	h = m.G0
	b = h - 160
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn2612(m, b+128, b+80, 67832, 1084976)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	Fn2612(m, b+112, b+64, 70152, 1085048)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn1693(m, b+96, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	B = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
e:
	m.G0 = b + 160
	return
a:
	return
c:
	D = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto e
}
func Fn411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, c, d, e int32
	var j, k, f, l, n, o, p, q, r, s, t, u, v, g int64
	var w float64
	h = m.G0
	b = h - 48
	m.G0 = b
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	i = Fn2593(m, b+32, 89416, 6)
	a = m.M
	f = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if i == 0 {
		goto c
	}
	if f == 0 {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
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
		goto e
	}
b:
	e = b
e:
	q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
a:
	m.G0 = b + 48
	return
c:
	if f == 0 {
		goto f
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto a
d:
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto a
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto a
}
func Fn423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, h, i, j, k, l, n, o, p, q, r, s, t int64
	var u, b, v, d, w, x, e, f, g int32
	var y, z, A float64
	c = 0
	u = m.G0
	b = u - 144
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	d = v + l1
	y = *(*float64)(unsafe.Add(a, uint32(d)+3144))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*float64)(unsafe.Add(a, uint32(d)+3064))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3152)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3072)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	Fn1682(m, b+96, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto a
	}
	if f&2147483519 == 67 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(A) != 0) != 0 {
		g = e
		goto d
	}
a:
	g = b
d:
	q = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
e:
	m.G0 = b + 144
	return
b:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto e
}
func Fn440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, e, f, h, i, j, k, g int64
	var l, b, n, d, o, p int32
	var q, r float64
	c = 0
	l = m.G0
	b = l - 112
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	d = n + l1
	q = *(*float64)(unsafe.Add(a, uint32(d)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*float64)(unsafe.Add(a, uint32(d)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	h = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	Fn1682(m, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
	} else {
		j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		k = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
	}
	m.G0 = b + 112
	return
}
func Fn441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var c, d, k, l, n, o, e int64
	f = m.G0
	b = f - 64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g == 0 {
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	d = 7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn1531(m, b+48, b+16, 71024, b, 1093328, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
d:
	m.G0 = b + 64
	return
b:
	Fn2501(m, 42, 67560)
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
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, c, i, j, k int32
	var l, n float64
	var d, e, o, p, q, r, s, t, f int64
	g = m.G0
	b = g - 96
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	o = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn453(m, b+48, i, b+32, b+16, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		f = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(l0))) = f
	} else {
		s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
		t = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = t
	}
	m.G0 = b + 96
	return
}
func Fn456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, c, k, l, d, e, f int32
	var n, o, p float64
	var g, h, q, r, s, t, u, v, w, x, y, z, A, B int64
	i = m.G0
	b = i - 128
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn452(m, b+80, b, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto a
	}
	if e&2147483519 == 67 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		f = d
		goto d
	}
a:
	f = b
d:
	y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
e:
	m.G0 = b + 128
	return
b:
	return
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto e
}
func Fn477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, c, h, i, j int32
	var k, l float64
	var d, n, o, p, q, r, s, e int64
	f = m.G0
	b = f - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = k
	if d != 1 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
b:
	l = *(*float64)(unsafe.Add(a, uint32(b)+16))
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(l, float64(1))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
d:
	m.G0 = b + 48
	return
a:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	Fn989(m, b+16, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto b
	}
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, g, h, i, j, k, e int64
	var l, b, n, f, o, p, q, r int32
	var s float64
	c = 0
	l = m.G0
	b = l - 128
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	f = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	d = int64(*(*uint8)(unsafe.Add(a, uint32(f)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	g = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	Fn1693(m, b+96, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	Fn2501(m, 42, 67560)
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
b:
	h = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn1531(m, b+64, b+16, 66960, b, 1089152, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 128
	return
}
func Fn483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, g, h, i, j, k, e int64
	var l, b, n, f, o, p, q, r int32
	var s float64
	c = 0
	l = m.G0
	b = l - 128
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	f = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	d = int64(*(*uint8)(unsafe.Add(a, uint32(f)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	g = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	Fn1693(m, b+96, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	Fn2501(m, 42, 67560)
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
b:
	h = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn1531(m, b+64, b+16, 66960, b, 1089656, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 128
	return
}
func Fn495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, d, e, f int32
	var c, j, k, l, n, o, p, q, r, s, t int64
	var u float64
	g = m.G0
	b = g - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	Fn1693(m, b+80, b+48, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto a
	}
	if e&2147483519 == 67 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(u) != 0) != 0 {
		f = d
		goto d
	}
a:
	f = b
d:
	q = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
e:
	m.G0 = b + 96
	return
b:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto e
}
func Fn501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, c, j, k, l, d, e, f int32
	var n, o float64
	var g, p, q, r, s, t, u, v, w, x, y, z int64
	h = m.G0
	b = h - 96
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn497(m, b+64, j, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto a
	}
	if e&2147483519 == 67 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(o) != 0) != 0 {
		f = d
		goto d
	}
a:
	f = b
d:
	w = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
e:
	m.G0 = b + 96
	return
b:
	return
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto e
}
func Fn503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, c, j, k, l, d, e, f int32
	var n, o float64
	var g, p, q, r, s, t, u, v, w, x, y, z int64
	h = m.G0
	b = h - 96
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn497(m, b+64, j, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto a
	}
	if e&2147483519 == 67 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(o) != 0) != 0 {
		f = d
		goto d
	}
a:
	f = b
d:
	w = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
e:
	m.G0 = b + 96
	return
b:
	return
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto e
}
func Fn512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, g, k, h, i, l, n, o, p int64
	var q, b, r, j, s, t, d, e, f int32
	var u, v float64
	c = 0
	q = m.G0
	b = q - 128
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	j = r + l1
	u = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	k = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	Fn1693(m, b+80, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto c
	}
	h = 7
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto a
	}
	if e&2147483519 == 67 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(v) != 0) != 0 {
		f = d
		goto d
	}
a:
	f = b
d:
	o = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
e:
	m.G0 = b + 128
	return
b:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
}
func Fn526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, c, j, k, l int32
	var n float64
	var d, o, e, f, p, q, r, s, t, u, g int64
	h = m.G0
	b = h - 128
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = n
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	o = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	Fn2612(m, b+96, b+48, 71200, 1092824)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	Fn1682(m, b+64, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
c:
	m.G0 = b + 128
	return
a:
	return
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto c
}
func Fn545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, b, d, j, e, k, l, n, o, p int32
	var q, f, c, r, s, t, u, v, g int64
	var w float64
	_ = h
	h = 0
	i = m.G0
	b = i - 112
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	e = d + j
	q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	w = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = w
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = Fn2579(m, k+787, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	Fn1682(m, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
c:
	m.G0 = b + 112
	return
a:
	return
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto c
}
func Fn559(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, k, v, l, n, g, c, w, x, y, z, d, A, B, e int32
	var o, p, q, r, f, C, D, s, E, F, G, H, h, i, j int32
	var I, J float64
	var t, K, L, N, O, P, Q, R, S, T, U, V int64
	u = m.G0
	b = u - 112
	m.G0 = b
	k = b + 96
	v = 2
	l = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[7]))))
	g = l * 12
	c = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	w = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	if uint32(w) <= uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = c + n
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = 7
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(c)>>4)))) = uint8(y)
	d = c
d:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(d)
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	e = B + d
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(A)
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 65536
	o = d + 16
	p = 2147483647
	if uint32(o) < uint32(p) {
		goto e
	}
	q = p
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(b)+96))
	f = r + base.I32_trunc_sat_f64_u(I)
	C = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 0
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(D)
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	if s != 0 {
		goto g
	}
	E = Fn2581(m, 69808)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(E)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	K = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	Fn1456(m, b+64, b+48, 1053728, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		goto i
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto b
	}
	if i&2147483519 == 67 {
		goto b
	}
	J = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(J) != 0) != 0 {
		j = h
		goto j
	}
b:
	j = b
j:
	S = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
k:
	m.G0 = b + 112
	return
c:
	z = Fn2503(m, n, 7)
	a = m.M
	d = z
	goto d
e:
	q = o
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(s)
	goto h
a:
	return
i:
	U = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto k
}
func Fn573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, c, h, i, j, k int32
	var l float64
	var d, n, o, p, q, r, s, t, u, v, e int64
	f = m.G0
	b = f - 128
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = l
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	n = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	Fn2612(m, b+96, b+48, 99448, 1244312)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	Fn2612(m, b+80, b+32, 87600, 1244384)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn1693(m, b+64, b+16, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
c:
	m.G0 = b + 128
	return
a:
	return
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto c
}
func Fn578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, h, i, j, k, l, n, o, p, q, r, s, t int64
	var u, b, v, d, w, x, e, f, g int32
	var y, z, A float64
	c = 0
	u = m.G0
	b = u - 144
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	d = v + l1
	y = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*float64)(unsafe.Add(a, uint32(d)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	Fn1682(m, b+96, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto a
	}
	if f&2147483519 == 67 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(A) != 0) != 0 {
		g = e
		goto d
	}
a:
	g = b
d:
	q = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
e:
	m.G0 = b + 144
	return
b:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto e
}
func Fn593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, t, b, u, i, j, e, d, v, w, x, y, c, z, k, A int32
	var l, B, n, C, o, D, p, q, E, F, G, H, I, J, f, g int32
	var h int32
	var K, L float64
	var r, N, O, P, Q, R, S, T, U, V, W int64
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[7]))))
	e = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if uint32(v) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = d + j
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	x = 37
	*(*uint8)(unsafe.Add(a, uint32(w+int32(uint32(d)>>4)))) = uint8(x)
	c = d
d:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(z+c))) = s
	k = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	l = A + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(B+c)+4)) = 1
	n = u + c
	K = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = K
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto a
	}
	C = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o == C {
		goto a
	}
	if uint32(c) < uint32(o) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	p = int32(uint32(c) >> 5)
	q = D + p&134217472 + p&224
	N = *(*int64)(unsafe.Add(a, uint32(q)))
	O = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if N&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(O^-1) == 0 {
		goto a
	}
e:
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(E+int32(uint32(c)>>9)))) = uint8(F)
a:
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = Fn2579(m, G+47, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(H)
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	L = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(L) != 0) != 0 {
		h = f
		goto h
	}
b:
	h = b
h:
	T = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
i:
	m.G0 = b + 48
	return
c:
	y = Fn2503(m, j, 37)
	a = m.M
	c = y
	goto d
f:
	return
g:
	V = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto i
}
func Fn596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, e, f, g, i, j, k, l, h int64
	var n, b, o, d, p, q int32
	var r, s float64
	c = 0
	n = m.G0
	b = n - 144
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	d = o + l1
	r = *(*float64)(unsafe.Add(a, uint32(d)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	s = *(*float64)(unsafe.Add(a, uint32(d)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	i = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	j = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn1689(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		return
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
	} else {
		k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		l = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
	}
	m.G0 = b + 144
	return
}
func Fn597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, k, l, n, g, e, E, F, G, H, c, I, f, o, p int32
	var J, q, K, r, s, L, d, N, t, O, u, v, P, Q, R, w int32
	var x, S, y, T, z, A, U, V, W, X, Y, Z, h, i, j int32
	var B, C, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao float64
	D = m.G0
	b = D - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[7]))))
	g = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	if uint32(E) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = e + n
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = 37
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(e)>>4)))) = uint8(G)
	c = e
e:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(I+c))) = l1
	f = c + 32
	o = 0
f:
	p = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	q = J + f
	*(*uint8)(unsafe.Add(a, uint32(q+-16))) = uint8(p)
	B = 0
	*(*int64)(unsafe.Add(a, uint32(q+-24))) = B
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	r = K + f
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = B
	s = o + 2
	if 2 != s {
		f = f + 32
		o = s
		goto f
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(L+c)+4)) = 2
	d = k + c
	am = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = am
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto a
	}
	N = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if t == N {
		goto a
	}
	if uint32(c) < uint32(t) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	u = int32(uint32(c) >> 5)
	v = O + u&134217472 + u&224
	aa = *(*int64)(unsafe.Add(a, uint32(v)))
	ab = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if aa&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ab^-1) == 0 {
		goto a
	}
g:
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(c)>>9)))) = uint8(Q)
a:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	w = k + R
	an = *(*float64)(unsafe.Add(a, uint32(w)+280))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+288)))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = an
	if uint32(x) < 3 {
		goto b
	}
	S = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if y == S {
		goto b
	}
	if uint32(c) < uint32(y) {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	z = int32(uint32(c) >> 5)
	A = T + z&134217472 + z&224
	ac = *(*int64)(unsafe.Add(a, uint32(A)))
	ad = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if ac&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ad^-1) == 0 {
		goto b
	}
h:
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(c)>>9)))) = uint8(V)
b:
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = Fn2579(m, W+104, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(X)
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto j
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto c
	}
	if i&2147483519 == 67 {
		goto c
	}
	ao = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ao) != 0) != 0 {
		j = h
		goto k
	}
c:
	j = b
k:
	ai = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
l:
	m.G0 = b + 48
	return
d:
	H = Fn2503(m, n, 37)
	a = m.M
	c = H
	goto e
i:
	return
j:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto l
}
func Fn598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, g, h, i, j, k, e int64
	var l, b, n, f, o, p, q, r int32
	var s float64
	c = 0
	l = m.G0
	b = l - 128
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	f = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	d = int64(*(*uint8)(unsafe.Add(a, uint32(f)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	g = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	Fn1693(m, b+96, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	Fn2501(m, 42, 67560)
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
b:
	h = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn1531(m, b+64, b+16, 66960, b, 1094408, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 128
	return
}
func Fn603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	h = m.G0
	b = h - 160
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn2612(m, b+128, b+80, 67832, 1101608)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	Fn2612(m, b+112, b+64, 73528, 1101680)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn1693(m, b+96, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	B = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
e:
	m.G0 = b + 160
	return
a:
	return
c:
	D = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto e
}
func Fn617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, g, h, i, j, k, e int64
	var l, b, n, f, o, p int32
	var q float64
	c = 0
	l = m.G0
	b = l - 96
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	f = n + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+3320))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	d = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3328)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	g = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn1682(m, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		e = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
		*(*int64)(unsafe.Add(a, uint32(l0))) = e
	} else {
		j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		k = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
	}
	m.G0 = b + 96
	return
}
func Fn626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, c, j, k, l, d, e, f int32
	var n, o float64
	var g, p, q, r, s, t, u, v, w, x, y, z int64
	h = m.G0
	b = h - 96
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	Fn623(m, b+64, j, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto a
	}
	if e&2147483519 == 67 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(o) != 0) != 0 {
		f = d
		goto d
	}
a:
	f = b
d:
	w = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
e:
	m.G0 = b + 96
	return
b:
	return
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto e
}
func Fn627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, o, p, d, e, f int32
	var c, g, h, i, q, r, s, t, u, v, w, x, y int64
	var z float64
	j = m.G0
	b = j - 144
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = Fn2579(m, k+870, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(l)
	c = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	g = 4678152595838074880
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	Fn1366(m, b+112, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto b
	}
	if e&2147483519 == 67 {
		goto b
	}
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(z) != 0) != 0 {
		f = d
		goto d
	}
b:
	f = b
d:
	v = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
e:
	m.G0 = b + 144
	return
a:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto e
}
func Fn639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, f, k, l, c, d, e int32
	var n, o float64
	var g, p, q, r, s, t, u, v, w, x, y, z, A, B int64
	h = m.G0
	b = h - 128
	m.G0 = b
	Fn319(m, b+112, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(f)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2848)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn640(m, b+80, l1, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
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
		goto d
	}
b:
	e = b
d:
	y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
e:
	m.G0 = b + 128
	return
a:
	return
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto e
}
func Fn648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, c, d, e int32
	var i, j, k, l, n, o, p, q, r, s, t, u int64
	var v float64
	f = m.G0
	b = f - 80
	m.G0 = b
	i = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn643(m, b+64, l1, float64(4), float64(2), b+48, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto a
	}
	if d&2147483519 == 67 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(v) != 0) != 0 {
		e = c
		goto d
	}
a:
	e = b
d:
	r = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
e:
	m.G0 = b + 80
	return
b:
	return
c:
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto e
}
func Fn649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, c, d, e int32
	var j, k, l, n, o, p, q, r, s, t, u, v int64
	var f, w float64
	g = m.G0
	b = g - 80
	m.G0 = b
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	f = float64(4)
	Fn643(m, b+64, l1, f, f, b+48, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto a
	}
	if d&2147483519 == 67 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(w) != 0) != 0 {
		e = c
		goto d
	}
a:
	e = b
d:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
e:
	m.G0 = b + 80
	return
b:
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto e
}
func Fn657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, c, d, e int32
	var i, j, k, l, n, o, p, q, r, s, t, u int64
	var v float64
	f = m.G0
	b = f - 80
	m.G0 = b
	i = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn642(m, b+64, l1, float64(4.194308e+06), float64(4), b+48, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto a
	}
	if d&2147483519 == 67 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(v) != 0) != 0 {
		e = c
		goto d
	}
a:
	e = b
d:
	r = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
e:
	m.G0 = b + 80
	return
b:
	return
c:
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto e
}
func Fn663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, c, d, e int32
	var j, k, l, n, o, p, q, r, s, t, u, v, w, x int64
	var y float64
	f = m.G0
	b = f - 112
	m.G0 = b
	Fn631(m, b+96, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	Fn653(m, b+80, l1, b+64, b+48, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(y) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	u = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
e:
	m.G0 = b + 112
	return
a:
	return
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto e
}
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h, i, j, k, l, n, o, p, q, r, c int64
	d = m.G0
	b = d - 96
	m.G0 = b
	Fn693(m, b+80, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l6)))
	n = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	p = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	Fn694(m, b+64, l1, b+48, b+32, b+16, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g == 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
c:
	m.G0 = b + 96
	return
a:
	return
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto c
}
func Fn739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, k, c, d, e int32
	var f, l, n, o, p, q, r, s, t, u, v, w, x, y, z int64
	var A float64
	g = m.G0
	b = g - 112
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	Fn2612(m, b+96, b+64, 68448, 1107728)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	i = Fn2593(m, b+48, 84744, 8)
	a = m.M
	if i == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn737(m, b+80, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto e
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(A) != 0) != 0 {
		e = c
		goto f
	}
b:
	e = b
f:
	w = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
g:
	m.G0 = b + 112
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	goto d
e:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto g
}
func Fn761(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, i, f, g, j, k, l int64
	var n, b, o, c, p, q int32
	var r, h, s float64
	d = 0
	n = m.G0
	b = n - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	c = o + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = r
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2384)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	i = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	Fn2612(m, b+48, b+16, 69792, 1409984)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+48))
	f = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if base.I32_wrap_i64(f) != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
d:
	m.G0 = b + 80
	return
a:
	return
c:
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	s = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	j = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	Fn2612(m, b+32, b, 99416, 1410056)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto d
}
func Fn816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, b, j, k, l, c, d, e int32
	var n, o, p, f, q, r, s, g, h, t, u, v, w int64
	var x float64
	i = m.G0
	b = i - 112
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn783(m, b+96, b, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = p
	f = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l4))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn817(m, b+96, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	g = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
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
		goto d
	}
b:
	e = b
d:
	v = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
e:
	m.G0 = b + 112
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
}
func Fn873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, c, i, j, k, l, n int32
	var o, p, q float64
	var d, e, r, s, t, u, f int64
	g = m.G0
	b = g - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	if i != 1 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if base.F64_ne(o, float64(3)) != 0 {
		goto a
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = 0
	p = *(*float64)(unsafe.Add(a, uint32(c)+1624))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = q
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1632)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	r = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	Fn865(m, b+32, l1, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = 4616189618054758400
a:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
d:
	m.G0 = b + 80
	return
b:
	return
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto d
}
func Fn883(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn892(m *base.Module, l0 float64) float64 {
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
func Fn896(m *base.Module, l0 float64, l1 int32) float64 {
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
func Fn897(m *base.Module, l0 float64) float64 {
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
	as = *(*float64)(unsafe.Add(q, uint32(G<<3)+uint32(_consts[25])))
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
	at = Fn2639(m, am, I)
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
	aq = *(*float64)(unsafe.Add(q, uint32(D<<3)+uint32(_consts[25])))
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
	ar = Fn2639(m, ae, F)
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
func Fn898(m *base.Module, l0 float64) float64 {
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
func Fn902(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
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
func Fn905(m *base.Module, l0 int32) {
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
	k = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(f)&65535)%64))+-4))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = b
	return
a:
	return
b:
	h = 16
	i = 32 - base.I32_clz(int32(uint32(c+65543)>>(uint(h)%32))+-1)
	j = i & 65535 << 2
	l = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(i)&65535)%64))<<(uint(h)%32)+-4))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26]))) = b
	goto a
}
func Fn911(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, f, g int64
	var h, b, i, e, j int32
	var k float64
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	i = *(*int32)(unsafe.Add(a, _consts[28]))
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(k)
	if uint32(i) <= uint32(e) {
	} else {
		j = *(*int32)(unsafe.Add(a, _consts[29]))
		c = *(*int64)(unsafe.Add(a, uint32(j+e<<3)))
		if c == 0 {
		} else {
			if 18444492273895866367 < uint64(c) {
				if c&4398046511104 == 0 {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(c)>>43) & 255
					*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
				} else {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
					*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
				}
			} else {
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
				*(*int64)(unsafe.Add(a, uint32(b))) = c
			}
			f = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
			g = *(*int64)(unsafe.Add(a, uint32(b)))
			*(*int64)(unsafe.Add(a, uint32(l0))) = g
		}
	}
	m.G0 = b + 16
	return
}
func Fn926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, I, c, J, l, n, g, e, K, L, N, O, b, P, f, o int32
	var p, Q, q, R, r, h, S, T, s, U, d, V, t, W, u, v int32
	var X, Y, Z, w, aa, x, y, ab, ac, ad, z, ae, A, B, af, ag int32
	var ah, ai, aj, ak, i, j, k int32
	var C, D, E, al, am, F, an, ao, G, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay int64
	var az, aA, aB, aC float64
	H = 0
	C = 0
	I = m.G0
	c = I - 48
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[7]))))
	g = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	if uint32(K) <= uint32(e) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = e + n
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	N = 37
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(e)>>4)))) = uint8(N)
	b = e
f:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(P+b))) = H
	f = b + 32
	o = 0
g:
	p = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Q + f
	*(*uint8)(unsafe.Add(a, uint32(q+-16))) = uint8(p)
	D = 0
	*(*int64)(unsafe.Add(a, uint32(q+-24))) = D
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	r = R + f
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = D
	h = o + 2
	if 2 != h {
		f = f + 32
		o = h
		goto g
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	s = T + b + h<<4
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(S)
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(U+b)+4)) = 3
	d = J + b
	az = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = az
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto a
	}
	V = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if t == V {
		goto a
	}
	if uint32(b) < uint32(t) {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	u = int32(uint32(b) >> 5)
	v = W + u&134217472 + u&224
	al = *(*int64)(unsafe.Add(a, uint32(v)))
	am = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if al&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(am^-1) == 0 {
		goto a
	}
h:
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(b)>>9)))) = uint8(Y)
a:
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(F)
	aA = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aA
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto b
	}
	Z = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if w == Z {
		goto b
	}
	if uint32(b) < uint32(w) {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	x = int32(uint32(b) >> 5)
	y = aa + x&134217472 + x&224
	an = *(*int64)(unsafe.Add(a, uint32(y)))
	ao = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if an&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(ao^-1) == 0 {
		goto b
	}
i:
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(b)>>9)))) = uint8(ac)
b:
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(G)
	aB = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aB
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto c
	}
	ad = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if z == ad {
		goto c
	}
	if uint32(b) < uint32(z) {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	A = int32(uint32(b) >> 5)
	B = ae + A&134217472 + A&224
	ap = *(*int64)(unsafe.Add(a, uint32(B)))
	aq = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if ap&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(aq^-1) == 0 {
		goto c
	}
j:
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(b)>>9)))) = uint8(ag)
c:
	ah = *(*int32)(unsafe.Add(a, _consts[31]))
	ai = Fn2579(m, ah+27, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 6
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(ai)
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ak == 0 {
		goto l
	}
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = au
	i = c + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto d
	}
	if j&2147483519 == 67 {
		goto d
	}
	aC = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aC) != 0) != 0 {
		k = i
		goto m
	}
d:
	k = c
m:
	av = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
n:
	m.G0 = c + 48
	return
e:
	O = Fn2503(m, n, 37)
	a = m.M
	b = O
	goto f
k:
	return
l:
	ax = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto n
}
func Fn939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, f, j, k, c, d, e int32
	var l, n float64
	var g, o, p, q, r, s, t, u, v, w, x, y, z, A int64
	h = m.G0
	b = h - 112
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	l = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn1543(m, b+80, b+64, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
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
		goto a
	}
	if d&2147483519 == 67 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(n) != 0) != 0 {
		e = c
		goto d
	}
a:
	e = b
d:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
e:
	m.G0 = b + 112
	return
b:
	return
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto e
}
func Fn950(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o int32
	var p, q, c, d float64
	var r, s, e, t, u, v, w int64
	f = 0
	g = m.G0
	b = g - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[32])) = f
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(h+l1)+8))
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn948(m, b+48, b+32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[33])) = p
	j = 0
	*(*int64)(unsafe.Add(a, _consts[34])) = 3
	q = *(*float64)(unsafe.Add(a, _consts[35]))
	m.Host.Op(m, base.I32_trunc_sat_f64_u(q), int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = j
	Fn949(m, b+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn949(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if 1 < uint64(e+-1) {
		goto d
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+48))
	d = float64(0)
	if base.F64_gt(c, d)|base.F64_lt(c, d) == 1 {
		goto b
	}
c:
	m.G0 = b + 64
	return
a:
	return
b:
	v = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn2499(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if e == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	n = Fn2487(m, b+16)
	a = m.M
	if n == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn962(m *base.Module) {
	a := m.M
	var k, b, l, d, n, g, o, h, i, e, c, p, q, r, f, s int32
	var t, u, v int32
	var w, x, y, j, z int64
	_ = s
	k = m.G0
	b = k - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[37]))
	if l != -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(b) < uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = d
d:
	m.G0 = b + 48
	return
a:
	n = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = n
	g = 45
	o = 1
	h = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<(uint(o)%32))+uint32(_consts[7]))))
	e = h * 12
	c = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if uint32(p) <= uint32(c) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = c + i
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(q+int32(uint32(c)>>4)))) = uint8(g)
	f = c
f:
	w = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	s = 0
	x = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	y = Fn2480(m, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f+t))) = y
	*(*int32)(unsafe.Add(a, _consts[37])) = -1
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(f)
	j = 45
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn2499(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if uint32(d+-262144) <= uint32(b) {
		goto d
	}
	goto a
e:
	r = Fn2503(m, i, g)
	a = m.M
	f = r
	goto f
b:
	return
}
func Fn963(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, x, ad, ae, af, y, b, c, ag, z, ah, ai, A, j, aj, ak int32
	var B, C, al, d, k, am, e, an, ao, D, E, ap, F, l, aq, G int32
	var ar, as, n, H, I, o, J, at, f, g, au, K, av, aw, L, p int32
	var ax, ay, N, O, az, h, q, aA, i, aB, aC, P, Q, aD, R, r int32
	var aE, aF, aG, s, S, T, aH, U, t, aI, V, W, aJ, X, u, aK int32
	var aL, Y, v, aM, Z, aa, aN, ab, w int32
	_, _, _, _, _, _, _, _, _, _, _ = ai, ak, am, ao, aw, ay, aA, aC, aE, aH, aK
	ac = 0
	x = *(*int32)(unsafe.Add(a, _consts[42]))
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
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l0) < uint32(ad) {
		goto d
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[43]))
	y = af + int32(uint32(l0)>>3)&536870910
	if l2 == ae {
		goto e
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[42]))
	if b == c {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[44]))
	z = ag + b<<2
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	if ah == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	ai = 0
	A = *(*int32)(unsafe.Add(a, _consts[45]))
	j = *(*int32)(unsafe.Add(a, _consts[46]))
	aj = *(*int32)(unsafe.Add(a, _consts[47]))
	if j != aj {
		d = A
		k = j
		goto f
	}
	ak = 0
	B = j<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[47])) = B
	C = Fn906(m, A, B<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[45])) = C
	al = *(*int32)(unsafe.Add(a, _consts[46]))
	d = C
	k = al
f:
	am = 0
	e = k + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = e
	*(*int32)(unsafe.Add(a, uint32(d+k<<2))) = c
	an = *(*int32)(unsafe.Add(a, _consts[47]))
	if e != an {
		F = d
		l = e
		goto g
	}
	ao = 0
	D = e<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[47])) = D
	E = Fn906(m, d, D<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[45])) = E
	ap = *(*int32)(unsafe.Add(a, _consts[46]))
	F = E
	l = ap
g:
	*(*int32)(unsafe.Add(a, _consts[46])) = l + 1
	*(*int32)(unsafe.Add(a, uint32(F+l<<2))) = b
b:
	return
h:
	aH = 16998820
	U = *(*int32)(unsafe.Add(a, _consts[48]))
	t = *(*int32)(unsafe.Add(a, _consts[49]))
	aI = *(*int32)(unsafe.Add(a, _consts[50]))
	if t != aI {
		X = U
		u = t
		goto i
	}
	V = t<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[50])) = V
	W = Fn906(m, U, V<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[48])) = W
	aJ = *(*int32)(unsafe.Add(a, _consts[49]))
	X = W
	u = aJ
i:
	*(*int32)(unsafe.Add(a, _consts[49])) = u + 1
	*(*int32)(unsafe.Add(a, uint32(X+u<<2))) = l0
	aK = 16998820
	aL = *(*int32)(unsafe.Add(a, _consts[42]))
	Y = *(*int32)(unsafe.Add(a, _consts[48]))
	v = *(*int32)(unsafe.Add(a, _consts[49]))
	aM = *(*int32)(unsafe.Add(a, _consts[50]))
	if v != aM {
		ab = Y
		w = v
		goto j
	}
	Z = v<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[50])) = Z
	aa = Fn906(m, Y, Z<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[48])) = aa
	aN = *(*int32)(unsafe.Add(a, _consts[49]))
	ab = aa
	w = aN
j:
	*(*int32)(unsafe.Add(a, _consts[49])) = w + 1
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
	G = *(*int32)(unsafe.Add(a, _consts[49]))
	if G == aq {
		goto a
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[48]))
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
	g = *(*int32)(unsafe.Add(a, _consts[42]))
	if f == g {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, _consts[44]))
	K = au + f<<2
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	if av == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	aw = 0
	L = *(*int32)(unsafe.Add(a, _consts[45]))
	p = *(*int32)(unsafe.Add(a, _consts[46]))
	ax = *(*int32)(unsafe.Add(a, _consts[47]))
	if p != ax {
		h = L
		q = p
		goto m
	}
	ay = 0
	N = p<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[47])) = N
	O = Fn906(m, L, N<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[45])) = O
	az = *(*int32)(unsafe.Add(a, _consts[46]))
	h = O
	q = az
m:
	aA = 0
	i = q + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = i
	*(*int32)(unsafe.Add(a, uint32(h+q<<2))) = g
	aB = *(*int32)(unsafe.Add(a, _consts[47]))
	if i != aB {
		R = h
		r = i
		goto n
	}
	aC = 0
	P = i<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[47])) = P
	Q = Fn906(m, h, P<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[45])) = Q
	aD = *(*int32)(unsafe.Add(a, _consts[46]))
	R = Q
	r = aD
n:
	*(*int32)(unsafe.Add(a, _consts[46])) = r + 1
	*(*int32)(unsafe.Add(a, uint32(R+r<<2))) = f
c:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[49]))
	aG = *(*int32)(unsafe.Add(a, _consts[48]))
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
func Fn964(m *base.Module, l0 int32) {
	a := m.M
	var b, p, h, q, r, i, e, s, t, j, k, u, c, f, v, d int32
	var w, x, l, n, y, o, g int32
	_, _, _, _ = r, t, v, x
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, _consts[42]))
		if l0 == b {
		} else {
			p = *(*int32)(unsafe.Add(a, _consts[44]))
			h = p + l0<<2
			q = *(*int32)(unsafe.Add(a, uint32(h)))
			if q == b {
			} else {
				*(*int32)(unsafe.Add(a, uint32(h))) = b
				r = 0
				i = *(*int32)(unsafe.Add(a, _consts[45]))
				e = *(*int32)(unsafe.Add(a, _consts[46]))
				s = *(*int32)(unsafe.Add(a, _consts[47]))
				if e != s {
					c = i
					f = e
				} else {
					t = 0
					j = e<<1 + 64
					*(*int32)(unsafe.Add(a, _consts[47])) = j
					k = Fn906(m, i, j<<2)
					a = m.M
					*(*int32)(unsafe.Add(a, _consts[45])) = k
					u = *(*int32)(unsafe.Add(a, _consts[46]))
					c = k
					f = u
				}
				v = 0
				d = f + 1
				*(*int32)(unsafe.Add(a, _consts[46])) = d
				*(*int32)(unsafe.Add(a, uint32(c+f<<2))) = b
				w = *(*int32)(unsafe.Add(a, _consts[47]))
				if d != w {
					o = c
					g = d
				} else {
					x = 0
					l = d<<1 + 64
					*(*int32)(unsafe.Add(a, _consts[47])) = l
					n = Fn906(m, c, l<<2)
					a = m.M
					*(*int32)(unsafe.Add(a, _consts[45])) = n
					y = *(*int32)(unsafe.Add(a, _consts[46]))
					o = n
					g = y
				}
				*(*int32)(unsafe.Add(a, _consts[46])) = g + 1
				*(*int32)(unsafe.Add(a, uint32(o+g<<2))) = l0
			}
		}
	}
	return
}
func Fn966(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, d, q, b, r, f, s, t, u, c, v, w, x, y, g int32
	var z, h, A, i, B, C, D, j, E, k, l, F int32
	var e, n, G, H float64
	_, _ = z, E
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[42]))
	d = *(*int32)(unsafe.Add(a, _consts[43]))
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(b) < uint32(f) {
		c = r
		goto c
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(t) <= uint32(b) {
		c = s
		goto c
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d+int32(uint32(b)>>3)&536870910))))
	c = u
c:
	*(*int32)(unsafe.Add(a, _consts[42])) = c
	if uint32(l1) < uint32(f) {
		goto a
	}
	if c != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+int32(uint32(l1)>>3)&536870910))))
	*(*int32)(unsafe.Add(a, _consts[42])) = v
a:
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn2516(m, G, w)
	a = m.M
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[43]))
	if y == x {
		goto b
	}
d:
	g = *(*int32)(unsafe.Add(a, _consts[52]))
	if g < 1 {
		goto g
	}
	z = 0
	h = g + -1
	*(*int32)(unsafe.Add(a, _consts[52])) = h
	A = *(*int32)(unsafe.Add(a, _consts[53]))
	i = A + h<<3
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn2515(m, B, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, _consts[42])) = p
	return
g:
	D = 0
	j = *(*int32)(unsafe.Add(a, _consts[54]))
	if j == D {
		goto b
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = j + -1
	k = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = (k + 1) & 15
	l = k << 4
	H = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	F = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	Fn2516(m, H, F)
	a = m.M
	goto d
	goto b
}
func Fn977(m *base.Module) {
	b := m.M
	var d, e, a, f, g, h, i int32
	var c, j, k int64
	_, _ = d, h
	d = 0
	e = m.G0
	a = e - 112
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[58]))
	*(*int32)(unsafe.Add(b, _consts[58])) = f + 1
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = -4611686018427387904
	j = *(*int64)(unsafe.Add(b, _consts[59]))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	k = *(*int64)(unsafe.Add(b, _consts[60]))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	Fn1718(m, a+48, a+32, a+16, a, 2, a+96)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = 0
	i = *(*int32)(unsafe.Add(b, _consts[58]))
	*(*int32)(unsafe.Add(b, _consts[58])) = i + -1
	m.G0 = a + 112
	return
}
func Fn1001(m *base.Module, l0 int32, l1 int32) {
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
	d = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1127(m, b+48, b+32, b+16)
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
	Fn989(m, l0, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1012(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, z, b, A, k, B, C, l, D, E, n, h, F, o, c, G int32
	var p, g, i, d, H, I, J, K, L, N, O, e, q, j, P, r int32
	var s, Q, R, S, T, U int32
	var V, f, t, W float64
	var u, X, v, Y, w, x int64
	_, _, _ = y, D, Q
	y = 0
	z = m.G0
	b = z - 64
	m.G0 = b
	V = *(*float64)(unsafe.Add(a, _consts[61]))
	A = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_s(A)
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	X = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	k = base.I32_trunc_sat_f64_u(V)
	Fn2586(m, b+48, k, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_s(l1)
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn2586(m, b+48, k, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	l = b + 48
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[62]))
	n = E + 4
	h = *(*int32)(unsafe.Add(a, _consts[63]))
	if n <= h {
		goto e
	}
	if h != 0 {
		goto f
	}
	f = float64(4096)
g:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto c
	}
	o = base.I32_trunc_sat_f64_s(f)
h:
	c = o
i:
	if c < n {
		c = c << 1
		goto i
	}
	if uint32(c) < 8193 {
		goto j
	}
	G = Fn2503(m, c, 0)
	a = m.M
	e = G
a:
	q = 2147483647
	if uint32(e) < uint32(q) {
		goto k
	}
	j = q
l:
	t = *(*float64)(unsafe.Add(a, _consts[64]))
	if base.F64_eq(t, float64(0)) != 0 {
		goto d
	}
	P = 0
	r = *(*int32)(unsafe.Add(a, _consts[62]))
	if r == P {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, s+j, s+base.I32_trunc_sat_f64_u(t), r)
d:
	*(*int64)(unsafe.Add(a, _consts[65])) = 195
	Q = 0
	*(*float64)(unsafe.Add(a, _consts[64])) = base.F64_convert_i32_u(j)
	*(*int32)(unsafe.Add(a, _consts[63])) = c
e:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l))) = w
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, _consts[64]))
	T = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(W)+T))) = R
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	U = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = U + 4
	m.G0 = b + 64
	return
b:
	return
c:
	F = Fn2490(m, f)
	a = m.M
	o = F
	goto h
f:
	f = base.F64_convert_i32_s(h)
	goto g
j:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+7)>>3))+uint32(_consts[66]))))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[7]))))
	i = p * 12
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	if uint32(H) <= uint32(d) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8]))) = d + g
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	K = 254
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(d)>>4)))) = uint8(K)
	if g == I {
		e = d
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, N+d, L, g)
	e = d
	goto a
m:
	O = Fn2503(m, g, 0)
	a = m.M
	e = O
	goto a
k:
	j = e
	goto l
}
func Fn1041(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, g, l int32
	var e, n, d float64
	var f, h, i, o, p, q, c, r, s, t, u int64
	j = m.G0
	b = j - 80
	m.G0 = b
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(f) != 7 {
		d = e
		c = f
		goto b
	}
	if base.I32_trunc_sat_f64_u(e) == 0 {
		d = e
		c = f
		goto b
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1127(m, b+48, b+32, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+48))
	q = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d = n
	c = q
b:
	g = base.I32_wrap_i64(c)
	if g != 5 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
a:
	m.G0 = b + 80
	return
c:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = d
	if g&-129 == 67 {
		r = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
		s = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0))) = s
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn982(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn1067(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, v, c, a float64
	var w, n, g, x, h, i, o, d, p, q, e, j, r, s, k, l int32
	var t, u int32
	var y int64
	f = float64(0)
	w = 0
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	v = *(*float64)(unsafe.Add(b, uint32(l0)))
	g = n + base.I32_trunc_sat_f64_u(v)
	x = *(*int32)(unsafe.Add(b, uint32(g)+4))
	h = *(*int32)(unsafe.Add(b, uint32(g)+8))
	i = *(*int32)(unsafe.Add(b, uint32(n+(x-h)+-4)))
	if i < w {
		a = f
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	if -1 < o {
		l = o
		goto c
	}
	y = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	d = base.I32_wrap_i64(y)
	if 83 <= d {
		goto f
	}
	e = 1
b:
	j = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if -1 < j {
		goto g
	}
	if i < h {
		a = f
		goto a
	}
	c = base.F64_floor(base.F64_div(base.F64_convert_i32_s(i-h), base.F64_convert_i32_u(e)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto d
	}
	k = base.I32_trunc_sat_f64_s(c)
h:
	if k < 0 {
		a = f
		goto a
	}
	l = k
c:
	a = base.F64_convert_i32_u(l)
a:
	if base.F64_gt(a, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(a, float64(2.147483648e+09)) == 0 {
		goto e
	}
	return base.I32_trunc_sat_f64_s(a)
f:
	if !(85 <= uint32(d)) {
		e = 2
		goto b
	}
	if !(87 <= uint32(d)) {
		e = 4
		goto b
	}
	if d == 90 {
		goto i
	}
	p = 8
j:
	if d == 89 {
		goto k
	}
	q = p
l:
	e = q
	goto b
i:
	p = 4
	goto j
k:
	q = 2
	goto l
d:
	if base.F64_lt(c, float64(0)) != 0 {
		goto m
	}
	r = 2147483647
n:
	if base.F64_ne(c, c) != 0 {
		goto o
	}
	s = r
p:
	k = s
	goto h
g:
	if j*e+h <= i {
		l = j
		goto c
	}
	a = f
	goto a
m:
	r = -2147483648
	goto n
o:
	s = 0
	goto p
e:
	if base.F64_lt(a, float64(0)) != 0 {
		goto q
	}
	t = 2147483647
r:
	if base.F64_ne(a, a) != 0 {
		goto s
	}
	u = t
t:
	return u
q:
	t = -2147483648
	goto r
s:
	u = 0
	goto t
}
func Fn1089(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, j, e, t, f, g, k, c, l, n, d, o, h, p, q, r int32
	var i int32
	var u, b float64
	s = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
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
func Fn1091(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1001(m, b+32, b+16)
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
	r = *(*int32)(unsafe.Add(a, _consts[0]))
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
	D = Fn2490(m, k)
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
	E = Fn2490(m, d)
	a = m.M
	v = E
	goto n
}
func Fn1092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[0]))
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
	v = *(*int32)(unsafe.Add(a, _consts[0]))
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
	K = Fn2490(m, n)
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
	L = Fn2490(m, b)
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
func Fn1102(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, s, F, G, H, I, j, c, d, t, u, J, v, w, k int32
	var f, K, L, N, O, e, x, y, l, n, g, h, i, P, z, Q int32
	var A, R, S, o, p, B, q, r, C, T, D, U int32
	var V, W, X float64
	var Y, Z, aa, ab, ac, ad, ae, af, ag int64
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
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Y&4294967167 != 67 {
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
i:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ae
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I != 195 {
		goto c
	}
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(W)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(c+j)))
	t = d << 1
	u = t + 6
	if uint32(u) < 8193 {
		goto j
	}
	J = Fn2503(m, u, 67)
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
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn1458(m, b+32, b, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 56
	X = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(X))
	m.G0 = b + 48
	return
g:
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(V) != 0 {
		goto b
	}
	Fn2501(m, 42, 40608)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 40608)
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
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	Fn982(m, b+32, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+13)>>3))+uint32(_consts[66]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[7]))))
	k = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	if !(uint32(K) <= uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = f + w
		L = *(*int32)(unsafe.Add(a, _consts[10]))
		N = 67
		*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(f)>>4)))) = uint8(N)
		e = f
		goto d
	}
	O = Fn2503(m, w, 67)
	a = m.M
	e = O
	goto d
}
func Fn1108(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(c+j)))
	t = d << 1
	u = t + 6
	if uint32(u) < 8193 {
		goto j
	}
	J = Fn2503(m, u, 67)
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
	Fn1460(m, l0, b+16, b)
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
	Fn2501(m, 42, 37288)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 37288)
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
	Fn982(m, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+13)>>3))+uint32(_consts[66]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[7]))))
	k = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	if !(uint32(K) <= uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = f + w
		L = *(*int32)(unsafe.Add(a, _consts[10]))
		N = 67
		*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(f)>>4)))) = uint8(N)
		e = f
		goto d
	}
	O = Fn2503(m, w, 67)
	a = m.M
	e = O
	goto d
}
func Fn1112(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, s, F, G, H, I, j, c, d, t, u, J, v, w, k int32
	var f, K, L, N, O, e, x, y, l, n, g, h, i, P, z, Q int32
	var A, R, S, o, p, B, q, r, C, T, D, U int32
	var V, W float64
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
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(W)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(c+j)))
	t = d << 1
	u = t + 6
	if uint32(u) < 8193 {
		goto j
	}
	J = Fn2503(m, u, 67)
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
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	Fn1095(m, l0, b, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.G0 = b + 48
	return
g:
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(V) != 0 {
		goto b
	}
	Fn2501(m, 42, 33952)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 33952)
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
	Fn982(m, b+32, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+13)>>3))+uint32(_consts[66]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[7]))))
	k = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	if !(uint32(K) <= uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = f + w
		L = *(*int32)(unsafe.Add(a, _consts[10]))
		N = 67
		*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(f)>>4)))) = uint8(N)
		e = f
		goto d
	}
	O = Fn2503(m, w, 67)
	a = m.M
	e = O
	goto d
}
func Fn1113(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, s, F, G, H, I, j, c, d, t, u, J, v, w, k int32
	var f, K, L, N, O, e, x, y, l, n, g, h, i, P, z, Q int32
	var A, R, S, o, p, B, q, r, C, T, D, U int32
	var V, W float64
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
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(W)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(c+j)))
	t = d << 1
	u = t + 6
	if uint32(u) < 8193 {
		goto j
	}
	J = Fn2503(m, u, 67)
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
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	Fn1095(m, l0, b, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.G0 = b + 48
	return
g:
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(V) != 0 {
		goto b
	}
	Fn2501(m, 42, 38752)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 38752)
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
	Fn982(m, b+32, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+13)>>3))+uint32(_consts[66]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[7]))))
	k = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	if !(uint32(K) <= uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = f + w
		L = *(*int32)(unsafe.Add(a, _consts[10]))
		N = 67
		*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(f)>>4)))) = uint8(N)
		e = f
		goto d
	}
	O = Fn2503(m, w, 67)
	a = m.M
	e = O
	goto d
}
func Fn1130(m *base.Module, l0 int32, l1 int32) {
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
			j = Fn2594(m, b+16, b)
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
func Fn1147(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, e, l, n, c, o, d, f, g, h, p, q, r, s int32
	var i, t float64
	var j, u, v, w, x, y, z, A int64
	k = m.G0
	b = k - 96
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e < 6 {
		goto b
	}
	if e&-129 == 67 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	c = Fn2481(m, n, 7)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = l + c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 281474976841728
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	i = base.F64_convert_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = i
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn1148(m, b+64, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q != 0 {
		goto e
	}
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto f
	}
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn1249(m, b+64, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 96
	return
b:
	Fn2501(m, 42, 31616)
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
c:
	h = f
	goto d
}
func Fn1152(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1133(m, b+32, b+16, b)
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
	Fn2501(m, 42, 41304)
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
func Fn1159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, f, i, e, g, j, k, h, l, r, s, t, u, v, n int32
	var o, w, p, x, y, q, c int32
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[0]))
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
	x = *(*int32)(unsafe.Add(a, _consts[67]))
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
	u = *(*int32)(unsafe.Add(a, _consts[68]))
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
func Fn1174(m *base.Module, l0 int32, l1 int32) {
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
	e = 4678161391931097088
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
	Fn993(m, a+128, a+64, a+48, a+32, a+16)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn2499(m, a)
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
func Fn1176(m *base.Module, l0 int32, l1 int32) {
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
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = C + l1*24
	av = *(*float64)(unsafe.Add(a, _consts[69]))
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
			G = *(*int32)(unsafe.Add(a, _consts[0]))
			H = G + l*24
			aw = *(*float64)(unsafe.Add(a, _consts[69]))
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
					Fn1176(m, n, r)
					a = m.M
					at = 0
					ax = *(*float64)(unsafe.Add(a, _consts[69]))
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
			ay = *(*float64)(unsafe.Add(a, _consts[69]))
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
func Fn1180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = *(*float64)(unsafe.Add(a, _consts[70]))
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	b7 = *(*float64)(unsafe.Add(a, _consts[70]))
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
	*(*int32)(unsafe.Add(a, _consts[71])) = D
	n = D - l0
	bH = 0
	aE = *(*int32)(unsafe.Add(a, _consts[72]))
	if aE&2 == bH {
		d = n
		goto e
	}
	if n < 1 {
		d = n
		goto e
	}
	bI = Fn1178(m, l0, n, base.B2i32(aE&144 == 0))
	a = m.M
	d = bI
e:
	b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ne(b8, float64(0)) != 0 {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	V = d
	W = bJ
x:
	if V != 1 {
		goto a
	}
	ce = *(*float64)(unsafe.Add(a, _consts[70]))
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
	*(*int32)(unsafe.Add(a, _consts[71])) = l0
	b4 = Fn1018(m, 3, b3)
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
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = d + l0
	if d < 2 {
		goto A
	}
	bK = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	b9 = *(*float64)(unsafe.Add(a, _consts[70]))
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
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = *(*float64)(unsafe.Add(a, _consts[70]))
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
	*(*int32)(unsafe.Add(a, _consts[71])) = L
	N = L - l0
	O = 1114111
	bP = 0
	bQ = m.G0
	s = bQ - 16
	m.G0 = s
	P = *(*int32)(unsafe.Add(a, _consts[71]))
	if N < 1 {
		v = bP
		T = P
		goto i
	}
	bR = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = *(*float64)(unsafe.Add(a, _consts[70]))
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
	Fn1020(m, s, 1)
	a = m.M
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[71]))
	bA = *(*float64)(unsafe.Add(a, _consts[70]))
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
	bV = *(*int32)(unsafe.Add(a, _consts[71]))
	bl = bV + 1
	*(*int32)(unsafe.Add(a, _consts[71])) = bl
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
	Fn1020(m, s, 1)
	a = m.M
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*int32)(unsafe.Add(a, _consts[71]))
	cc = *(*float64)(unsafe.Add(a, _consts[70]))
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
	b0 = *(*int32)(unsafe.Add(a, _consts[71]))
	bs = b0 + 1
	*(*int32)(unsafe.Add(a, _consts[71])) = bs
	bt = bs
R:
	m.G0 = s + 16
	U = bt - P
	bu = U << 3
	if bu == 0 {
		goto U
	}
	cd = *(*float64)(unsafe.Add(a, _consts[70]))
	bv = aF + base.I32_trunc_sat_f64_u(cd)
	bw = 3
	base.MemoryCopy(m, bv+l0<<(uint(bw)%32), bv+(N+l0)<<(uint(bw)%32), bu)
U:
	*(*int32)(unsafe.Add(a, _consts[71])) = U + l0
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
	by = Fn1018(m, 2, b5)
	a = m.M
	cf = *(*float64)(unsafe.Add(a, _consts[69]))
	bz = W + by*24 + base.I32_trunc_sat_f64_u(cf)
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = l0
	return by
}
func Fn1196(m *base.Module) int32 {
	a := m.M
	var h, d, g, i, j, k, l, n, o, b, p, q, e, r, s, t int32
	var u, v, w, f, c int32
	var x, y, z, A, B, C float64
	_, _, _, _, _ = h, i, l, r, u
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[73]))
	g = *(*int32)(unsafe.Add(a, _consts[74]))
	if g <= d {
		b = -1
	} else {
		x = *(*float64)(unsafe.Add(a, _consts[75]))
		if base.F64_eq(x, float64(0)) != 0 {
			l = 0
			n = *(*int32)(unsafe.Add(a, _consts[0]))
			z = *(*float64)(unsafe.Add(a, _consts[76]))
			o = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(z)+d)+4)))
			b = o
		} else {
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[0]))
			y = *(*float64)(unsafe.Add(a, _consts[76]))
			k = int32(*(*uint16)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(y)+d<<1)+4)))
			b = k
		}
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 1
	if b&-1024 != 55296 {
		c = b
	} else {
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[72]))
		if q&144 == p {
			c = b
		} else {
			e = d + 1
			if g <= e {
				c = b
			} else {
				A = *(*float64)(unsafe.Add(a, _consts[75]))
				if base.F64_eq(A, float64(0)) != 0 {
					u = 0
					v = *(*int32)(unsafe.Add(a, _consts[0]))
					C = *(*float64)(unsafe.Add(a, _consts[76]))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(C)+e)+4)))
					f = w
				} else {
					r = 0
					s = *(*int32)(unsafe.Add(a, _consts[0]))
					B = *(*float64)(unsafe.Add(a, _consts[76]))
					t = int32(*(*uint16)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(B)+e<<1)+4)))
					f = t
				}
				if f&64512 != 56320 {
					c = b
				} else {
					*(*int32)(unsafe.Add(a, _consts[77])) = 2
					c = b<<10 + f + -56613888
				}
			}
		}
	}
	return c
}
func Fn1207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[71]))
	if l1 < 1 {
		l = g
		goto a
	}
	if l3 < 1 {
		l = g
		goto a
	}
	v = 0
	aq = *(*float64)(unsafe.Add(a, _consts[70]))
	w = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[71]))
	E = (Z + 1) << 3
	r = *(*int32)(unsafe.Add(a, _consts[78]))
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
	ab = Fn2503(m, b, 0)
	a = m.M
	d = ab
b:
	H = 2147483647
	if uint32(d) < uint32(H) {
		goto q
	}
	t = H
r:
	S = *(*float64)(unsafe.Add(a, _consts[70]))
	if base.F64_eq(S, float64(0)) != 0 {
		goto d
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[71]))
	I = ak << 3
	if I == aj {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, J+t, J+base.I32_trunc_sat_f64_u(S), I)
d:
	*(*int64)(unsafe.Add(a, _consts[79])) = 195
	al = 0
	*(*float64)(unsafe.Add(a, _consts[70])) = base.F64_convert_i32_u(t)
	*(*int32)(unsafe.Add(a, _consts[78])) = b
k:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(f))) = V
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[71]))
	T = *(*float64)(unsafe.Add(a, _consts[70]))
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
	ap = *(*int32)(unsafe.Add(a, _consts[71]))
	P = ap + 1
	*(*int32)(unsafe.Add(a, _consts[71])) = P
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
	aa = Fn2490(m, e)
	a = m.M
	F = aa
	goto n
l:
	e = base.F64_convert_i32_s(r)
	goto m
p:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[66]))))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[7]))))
	s = G * 12
	c = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	if uint32(ac) <= uint32(c) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8]))) = c + j
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	af = 254
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(c)>>4)))) = uint8(af)
	if j == ad {
		d = c
		goto b
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ah+c, ag, j)
	d = c
	goto b
u:
	ai = Fn2503(m, j, 0)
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
func Fn1215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, c, d, k, l, n int32
	var e, f, o float64
	var p, q, g, r, s, t, h int64
	i = m.G0
	b = i - 80
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn1216(m, b+48, b+16, b)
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
	k = Fn2487(m, b+32)
	a = m.M
	if k != 0 {
		goto b
	}
	goto a
d:
	return
}
func Fn1237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h int32
	var e, c, i, j, k, l int64
	var n float64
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
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(n) == 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn1365(m, l0, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
f:
	m.G0 = b + 80
	return
a:
	Fn2501(m, 42, 5200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto f
c:
	return
}
func Fn1251(m *base.Module, l0 int32, l1 int32) {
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
	Fn1131(m, b+32, b+16)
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
	Fn2501(m, 42, 5720)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn1412(m, l0, base.I32_wrap_i64(c))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
c:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn1129(m, b+48, b)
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
func Fn1252(m *base.Module, l0 int32, l1 int32) {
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
	Fn1245(m, b+48, b+32)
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
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(x))+4)))
	c = base.F64_convert_i32_u(o & 1)
	goto a
d:
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn1129(m, b+48, b)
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
	j = Fn2487(m, b+16)
	a = m.M
	c = base.F64_convert_i32_u(base.B2i32(j == 0))
	goto a
}
func Fn1253(m *base.Module, l0 int32, l1 int32) {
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
	Fn1254(m, b+48, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_ne(v, float64(0)) != 0 {
		goto b
	}
	Fn2501(m, 42, 56936)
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
	k = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn1129(m, b+32, b)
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
func Fn1257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1256(m, b+64, b+48, b+32, b+16, b)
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
func Fn1263(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h int32
	var e, c, i, j, k, l int64
	var n float64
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
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(n) == 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn1365(m, l0, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
f:
	m.G0 = b + 80
	return
a:
	Fn2501(m, 42, 5200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto f
c:
	return
}
func Fn1266(m *base.Module, l0 int32, l1 int32) {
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
	Fn1131(m, l0, b+16)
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
	Fn1129(m, b+32, b)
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
func Fn1301(m *base.Module, l0 float64, l1 int64, l2 int64) float64 {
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
func Fn1304(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, c, d, k, l, n int32
	var e, f, o float64
	var p, q, g, r, s, t, h int64
	i = m.G0
	b = i - 80
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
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
	o = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn1039(m, b+64, b+16, b)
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
	k = Fn2487(m, b+32)
	a = m.M
	if k != 0 {
		goto b
	}
	goto a
d:
	return
}
func Fn1350(m *base.Module) int32 {
	b := m.M
	var g, a, h, i, j, k, l int32
	var c, d, e, f, n, o, p, q, r int64
	g = m.G0
	a = g - 144
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = *(*int32)(unsafe.Add(b, _consts[80]))
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[80])) = 1
	d = 4678164690465980416
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	Fn1129(m, a+128, a+48)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4644477853214179328
	j = Fn1351(m)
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
	Fn1516(m, a+64, a+32, a+16, a, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = a + 144
	return 57712
a:
	return 0
}
func Fn1353(m *base.Module) int32 {
	b := m.M
	var g, a, h, i, j, k, l int32
	var c, d, e, f, n, o, p, q, r int64
	g = m.G0
	a = g - 144
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = *(*int32)(unsafe.Add(b, _consts[81]))
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[81])) = 1
	d = 4678166889489235968
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	Fn1129(m, a+128, a+48)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4644477853214179328
	j = Fn1354(m)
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
	Fn1516(m, a+64, a+32, a+16, a, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = a + 144
	return 57728
a:
	return 0
}
func Fn1363(m *base.Module, l0 int32, l1 int32) {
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
	Fn1001(m, b+16, b)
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
func Fn1367(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, b, H, l, n, j, e, I, J, K, L, c, N, f, o int32
	var p, O, q, P, r, s, Q, g, R, t, S, u, v, T, U, V int32
	var w, x, k, h, W, X, Y, Z, d, aa, y, i, z, A, ab, ac int32
	var ad, ae, af, ag int32
	var B, C, ah, ai, D, aj, E, ak int64
	var al float64
	F = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[7]))))
	j = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	I = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	if uint32(I) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = e + n
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	K = 37
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(e)>>4)))) = uint8(K)
	c = e
d:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(N+c))) = F
	f = c + 32
	o = 0
e:
	p = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	q = O + f
	*(*uint8)(unsafe.Add(a, uint32(q+-16))) = uint8(p)
	B = 0
	*(*int64)(unsafe.Add(a, uint32(q+-24))) = B
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	r = P + f
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = B
	s = o + 2
	if 2 != s {
		f = f + 32
		o = s
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Q+c)+4)) = 2
	g = H + c
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = al
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto b
	}
	R = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if t == R {
		goto b
	}
	if uint32(c) < uint32(t) {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	u = int32(uint32(c) >> 5)
	v = S + u&134217472 + u&224
	ah = *(*int64)(unsafe.Add(a, uint32(v)))
	ai = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if ah&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ai^-1) == 0 {
		goto b
	}
f:
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(c)>>9)))) = uint8(U)
b:
	V = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	w = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[7]))))
	k = w * 12
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	if uint32(W) <= uint32(h) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = h + x
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = 72
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(h)>>4)))) = uint8(Y)
	d = h
h:
	aa = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	i = y + d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	z = d + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	base.MemoryFill(m, y+z, int32(0), int32(32))
	A = *(*int32)(unsafe.Add(a, _consts[83]))
	ab = Fn2579(m, A+2, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(ab)
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	aj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	Fn2578(m, d, 0, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn2579(m, A+3, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(ae)
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	ak = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	Fn2578(m, d, 1, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 48
	return
c:
	L = Fn2503(m, n, 37)
	a = m.M
	c = L
	goto d
g:
	Z = Fn2503(m, x, 72)
	a = m.M
	d = Z
	goto h
a:
	return
}
func Fn1381(m *base.Module, l0 int32, l1 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	e = float64(2616)
f:
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 16
	return
c:
	Fn2501(m, 42, 32560)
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
	e = float64(2608)
	goto f
g:
	return
}
func Fn1382(m *base.Module, l0 int32, l1 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2501(m, 42, 40176)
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
func Fn1387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn2501(m, 42, 40896)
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
	Fn2446(m, l0, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 80
		return
	}
b:
	return
}
func Fn1389(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h int32
	var c, i, j, k, l, n, o, p, d int64
	e = m.G0
	b = e - 96
	m.G0 = b
	f = Fn1321(m)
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
	l = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn1513(m, b+64, b+48, b+32, b+16, b)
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
func Fn1391(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j int32
	var c, d, e, k, l, n, o, p, f int64
	g = m.G0
	b = g - 112
	m.G0 = b
	h = Fn1321(m)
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
	Fn1513(m, b+64, b+48, b+32, b+16, b)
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
func Fn1396(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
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
	n = Fn1376(m, b+48)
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
	f = Fn1377(m, b+32, b+16, b)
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
	Fn2501(m, 42, 3984)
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
func Fn1404(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, d, l, n, e int32
	var o, p, q, r, s, t, u, v, w, x int64
	var f, h, c, y, g float64
	i = m.G0
	b = i - 48
	m.G0 = b
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if o == 1 {
		d = l1
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 1 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	d = b + 32
a:
	f = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if t == 1 {
		e = l2
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l != 1 {
		goto e
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	e = b + 32
b:
	h = math.Float64frombits(uint64(0x7ff8000000000000))
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(c, c) != 0 {
		g = h
		goto c
	}
	if base.F64_ne(f, float64(1))&base.F64_ne(f, float64(-1)) != 0 {
		goto f
	}
	if base.F64_eq(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		g = h
		goto c
	}
f:
	y = Fn1299(m, f, c)
	a = m.M
	g = y
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 48
	return
d:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	Fn989(m, b+32, b+16)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = b + 32
		goto a
	}
g:
	return
e:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn989(m, b+32, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	e = b + 32
	goto b
}
func Fn1406(m *base.Module, l0 int32, l1 int32) {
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
	Fn989(m, b+16, b)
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
func Fn1416(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var j, a, f, g, c, k, l, n, o int32
	var p, e float64
	var h, q, d, r, s, t, u, i int64
	j = m.G0
	a = j - 144
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = 72
	p = *(*float64)(unsafe.Add(b, _consts[86]))
	f = base.I32_trunc_sat_f64_u(p)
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
	k = *(*int32)(unsafe.Add(b, _consts[62]))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = base.F64_convert_i32_s(k)
	h = 1
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = h
	q = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = q
	Fn2578(m, f, c, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
f:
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
	n = *(*int32)(unsafe.Add(b, _consts[62]))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = base.F64_convert_i32_s(n)
	d = 1
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	r = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	t = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = u
	Fn1126(m, a+96, a+48, a+32, a+16)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		goto f
	}
e:
	return
}
func Fn1417(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e int64
	var b, i, j, f, g, k, l, n int32
	var o, h, p float64
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b = base.I32_wrap_i64(c)
	if b != 9 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(o))+4)))
	if l2&j != 0 {
		goto d
	}
	h = float64(0)
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	return
c:
	if b&-129 == 67 {
		goto a
	}
	if b < 6 {
		goto a
	}
	d = c & 4294967295
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = base.I32_trunc_sat_f64_u(p)
	g = 0
	if base.B2i32(d != 7)|base.B2i32(f != g) == g {
		goto a
	}
	k = Fn1337(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if d != 7 {
		goto a
	}
	if k != f {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	return
d:
	h = float64(1)
	goto e
a:
	Fn2501(m, 42, 37392)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn1424(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	if base.I32_trunc_sat_f64_u(h) != 57656 {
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
	*(*int64)(unsafe.Add(a, _consts[87])) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[88])) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 32
	return
a:
	Fn2501(m, 42, 44496)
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
	Fn982(m, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
d:
	return
}
func Fn1425(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	if base.I32_trunc_sat_f64_u(h) != 57656 {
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
	*(*int64)(unsafe.Add(a, _consts[87])) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[88])) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 32
	return
a:
	Fn2501(m, 42, 44496)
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
	Fn982(m, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
d:
	return
}
func Fn1426(m *base.Module, l0 int32, l1 int32) {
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
	if int32(uint32(k&8)>>3) != 0 {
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
	l = Fn1337(m)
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
	Fn2501(m, 42, 37392)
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
func Fn1427(m *base.Module, l0 int32, l1 int32) {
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
	if int32(uint32(k&64)>>6) != 0 {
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
	l = Fn1337(m)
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
	Fn2501(m, 42, 37392)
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
func Fn1428(m *base.Module, l0 int32, l1 int32) {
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
	if int32(uint32(k&2)>>1) != 0 {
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
	l = Fn1337(m)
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
	Fn2501(m, 42, 37392)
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
func Fn1429(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn1337(m)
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
	Fn2501(m, 42, 37392)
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
func Fn1430(m *base.Module, l0 int32, l1 int32) {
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
	if int32(uint32(k&32)>>5) != 0 {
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
	l = Fn1337(m)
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
	Fn2501(m, 42, 37392)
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
func Fn1431(m *base.Module, l0 int32, l1 int32) {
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
	if int32(uint32(k&16)>>4) != 0 {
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
	l = Fn1337(m)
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
	Fn2501(m, 42, 37392)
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
func Fn1432(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn1337(m)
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
	Fn2501(m, 42, 37392)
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
func Fn1435(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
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
	n = Fn1376(m, b+48)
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
	f = Fn1377(m, b+32, b+16, b)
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
	Fn2501(m, 42, 40736)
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
func Fn1440(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2501(m, 42, 3824)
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
	Fn1395(m, l0, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto d
	}
e:
	return
}
func Fn1443(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+d)+8))
	if f == n {
		c = h
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	o = Fn1376(m, b+48)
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
	g = Fn1377(m, b+32, b+16, b)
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
	Fn2501(m, 42, 40784)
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
func Fn1452(m *base.Module, l0 int32, l1 int32) {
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
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if ah != 0 {
		goto k
	}
	Fn2505(m)
	a = m.M
	goto b
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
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
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+23)>>3))+uint32(_consts[66]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[7]))))
	r = F * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	ar = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	if uint32(ar) <= uint32(i) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))) = i + G
	as = *(*int32)(unsafe.Add(a, _consts[10]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ao
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	aL = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aL) >> 20)
	ap = *(*int32)(unsafe.Add(a, _consts[90]))
	aq = Fn2475(m, ap, 16784746, b)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8]))) = h + D
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(h)>>4)))) = uint8(C)
	E = h
	goto c
k:
	ai = 0
	aH = *(*int64)(unsafe.Add(a, _consts[91]))
	aI = *(*int64)(unsafe.Add(a, _consts[92]))
	O = aH + aI
	u = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	aJ = *(*int64)(unsafe.Add(a, _consts[94]))
	if aJ < 51 {
		w = u
		goto r
	}
	aK = *(*int64)(unsafe.Add(a, _consts[95]))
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
	T = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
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
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2524(m, O)
	a = m.M
C:
	if uint32(e) < 8193 {
		goto D
	}
	aj = Fn2525(m, e, C)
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
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[66]))))
	ak = Fn2523(m, p)
	a = m.M
	if ak == 0 {
		goto p
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[7]))))
	q = p * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	al = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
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
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	if av != 0 {
		goto E
	}
	Fn2505(m)
	a = m.M
	goto d
F:
	g = J
	goto a
G:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aC
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	aQ = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aQ) >> 20)
	aD = *(*int32)(unsafe.Add(a, _consts[90]))
	aE = Fn2475(m, aD, 16784746, c)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8]))) = j + I
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(j)>>4)))) = uint8(H)
	J = j
	goto e
E:
	aw = 0
	aM = *(*int64)(unsafe.Add(a, _consts[91]))
	aN = *(*int64)(unsafe.Add(a, _consts[92]))
	X = aM + aN
	x = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	aO = *(*int64)(unsafe.Add(a, _consts[94]))
	if aO < 51 {
		z = x
		goto I
	}
	aP = *(*int64)(unsafe.Add(a, _consts[95]))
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
	ac = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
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
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2524(m, X)
	a = m.M
T:
	if uint32(f) < 8193 {
		goto U
	}
	ax = Fn2525(m, f, H)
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
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[66]))))
	ay = Fn2523(m, s)
	a = m.M
	if ay == 0 {
		goto G
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[7]))))
	t = s * 12
	j = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8])))
	az = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
	if uint32(az) <= uint32(j) {
		f = I
		goto d
	}
	goto H
l:
	N = K
	goto m
}
func Fn1469(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[96]))
	k = j + 1
	*(*int32)(unsafe.Add(a, _consts[96])) = k
	A = *(*int32)(unsafe.Add(a, _consts[97]))
	if j < A {
		p = k
		goto b
	}
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[96]))
	d = *(*int32)(unsafe.Add(a, _consts[97]))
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
	*(*int32)(unsafe.Add(a, _consts[97])) = c
	n = c
f:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[98]))
	o = Fn906(m, D, n*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[98])) = o
	if o != 0 {
		goto j
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = L + -1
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
	Fn983(m, b+32, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto l
	}
	goto c
b:
	F = *(*int32)(unsafe.Add(a, _consts[98]))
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
	E = *(*int32)(unsafe.Add(a, _consts[96]))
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
	Fn20(m, f, u)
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
func Fn1484(m *base.Module, l0 int32, l1 int32) {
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
	Fn2501(m, 42, 40240)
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
func Fn1486(m *base.Module, l0 int32, l1 int32) {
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
	Fn1006(m, b+32, b, 0)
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
	Fn2501(m, 42, 5760)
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
	Fn1146(m, b+32, b+16, 5)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
b:
	return
}
func Fn1518(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, e, f, l, d, n, g, h int32
	var o, i, p float64
	var c, j, q, r, s int64
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[0]))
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
			Fn2591(m, b+32, b)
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
func Fn1528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var G, o, H, I, J, b, d, K, L, N, i, O, f, j, c, P int32
	var Q, R, S, T, g, U, V, W, X, Y, p, Z, q, r, s, t int32
	var u, v, e int32
	var aa, ab, w, k, ac, ad, x, y, l, z, n, A, B, h, C, D int64
	var E, ae, F int64
	_, _, _ = L, U, X
	G = 0
	o = *(*int32)(unsafe.Add(a, _consts[99]))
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
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if K != 0 {
		goto f
	}
	Fn2505(m)
	a = m.M
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[99])) = g
	Y = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, g+p, Y, int32(81920))
	Z = *(*int32)(unsafe.Add(a, _consts[99]))
	q = Z
	r = p
	goto e
h:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = V
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	ae = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(ae) >> 20)
	W = *(*int32)(unsafe.Add(a, _consts[90]))
	X = Fn2475(m, W, 16784746, b)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = c + f
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aa = *(*int64)(unsafe.Add(a, _consts[91]))
	ab = *(*int64)(unsafe.Add(a, _consts[92]))
	w = aa + ab
	k = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	ac = *(*int64)(unsafe.Add(a, _consts[94]))
	if ac < 51 {
		n = k
		goto i
	}
	ad = *(*int64)(unsafe.Add(a, _consts[95]))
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
	B = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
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
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2524(m, w)
	a = m.M
t:
	if uint32(d) < 8193 {
		goto u
	}
	N = Fn2525(m, d, I)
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
	i = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[66]))))
	O = Fn2523(m, i)
	a = m.M
	if O == 0 {
		goto h
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[7]))))
	j = i * 12
	c = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	if uint32(P) <= uint32(c) {
		d = f
		goto b
	}
	goto c
	goto c
}
func Fn1543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1036(m, b+96, b+64)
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
	Fn2446(m, l0, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 112
		return
	}
b:
	return
}
func Fn1573(m *base.Module, l0 int32, l1 int32) {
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
	Fn989(m, b+16, b)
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
func Fn1576(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, f, i, j, k, l, n, e, o, p, q int32
	var v, w, x, y, z, g, h int64
	var c, d, r float64
	s = m.G0
	b = s - 32
	m.G0 = b
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v == 1 {
		f = l1
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 1 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	f = b + 16
b:
	c = *(*float64)(unsafe.Add(a, uint32(f)))
	g = base.I64_reinterpret_f64(c) & 9223372036854775807
	if base.B2i32(g != 0)&base.B2i32(g != 9218868437227405312)&base.B2i32(g < 9218868437227405313) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
c:
	m.G0 = b + 32
	return
d:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn989(m, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		f = b + 16
		goto b
	}
	return
e:
	d = base.F64_abs(c)
	if base.F64_ge(d, float64(65520)) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), c)
		goto c
	}
	i = b + 16
	if base.F64_eq(d, d) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = -13
	if p < o {
		goto h
	}
	q = p
i:
	r = Fn877(m, float64(1), q+-11)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_copysign(base.F64_mul(r, base.F64_nearest(base.F64_div(d, r))), c)
	goto c
f:
	j = 0
	h = base.I64_reinterpret_f64(d)
	k = base.I32_wrap_i64(int64(uint64(h) >> 52))
	l = 2047
	n = k & l
	if n == l {
		e = j
		goto a
	}
	if n != 0 {
		goto j
	}
	if h&4503599627370495 == 0 {
		e = j
		goto a
	}
	e = -1022 - base.I32_wrap_i64(base.I64_clz(h<<12))
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	goto g
j:
	e = k&2047 + -1022
	goto a
h:
	q = o
	goto i
}
func Fn1578(m *base.Module, l0 int32, l1 int32) {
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
	Fn989(m, b+16, b)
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
func Fn1581(m *base.Module, l0 int32, l1 int32) {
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
	Fn1001(m, b+48, b+16)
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
	Fn1001(m, b+32, b)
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
func Fn1582(m *base.Module, l0 int32, l1 int32) {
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
	Fn1006(m, b+32, b, 1)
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
	Fn2501(m, 42, 5680)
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
	Fn1146(m, b+32, b+16, 1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
b:
	return
}
func Fn1588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, c, f, g, h, i, e, d, j, k, l int32
	var o float64
	_ = n
	if l4 <= l0 {
		l = l4
	} else {
		n = 0
		b = *(*int32)(unsafe.Add(a, _consts[0]))
		o = *(*float64)(unsafe.Add(a, _consts[100]))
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
					*(*int32)(unsafe.Add(a, uint32(b+l3+j)+uint32(_consts[101]))) = e
				} else {
					*(*int32)(unsafe.Add(a, uint32(b+l2+j)+uint32(_consts[102]))) = e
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
func Fn1626(m *base.Module, l0 int32, l1 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[0]))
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
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = k + d
	w = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = *(*int32)(unsafe.Add(a, _consts[103]))
	if w == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	x = 0
	o = *(*int32)(unsafe.Add(a, _consts[104]))
	e = *(*int32)(unsafe.Add(a, _consts[105]))
	y = *(*int32)(unsafe.Add(a, _consts[106]))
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
	*(*int32)(unsafe.Add(a, _consts[106])) = f
	z = 0
	g = Fn906(m, o, f<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[104])) = g
	if g == z {
		goto k
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[105]))
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	p = C
	h = B
	q = g
h:
	*(*int32)(unsafe.Add(a, _consts[105])) = h + 1
	I = *(*int64)(unsafe.Add(a, uint32(p+d)))
	*(*int64)(unsafe.Add(a, uint32(q+h<<3))) = I
b:
	m.G0 = b + 16
	return
c:
	Fn2501(m, 42, 39176)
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
	Fn1303(m)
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
func Fn1632(m *base.Module) {
	a := m.M
	var B, d, C, D, e, o, E, F, h, i, G, b, H, I, J, K int32
	var f, L, p, j, k, q, N, c, O, r, s, P, Q, t, l, u int32
	var g, n, v, w, R, x, y, z, S int32
	var A int64
	_, _ = K, N
	B = m.G0
	d = B - 16
	m.G0 = d
	C = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if C&1 != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if D&1 != 0 {
		goto b
	}
	e = 3
j:
	o = Fn1047(m, e, d+8)
	a = m.M
	if o == 0 {
		goto k
	}
	if o != 8 {
		goto c
	}
	E = 1
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(E)
b:
	m.G0 = d + 16
	return
d:
	Fn1053(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1053(m, 71)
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
	i = Fn904(m, h+17, 4)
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
	H = Fn1048(m, e, b, h)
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
	f = *(*int32)(unsafe.Add(a, _consts[108]))
	L = *(*int32)(unsafe.Add(a, _consts[109]))
	if f != L {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, _consts[110]))
	if f != 0 {
		goto n
	}
	j = 4
o:
	k = Fn907(m, 8, j)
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
	R = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(v)&65535)%64))+-4))) = R
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[27]))) = g
e:
	e = e + 1
	goto j
l:
	G = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = 48
	b = G
	goto m
f:
	Fn1303(m)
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
	s = Fn882(m, c)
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
	*(*int32)(unsafe.Add(a, _consts[109])) = j
	*(*int32)(unsafe.Add(a, _consts[110])) = k
	Fn905(m, p)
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
	*(*int32)(unsafe.Add(a, _consts[108])) = f + 1
	Q = *(*int32)(unsafe.Add(a, _consts[110]))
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
	S = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(y)&65535)%64))<<(uint(x)%32)+-4))) = S
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26]))) = g
	goto i
}
func Fn1633(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[108]))
	L = *(*int32)(unsafe.Add(a, _consts[109]))
	if c != L {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[110]))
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
	n = Fn904(m, d+16, 4)
	a = m.M
	if n != 0 {
		goto j
	}
i:
	N = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = 48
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
	j = Fn903(m, i)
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
	*(*int32)(unsafe.Add(a, _consts[109])) = l
	*(*int32)(unsafe.Add(a, _consts[110])) = f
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
	Q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(A)&65535)%64))+-4))) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[27]))) = h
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
	R = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(D)&65535)%64))<<(uint(C)%32)+-4))) = R
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[26]))) = h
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
	*(*int32)(unsafe.Add(a, _consts[108])) = c + 1
	W = *(*int32)(unsafe.Add(a, _consts[110]))
	H = W + c<<3
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	return V
}
func Fn1636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[111])) = 28
	c = -1
a:
	m.G0 = b + 32
	return c
b:
	g = Fn1045(m, l0, b+8)
	a = m.M
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = g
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
	j = Fn1052(m, l0, int32(uint32(l2^h)>>24)&1, l1, int32(uint32(l2)>>12)&i, n&l, n, l2&i, b+4)
	a = m.M
	if j != 0 {
		*(*int32)(unsafe.Add(a, _consts[111])) = j
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = p
	goto a
}
func Fn1644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn1051(m, H, b, s, f+12)
	a = m.M
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = t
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
	*(*int32)(unsafe.Add(a, _consts[111])) = 28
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
	E = Fn1051(m, Q, g, l, h+12)
	a = m.M
	if E != 0 {
		*(*int32)(unsafe.Add(a, _consts[111])) = E
		i = -1
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = S
	goto c
}
func Fn1647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		h = Fn1049(m, n, c+8, 1, c+4)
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
			*(*int32)(unsafe.Add(a, _consts[111])) = q
			r = -1
		}
		m.G0 = c + 16
		d = r
	} else {
		w = m.G0
		e = w - 16
		m.G0 = e
		o = Fn1049(m, n, b, 2, e+12)
		a = m.M
		if o == 0 {
			x = *(*int32)(unsafe.Add(a, uint32(e)+12))
			p = x
		} else {
			*(*int32)(unsafe.Add(a, _consts[111])) = o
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
func Fn1657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = Fn1656(m, l2)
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
func Fn1659(m *base.Module, l0 int32) int32 {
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
	d = Fn1656(m, l0)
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
func Fn1681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, o int32
	var c float64
	var f, g, h, i, p, e, d, q, r, s, t int64
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 33 {
		goto d
	}
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	g = f + -1
	if 3 < uint64(g) {
		goto a
	}
	switch base.I32_wrap_i64(g) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto e
	}
	h = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(h) {
		goto f
	}
	i = h
g:
	e = i
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	Fn1718(m, l0, b+40, b+24, b+8, 1, b+72)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.G0 = b + 80
	return
d:
	Fn2501(m, 42, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto c
e:
	if base.F64_ge(c, float64(0)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
h:
	p = Fn2603(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = p
	goto c
f:
	i = 9221120237041090560
	goto g
b:
	return
}
func Fn1690(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, o, z, A, B, p, q, C, r, f, D, g, h, s, d int32
	var t, u, e, k, E, l, n, F, v, w, G int32
	var x, H, I, J, K, L int64
	var N, O, i, P, j, c float64
	y = m.G0
	b = y - 32
	m.G0 = b
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 72 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(z+base.I32_trunc_sat_f64_u(N))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(A)
c:
	m.G0 = b + 32
	return
g:
	if o&64 == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(O))))
	if p != -1 {
		w = p
		goto i
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	q = b + 16
	i = float64(0)
	C = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(q)))
	f = r + base.I32_trunc_sat_f64_u(P)
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = *(*int32)(unsafe.Add(a, uint32(r+(D-g)+-4)))
	if h < C {
		c = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < s {
		n = s
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(q)+8))
	d = base.I32_wrap_i64(J)
	if 83 <= d {
		goto j
	}
	e = 1
b:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if -1 < k {
		goto k
	}
	if h < g {
		c = i
		goto a
	}
	j = base.F64_floor(base.F64_div(base.F64_convert_i32_s(h-g), base.F64_convert_i32_u(e)))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto e
	}
	l = base.I32_trunc_sat_f64_s(j)
l:
	if l < 0 {
		c = i
		goto a
	}
	n = l
d:
	c = base.F64_convert_i32_u(n)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto f
	}
	v = base.I32_trunc_sat_f64_s(c)
m:
	w = v
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(w)
	goto c
h:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn2612(m, l0, b, 304, 1481192)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto n
	}
	goto c
j:
	if !(85 <= uint32(d)) {
		e = 2
		goto b
	}
	if !(87 <= uint32(d)) {
		e = 4
		goto b
	}
	if d == 90 {
		goto o
	}
	t = 8
p:
	if d == 89 {
		goto q
	}
	u = t
r:
	e = u
	goto b
o:
	t = 4
	goto p
q:
	u = 2
	goto r
e:
	E = Fn2490(m, j)
	a = m.M
	l = E
	goto l
k:
	if k*e+g <= h {
		n = k
		goto d
	}
	c = i
	goto a
f:
	F = Fn2490(m, c)
	a = m.M
	v = F
	goto m
n:
	return
}
func Fn2026(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn557(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2030(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn590(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2036(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn346(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn2038(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn347(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2046(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn434(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2062(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn523(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2070(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn183(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2075(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn480(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2078(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn216(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2082(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn356(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2100(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
func Fn2116(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn298(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2123(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn782(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn2124(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var e, d, b, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	e = m.G0
	d = 96
	b = e - d
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(l1))+4))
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
	Fn445(m, l0, g, b+64, b+48, b+32, b+16, b)
	a = m.M
	m.G0 = b + d
	return
}
func Fn2125(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var e, d, b, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	e = m.G0
	d = 96
	b = e - d
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(l1))+4))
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
	Fn299(m, l0, g, b+64, b+48, b+32, b+16, b)
	a = m.M
	m.G0 = b + d
	return
}
func Fn2145(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn608(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn2165(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn267(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2171(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn135(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2189(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn27(m, l0, b+80, h, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 128
	return
}
func Fn2190(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn28(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn2191(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn29(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn2194(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn30(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn2195(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn762(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2204(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn633(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2205(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn33(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2206(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn615(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2208(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn690(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn2226(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn650(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2230(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn692(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn2238(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn700(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2239(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn701(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2240(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn702(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2242(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn656(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2246(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn660(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2251(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn665(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2264(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn703(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2265(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn704(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2276(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn771(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn2277(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn772(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn2278(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn460(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn2279(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn851(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2281(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn853(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2289(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn860(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2290(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn371(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2294(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn844(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2295(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn840(m, l0, b+80, h, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 128
	return
}
func Fn2296(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn871(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn2297(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn870(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2311(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn712(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2315(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn94(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2337(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn792(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2339(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn796(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2340(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn797(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2341(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn798(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2371(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn385(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2374(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn387(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2392(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn548(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2393(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn206(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2394(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn44(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn2397(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
func Fn2415(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn718(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn2450(m *base.Module) {
	a := m.M
	var Y, d, Z, r, s, t, j, aa, b, e, k, ab, f, u, v, l int32
	var ac, w, x, y, n, z, c, A, g, o, B, C, ad, D, E, F int32
	var ae, af, G, h, p, H, I, ag, J, K, L, ah, N, i, q, O int32
	var P, ai, Q, R, S, aj, T int32
	var U, V, W, X int64
	Y = m.G0
	d = Y - 16
	m.G0 = d
	Z = Fn1043(m, d+12, d+8)
	a = m.M
	if Z != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r != 0 {
		goto g
	}
	T = 17001040
h:
	*(*int32)(unsafe.Add(a, _consts[112])) = T
	m.G0 = d + 16
	return
c:
	Fn1053(m, 71)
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
	j = Fn904(m, t+16, 4)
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
	k = Fn904(m, e+16, 4)
	a = m.M
	if k != 0 {
		goto l
	}
k:
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = 48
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
	ad = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(B)&65535)%64))+-4))) = ad
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[27]))) = g
a:
	Fn1053(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	af = Fn1042(m, c, b)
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
	ag = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(H)&65535)%64))+-4))) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[27]))) = h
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
	ai = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(O)&65535)%64))+-4))) = ai
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[27]))) = i
r:
	goto c
i:
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = 48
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
	ae = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(E)&65535)%64))<<(uint(D)%32)+-4))) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[26]))) = g
	goto d
e:
	goto p
o:
	J = 16
	K = 32 - base.I32_clz(int32(uint32(p+65543)>>(uint(J)%32))+-1)
	L = K & 65535 << 2
	ah = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(K)&65535)%64))<<(uint(J)%32)+-4))) = ah
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[26]))) = h
	goto e
f:
	goto r
q:
	Q = 16
	R = 32 - base.I32_clz(int32(uint32(q+65543)>>(uint(Q)%32))+-1)
	S = R & 65535 << 2
	aj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(R)&65535)%64))<<(uint(Q)%32)+-4))) = aj
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[26]))) = i
	goto f
}
func Fn2453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	p = Fn1655(m, l3)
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
func Fn2472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g int32
	d = l0
	b = d & 255
	e = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if b == e {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c != f {
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c + 1
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
		return b
	}
a:
	g = Fn2471(m, l1, b)
	a = m.M
	return g
}
func Fn2480(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, e, f, g, h int64
	var b, n, i float64
	var j, o, p, c, k, l int32
	d = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	e = d + -1
	if 3 < uint64(e) {
		goto a
	}
	switch base.I32_wrap_i64(e) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto d
	}
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 18444492273895866367 < uint64(f) {
		goto e
	}
	g = f
f:
	return g
b:
	return d<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
a:
	n = *(*float64)(unsafe.Add(a, uint32(l0)))
	i = n
	goto b
d:
	b = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ge(b, float64(0)) == 0 {
		goto g
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		i = b
		goto b
	}
g:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	l = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
h:
	return base.I64_extend_i32_u(l) | -2212217395085312
e:
	g = 9221120237041090560
	goto f
c:
	j = Fn2481(m, 0, 4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + p
	h = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = base.F64_lt(b, float64(0))
	if uint64(h) < 4294967296 {
		goto j
	}
	k = 2
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	l = j
	goto h
i:
	return 0
j:
	k = 1
	goto k
}
func Fn2481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, H, I, f, k, b, J, K, L, s, t, u, N, O, P, d int32
	var e, Q, R, S, l, T, g, n, c, U, V, W, v, w, x, X int32
	var Y, h, Z, aa, ab, ac, o int32
	var ad, ae, y, p, af, ag, z, A, q, B, r, C, D, i, E, F int64
	var G, ah int64
	_, _, _ = R, Z, ac
	j = m.G0
	H = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(H) <= uint32(j) {
		goto d
	}
	Fn962(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto e
	}
d:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[7]))))
	k = l0 * 12
	b = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	if uint32(J) <= uint32(b) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = b + f
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	if l1 == 250 {
		goto g
	}
	s = K
h:
	if uint32(l1) < 196 {
		goto i
	}
	t = s
j:
	if l1 != 0 {
		goto k
	}
	u = -2
l:
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(b)>>4)))) = uint8(u)
	if l1 != 0 {
		o = b
		goto b
	}
	if f == 0 {
		o = b
		goto b
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, O+b, N, f)
	m.G0 = j
	return b
e:
	return 0
b:
	m.G0 = j
	return o
f:
	P = m.G0
	d = P - 32
	m.G0 = d
	e = f
c:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q != 0 {
		goto m
	}
	Fn2505(m)
	a = m.M
	goto c
g:
	s = l1
	goto h
i:
	t = l1
	goto j
k:
	u = t
	goto l
n:
	o = h
	goto b
o:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aa
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	ah = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(ah) >> 20)
	ab = *(*int32)(unsafe.Add(a, _consts[90]))
	ac = Fn2475(m, ab, 16784746, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 32
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8]))) = c + g
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	if l1 == 250 {
		goto q
	}
	v = V
r:
	if uint32(l1) < 196 {
		goto s
	}
	w = v
t:
	if l1 != 0 {
		goto u
	}
	x = -2
v:
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(c)>>4)))) = uint8(x)
	if l1 != 0 {
		h = c
		goto a
	}
	if g == 0 {
		h = c
		goto a
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Y+c, X, g)
	h = c
	goto a
m:
	R = 0
	ad = *(*int64)(unsafe.Add(a, _consts[91]))
	ae = *(*int64)(unsafe.Add(a, _consts[92]))
	y = ad + ae
	p = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	af = *(*int64)(unsafe.Add(a, _consts[94]))
	if af < 51 {
		r = p
		goto w
	}
	ag = *(*int64)(unsafe.Add(a, _consts[95]))
	z = ag << 1
	A = 134217728
	if z < A {
		goto x
	}
	q = A
y:
	if p < q {
		goto z
	}
	B = p
A:
	r = B
w:
	C = 134217728
	D = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	if uint64(D) < uint64(C) {
		goto B
	}
	i = 0
C:
	E = 1048576
	if uint64(E) < uint64(i) {
		goto D
	}
	F = E
E:
	if uint64(i) < uint64(r) {
		goto F
	}
	G = r
G:
	if y < G {
		goto H
	}
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2524(m, y)
	a = m.M
H:
	if uint32(e) < 8193 {
		goto I
	}
	S = Fn2525(m, e, l1)
	a = m.M
	h = S
	goto a
x:
	q = z
	goto y
z:
	B = q
	goto A
B:
	i = int64(uint64(C-D) >> 2)
	goto C
D:
	F = i
	goto E
F:
	G = F
	goto G
I:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[66]))))
	T = Fn2523(m, l)
	a = m.M
	if T == 0 {
		goto o
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[7]))))
	n = l * 12
	c = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	U = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	if uint32(U) <= uint32(c) {
		e = g
		goto c
	}
	goto p
q:
	v = l1
	goto r
s:
	w = l1
	goto t
u:
	x = w
	goto v
}
func Fn2494(m *base.Module, l0 float64, l1 int32) float64 {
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
	r = *(*int32)(unsafe.Add(a, _consts[113]))
	if -1 < r {
		e = r
		goto a
	}
	j = 1
	f = Fn2451(m, 16784526)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = j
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
	k = Fn2451(m, 16784529)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H == 47 {
		goto e
	}
	t = 16784293
f:
	if k != 0 {
		goto g
	}
	v = 16784301
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	w = c + 16
	J = Fn2466(m, w, 1024, t, c)
	a = m.M
	g = Fn1653(m, w, 16784503)
	a = m.M
	if g == 0 {
		goto b
	}
	x = 4
	K = Fn2467(m, c+12, 1, x, g)
	a = m.M
	if K != x {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != 1718180436 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = 1
i:
	Q = Fn1672(m, g)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[113]))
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
	Fn2468(m, p, y, b+40, b+44, y, b+48)
	a = m.M
	X = int64(*(*int32)(unsafe.Add(a, uint32(n)+36)))
	S = Fn2469(m, p+X, n)
	a = m.M
	if -1 < S {
		z = n
		goto l
	}
k:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = 61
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
	o = 16784919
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
	t = 16784277
	goto f
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I != 0 {
		goto u
	}
	u = 16784301
v:
	v = u
	goto h
u:
	u = k
	goto v
b:
	N = Fn884(m, d, 44)
	a = m.M
	if N != 0 {
		l = 0
		goto w
	}
	O = Fn884(m, d, 47)
	a = m.M
	l = base.B2i32(O == 0)
w:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = l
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
func Fn2497(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var w, b, g, j, x, k, l, n, o, p, d, q, e, y, r, s int32
	var z, A, B, C, h, t, c, u, i, v, f, D int32
	var E float64
	w = m.G0
	b = w - 32
	m.G0 = b
	E = Fn2495(m, l0, b)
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
	h = 16784547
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
func Fn2502(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if ag != 0 {
		goto g
	}
	Fn2505(m)
	a = m.M
	goto d
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0+7)>>3))+uint32(_consts[66]))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[7]))))
	s = F * 12
	c = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	if uint32(at) <= uint32(c) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8]))) = c + k
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aq = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aq
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	aQ = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(aQ) >> 20)
	ar = *(*int32)(unsafe.Add(a, _consts[90]))
	as = Fn2475(m, ar, 16784746, e)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 32
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))) = b + i
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aM = *(*int64)(unsafe.Add(a, _consts[91]))
	aN = *(*int64)(unsafe.Add(a, _consts[92]))
	N = aM + aN
	w = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	aO = *(*int64)(unsafe.Add(a, _consts[94]))
	if aO < 51 {
		y = w
		goto x
	}
	aP = *(*int64)(unsafe.Add(a, _consts[95]))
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
	S = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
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
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2524(m, N)
	a = m.M
I:
	if uint32(g) < 8193 {
		goto J
	}
	ai = Fn2525(m, g, l1)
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
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[66]))))
	aj = Fn2523(m, q)
	a = m.M
	if aj == 0 {
		goto p
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[7]))))
	r = q * 12
	b = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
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
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	if az != 0 {
		goto K
	}
	Fn2505(m)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aJ
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	aV = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(aV) >> 20)
	aK = *(*int32)(unsafe.Add(a, _consts[90]))
	aL = Fn2475(m, aK, 16784746, f)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8]))) = d + l
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aR = *(*int64)(unsafe.Add(a, _consts[91]))
	aS = *(*int64)(unsafe.Add(a, _consts[92]))
	W = aR + aS
	z = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	aT = *(*int64)(unsafe.Add(a, _consts[94]))
	if aT < 51 {
		B = z
		goto U
	}
	aU = *(*int64)(unsafe.Add(a, _consts[95]))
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
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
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
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2524(m, W)
	a = m.M
af:
	if uint32(h) < 8193 {
		goto ag
	}
	aB = Fn2525(m, h, l1)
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[66]))))
	aC = Fn2523(m, t)
	a = m.M
	if aC == 0 {
		goto M
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[7]))))
	u = t * 12
	d = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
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
func Fn2513(m *base.Module, l0 float64, l1 int32) {
	a := m.M
	var h, c, g, i, d, e, b, j, k, l, f int32
	var n float64
	_ = i
	h = *(*int32)(unsafe.Add(a, _consts[114]))
	if h == 0 {
		Fn2516(m, l0, l1)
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = *(*int32)(unsafe.Add(a, _consts[55]))
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	if e != 16 {
		goto e
	}
	b = d << 4
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = l1
	n = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = l0
	*(*int32)(unsafe.Add(a, _consts[55])) = (d + 1) & 15
	Fn2516(m, n, k)
	a = m.M
	return
a:
	return
e:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = e + 1
	f = (d + e) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115]))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))) = l1
	*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[56]))) = l0
	goto a
}
func Fn2514(m *base.Module) {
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
	x = *(*int32)(unsafe.Add(a, _consts[116]))
	if uint32(x) <= uint32(c+8) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = c + 8
d:
	h = *(*int32)(unsafe.Add(a, _consts[96]))
	if h < 1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn2568(m, i, i+h*164)
	a = m.M
e:
	y = m.G0
	b = y - 16
	m.G0 = b
	d = *(*int64)(unsafe.Add(a, _consts[117]))
	if uint64(d) < 18444492273895866368 {
		goto b
	}
	if d&4398046511104 == 0 {
		goto f
	}
	Fn2482(m, b, d)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = S
g:
	j = base.I32_wrap_i64(v)
	if uint32(j) < 3 {
		goto b
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)))
	Fn2513(m, T, j)
	a = m.M
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[118]))
	if A == z {
		goto h
	}
	f = 0
i:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[119]))
	D = *(*int32)(unsafe.Add(a, _consts[120]))
	E = *(*int32)(unsafe.Add(a, _consts[121]))
	F = *(*int32)(unsafe.Add(a, uint32(C+(D+-1)&(f+E)<<2)))
	Fn2543(m, F)
	a = m.M
	k = f + 1
	G = *(*int32)(unsafe.Add(a, _consts[118]))
	if uint32(k) < uint32(G) {
		f = k
		goto i
	}
h:
	m.G0 = b + 16
	H = 0
	l = *(*int32)(unsafe.Add(a, _consts[122]))
	if l == H {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	e = l
j:
	g = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if g == 0 {
		n = e
		goto k
	}
	J = Fn2536(m, g)
	a = m.M
	if J == 0 {
		goto l
	}
	n = I + g
k:
	Fn2621(m, n)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if o != 0 {
		e = o
		goto j
	}
a:
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	if p < 1 {
		goto m
	}
	K = 0
	q = p + -1
	*(*int32)(unsafe.Add(a, _consts[52])) = q
	L = *(*int32)(unsafe.Add(a, _consts[53]))
	r = L + q<<3
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	O = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn2515(m, N, O)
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
	s = *(*int32)(unsafe.Add(a, _consts[54]))
	if s == P {
		goto c
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = s + -1
	t = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = (t + 1) & 15
	u = t << 4
	U = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[56])))
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[57])))
	Fn2516(m, U, R)
	a = m.M
	goto a
	goto c
}
func Fn2521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	s = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[7]))))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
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
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	b = l2 & -64
	l = l2
f:
	x = *(*int64)(unsafe.Add(a, uint32(u<<3+16985264+int32(uint32(b)>>3))))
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
func Fn2527(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, e, l, f, g, n, o, p, h, i, q, c, r, s, t int32
	var d, u, v, j, w, x int32
	var y, z int64
	b = l1
	if l0 == 0 {
		goto a
	}
	k = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e == k {
		goto a
	}
	if uint32(l0) < uint32(e) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	f = int32(uint32(l0) >> 5)
	g = l + f&134217472 + f&224
	y = *(*int64)(unsafe.Add(a, uint32(g)))
	z = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if y&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&(z^-1) == 0 {
		goto d
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(n+int32(uint32(l0)>>9)))) = uint8(o)
d:
	if b < 1 {
		goto a
	}
	if uint32(b+-196) < 52 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	h = p + int32(uint32(l0)>>4)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i == b&255 {
		goto a
	}
	if i == 246 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[124]))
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
	t = *(*int32)(unsafe.Add(a, _consts[125]))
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
func Fn2529(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, d, l, n, o, e, p, q, h, r, s, t, u, v int32
	var w, b, x, f, y, z, A, g, B, C, i, D, E, F, G int32
	_ = t
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if c == j {
		goto a
	}
	if l1 < 1 {
		b = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[124]))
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
	x = *(*int32)(unsafe.Add(a, _consts[124]))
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
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = 250
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(l1)>>4)))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*int32)(unsafe.Add(a, _consts[125]))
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
	F = *(*int32)(unsafe.Add(a, _consts[10]))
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
	A = *(*int32)(unsafe.Add(a, _consts[125]))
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
func Fn2532(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, g, h, c, n, o, i, d, p, e, q, r, s, t, u, f int32
	var j, b int32
	var v, k, w int64
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = g + l0
	c = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if c < 1 {
		b = l
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	i = int32(uint32(c) >> 5)
	v = *(*int64)(unsafe.Add(a, uint32(o+i&67108608+i&224)))
	if int64(uint64(v)>>(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&1 == 0 {
		b = n
		goto a
	}
	d = 0
	p = *(*int32)(unsafe.Add(a, _consts[124]))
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
	t = *(*int32)(unsafe.Add(a, _consts[125]))
	u = *(*int32)(unsafe.Add(a, uint32(t+e*12)+8))
	f = u << 13
	goto b
c:
	r = *(*int32)(unsafe.Add(a, _consts[125]))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r+e*12))))
	f = s
	goto b
}
func Fn2538(m *base.Module) {
	a := m.M
	var O, e, f, g, c, j, P, d, p, q, k, Q, r, s, t, l int32
	var u, b, R, v, n, w, x, y, z, A, B, C, D, h, o, E int32
	var F, S, G, H, I, T int32
	var J, i, K, L, U, V, N int64
	_ = O
	O = 0
	e = *(*int32)(unsafe.Add(a, _consts[126]))
	f = *(*int32)(unsafe.Add(a, _consts[127]))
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
	j = Fn904(m, c+16, 4)
	a = m.M
	if j != 0 {
		goto g
	}
f:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = 48
	b = P
a:
	if b == 0 {
		goto h
	}
	R = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = g
	*(*int32)(unsafe.Add(a, _consts[126])) = b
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
	S = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(E)&65535)%64))+-4))) = S
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[27]))) = h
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
	T = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(H)&65535)%64))<<(uint(G)%32)+-4))) = T
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[26]))) = h
	goto c
}
func Fn2545(m *base.Module) {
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
	f = *(*int64)(unsafe.Add(a, _consts[117]))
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
	A = *(*int32)(unsafe.Add(a, _consts[114]))
	if A != 0 {
		goto i
	}
	Fn2516(m, j, d)
	a = m.M
b:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[118]))
	if G == F {
		goto j
	}
	o = 0
k:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[119]))
	J = *(*int32)(unsafe.Add(a, _consts[120]))
	K = *(*int32)(unsafe.Add(a, _consts[121]))
	b = *(*int32)(unsafe.Add(a, uint32(I+(J+-1)&(o+K)<<2)))
	if b < 1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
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
	N = *(*int32)(unsafe.Add(a, _consts[128]))
	if N == L {
		goto l
	}
	ag = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if ag&g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = 1
l:
	y = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if y&g != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = y | g
m:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if R == Q {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[124]))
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
	Fn2544(m, b)
	a = m.M
c:
	w = o + 1
	ac = *(*int32)(unsafe.Add(a, _consts[118]))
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
	s = *(*int32)(unsafe.Add(a, _consts[1]))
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
	k = *(*int32)(unsafe.Add(a, _consts[55]))
	l = *(*int32)(unsafe.Add(a, _consts[54]))
	if l != 16 {
		goto s
	}
	e = k << 4
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))) = d
	ah = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[56]))) = j
	*(*int32)(unsafe.Add(a, _consts[55])) = (k + 1) & 15
	Fn2516(m, ah, D)
	a = m.M
	goto b
e:
	goto b
s:
	E = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = l + 1
	n = (k + l) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115]))) = E
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[57]))) = d
	*(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[56]))) = j
	goto e
d:
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+p))))
	if P == 248 {
		goto c
	}
	goto m
f:
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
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
	V = *(*int32)(unsafe.Add(a, _consts[125]))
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
func Fn2548(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	T = *(*int32)(unsafe.Add(a, _consts[1]))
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
	I = *(*int32)(unsafe.Add(a, _consts[0]))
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
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	L = V + o + r
	N = *(*int32)(unsafe.Add(a, uint32(L+12)))
	O = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if O == U {
		goto b
	}
	j = base.F64_convert_i32_u(O)
	s = 6
	W = *(*int32)(unsafe.Add(a, _consts[114]))
	if W != 0 {
		goto l
	}
	Fn2516(m, j, s)
	a = m.M
b:
	if N == 0 {
		goto a
	}
	k = base.F64_convert_i32_u(N)
	x = 6
	ac = *(*int32)(unsafe.Add(a, _consts[114]))
	if ac != 0 {
		goto m
	}
	Fn2516(m, k, x)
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
	ai = *(*int32)(unsafe.Add(a, _consts[114]))
	if ai != 0 {
		goto o
	}
	Fn2516(m, f, b)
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
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if t < 1 {
		goto r
	}
	if !(uint32(t) < uint32(X)) {
	}
r:
	Y = 0
	u = *(*int32)(unsafe.Add(a, _consts[55]))
	v = *(*int32)(unsafe.Add(a, _consts[54]))
	if v == 16 {
		c = u << 4
		Z = 0
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115]))) = Z
		aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = s
		an = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
		*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = j
		*(*int32)(unsafe.Add(a, _consts[55])) = (u + 1) & 15
		Fn2516(m, an, aa)
		a = m.M
		goto b
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = v + 1
	w = (u + v) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[115]))) = ab
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57]))) = s
	*(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[56]))) = j
	goto q
m:
	y = base.I32_trunc_sat_f64_s(k)
	if y != 0 {
		goto s
	}
t:
	goto a
s:
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if y < 1 {
		goto u
	}
	if !(uint32(y) < uint32(ad)) {
	}
u:
	ae = 0
	z = *(*int32)(unsafe.Add(a, _consts[55]))
	A = *(*int32)(unsafe.Add(a, _consts[54]))
	if A == 16 {
		d = z << 4
		af = 0
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115]))) = af
		ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))) = x
		ao = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
		*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))) = k
		*(*int32)(unsafe.Add(a, _consts[55])) = (z + 1) & 15
		Fn2516(m, ao, ag)
		a = m.M
		goto a
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = A + 1
	B = (z + A) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[115]))) = ah
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[57]))) = x
	*(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[56]))) = k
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
	P = *(*int32)(unsafe.Add(a, _consts[1]))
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
	C = *(*int32)(unsafe.Add(a, _consts[55]))
	D = *(*int32)(unsafe.Add(a, _consts[54]))
	if D != 16 {
		goto y
	}
	e = C << 4
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))) = b
	ap = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[56]))) = f
	*(*int32)(unsafe.Add(a, _consts[55])) = (C + 1) & 15
	Fn2516(m, ap, al)
	a = m.M
	goto d
c:
	goto d
y:
	am = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = D + 1
	E = (C + D) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[115]))) = am
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[57]))) = b
	*(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[56]))) = f
	goto c
}
func Fn2549(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	J = q + i
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	S = *(*int32)(unsafe.Add(a, _consts[1]))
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
	T = *(*int32)(unsafe.Add(a, _consts[114]))
	if T != 0 {
		goto j
	}
	Fn2516(m, l, b)
	a = m.M
f:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aa = *(*int32)(unsafe.Add(a, _consts[114]))
	if aa != 0 {
		goto l
	}
	Fn2516(m, n, v)
	a = m.M
b:
	if N == 0 {
		goto a
	}
	o = base.F64_convert_i32_u(N)
	A = 6
	ag = *(*int32)(unsafe.Add(a, _consts[114]))
	if ag != 0 {
		goto m
	}
	Fn2516(m, o, A)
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
	L = *(*int32)(unsafe.Add(a, _consts[1]))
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
	r = *(*int32)(unsafe.Add(a, _consts[55]))
	s = *(*int32)(unsafe.Add(a, _consts[54]))
	if s != 16 {
		goto q
	}
	d = r << 4
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))) = b
	ar = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))) = l
	*(*int32)(unsafe.Add(a, _consts[55])) = (r + 1) & 15
	Fn2516(m, ar, W)
	a = m.M
	goto f
c:
	goto f
q:
	X = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = s + 1
	t = (r + s) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[115]))) = X
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[57]))) = b
	*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[56]))) = l
	goto c
k:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	if uint32(c) < 3 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(e+8)))
	am = *(*int32)(unsafe.Add(a, _consts[114]))
	if am != 0 {
		goto r
	}
	Fn2516(m, p, c)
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
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	if w < 1 {
		goto u
	}
	if !(uint32(w) < uint32(ab)) {
	}
u:
	ac = 0
	x = *(*int32)(unsafe.Add(a, _consts[55]))
	y = *(*int32)(unsafe.Add(a, _consts[54]))
	if y == 16 {
		f = x << 4
		ad = 0
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115]))) = ad
		ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))) = v
		as = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
		*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[56]))) = n
		*(*int32)(unsafe.Add(a, _consts[55])) = (x + 1) & 15
		Fn2516(m, as, ae)
		a = m.M
		goto b
	}
	af = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = y + 1
	z = (x + y) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[115]))) = af
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[57]))) = v
	*(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[56]))) = n
	goto t
m:
	B = base.I32_trunc_sat_f64_s(o)
	if B != 0 {
		goto v
	}
w:
	goto a
v:
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if B < 1 {
		goto x
	}
	if !(uint32(B) < uint32(ah)) {
	}
x:
	ai = 0
	C = *(*int32)(unsafe.Add(a, _consts[55]))
	D = *(*int32)(unsafe.Add(a, _consts[54]))
	if D == 16 {
		g = C << 4
		aj = 0
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115]))) = aj
		ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57]))) = A
		at = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
		*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[56]))) = o
		*(*int32)(unsafe.Add(a, _consts[55])) = (C + 1) & 15
		Fn2516(m, at, ak)
		a = m.M
		goto a
	}
	al = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = D + 1
	E = (C + D) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[115]))) = al
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[57]))) = A
	*(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[56]))) = o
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
	P = *(*int32)(unsafe.Add(a, _consts[1]))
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
	F = *(*int32)(unsafe.Add(a, _consts[55]))
	G = *(*int32)(unsafe.Add(a, _consts[54]))
	if G != 16 {
		goto B
	}
	h = F << 4
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57]))) = c
	au = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[56]))) = p
	*(*int32)(unsafe.Add(a, _consts[55])) = (F + 1) & 15
	Fn2516(m, au, ap)
	a = m.M
	goto g
d:
	goto g
B:
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = G + 1
	H = (F + G) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[115]))) = aq
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[57]))) = c
	*(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[56]))) = p
	goto d
}
func Fn2556(m *base.Module, l0 int32) {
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
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	B = int32(uint32(b) >> 5)
	am = *(*int64)(unsafe.Add(a, uint32(K+B&67108608+B&224)))
	if int64(uint64(am)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto b
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(N+b)+4))
	j = base.F64_convert_i32_u(O)
	n = 195
	P = *(*int32)(unsafe.Add(a, _consts[114]))
	if P != 0 {
		goto i
	}
	Fn2516(m, j, n)
	a = m.M
c:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(V+b)+8))
	k = base.F64_convert_i32_u(W)
	r = 195
	X = *(*int32)(unsafe.Add(a, _consts[114]))
	if X != 0 {
		goto j
	}
	Fn2516(m, k, r)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = E + b
	v = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if v < 1 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	h = ac + int32(uint32(v)>>5)&67108832
	an = *(*int64)(unsafe.Add(a, uint32(h)))
	i = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(v)>>4))) % 64)
	if an&i == 0 {
		goto a
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[128]))
	if ae == ad {
		goto k
	}
	ao = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if ao&i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = 1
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
	af = *(*int32)(unsafe.Add(a, _consts[114]))
	if af != 0 {
		goto m
	}
	Fn2516(m, l, w)
	a = m.M
e:
	al = *(*int32)(unsafe.Add(a, _consts[0]))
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
	C = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*int32)(unsafe.Add(a, _consts[55]))
	p = *(*int32)(unsafe.Add(a, _consts[54]))
	if p == 16 {
		c = o << 4
		R = 0
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115]))) = R
		S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = n
		ap = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
		*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = j
		*(*int32)(unsafe.Add(a, _consts[55])) = (o + 1) & 15
		Fn2516(m, ap, S)
		a = m.M
		goto c
	}
	T = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = p + 1
	q = (o + p) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[115]))) = T
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[57]))) = n
	*(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[56]))) = j
	goto f
j:
	g = base.I32_trunc_sat_f64_s(k)
	if g != 0 {
		goto p
	}
g:
	goto d
p:
	D = *(*int32)(unsafe.Add(a, _consts[1]))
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
	s = *(*int32)(unsafe.Add(a, _consts[55]))
	t = *(*int32)(unsafe.Add(a, _consts[54]))
	if t == 16 {
		d = s << 4
		Z = 0
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115]))) = Z
		aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))) = r
		aq = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
		*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))) = k
		*(*int32)(unsafe.Add(a, _consts[55])) = (s + 1) & 15
		Fn2516(m, aq, aa)
		a = m.M
		goto d
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = t + 1
	u = (s + t) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[115]))) = ab
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[57]))) = r
	*(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[56]))) = k
	goto g
m:
	x = base.I32_trunc_sat_f64_s(l)
	if x != 0 {
		goto r
	}
s:
	goto e
r:
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if x < 1 {
		goto t
	}
	if !(uint32(x) < uint32(ag)) {
	}
t:
	ah = 0
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	z = *(*int32)(unsafe.Add(a, _consts[54]))
	if z == 16 {
		e = y << 4
		ai = 0
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))) = ai
		aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))) = w
		ar = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
		*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[56]))) = l
		*(*int32)(unsafe.Add(a, _consts[55])) = (y + 1) & 15
		Fn2516(m, ar, aj)
		a = m.M
		goto e
	}
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = z + 1
	A = (y + z) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[115]))) = ak
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[57]))) = w
	*(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[56]))) = l
	goto s
}
func Fn2559(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	c = l + int32(uint32(b)>>5)&67108832
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	d = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(b)>>4))) % 64)
	if p&d == 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[128]))
	if o == n {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if q&d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = 1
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
func Fn2563(m *base.Module, l0 int32) {
	a := m.M
	var l, f, g, n, h, o, i, b, p, c, q, d, r, s, t, j int32
	var e, k int32
	var u int64
	_, _, _ = l, o, r
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + l0
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = *(*int32)(unsafe.Add(a, _consts[103]))
	if n == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	o = 0
	i = *(*int32)(unsafe.Add(a, _consts[104]))
	b = *(*int32)(unsafe.Add(a, _consts[105]))
	p = *(*int32)(unsafe.Add(a, _consts[106]))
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
	*(*int32)(unsafe.Add(a, _consts[106])) = c
	q = 0
	d = Fn906(m, i, c<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[104])) = d
	if d == q {
		goto e
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[105]))
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	j = t
	e = s
	k = d
b:
	*(*int32)(unsafe.Add(a, _consts[105])) = e + 1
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
func Fn2572(m *base.Module, l0 int32, l1 int32) int32 {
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
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	if aj != 0 {
		goto m
	}
	Fn2505(m)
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
	aI = *(*int32)(unsafe.Add(a, _consts[90]))
	aJ = Fn2475(m, aI, 16784871, v)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+23)>>3))+uint32(_consts[66]))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[7]))))
	s = H * 12
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	if uint32(at) <= uint32(k) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8]))) = k + I
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	av = 72
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(k)>>4)))) = uint8(av)
	f = k
	goto a
p:
	f = G
	goto a
q:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aq
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aO = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aO) >> 20)
	ar = *(*int32)(unsafe.Add(a, _consts[90]))
	as = Fn2475(m, ar, 16784746, b)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))) = j + F
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(j)>>4)))) = uint8(E)
	G = j
	goto c
m:
	ak = 0
	aK = *(*int64)(unsafe.Add(a, _consts[91]))
	aL = *(*int64)(unsafe.Add(a, _consts[92]))
	Q = aK + aL
	w = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	aM = *(*int64)(unsafe.Add(a, _consts[94]))
	if aM < 51 {
		y = w
		goto s
	}
	aN = *(*int64)(unsafe.Add(a, _consts[95]))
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
	V = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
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
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2524(m, Q)
	a = m.M
D:
	if uint32(d) < 8193 {
		goto E
	}
	al = Fn2525(m, d, E)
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
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[66]))))
	am = Fn2523(m, q)
	a = m.M
	if am == 0 {
		goto q
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[7]))))
	r = q * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	an = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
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
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	if ax != 0 {
		goto F
	}
	Fn2505(m)
	a = m.M
	goto d
G:
	f = L
	goto a
H:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aE
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aT = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aT) >> 20)
	aF = *(*int32)(unsafe.Add(a, _consts[90]))
	aG = Fn2475(m, aF, 16784746, c)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto G
f:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8]))) = l + K
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(l)>>4)))) = uint8(J)
	L = l
	goto e
F:
	ay = 0
	aP = *(*int64)(unsafe.Add(a, _consts[91]))
	aQ = *(*int64)(unsafe.Add(a, _consts[92]))
	Z = aP + aQ
	z = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	aR = *(*int64)(unsafe.Add(a, _consts[94]))
	if aR < 51 {
		B = z
		goto I
	}
	aS = *(*int64)(unsafe.Add(a, _consts[95]))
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
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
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
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2524(m, Z)
	a = m.M
T:
	if uint32(e) < 8193 {
		goto U
	}
	az = Fn2525(m, e, J)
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[66]))))
	aA = Fn2523(m, t)
	a = m.M
	if aA == 0 {
		goto H
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[7]))))
	u = t * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	if uint32(aB) <= uint32(l) {
		e = K
		goto d
	}
	goto f
	goto f
}
func Fn2573(m *base.Module, l0 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if ac != 0 {
		goto i
	}
	Fn2505(m)
	a = m.M
	goto b
g:
	aB = m.G0
	s = aB - 16
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_s(l0)
	aC = *(*int32)(unsafe.Add(a, _consts[90]))
	aD = Fn2475(m, aC, 16784871, s)
	a = m.M
	Fn1303(m)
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
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[130]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[7]))))
	p = C * 12
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	if uint32(am) <= uint32(h) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8]))) = h + D
	an = *(*int32)(unsafe.Add(a, _consts[10]))
	ao = 72
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(h)>>4)))) = uint8(ao)
	f = h
	goto a
k:
	f = B
	goto a
l:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aI = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aI) >> 20)
	ak = *(*int32)(unsafe.Add(a, _consts[90]))
	al = Fn2475(m, ak, 16784746, b)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8]))) = g + A
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(g)>>4)))) = uint8(z)
	B = g
	goto c
i:
	ad = 0
	aE = *(*int64)(unsafe.Add(a, _consts[91]))
	aF = *(*int64)(unsafe.Add(a, _consts[92]))
	I = aE + aF
	t = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	aG = *(*int64)(unsafe.Add(a, _consts[94]))
	if aG < 51 {
		v = t
		goto n
	}
	aH = *(*int64)(unsafe.Add(a, _consts[95]))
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
	O = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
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
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2524(m, I)
	a = m.M
y:
	if uint32(d) < 8193 {
		goto z
	}
	ae = Fn2525(m, d, z)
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
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[66]))))
	af = Fn2523(m, n)
	a = m.M
	if af == 0 {
		goto l
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[7]))))
	o = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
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
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if aq != 0 {
		goto A
	}
	Fn2505(m)
	a = m.M
	goto d
B:
	f = G
	goto a
C:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ax
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aN = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aN) >> 20)
	ay = *(*int32)(unsafe.Add(a, _consts[90]))
	az = Fn2475(m, ay, 16784746, c)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))) = i + F
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(i)>>4)))) = uint8(E)
	G = i
	goto e
A:
	ar = 0
	aJ = *(*int64)(unsafe.Add(a, _consts[91]))
	aK = *(*int64)(unsafe.Add(a, _consts[92]))
	S = aJ + aK
	w = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	aL = *(*int64)(unsafe.Add(a, _consts[94]))
	if aL < 51 {
		y = w
		goto D
	}
	aM = *(*int64)(unsafe.Add(a, _consts[95]))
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
	X = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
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
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2524(m, S)
	a = m.M
O:
	if uint32(e) < 8193 {
		goto P
	}
	as = Fn2525(m, e, E)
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
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[66]))))
	at = Fn2523(m, q)
	a = m.M
	if at == 0 {
		goto C
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[7]))))
	r = q * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	au = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	if uint32(au) <= uint32(i) {
		e = F
		goto d
	}
	goto f
	goto f
}
func Fn2576(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn2581(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, b, B, c, o, e, f, p, C, q, r, i, g, D, E, F int32
	var G, d, s, t, h, u, v, j, H, I, J, k, l, n, K, L int32
	var N, O, w, x int32
	var y, z, P int64
	A = m.G0
	b = A - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(B+l0)))
	o = 4
	if o < c {
		goto c
	}
	e = o
d:
	if 16777217 <= c {
		goto e
	}
	f = e << 3
	p = f + 16
	if uint32(p) < 8193 {
		goto f
	}
	C = Fn2503(m, p, 72)
	a = m.M
	d = C
a:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	h = t + d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	u = d + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	if f == s {
		goto g
	}
	base.MemoryFill(m, t+u, int32(0), f)
g:
	v = c << 3
	if v == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(j+d)+4))
	base.MemoryCopy(m, j+H, j+l0+16, v)
h:
	if c < 1 {
		goto i
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	k = l0 + 16
	l = I
	n = J
j:
	y = *(*int64)(unsafe.Add(a, uint32(n+k)))
	if y&-8796093022208 != -1618481116086272 {
		w = n
		goto k
	}
	K = Fn2581(m, base.I32_wrap_i64(y))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(K)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn2578(m, d, l, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	w = O
k:
	x = l + 1
	if c != x {
		k = k + 8
		l = x
		n = w
		goto j
	}
i:
	m.G0 = b + 32
	return d
c:
	e = c
	goto d
e:
	Fn2571(m, base.I64_extend_i32_u(e))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+23)>>3))+uint32(_consts[66]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[7]))))
	i = q * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	D = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	if !(uint32(D) <= uint32(g)) {
		*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8]))) = g + r
		E = *(*int32)(unsafe.Add(a, _consts[10]))
		F = 72
		*(*uint8)(unsafe.Add(a, uint32(E+int32(uint32(g)>>4)))) = uint8(F)
		d = g
		goto a
	}
	G = Fn2503(m, r, 72)
	a = m.M
	d = G
	goto a
b:
	return 0
}
func Fn2583(m *base.Module) {
	a := m.M
	var h, i, b, e, d, j, k, l, n int32
	var o float64
	var f, c, g, p, q int64
	_, _ = h, n
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[0]))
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
func Fn2588(m *base.Module, l0 int32) {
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
func Fn2593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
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
	o = *(*int32)(unsafe.Add(a, _consts[0]))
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
func Fn2595(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	if ab != 0 {
		goto h
	}
	Fn2505(m)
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l2+11)>>3))+uint32(_consts[66]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[7]))))
	o = B * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	if uint32(al) <= uint32(g) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8]))) = g + C
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	an = 195
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(g)>>4)))) = uint8(an)
	i = g
	goto a
k:
	i = A
	goto a
l:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aF = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aF) >> 20)
	aj = *(*int32)(unsafe.Add(a, _consts[90]))
	ak = Fn2475(m, aj, 16784746, b)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8]))) = f + z
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(f)>>4)))) = uint8(y)
	A = f
	goto c
h:
	ac = 0
	aB = *(*int64)(unsafe.Add(a, _consts[91]))
	aC = *(*int64)(unsafe.Add(a, _consts[92]))
	H = aB + aC
	r = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	aD = *(*int64)(unsafe.Add(a, _consts[94]))
	if aD < 51 {
		t = r
		goto n
	}
	aE = *(*int64)(unsafe.Add(a, _consts[95]))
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
	N = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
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
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2524(m, H)
	a = m.M
y:
	if uint32(d) < 8193 {
		goto z
	}
	ad = Fn2525(m, d, y)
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
	l = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[66]))))
	ae = Fn2523(m, l)
	a = m.M
	if ae == 0 {
		goto l
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[7]))))
	n = l * 12
	f = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	af = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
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
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	if ap != 0 {
		goto A
	}
	Fn2505(m)
	a = m.M
	goto d
B:
	i = F
	goto a
C:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aw
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aK = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aK) >> 20)
	ax = *(*int32)(unsafe.Add(a, _consts[90]))
	ay = Fn2475(m, ax, 16784746, c)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8]))) = h + E
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(h)>>4)))) = uint8(D)
	F = h
	goto e
A:
	aq = 0
	aG = *(*int64)(unsafe.Add(a, _consts[91]))
	aH = *(*int64)(unsafe.Add(a, _consts[92]))
	R = aG + aH
	u = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	aI = *(*int64)(unsafe.Add(a, _consts[94]))
	if aI < 51 {
		w = u
		goto D
	}
	aJ = *(*int64)(unsafe.Add(a, _consts[95]))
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
	W = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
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
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
	Fn2524(m, R)
	a = m.M
O:
	if uint32(e) < 8193 {
		goto P
	}
	ar = Fn2525(m, e, D)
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
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[66]))))
	as = Fn2523(m, p)
	a = m.M
	if as == 0 {
		goto C
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[7]))))
	q = p * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	at = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	if uint32(at) <= uint32(h) {
		e = E
		goto d
	}
	goto f
	goto f
}
func Fn2608(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn2607(m, b+16, b)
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
	r = *(*int32)(unsafe.Add(a, _consts[0]))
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
func Fn2609(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2610(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn2594(m, b+16, b)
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
func Fn2611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	m.T0[l4].(func(*base.Module, int32, int32, int32, int32))(m, l0, b, l2, l3)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto e
	}
	return
}
func Fn2612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1525(m, l0, b, l2, l3)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto e
	}
	return
}
func Fn2623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16784443
	*(*int32)(unsafe.Add(a, uint32(c))) = 16784570
	i = *(*int32)(unsafe.Add(a, _consts[90]))
	j = Fn2475(m, i, 16784588, c)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = Fn2622(m, l0)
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d == k {
		goto a
	}
	if uint32(b) < uint32(d) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	e = int32(uint32(b) >> 5)
	f = l + e&134217472 + e&224
	s = *(*int64)(unsafe.Add(a, uint32(f)))
	t = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if s&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(t^-1) == 0 {
		goto a
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(n+int32(uint32(b)>>9)))) = uint8(o)
	goto a
}
func Fn2624(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, b, i, c, j, d, e, k, l int32
	var n, o, p, q, r, s int64
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, _consts[122])) = g
	n = *(*int64)(unsafe.Add(a, _consts[131]))
	o = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, _consts[131])) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = n
	p = *(*int64)(unsafe.Add(a, _consts[132]))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, _consts[132])) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, _consts[149])) = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if b == f {
		goto a
	}
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if c == i {
		goto a
	}
	if uint32(b) < uint32(c) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	d = int32(uint32(b) >> 5)
	e = j + d&134217472 + d&224
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	s = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if r&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(s^-1) == 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(k+int32(uint32(b)>>9)))) = uint8(l)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = 3
	return
}
func Fn2628(m *base.Module, l0 int32) {
	a := m.M
	var j, k, l, b, c, n, o, p, q, r, d, e, s, t, u, f int32
	var g, v, w, x, h, i, y, z int32
	j = *(*int32)(unsafe.Add(a, _consts[150]))
	if uint32(l0) < uint32(j) {
	} else {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[151]))
		b = l0<<1 + 1024
		c = 3
		n = Fn906(m, l, b<<(uint(c)%32))
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[151])) = n
		o = *(*int32)(unsafe.Add(a, _consts[152]))
		p = Fn906(m, o, b)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[152])) = p
		q = *(*int32)(unsafe.Add(a, _consts[153]))
		r = Fn906(m, q, b<<2)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[153])) = r
		d = *(*int32)(unsafe.Add(a, _consts[150]))
		e = (b - d) << (uint(c) % 32)
		if e == k {
		} else {
			s = 0
			t = *(*int32)(unsafe.Add(a, _consts[151]))
			base.MemoryFill(m, t+d<<3, s, e)
		}
		u = 0
		f = *(*int32)(unsafe.Add(a, _consts[150]))
		g = b - f
		if g == u {
		} else {
			v = 0
			w = *(*int32)(unsafe.Add(a, _consts[152]))
			base.MemoryFill(m, w+f, v, g)
		}
		x = 0
		h = *(*int32)(unsafe.Add(a, _consts[150]))
		i = (b - h) << 2
		if i == x {
		} else {
			y = 0
			z = *(*int32)(unsafe.Add(a, _consts[153]))
			base.MemoryFill(m, z+h<<2, y, i)
		}
		*(*int32)(unsafe.Add(a, _consts[150])) = b
	}
	return
}
func Fn2629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, w, x, y, c, f, z, A, B, C, D, g, h, E, F, G int32
	var i, j, H, I, J, k, l, K, L, n, N, O, d, o, p, P int32
	var Q, R int32
	var b float64
	var q, r, s, t, u, e int64
	_ = P
	v = l2
	w = *(*int32)(unsafe.Add(a, _consts[150]))
	if uint32(l0) < uint32(w) {
		goto d
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[151]))
	c = l0<<1 + 1024
	f = 3
	z = Fn906(m, y, c<<(uint(f)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[151])) = z
	A = *(*int32)(unsafe.Add(a, _consts[152]))
	B = Fn906(m, A, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[152])) = B
	C = *(*int32)(unsafe.Add(a, _consts[153]))
	D = Fn906(m, C, c<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[153])) = D
	g = *(*int32)(unsafe.Add(a, _consts[150]))
	h = (c - g) << (uint(f) % 32)
	if h == x {
		goto e
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[151]))
	base.MemoryFill(m, F+g<<3, E, h)
e:
	G = 0
	i = *(*int32)(unsafe.Add(a, _consts[150]))
	j = c - i
	if j == G {
		goto f
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[152]))
	base.MemoryFill(m, I+i, H, j)
f:
	J = 0
	k = *(*int32)(unsafe.Add(a, _consts[150]))
	l = (c - k) << 2
	if l == J {
		goto g
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[153]))
	base.MemoryFill(m, L+k<<2, K, l)
g:
	*(*int32)(unsafe.Add(a, _consts[150])) = c
d:
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	r = q + -1
	if 3 < uint64(r) {
		goto a
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto h
	}
	s = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(s) {
		goto i
	}
	t = s
j:
	e = t
b:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(Q+l0<<3))) = e
	R = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*uint8)(unsafe.Add(a, uint32(R+l0))) = uint8(v)
	return
a:
	e = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
h:
	if base.F64_ge(b, float64(0)) == 0 {
		goto k
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
k:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	p = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
l:
	e = base.I64_extend_i32_u(p) | -2212217395085312
	goto b
i:
	t = 9221120237041090560
	goto j
c:
	n = Fn2481(m, 0, 4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	d = n + O
	u = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d))) = base.F64_lt(b, float64(0))
	if uint64(u) < 4294967296 {
		goto n
	}
	o = 2
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	p = n
	goto l
m:
	return
n:
	o = 1
	goto o
}
func Fn2658(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	p := m.M
	var d, e, f, g, h, i, j, a, k int32
	var b, l, c, n, o int64
	d = 16998400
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
							j = 16998408
						} else {
							j = 16998424
						}
						a = j
					} else {
						a = 16998416
					}
				} else {
					if l1 == l3 {
						g = base.B2i32(uint64(l0) < uint64(l2))
					} else {
						g = base.B2i32(l1 < l3)
					}
					if g == 0 {
						if l0^l2|(l1^l3) == 0 {
							i = 16998408
						} else {
							i = 16998424
						}
						a = i
					} else {
						a = 16998416
					}
				}
			} else {
				a = 16998408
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
func Fn2659(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	p := m.M
	var d, e, f, g, h, i, j, a, k int32
	var b, l, c, n, o int64
	d = 16998400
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
							j = 16998408
						} else {
							j = 16998424
						}
						a = j
					} else {
						a = 16998416
					}
				} else {
					if l1 == l3 {
						g = base.B2i32(uint64(l0) < uint64(l2))
					} else {
						g = base.B2i32(l1 < l3)
					}
					if g == 0 {
						if l0^l2|(l1^l3) == 0 {
							i = 16998408
						} else {
							i = 16998424
						}
						a = i
					} else {
						a = 16998416
					}
				}
			} else {
				a = 16998408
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
func Fn2666(m *base.Module, l0 int32, l1 float64) {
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
func Fn2667(m *base.Module, l0 int32, l1 float32) {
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
