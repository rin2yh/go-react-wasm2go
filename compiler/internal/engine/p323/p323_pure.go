package p323

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p322"
	"math"
	"unsafe"
)

func Fn119(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v, w float64
	var x, y, z, A, k, l, B, C, n int64
	o = m.G0
	b = o - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 7 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[2])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	w = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = w
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn9905(m, b+48, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 2128
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(v)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	Fn9162(m, b+48, b+32, 267184, 3075288)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn202(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B int64
	i = m.G0
	a = i - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = s
	Fn10157(m, a+160, a+96, 721656, 5809992)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	Fn9870(m, a+128, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
}
func Fn283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, f, e, c, n, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, i, w, x, y, z, A, B int64
	j = m.G0
	b = j - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 2)
	a = m.M
	c = f + e
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = s
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	n = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	Fn10056(m, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + o
	v = int64(*(*uint8)(unsafe.Add(a, uint32(g)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	t = *(*float64)(unsafe.Add(a, uint32(g)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = t
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = Fn10113(m, p+4703, e)
	a = m.M
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn9876(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
		u = *(*float64)(unsafe.Add(a, uint32(c)+8))
		*(*float64)(unsafe.Add(a, uint32(l0))) = u
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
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
func Fn517(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 270808, 3117624)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4688451996133359616
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4682408805349195776
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn536(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, f, c, g, o, p, d int32
	var e, h float64
	var i, q, r, s, t, u, v, w, x int64
	j = m.G0
	b = j - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	f = n + l1
	e = *(*float64)(unsafe.Add(a, uint32(f)+8))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = e
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i != 1 {
		goto d
	}
	d = base.B2i32(c != 1) | base.F64_ne(h, e)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 2128
	return
c:
	return
d:
	g = base.I32_wrap_i64(i)
	if g&-129 != 67 {
		goto e
	}
	if c&127 == 67 {
		q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
		r = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
		s = *(*int64)(unsafe.Add(a, uint32(b)+2112))
		*(*int64)(unsafe.Add(a, uint32(b))) = s
		t = *(*int64)(unsafe.Add(a, uint32(b)+2120))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
		o = Fn10130(m, b+16, b)
		a = m.M
		d = base.B2i32(o == 0)
		goto a
	}
e:
	if g != c {
		d = 1
		goto a
	}
	if c == 4 {
		u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
		v = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)+2112))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
		x = *(*int64)(unsafe.Add(a, uint32(b)+2120))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
		p = Fn10146(m, b+48, b+32)
		a = m.M
		d = base.B2i32(p != 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(h) != base.I32_trunc_sat_f64_u(e))
	goto a
}
func Fn551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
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
func Fn572(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 296792, 3483168)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4688842735078080512
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4688843009955987456
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, r, s, h, i, f, d, t, u, v, w, c, j int32
	var x, e, g, y, z int32
	var k, l, n, A, B, C, D, E, F, G, H, I, J int64
	o = m.G0
	b = o - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = 3
	h = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[11]))))
	f = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	if uint32(t) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))) = d + i
	u = *(*int32)(unsafe.Add(a, _consts[14]))
	v = 72
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(d)>>4)))) = uint8(v)
	c = d
d:
	j = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	e = x + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	g = r + c
	k = -2243003720663040
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	Fn9878(m, b+96, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn10112(m, c, 2, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(c)
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2176
	return
b:
	return
c:
	w = Fn10019(m, i, 72)
	a = m.M
	c = w
	goto d
e:
	I = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto f
}
func Fn596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+2088))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2096)))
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
func Fn602(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v, w float64
	var x, y, z, A, k, l, B, C, n int64
	o = m.G0
	b = o - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 7 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[17])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	w = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = w
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn9887(m, b+48, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 2128
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(v)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	Fn9162(m, b+48, b+32, 902168, 6189000)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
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
func Fn787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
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
func Fn878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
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
func Fn926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+2696))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2704)))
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
func Fn974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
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
func Fn1041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))))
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
func Fn1080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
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
func Fn1101(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 228280, 2956056)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687084203668406272
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4687084753424220160
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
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
func Fn1259(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, e, c, l, n, f, o, p int32
	var g, q float64
	var d, r, h, s, t, u, v, w, x, y, z, A int64
	i = m.G0
	a = i - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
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
	c = e + l1
	g = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = g
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	r = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	Fn10157(m, a+128, a+80, 503584, 4417800)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	f = e + n
	q = *(*float64)(unsafe.Add(b, uint32(f)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = q
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	Fn10157(m, a+96, a+64, 504096, 4417872)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
	Fn1260(m, l0, a+48, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2224
		return
	}
a:
	return
}
func Fn1261(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, d, e, f, p, q, g, r, s, t, u int32
	var h, i, j, v, k, c, w, x, y int64
	var z, A float64
	l = m.G0
	b = l - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	f = d + e
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = z
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(d+p)))
	g = d + q
	A = *(*float64)(unsafe.Add(a, uint32(g)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = A
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	Fn10157(m, b+96, b+48, 486232, 4418592)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = Fn10113(m, s+4482, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(t)
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn1263(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, e, c, l, n, f, o, p int32
	var g, q float64
	var d, r, h, s, t, u, v, w, x, y, z, A int64
	i = m.G0
	a = i - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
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
	c = e + l1
	g = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = g
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	r = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	Fn10157(m, a+128, a+80, 482192, 4421832)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	f = e + n
	q = *(*float64)(unsafe.Add(b, uint32(f)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = q
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	Fn10157(m, a+96, a+64, 504096, 4421904)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
	Fn1260(m, l0, a+48, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2224
		return
	}
a:
	return
}
func Fn1275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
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
func Fn1325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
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
func Fn1418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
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
func Fn1462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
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
func Fn1608(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 239912, 2957496)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687483876145102848
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4687482501755568128
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1617(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 241168, 3483528)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687006138342834176
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4688858265679822848
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1632(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, d, e, f, p, q, g, r, s, t, u int32
	var h, i, j, v, k, c, w, x, y int64
	var z, A float64
	l = m.G0
	b = l - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	f = d + e
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = z
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(d+p)))
	g = d + q
	A = *(*float64)(unsafe.Add(a, uint32(g)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = A
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	Fn10157(m, b+96, b+48, 486232, 4422408)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = Fn10113(m, s+4511, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(t)
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn1646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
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
func Fn1702(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 297616, 3483960)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687006138342834176
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4688874208598425600
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1747(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 226840, 2955408)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687034725645156352
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4687037749302132736
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1793(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 225600, 2954976)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4681425292198150144
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4686992119569580032
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1805(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, i, c, d, s, e, f, t, j, k, l, u, n int32
	var g int32
	var v, o float64
	var w, x, y, z, A, h int64
	p = m.G0
	b = p - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+32)) < 131073 {
		goto a
	}
	Fn8678(m, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto e
	}
	d = i
f:
	if d == 0 {
		e = i
		goto g
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = s
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[44])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + t
	k = f & 65535
	l = k << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	n = j + l + f&65528 + 8
	h = x
h:
	o = *(*float64)(unsafe.Add(a, uint32(n)))
	if h != 1 {
		goto i
	}
	g = base.F64_eq(o, float64(0))
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g ^ 1)
	m.G0 = b + 2080
	return
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(v)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9162(m, b+16, b, 441504, 3782184)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	n = b + 16
	h = A
	goto h
i:
	if base.I32_wrap_i64(h) != 1 {
		g = 0
		goto d
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(o) == 0)
	goto d
}
func Fn1811(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, d, e, f, p, q, g, r, s, t, u int32
	var h, i, j, v, k, c, w, x, y int64
	var z, A float64
	l = m.G0
	b = l - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	f = d + e
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = z
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(d+p)))
	g = d + q
	A = *(*float64)(unsafe.Add(a, uint32(g)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = A
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	Fn10157(m, b+96, b+48, 485832, 4384104)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = Fn10113(m, s+4349, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(t)
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn1812(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, e, c, l, n, f, o, p int32
	var g, q float64
	var d, r, h, s, t, u, v, w, x, y, z, A int64
	i = m.G0
	a = i - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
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
	c = e + l1
	g = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = g
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	r = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	Fn10157(m, a+128, a+80, 503584, 4418304)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	f = e + n
	q = *(*float64)(unsafe.Add(b, uint32(f)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = q
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	Fn10157(m, a+96, a+64, 504096, 4418376)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
	Fn1813(m, l0, a+48, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2224
		return
	}
a:
	return
}
func Fn1817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, e, c, l, n, f, o, p int32
	var g, q float64
	var d, r, h, s, t, u, v, w, x, y, z, A int64
	i = m.G0
	a = i - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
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
	c = e + l1
	g = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = g
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	r = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	Fn10157(m, a+128, a+80, 482192, 4422120)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	f = e + n
	q = *(*float64)(unsafe.Add(b, uint32(f)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = q
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	Fn10157(m, a+96, a+64, 504096, 4422192)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
	Fn1813(m, l0, a+48, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2224
		return
	}
a:
	return
}
func Fn1818(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n int32
	var o, p, q, r float64
	var s, d, t, e, f, u, v, w, x, y, z, A, B int64
	g = m.G0
	b = g - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+176)) < 131073 {
		goto a
	}
	Fn8678(m, b+176)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = p
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	Fn10157(m, b+128, b+80, 222304, 4410816)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	q = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = q
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	r = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = r
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn1815(m, l0, l, b+64, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2224
		return
	}
b:
	return
}
func Fn1858(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 271072, 3116400)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4688404579694411776
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4688404854572318720
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1864(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 97528, 3484248)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4688916677235048448
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4682408805349195776
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2105(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, d, l, n, o, p int32
	var q, e float64
	var f, r, s, t, u, v, w, x, c, g int64
	h = m.G0
	a = h - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+144)) < 131073 {
		goto b
	}
	Fn8678(m, a+144)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	d = k + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = q
	f = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	r = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	Fn10157(m, a+112, a+48, 721928, 5650080)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	Fn10157(m, a+96, a+32, 721248, 5650152)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = v
	Fn10157(m, a+80, a+16, 721928, 5650224)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = x
	Fn10157(m, a+64, a, 740456, 5650296)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(b, uint32(a)+72))
	if c == 0 {
		goto c
	}
	e = *(*float64)(unsafe.Add(b, uint32(a)+64))
	if c != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(e) == 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(b, uint32(l0))) = e
e:
	m.G0 = a + 2192
	return
a:
	return
c:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
	goto e
}
func Fn2127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, c, l, e, n, f, o, p, q int32
	var r, s float64
	var g, d, t, h, u, v, w int64
	i = m.G0
	b = i - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+80)) < 131073 {
		goto b
	}
	Fn8678(m, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = Fn10114(m, l1, 1)
	a = m.M
	Fn9120(m, b+64, 2)
	a = m.M
	r = *(*float64)(unsafe.Add(a, uint32(b)+64))
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l
	g = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = r
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	if d == 0 {
		goto e
	}
	if d != 7 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+64))
	if base.I32_trunc_sat_f64_u(s) != 0 {
		goto c
	}
e:
	Fn10017(m, 42, 97192)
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
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	o = Fn10113(m, f+2543, c)
	a = m.M
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(o)
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn9892(m, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn10113(m, f+2544, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	m.G0 = b + 2128
	return
}
func Fn2204(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, d, l, n, o, p int32
	var q, e float64
	var f, r, s, t, u, v, w, x, c, g int64
	h = m.G0
	a = h - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+144)) < 131073 {
		goto b
	}
	Fn8678(m, a+144)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	d = k + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = q
	f = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	r = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	Fn10157(m, a+112, a+48, 721928, 5649720)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	Fn10157(m, a+96, a+32, 721248, 5649792)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = v
	Fn10157(m, a+80, a+16, 721928, 5649864)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = x
	Fn10157(m, a+64, a, 740440, 5649936)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(b, uint32(a)+72))
	if c == 0 {
		goto c
	}
	e = *(*float64)(unsafe.Add(b, uint32(a)+64))
	if c != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(e) == 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(b, uint32(l0))) = e
e:
	m.G0 = a + 2192
	return
a:
	return
c:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
	goto e
}
func Fn2301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2848)))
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
func Fn2316(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 270808, 3116040)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4688396333357203456
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4682408805349195776
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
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
func Fn2457(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 139696, 2954832)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4686918452290519040
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4686918727168425984
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2496(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, c, x, y int64
	var d, e, f float64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+80, b+64, 594864, 4572960)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	Fn9870(m, b+96, b+48, b+32, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if 1 < uint64(c+-1) {
		goto d
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+96))
	e = float64(0)
	if base.F64_gt(d, e)|base.F64_lt(d, e) != 1 {
		goto a
	}
e:
	f = float64(595144)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2160
	return
b:
	return
a:
	f = float64(595240)
	goto f
d:
	if c == 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10003(m, b)
	a = m.M
	if l != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn2646(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, d int32
	var j, k, e int64
	var l, n, c float64
	f = m.G0
	b = f - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+32)) < 131073 {
		goto b
	}
	Fn8678(m, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn8719(m, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_eq(l, float64(0)) != 0 {
		goto e
	}
	c = float64(128576)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2080
	return
c:
	return
e:
	e = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if e != 7 {
		goto f
	}
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(n) == 0 {
		c = float64(552)
		goto a
	}
f:
	d = base.I32_wrap_i64(e)
	switch d {
	case 0:
		goto g
	case 1:
		c = float64(216)
		goto a
	case 2:
		goto h
	case 3:
		goto d
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	default:
	}
	if d == 67 {
		goto l
	}
	if d != 195 {
		goto d
	}
l:
	c = float64(2856)
	goto a
h:
	c = float64(96584)
	goto a
d:
	c = float64(111656)
	goto a
i:
	c = float64(96632)
	goto a
j:
	c = float64(96616)
	goto a
k:
	c = float64(96600)
	goto a
g:
	c = float64(536)
	goto a
}
func Fn2686(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, e, d, f, g, c, o, h, p, q int32
	var r, s, t, i, u, v, w int64
	var x, y float64
	j = m.G0
	b = j - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+80)) < 131073 {
		goto b
	}
	Fn8678(m, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn10157(m, b+64, b+32, 183536, 6016848)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+64))
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	e = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10106(m, e, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	g = 3
	Fn9120(m, l0, g)
	a = m.M
	y = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	o = 18434
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(o)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(f)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	if h != 0 {
		goto c
	}
	p = Fn10115(m, 884328)
	a = m.M
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(p)
	u = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn9394(m, b+64, b+16, 2598216, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto d
}
func Fn2695(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 139696, 2954904)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4686953086906793984
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4686954186418421760
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2739(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var j, a, k, l, g, f, n, c, o, p int32
	var q, r, s float64
	var d, h, t, i, u, v, e, w, x, y, z int64
	j = m.G0
	a = j - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(k-(a+192)) < 131073 {
		goto a
	}
	Fn8678(m, a+192)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	f = g + l1
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	c = g + n
	q = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = q
	r = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = r
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	t = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = t
	s = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = s
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = i
	u = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	Fn9870(m, a+128, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2240
		return
	}
b:
	return
}
func Fn2813(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, f, c, g, o, p, d int32
	var e, h float64
	var i, q, r, s, t, u, v, w, x int64
	j = m.G0
	b = j - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	f = n + l1
	e = *(*float64)(unsafe.Add(a, uint32(f)+8))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = e
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i != 1 {
		goto d
	}
	d = base.B2i32(c == 1) & base.F64_eq(h, e)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	m.G0 = b + 2128
	return
c:
	return
d:
	g = base.I32_wrap_i64(i)
	if g&-129 != 67 {
		goto e
	}
	if c&127 == 67 {
		q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
		r = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
		s = *(*int64)(unsafe.Add(a, uint32(b)+2112))
		*(*int64)(unsafe.Add(a, uint32(b))) = s
		t = *(*int64)(unsafe.Add(a, uint32(b)+2120))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
		o = Fn10130(m, b+16, b)
		a = m.M
		d = o
		goto a
	}
e:
	if g != c {
		d = 0
		goto a
	}
	if c == 4 {
		u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
		v = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)+2112))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
		x = *(*int64)(unsafe.Add(a, uint32(b)+2120))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
		p = Fn10146(m, b+48, b+32)
		a = m.M
		d = base.B2i32(p == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(h) == base.I32_trunc_sat_f64_u(e))
	goto a
}
func Fn2995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[1]))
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
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[54])))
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
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn2992(m, l0, l1, b+16, b)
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
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9162(m, b+48, b+32, 621792, 5854056)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3037(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o int32
	var c, p, q, r, s, t, u, d, v, w, x, y, z, A int64
	var e, f float64
	g = m.G0
	b = g - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+128)) < 131073 {
		goto d
	}
	Fn8678(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	Fn10157(m, b+112, b+80, 104480, 4256880)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn9881(m, l0, b+64, b+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(d+-1) {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) == 1 {
		goto b
	}
c:
	m.G0 = b + 2176
	return
a:
	return
b:
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	Fn10157(m, b+96, b+16, 214592, 4256952)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn3033(m, l0, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
e:
	if d == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	l = Fn10003(m, b+32)
	a = m.M
	if l == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn3119(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 227976, 2955912)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687073758307942400
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4687074857819570176
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3172(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 297616, 3484104)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4688889326883307520
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4688866649455984640
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+1944))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1952)))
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
func Fn3253(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l int32
	var n, o, p, q, c, d, r, s, t int64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(f-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 139696, 4657560)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	i = Fn10129(m, b+64, 597280, 4)
	a = m.M
	if i == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4693598054148734976
c:
	m.G0 = b + 2208
	return
a:
	return
d:
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = Fn10113(m, j+7329, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(k)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	d = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	Fn1994(m, l0, b+48, l1, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, q, r, h, i, f, d, s, t, u, v, c, j int32
	var w, e, g, x, y int32
	var k, l, z, A, B, C, D, E, F, G, H, I int64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = 3
	h = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[11]))))
	f = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	if uint32(s) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))) = d + i
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	u = 72
	*(*uint8)(unsafe.Add(a, uint32(t+int32(uint32(d)>>4)))) = uint8(u)
	c = d
d:
	j = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	e = w + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	g = q + c
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = -2243003720663040
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	Fn9878(m, b+96, b+64, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn10112(m, c, 2, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(c)
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto e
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
f:
	m.G0 = b + 2176
	return
b:
	return
c:
	v = Fn10019(m, i, 72)
	a = m.M
	c = v
	goto d
e:
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto f
}
func Fn3303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+2696))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2704)))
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
func Fn3324(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 296896, 3483240)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4688844521784475648
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4688844796662382592
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+2520))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2528)))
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
func Fn3363(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 222320, 2955984)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687076781964918784
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4687077606598639616
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))))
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
func Fn3449(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, f, c, g, o, p, d int32
	var e, h float64
	var i, q, r, s, t, u, v, w, x int64
	j = m.G0
	b = j - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	f = n + l1
	e = *(*float64)(unsafe.Add(a, uint32(f)+8))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = e
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i != 1 {
		goto d
	}
	d = base.B2i32(c == 1) & base.F64_eq(h, e)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	m.G0 = b + 2128
	return
c:
	return
d:
	g = base.I32_wrap_i64(i)
	if g&-129 != 67 {
		goto e
	}
	if c&127 == 67 {
		q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
		r = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
		s = *(*int64)(unsafe.Add(a, uint32(b)+2112))
		*(*int64)(unsafe.Add(a, uint32(b))) = s
		t = *(*int64)(unsafe.Add(a, uint32(b)+2120))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
		o = Fn10130(m, b+16, b)
		a = m.M
		d = o
		goto a
	}
e:
	if g != c {
		d = 0
		goto a
	}
	if c == 4 {
		u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
		v = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)+2112))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
		x = *(*int64)(unsafe.Add(a, uint32(b)+2120))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
		p = Fn10146(m, b+48, b+32)
		a = m.M
		d = base.B2i32(p == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(h) == base.I32_trunc_sat_f64_u(e))
	goto a
}
func Fn3494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+2440))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2448)))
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
func Fn3586(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 297616, 3483384)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4688856891290288128
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4687074857819570176
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v, w, k float64
	var x, y, z, A, l, n int64
	o = m.G0
	b = o - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 7 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[65])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	w = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = w
g:
	l = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	u = Fn10129(m, b, 707496, 16)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if u != 0 {
		goto h
	}
	k = float64(1)
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2112
	return
b:
	return
d:
	d = base.I32_trunc_sat_f64_u(v)
	goto e
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	Fn9162(m, b+32, b+16, 866128, 5900208)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto g
h:
	k = float64(0)
	goto i
}
func Fn3661(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B int64
	i = m.G0
	a = i - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = s
	Fn10157(m, a+160, a+96, 721656, 5818200)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[67]))))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	Fn9870(m, a+128, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
}
func Fn3663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+2456))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2464)))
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
func Fn3674(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 288088, 3246864)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4688693338935656448
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4688694163569377280
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, r, s, i, j, g, d, t, u, v, w, c, k int32
	var x, e, f, y, z int32
	var h, l, n, A, B, C, D, E, F, G, H, I, J int64
	o = m.G0
	b = o - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = 4
	i = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[11]))))
	g = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if uint32(t) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))) = d + j
	u = *(*int32)(unsafe.Add(a, _consts[14]))
	v = 72
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(d)>>4)))) = uint8(v)
	c = d
d:
	k = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	e = x + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	f = r + c
	h = -2243003720663040
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	Fn9878(m, b+96, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn10112(m, c, 3, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(c)
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2176
	return
b:
	return
c:
	w = Fn10019(m, j, 72)
	a = m.M
	c = w
	goto d
e:
	I = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto f
}
func Fn3757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B int64
	i = m.G0
	a = i - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = s
	Fn10157(m, a+160, a+96, 721656, 5818344)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[71])))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[72]))))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	Fn9870(m, a+128, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
}
func Fn3758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))))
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
func Fn3800(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B int64
	i = m.G0
	a = i - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = s
	Fn10157(m, a+160, a+96, 721656, 5818488)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[75])))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[76]))))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	Fn9870(m, a+128, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
}
func Fn3801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))))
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
func Fn3866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p int32
	var c, d, q, r, e, f, s, t, u, v, w, x, g int64
	h = m.G0
	b = h - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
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
	c = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	Fn9166(m, b+128, b+80, 111736, b+64, 3349824, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Fn9166(m, b+128, b+48, 135192, b+32, 3349896, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9166(m, b+128, b+16, 135208, b, 3349968, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2192
	return
}
func Fn3868(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 297616, 3483672)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4688865549944356864
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4688866649455984640
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3920(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, i, c, d, s, e, f, t, j, k, l, u, n int32
	var g int32
	var v, o float64
	var w, x, y, z, A, h int64
	p = m.G0
	b = p - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+32)) < 131073 {
		goto a
	}
	Fn8678(m, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto e
	}
	d = i
f:
	if d == 0 {
		e = i
		goto g
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = s
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[79])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + t
	k = f & 65535
	l = k << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	n = j + l + f&65528 + 8
	h = x
h:
	o = *(*float64)(unsafe.Add(a, uint32(n)))
	if h != 1 {
		goto i
	}
	g = base.F64_eq(o, float64(3))
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	m.G0 = b + 2080
	return
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(v)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9162(m, b+16, b, 97528, 3074784)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	n = b + 16
	h = A
	goto h
i:
	if base.I32_wrap_i64(h) != 1 {
		g = 0
		goto d
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(o) == 3)
	goto d
}
func Fn4029(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 297616, 3483456)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4688857715924008960
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4687074857819570176
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4076(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 297616, 3483888)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687006138342834176
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4688873246525751296
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4125(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v, w float64
	var x, y, z, A, k, l, B, C, n int64
	o = m.G0
	b = o - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 7 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[80])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	w = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = w
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn9892(m, b+48, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 2128
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(v)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	Fn9162(m, b+48, b+32, 267184, 3075360)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn4217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+1848))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1856)))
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
func Fn4307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+1896))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1904)))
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
func Fn4357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+2520))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2528)))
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
func Fn4455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+1912))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1920)))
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
func Fn4623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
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
func Fn4640(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 271072, 3116616)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4688409939813597184
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4687509439790448640
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l int32
	var n, o, p, q, d, r, s, t, u, v, w, x, y int64
	var e, f float64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	Fn9886(m, b+80, b+64, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 1 < uint64(d+-1) {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+80))
	f = float64(0)
	c = base.F64_gt(e, f) | base.F64_lt(e, f) ^ 1
c:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(c)
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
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
d:
	if base.B2i32(d == 0) != 0 {
		c = 1
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	k = Fn10003(m, b+32)
	a = m.M
	c = base.B2i32(k == 0)
	goto c
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto f
}
func Fn4771(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 297616, 3483816)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687006138342834176
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4688872421892030464
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4868(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 241168, 3483744)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687006138342834176
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4688869810551914496
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4919(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 222320, 2955624)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687064962214920192
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4682408805349195776
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+2200))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2208)))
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
func Fn4961(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 130592, 2956560)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687110317069565952
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4687111141703286784
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5027(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, e, o, p, q int32
	var r, f, g float64
	var c, h, s, i, t, u, d, v, w, x, y int64
	j = m.G0
	b = j - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	e = n + l1
	r = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	h = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	Fn9881(m, l0, b+64, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(i+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) != 1 {
		goto a
	}
d:
	m.G0 = b + 2192
	return
b:
	return
a:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn9881(m, b+96, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
e:
	if i == 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	p = Fn10003(m, b+32)
	a = m.M
	if p != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn5055(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, e, l, f, d, n int32
	var g, o, h, p, q, r int64
	var s, c float64
	i = m.G0
	b = i - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	f = e + l
	o = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[93]))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch d {
	case 0:
		goto e
	case 1:
		c = float64(216)
		goto a
	case 2:
		goto f
	case 3:
		goto c
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	default:
	}
	if d == 67 {
		goto j
	}
	if d != 195 {
		goto c
	}
j:
	c = float64(2856)
a:
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = c
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn9886(m, l0, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2112
		return
	}
d:
	return
f:
	c = float64(96584)
	goto a
c:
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
}
func Fn5058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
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
func Fn5075(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 227688, 2955552)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687063862703292416
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4682408805349195776
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5126(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 139696, 3483312)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4688853730194358272
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4688854279950172160
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, p, q, r, c, d, s, h, t, e, u int32
	var i, v, j, w, f float64
	var k, g, x, y, l, z, A, B, C int64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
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
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = v
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	Fn9881(m, b+112, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+112))
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = f
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	l = base.I64_extend_i32_u(e) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn8945(m, l0, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2176
		return
	}
c:
	return
}
func Fn5195(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B int64
	i = m.G0
	a = i - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = s
	Fn10157(m, a+160, a+96, 721656, 5813736)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+3976))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3984)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	Fn9870(m, a+128, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
}
func Fn5196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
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
func Fn5249(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, e, n, o, p, q int32
	var r, f, c, s, t, u, v, w int64
	var x float64
	_ = j
	g = m.G0
	b = g - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+176)) < 131073 {
		goto a
	}
	Fn8678(m, b+176)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	e = d + l
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	x = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = x
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = Fn10113(m, n+7452, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(o)
	f = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn7139(m, l0, b+80, p, b+64, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = b + 2224
		return
	}
b:
	return
}
func Fn5268(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 271072, 3117552)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4688420385174061056
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4687509439790448640
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5295(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B int64
	i = m.G0
	a = i - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = s
	Fn10157(m, a+160, a+96, 721656, 5809848)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[99])))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[100]))))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	Fn9870(m, a+128, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
}
func Fn5306(m *base.Module) {
	a := m.M
	var k, b, d, e, l, c, n, o, p, q, r int32
	var s, t float64
	var u, f, v, w, x, g, h, i, j, y, z int64
	k = m.G0
	b = k - 128
	m.G0 = b
	d = b + 112
	e = 2
	Fn9120(m, d, e)
	a = m.M
	s = *(*float64)(unsafe.Add(a, uint32(b)+112))
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	Fn9120(m, d, e)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*float64)(unsafe.Add(a, uint32(b)+112))
	c = l + base.I32_trunc_sat_f64_u(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = s
	n = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(n)
	o = Fn10115(m, 96520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(o)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn9394(m, b+80, b+48, 2098816, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, _consts[101])) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, _consts[102])) = h
	i = 4681368117593505792
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	Fn9303(m, b+80, b+16, b, -1057653075)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, _consts[103])) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, _consts[104])) = z
	Fn5986(m, b+80)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = b + 128
		return
	}
a:
	return
}
func Fn5460(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 239840, 2957424)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687481677121847296
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4687482501755568128
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5788(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, l, n, c, o, p, d int32
	var q, r, s, t, e, f, u, v, g, w, x, h int64
	i = m.G0
	a = i - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+160)) < 131073 {
		goto b
	}
	Fn8678(m, a+160)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	q = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	Fn10157(m, a+144, a+80, 97528, 6133488)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	Fn10157(m, a+128, a+64, 139696, 6133560)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	f = 4681506106302791680
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	u = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	c = Fn10151(m, a+48, a+32)
	b = m.M
	if c != 2 {
		d = c
		goto c
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	w = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	h = 4681506106302791680
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	o = Fn9093(m, a+16, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(d)
	m.G0 = a + 2208
	return
a:
	return
}
func Fn5857(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, n int32
	var o, p, q, r, s, t, u, v, w, x, y, z, A, d int64
	var B float64
	e = m.G0
	b = e - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(f-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	B = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = B
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	Fn10157(m, b+128, b+80, 183536, 4816536)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	Fn10157(m, b+112, b+64, 111736, 4816608)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn9900(m, b+160, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	l = Fn10129(m, b+16, 639528, 9)
	a = m.M
	if l == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn5863(m, b+96, l1, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2224
	return
a:
	return
}
func Fn5939(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, p, q, r int32
	var s, t float64
	var d, u, e, v, w, x, y, z, f int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	s = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = s
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	k = Fn10129(m, b+32, 127608, 1)
	a = m.M
	if k != 0 {
		goto c
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	if base.I32_wrap_i64(e) != 0 {
		goto d
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto e
	}
d:
	Fn5922(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2160
	return
a:
	return
e:
	Fn5922(m, b+80, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	Fn5925(m, b+64, l1, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn10015(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn5922(m, b+80, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693145605113905152
	Fn10056(m, l1)
	a = m.M
	goto f
}
func Fn5958(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, r int32
	var s float64
	var d, e, t, u, v, f, g, w, x, h int64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	s = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = s
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	n = Fn10129(m, b+48, 245920, 1)
	a = m.M
	if n != 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	o = Fn10129(m, b+32, 25624, 1)
	a = m.M
	if o == 0 {
		goto d
	}
c:
	Fn5922(m, b+80, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	g = 4689163929912344576
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn5923(m, l0, l1, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.G0 = b + 2160
	return
a:
	return
d:
	r = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4659149736375222272
	Fn10056(m, l1)
	a = m.M
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto e
}
func Fn5960(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, l, c, n, o, p, q, r, s int32
	var t float64
	var d, e, u, f, g, v, w, x, y, z, A int64
	h = m.G0
	a = h - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+160)) < 131073 {
		goto b
	}
	Fn8678(m, a+160)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = 0
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	c = l + l1
	t = *(*float64)(unsafe.Add(b, uint32(c)+472))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 37
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = base.F64_convert_i32_u(l1)
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+480)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	n = Fn10129(m, a+64, 243512, 1)
	b = m.M
	if n == k {
		goto c
	}
	Fn5922(m, a+128, l1)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	g = 4689163929912344576
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	v = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	Fn5923(m, l0, l1, a+48, a+32)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2208
		return
	}
a:
	return
c:
	Fn5922(m, a+144, l1)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	Fn5925(m, a+80, l1, a+16)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	Fn10015(m, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6018(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B int64
	i = m.G0
	a = i - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = s
	Fn10157(m, a+160, a+96, 721656, 5822664)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+3720))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3728)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	Fn9870(m, a+128, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
}
func Fn6043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l int32
	var n, o float64
	var d, p, f, q, r, s, e, t, u, v, w, x, y int64
	g = m.G0
	a = g - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+192)) < 131073 {
		goto a
	}
	Fn8678(m, a+192)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(b, uint32(c)+104))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = n
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	p = int64(*(*uint8)(unsafe.Add(b, uint32(c)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = p
	o = *(*float64)(unsafe.Add(b, uint32(c)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = o
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+112)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	q = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	Fn9870(m, a+144, a+96, a+80, a+64)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	t = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	x = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = v
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2240
		return
	}
b:
	return
}
func Fn6051(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B int64
	i = m.G0
	a = i - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = s
	Fn10157(m, a+160, a+96, 721656, 5818056)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[105])))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[106]))))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	Fn9870(m, a+128, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
}
func Fn6083(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, d, c, k, e, l, n, o int32
	var p, q float64
	var f, r, s, t, g, u, v, w, x, y, z, A int64
	h = m.G0
	a = h - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+160)) < 131073 {
		goto b
	}
	Fn8678(m, a+160)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	c = d + l1
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	e = d + k
	p = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = p
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	r = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	Fn10157(m, a+128, a+80, 721928, 5562744)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	Fn10157(m, a+112, a+64, 244040, 5562816)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(b, uint32(c)+8))
	g = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	u = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = q
	x = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	z = *(*int64)(unsafe.Add(b, uint32(l2)))
	A = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 2208
		return
	}
a:
	return
}
func Fn6138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B int64
	i = m.G0
	a = i - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = s
	Fn10157(m, a+160, a+96, 721656, 5813880)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[108]))))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	Fn9870(m, a+128, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
}
func Fn6145(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, x, y, c, z, d, g int64
	var e, A, f float64
	h = m.G0
	b = h - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	Fn10157(m, b+80, b+48, 139696, 4665264)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	l = Fn10129(m, b+32, 98552, 18)
	a = m.M
	if l != 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	n = Fn10129(m, b, 98512, 12)
	a = m.M
	if n == 0 {
		goto f
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
c:
	m.G0 = b + 2144
	return
a:
	return
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto c
e:
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	Fn10157(m, b+64, b+16, 368, 4665336)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if c == 0 {
		goto g
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+64))
	if c != 7 {
		d = c
		f = e
		goto d
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto d
	}
g:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = z
	f = A
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	goto c
}
func Fn6156(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 227688, 2956992)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687218618964901888
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4687074857819570176
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6272(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, e, d, l, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, y, z, A, B int64
	i = m.G0
	a = i - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	s = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = s
	Fn10157(m, a+160, a+96, 721656, 5822808)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + n
	r = *(*float64)(unsafe.Add(b, uint32(f)+3720))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3728)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	Fn9870(m, a+128, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
}
func Fn6655(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 225840, 2956704)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687115814627704832
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4687116364383518720
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l, n int32
	var o float64
	var d, p, e, f, q, r, s, t, u, v, w, x, y, z int64
	g = m.G0
	a = g - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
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
	c = j + l1
	o = *(*float64)(unsafe.Add(b, uint32(c)+200))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = o
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+208)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	p = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = p
	Fn10157(m, a+144, a+96, 482552, 4476048)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 2
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = f
	q = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	Fn9933(m, a+128, a+80, a+64, a+48, a+32, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	Fn10157(m, l0, a, 482192, 4476120)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 2224
		return
	}
a:
	return
}
func Fn6888(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 124536, 2956920)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687207348970717184
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4687074857819570176
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6889(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 222320, 2957352)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687259300895129600
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4687259850650943488
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6920(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, c, x, y int64
	var d, e, f float64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+80, b+64, 594864, 4551432)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	Fn9870(m, b+96, b+48, b+32, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if 1 < uint64(c+-1) {
		goto d
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+96))
	e = float64(0)
	if base.F64_gt(d, e)|base.F64_lt(d, e) != 1 {
		goto a
	}
e:
	f = float64(595872)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2160
	return
b:
	return
a:
	f = float64(594400)
	goto f
d:
	if c == 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	l = Fn10003(m, b)
	a = m.M
	if l != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn7010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l, n int32
	var o float64
	var d, p, e, f, q, r, s, t, u, v, w, x, y, z int64
	g = m.G0
	a = g - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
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
	c = j + l1
	o = *(*float64)(unsafe.Add(b, uint32(c)+200))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = o
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+208)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	p = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = p
	Fn10157(m, a+144, a+96, 482576, 4476264)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 2
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = f
	q = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	Fn9933(m, a+128, a+80, a+64, a+48, a+32, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	Fn10157(m, l0, a, 482192, 4476336)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 2224
		return
	}
a:
	return
}
func Fn7129(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, d, e, f, c, l, g, n, o, p, q int32
	var r, s, h, t, u, v, w, x, y, z int64
	var A, B, C float64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	A = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = 2
	Fn9120(m, b+96, f)
	a = m.M
	C = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(C)
	l = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4693956494939389952
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	if g != 0 {
		goto c
	}
	n = Fn10115(m, 711664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(n)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	Fn9394(m, b+64, b+48, 2470560, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn7121(m, l0, p, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
}
func Fn7175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k, l int32
	var n float64
	var c, e, o, p, q, r, s, t, u, v, w, x, y, z, A int64
	f = m.G0
	b = f - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn9870(m, b+144, b+96, b+80, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn7174(m, b+128, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2224
	return
a:
	return
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto d
}
func Fn7176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k, l int32
	var n float64
	var c, e, o, p, q, r, s, t, u, v, w, x, y, z, A int64
	f = m.G0
	b = f - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn9870(m, b+144, b+96, b+80, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn7174(m, b+128, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2224
	return
a:
	return
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto d
}
func Fn7544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, d, e, c, f, k, l int32
	var n, o, p, q, r, s float64
	var t, u, v, w, x, g, y, z, A int64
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
	Fn8678(m, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*float64)(unsafe.Add(a, uint32(l3)))
	q = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	d = 5
	Fn9120(m, l0, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = r
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = n
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	if f != 0 {
		goto c
	}
	k = Fn10115(m, 536560)
	a = m.M
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(k)
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9394(m, b+32, b+16, 2326560, b)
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
func Fn7755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k int32
	var l, n, o, p, q, r, s, t, u, v, w, x, y, z int64
	c = m.G0
	b = c - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(d-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	Fn10157(m, b+128, b+80, 3152, 5640792)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	Fn9552(m, b+112, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn9166(m, b+96, b+48, 3152, b+32, 5640864, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2192
	return
a:
	return
c:
	Fn10017(m, 42, 96824)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto e
}
func Fn7896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, p, q, r, c, d, s, h, t, e, u int32
	var i, v, j, w, f float64
	var k, g, x, y, l, z, A, B, C int64
	n = m.G0
	b = n - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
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
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = v
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	Fn9881(m, b+112, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+112))
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = f
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	l = base.I64_extend_i32_u(e) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn9491(m, l0, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2176
		return
	}
c:
	return
}
func Fn7908(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, e, c, n, f, o, p int32
	var q, r, s float64
	var g, t, d, h, i, u, v, w, x, y, z int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+176)) < 131073 {
		goto a
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + n
	q = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	Fn10157(m, b+144, b+80, 6328, 2691816)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	s = *(*float64)(unsafe.Add(a, uint32(c)+24))
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = s
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = b + 2224
		return
	}
b:
	return
}
func Fn8076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, d, c, j, e, k, l, n int32
	var o, p float64
	var q, f, r, s, t, u, v, w, x, y, z int64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Fn9120(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = o
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	if e != 0 {
		goto c
	}
	k = Fn10115(m, 129864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(k)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn9394(m, b+64, b+48, 2104152, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto e
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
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
	y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto f
}
func Fn8149(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, j, k, c, l, n, o, p int32
	var q, r, s, t, d, u, v, w, x, y, e int64
	var z float64
	f = m.G0
	a = f - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[1]))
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
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = r
	Fn10157(m, a+144, a+64, 721928, 5556408)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	Fn10157(m, a+128, a+48, 723760, 5556480)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	c = k + l1
	z = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = z
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	l = *(*int32)(unsafe.Add(b, uint32(a)+136))
	Fn10157(m, a+96, a+32, 725056, 5556552)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	v = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = y
	Fn9166(m, a+80, a+16, 725056, a, 5556624, 1)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(l0))) = e
	m.G0 = a + 2208
	return
}
func Fn8256(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, d, e, c, l, f, n, o, p int32
	var q float64
	var g, h, r, s, t, u, v, w, x, y, z, A, B int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	d = 2
	Fn9120(m, b+112, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*float64)(unsafe.Add(a, uint32(b)+112))
	c = e + base.I32_trunc_sat_f64_u(q)
	l = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(l)
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	if f != 0 {
		goto c
	}
	n = Fn10115(m, 590544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(n)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	Fn9394(m, b+80, b+64, 2345856, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
d:
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn9873(m, b+80, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
		B = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = B
		m.G0 = b + 2176
		return
	}
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
}
func Fn8283(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, e, o, p, q int32
	var r, f, g float64
	var c, h, s, i, t, u, d, v, w, x, y int64
	j = m.G0
	b = j - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	e = n + l1
	r = *(*float64)(unsafe.Add(a, uint32(e)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	h = int64(*(*uint8)(unsafe.Add(a, uint32(e)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	Fn9881(m, l0, b+64, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(i+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) != 1 {
		goto a
	}
d:
	m.G0 = b + 2192
	return
b:
	return
a:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn9881(m, b+96, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
e:
	if i == 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	p = Fn10003(m, b+32)
	a = m.M
	if p != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn8320(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 227560, 2955480)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687059464656781312
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4682408805349195776
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k int32
	var l float64
	var c, e, n, o, p, q, r, s, t, u, v, w, x, y, z int64
	f = m.G0
	b = f - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	l = *(*float64)(unsafe.Add(a, uint32(d)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	n = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn9933(m, b+128, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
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
b:
	return
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto d
}
func Fn8365(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, i, c, d, s, e, f, t, j, k, l, u, n int32
	var g int32
	var v, o float64
	var w, x, y, z, A, h int64
	p = m.G0
	b = p - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+32)) < 131073 {
		goto a
	}
	Fn8678(m, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 7 {
		goto e
	}
	d = i
f:
	if d == 0 {
		e = i
		goto g
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = s
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[113])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + t
	k = f & 65535
	l = k << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	n = j + l + f&65528 + 8
	h = x
h:
	o = *(*float64)(unsafe.Add(a, uint32(n)))
	if h != 1 {
		goto i
	}
	g = base.F64_eq(o, float64(4))
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	m.G0 = b + 2080
	return
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(v)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9162(m, b+16, b, 97528, 3074856)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	n = b + 16
	h = A
	goto h
i:
	if base.I32_wrap_i64(h) != 1 {
		g = 0
		goto d
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(o) == 4)
	goto d
}
func Fn8602(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, e, f, g int64
	var v float64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	Fn10157(m, a+112, a+16, 222320, 2956848)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if q&4294967167 != 67 {
		goto f
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
d:
	e = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687144127052120064
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4682408805349195776
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9072(m, a+80, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8619(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, d, o, p int32
	var q, c, e, r, s, f, t, u, v, w, x, y, z int64
	var g, h, A float64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+112)) < 131073 {
		goto d
	}
	Fn8678(m, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	c = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	if 1 < uint64(c+-1) {
		goto e
	}
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) == 1 {
		goto b
	}
c:
	m.G0 = b + 2160
	return
a:
	return
b:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	d = n + l1
	A = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = A
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	Fn10157(m, b+80, b+48, 589128, 4528896)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
e:
	if c == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	l = Fn10003(m, b+64)
	a = m.M
	if l == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn8792(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, l, v, n, b, c, o, w, d, p, x, e, q, y, f, r int32
	var z, g, s, A, h, t, B, i, u, C, k, D int32
	var E float64
	j = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	n = Fn10049(m, v, 195)
	a = m.M
	b = l + n
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(E))+4)))
	if c&64 == j {
		d = j
	} else {
		o = 1
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		w = 100
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(w)
		d = o
	}
	if c&1 != 0 {
		p = d + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		x = 103
		*(*uint8)(unsafe.Add(a, uint32(b+d)+4)) = uint8(x)
		e = p
	} else {
		e = d
	}
	if c&2 != 0 {
		q = e + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = q
		y = 105
		*(*uint8)(unsafe.Add(a, uint32(b+e)+4)) = uint8(y)
		f = q
	} else {
		f = e
	}
	if c&4 != 0 {
		r = f + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = r
		z = 109
		*(*uint8)(unsafe.Add(a, uint32(b+f)+4)) = uint8(z)
		g = r
	} else {
		g = f
	}
	if c&8 != 0 {
		s = g + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = s
		A = 115
		*(*uint8)(unsafe.Add(a, uint32(b+g)+4)) = uint8(A)
		h = s
	} else {
		h = g
	}
	if c&16 != 0 {
		t = h + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = t
		B = 117
		*(*uint8)(unsafe.Add(a, uint32(b+h)+4)) = uint8(B)
		i = t
	} else {
		i = h
	}
	if c&128 != 0 {
		u = i + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = u
		C = 118
		*(*uint8)(unsafe.Add(a, uint32(b+i)+4)) = uint8(C)
		k = u
	} else {
		k = i
	}
	if c&32 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		D = 121
		*(*uint8)(unsafe.Add(a, uint32(b+k)+4)) = uint8(D)
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	return
}
func Fn8840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, d, z, A, B, f, g, h, C, D, i, j, k, b, E, c int32
	var e, l, n, F, G, o, p, q, r int32
	var H, s, t, u float64
	var v, w, x int64
	_ = D
	y = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(H))+23)))
	if z == y {
		s = *(*float64)(unsafe.Add(a, _consts[115]))
		if base.F64_ne(s, float64(0)) != 0 {
			u = s
		} else {
			A = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
			B = 0
			f = Fn10049(m, A, B)
			a = m.M
			*(*int64)(unsafe.Add(a, _consts[117])) = 195
			g = 2147483647
			if uint32(f) < uint32(g) {
				h = f
			} else {
				h = g
			}
			t = base.F64_convert_i32_u(h)
			*(*float64)(unsafe.Add(a, _consts[115])) = t
			u = t
		}
		C = 0
		*(*int32)(unsafe.Add(a, _consts[118])) = 1
		v = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, _consts[119])) = v
		D = 8
		w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, _consts[120])) = w
		*(*int64)(unsafe.Add(a, _consts[121])) = v
		*(*int64)(unsafe.Add(a, _consts[122])) = w
		i = base.I32_trunc_sat_f64_u(u)
		j = 2147483647
		if uint32(i) < uint32(j) {
			k = i
		} else {
			k = j
		}
		b = d + k
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
		*(*int32)(unsafe.Add(a, uint32(b))) = l3
		E = *(*int32)(unsafe.Add(a, _consts[123]))
		c = -72
		e = C
		for {
			l = -1
			if l5 <= e {
				o = l
				p = l
			} else {
				n = d + E + c
				F = *(*int32)(unsafe.Add(a, uint32(n+76)))
				G = *(*int32)(unsafe.Add(a, uint32(n+72)))
				o = G
				p = F
			}
			q = b + c
			*(*int32)(unsafe.Add(a, uint32(q+88))) = p
			*(*int32)(unsafe.Add(a, uint32(q+84))) = o
			r = c + 8
			if r != 0 {
				c = r
				e = e + 1
				continue
			}
			break
			break
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[118])) = 2
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	return
}
func Fn8843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, D, E, F, d, h, n, o, j, p, q, r, b, G, s, i int32
	var k, e, H, I, J, K, L, N, O, f, t, u, v, w, P, Q int32
	var R, x, y, z, g int32
	var S, c, l, A, B float64
	var T int64
	_, _, _ = E, P, Q
	C = l0
	D = l1
	E = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, _consts[124]))
	n = h + 1
	o = n * 24
	j = *(*int32)(unsafe.Add(a, _consts[125]))
	if j < o {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, _consts[126]))
	B = S
e:
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = n
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	x = h*24 + base.I32_trunc_sat_f64_u(B)
	y = 2147483647
	if uint32(x) < uint32(y) {
		goto f
	}
	z = y
g:
	g = R + z
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(C)
	m.G0 = d + 16
	return h
d:
	if j != 0 {
		goto h
	}
	c = float64(8192)
i:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto b
	}
	r = base.I32_trunc_sat_f64_s(c)
j:
	b = r
k:
	if b < o {
		b = b << 1
		goto k
	}
	if uint32(b) < 8193 {
		goto l
	}
	G = Fn10019(m, b, 0)
	a = m.M
	f = G
a:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 195
	t = 2147483647
	if uint32(f) < uint32(t) {
		goto m
	}
	u = t
n:
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(u)
	T = *(*int64)(unsafe.Add(a, uint32(d)+8))
	l = *(*float64)(unsafe.Add(a, uint32(d)))
	A = *(*float64)(unsafe.Add(a, _consts[126]))
	if base.F64_eq(A, float64(0)) != 0 {
		goto c
	}
	v = h * 24
	if v == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, w+base.I32_trunc_sat_f64_u(l), w+base.I32_trunc_sat_f64_u(A), v)
c:
	*(*int64)(unsafe.Add(a, _consts[127])) = T
	P = 0
	*(*float64)(unsafe.Add(a, _consts[126])) = l
	*(*int32)(unsafe.Add(a, _consts[125])) = b
	B = l
	goto e
b:
	if base.F64_lt(c, float64(0)) != 0 {
		goto o
	}
	p = 2147483647
p:
	if base.F64_ne(c, c) != 0 {
		goto q
	}
	q = p
r:
	r = q
	goto j
h:
	c = base.F64_convert_i32_s(j)
	goto i
o:
	p = -2147483648
	goto p
q:
	q = 0
	goto r
l:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[128]))))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[11]))))
	k = s * 12
	e = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	H = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	if uint32(H) <= uint32(e) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12]))) = e + i
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	K = 254
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(e)>>4)))) = uint8(K)
	if i == I {
		f = e
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, N+e, L, i)
	f = e
	goto a
s:
	O = Fn10019(m, i, 0)
	a = m.M
	f = O
	goto a
m:
	u = f
	goto n
f:
	z = x
	goto g
}
func Fn8881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, q, h, i, c, r, s, t, u, j, k, g, f int32
	var l, v, w, x, n, y, z, A int64
	var d, o, B, e float64
	p = m.G0
	b = p - 112
	m.G0 = b
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_s(l1)
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn8877(m, b+96, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto c
	}
	c = base.I32_trunc_sat_f64_s(d)
e:
	if c&-1024 != 55296 {
		f = c
		goto a
	}
	o = base.F64_convert_i32_s(l1 + 1)
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*float64)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(B))))
	if base.F64_lt(o, base.F64_convert_i32_s(t)) == r {
		f = c
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = o
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn8877(m, b+96, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto d
	}
	g = base.I32_trunc_sat_f64_s(e)
f:
	if g&-1024 != 56320 {
		f = c
		goto a
	}
	f = c<<10 + g + -56613888
a:
	m.G0 = b + 112
	return f
b:
	return 0
c:
	if base.F64_lt(d, float64(0)) != 0 {
		goto g
	}
	h = 2147483647
h:
	if base.F64_ne(d, d) != 0 {
		goto i
	}
	i = h
j:
	c = i
	goto e
g:
	h = -2147483648
	goto h
i:
	i = 0
	goto j
d:
	if base.F64_lt(e, float64(0)) != 0 {
		goto k
	}
	j = 2147483647
l:
	if base.F64_ne(e, e) != 0 {
		goto m
	}
	k = j
n:
	g = k
	goto f
k:
	j = -2147483648
	goto l
m:
	k = 0
	goto n
}
func Fn8882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, s, b, O, C, D, P, c, i, Q, R, S, t, T, l, u int32
	var d, U, V, W, X, Y, v, Z, aa, ab, ac, E, n, w, e, ad int32
	var ae, af, ag, ah, f, j, ai, aj, ak, x, al, o, y, g, am, an int32
	var ao, ap, aq, z, ar, as, at, au, k, F, A, G, H, p, I, B int32
	var q, J, K, r int32
	var av, aw, L, ax, ay, az, aA, N, aB, aC int64
	_, _, _, _, _, _ = R, Z, ac, aj, ar, au
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	s = h + l0
	b = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if b != O {
		p = l0
		goto e
	}
	C = b << 3
	D = C + 8
	if uint32(D) < 8193 {
		goto h
	}
	P = m.G0
	c = P - 32
	m.G0 = c
	i = D
f:
	Q = *(*int32)(unsafe.Add(a, _consts[129]))
	if Q != 0 {
		goto i
	}
	Fn10023(m)
	a = m.M
	goto f
e:
	I = h + p
	*(*int32)(unsafe.Add(a, uint32(I))) = b + 1
	if l2 == 0 {
		r = b
		goto b
	}
	if b < 1 {
		r = b
		goto b
	}
	B = p + b<<2 + h + 8
	q = b
j:
	J = B + -4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K&255 <= l2 {
		r = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K
	if 1 < q {
		B = J
		q = q + -1
		goto j
	}
	r = 0
b:
	*(*int32)(unsafe.Add(a, uint32(I+r<<2)+8)) = l1<<8 | l2
	return p
a:
	F = 2147483647
	if uint32(k) < uint32(F) {
		goto k
	}
	A = F
l:
	G = h + A
	H = b<<2 + 8
	if H == 0 {
		goto m
	}
	base.MemoryCopy(m, G, s, H)
m:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = b << 1
	p = A
	goto e
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+15)>>3))+uint32(_consts[128]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[11]))))
	w = E * 12
	e = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[12])))
	ad = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[13])))
	if uint32(ad) <= uint32(e) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[12]))) = e + n
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[14]))
	ag = 254
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(e)>>4)))) = uint8(ag)
	if n == ae {
		k = e
		goto a
	}
	base.MemoryFill(m, h+e, int32(0), n)
	k = e
	goto a
o:
	k = v
	goto a
p:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aa
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ay = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(ay) >> 20)
	ab = *(*int32)(unsafe.Add(a, _consts[132]))
	ac = Fn9991(m, ab, 33555012, c)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 32
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12]))) = d + l
	V = *(*int32)(unsafe.Add(a, _consts[14]))
	W = -2
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(d)>>4)))) = uint8(W)
	if l == 0 {
		v = d
		goto c
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Y+d, X, l)
	v = d
	goto c
i:
	R = 0
	av = *(*int64)(unsafe.Add(a, _consts[133]))
	aw = *(*int64)(unsafe.Add(a, _consts[134]))
	L = av + aw
	ax = Fn10050(m)
	a = m.M
	if L < ax {
		goto r
	}
	*(*int64)(unsafe.Add(a, _consts[133])) = 0
	Fn10051(m, L)
	a = m.M
r:
	if !(uint32(i) < 8193) {
		S = Fn10052(m, i, 0)
		a = m.M
		v = S
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[128]))))
	T = Fn10048(m, t)
	a = m.M
	if T == 0 {
		goto p
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[11]))))
	u = t * 12
	d = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	U = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13])))
	if uint32(U) <= uint32(d) {
		i = l
		goto f
	}
	goto q
n:
	ah = m.G0
	f = ah - 32
	m.G0 = f
	j = n
g:
	ai = *(*int32)(unsafe.Add(a, _consts[129]))
	if ai != 0 {
		goto s
	}
	Fn10023(m)
	a = m.M
	goto g
t:
	k = z
	goto a
u:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = as
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	aC = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(aC) >> 20)
	at = *(*int32)(unsafe.Add(a, _consts[132]))
	au = Fn9991(m, at, 33555012, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = f + 32
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12]))) = g + o
	an = *(*int32)(unsafe.Add(a, _consts[14]))
	ao = -2
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(g)>>4)))) = uint8(ao)
	if o == 0 {
		z = g
		goto d
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aq+g, ap, o)
	z = g
	goto d
s:
	aj = 0
	az = *(*int64)(unsafe.Add(a, _consts[133]))
	aA = *(*int64)(unsafe.Add(a, _consts[134]))
	N = az + aA
	aB = Fn10050(m)
	a = m.M
	if N < aB {
		goto w
	}
	*(*int64)(unsafe.Add(a, _consts[133])) = 0
	Fn10051(m, N)
	a = m.M
w:
	if !(uint32(j) < 8193) {
		ak = Fn10052(m, j, 0)
		a = m.M
		z = ak
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[128]))))
	al = Fn10048(m, x)
	a = m.M
	if al == 0 {
		goto u
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[11]))))
	y = x * 12
	g = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	am = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	if uint32(am) <= uint32(g) {
		j = o
		goto g
	}
	goto v
k:
	A = k
	goto l
}
func Fn8917(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, d, c, w, j, k, x, l, n, y, z, A, B, C, D int32
	var e, E, F, G, f, H, I, o, J, K, L, N, p, q, O, r int32
	var s, P, Q, R, t, S, T, g, U, V, W, h, X, Y, u, Z int32
	var aa, ab int32
	var ac float64
	var ad, ae, af, ag, v int64
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(ac)
	d = i + b
	c = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
b:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l2
	if b == 0 {
		goto a
	}
	N = 0
	p = *(*int32)(unsafe.Add(a, _consts[129]))
	if p == N {
		goto a
	}
	q = int32(uint32(b) >> 4)
	if uint32(b) < uint32(p) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[136]))
	r = int32(uint32(b) >> 5)
	s = O + r&134217472 + r&224
	af = *(*int64)(unsafe.Add(a, uint32(s)))
	ag = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if af&(int64(1)<<(uint(base.I64_extend_i32_u(q))%64))&(ag^-1) == 0 {
		goto h
	}
g:
	P = *(*int32)(unsafe.Add(a, _consts[135]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(b)>>9)))) = uint8(Q)
h:
	R = *(*int32)(unsafe.Add(a, _consts[14]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(R+q))))
	if t == 32 {
		goto a
	}
	if t == 246 {
		goto a
	}
	S = 32
	T = *(*int32)(unsafe.Add(a, _consts[137]))
	g = int32(uint32(b) >> 13)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+g))))
	switch U + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
a:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	return
f:
	*(*int32)(unsafe.Add(a, uint32(i+c)+24)) = l2
	w = 0
	j = *(*int32)(unsafe.Add(a, _consts[129]))
	if j == w {
		goto b
	}
	k = int32(uint32(c) >> 4)
	if uint32(c) < uint32(j) {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, _consts[136]))
	l = int32(uint32(c) >> 5)
	n = x + l&134217472 + l&224
	ad = *(*int64)(unsafe.Add(a, uint32(n)))
	ae = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if ad&(int64(1)<<(uint(base.I64_extend_i32_u(k))%64))&(ae^-1) == 0 {
		goto l
	}
k:
	y = *(*int32)(unsafe.Add(a, _consts[135]))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(c)>>9)))) = uint8(z)
l:
	A = *(*int32)(unsafe.Add(a, _consts[14]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+k))))
	switch B + -246 {
	case 0, 2:
		goto b
	default:
	}
	C = 248
	D = *(*int32)(unsafe.Add(a, _consts[137]))
	e = int32(uint32(c) >> 13)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+e))))
	switch E + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
c:
	goto b
d:
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(c)>>4)))) = uint8(C)
	goto c
n:
	if c&8191 != 0 {
		goto c
	}
	goto d
m:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[138]))
	f = G + e*12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if H&8 == F {
		o = e
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = I
o:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	K = base.I32_rem_u_s(c-o<<13, J)
	if K == 0 {
		goto d
	}
	goto c
e:
	ab = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(b)>>4)))) = uint8(S)
	goto a
j:
	if b&8191 != 0 {
		goto a
	}
	goto e
i:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[138]))
	h = W + g*12
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if X&8 == V {
		u = g
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	u = Y
p:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aa = base.I32_rem_u_s(b-u<<13, Z)
	if aa == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn8973(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, o, f, x, y, S, c, g, T, U, V, p, W, z, q, j int32
	var X, Y, A, Z, aa, ab, ac, B, C, r, k, ad, ae, af, D, ag int32
	var d, h, ah, ai, aj, s, ak, E, t, l, al, am, F, an, ao, ap int32
	var aq, e, G, u, H, I, v, n, b, J, K, L, w, N, O, P int32
	var ar float64
	var as, at, Q, au, av, aw, ax, R, ay, az int64
	_, _, _, _, _, _ = U, Z, ac, ai, an, aq
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = base.I32_trunc_sat_f64_u(ar)
	f = *(*int32)(unsafe.Add(a, uint32(i+o)))
	x = f + 6
	if uint32(x) < 8193 {
		goto g
	}
	y = 195
	S = m.G0
	c = S - 32
	m.G0 = c
	g = x
b:
	T = *(*int32)(unsafe.Add(a, _consts[129]))
	if T != 0 {
		goto h
	}
	Fn10023(m)
	a = m.M
	goto b
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(i+e))) = f
	if f < 1 {
		goto i
	}
	G = 2147483647
	if uint32(o) < uint32(G) {
		goto j
	}
	u = G
k:
	H = 2147483647
	if uint32(e) < uint32(H) {
		goto l
	}
	I = H
m:
	v = u
	n = I
n:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(i+4+v))))
	if 90 < uint32(b) {
		goto o
	}
	if 64 < uint32(b) {
		goto p
	}
	J = b
q:
	w = J
c:
	*(*uint8)(unsafe.Add(a, uint32(i+n)+4)) = uint8(w)
	N = n + 1
	if N < n {
		goto r
	}
	O = N
s:
	P = v + 1
	if P < u+f {
		v = P
		n = O
		goto n
	}
i:
	return
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[128]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[11]))))
	r = B * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	if uint32(ad) <= uint32(k) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12]))) = k + C
	ae = *(*int32)(unsafe.Add(a, _consts[14]))
	af = 195
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(k)>>4)))) = uint8(af)
	e = k
	goto a
u:
	e = A
	goto a
v:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aa
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	av = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(av) >> 20)
	ab = *(*int32)(unsafe.Add(a, _consts[132]))
	ac = Fn9991(m, ab, 33555012, c)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12]))) = j + z
	Y = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(j)>>4)))) = uint8(y)
	A = j
	goto d
h:
	U = 0
	as = *(*int64)(unsafe.Add(a, _consts[133]))
	at = *(*int64)(unsafe.Add(a, _consts[134]))
	Q = as + at
	au = Fn10050(m)
	a = m.M
	if Q < au {
		goto x
	}
	*(*int64)(unsafe.Add(a, _consts[133])) = 0
	Fn10051(m, Q)
	a = m.M
x:
	if !(uint32(g) < 8193) {
		V = Fn10052(m, g, y)
		a = m.M
		A = V
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[128]))))
	W = Fn10048(m, p)
	a = m.M
	if W == 0 {
		goto v
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[11]))))
	q = p * 12
	j = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12])))
	X = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	if uint32(X) <= uint32(j) {
		g = z
		goto b
	}
	goto w
t:
	D = 195
	ag = m.G0
	d = ag - 32
	m.G0 = d
	h = C
e:
	ah = *(*int32)(unsafe.Add(a, _consts[129]))
	if ah != 0 {
		goto y
	}
	Fn10023(m)
	a = m.M
	goto e
z:
	e = F
	goto a
A:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ao
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	az = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(az) >> 20)
	ap = *(*int32)(unsafe.Add(a, _consts[132]))
	aq = Fn9991(m, ap, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = d + 32
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[12]))) = l + E
	am = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(l)>>4)))) = uint8(D)
	F = l
	goto f
y:
	ai = 0
	aw = *(*int64)(unsafe.Add(a, _consts[133]))
	ax = *(*int64)(unsafe.Add(a, _consts[134]))
	R = aw + ax
	ay = Fn10050(m)
	a = m.M
	if R < ay {
		goto C
	}
	*(*int64)(unsafe.Add(a, _consts[133])) = 0
	Fn10051(m, R)
	a = m.M
C:
	if !(uint32(h) < 8193) {
		aj = Fn10052(m, h, D)
		a = m.M
		F = aj
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[128]))))
	ak = Fn10048(m, s)
	a = m.M
	if ak == 0 {
		goto A
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[11]))))
	t = s * 12
	l = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[12])))
	al = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[13])))
	if uint32(al) <= uint32(l) {
		h = E
		goto e
	}
	goto B
j:
	u = o
	goto k
l:
	I = e
	goto m
o:
	if uint32(b) < 192 {
		w = b
		goto c
	}
	if b != 215 {
		goto D
	}
	K = b
E:
	if uint32(b) < 223 {
		goto F
	}
	L = b
G:
	w = L
	goto c
p:
	J = b + 32
	goto q
D:
	K = b + 32
	goto E
F:
	L = K
	goto G
r:
	O = 2147483647
	goto s
}
func Fn8993(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, b, q, r, c, d, e, f, g, s, t int32
	var h float64
	var i, j, k, u, v, w, l, n, x, y, z, A int64
	o = 0
	p = m.G0
	b = p - 160
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	c = Fn10049(m, r, 7)
	a = m.M
	d = q + c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(d))) = 281474976841728
	e = c + 16
	f = 2147483647
	if uint32(e) < uint32(f) {
		goto b
	}
	g = f
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	h = base.F64_convert_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = h
	i = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	Fn9183(m, b+112, b+80, b+64, b+48, 344506837)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = 4662782522793394176
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9183(m, b+112, b+32, b+16, b, 931225541)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 160
	return
b:
	g = e
	goto c
a:
	return
}
func Fn8997(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, e, f, d, r, s, t, g, u, v, w int32
	var x float64
	var h, c, i, j, k, l, n int64
	o = m.G0
	b = o - 64
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p != 51 {
		goto c
	}
	q = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = base.I32_trunc_sat_f64_u(x)
	d = e + f
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == q {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s != 0 {
		goto e
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
a:
	j = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	l = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	u = Fn10151(m, b+16, b)
	a = m.M
	switch u {
	case 0, 2:
		goto f
	default:
	}
	Fn10017(m, 42, 60896)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 60832)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int64)(unsafe.Add(a, uint32(e+t)))
	if c == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		g = b + 48
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	m.G0 = b + 64
	return
b:
	return
}
func Fn9037(m *base.Module, l0 int32) {
	a := m.M
	var V, W, E, n, o, X, Y, g, h, Z, b, i, aa, ab, ac, t int32
	var ad, p, u, c, ae, af, ag, ah, ai, v, aj, ak, al, am, F, q int32
	var w, d, an, ao, ap, aq, ar, e, j, as, at, au, x, av, r, y int32
	var f, aw, ax, ay, az, aA, z, aB, aC, aD, aE, k, aF, aG, aH, G int32
	var A, B, aI, aJ, aK, s, H, I, J, K, C, L, aL, aM, aN, aO int32
	var N, O, P, aP, Q int32
	var aQ, aR, R, aS, aT, aU, aV, S, aW, aX, l, T, U int64
	var aY, D float64
	_, _, _, _, _, _, _, _, _, _ = V, ab, aj, am, at, aB, aE, aG, aI, aM
	V = 0
	W = m.G0
	E = 16
	n = W - E
	m.G0 = n
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, _consts[139]))
	Y = *(*int32)(unsafe.Add(a, uint32(o+X)))
	g = E
g:
	if g*3 < Y<<3+8 {
		g = g << 1
		goto g
	}
	h = g << 2
	if uint32(h) < 8193 {
		goto h
	}
	Z = m.G0
	b = Z - 32
	m.G0 = b
	i = h
d:
	aa = *(*int32)(unsafe.Add(a, _consts[129]))
	if aa != 0 {
		goto i
	}
	Fn10023(m)
	a = m.M
	goto d
a:
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[140])) = k
	if h == aF {
		goto j
	}
	base.MemoryFill(m, o+k, int32(0), h)
j:
	aG = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = g
	aH = *(*int32)(unsafe.Add(a, _consts[139]))
	G = *(*int32)(unsafe.Add(a, uint32(o+aH)))
	if G < 1 {
		goto k
	}
	A = 0
	B = 8
l:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[139]))
	aK = m.G0
	s = aK - 16
	m.G0 = s
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = H + (B + aJ)
	l = *(*int64)(unsafe.Add(a, uint32(I)))
	if 18444492273895866367 < uint64(l) {
		goto m
	}
	D = base.F64_reinterpret_i64(l)
e:
	J = base.I32_trunc_sat_f64_u(D)
	K = 2147483647
	if uint32(J) < uint32(K) {
		goto n
	}
	C = K
o:
	L = (int32(uint32(C)>>16) ^ C) * 2146121005
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(I)+12)))
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[140]))
	aO = *(*int32)(unsafe.Add(a, _consts[141]))
	N = int32(uint32(L)>>15) ^ aL ^ L
p:
	O = N & (aO + -1)
	P = H + aN + O<<2
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	if aP != 0 {
		N = O + 1
		goto p
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = T
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(P))) = A + 1
	m.G0 = s + 16
	Q = A + 1
	if G != Q {
		A = Q
		B = B + 16
		goto l
	}
k:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	m.G0 = n + 16
	return
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>3))+uint32(_consts[128]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[11]))))
	w = F * 12
	d = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[12])))
	an = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[13])))
	if uint32(an) <= uint32(d) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[12]))) = d + q
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[14]))
	aq = 254
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(d)>>4)))) = uint8(aq)
	if q == ao {
		k = d
		goto a
	}
	base.MemoryFill(m, o+d, int32(0), q)
	k = d
	goto a
r:
	k = v
	goto a
s:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ak
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	aT = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aT) >> 20)
	al = *(*int32)(unsafe.Add(a, _consts[132]))
	am = Fn9991(m, al, 33555012, b)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 32
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12]))) = c + p
	af = *(*int32)(unsafe.Add(a, _consts[14]))
	ag = -2
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(c)>>4)))) = uint8(ag)
	if p == 0 {
		v = c
		goto b
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ai+c, ah, p)
	v = c
	goto b
i:
	ab = 0
	aQ = *(*int64)(unsafe.Add(a, _consts[133]))
	aR = *(*int64)(unsafe.Add(a, _consts[134]))
	R = aQ + aR
	aS = Fn10050(m)
	a = m.M
	if R < aS {
		goto u
	}
	*(*int64)(unsafe.Add(a, _consts[133])) = 0
	Fn10051(m, R)
	a = m.M
u:
	if !(uint32(i) < 8193) {
		ac = Fn10052(m, i, 0)
		a = m.M
		v = ac
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[128]))))
	ad = Fn10048(m, t)
	a = m.M
	if ad == 0 {
		goto s
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[11]))))
	u = t * 12
	c = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	ae = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13])))
	if uint32(ae) <= uint32(c) {
		i = p
		goto d
	}
	goto t
q:
	ar = m.G0
	e = ar - 32
	m.G0 = e
	j = q
f:
	as = *(*int32)(unsafe.Add(a, _consts[129]))
	if as != 0 {
		goto v
	}
	Fn10023(m)
	a = m.M
	goto f
w:
	k = z
	goto a
x:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aC
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	aX = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(aX) >> 20)
	aD = *(*int32)(unsafe.Add(a, _consts[132]))
	aE = Fn9991(m, aD, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 32
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12]))) = f + r
	ax = *(*int32)(unsafe.Add(a, _consts[14]))
	ay = -2
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(f)>>4)))) = uint8(ay)
	if r == 0 {
		z = f
		goto c
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aA+f, az, r)
	z = f
	goto c
v:
	at = 0
	aU = *(*int64)(unsafe.Add(a, _consts[133]))
	aV = *(*int64)(unsafe.Add(a, _consts[134]))
	S = aU + aV
	aW = Fn10050(m)
	a = m.M
	if S < aW {
		goto z
	}
	*(*int64)(unsafe.Add(a, _consts[133])) = 0
	Fn10051(m, S)
	a = m.M
z:
	if !(uint32(j) < 8193) {
		au = Fn10052(m, j, 0)
		a = m.M
		z = au
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[128]))))
	av = Fn10048(m, x)
	a = m.M
	if av == 0 {
		goto x
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[11]))))
	y = x * 12
	f = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	if uint32(aw) <= uint32(f) {
		j = r
		goto f
	}
	goto y
m:
	if l&4398046511104 != 0 {
		Fn9998(m, s, l)
		a = m.M
		aY = *(*float64)(unsafe.Add(a, uint32(s)))
		D = aY
		goto e
	}
	D = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
n:
	C = J
	goto o
}
func Fn9039(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, d, c, w, j, k, x, l, n, y, z, A, B, C, D int32
	var e, E, F, G, f, H, I, o, J, K, L, N, p, q, O, r int32
	var s, P, Q, R, t, S, T, g, U, V, W, h, X, Y, u, Z int32
	var aa, ab int32
	var ac float64
	var ad, ae, af, ag, v int64
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(ac)
	d = i + b
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	if b == 0 {
		goto a
	}
	N = 0
	p = *(*int32)(unsafe.Add(a, _consts[129]))
	if p == N {
		goto a
	}
	q = int32(uint32(b) >> 4)
	if uint32(b) < uint32(p) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[136]))
	r = int32(uint32(b) >> 5)
	s = O + r&134217472 + r&224
	af = *(*int64)(unsafe.Add(a, uint32(s)))
	ag = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if af&(int64(1)<<(uint(base.I64_extend_i32_u(q))%64))&(ag^-1) == 0 {
		goto h
	}
g:
	P = *(*int32)(unsafe.Add(a, _consts[135]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(b)>>9)))) = uint8(Q)
h:
	R = *(*int32)(unsafe.Add(a, _consts[14]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(R+q))))
	if t == 32 {
		goto a
	}
	if t == 246 {
		goto a
	}
	S = 32
	T = *(*int32)(unsafe.Add(a, _consts[137]))
	g = int32(uint32(b) >> 13)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+g))))
	switch U + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
a:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	return
f:
	*(*int32)(unsafe.Add(a, uint32(i+c)+24)) = l2
	w = 0
	j = *(*int32)(unsafe.Add(a, _consts[129]))
	if j == w {
		goto b
	}
	k = int32(uint32(c) >> 4)
	if uint32(c) < uint32(j) {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, _consts[136]))
	l = int32(uint32(c) >> 5)
	n = x + l&134217472 + l&224
	ad = *(*int64)(unsafe.Add(a, uint32(n)))
	ae = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if ad&(int64(1)<<(uint(base.I64_extend_i32_u(k))%64))&(ae^-1) == 0 {
		goto l
	}
k:
	y = *(*int32)(unsafe.Add(a, _consts[135]))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(c)>>9)))) = uint8(z)
l:
	A = *(*int32)(unsafe.Add(a, _consts[14]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+k))))
	switch B + -246 {
	case 0, 2:
		goto b
	default:
	}
	C = 248
	D = *(*int32)(unsafe.Add(a, _consts[137]))
	e = int32(uint32(c) >> 13)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+e))))
	switch E + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
c:
	goto b
d:
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(c)>>4)))) = uint8(C)
	goto c
n:
	if c&8191 != 0 {
		goto c
	}
	goto d
m:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[138]))
	f = G + e*12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if H&8 == F {
		o = e
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = I
o:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	K = base.I32_rem_u_s(c-o<<13, J)
	if K == 0 {
		goto d
	}
	goto c
e:
	ab = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(b)>>4)))) = uint8(S)
	goto a
j:
	if b&8191 != 0 {
		goto a
	}
	goto e
i:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[138]))
	h = W + g*12
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if X&8 == V {
		u = g
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	u = Y
p:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aa = base.I32_rem_u_s(b-u<<13, Z)
	if aa == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn9134(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, l, d, z, h, i, e, n, o, p, q, f, j, g, A, r int32
	var c, s, t, B, u, v, C, w, k, D, E int32
	var F, b float64
	var x int64
	y = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = l + base.I32_trunc_sat_f64_u(F)
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = l + z
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	e = i & 31
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(1) << (uint(i) % 32)
	if o < 16 {
		f = y
		goto b
	}
	if 15 < uint32(e) {
		goto d
	}
	b = base.F64_convert_i32_u(int32(5) << (uint(e) % 32))
e:
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto c
	}
	f = base.I32_trunc_sat_f64_s(b)
b:
	j = int32(int64(h) + int64(int32(20)<<(uint(i)%32)))
	if f == 0 {
		goto f
	}
	base.MemoryFill(m, j, int32(0), f)
f:
	if n < 1 {
		goto g
	}
	g = 0
h:
	A = *(*int32)(unsafe.Add(a, uint32(h+g*20)))
	r = A
i:
	c = r & int32(int64(int32(2)<<(uint(e)%32))+int64(int32(-1)))
	if o < 32769 {
		goto j
	}
	s = 2
	t = j + int32(uint32(c)>>(uint(s)%32))*20 + c<<(uint(s)%32)&12
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B != 0 {
		goto a
	}
	u = g + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	k = u
k:
	if k != n {
		g = k
		goto h
	}
g:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = D & 223
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(E)
	return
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
	f = q
	goto b
d:
	b = base.F64_convert_i32_s(int32(10) << (uint(e) % 32))
	goto e
l:
	p = -2147483648
	goto m
n:
	q = 0
	goto o
p:
	w = g + 1
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(w)
	k = w
	goto k
a:
	r = c + 1
	goto i
j:
	v = j + c>>3*20 + c<<1&14
	C = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if C == 0 {
		goto p
	}
	goto a
	goto a
}
func Fn9335(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[142]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[142])) = 1
	d = 4680765585221484544
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn9295(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4645322278144311296
	l = Fn9336(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn9136(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[143]))
	if p != 0 {
		goto c
	}
	q = Fn9337(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn9306(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 87736
a:
	return 0
}
func Fn9368(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[144]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[144])) = 1
	d = 4680773281802878976
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn9295(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4645322278144311296
	l = Fn9369(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn9136(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[143]))
	if p != 0 {
		goto c
	}
	q = Fn9337(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn9306(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 87848
a:
	return 0
}
func Fn9370(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[145]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[145])) = 1
	d = 4680773831558692864
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn9295(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4645322278144311296
	l = Fn9371(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn9136(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[143]))
	if p != 0 {
		goto c
	}
	q = Fn9337(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn9306(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 87856
a:
	return 0
}
func Fn9380(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[146]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[146])) = 1
	d = 4680776580337762304
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn9295(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4645322278144311296
	l = Fn9381(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn9136(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[143]))
	if p != 0 {
		goto c
	}
	q = Fn9337(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn9306(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 87896
a:
	return 0
}
func Fn9382(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[147]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[147])) = 1
	d = 4680777130093576192
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn9295(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4645322278144311296
	l = Fn9383(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn9136(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[143]))
	if p != 0 {
		goto c
	}
	q = Fn9337(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn9306(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 87904
a:
	return 0
}
func Fn9386(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[148]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[148])) = 1
	d = 4680778229605203968
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn9295(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4645322278144311296
	l = Fn9387(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn9136(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[143]))
	if p != 0 {
		goto c
	}
	q = Fn9337(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn9306(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 87920
a:
	return 0
}
func Fn9524(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, j int32
	var k, l, c, n float64
	var o, p, q, r, s, t, d, u, v, w, x, y, z, A, B, C int64
	var D, E int64
	e = m.G0
	b = e - 112
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(k) != 0 {
		goto a
	}
	c = float64(0)
	d = 195
e:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 0 {
		goto b
	}
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(n) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
f:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9329(m, l0, b+16, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	m.G0 = b + 112
	return
a:
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if o&4294967167 != 67 {
		goto g
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
h:
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	l = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = l
	d = t
	goto e
g:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	Fn9072(m, b+96, b+48)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto h
	}
c:
	return
b:
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if u&4294967167 != 67 {
		goto i
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	goto f
i:
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	Fn9072(m, b+64, b+32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn9543(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, R, b, z, l, A, n, u, S, T, U, B, V, C, D int32
	var E, W, o, v, w, p, q, F, c, d, x, j, r, X, e, G float64
	var Y, H, Z, aa, y, k, s, ab, f, I, ac, J, ad, ae, af, g float64
	var K, ag, L, ah, ai, h, t, N float64
	var i, O, P, aj, ak, al, am, an int64
	Q = 0
	E = float64(0)
	R = m.G0
	b = R - 48
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = z + base.I32_trunc_sat_f64_u(W)
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if A < 1 {
		N = E
		goto e
	}
	n = Q
	o = E
	u = z
f:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(S) <= uint32(n) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(T) <= uint32(n) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i = *(*int64)(unsafe.Add(a, uint32(u+U)))
	if i == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	if base.I32_wrap_i64(P) != 1 {
		goto h
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
i:
	v = *(*float64)(unsafe.Add(a, uint32(b)+16))
	w = math.Float64frombits(uint64(0x7ff0000000000000))
	p = base.F64_abs(o)
	if base.F64_eq(p, w) != 0 {
		h = w
		goto a
	}
	q = base.F64_abs(v)
	if base.F64_eq(q, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		h = w
		goto a
	}
	F = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_ne(o, o) != 0 {
		h = F
		goto a
	}
	if base.F64_ne(v, v) != 0 {
		h = F
		goto a
	}
	C = base.F64_gt(q, p)
	if C != 0 {
		goto j
	}
	c = p
k:
	if C != 0 {
		goto l
	}
	d = q
m:
	if base.F64_eq(d, float64(0)) != 0 {
		h = c
		goto a
	}
	if base.F64_eq(base.F64_sub(c, d), c) != 0 {
		h = c
		goto a
	}
	if base.F64_gt(c, float64(9.480751908109176e+153)) == 0 {
		goto n
	}
	x = float64(4.6841138145405905e-170)
	j = base.F64_mul(c, x)
	r = base.F64_mul(d, x)
	X = Fn8646(m, j, j, base.F64_mul(r, r))
	a = m.M
	e = base.F64_sqrt(X)
	G = base.F64_mul(e, e)
	Y = Fn8646(m, e, e, base.F64_neg(G))
	a = m.M
	H = base.F64_mul(j, j)
	Z = Fn8646(m, base.F64_neg(r), r, base.F64_sub(G, H))
	a = m.M
	aa = Fn8646(m, j, j, base.F64_neg(H))
	a = m.M
	t = base.F64_div(base.F64_sub(e, base.F64_div(base.F64_sub(base.F64_add(Y, Z), aa), base.F64_add(e, e))), x)
d:
	D = n + 1
	if A != D {
		n = D
		o = t
		u = u + 8
		goto f
	}
	N = t
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 48
	return
b:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	goto c
g:
	if i&4398046511104 != 0 {
		B = b + 16
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
h:
	am = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	Fn9062(m, b+16, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto i
	}
	return
a:
	t = h
	goto d
j:
	c = q
	goto k
l:
	d = p
	goto m
n:
	if base.F64_lt(d, float64(1.4916681462400413e-154)) != 0 {
		y = float64(4.6841138145405905e-170)
		k = base.F64_div(c, y)
		s = base.F64_div(d, y)
		ab = Fn8646(m, k, k, base.F64_mul(s, s))
		a = m.M
		f = base.F64_sqrt(ab)
		I = base.F64_mul(f, f)
		ac = Fn8646(m, f, f, base.F64_neg(I))
		a = m.M
		J = base.F64_mul(k, k)
		ad = Fn8646(m, base.F64_neg(s), s, base.F64_sub(I, J))
		a = m.M
		ae = Fn8646(m, k, k, base.F64_neg(J))
		a = m.M
		t = base.F64_mul(base.F64_sub(f, base.F64_div(base.F64_sub(base.F64_add(ac, ad), ae), base.F64_add(f, f))), y)
		goto d
	}
	af = Fn8646(m, c, c, base.F64_mul(d, d))
	a = m.M
	g = base.F64_sqrt(af)
	K = base.F64_mul(g, g)
	ag = Fn8646(m, g, g, base.F64_neg(K))
	a = m.M
	L = base.F64_mul(c, c)
	ah = Fn8646(m, base.F64_neg(d), d, base.F64_sub(K, L))
	a = m.M
	ai = Fn8646(m, c, c, base.F64_neg(L))
	a = m.M
	h = base.F64_sub(g, base.F64_div(base.F64_sub(base.F64_add(ag, ah), ai), base.F64_add(g, g)))
	goto a
}
func Fn9647(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, c, d, s int32
	var e, t, u, f, v, w int64
	var x, g, h, i, j float64
	k = m.G0
	b = k - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+48)) < 131073 {
		goto c
	}
	Fn8678(m, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 72 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(x))))
	h = base.F64_convert_i32_u(q)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_eq(h, float64(4))
	if c != 0 {
		goto g
	}
	i = float64(0)
h:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if c != 0 {
		goto d
	}
b:
	m.G0 = b + 2096
	return
a:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn9686(m, l0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
i:
	if base.I32_wrap_i64(f) == 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
e:
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	Fn9872(m, b+32, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+32))
	f = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if f != 1 {
		goto i
	}
	h = g
	goto f
g:
	i = float64(1)
	goto h
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	d = base.I32_trunc_sat_f64_u(g)
	if d == 4 {
		goto k
	}
	j = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	if d != 4 {
		goto b
	}
	goto d
k:
	j = float64(1)
	goto l
}
func Fn9745(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, k, l int32
	var c, n, o, p, q, r, s, d, e, f, t, u int64
	g = m.G0
	a = g - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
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
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	n = *(*int64)(unsafe.Add(b, _consts[149]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = n
	o = *(*int64)(unsafe.Add(b, _consts[150]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = o
	Fn9881(m, a+176, a+96, a+80)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	Fn9878(m, a+160, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	e = 4697488504244928512
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	f = 4697488263726759936
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	Fn9732(m, l0, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
}
func Fn9825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[151])) = 28
	c = -1
a:
	m.G0 = b + 32
	return c
b:
	g = Fn8694(m, l0, b+8)
	a = m.M
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = g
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
	j = Fn8701(m, l0, int32(uint32(l2^h)>>24)&1, l1, int32(uint32(l2)>>12)&i, n&l, n, l2&i, b+4)
	a = m.M
	if j != 0 {
		*(*int32)(unsafe.Add(a, _consts[151])) = j
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = p
	goto a
}
func Fn9841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, d, k, i, A, ag, B, C, ah, l, ai, b, D, n, E, o int32
	var aj, p, F, ak, G, q, r, s, t, H, u, al, v, I, am, J int32
	var w, K, an, f, L, ao, N, ap, O, aq, e, P, j, ar, Q, c int32
	var as, g, R, at, S, T, U, au, h, V, W, av, aw, x, ax, X int32
	var Y, y, z int32
	var Z, aa, ab, ac, ad, ae int64
	af = m.G0
	d = af - 32
	m.G0 = d
	k = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	i = 33554772
	A = 4
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ag == k&255 {
		goto l
	}
	B = A + -1
	if B == 0 {
		C = 0
		goto f
	}
	i = i + 1
	A = B
	goto k
d:
	m.G0 = d + 32
	return z
m:
	l = Fn8672(m, 1160, 4)
	a = m.M
	if l == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(1144))<<5 | 4
	b = l + 16
o:
	if b != 0 {
		goto p
	}
	z = 0
	goto d
q:
	if C != 0 {
		goto m
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = 28
	z = ah
	goto d
f:
	goto q
l:
	C = i
	goto f
p:
	D = 0
	base.MemoryFill(m, b, D, int32(112))
	n = -1
r:
	E = 1
	o = n + E
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n+E))))
	if aj != 0 {
		n = o
		goto r
	}
	if o != 0 {
		goto s
	}
	q = 0
g:
	if q != 0 {
		s = D
		goto t
	}
	if k == 114 {
		goto u
	}
	r = 4
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = r
t:
	t = -1
w:
	H = 1
	u = t + H
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t+H))))
	if al != 0 {
		t = u
		goto w
	}
	if u != 0 {
		goto x
	}
	w = 0
h:
	if w == 0 {
		O = k
		goto y
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	an = m.G0
	f = an - 32
	m.G0 = f
	switch K {
	case 0:
		goto a
	case 1:
		goto a
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = 28
a:
	m.G0 = f + 32
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	O = ap
y:
	if O&255 != 97 {
		U = s
		goto B
	}
	aq = m.G0
	e = aq - 32
	m.G0 = e
	switch int32(2) {
	case 0:
		c = 3
		goto c
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = 28
i:
	c = -1
c:
	m.G0 = e + 32
	if c&1 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c | 1
	as = m.G0
	g = as - 32
	m.G0 = g
	switch int32(3) {
	case 0:
		goto b
	case 1:
		goto b
	case 2:
		goto G
	case 3:
		goto H
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = 28
b:
	m.G0 = g + 32
F:
	T = s | 128
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = T
B:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 120
	if U&8 != 0 {
		goto j
	}
	au = m.G0
	h = au - 32
	m.G0 = h
	V = Fn8694(m, l0, h+8)
	a = m.M
	if V != 0 {
		x = V
		goto e
	}
	W = 59
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if av != 2 {
		x = W
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aw&36 != 0 {
		x = W
		goto e
	}
	X = 1
I:
	m.G0 = h + 32
	if X == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 10
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8
	Y = Fn9838(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	if y == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = b
J:
	*(*int32)(unsafe.Add(a, uint32(Y))) = b
	Fn9839(m)
	a = m.M
	z = b
	goto d
n:
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = 48
	b = ai
	goto o
K:
	q = F
	goto g
s:
	p = 0
L:
	F = l1 + p
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ak == 43 {
		goto K
	}
	G = p + 1
	if o != G {
		p = G
		goto L
	}
	q = 0
	goto g
u:
	r = 8
	goto v
M:
	w = I
	goto h
x:
	v = 0
N:
	I = l1 + v
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if am == 101 {
		goto M
	}
	J = v + 1
	if u != J {
		v = J
		goto N
	}
	w = 0
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + 20
	ao = *(*int32)(unsafe.Add(a, uint32(d+16)))
	N = Fn8695(m, l0, ao&4095)
	a = m.M
	if N != 0 {
		goto O
	}
	goto a
z:
	L = Fn8694(m, l0, f+8)
	a = m.M
	if L != 0 {
		*(*int32)(unsafe.Add(a, _consts[151])) = L
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(f)+16))
	aa = Z & 64
	if Z&16386 == 0 {
		goto P
	}
	if aa == 0 {
		goto a
	}
	goto a
P:
	if aa == 0 {
		goto a
	}
	goto a
O:
	*(*int32)(unsafe.Add(a, _consts[151])) = N
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	ar = *(*int32)(unsafe.Add(a, 0))
	Q = Fn8695(m, l0, ar&4095)
	a = m.M
	if Q != 0 {
		goto Q
	}
	c = 0
	goto c
D:
	P = Fn8694(m, l0, e+8)
	a = m.M
	if P == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = P
	goto i
C:
	c = 0
	goto c
R:
	ab = *(*int64)(unsafe.Add(a, uint32(e)+16))
	ac = ab & 64
	j = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if ab&16386 == 0 {
		goto S
	}
	if ac == 0 {
		goto T
	}
	c = j | 335544320
	goto c
S:
	if ac == 0 {
		goto U
	}
	c = j | 268435456
	goto c
T:
	c = j | 67108864
	goto c
U:
	c = j | 134217728
	goto c
Q:
	*(*int32)(unsafe.Add(a, _consts[151])) = Q
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d + 4
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	S = Fn8695(m, l0, at&4095)
	a = m.M
	if S != 0 {
		goto V
	}
	goto b
G:
	R = Fn8694(m, l0, g+8)
	a = m.M
	if R != 0 {
		*(*int32)(unsafe.Add(a, _consts[151])) = R
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(g)+16))
	ae = ad & 64
	if ad&16386 == 0 {
		goto W
	}
	if ae == 0 {
		goto b
	}
	goto b
W:
	if ae == 0 {
		goto b
	}
	goto b
V:
	*(*int32)(unsafe.Add(a, _consts[151])) = S
	goto b
e:
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = x
	X = ax
	goto I
}
func Fn9870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, e, f, k, l, n, d, o, p int32
	var q, r, s, t, u, v, c, w, x, y, z int64
	var A float64
	_ = p
	g = m.G0
	b = g - 176
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 6 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	Fn9871(m, l0, b+112, b+96, b+80)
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
	o = *(*int32)(unsafe.Add(a, _consts[132]))
	p = Fn9991(m, o, 33554854, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(A)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 10033 <= uint32(f) {
		goto d
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[152])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn9894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, k, l, F, g, c, h, n, o, p, q, r, s, i, G int32
	var d, e, t, u, H, v, f, j, w, x, I, y, z, A, J, K int32
	var L float64
	var N, B, C, O, P, Q, R, S, T, D, U, V, W, X, Y, Z int64
	E = m.G0
	b = E - 96
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(l4)))
	l = k + base.I32_trunc_sat_f64_u(L)
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g = k + F
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	if c < 1 {
		goto a
	}
	h = g
	n = c
e:
	N = *(*int64)(unsafe.Add(a, uint32(h)))
	if N == 0 {
		goto f
	}
	o = n + -1
	if o == 0 {
		goto a
	}
	h = h + 8
	n = o
	goto e
b:
	m.G0 = b + 96
	return
a:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	Fn9895(m, l0, b+80, b+64, b+48, c, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	goto b
f:
	p = 1
	if p < c {
		goto g
	}
	q = p
h:
	r = 0
	s = c << 3
	i = Fn8672(m, s+16, 4)
	a = m.M
	if i == r {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(s)<<5 | 4
	d = i + 16
j:
	e = r
	t = q
k:
	B = *(*int64)(unsafe.Add(a, uint32(g+e)))
	if B == 0 {
		goto l
	}
	C = B
m:
	*(*int64)(unsafe.Add(a, uint32(d+e))) = C
	u = t + -1
	if u != 0 {
		e = e + 8
		t = u
		goto k
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9895(m, l0, b+32, b+16, b, c, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(d+-8)))
	v = int32(1) << (uint(base.I32_wrap_i64(D)) % 32)
	f = d - v
	j = int32(int64(base.I32_wrap_i64(int64(uint64(D)>>5))) + int64(v))
	if 32768 < uint32(j+4) {
		goto n
	}
	w = 32 - base.I32_clz(j+3)
	x = w & 65535 << 2
	I = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(w)&65535)%64))+-4))) = I
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[153]))) = f
o:
	goto b
g:
	q = c
	goto h
i:
	G = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = 48
	d = G
	goto j
l:
	C = -2251799813685248
	goto m
c:
	return
d:
	goto o
n:
	y = 16
	z = 32 - base.I32_clz(int32(uint32(j+65543)>>(uint(y)%32))+-1)
	A = z & 65535 << 2
	J = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(z)&65535)%64))<<(uint(y)%32)+-4))) = J
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[154]))) = f
	goto d
}
func Fn9976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, w, b, x, j, y, z, k, A, e, l, n, o, f, B, p int32
	var q, C, g, h, d, D, E, F, r, s, t, u, v int32
	var c int64
	_ = E
	i = 0
	w = m.G0
	b = w - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = l2
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l2
	x = Fn9977(m, i, l1, b+280, b+80, b+240)
	a = m.M
	if i <= x {
		goto a
	}
	v = -1
b:
	m.G0 = b + 288
	return v
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j & -33
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 80
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	e = z
d:
	l = -1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = n + l | n
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o&8 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o | 32
	p = -1
f:
	if p != 0 {
		g = l
		h = e
		goto g
	}
	q = e
h:
	C = Fn9977(m, l0, l1, b+280, b+80, b+240)
	a = m.M
	g = C
	h = q
g:
	if h == 0 {
		s = g
		goto i
	}
	d = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	if F != 0 {
		goto j
	}
	r = -1
k:
	s = r
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t | j&32
	if t&32 != 0 {
		goto l
	}
	u = s
m:
	v = u
	goto b
c:
	k = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		q = k
		goto h
	}
	e = k
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + B
	p = 0
	goto f
j:
	r = g
	goto k
l:
	u = -1
	goto m
}
func Fn10009(m *base.Module) int32 {
	a := m.M
	var ai, b, J, K, i, L, j, o, aj, ak, p, N, q, r, al, O int32
	var am, P, d, e, an, Q, c, k, R, l, s, ao, ap, t, S, u int32
	var v, aq, T, ar, U, f, n, as, V, at, W, X, w, au, x, av int32
	var Y, aw, ax, ay, Z, az, y, aa, aA, z, g, ab, aB, aC, A, ac int32
	var B, aD, C, ad, aE, ae, D, E, af, F, aF, G, ag, aG, ah, H int32
	var I, aH, aI, aJ, h int32
	_, _, _ = av, aA, aI
	ai = m.G0
	b = ai - 1040
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, _consts[155]))
	if -1 < J {
		h = J
		goto a
	}
	K = 1
	i = 33554792
	Fn9965(m)
	a = m.M
	L = Fn8648(m, i, 61)
	a = m.M
	if L != i {
		goto h
	}
	e = 0
i:
	an = 0
	*(*int32)(unsafe.Add(a, _consts[155])) = 1
	if e == an {
		h = K
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Q == 0 {
		h = K
		goto a
	}
	if Q != 58 {
		c = e
		goto j
	}
	c = e + 1
j:
	k = 33554795
	Fn9965(m)
	a = m.M
	R = Fn8648(m, k, 61)
	a = m.M
	if R != k {
		goto k
	}
	n = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if as == 47 {
		goto m
	}
	V = 33554554
n:
	if n != 0 {
		goto o
	}
	X = 33554562
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	w = 16
	au = m.G0
	x = au - w
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b
	av = Fn9980(m, b+w, 1024, V, b)
	a = m.M
	m.G0 = x + w
	Y = 33554769
	aw = int32(*(*int8)(unsafe.Add(a, _consts[156])))
	ax = Fn8654(m, 33554772, aw, 4)
	a = m.M
	if ax != 0 {
		goto q
	}
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = 28
	g = ay
r:
	if g == 0 {
		goto d
	}
	ab = 4
	aB = Fn9983(m, b+12, 1, ab, g)
	a = m.M
	if aB != ab {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aC != 1718180436 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = 1
s:
	aI = Fn9861(m, g)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[155]))
	h = aJ
a:
	m.G0 = b + 1040
	return h
h:
	j = 0
	o = L - i
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[157]))))
	if aj != 0 {
		d = j
		goto b
	}
	ak = 0
	p = *(*int32)(unsafe.Add(a, _consts[158]))
	if p == ak {
		d = j
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if N == 0 {
		d = j
		goto b
	}
	q = N
	r = p + 4
t:
	al = Fn8653(m, i, q, o)
	a = m.M
	if al != 0 {
		goto u
	}
	O = q + o
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if am == 61 {
		goto v
	}
u:
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if P != 0 {
		q = P
		r = r + 4
		goto t
	}
	d = j
b:
	e = d
	goto i
v:
	d = O + 1
	goto b
k:
	l = 0
	s = R - k
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[159]))))
	if ao != 0 {
		f = l
		goto c
	}
	ap = 0
	t = *(*int32)(unsafe.Add(a, _consts[158]))
	if t == ap {
		f = l
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if S == 0 {
		f = l
		goto c
	}
	u = S
	v = t + 4
w:
	aq = Fn8653(m, k, u, s)
	a = m.M
	if aq != 0 {
		goto x
	}
	T = u + s
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ar == 61 {
		goto y
	}
x:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if U != 0 {
		u = U
		v = v + 4
		goto w
	}
	f = l
c:
	n = f
	goto l
y:
	f = T + 1
	goto c
m:
	V = 33554538
	goto n
o:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if at != 0 {
		goto z
	}
	W = 33554562
A:
	X = W
	goto p
z:
	W = n
	goto A
d:
	A = -1
B:
	ac = 1
	B = A + ac
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+A+ac))))
	if aD != 0 {
		A = B
		goto B
	}
	if B != 0 {
		goto C
	}
	D = 0
e:
	if D != 0 {
		I = 0
		goto D
	}
	E = -1
E:
	af = 1
	F = E + af
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+E+af))))
	if aF != 0 {
		E = F
		goto E
	}
	if F != 0 {
		goto F
	}
	H = 0
f:
	I = base.B2i32(H == 0)
D:
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[155])) = I
	if g == aH {
		h = I
		goto a
	}
	goto s
q:
	Z = 0
	az = Fn9819(m, Y)
	a = m.M
	y = Fn9827(m, b+16, az)
	a = m.M
	if y < Z {
		z = Z
		goto g
	}
	aa = Fn9841(m, y, Y)
	a = m.M
	if aa != 0 {
		z = aa
		goto g
	}
	aA = Fn8676(m, y)
	a = m.M
	z = 0
g:
	g = z
	goto r
G:
	D = ad
	goto e
C:
	C = 0
H:
	ad = c + C
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aE == 44 {
		goto G
	}
	ae = C + 1
	if B != ae {
		C = ae
		goto H
	}
	D = 0
	goto e
I:
	H = ag
	goto f
F:
	G = 0
J:
	ag = c + G
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aG == 47 {
		goto I
	}
	ah = G + 1
	if F != ah {
		G = ah
		goto J
	}
	H = 0
	goto f
}
func Fn10164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, x, y, O, g, i, P, Q, R, q, S, k, r, d, T, U int32
	var V, z, A, B, W, X, l, Y, Z, aa, ab, C, n, s, e, ac int32
	var ad, ae, D, E, F, af, ag, ah, h, j, ai, aj, ak, t, al, o int32
	var u, f, am, an, ao, G, H, I, ap, aq, p, ar, as, at, au, c int32
	var av, aw, ax, v, ay, az, aA, w, aB, aC, J, aD, aE, aF, aG, K int32
	var aH, aI, L, aJ, aK, aL, aM, N, aN, aO int64
	_, _, _, _, _, _ = Q, Y, ab, aj, ar, au
	b = l0
	x = l1 + l2<<3
	y = x + 168
	if uint32(y) < 8193 {
		goto h
	}
	O = m.G0
	g = O - 32
	m.G0 = g
	i = y
e:
	P = *(*int32)(unsafe.Add(a, _consts[129]))
	if P != 0 {
		goto i
	}
	Fn10023(m)
	a = m.M
	goto e
b:
	if c < 1 {
		goto a
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[129]))
	if aw == av {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[137]))
	v = int32(uint32(c) >> 13)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+v))))
	switch ay + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
a:
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aG + c
	*(*int32)(unsafe.Add(a, uint32(K)+116)) = c
	return K
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+175)>>3))+uint32(_consts[128]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[11]))))
	s = C * 12
	e = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[12])))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	if uint32(ac) <= uint32(e) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[12]))) = e + n
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[14]))
	if b == 250 {
		goto m
	}
	D = ad
n:
	if uint32(b) < 196 {
		goto o
	}
	E = D
p:
	if b != 0 {
		goto q
	}
	F = -2
r:
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(e)>>4)))) = uint8(F)
	if b != 0 {
		c = e
		goto b
	}
	if n == 0 {
		c = e
		goto b
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ag+e, af, n)
	c = e
	goto b
s:
	c = l
	goto b
t:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = Z
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	aK = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(aK) >> 20)
	aa = *(*int32)(unsafe.Add(a, _consts[132]))
	ab = Fn9991(m, aa, 33555012, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12]))) = d + k
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[14]))
	if b == 250 {
		goto v
	}
	z = U
w:
	if uint32(b) < 196 {
		goto x
	}
	A = z
y:
	if b != 0 {
		goto z
	}
	B = -2
A:
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(d)>>4)))) = uint8(B)
	if b != 0 {
		l = d
		goto c
	}
	if k == 0 {
		l = d
		goto c
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, X+d, W, k)
	l = d
	goto c
i:
	Q = 0
	aH = *(*int64)(unsafe.Add(a, _consts[133]))
	aI = *(*int64)(unsafe.Add(a, _consts[134]))
	L = aH + aI
	aJ = Fn10050(m)
	a = m.M
	if L < aJ {
		goto B
	}
	*(*int64)(unsafe.Add(a, _consts[133])) = 0
	Fn10051(m, L)
	a = m.M
B:
	if !(uint32(i) < 8193) {
		R = Fn10052(m, i, b)
		a = m.M
		l = R
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[128]))))
	S = Fn10048(m, q)
	a = m.M
	if S == 0 {
		goto t
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[11]))))
	r = q * 12
	d = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	T = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	if uint32(T) <= uint32(d) {
		i = k
		goto e
	}
	goto u
v:
	z = b
	goto w
x:
	A = b
	goto y
z:
	B = A
	goto A
l:
	ah = m.G0
	h = ah - 32
	m.G0 = h
	j = n
f:
	ai = *(*int32)(unsafe.Add(a, _consts[129]))
	if ai != 0 {
		goto C
	}
	Fn10023(m)
	a = m.M
	goto f
m:
	D = b
	goto n
o:
	E = b
	goto p
q:
	F = E
	goto r
D:
	c = p
	goto b
E:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = as
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	aO = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(aO) >> 20)
	at = *(*int32)(unsafe.Add(a, _consts[132]))
	au = Fn9991(m, at, 33555012, h)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 32
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12]))) = f + o
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[14]))
	if b == 250 {
		goto G
	}
	G = an
H:
	if uint32(b) < 196 {
		goto I
	}
	H = G
J:
	if b != 0 {
		goto K
	}
	I = -2
L:
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(f)>>4)))) = uint8(I)
	if b != 0 {
		p = f
		goto d
	}
	if o == 0 {
		p = f
		goto d
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aq+f, ap, o)
	p = f
	goto d
C:
	aj = 0
	aL = *(*int64)(unsafe.Add(a, _consts[133]))
	aM = *(*int64)(unsafe.Add(a, _consts[134]))
	N = aL + aM
	aN = Fn10050(m)
	a = m.M
	if N < aN {
		goto M
	}
	*(*int64)(unsafe.Add(a, _consts[133])) = 0
	Fn10051(m, N)
	a = m.M
M:
	if !(uint32(j) < 8193) {
		ak = Fn10052(m, j, b)
		a = m.M
		p = ak
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[128]))))
	al = Fn10048(m, t)
	a = m.M
	if al == 0 {
		goto E
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[11]))))
	u = t * 12
	f = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	am = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13])))
	if uint32(am) <= uint32(f) {
		j = o
		goto f
	}
	goto F
G:
	G = b
	goto H
I:
	H = b
	goto J
K:
	I = H
	goto L
g:
	aF = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(c)>>4)))) = uint8(b)
	goto a
k:
	if c&8191 != 0 {
		goto a
	}
	goto g
j:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[138]))
	w = aA + v*12
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if aB&8 == az {
		J = v
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	J = aC
N:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	aE = base.I32_rem_u_s(c-J<<13, aD)
	if aE == 0 {
		goto g
	}
	goto a
	goto a
}
