package p324

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p323"
	"math"
	"unsafe"
)

func Fn23(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681783732988805120
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 187872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2174280, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn31(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var k, v, w, x, y, l, n int64
	var z, A float64
	o = m.G0
	b = o - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[3])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	A = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = A
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn10157(m, l0, b, 222232, 3784272)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(z)
	goto f
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	Fn9162(m, b+32, b+16, 441576, 3784200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn96(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, o, p, q, r, c, d, s, h, t, e, u int32
	var i, v, j, w, f float64
	var k, g, x, l, y, z, A int64
	n = m.G0
	b = n - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
b:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	c = r + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if d == q {
		goto d
	}
	i = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if d != 7 {
		e = d
		f = i
		goto a
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		e = d
		f = i
		goto a
	}
d:
	v = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = v
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+96))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = j
	if uint32(h) < 3 {
		e = h
		f = j
		goto a
	}
	Fn10056(m, l1)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	e = t
	f = w
a:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = f
	l = base.I64_extend_i32_u(e) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn8797(m, l0, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2160
		return
	}
c:
	return
}
func Fn138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, l, n int32
	var c, d, o, p, q, r, e, f, s, t, u, v, w, x, g int64
	h = m.G0
	b = h - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	Fn9873(m, b+112, b+80, b+64, b+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9873(m, b+112, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
d:
	m.G0 = b + 2192
	return
a:
	return
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto d
}
func Fn303(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, c, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w int64
	var x, y, d, e float64
	f = m.G0
	a = f - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(g-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	c = i + l1
	n = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = n
	x = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = x
	o = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p
	Fn10157(m, a+96, a+48, 3152, 5388792)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = r
	Fn10157(m, a+80, a+32, 3152, 5388864)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = v
	Fn9879(m, a+64, a+16, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+72))
	y = *(*float64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	if base.F64_ne(y, float64(-1)) != 0 {
		goto c
	}
	d = float64(0)
d:
	if w == 1 {
		goto e
	}
	e = float64(1)
f:
	*(*float64)(unsafe.Add(b, uint32(l0))) = e
	m.G0 = a + 2176
	return
a:
	return
c:
	d = float64(1)
	goto d
e:
	e = d
	goto f
}
func Fn390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l int32
	var n float64
	var c, e, f, o, p, q, r, s, t, u, v, w int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4016)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn9876(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto d
}
func Fn397(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, g, h, c, i, j, k, l int32
	var n float64
	var d, o, p, q, r, s, t, u, v, w, x, y int64
	e = m.G0
	a = e - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(f-(a+160)) < 131073 {
		goto b
	}
	Fn8678(m, a+160)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	c = h + l1
	n = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = n
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	o = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = o
	Fn10157(m, a+128, a+80, 660208, 4927056)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = q
	Fn10157(m, a+112, a+64, 594632, 4927128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = s
	Fn10157(m, a+96, a+48, 183536, 4927200)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = y
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2208
		return
	}
a:
	return
}
func Fn426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n int32
	var o float64
	var d, p, e, f, q, r, s, t, u, v, w, x, y, z int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	p = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	Fn10157(m, b+128, b+80, 521192, 4453728)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	Fn9898(m, b+112, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
a:
	return
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto d
}
func Fn514(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681780434453921792
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 183648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2170032, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn672(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, f, d, e, p, g, q, r, s, t int32
	var h, i, j, u, k, c, v, w, x int64
	var y, z float64
	l = m.G0
	b = l - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 1)
	a = m.M
	e = f + d
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = y
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f + p
	z = *(*float64)(unsafe.Add(a, uint32(g)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = z
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	Fn10157(m, b+96, b+48, 486232, 4422336)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = Fn10113(m, r+4510, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(s)
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, e, d, n, f, o, p int32
	var q, r float64
	var g, h, i, s, t, c, u, v, w, x, y, z int64
	j = m.G0
	a = j - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(k-(a+176)) < 131073 {
		goto a
	}
	Fn8678(m, a+176)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = q
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	h = 1
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	i = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = i
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	s = int64(*(*uint8)(unsafe.Add(b, uint32(f)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = s
	r = *(*float64)(unsafe.Add(b, uint32(f)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	Fn9878(m, a+128, a+80, a+64)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	u = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	y = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = w
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2224
		return
	}
b:
	return
}
func Fn770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, o, p, q, r, c, d, s, h, t, e, u int32
	var i, v, j, w, f float64
	var k, g, x, l, y, z, A int64
	n = m.G0
	b = n - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
b:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	c = r + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if d == q {
		goto d
	}
	i = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if d != 7 {
		e = d
		f = i
		goto a
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		e = d
		f = i
		goto a
	}
d:
	v = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = v
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+96))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = j
	if uint32(h) < 3 {
		e = h
		f = j
		goto a
	}
	Fn10056(m, l1)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	e = t
	f = w
a:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = f
	l = base.I64_extend_i32_u(e) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9221(m, l0, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2160
		return
	}
c:
	return
}
func Fn792(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682140524512018432
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 189784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2176584, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn932(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682142173779460096
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 195104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2180976, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn1034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, d, k, l, n, o int32
	var p, e, c, q, r, s, t, u, v, w, x, y int64
	var z float64
	f = m.G0
	b = f - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	z = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = z
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = Fn10113(m, k+6786, i)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(l)
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9870(m, b+96, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2192
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn1081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n int32
	var o, p float64
	var d, e, f, q, r, s, t, u, v, w, x, g int64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+176)) < 131073 {
		goto a
	}
	Fn8678(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Fn9876(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9887(m, b+96, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2224
		return
	}
b:
	return
}
func Fn1175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn9900(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn1183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681801325174849536
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 184152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2170608, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn1232(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681857400267866112
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 189264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2176008, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn1250(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, e, c, d, o, f, p, q, r, s int32
	var g, h, i, t, j, u, v, w, x, y int64
	var z, A float64
	k = m.G0
	b = k - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = z
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + o
	A = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = A
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	Fn10157(m, b+80, b+48, 486056, 4344576)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn10113(m, q+4182, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(r)
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn1258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, d, k, l, n, o int32
	var p, e, c, q, r, s, t, u, v, w, x, y int64
	var z float64
	f = m.G0
	b = f - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	z = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = z
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = Fn10113(m, k+6784, i)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(l)
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9870(m, b+96, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2192
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn1276(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682152069384110080
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 191944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2178240, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn1303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n int32
	var o float64
	var d, p, e, f, q, r, s, t, u, v, w, x, y, z int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	p = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	Fn10157(m, b+128, b+80, 521016, 4453584)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	Fn9898(m, b+112, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
a:
	return
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto d
}
func Fn1373(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682153718651551744
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 194968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2180832, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn1504(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681813419802755072
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 186272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2172768, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn1571(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, e, c, d, o, f, p, q, r, s int32
	var g, h, i, t, j, u, v, w, x, y int64
	var z, A float64
	k = m.G0
	b = k - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = z
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + o
	A = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = A
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	Fn10157(m, b+80, b+48, 143552, 4423704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn10113(m, q+4551, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(r)
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn1592(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n int32
	var c, d, o, p, e, q, r, s, t, u, v int64
	var w, x float64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(w) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	Fn10157(m, b+80, b+48, 136616, 5429328)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e == 0 {
		goto d
	}
	if e != 7 {
		goto f
	}
	x = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(x) == 0 {
		goto d
	}
f:
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn10157(m, b+64, b+32, 136616, 5429400)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9943(m, l0, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 2144
		return
	}
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, x, y, z, A, d int64
	e = m.G0
	b = e - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	Fn10157(m, b+112, b+48, 376, 4348320)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	r = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	i = *(*int32)(unsafe.Add(a, uint32(b)+120))
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = Fn10113(m, j+4207, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(k)
	if i == c {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9292(m, b+64, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
e:
	m.G0 = b + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96824)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	goto e
}
func Fn1626(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, c, n, d int32
	var e, f, g, o, p, q, r, s, t, u, v int64
	var w, x float64
	h = m.G0
	b = h - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(f) == 4 {
		goto c
	}
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g&4294967295 != 4 {
		goto d
	}
c:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9070(m, l0, 1, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
e:
	m.G0 = b + 2144
	return
a:
	return
d:
	if f == 1 {
		c = l2
		goto f
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	Fn9067(m, b+80, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = b + 80
f:
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	if g == 1 {
		d = l1
		goto g
	}
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	Fn9067(m, b+64, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = b + 64
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	x = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(w, x)
	goto e
}
func Fn1873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l int32
	var n float64
	var c, e, f, o, p, q, r, s, t, u, v, w int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3600)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn9876(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto d
}
func Fn1893(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v float64
	var w, x, y, z, k, l, A, B int64
	n = m.G0
	b = n - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[21])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	v = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = v
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9881(m, l0, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2128
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(u)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 277096, 3339456)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1921(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, g, d, o, p, h, q int32
	var i, c, e, r, f, j, s, t int64
	var u, v, w float64
	k = m.G0
	b = k - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = g + l1
	c = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if c != 6 {
		goto d
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	r = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	Fn9881(m, l0, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	m.G0 = b + 2192
	return
a:
	return
d:
	v = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = v
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	h = g + p
	w = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	j = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	Fn9870(m, l0, b+64, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, k, l int32
	var c, d, n, o, p, q, r, s, t, u, v, w int64
	var e, f float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(d+-1) {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(l4)))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) == 1 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto g
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2128
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	Fn9902(m, b+64, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto f
e:
	if d == 0 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	j = Fn10003(m, b+48)
	a = m.M
	if j == 0 {
		goto d
	}
	goto c
g:
	v = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto h
}
func Fn2096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, o, p, q, r, c, d, s, h, t, e, u int32
	var i, v, j, w, f float64
	var k, g, x, l, y, z, A int64
	n = m.G0
	b = n - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
b:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	c = r + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if d == q {
		goto d
	}
	i = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if d != 7 {
		e = d
		f = i
		goto a
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		e = d
		f = i
		goto a
	}
d:
	v = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = v
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+96))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = j
	if uint32(h) < 3 {
		e = h
		f = j
		goto a
	}
	Fn10056(m, l1)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	e = t
	f = w
a:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = f
	l = base.I64_extend_i32_u(e) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9441(m, l0, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2160
		return
	}
c:
	return
}
func Fn2136(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, e, c, d, o, f, p, q, r, s int32
	var g, h, i, t, j, u, v, w, x, y int64
	var z, A float64
	k = m.G0
	b = k - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = z
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + o
	A = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = A
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	Fn10157(m, b+80, b+48, 486056, 4436664)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn10113(m, q+4597, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(r)
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn2185(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var k, v, w, x, y, l, n int64
	var z, A float64
	o = m.G0
	b = o - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[24])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	A = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = A
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn10157(m, l0, b, 593440, 5472456)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(z)
	goto f
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	Fn9162(m, b+32, b+16, 149184, 5472384)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn2235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var k, v, w, x, y, l, n int64
	var z, A float64
	o = m.G0
	b = o - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[25])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	A = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = A
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn10157(m, l0, b, 592328, 5466480)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(z)
	goto f
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	Fn9162(m, b+32, b+16, 149184, 5466408)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn2253(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681884888058560512
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 196152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2182272, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn2280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, e, c, l, f, n, o, p int32
	var q, r float64
	var d, g, h, s, t, u, v, w, x, y, z int64
	i = m.G0
	b = i - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = q
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + l
	r = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = r
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn2281(m, l0, o, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn2342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, d, k, l, n, o int32
	var p, e, c, q, r, s, t, u, v, w, x, y int64
	var z float64
	f = m.G0
	b = f - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	z = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = z
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = Fn10113(m, k+6788, i)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(l)
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9870(m, b+96, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2192
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn2405(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682000336779476992
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 186176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2172624, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn2429(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, d, k, l, n, o, p, q int32
	var r float64
	var e, s, f, t, u, v, w, x, c, y, z int64
	g = m.G0
	a = g - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(h-(a+176)) < 131073 {
		goto b
	}
	Fn8678(m, a+176)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	d = j + l1
	r = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = r
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	s = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
	Fn10157(m, a+144, a+80, 143552, 4425072)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	n = *(*int32)(unsafe.Add(b, _consts[5]))
	o = Fn10113(m, n+4558, l)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(o)
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn9870(m, a+112, a+64, a+48, a+32)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	y = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	Fn8889(m, l0, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2224
		return
	}
a:
	return
}
func Fn2458(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v float64
	var w, x, y, z, k, l, A, B int64
	n = m.G0
	b = n - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
g:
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
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	v = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = v
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9900(m, l0, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2128
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(u)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 450064, 3987240)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn2549(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v float64
	var w, x, y, z, k, l, A, B int64
	n = m.G0
	b = n - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[29])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	v = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = v
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9900(m, l0, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2128
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(u)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 263216, 3720048)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn2682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, c, n int32
	var d, o, p, e, f, g, q, r, s, t int64
	var u, v float64
	h = m.G0
	b = h - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	u = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = u
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	v = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = v
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn2773(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var k, v, w, x, y, l, n int64
	var z, A float64
	o = m.G0
	b = o - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[32])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	A = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = A
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn10157(m, l0, b, 592360, 5467272)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(z)
	goto f
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	Fn9162(m, b+32, b+16, 149184, 5467200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn2816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k int32
	var l float64
	var d, n, o, p, q, r, s, t, u, v, w, x, y, z int64
	e = m.G0
	b = e - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = l
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	n = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	Fn10157(m, b+112, b+80, 483120, 4337880)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn9870(m, b+96, b+64, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2192
	return
a:
	return
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto d
}
func Fn2837(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, i, j, k, l, n int32
	var o, p, q, r, s, t, u, v, w, x int64
	var d, e, c float64
	f = m.G0
	a = f - 2160
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(g-(a+112)) < 131073 {
		goto b
	}
	Fn8678(m, a+112)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	o = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = p
	Fn10157(m, a+96, a+64, 3152, 4643592)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	Fn10157(m, a+80, a+48, 139696, 4643664)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	d = float64(0)
	k = Fn10129(m, a+32, 595928, 9)
	b = m.M
	if k != 0 {
		c = d
		goto c
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = v
	l = Fn10129(m, a+16, 97696, 15)
	b = m.M
	if l != 0 {
		c = d
		goto c
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = x
	n = Fn10129(m, a, 101912, 16)
	b = m.M
	if n != 0 {
		goto d
	}
	e = float64(1)
e:
	c = e
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = c
	m.G0 = a + 2160
	return
a:
	return
d:
	e = float64(0)
	goto e
}
func Fn2905(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v float64
	var w, x, y, z, k, l, A, B int64
	n = m.G0
	b = n - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[33])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	v = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = v
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9900(m, l0, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2128
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(u)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 440760, 4326072)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn2978(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v float64
	var w, x, y, z, k, l, A, B int64
	n = m.G0
	b = n - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[34])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	v = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = v
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9886(m, l0, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2128
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(u)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 440760, 5777448)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3012(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681859049535307776
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 196200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2182344, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn3112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k, l int32
	var n float64
	var e, o, c, p, q, r, s, t, u, v, w, x, y int64
	f = m.G0
	b = f - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = n
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	o = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	Fn10157(m, b+128, b+80, 6328, 2904288)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9870(m, b+112, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
a:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn3119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, c, d, n, o, p, q int32
	var r, s float64
	var e, f, g, t, u, v, w, x, y, z, h int64
	i = m.G0
	b = i - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = l + c
	r = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = r
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	s = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = s
	f = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = Fn10113(m, n+3089, c)
	a = m.M
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(o)
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn3120(m, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2128
	return
b:
	return
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto f
}
func Fn3121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, c, d, n, o, p, q int32
	var r, s float64
	var e, f, g, t, u, v, w, x, y, z, h int64
	i = m.G0
	b = i - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = l + c
	r = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = r
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	s = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = s
	f = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = Fn10113(m, n+3111, c)
	a = m.M
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(o)
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn3120(m, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2128
	return
b:
	return
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto f
}
func Fn3122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, c, d, n, o, p, q int32
	var r, s float64
	var e, f, g, t, u, v, w, x, y, z, h int64
	i = m.G0
	b = i - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = l + c
	r = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = r
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	s = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = s
	f = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = Fn10113(m, n+3119, c)
	a = m.M
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(o)
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn3120(m, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2128
	return
b:
	return
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto f
}
func Fn3123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, c, d, n, o, p, q int32
	var r, s float64
	var e, f, g, t, u, v, w, x, y, z, h int64
	i = m.G0
	b = i - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = l + c
	r = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = r
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	s = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = s
	f = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = Fn10113(m, n+3123, c)
	a = m.M
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(o)
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn3120(m, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2128
	return
b:
	return
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto f
}
func Fn3163(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681666635000446976
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 181680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2167872, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn3278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, e, c, l, f, n, o, p int32
	var q, r float64
	var d, g, h, s, t, u, v, w, x, y, z int64
	i = m.G0
	b = i - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = q
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + l
	r = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = r
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn3279(m, l0, o, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn3427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, f, d, e, p, g, q, r, s, t int32
	var h, i, j, u, k, c, v, w, x int64
	var y, z float64
	l = m.G0
	b = l - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 1)
	a = m.M
	e = f + d
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = y
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f + p
	z = *(*float64)(unsafe.Add(a, uint32(g)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = z
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	Fn10157(m, b+96, b+48, 486232, 4421760)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = Fn10113(m, r+4506, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(s)
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn3520(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681749648128344064
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 189216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2175936, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn3713(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681525897512091648
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 179448)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2165496, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn3759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l int32
	var n float64
	var c, e, f, o, p, q, r, s, t, u, v, w int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+3992))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4000)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn9876(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto d
}
func Fn3768(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681442884384194560
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 178528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2164416, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn3802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l int32
	var n float64
	var c, e, f, o, p, q, r, s, t, u, v, w int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+3576))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3584)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn9876(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto d
}
func Fn3814(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681705117907419136
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 182368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2168664, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn3862(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681751297395785728
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 189368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2176152, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn3911(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682155367918993408
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 192656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2178816, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn4056(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z int64
	i = m.G0
	a = i - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(j-(a+176)) < 131073 {
		goto b
	}
	Fn8678(m, a+176)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
	Fn10157(m, a+144, a+80, 721656, 5814024)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	Fn9881(m, a+112, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2224
		return
	}
a:
	return
}
func Fn4210(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z int64
	i = m.G0
	a = i - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(j-(a+176)) < 131073 {
		goto b
	}
	Fn8678(m, a+176)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
	Fn10157(m, a+144, a+80, 721656, 5814312)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	Fn9881(m, a+112, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2224
		return
	}
a:
	return
}
func Fn4266(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682143823046901760
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 189712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2176512, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn4285(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, e, c, o, f, p int32
	var g, h, i, j, d, q, r, s, t int64
	var u, v, w, x float64
	k = m.G0
	b = k - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = u
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	v = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = v
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	w = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = w
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + o
	x = *(*float64)(unsafe.Add(a, uint32(f)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = x
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn4288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l int32
	var n, o float64
	var p, d, q, r, s, t, u, v, w, x, y, z, A, e int64
	f = m.G0
	b = f - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = n
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	o = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = o
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Fn9878(m, b+96, b+64, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	Fn4289(m, b+80, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
d:
	m.G0 = b + 2192
	return
a:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn4309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn9900(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn4311(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, c, l, n int32
	var d, e, f, o, p, q, r, g, s, t, h int64
	var u float64
	i = m.G0
	a = i - 2160
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(j-(a+112)) < 131073 {
		goto b
	}
	Fn8678(m, a+112)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if c < 6 {
		goto a
	}
	u = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(u) == 0) != 0 {
		goto a
	}
	if c|128 == 195 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	f = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	o = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	Fn9293(m, a+96, a+48, a+32)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
d:
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
	h = 4683517662825807872
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn9233(m, l0, a+16, a)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 2160
		return
	}
c:
	return
a:
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	goto d
}
func Fn4313(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682133927442251776
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 189488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2176296, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn4340(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, f, d, e, p, g, q, r, s, t int32
	var h, i, j, u, k, c, v, w, x int64
	var y, z float64
	l = m.G0
	b = l - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 1)
	a = m.M
	e = f + d
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = y
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f + p
	z = *(*float64)(unsafe.Add(a, uint32(g)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = z
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	Fn10157(m, b+96, b+48, 486232, 4422048)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = Fn10113(m, r+4508, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(s)
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn4357(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z int64
	i = m.G0
	a = i - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(j-(a+176)) < 131073 {
		goto b
	}
	Fn8678(m, a+176)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
	Fn10157(m, a+144, a+80, 721656, 5814456)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	Fn9881(m, a+112, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2224
		return
	}
a:
	return
}
func Fn4364(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, c, l, n int32
	var d, e, f, o, p, q, r, g, s, t, h int64
	var u float64
	i = m.G0
	a = i - 2160
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(j-(a+112)) < 131073 {
		goto b
	}
	Fn8678(m, a+112)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if c < 6 {
		goto a
	}
	u = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(u) == 0) != 0 {
		goto a
	}
	if c|128 == 195 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	f = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	o = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	Fn9293(m, a+96, a+48, a+32)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
d:
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
	h = 4683517662825807872
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn9233(m, l0, a+16, a)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 2160
		return
	}
c:
	return
a:
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	goto d
}
func Fn4412(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681579773581852672
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 180552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2166576, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn4456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn9900(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn4554(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, h, c, d, r, e, f, s, i, j, k, t, l int32
	var u, v, n float64
	var w, x, y, z, A, g int64
	o = m.G0
	b = o - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+32)) < 131073 {
		goto a
	}
	Fn8678(m, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto d
	}
	d = h
e:
	if d == 0 {
		e = h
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
	i = c + s
	j = f & 65535
	k = j << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	l = i + k + f&65528 + 8
	g = x
g:
	if base.B2i32(g == 0) == 0 {
		goto h
	}
	n = float64(0)
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2080
	return
b:
	return
d:
	d = base.I32_trunc_sat_f64_u(u)
	goto e
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9162(m, b+16, b, 214592, 4171200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	l = b + 16
	g = A
	goto g
h:
	v = *(*float64)(unsafe.Add(a, uint32(l)))
	n = base.F64_convert_i32_u(base.B2i32(g != 7) | base.B2i32(base.I32_trunc_sat_f64_u(v) != 0))
	goto i
}
func Fn4558(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, f, d, e, p, g, q, r, s, t int32
	var h, i, j, u, k, c, v, w, x int64
	var y, z float64
	l = m.G0
	b = l - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 1)
	a = m.M
	e = f + d
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = y
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f + p
	z = *(*float64)(unsafe.Add(a, uint32(g)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = z
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	Fn10157(m, b+96, b+48, 486256, 4434504)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = Fn10113(m, r+4594, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(s)
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn4560(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v float64
	var w, x, y, z, k, l, A, B int64
	n = m.G0
	b = n - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[57])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	v = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = v
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9900(m, l0, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2128
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(u)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 440760, 4443648)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn4627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n int32
	var o, p float64
	var d, e, f, q, r, s, t, u, v, w, x, g int64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+176)) < 131073 {
		goto a
	}
	Fn8678(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Fn9876(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9887(m, b+96, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2224
		return
	}
b:
	return
}
func Fn4679(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681670483291144192
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 181728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2167944, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn4724(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681806272977174528
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 186016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2172408, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn4769(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681824414919032832
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 188776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2175360, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn4882(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l, c, n, o int32
	var d, p, q, r, s, e, t, u, v, w, x, y, z, f int64
	var A float64
	g = m.G0
	b = g - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	j = Fn10129(m, b+80, 429224, 9)
	a = m.M
	if j != 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	k = Fn10129(m, b+64, 429208, 9)
	a = m.M
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = A
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn9878(m, b+112, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn4883(m, b+96, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2192
	return
a:
	return
}
func Fn4915(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681767240314388480
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 186216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2172696, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn5021(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682161964988760064
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 193840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2179896, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn5475(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v float64
	var w, x, y, z, k, l, A, B int64
	n = m.G0
	b = n - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[65])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	v = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = v
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9886(m, l0, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2128
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(u)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 450064, 3987168)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn5872(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j int32
	var c, k, l, n, o, p, q, r, s, t, u, v, w, x, y int64
	d = m.G0
	b = d - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(e-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn10157(m, b+112, b+80, 139696, 4859304)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	h = Fn10129(m, b+64, 135696, 8)
	a = m.M
	if h != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 2176
	return
a:
	return
d:
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Fn10157(m, b+96, b+48, 633496, 4859376)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5990(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, i, j, k int32
	var l, n, o, p, q, r, s, t, u, c, d, e int64
	f = m.G0
	a = f - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(g-(a+160)) < 131073 {
		goto b
	}
	Fn8678(m, a+160)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	l = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	Fn10157(m, a+144, a+32, 183536, 4674192)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+128, a+16, 111736, 4674264)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+136))
	if q&4294967167 != 67 {
		goto d
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = s
c:
	c = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	d = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = 4664559333583880192
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = 0
	Fn10143(m, l0, 3, a+48)
	b = m.M
	m.G0 = a + 2208
	return
a:
	return
d:
	t = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+96, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6079(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var k, v, w, x, y, l, n int64
	var z, A float64
	o = m.G0
	b = o - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[66])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	A = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = A
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn10157(m, l0, b, 430896, 3744096)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(z)
	goto f
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	Fn9162(m, b+32, b+16, 430584, 3744024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn6220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, g, c, d, q, e, f, r, h, i, j, s int32
	var t, u int32
	var v float64
	var w, x, y, z, A, k int64
	l = m.G0
	b = l - 2112
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+32)) < 131073 {
		goto b
	}
	Fn8678(m, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 0
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto f
	}
	d = g
g:
	if d == 0 {
		e = g
		goto h
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
h:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[67])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	*(*int64)(unsafe.Add(a, uint32(h+j+f&65528)+8)) = 0
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))) = uint8(s)
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2112
	return
a:
	return
e:
	Fn10017(m, 42, 96824)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = base.I32_trunc_sat_f64_u(v)
	goto g
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9166(m, b+2096, b+16, 486304, b, 4346448, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6249(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v float64
	var w, x, y, z, k, l int64
	n = m.G0
	b = n - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[68])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	v = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = v
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	t = Fn10129(m, b, 473696, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(t)
	m.G0 = b + 2112
	return
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(u)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	Fn9162(m, b+32, b+16, 446648, 4291512)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn6262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, e, c, k, l int32
	var n, o, p, q, r, d, s, t, u, v, w, x, y int64
	var z, A, f float64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn8719(m, b+96, b+80)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_eq(z, float64(0)) != 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = p
	f = A
d:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = f
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn6258(m, l0, l1, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
c:
	e = 0
	c = Fn10106(m, e, 2)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	Fn10109(m, c, e, b+64)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 1
	d = 72
	f = base.F64_convert_i32_u(c)
	goto d
}
func Fn6284(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681774936895782912
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 188800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2175432, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn6637(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, e, c, d, o, f, p, q, r, s int32
	var g, h, i, t, j, u, v, w, x, y int64
	var z, A float64
	k = m.G0
	b = k - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = z
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + o
	A = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = A
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	Fn10157(m, b+80, b+48, 143552, 4424928)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn10113(m, q+4562, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(r)
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn6677(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, e, f, c, g, q, r, d, s, h, t, u int32
	var i, j, k, v, w, x int64
	var y, z float64
	l = m.G0
	b = l - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	p = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, p, 2)
	a = m.M
	c = e + f
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = y
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn10113(m, q+5105, f)
	a = m.M
	Fn9120(m, l0, 2)
	a = m.M
	z = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = e + base.I32_trunc_sat_f64_u(z)
	s = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(r)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	if h != 0 {
		goto d
	}
	t = Fn10115(m, 588120)
	a = m.M
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(t)
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn9394(m, b+32, b+16, 2344488, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
e:
	m.G0 = b + 2112
	return
b:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(h)
	goto e
}
func Fn6709(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v float64
	var w, x, y, z, k, l, A, B int64
	n = m.G0
	b = n - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[71])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	v = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = v
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9886(m, l0, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2128
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(u)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 440760, 4326144)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn6770(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, e, o, f, p, q, d int32
	var r, g, h float64
	var c, i, s, t, u, j, v, w int64
	k = m.G0
	b = k - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	f = e + o
	r = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = r
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[73]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	Fn9870(m, b+80, b+48, b+32, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 1 < uint64(j+-1) {
		goto d
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+80))
	h = float64(0)
	d = base.F64_gt(g, h) | base.F64_lt(g, h) ^ 1
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 2160
	return
b:
	return
d:
	if base.B2i32(j == 0) != 0 {
		d = 1
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	q = Fn10003(m, b)
	a = m.M
	d = base.B2i32(q == 0)
	goto c
}
func Fn6824(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n, o, c int32
	var p, q, r, s, t, u, v, e, w, x int64
	var y, f, g float64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	d = k + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	y = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = y
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	Fn10157(m, b+80, b+48, 111736, 4842600)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	Fn9886(m, b+64, b+32, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if 1 < uint64(e+-1) {
		goto d
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+64))
	g = float64(0)
	c = base.F64_gt(f, g) | base.F64_lt(f, g) ^ 1
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 2160
	return
a:
	return
d:
	if base.B2i32(e == 0) != 0 {
		c = 1
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	o = Fn10003(m, b)
	a = m.M
	c = base.B2i32(o == 0)
	goto c
}
func Fn6852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, d, c, o, p, q, r int32
	var s, t float64
	var e, f, g, h, i, u, v, w int64
	j = m.G0
	b = j - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = n + d
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = s
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = t
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = Fn10113(m, o+3583, d)
	a = m.M
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	h = 4682412653639892992
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(p)
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn6851(m, l0, q, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = b + 2128
		return
	}
b:
	return
}
func Fn6885(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682145472314343424
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 192880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2179032, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn6936(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682157017186435072
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 192808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2178960, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn7010(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var k, v, w, x, y, l, n int64
	var z, A float64
	o = m.G0
	b = o - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[76])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	A = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = A
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn10157(m, l0, b, 592360, 5472312)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(z)
	goto f
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	Fn9162(m, b+32, b+16, 149184, 5472240)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn7114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn7144(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681826064186474496
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 188968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2175648, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn7164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, d, e, c, f, k, l int32
	var n, o, p, q, r float64
	var s, t, u, v, g, w, x, y int64
	h = m.G0
	b = h - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	n = *(*float64)(unsafe.Add(a, uint32(l4)))
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	d = 4
	Fn9120(m, l0, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = p
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = n
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	if f != 0 {
		goto c
	}
	k = Fn10115(m, 438288)
	a = m.M
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(k)
	w = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9394(m, b+32, b+16, 2258304, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
d:
	m.G0 = b + 2112
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
}
func Fn7185(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, l int32
	var n, o, d, e, p, q, r, s, t, u, v, w int64
	var x, y float64
	f = m.G0
	b = f - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 720504, 5478648)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	x = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*float64)(unsafe.Add(a, uint32(c)+24))
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	p = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = y
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	Fn9876(m, b+96, b+64, b+48, b+32, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn9918(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2208
		return
	}
a:
	return
}
func Fn7196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn7200(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681446732674891776
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 178576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2164488, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn7231(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, f, d, e, p, g, q, r, s, t int32
	var h, i, j, u, k, c, v, w, x int64
	var y, z float64
	l = m.G0
	b = l - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 1)
	a = m.M
	e = f + d
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = y
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f + p
	z = *(*float64)(unsafe.Add(a, uint32(g)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = z
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	Fn10157(m, b+96, b+48, 486232, 4418016)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = Fn10113(m, r+4479, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(s)
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn7235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var k, v, w, x, y, l, n int64
	var z, A float64
	o = m.G0
	b = o - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[84])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	A = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = A
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn10157(m, l0, b, 593440, 5467416)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(z)
	goto f
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	Fn9162(m, b+32, b+16, 149184, 5467344)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn7255(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681910176825999360
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 184712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2171184, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn7273(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, e, c, d, o, f, p, q, r, s int32
	var g, h, i, t, j, u, v, w, x, y int64
	var z, A float64
	k = m.G0
	b = k - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = z
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + o
	A = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = A
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	Fn10157(m, b+80, b+48, 143552, 4344504)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn10113(m, q+4180, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(r)
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn7379(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, c, l, n int32
	var d, e, f, o, p, q, r, g, h, s, t int64
	var u float64
	i = m.G0
	a = i - 2160
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(j-(a+112)) < 131073 {
		goto b
	}
	Fn8678(m, a+112)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if c < 6 {
		goto a
	}
	u = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(u) == 0) != 0 {
		goto a
	}
	if c|128 == 195 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	f = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	o = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	Fn9293(m, a+96, a+48, a+32)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
d:
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	h = 4693298368510689280
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	Fn9233(m, l0, a+16, a)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 2160
		return
	}
c:
	return
a:
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	goto d
}
func Fn7490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var e, b, f, g, h int32
	var c, d, i, j, k, l, n, o, p, q, r, s, t, u, v, w int64
	var x, y int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	c = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	d = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn7482(m, l0, l1, b+128, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn7511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+2344))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2352)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn7564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn7570(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, d, c, k, l, n, o, e, p, q int32
	var r, s, f, t, g, u, v, w, x, y int64
	var z, A float64
	h = m.G0
	b = h - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	Fn10157(m, b+128, b+64, 183536, 5195760)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = z
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	Fn10157(m, b+96, b+48, 111736, 5195832)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + o
	A = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = A
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	p = *(*int32)(unsafe.Add(a, uint32(d+k)))
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn985(m, l0, p, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = b + 2192
		return
	}
a:
	return
}
func Fn7579(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681951958267854848
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 184872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2171328, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn7613(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, i, j, k int32
	var l, n, o, p, q, r, s, t, u, c, d, e int64
	f = m.G0
	a = f - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(g-(a+160)) < 131073 {
		goto b
	}
	Fn8678(m, a+160)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	l = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	Fn10157(m, a+144, a+32, 183536, 4674696)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+128, a+16, 111736, 4674768)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+136))
	if q&4294967167 != 67 {
		goto d
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = s
c:
	c = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	d = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = 4664559333583880192
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = 0
	Fn10143(m, l0, 3, a+48)
	b = m.M
	m.G0 = a + 2208
	return
a:
	return
d:
	t = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+96, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7619(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682147121581785088
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 192952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2179104, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn7640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, f, d, e, p, g, q, r, s, t int32
	var h, i, j, u, k, c, v, w, x int64
	var y, z float64
	l = m.G0
	b = l - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 1)
	a = m.M
	e = f + d
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = y
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f + p
	z = *(*float64)(unsafe.Add(a, uint32(g)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = z
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	Fn10157(m, b+96, b+48, 486232, 4417512)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = Fn10113(m, r+4477, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(s)
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn7643(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var k, v, w, x, y, l, n int64
	var z, A float64
	o = m.G0
	b = o - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[92])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	A = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = A
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn10157(m, l0, b, 592328, 5471736)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(z)
	goto f
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	Fn9162(m, b+32, b+16, 149184, 5471664)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn7652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+2872))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2880)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn7663(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682148770849226752
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 193608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2179680, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn7754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l int32
	var c, n, o, d, p, q, r, e, s, t, u, v, w, x int64
	var g, y, z, f float64
	h = m.G0
	b = h - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	c = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c&4294967167 != 67 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto f
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2112
	return
b:
	return
d:
	d = 0
	g = float64(0)
	if c == d {
		e = d
		f = g
		goto c
	}
	if c != 7 {
		goto h
	}
	y = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(y) == 0 {
		e = d
		f = g
		goto c
	}
h:
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn10157(m, b+48, b+32, 392, 5511048)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	z = *(*float64)(unsafe.Add(a, uint32(b)+48))
	e = r
	f = z
c:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = f
	goto e
f:
	w = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto g
}
func Fn7762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+2424))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2432)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn7807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+2296))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2304)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn7816(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682150420116668416
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 193680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2179752, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn7858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+1832))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1840)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn7893(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, i, j, k, l, n, o int32
	var p, q, r, s, d, c, t, u, v int64
	var e float64
	f = m.G0
	a = f - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(g-(a+176)) < 131073 {
		goto b
	}
	Fn8678(m, a+176)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = q
	Fn10157(m, a+160, a+80, 721928, 5597160)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	Fn10157(m, a+144, a+64, 473728, 5597232)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[103]))
	if k != 0 {
		e = float64(87744)
		goto c
	}
	l = Fn9340(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = base.F64_convert_i32_u(l)
c:
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = e
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	v = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	Fn9128(m, l0, a+48, a+32, a+16, a)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 2224
		return
	}
a:
	return
}
func Fn7900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+2824))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2832)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn7918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var k, v, w, x, y, l, n int64
	var z, A float64
	o = m.G0
	b = o - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[106])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	A = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = A
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn10157(m, l0, b, 317016, 3743952)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(z)
	goto f
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	Fn9162(m, b+32, b+16, 430584, 3743880)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn7982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, o, p, q, f, d, c, r, s, t int32
	var g, h, i, j, k, e, u, l int64
	var v, w, x float64
	n = m.G0
	b = n - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = 3
	d = Fn10114(m, l1, f)
	a = m.M
	c = q + d
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = v
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < uint32(f) {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	w = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = w
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	x = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = x
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = Fn10113(m, r+4098, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(s)
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	Fn9881(m, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.G0 = b + 2128
		return
	}
b:
	return
}
func Fn8009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+2024))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2032)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn8017(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681908527558557696
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 185472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2171832, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn8077(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681821116384149504
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 186528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2173056, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn8123(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, c, j, k, e, l, n, o int32
	var p float64
	var f, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682158666453876736
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	if e != 0 {
		goto c
	}
	l = Fn10115(m, 195176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn9394(m, b+64, b+48, 2181048, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn8156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+2104))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2112)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn8214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+2488))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[115]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2496)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn8265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[117]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2928)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn8288(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, e, c, d, o, f, p, q, r, s int32
	var g, h, i, t, j, u, v, w, x, y int64
	var z, A float64
	k = m.G0
	b = k - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = z
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + o
	A = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = A
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	Fn10157(m, b+80, b+48, 143552, 4424208)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn10113(m, q+4554, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(r)
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn8304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+2072))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2080)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn8336(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, f, d, e, p, g, q, r, s, t int32
	var h, i, j, u, k, c, v, w, x int64
	var y, z float64
	l = m.G0
	b = l - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 1)
	a = m.M
	e = f + d
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = y
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f + p
	z = *(*float64)(unsafe.Add(a, uint32(g)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = z
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	Fn10157(m, b+96, b+48, 486232, 4418520)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = Fn10113(m, r+4481, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(s)
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn8350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+2264))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2272)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn8369(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, g, c, d, q, e, f, r, h, i, j, s, t int32
	var u, v float64
	var w, x, y, z, k, l, A, B int64
	n = m.G0
	b = n - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = q
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[122])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + r
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	v = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = v
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9878(m, l0, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2128
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(u)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 430656, 3737184)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn8383(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, c, e, o, p, f, q, r, g, s int32
	var t, u float64
	var h, v, d, i, w, x, y, z, A, j int64
	k = m.G0
	b = k - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(c+o)))
	f = c + p
	t = *(*float64)(unsafe.Add(a, uint32(f)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = t
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	Fn10157(m, b+128, b+64, 484608, 4433136)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	g = c + r
	u = *(*float64)(unsafe.Add(a, uint32(g)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = u
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn9876(m, b+80, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn8428(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var k, v, w, x, y, l, n int64
	var z, A float64
	o = m.G0
	b = o - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(p-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[123])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	A = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = A
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn10157(m, l0, b, 128032, 5472168)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(z)
	goto f
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	Fn9162(m, b+32, b+16, 149184, 5472096)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn8443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+2152))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2160)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn8541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+2360))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2368)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn8647(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	b := m.M
	var o, a, f, g, h, i, c int32
	var j, k, p, q, l, n, r, s, d, e, t, u int64
	o = m.G0
	a = o - 80
	m.G0 = a
	if l3 < 16384 {
		if -16383 < l3 {
			d = l1
			e = l2
			c = l3
		} else {
			Fn17967(m, a+64, l1, l2, 0, 32088147345014784)
			b = m.M
			l = *(*int64)(unsafe.Add(b, uint32(a)+72))
			n = *(*int64)(unsafe.Add(b, uint32(a)+64))
			if uint32(l3) <= 4294934644 {
				Fn17967(m, a+48, n, l, 0, 32088147345014784)
				b = m.M
				h = -48920
				if uint32(h) < uint32(l3) {
					i = l3
				} else {
					i = h
				}
				r = *(*int64)(unsafe.Add(b, uint32(a)+56))
				s = *(*int64)(unsafe.Add(b, uint32(a)+48))
				d = s
				e = r
				c = i + 32538
			} else {
				d = n
				e = l
				c = l3 + 16269
			}
		}
	} else {
		Fn17967(m, a+32, l1, l2, 0, 9222809086901354496)
		b = m.M
		j = *(*int64)(unsafe.Add(b, uint32(a)+40))
		k = *(*int64)(unsafe.Add(b, uint32(a)+32))
		if 32767 <= uint32(l3) {
			Fn17967(m, a+16, k, j, 0, 9222809086901354496)
			b = m.M
			f = 49149
			if uint32(l3) < uint32(f) {
				g = l3
			} else {
				g = f
			}
			p = *(*int64)(unsafe.Add(b, uint32(a)+24))
			q = *(*int64)(unsafe.Add(b, uint32(a)+16))
			d = q
			e = p
			c = g + -32766
		} else {
			d = k
			e = j
			c = l3 + -16383
		}
	}
	Fn17967(m, a, d, e, 0, base.I64_extend_i32_u(c+16383)<<48)
	b = m.M
	t = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = u
	m.G0 = a + 80
	return
}
func Fn8788(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var p, a, q, e, f, g, r, h, i, j int32
	var k, l, s, t, n, o, u, v int64
	var c, d float64
	p = m.G0
	a = p - 128
	m.G0 = a
	k = 4659149736375222272
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = l
	s = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = l
	Fn8774(m, a+112, a+48, a+32)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *(*float64)(unsafe.Add(b, uint32(a)+112))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto b
	}
	g = base.I32_trunc_sat_f64_s(c)
d:
	n = 4659114552003133440
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = o
	u = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = v
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn8774(m, a+80, a+16, a)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(b, uint32(a)+80))
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto c
	}
	j = base.I32_trunc_sat_f64_s(d)
e:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(j | g)
	m.G0 = a + 128
	return
a:
	return
b:
	if base.F64_lt(c, float64(0)) != 0 {
		goto f
	}
	e = 2147483647
g:
	if base.F64_ne(c, c) != 0 {
		goto h
	}
	f = e
i:
	g = f
	goto d
f:
	e = -2147483648
	goto g
h:
	f = 0
	goto i
c:
	if base.F64_lt(d, float64(0)) != 0 {
		goto j
	}
	h = 2147483647
k:
	if base.F64_ne(d, d) != 0 {
		goto l
	}
	i = h
m:
	j = i
	goto e
j:
	h = -2147483648
	goto k
l:
	i = 0
	goto m
}
func Fn9111(m *base.Module, l0 int32, l1 int32) {
	e := m.M
	var b, a, f, g, h, i, c, d float64
	b = *(*float64)(unsafe.Add(e, uint32(l1)))
	a = base.F64_add(base.F64_floor(base.F64_div(b, float64(3.1556952e+10))), float64(1970))
	f = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(a, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(a, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(a, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(a, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(f, b) == 0 {
		goto c
	}
	d = base.F64_add(a, float64(-1))
a:
	*(*int64)(unsafe.Add(e, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(e, uint32(l0))) = d
	return
c:
	g = float64(366)
	h = float64(400)
	if base.F64_eq(base.F64_sub(a, base.F64_mul(base.F64_floor(base.F64_div(a, h)), h)), float64(0)) != 0 {
		c = g
		goto b
	}
	i = float64(100)
	if base.F64_eq(base.F64_sub(a, base.F64_mul(base.F64_floor(base.F64_div(a, i)), i)), float64(0)) != 0 {
		goto d
	}
	if base.F64_eq(base.F64_add(a, base.F64_mul(base.F64_floor(base.F64_mul(a, float64(0.25))), float64(-4))), float64(0)) != 0 {
		c = g
		goto b
	}
d:
	c = float64(365)
b:
	if base.F64_le(base.F64_add(base.F64_mul(c, float64(8.64e+07)), f), b) == 0 {
		d = a
		goto a
	}
	d = base.F64_add(a, float64(1))
	goto a
}
func Fn9232(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, b, g, d, h, e, f, q, r, s, i, t, j int32
	var u, v, c, k, l, n, w, x, y, z int64
	var A float64
	o = 0
	p = m.G0
	b = p - 64
	m.G0 = b
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = g + base.I32_trunc_sat_f64_u(A)
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h < 1 {
		goto c
	}
	e = o
	f = g
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(q) <= uint32(e) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(r) <= uint32(e) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int64)(unsafe.Add(a, uint32(f+s)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
b:
	l = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	w = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9233(m, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	j = e + 1
	if h != j {
		e = j
		f = f + 8
		goto d
	}
c:
	m.G0 = b + 64
	return
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	goto b
e:
	if c&4398046511104 != 0 {
		i = b + 32
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
f:
	return
}
func Fn9246(m *base.Module, l0 int32) int32 {
	a := m.M
	var ak, q, al, am, an, b, ao, c, y, s, ap, z, d, aq, ar, A int32
	var B, as, at, r, au, C, D, E, F, av, aw, t, ax, G, H, ay int32
	var az, aA, aB, aC, e, f, I, J, u, aD, K, g, L, N, aE, aF int32
	var aG, O, P, Q, h, R, S, T, aH, aI, i, j, U, V, v, aJ int32
	var W, k, X, Y, aK, aL, aM, Z, aa, ab, l, ac int32
	var n, ad, ae, aN, aO, aP, o, w, af, ag, aQ, aR, p, x, ah, ai float64
	var aS float64
	var aT, aj, aU, aV int64
	_, _, _, _, _, _, _ = an, as, at, aE, aF, aK, aL
	ak = m.G0
	q = ak - 16
	m.G0 = q
	al = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if al&2 != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	S = am
i:
	T = 1
	aH = 0
	aI = m.G0
	i = aI - 16
	m.G0 = i
	j = *(*int32)(unsafe.Add(a, _consts[131]))
	U = j + T
	V = U * 24
	v = *(*int32)(unsafe.Add(a, _consts[132]))
	if v < V {
		goto j
	}
	aR = *(*float64)(unsafe.Add(a, _consts[133]))
	ai = aR
k:
	aL = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = U
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = j*24 + base.I32_trunc_sat_f64_u(ai)
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto l
	}
	ab = aa
m:
	l = aM + ab
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(T)
	m.G0 = i + 16
	aS = *(*float64)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(S+j*24+base.I32_trunc_sat_f64_u(aS))+4)) = l0
	ac = j
n:
	m.G0 = q + 16
	return ac
h:
	an = 0
	b = *(*int32)(unsafe.Add(a, _consts[129]))
	ao = m.G0
	c = ao - 16
	m.G0 = c
	y = (b + 1) << 3
	s = *(*int32)(unsafe.Add(a, _consts[130]))
	if y <= s {
		goto o
	}
	if s != 0 {
		goto p
	}
	n = float64(4096)
q:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto a
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto a
	}
	z = base.I32_trunc_sat_f64_s(n)
r:
	d = z
s:
	if d < y {
		d = d << 1
		goto s
	}
	Fn8829(m, c, d)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ad = *(*float64)(unsafe.Add(a, uint32(c)))
	ae = *(*float64)(unsafe.Add(a, _consts[134]))
	if base.F64_eq(ae, float64(0)) != 0 {
		goto b
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[129]))
	A = ar << 3
	if A == aq {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, B+base.I32_trunc_sat_f64_u(ad), B+base.I32_trunc_sat_f64_u(ae), A)
b:
	*(*int64)(unsafe.Add(a, _consts[135])) = aT
	as = 0
	*(*float64)(unsafe.Add(a, _consts[134])) = ad
	*(*int32)(unsafe.Add(a, _consts[130])) = d
o:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(q))) = aj
	m.G0 = c + 16
	at = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*int32)(unsafe.Add(a, _consts[129]))
	aN = *(*float64)(unsafe.Add(a, _consts[134]))
	C = au<<3 + base.I32_trunc_sat_f64_u(aN)
	D = 2147483647
	if uint32(C) < uint32(D) {
		goto t
	}
	E = D
u:
	F = r + E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(F))) = l0
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[129]))
	t = 1
	*(*int32)(unsafe.Add(a, _consts[129])) = aw + t
	ax = *(*int32)(unsafe.Add(a, _consts[128]))
	G = Fn9247(m, b, t, base.B2i32(ax&144 == av))
	a = m.M
	if t < G {
		goto c
	}
	aO = *(*float64)(unsafe.Add(a, _consts[134]))
	H = r + base.I32_trunc_sat_f64_u(aO) + b<<3
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if ay != l0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if az == l0 {
		goto v
	}
c:
	aA = 2
	aB = 0
	aC = m.G0
	e = aC - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, _consts[131]))
	I = f + 1
	J = I * 24
	u = *(*int32)(unsafe.Add(a, _consts[132]))
	if u < J {
		goto w
	}
	aP = *(*float64)(unsafe.Add(a, _consts[133]))
	ag = aP
x:
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = I
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	O = f*24 + base.I32_trunc_sat_f64_u(ag)
	P = 2147483647
	if uint32(O) < uint32(P) {
		goto y
	}
	Q = P
z:
	h = aG + Q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aA)
	m.G0 = e + 16
	aQ = *(*float64)(unsafe.Add(a, _consts[133]))
	R = r + f*24 + base.I32_trunc_sat_f64_u(aQ)
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = b
	ac = f
	goto n
a:
	ap = Fn10005(m, n)
	a = m.M
	z = ap
	goto r
p:
	n = base.F64_convert_i32_s(s)
	goto q
t:
	E = C
	goto u
v:
	*(*int32)(unsafe.Add(a, _consts[129])) = b
	S = r
	goto i
w:
	if u != 0 {
		goto A
	}
	o = float64(8192)
B:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto d
	}
	K = base.I32_trunc_sat_f64_s(o)
C:
	g = K
D:
	if g < J {
		g = g << 1
		goto D
	}
	Fn8829(m, e, g)
	a = m.M
	aU = *(*int64)(unsafe.Add(a, uint32(e)+8))
	w = *(*float64)(unsafe.Add(a, uint32(e)))
	af = *(*float64)(unsafe.Add(a, _consts[133]))
	if base.F64_eq(af, float64(0)) != 0 {
		goto e
	}
	L = f * 24
	if L == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, N+base.I32_trunc_sat_f64_u(w), N+base.I32_trunc_sat_f64_u(af), L)
e:
	*(*int64)(unsafe.Add(a, _consts[136])) = aU
	aE = 0
	*(*float64)(unsafe.Add(a, _consts[133])) = w
	*(*int32)(unsafe.Add(a, _consts[132])) = g
	ag = w
	goto x
d:
	aD = Fn10005(m, o)
	a = m.M
	K = aD
	goto C
A:
	o = base.F64_convert_i32_s(u)
	goto B
y:
	Q = O
	goto z
j:
	if v != 0 {
		goto E
	}
	p = float64(8192)
F:
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto f
	}
	W = base.I32_trunc_sat_f64_s(p)
G:
	k = W
H:
	if k < V {
		k = k << 1
		goto H
	}
	Fn8829(m, i, k)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(i)+8))
	x = *(*float64)(unsafe.Add(a, uint32(i)))
	ah = *(*float64)(unsafe.Add(a, _consts[133]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto g
	}
	X = j * 24
	if X == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, Y+base.I32_trunc_sat_f64_u(x), Y+base.I32_trunc_sat_f64_u(ah), X)
g:
	*(*int64)(unsafe.Add(a, _consts[136])) = aV
	aK = 0
	*(*float64)(unsafe.Add(a, _consts[133])) = x
	*(*int32)(unsafe.Add(a, _consts[132])) = k
	ai = x
	goto k
f:
	aJ = Fn10005(m, p)
	a = m.M
	W = aJ
	goto G
E:
	p = base.F64_convert_i32_s(v)
	goto F
l:
	ab = Z
	goto m
}
func Fn9288(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, k int32
	var c, l, n, d, e, o, p, f, q, r int64
	var s float64
	g = m.G0
	a = g - 144
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if h != 5 {
		goto c
	}
	l = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = n
	Fn9238(m, a+128, a+64)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+136))
	if j != 0 {
		goto b
	}
	s = *(*float64)(unsafe.Add(b, uint32(a)+128))
	if base.I32_trunc_sat_f64_u(s) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4662219572839972864
d:
	m.G0 = a + 144
	return
c:
	Fn10017(m, 42, 4864)
	b = m.M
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
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	e = 4662237165026017280
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	o = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	Fn9234(m, a+112, a+48, a+32)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	f = 4662254757212061696
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	q = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = r
	Fn9234(m, l0, a+16, a)
	b = m.M
	goto d
}
func Fn9425(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, h, i, z, j, k, A, B, l, d, e, c, n, C, D int32
	var o, E, p, F, q, r, s, G, H, I, t, u, f, v, w, J int32
	var g, K, L, N, O, P int32
	var Q, R, S, T, U, x int64
	_, _, _, _, _ = z, B, C, L, O
	y = m.G0
	b = y - 32
	m.G0 = b
	h = -1
	i = 0
f:
	if h == 1 {
		s = i
		goto a
	}
	z = 0
	j = *(*int32)(unsafe.Add(a, _consts[137]))
	k = j + 1
	*(*int32)(unsafe.Add(a, _consts[137])) = k
	A = *(*int32)(unsafe.Add(a, _consts[138]))
	if j < A {
		p = k
		goto b
	}
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[137]))
	d = *(*int32)(unsafe.Add(a, _consts[138]))
	if l <= d {
		n = d
		goto g
	}
	e = d
h:
	if e != 0 {
		goto i
	}
	c = 8
j:
	if c < l {
		e = c
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = c
	n = c
g:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[139]))
	o = Fn8674(m, D, n*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[139])) = o
	if o != 0 {
		goto k
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	return
d:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = P + -1
	goto c
l:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = N + -1
	goto c
m:
	I = int32(m.ExcTag)
	U = int64(m.ExcVals[0])
	m.ExcPending = 0
	if I == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
a:
	if s != 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G != 4 {
		goto p
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto d
b:
	F = *(*int32)(unsafe.Add(a, _consts[139]))
	q = F + p*164 + -164
	r = b + 28
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	s = 0
	goto a
k:
	E = *(*int32)(unsafe.Add(a, _consts[137]))
	p = E
	goto b
i:
	c = e << 1
	goto j
q:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9066(m, l0, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto m
	}
	goto d
n:
	t = int32(U)
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	v = b + 28
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w == 0 {
		goto e
	}
	if v == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J == v {
		goto r
	}
	g = 0
s:
	if g != 0 {
		goto t
	}
	Fn66(m, f, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h = g
	i = u
	goto f
e:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	g = w
	goto s
}
func Fn9479(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c float64
	var k, l, n, o, E, f, F, G, p int64
	var H, I, J, q, r, K, s, t, L, N, O, P, Q, R, g, S int32
	var T, U, h, V, W, u, X, Y, Z, aa, b, v, ab, ac, ad, d int32
	var e, w, x, ae, y, i, j, af, z, ag, ah, A, B, C, D, ai int32
	var aj int32
	_, _, _ = aa, ab, ai
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l = k + -1
	if 3 < uint64(l) {
		goto b
	}
	switch base.I32_wrap_i64(l) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto e
	}
	n = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(n) {
		goto f
	}
	o = n
g:
	f = o
c:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(I+l1)+16)) = f
	if l1 == H {
		goto a
	}
	J = 0
	q = *(*int32)(unsafe.Add(a, _consts[140]))
	if q == J {
		goto a
	}
	r = int32(uint32(l1) >> 4)
	if uint32(l1) < uint32(q) {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, _consts[141]))
	s = int32(uint32(l1) >> 5)
	t = K + s&134217472 + s&224
	F = *(*int64)(unsafe.Add(a, uint32(t)))
	G = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if F&(int64(1)<<(uint(base.I64_extend_i32_u(r))%64))&(G^-1) == 0 {
		goto i
	}
h:
	L = *(*int32)(unsafe.Add(a, _consts[142]))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(l1)>>9)))) = uint8(N)
i:
	O = *(*int32)(unsafe.Add(a, _consts[143]))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+r))))
	switch P + -246 {
	case 0, 2:
		goto a
	default:
	}
	Q = 248
	R = *(*int32)(unsafe.Add(a, _consts[144]))
	g = int32(uint32(l1) >> 13)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+g))))
	switch S + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
a:
	if l1 == 0 {
		goto l
	}
	aa = 0
	b = *(*int32)(unsafe.Add(a, _consts[145]))
	v = *(*int32)(unsafe.Add(a, _consts[146]))
	if b == v {
		goto m
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[147]))
	ad = *(*int32)(unsafe.Add(a, _consts[148]))
	A = b
	B = v
	C = ac
	D = ad
n:
	*(*int32)(unsafe.Add(a, uint32(D+(B+-1)&(A+C)<<2))) = l1
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = aj + 1
l:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	return
b:
	f = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto c
e:
	if base.F64_ge(c, float64(0)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
o:
	E = Fn9997(m, c)
	a = m.M
	f = E
	goto c
f:
	o = 9221120237041090560
	goto g
d:
	Z = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(l1)>>4)))) = uint8(Q)
	goto a
k:
	if l1&8191 != 0 {
		goto a
	}
	goto d
j:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[149]))
	h = U + g*12
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if V&8 == T {
		u = g
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	u = W
p:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	Y = base.I32_rem_u_s(l1-u<<13, X)
	if Y == 0 {
		goto d
	}
	goto a
q:
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if b != 0 {
		goto r
	}
	d = 64
s:
	e = Fn8671(m, d<<2)
	a = m.M
	if e == 0 {
		goto q
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[148]))
	if b == w {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, _consts[147]))
	y = b
	i = ae
	j = e
u:
	af = *(*int32)(unsafe.Add(a, uint32(x+i&(b+-1)<<2)))
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	z = y + -1
	if z != 0 {
		y = z
		i = i + 1
		j = j + 4
		goto u
	}
t:
	Fn8673(m, x)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = d
	*(*int32)(unsafe.Add(a, _consts[148])) = e
	*(*int32)(unsafe.Add(a, _consts[147])) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[145]))
	A = ah
	B = d
	C = w
	D = e
	goto n
r:
	d = b << 1
	goto s
}
func Fn9575(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, d, o, p, e, f, g, q int32
	var r, c float64
	var h, i, s, t, u, v, j int64
	k = m.G0
	b = k - 80
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 9 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = n + base.I32_trunc_sat_f64_u(r)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 1 {
		goto a
	}
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto a
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto a
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto a
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_lt(base.F64_div(float64(1), c), float64(0)) != 0 {
		goto a
	}
c:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto b
	}
	g = base.I32_trunc_sat_f64_s(c)
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 80
	return
a:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9292(m, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	goto e
b:
	if base.F64_lt(c, float64(0)) != 0 {
		goto g
	}
	e = 2147483647
h:
	if base.F64_ne(c, c) != 0 {
		goto i
	}
	f = e
j:
	g = f
	goto d
g:
	e = -2147483648
	goto h
i:
	f = 0
	goto j
f:
	return
}
func Fn9624(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, d, b, r, i, f, s, g, h, t, j, k, e, l, n, o int32
	var p, u, v, w int32
	var x, c float64
	var y, z int64
	q = m.G0
	d = q - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b+-92) <= 4294967283 {
		goto f
	}
	r = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = i + base.I32_trunc_sat_f64_u(x)
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = *(*int32)(unsafe.Add(a, uint32(i+(s-g)+-4)))
	if h < r {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < t {
		goto b
	}
	if 83 <= uint32(b) {
		goto g
	}
	e = 1
c:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if -1 < l {
		goto h
	}
	if h < g {
		goto a
	}
	c = base.F64_floor(base.F64_div(base.F64_convert_i32_s(h-g), base.F64_convert_i32_u(e)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	p = base.I32_trunc_sat_f64_s(c)
i:
	if -1 < p {
		goto b
	}
a:
	Fn10017(m, 42, 52488)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 52456)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = z
	Fn9516(m, l0, d, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	m.G0 = d + 16
	return
g:
	if !(85 <= uint32(b)) {
		e = 2
		goto c
	}
	if !(87 <= uint32(b)) {
		e = 4
		goto c
	}
	if b == 90 {
		goto j
	}
	j = 8
k:
	if b == 89 {
		goto l
	}
	k = j
m:
	e = k
	goto c
j:
	j = 4
	goto k
l:
	k = 2
	goto m
h:
	if h < l*e+g {
		goto a
	}
	goto b
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto n
	}
	n = 2147483647
o:
	if base.F64_ne(c, c) != 0 {
		goto p
	}
	o = n
q:
	p = o
	goto i
n:
	n = -2147483648
	goto o
p:
	o = 0
	goto q
d:
	return
}
func Fn9625(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, d, b, r, i, f, s, g, h, t, j, k, e, l, n, o int32
	var p, u, v, w int32
	var x, c float64
	var y, z int64
	q = m.G0
	d = q - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b+-92) <= 4294967283 {
		goto f
	}
	r = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = i + base.I32_trunc_sat_f64_u(x)
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = *(*int32)(unsafe.Add(a, uint32(i+(s-g)+-4)))
	if h < r {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < t {
		goto b
	}
	if 83 <= uint32(b) {
		goto g
	}
	e = 1
c:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if -1 < l {
		goto h
	}
	if h < g {
		goto a
	}
	c = base.F64_floor(base.F64_div(base.F64_convert_i32_s(h-g), base.F64_convert_i32_u(e)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	p = base.I32_trunc_sat_f64_s(c)
i:
	if -1 < p {
		goto b
	}
a:
	Fn10017(m, 42, 52488)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 52456)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = z
	Fn9516(m, l0, d, 3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	m.G0 = d + 16
	return
g:
	if !(85 <= uint32(b)) {
		e = 2
		goto c
	}
	if !(87 <= uint32(b)) {
		e = 4
		goto c
	}
	if b == 90 {
		goto j
	}
	j = 8
k:
	if b == 89 {
		goto l
	}
	k = j
m:
	e = k
	goto c
j:
	j = 4
	goto k
l:
	k = 2
	goto m
h:
	if h < l*e+g {
		goto a
	}
	goto b
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto n
	}
	n = 2147483647
o:
	if base.F64_ne(c, c) != 0 {
		goto p
	}
	o = n
q:
	p = o
	goto i
n:
	n = -2147483648
	goto o
p:
	o = 0
	goto q
d:
	return
}
func Fn9628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, d, b, r, i, f, s, g, h, t, j, k, e, l, n, o int32
	var p, u, v, w int32
	var x, c float64
	var y, z int64
	q = m.G0
	d = q - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b+-92) <= 4294967283 {
		goto f
	}
	r = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = i + base.I32_trunc_sat_f64_u(x)
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = *(*int32)(unsafe.Add(a, uint32(i+(s-g)+-4)))
	if h < r {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < t {
		goto b
	}
	if 83 <= uint32(b) {
		goto g
	}
	e = 1
c:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if -1 < l {
		goto h
	}
	if h < g {
		goto a
	}
	c = base.F64_floor(base.F64_div(base.F64_convert_i32_s(h-g), base.F64_convert_i32_u(e)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	p = base.I32_trunc_sat_f64_s(c)
i:
	if -1 < p {
		goto b
	}
a:
	Fn10017(m, 42, 52488)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 52456)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = z
	Fn9516(m, l0, d, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	m.G0 = d + 16
	return
g:
	if !(85 <= uint32(b)) {
		e = 2
		goto c
	}
	if !(87 <= uint32(b)) {
		e = 4
		goto c
	}
	if b == 90 {
		goto j
	}
	j = 8
k:
	if b == 89 {
		goto l
	}
	k = j
m:
	e = k
	goto c
j:
	j = 4
	goto k
l:
	k = 2
	goto m
h:
	if h < l*e+g {
		goto a
	}
	goto b
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto n
	}
	n = 2147483647
o:
	if base.F64_ne(c, c) != 0 {
		goto p
	}
	o = n
q:
	p = o
	goto i
n:
	n = -2147483648
	goto o
p:
	o = 0
	goto q
d:
	return
}
func Fn9630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, d, b, r, i, f, s, g, h, t, j, k, e, l, n, o int32
	var p, u, v, w int32
	var x, c float64
	var y, z int64
	q = m.G0
	d = q - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b+-92) <= 4294967283 {
		goto f
	}
	r = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = i + base.I32_trunc_sat_f64_u(x)
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = *(*int32)(unsafe.Add(a, uint32(i+(s-g)+-4)))
	if h < r {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < t {
		goto b
	}
	if 83 <= uint32(b) {
		goto g
	}
	e = 1
c:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if -1 < l {
		goto h
	}
	if h < g {
		goto a
	}
	c = base.F64_floor(base.F64_div(base.F64_convert_i32_s(h-g), base.F64_convert_i32_u(e)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	p = base.I32_trunc_sat_f64_s(c)
i:
	if -1 < p {
		goto b
	}
a:
	Fn10017(m, 42, 52488)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 52456)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = z
	Fn9516(m, l0, d, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	m.G0 = d + 16
	return
g:
	if !(85 <= uint32(b)) {
		e = 2
		goto c
	}
	if !(87 <= uint32(b)) {
		e = 4
		goto c
	}
	if b == 90 {
		goto j
	}
	j = 8
k:
	if b == 89 {
		goto l
	}
	k = j
m:
	e = k
	goto c
j:
	j = 4
	goto k
l:
	k = 2
	goto m
h:
	if h < l*e+g {
		goto a
	}
	goto b
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto n
	}
	n = 2147483647
o:
	if base.F64_ne(c, c) != 0 {
		goto p
	}
	o = n
q:
	p = o
	goto i
n:
	n = -2147483648
	goto o
p:
	o = 0
	goto q
d:
	return
}
func Fn9664(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l int32
	var c, n, o, p, q, r, s, d, t, u, v, w int64
	var e, f float64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+112)) < 131073 {
		goto c
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	n = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn9881(m, b+96, b+64, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	Fn9878(m, l0, b+32, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(d+-1) {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) != 1 {
		goto a
	}
d:
	m.G0 = b + 2160
	return
b:
	return
a:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto d
e:
	if d == 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	l = Fn10003(m, b)
	a = m.M
	if l != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn9734(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, d, e, o, p, q int32
	var r, s float64
	var f, c, g, t, u, h int64
	i = m.G0
	b = i - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l, 2)
	a = m.M
	e = n + d
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = r
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	t = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+80))
	h = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = s
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, _consts[154]))
	q = Fn10113(m, p+18, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	m.G0 = b + 2144
	return
b:
	return
}
func Fn9859(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, u, v, w, d, x, y, z, A, e, h, b, f, B, C, i int32
	var D, E, F, j, k, G, c, l, n, H, I, o, J, K, L, p int32
	var q, N, r int32
	var O, s, P, t int64
	_, _, _, _ = E, K, O, P
	if l0 != 0 {
		goto c
	}
	g = 0
	u = *(*int32)(unsafe.Add(a, _consts[155]))
	if u == g {
		d = g
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[155]))
	w = Fn9859(m, v)
	a = m.M
	d = w
d:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[156]))
	if y == x {
		e = d
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[156]))
	A = Fn9859(m, z)
	a = m.M
	e = A | d
e:
	h = *(*int32)(unsafe.Add(a, _consts[157]))
	if h == 0 {
		n = e
		goto f
	}
	b = h
	f = e
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B == C {
		c = f
		goto a
	}
	i = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, b, i, i)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F != 0 {
		goto h
	}
	c = -1
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if l != 0 {
		b = l
		f = c
		goto g
	}
	n = c
f:
	return n
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if H == I {
		goto b
	}
	o = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, o)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L != 0 {
		goto b
	}
	return -1
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == k {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = m.T0[G].(func(*base.Module, int32, int64, int32) int64)(m, b, base.I64_extend_i32_s(j-k), 1)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = s
	c = f
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == q {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = m.T0[N].(func(*base.Module, int32, int64, int32) int64)(m, l0, base.I64_extend_i32_s(p-q), 1)
	a = m.M
j:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = t
	return r
}
func Fn9881(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, e, f, k, l, n, d, o, p int32
	var q, r, s, t, c, u, v int64
	var w float64
	_ = p
	g = m.G0
	b = g - 176
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 6 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn9882(m, l0, b+96, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
c:
	m.G0 = b + 176
	return
d:
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(d))) = 33554836
	o = *(*int32)(unsafe.Add(a, _consts[158]))
	p = Fn9991(m, o, 33554854, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(w)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 10033 <= uint32(f) {
		goto d
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[159])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e), b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn10011(m *base.Module, l0 float64, l1 int32) float64 {
	a := m.M
	var y, z, b, A, B, C, c, D, E, o, k, p, q, g, F, G int32
	var H, e, I, J, K, L, N, d, O, P, r, l, s, t, h, Q int32
	var R int32
	var S, T, U, u, i, v, f, w, x, n, j float64
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	_ = B
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	S = *(*float64)(unsafe.Add(a, _consts[160]))
	if base.F64_ge(l0, S) == y {
		goto b
	}
	A = 0
	T = *(*float64)(unsafe.Add(a, _consts[161]))
	if base.F64_lt(l0, T) == A {
		goto b
	}
	if l1 == 0 {
		goto e
	}
	B = 0
	V = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = V
	W = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = W
	X = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(l1))) = Y
e:
	U = *(*float64)(unsafe.Add(a, _consts[166]))
	j = U
a:
	m.G0 = b + 32
	return j
b:
	u = float64(3.6e+06)
	i = base.F64_mul(base.F64_floor(base.F64_div(l0, u)), u)
	C = m.G0
	c = C - 64
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(i, float64(1000))))
	D = Fn10009(m)
	a = m.M
	if D == 0 {
		goto f
	}
	E = Fn9986(m, c+56, c+8)
	a = m.M
	if E != 0 {
		goto g
	}
f:
	v = float64(0)
	if b == 0 {
		f = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4412501
	f = v
c:
	m.G0 = c + 64
	H = m.G0
	e = H - 64
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(i, float64(3.599e+06)), float64(1000))))
	I = Fn10009(m)
	a = m.M
	if I == 0 {
		goto h
	}
	J = Fn9986(m, e+56, e+8)
	a = m.M
	if J != 0 {
		goto i
	}
h:
	w = float64(0)
j:
	m.G0 = e + 64
	if base.F64_ne(f, w) != 0 {
		goto k
	}
	L = 0
	*(*float64)(unsafe.Add(a, _consts[160])) = i
	*(*float64)(unsafe.Add(a, _consts[166])) = f
	Z = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, _consts[165])) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, _consts[164])) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[163])) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[162])) = ac
	*(*float64)(unsafe.Add(a, _consts[161])) = base.F64_add(i, float64(3.6e+06))
	if l1 == L {
		j = f
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ag
	j = f
	goto a
k:
	N = m.G0
	d = N - 64
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(l0, float64(1000))))
	O = Fn10009(m)
	a = m.M
	if O == 0 {
		goto l
	}
	P = Fn9986(m, d+56, d+8)
	a = m.M
	if P != 0 {
		goto m
	}
l:
	x = float64(0)
	if l1 == 0 {
		n = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 4412501
	n = x
d:
	m.G0 = d + 64
	j = n
	goto a
g:
	if b == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if o != 0 {
		goto o
	}
	k = 33555185
p:
	p = Fn17950(m, k)
	a = m.M
	q = 31
	if uint32(p) < uint32(q) {
		goto q
	}
	g = q
r:
	if g == 0 {
		goto s
	}
	base.MemoryCopy(m, b, k, g)
s:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(F)
n:
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f = base.F64_mul(base.F64_convert_i32_s(G), float64(1000))
	goto c
o:
	k = o
	goto p
q:
	g = p
	goto r
i:
	K = *(*int32)(unsafe.Add(a, uint32(e)+44))
	w = base.F64_mul(base.F64_convert_i32_s(K), float64(1000))
	goto j
m:
	if l1 == 0 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if r != 0 {
		goto u
	}
	l = 33555185
v:
	s = Fn17950(m, l)
	a = m.M
	t = 31
	if uint32(s) < uint32(t) {
		goto w
	}
	h = t
x:
	if h == 0 {
		goto y
	}
	base.MemoryCopy(m, l1, l, h)
y:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+h))) = uint8(Q)
t:
	R = *(*int32)(unsafe.Add(a, uint32(d)+44))
	n = base.F64_mul(base.F64_convert_i32_s(R), float64(1000))
	goto d
u:
	l = r
	goto v
w:
	h = s
	goto x
}
func Fn10012(m *base.Module, l0 float64, l1 int32) float64 {
	a := m.M
	var t, B, d, C, D, E, F, G, e, H, I, J, K, f, L, N int32
	var O, P, Q, g, R, S, T, U, h, V, W, X, Y, i, Z, aa int32
	var ab, ac, j, ad, ae, af int32
	var ag, ah, ai, u, k, n, aj, ak, o, al, am, an, v, p, l, w float64
	var x, b, c, q, r, y, z, A, s float64
	var ao, ap, aq, ar int64
	_, _ = D, P
	if 9218868437227405311 < base.I64_reinterpret_f64(l0)&9223372036854775807 {
		s = float64(0)
		goto a
	}
	if l1 == 0 {
		goto f
	}
	t = 0
	B = m.G0
	d = B - 32
	m.G0 = d
	ag = *(*float64)(unsafe.Add(a, _consts[160]))
	if base.F64_ge(l0, ag) == t {
		goto b
	}
	C = 0
	ah = *(*float64)(unsafe.Add(a, _consts[161]))
	if base.F64_lt(l0, ah) == C {
		goto b
	}
	ai = *(*float64)(unsafe.Add(a, _consts[166]))
	o = ai
c:
	m.G0 = d + 32
	return o
a:
	return s
f:
	E = 0
	al = *(*float64)(unsafe.Add(a, _consts[167]))
	if base.F64_ge(l0, al) == E {
		goto d
	}
	F = 0
	am = *(*float64)(unsafe.Add(a, _consts[168]))
	if base.F64_lt(l0, am) == F {
		goto d
	}
	an = *(*float64)(unsafe.Add(a, _consts[169]))
	return an
b:
	u = float64(3.6e+06)
	k = base.F64_mul(base.F64_floor(base.F64_div(l0, u)), u)
	n = Fn10010(m, k, d)
	a = m.M
	aj = Fn10010(m, base.F64_add(k, float64(3.599e+06)), 0)
	a = m.M
	if base.F64_ne(n, aj) == 0 {
		D = 0
		*(*float64)(unsafe.Add(a, _consts[160])) = k
		*(*float64)(unsafe.Add(a, _consts[166])) = n
		ao = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, _consts[165])) = ao
		ap = *(*int64)(unsafe.Add(a, uint32(d)+8))
		*(*int64)(unsafe.Add(a, _consts[164])) = ap
		aq = *(*int64)(unsafe.Add(a, uint32(d)+16))
		*(*int64)(unsafe.Add(a, _consts[163])) = aq
		ar = *(*int64)(unsafe.Add(a, uint32(d)+24))
		*(*int64)(unsafe.Add(a, _consts[162])) = ar
		*(*float64)(unsafe.Add(a, _consts[161])) = base.F64_add(k, float64(3.6e+06))
		o = n
		goto c
	}
	ak = Fn10010(m, l0, t)
	a = m.M
	o = ak
	goto c
d:
	v = float64(3.6e+06)
	p = base.F64_mul(base.F64_floor(base.F64_div(l0, v)), v)
	G = m.G0
	e = G - 64
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(p, float64(-5.76e+07)), float64(1000))))
	H = Fn10009(m)
	a = m.M
	if H == 0 {
		goto g
	}
	I = Fn9986(m, e+56, e+8)
	a = m.M
	if I != 0 {
		goto h
	}
g:
	l = float64(0)
i:
	m.G0 = e + 64
	w = base.F64_add(p, float64(3.6e+06))
	K = m.G0
	f = K - 64
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(w, float64(5.76e+07)), float64(1000))))
	L = Fn10009(m)
	a = m.M
	if L == 0 {
		goto j
	}
	N = Fn9986(m, f+56, f+8)
	a = m.M
	if N != 0 {
		goto k
	}
j:
	x = float64(0)
l:
	m.G0 = f + 64
	if base.F64_ne(l, x) == 0 {
		P = 0
		*(*float64)(unsafe.Add(a, _consts[168])) = w
		*(*float64)(unsafe.Add(a, _consts[167])) = p
		*(*float64)(unsafe.Add(a, _consts[169])) = l
		return l
	}
	Q = m.G0
	g = Q - 64
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(l0, float64(-5.76e+07)), float64(1000))))
	R = Fn10009(m)
	a = m.M
	if R == 0 {
		goto m
	}
	S = Fn9986(m, g+56, g+8)
	a = m.M
	if S != 0 {
		goto n
	}
m:
	b = float64(0)
o:
	m.G0 = g + 64
	U = m.G0
	h = U - 64
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(l0, float64(5.76e+07)), float64(1000))))
	V = Fn10009(m)
	a = m.M
	if V == 0 {
		goto p
	}
	W = Fn9986(m, h+56, h+8)
	a = m.M
	if W != 0 {
		goto q
	}
p:
	c = float64(0)
r:
	m.G0 = h + 64
	if base.F64_eq(b, c) != 0 {
		s = b
		goto a
	}
	Y = m.G0
	i = Y - 64
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_sub(l0, b), float64(1000))))
	Z = Fn10009(m)
	a = m.M
	if Z == 0 {
		goto s
	}
	aa = Fn9986(m, i+56, i+8)
	a = m.M
	if aa != 0 {
		goto t
	}
s:
	q = float64(0)
u:
	m.G0 = i + 64
	ac = m.G0
	j = ac - 64
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_sub(l0, c), float64(1000))))
	ad = Fn10009(m)
	a = m.M
	if ad == 0 {
		goto v
	}
	ae = Fn9986(m, j+56, j+8)
	a = m.M
	if ae != 0 {
		goto w
	}
v:
	r = float64(0)
x:
	m.G0 = j + 64
	if base.F64_ne(q, b) != 0 {
		goto e
	}
	if base.F64_ne(r, c) != 0 {
		goto e
	}
	if base.F64_gt(b, c) != 0 {
		goto y
	}
	y = c
z:
	return y
h:
	J = *(*int32)(unsafe.Add(a, uint32(e)+44))
	l = base.F64_mul(base.F64_convert_i32_s(J), float64(1000))
	goto i
k:
	O = *(*int32)(unsafe.Add(a, uint32(f)+44))
	x = base.F64_mul(base.F64_convert_i32_s(O), float64(1000))
	goto l
n:
	T = *(*int32)(unsafe.Add(a, uint32(g)+44))
	b = base.F64_mul(base.F64_convert_i32_s(T), float64(1000))
	goto o
q:
	X = *(*int32)(unsafe.Add(a, uint32(h)+44))
	c = base.F64_mul(base.F64_convert_i32_s(X), float64(1000))
	goto r
t:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+44))
	q = base.F64_mul(base.F64_convert_i32_s(ab), float64(1000))
	goto u
w:
	af = *(*int32)(unsafe.Add(a, uint32(j)+44))
	r = base.F64_mul(base.F64_convert_i32_s(af), float64(1000))
	goto x
e:
	if base.F64_eq(q, b) != 0 {
		goto A
	}
	z = c
B:
	if base.F64_eq(r, c) != 0 {
		goto C
	}
	A = b
D:
	s = A
	goto a
y:
	y = b
	goto z
A:
	z = b
	goto B
C:
	A = z
	goto D
}
func Fn10042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, R, b, h, c, l, n, o, S, p, e, q, r, s, g, t int32
	var T, U, u, f, V, v, w, x, y, z, A, B, C, W, X, Y int32
	var i, j, Z, aa, D, k, ab, d, E, ac, ad, F, ae, af, G, ag int32
	var ah, H, I, ai, aj int32
	var J, ak, K, L, al, N, O, P, am, an int64
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[149]))
	b = R + l0*12
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[170]))))
	l = c << 3
	n = 1
	if uint32(n) < uint32(l) {
		goto f
	}
	o = n
g:
	S = *(*int32)(unsafe.Add(a, _consts[141]))
	J = int64(*(*uint16)(unsafe.Add(a, uint32(b))))
	p = Q
	e = S + l0<<8
	q = o
h:
	ak = *(*int64)(unsafe.Add(a, uint32(e)))
	r = e + 16
	K = *(*int64)(unsafe.Add(a, uint32(r)))
	s = e + 8
	L = *(*int64)(unsafe.Add(a, uint32(s)))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_popcnt(K&L)*J + al
	N = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = N
	if l1 != 0 {
		goto i
	}
	O = N
j:
	P = ak & (L | O)
	*(*int64)(unsafe.Add(a, uint32(e))) = P
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	g = p + base.I32_wrap_i64(base.I64_popcnt(P))
	t = q + -1
	if t != 0 {
		p = g
		e = e + 32
		q = t
		goto h
	}
	if g != 0 {
		goto k
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if T&4 == 0 {
		goto b
	}
	U = 0
	u = *(*int32)(unsafe.Add(a, _consts[149]))
	f = u + l0*12
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	v = V << 2
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[171])))
	if w == U {
		goto c
	}
	x = w + -1
	if x != l0 {
		goto l
	}
	C = v + 35199568
m:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = W
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	Y = X & 251
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(Y)
b:
	i = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(i)
	if c == i {
		goto a
	}
	j = 0
n:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*uint8)(unsafe.Add(a, uint32(aa+l0+j))) = uint8(Z)
	D = j + 1
	if c != D {
		j = D
		goto n
	}
	if 15 <= uint32(c+-2) {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[172]))))
	if 7 < uint32(k) {
		goto d
	}
	ab = k + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[172]))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(c<<5+k<<2)+uint32(_consts[173]))) = l0
o:
	return
f:
	o = l
	goto g
i:
	O = K ^ -1
	goto j
k:
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ag)
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = an + base.I64_extend_i32_u(g)*J
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[174]))))
	if uint32(ah) <= uint32(g) {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if H&4 != 0 {
		goto e
	}
	I = h << 2
	ai = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = H | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[171]))) = l0 + 1
e:
	return
c:
	goto b
l:
	y = x
p:
	z = u + y*12
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		goto c
	}
	B = A + -1
	if B != l0 {
		y = B
		goto p
	}
	C = z + 8
	goto m
a:
	goto o
d:
	d = l0
	E = c
q:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*uint8)(unsafe.Add(a, uint32(ad+d))) = uint8(ac)
	F = int32(uint32(d)>>3) & 536870904
	am = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[175]))) = am | int64(1)<<(uint(base.I64_extend_i32_u(d))%64)
	ae = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, _consts[176])) = ae + 1
	af = *(*int32)(unsafe.Add(a, _consts[177]))
	if uint32(af) <= uint32(d) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[177])) = d
r:
	G = E + -1
	if G != 0 {
		d = d + 1
		E = G
		goto q
	}
	goto a
	goto a
}
func Fn10080(m *base.Module, l0 int32) {
	a := m.M
	var O, P, h, Q, b, R, S, T, U, n, V, W, X, o, Y, Z int32
	var y, aa, ab, ac, ad, ae, c, af, ag, ah, p, ai, aj, ak, q, al int32
	var am, z, an, ao, ap, aq, A, B, ar, r, C, D, s, i, as, t int32
	var j, at, d, E, au, av, aw, k, F, u, G, ax, e, H, I, ay int32
	var J, l, az, v, w, aA, K, x int32
	var f, aB, L, g, aC, N int64
	var aD, aE float64
	_, _, _ = R, as, ay
	O = 0
	P = m.G0
	h = P - 16
	m.G0 = h
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	b = *(*int32)(unsafe.Add(a, uint32(Q+l0)))
	if b == O {
		goto a
	}
	R = Fn10061(m, b)
	a = m.M
	if b < 1 {
		goto b
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[140]))
	if T == S {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[144]))
	n = int32(uint32(b) >> 13)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+n))))
	switch V + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
b:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(ae+b)+4))
	if c == b+16 {
		goto a
	}
	if c < 1 {
		goto a
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[140]))
	if ag == af {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[144]))
	p = int32(uint32(c) >> 13)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+p))))
	switch ai + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
a:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto l
	}
	B = 0
	t = B
	j = B
c:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = t
	f = *(*int64)(unsafe.Add(a, uint32(A+j)))
	at = m.G0
	d = at - 16
	m.G0 = d
	if uint64(f) < 18444492273895866368 {
		goto d
	}
	if f&4398046511104 == 0 {
		goto m
	}
	Fn9998(m, d, f)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	L = aB
n:
	E = base.I32_wrap_i64(L)
	if uint32(E) < 3 {
		goto d
	}
	aD = *(*float64)(unsafe.Add(a, uint32(d)))
	Fn10038(m, aD, E)
	a = m.M
d:
	m.G0 = d + 16
	au = *(*int32)(unsafe.Add(a, _consts[178]))
	if au != 0 {
		goto o
	}
	k = 1
p:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(F) <= uint32(k) {
		goto q
	}
	u = j + k<<3 + A + 8
	G = k
r:
	g = *(*int64)(unsafe.Add(a, uint32(u)))
	ax = m.G0
	e = ax - 16
	m.G0 = e
	if uint64(g) < 18444492273895866368 {
		goto e
	}
	if g&4398046511104 == 0 {
		goto s
	}
	Fn9998(m, e, g)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(e)+8))
	N = aC
t:
	H = base.I32_wrap_i64(N)
	if uint32(H) < 3 {
		goto e
	}
	aE = *(*float64)(unsafe.Add(a, uint32(e)))
	Fn10038(m, aE, H)
	a = m.M
e:
	m.G0 = e + 16
	I = G + 3
	if uint32(I) < uint32(F) {
		u = u + 24
		G = I
		goto r
	}
q:
	ay = 35132708
	J = *(*int32)(unsafe.Add(a, _consts[179]))
	l = *(*int32)(unsafe.Add(a, _consts[180]))
	az = *(*int32)(unsafe.Add(a, _consts[181]))
	if l != az {
		K = J
		x = l
		goto u
	}
	if l != 0 {
		goto v
	}
	v = 64
w:
	*(*int32)(unsafe.Add(a, _consts[181])) = v
	w = Fn8674(m, J, v<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[179])) = w
	if w == 0 {
		goto x
	}
	aA = *(*int32)(unsafe.Add(a, _consts[180]))
	K = w
	x = aA
u:
	*(*int32)(unsafe.Add(a, _consts[180])) = x + 1
	*(*int32)(unsafe.Add(a, uint32(K+x<<2))) = l0
	m.G0 = h + 16
	return
f:
	ac = *(*int32)(unsafe.Add(a, _consts[143]))
	ad = 246
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(b)>>4)))) = uint8(ad)
	goto b
i:
	if b&8191 != 0 {
		goto b
	}
	goto f
h:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[149]))
	o = X + n*12
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if Y&8 == W {
		y = n
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	y = Z
y:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	ab = base.I32_rem_u_s(b-y<<13, aa)
	if ab == 0 {
		goto f
	}
	goto b
g:
	ap = *(*int32)(unsafe.Add(a, _consts[143]))
	aq = 246
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(c)>>4)))) = uint8(aq)
	goto a
k:
	if c&8191 != 0 {
		goto a
	}
	goto g
j:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[149]))
	q = ak + p*12
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if al&8 == aj {
		z = p
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+8))
	z = am
z:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	ao = base.I32_rem_u_s(c-z<<13, an)
	if ao == 0 {
		goto g
	}
	goto a
l:
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	r = ar + b
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(C) < uint32(D) {
		goto A
	}
	s = D
B:
	i = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if i == b+16 {
		t = s
		j = i
		goto c
	}
	as = Fn10061(m, i)
	a = m.M
	t = s
	j = i
	goto c
A:
	s = C
	goto B
m:
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	L = int64(uint64(f)>>43) & 255
	goto n
o:
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+l0)+4))
	k = aw
	goto p
s:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	N = int64(uint64(g)>>43) & 255
	goto t
x:
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	v = l << 1
	goto w
}
func Fn10136(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var q, d, r, i, s, f, t, u, v, j, w, k, x, l, y, g int32
	var z, b, n, A, o, p, h, e, B, C, D, E, c, F, G int32
	var H int64
	q = m.G0
	d = q - 32
	m.G0 = d
	if base.F64_eq(l1, l1) != 0 {
		if base.F64_ne(l1, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
			if base.F64_ne(l1, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
				b = Fn10135(m, d, l1)
				a = m.M
				n = b + 4
				if uint32(n) < 8193 {
					o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+11)>>3))+uint32(_consts[182]))))
					p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[183]))))
					h = o * 12
					e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
					B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
					if uint32(B) <= uint32(e) {
						E = Fn10019(m, p, 195)
						a = m.M
						c = E
					} else {
						*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184]))) = e + p
						C = *(*int32)(unsafe.Add(a, _consts[143]))
						D = 195
						*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(e)>>4)))) = uint8(D)
						c = e
					}
				} else {
					A = Fn10019(m, n, 195)
					a = m.M
					c = A
				}
				F = *(*int32)(unsafe.Add(a, _consts[0]))
				*(*int32)(unsafe.Add(a, uint32(F+c))) = b
				if b == 0 {
				} else {
					G = *(*int32)(unsafe.Add(a, _consts[0]))
					base.MemoryCopy(m, G+c+4, d, b)
				}
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
				*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
			} else {
				x = 0
				l = Fn10049(m, x, 195)
				a = m.M
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
				*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
				y = *(*int32)(unsafe.Add(a, _consts[0]))
				g = l + y
				*(*int32)(unsafe.Add(a, uint32(g))) = 9
				H = *(*int64)(unsafe.Add(a, _consts[186]))
				*(*int64)(unsafe.Add(a, uint32(g)+4)) = H
				z = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
				*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(z)
			}
		} else {
			v = 0
			j = Fn10049(m, v, 195)
			a = m.M
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
			*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
			w = *(*int32)(unsafe.Add(a, _consts[0]))
			k = j + w
			*(*int64)(unsafe.Add(a, uint32(k)+4)) = 8751735898823355977
			*(*int32)(unsafe.Add(a, uint32(k))) = 8
		}
	} else {
		r = 0
		i = Fn10049(m, r, 195)
		a = m.M
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(i)
		s = *(*int32)(unsafe.Add(a, _consts[0]))
		f = i + s
		*(*int32)(unsafe.Add(a, uint32(f))) = 3
		t = int32(*(*uint16)(unsafe.Add(a, _consts[188])))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(t)
		u = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
		*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(u)
	}
	m.G0 = d + 32
	return
}
func Fn11063(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 208
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn8598(m, l0, f, b+128, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 208
	return
}
func Fn12840(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 208
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn2490(m, l0, b+128, h, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 208
	return
}
func Fn13267(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 208
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn7656(m, l0, f, b+128, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 208
	return
}
func Fn13351(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 208
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn3348(m, l0, b+128, h, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 208
	return
}
func Fn16332(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 208
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn1796(m, l0, f, b+128, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 208
	return
}
func Fn16814(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 208
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn2278(m, l0, f, b+128, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 208
	return
}
