package p320

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p319"
	"unsafe"
)

func Fn118(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, d, o, p, q, e int32
	var f, g, r, s, t, u, v, h, w, x, y, z, A int64
	var B, i, j, C float64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4630685579355357184
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r != g {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_ge(B, float64(39))
	if c != 0 {
		goto f
	}
	i = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if c != 0 {
		goto c
	}
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4633500329122463744
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w != h {
		goto h
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(C, float64(59))
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
e:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	d = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if uint32(d) < 2 {
		goto j
	}
	j = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	if 1 < uint32(d) {
		goto d
	}
	goto c
f:
	i = float64(1)
	goto g
j:
	j = float64(1)
	goto k
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	p = Fn10149(m, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(p < 1)
	goto i
}
func Fn203(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5817336)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+2216))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[3]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2224)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn218(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, d, e, c, f, o, p, q int32
	var r, s float64
	var t, g, u, v, w, h, i, x, y, z, A, j int64
	k = m.G0
	b = k - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d = 2
	Fn9120(m, b+128, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = e + base.I32_trunc_sat_f64_u(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	if f != 0 {
		goto c
	}
	o = Fn10115(m, 243520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(o)
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	Fn9394(m, b+96, b+64, 2201352, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
d:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	i = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9304(m, b+96, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		m.G0 = b + 2192
		return
	}
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
}
func Fn266(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, d, o, p, q, e int32
	var f, g, r, s, t, u, v, h, w, x, y, z, A int64
	var B, i, j, C float64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4631952216750555136
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r != g {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_ge(B, float64(48))
	if c != 0 {
		goto f
	}
	i = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if c != 0 {
		goto c
	}
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4633218854145753088
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w != h {
		goto h
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(C, float64(57))
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
e:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	d = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if uint32(d) < 2 {
		goto j
	}
	j = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	if 1 < uint32(d) {
		goto d
	}
	goto c
f:
	i = float64(1)
	goto g
j:
	j = float64(1)
	goto k
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	p = Fn10149(m, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(p < 1)
	goto i
}
func Fn281(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v int32
	var k, w, x, y, z, l, n, A, B, C, D, E, F int64
	var G, H float64
	o = m.G0
	b = o - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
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
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[5])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	H = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = H
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	Fn10157(m, b+96, b+48, 435528, 4443936)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2176
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(G)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn9162(m, b+80, b+64, 182856, 4443864)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn341(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5817480)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+2232))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[7]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2240)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn408(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, d, o, p, q, e int32
	var f, g, r, s, t, u, v, h, w, x, y, z, A int64
	var B, i, j, C float64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4638777984935788544
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r != g {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_ge(B, float64(130))
	if c != 0 {
		goto f
	}
	i = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if c != 0 {
		goto c
	}
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4638848353679966208
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w != h {
		goto h
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(C, float64(132))
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
e:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	d = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if uint32(d) < 2 {
		goto j
	}
	j = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	if 1 < uint32(d) {
		goto d
	}
	goto c
f:
	i = float64(1)
	goto g
j:
	j = float64(1)
	goto k
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	p = Fn10149(m, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(p < 1)
	goto i
}
func Fn420(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p int32
	var q, r, s, t, u, v, w, x, c, d, e, f, y, z, A, B int64
	var g int64
	h = m.G0
	a = h - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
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
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = r
	Fn10157(m, a+160, a+112, 268120, 3705432)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	Fn10157(m, a+144, a+96, 433096, 3705504)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = x
	Fn9881(m, a+176, a+80, a+64)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	d = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	Fn10157(m, a+128, a+48, 433072, 3705576)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn9870(m, a+128, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		g = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(b, uint32(l0))) = g
		m.G0 = a + 2240
		return
	}
a:
	return
}
func Fn509(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, d, l, n, o, p int32
	var q, r, s, t, u, c, v, w, x, y, z, A int64
	var B float64
	_, _ = j, n
	e = m.G0
	b = e - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(f-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	Fn10157(m, b+176, b+96, 139696, 5284896)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	i = Fn10129(m, b+80, 597280, 4)
	a = m.M
	if i == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 2240
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(l1)
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	d = k + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	B = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = B
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = Fn10113(m, l+7899, l1)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn510(m, l0, b+64, o, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn549(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5814744)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+2088))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[10]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2096)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn595(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5817624)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+1896))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[12]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+1904)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn648(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5814888)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+2840))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[14]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2848)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn656(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, o, p, q int32
	var c, r, s, t, u, v, w, x, y, z, A, B, C, D, E, d int64
	var F float64
	e = m.G0
	b = e - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(f-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 72 {
		goto d
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(F))+12))
	if k == i {
		goto e
	}
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	Fn10157(m, b+144, b+48, 212544, 2979744)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	Fn9881(m, b+112, b+32, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2208
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	Fn10157(m, b+128, b+96, 212544, 6197784)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn9881(m, b+112, b+80, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn8734(m, b+112, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn738(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5815032)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+2344))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[16]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2352)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn786(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5815176)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+2104))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[18]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2112)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn808(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x, y float64
	var z, A, B, C, k, l, n, o, D, E, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if z == 7 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[19])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	y = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = y
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
		*(*int64)(unsafe.Add(a, uint32(l0))) = p
		m.G0 = b + 2160
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(x)
	goto f
c:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn9162(m, b+80, b+48, 451112, 4005600)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn849(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, g, c, d, s, e, f, t, h, i, j, u, v int32
	var w, x float64
	var y, z, A, B, k, l, n, o, C, D, E, F int64
	p = m.G0
	b = p - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[20])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + t
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	x = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = x
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(w)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn9162(m, b+96, b+64, 291720, 3423336)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn877(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5815320)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+2200))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[22]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2208)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn925(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5815464)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+2856))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[24]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2864)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn1045(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, e, q, f, d, r, s, c int32
	var t, g, h float64
	var i, j, u, k, v, w, x, y, z, A, B, C int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	e = p + l1
	t = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = t
	i = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	Fn10157(m, b+80, b+64, 111736, 5163864)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	h = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if j != 1 {
		goto d
	}
	c = base.B2i32(k != 1) | base.F64_ne(g, h)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 2160
	return
c:
	return
d:
	f = base.I32_wrap_i64(k)
	d = base.I32_wrap_i64(j)
	if d&-129 != 67 {
		goto e
	}
	if f&-129 == 67 {
		v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
		w = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
		x = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b))) = x
		y = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
		r = Fn10130(m, b+16, b)
		a = m.M
		c = base.B2i32(r == 0)
		goto a
	}
e:
	if d != f {
		c = 1
		goto a
	}
	if d == 4 {
		z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
		A = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
		C = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
		s = Fn10146(m, b+48, b+32)
		a = m.M
		c = base.B2i32(s != 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(g) != base.I32_trunc_sat_f64_u(h))
	goto a
}
func Fn1082(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5815608)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+2856))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[26]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2864)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn1132(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5815752)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+2856))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[28]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2864)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn1200(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, d, s, f, g, k, l, t, u, v, w, x int64
	var y, b, z, A, B, n, C, e, D, E, o, h, p, q, c, F int32
	var G, r, H, I int32
	var J, i, K float64
	_ = E
	j = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	z = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= A {
		goto c
	}
	f = -2251799813685248
d:
	i = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	g = int64(uint64(f)>>43) & 255
a:
	o = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Fn10106(m, o, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+p))) = o
	q = 4
	Fn9120(m, b+64, q)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(b)+64))
	c = h + base.I32_trunc_sat_f64_u(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	F = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(F)
	G = 519
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(G)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = i
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = k
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	if r != 0 {
		goto e
	}
	H = Fn10115(m, 482248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(H)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn9394(m, b+48, b+16, 2294232, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto f
	}
g:
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 80
	return
b:
	C = m.G0
	e = C - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(e))) = 33554836
	D = *(*int32)(unsafe.Add(a, _consts[29]))
	E = Fn9991(m, D, 33554854, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	d = *(*int64)(unsafe.Add(a, uint32(l1+B)+168))
	if !(18444492273895866367 < uint64(d)) {
		i = base.F64_reinterpret_i64(d)
		g = 1
		goto a
	}
	if d&4398046511104 == 0 {
		f = d
		goto d
	}
	n = b + 48
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	J = *(*float64)(unsafe.Add(a, uint32(b)+48))
	i = J
	g = s
	goto a
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(r)
	goto g
f:
	return
}
func Fn1220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, p, d, c, e, q, r, s, t int32
	var f, g, h, i, j, u, v, w, x, y, z, A, B, C int64
	var D float64
	k = m.G0
	b = k - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, o, 2)
	a = m.M
	c = p + d
	D = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = D
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	e = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	Fn9120(m, b+128, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = Fn10113(m, q+5891, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(r)
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn9217(m, b+80, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2192
	return
b:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto e
}
func Fn1247(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, g, c, d, s, e, f, t, h, i, j, u, v int32
	var w, x float64
	var y, z, A, B, k, l, n, o, C, D, E, F int64
	p = m.G0
	b = p - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[31])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + t
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	x = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = x
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = 4681762292512063488
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(w)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn9162(m, b+96, b+64, 244232, 3328080)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1309(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, e, o, p, q, r, s int32
	var c, f, g, t, d, u, v, h, w, x, y, z, A int64
	var B, C float64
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
	Fn8678(m, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f == c {
		goto d
	}
	if f != 7 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(B) != 0 {
		goto c
	}
d:
	Fn10017(m, 42, 97192)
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
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	e = n + l1
	C = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = C
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	Fn10157(m, b+144, b+80, 6328, 4505712)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn9881(m, b+128, b+64, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = Fn10113(m, q+5066, l1)
	a = m.M
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(r)
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn9898(m, l0, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 2224
	return
}
func Fn1328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v, w float64
	var x, y, z, A, k, l, B, C, D, E, F, G, n int64
	o = m.G0
	b = o - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[32])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	w = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = w
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9876(m, b+80, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 2160
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(v)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn9162(m, b+80, b+64, 872136, 5918784)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1352(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, x, y, z, A, B int64
	var C, D, E int64
	d = m.G0
	b = d - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g != 10 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	Fn9078(m, b+144, b+48)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn8960(m, b+112, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2208
	return
a:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	Fn10157(m, b+128, b+96, 46656, 6251928)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto d
e:
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto f
}
func Fn1478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, f, d, c, r, s, t, u int32
	var e, g, h, i, v, w, j, x, y, z, A, B, k int64
	var C, D, E float64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	f = 3
	d = Fn10114(m, p, f)
	a = m.M
	c = q + d
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = C
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < uint32(f) {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	D = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = D
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = E
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	Fn10157(m, b+96, b+48, 214544, 6101016)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = Fn10113(m, s+8108, d)
	a = m.M
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(t)
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	Fn9870(m, b+64, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn1479(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, d, o, p, q, e int32
	var f, g, r, s, t, u, v, h, w, x, y, z, A int64
	var B, i, j, C float64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4636244710145392640
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r != g {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_ge(B, float64(93))
	if c != 0 {
		goto f
	}
	i = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if c != 0 {
		goto c
	}
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4638918722424143872
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w != h {
		goto h
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(C, float64(134))
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
e:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	d = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if uint32(d) < 2 {
		goto j
	}
	j = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	if 1 < uint32(d) {
		goto d
	}
	goto c
f:
	i = float64(1)
	goto g
j:
	j = float64(1)
	goto k
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	p = Fn10149(m, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(p < 1)
	goto i
}
func Fn1480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, d, o, p, q, e int32
	var f, g, r, s, t, u, v, h, w, x, y, z, A int64
	var B, i, j, C float64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4633359591634108416
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r != g {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_ge(B, float64(58))
	if c != 0 {
		goto f
	}
	i = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if c != 0 {
		goto c
	}
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4636174341401214976
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w != h {
		goto h
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(C, float64(92))
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
e:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	d = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if uint32(d) < 2 {
		goto j
	}
	j = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	if 1 < uint32(d) {
		goto d
	}
	goto c
f:
	i = float64(1)
	goto g
j:
	j = float64(1)
	goto k
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	p = Fn10149(m, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(p < 1)
	goto i
}
func Fn1659(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, c, r, s, t int32
	var u, d, e, v float64
	var f, g, h, w, i, x, y, j, k, l, z, A, B int64
	n = m.G0
	b = n - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	c = q + l1
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = u
	f = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	Fn9906(m, l0, b+64, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(i+-1) {
		goto e
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = float64(0)
	if base.F64_gt(d, e)|base.F64_lt(d, e) != 1 {
		goto a
	}
d:
	m.G0 = b + 2208
	return
b:
	return
a:
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = v
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	k = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	Fn9906(m, b+96, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto d
e:
	if i == 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	s = Fn10003(m, b+32)
	a = m.M
	if s != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn1766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l int32
	var n, o float64
	var p, e, q, d, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D, E int64
	f = m.G0
	b = f - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	c = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = n
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	o = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = o
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	Fn10157(m, b+160, b+112, 466152, 4201728)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	r = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn9933(m, b+128, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2256
	return
a:
	return
c:
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto d
}
func Fn1904(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, h, c, d, e, u, f, g, v, i, j, k, w int32
	var x int32
	var l, y, z, A, n, o, p, B, C, D int64
	var q, E, F float64
	r = m.G0
	b = r - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	q = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = q
	if l == 7 {
		goto e
	}
	e = h
f:
	if e == 0 {
		f = h
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = u
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[33])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	i = c + v
	j = g & 65535
	k = j << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	E = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = E
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	F = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = F
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
e:
	e = base.I32_trunc_sat_f64_u(q)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	Fn9162(m, b+64, b+48, 280040, 3584976)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1920(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, d, r int32
	var c, e, s, t, u, v, w, x, y, f, z, A, B int64
	var g, h, C, D, E float64
	i = m.G0
	b = i - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+96)) < 131073 {
		goto d
	}
	Fn8678(m, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(e+-1) {
		goto e
	}
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) == 1 {
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	d = q + l1
	E = *(*float64)(unsafe.Add(a, uint32(d)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = E
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn10157(m, b+64, b, 590296, 4533000)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2144
	return
a:
	return
b:
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	Fn10157(m, l0, b+32, 590296, 4532856)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto g
	}
	C = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(C) == 0 {
		goto c
	}
g:
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	Fn10157(m, b+80, b+16, 590296, 4532928)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+80))
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(l0))) = D
	goto f
e:
	if e == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	l = Fn10003(m, b+48)
	a = m.M
	if l == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn1927(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, e, c, f, n, o, p, q, d, r, s int32
	var t, u, g, h, v float64
	var w, x, y, z, i, A, B, C, D, E int64
	j = m.G0
	b = j - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = e + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = t
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(f) & 255
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn10157(m, b+96, b+48, 710344, 5629272)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o != 72 {
		goto d
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+96))
	p = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(u))))
	h = base.F64_convert_i32_u(p)
e:
	d = base.F64_eq(h, float64(0))
c:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	if f&255 != 0 {
		goto f
	}
	Fn10017(m, 42, 96824)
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
g:
	if base.I32_wrap_i64(i) != 1 {
		d = 0
		goto c
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(g) == 0)
	goto c
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn9872(m, b+80, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+80))
	i = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if i != 1 {
		goto g
	}
	h = g
	goto e
f:
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9166(m, b+64, b+16, 3152, b, 5629344, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2176
	return
}
func Fn2007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, d, o, p, q, e int32
	var f, g, r, s, t, u, v, h, w, x, y, z, A int64
	var B, i, j, C float64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4631952216750555136
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r != g {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_ge(B, float64(48))
	if c != 0 {
		goto f
	}
	i = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if c != 0 {
		goto c
	}
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4633218854145753088
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w != h {
		goto h
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(C, float64(57))
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
e:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	d = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if uint32(d) < 2 {
		goto j
	}
	j = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	if 1 < uint32(d) {
		goto d
	}
	goto c
f:
	i = float64(1)
	goto g
j:
	j = float64(1)
	goto k
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	p = Fn10149(m, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(p < 1)
	goto i
}
func Fn2157(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, i, j, k, l, n, c int32
	var o, p, q, r, s, d, t, u, e, v, w, x, y, z, A int64
	var B, C, D float64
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
	Fn8678(m, a+160)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	o = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = p
	Fn10157(m, a+144, a+80, 128040, 4653456)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	Fn10157(m, a+128, a+64, 128016, 4653528)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+136))
	if s != 1 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = 1
	B = *(*float64)(unsafe.Add(b, uint32(a)+128))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = base.F64_add(B, float64(1))
e:
	v = *(*int64)(unsafe.Add(b, uint32(a)+152))
	if v != 1 {
		goto c
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if w != 1 {
		goto c
	}
	C = *(*float64)(unsafe.Add(b, uint32(a)+144))
	D = *(*float64)(unsafe.Add(b, uint32(a)+112))
	c = base.F64_gt(C, D)
f:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = a + 2208
	return
a:
	return
d:
	d = 1
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	t = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	e = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	Fn9558(m, a+112, a+48, a+32)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto e
c:
	x = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
	l = Fn10149(m, a+16, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = base.B2i32(l == 1)
	goto f
}
func Fn2160(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o, p int32
	var c, e, f, q, r, s, t, u, v, w, x, y, z int64
	var A, B float64
	g = m.G0
	b = g - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+176)) < 131073 {
		goto c
	}
	Fn8678(m, b+176)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = j + l1
	A = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	B = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = B
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	Fn9876(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+136))
	switch l + -11 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn10157(m, l0, b, 293344, 5909856)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b + 2224
	return
a:
	return
d:
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn8796(m, l0, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	Fn8760(m, l0, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2209(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, e, q, f, d, r, s, c int32
	var t, g, h float64
	var i, j, u, k, v, w, x, y, z, A, B, C int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	e = p + l1
	t = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = t
	i = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	Fn10157(m, b+80, b+64, 111736, 5071776)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	h = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if j != 1 {
		goto d
	}
	c = base.B2i32(k != 1) | base.F64_ne(g, h)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 2160
	return
c:
	return
d:
	f = base.I32_wrap_i64(k)
	d = base.I32_wrap_i64(j)
	if d&-129 != 67 {
		goto e
	}
	if f&-129 == 67 {
		v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
		w = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
		x = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b))) = x
		y = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
		r = Fn10130(m, b+16, b)
		a = m.M
		c = base.B2i32(r == 0)
		goto a
	}
e:
	if d != f {
		c = 1
		goto a
	}
	if d == 4 {
		z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
		A = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
		C = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
		s = Fn10146(m, b+48, b+32)
		a = m.M
		c = base.B2i32(s != 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(g) != base.I32_trunc_sat_f64_u(h))
	goto a
}
func Fn2355(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, d, r, s int32
	var c, i, j, t, u, v, w, k, l, x, y, e, f int64
	var z, A, g, h float64
	n = m.G0
	b = n - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	d = q + l1
	z = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	A = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = A
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	Fn9876(m, b+144, b+80, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	Fn9940(m, b+112, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if e == 0 {
		goto d
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if e != 7 {
		h = g
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(g) != 0 {
		h = g
		f = e
		goto c
	}
d:
	h = float64(0)
	f = 7
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2240
	return
a:
	return
}
func Fn2571(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q int32
	var d, r, s, e, t, u, v, w, x, c, y, z int64
	var f, A, g, h, i float64
	j = m.G0
	b = j - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+80)) < 131073 {
		goto c
	}
	Fn8678(m, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Fn10157(m, b+64, b+48, 80, 4531416)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = int64(*(*uint32)(unsafe.Add(a, uint32(b)+72)))
	if e == 6 {
		goto e
	}
	if e == 6 {
		goto f
	}
	f = float64(0)
g:
	c = 2
	g = f
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	if 1 < uint64(c+-1) {
		goto i
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto b
	}
d:
	m.G0 = b + 2128
	return
a:
	return
e:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, l0, b+32, 80, 4531488)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	Fn10157(m, b+64, b+16, 368, 4531560)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	A = *(*float64)(unsafe.Add(a, uint32(b)+64))
	c = x
	g = A
	goto h
f:
	f = float64(1)
	goto g
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4676843077489393664
	goto d
i:
	if c == 0 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	q = Fn10003(m, b)
	a = m.M
	if q != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn2747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v, w float64
	var x, y, z, A, k, l, B, C, D, E, F, G, n int64
	o = m.G0
	b = o - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[38])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	w = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = w
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9876(m, b+80, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 2160
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(v)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn9162(m, b+80, b+64, 872176, 5924040)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn2761(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, h, c, d, e, u, f, g, v, i, j, k, w int32
	var x int32
	var l, y, z, A, n, o, p, B, C, D int64
	var q, E, F float64
	r = m.G0
	b = r - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	q = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = q
	if l == 7 {
		goto e
	}
	e = h
f:
	if e == 0 {
		f = h
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = u
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[39])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	i = c + v
	j = g & 65535
	k = j << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	E = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = E
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	F = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = F
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
e:
	e = base.I32_trunc_sat_f64_u(q)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	Fn9162(m, b+64, b+48, 289792, 3279336)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn2790(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5817768)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+1912))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[41]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+1920)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn2838(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5815896)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+2856))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[43]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2864)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn2850(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, f, q, r, d, e, g, s int32
	var c, h, t, u, v, w, i, x, j, y, z int64
	var A float64
	k = m.G0
	b = k - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if h == c {
		goto d
	}
	if h != 7 {
		goto c
	}
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(A) != 0 {
		goto c
	}
d:
	Fn10017(m, 42, 96968)
	a = m.M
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
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10157(m, b+128, b+32, 227976, 2957568)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	d = Fn10049(m, r, 72)
	a = m.M
	e = q + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	g = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + g
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10109(m, d, f, b+g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn9100(m, b+112, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4687503942232309760
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4687509439790448640
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	Fn10143(m, l0, 3, b+48)
	a = m.M
	m.G0 = b + 2192
	return
}
func Fn2886(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5816040)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+2440))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[46]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2448)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn2986(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5816184)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+2200))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[22]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2208)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn3058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, f, e, d, p, q, g, r, s, t int32
	var u, v, w float64
	var h, i, x, j, c, k, y, z, A int64
	l = m.G0
	b = l - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, l1, 2)
	a = m.M
	d = f + e
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = u
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	v = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = v
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(f+p)))
	g = f + q
	x = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	w = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = w
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = Fn10113(m, r+6882, e)
	a = m.M
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(s)
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn3059(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5816328)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+1928))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[50]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+1936)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn3106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v, w float64
	var x, y, z, A, k, l, B, C, D, E, F, G, n int64
	o = m.G0
	b = o - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[51])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	w = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = w
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9876(m, b+80, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 2160
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(v)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn9162(m, b+80, b+64, 872088, 5918208)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3126(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, t, c, d, u, e, v, f, g, w, h, i, j int32
	var x, y int32
	var z, k, A float64
	var l, B, n, C, D, E, o, p, F, G int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	z = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = z
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn9907(m, b+80, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	k = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = k
	if n == 7 {
		goto e
	}
	e = 0
f:
	if e == 0 {
		f = t
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = v
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[52])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	h = c + w
	i = g & 65535
	j = i << 3
	C = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	A = *(*float64)(unsafe.Add(a, uint32(h+j+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = A
d:
	o = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9881(m, l0, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2160
		return
	}
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(k)
	goto f
c:
	D = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn9162(m, b+64, b+32, 306640, 3538464)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3251(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var k, a, l, n, e, d, o, p, f, q, r int32
	var s, t float64
	var g, u, h, i, c, j, v, w, x, y, z, A, B, C, D int64
	k = m.G0
	a = k - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	d = e + l1
	s = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = s
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5830368)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + p
	t = *(*float64)(unsafe.Add(b, uint32(f)+4088))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	h = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	j = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	v = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+160, a+96, a+80, a+64, a+48)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn3561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, f, e, d, p, q, g, r, s, t int32
	var u, v, w float64
	var h, i, x, j, c, k, y, z, A int64
	l = m.G0
	b = l - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, l1, 2)
	a = m.M
	d = f + e
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = u
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	v = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = v
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(f+p)))
	g = f + q
	x = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	w = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = w
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = Fn10113(m, r+6884, e)
	a = m.M
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(s)
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn3563(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5817912)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+2072))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[55]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2080)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn3579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n, o int32
	var p float64
	var e, q, c, f, g, r, s, t, u, v, w, x, y, z, A, B int64
	var C int64
	h = m.G0
	b = h - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	d = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = p
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	Fn10157(m, b+176, b+112, 6328, 2933016)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	g = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	Fn9933(m, b+160, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2256
	return
a:
	return
c:
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto d
}
func Fn3857(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, d, l, n, o, p, q, c int32
	var r, s, t, u, v, w, x, y, z, A, B, e, C, D int64
	var E, f, g float64
	h = m.G0
	a = h - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+176)) < 131073 {
		goto b
	}
	Fn8678(m, a+176)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	d = k + l1
	r = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = r
	E = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = E
	s = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	Fn10157(m, a+144, a+80, 594632, 4757496)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	Fn10157(m, a+128, a+64, 183536, 4757568)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	Fn10157(m, a+112, a+48, 111736, 4757640)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	Fn9886(m, a+96, a+32, a+16)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+104))
	if 1 < uint64(e+-1) {
		goto d
	}
	f = *(*float64)(unsafe.Add(b, uint32(a)+96))
	g = float64(0)
	c = base.F64_gt(f, g) | base.F64_lt(f, g) ^ 1
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = a + 2224
	return
a:
	return
d:
	if base.B2i32(e == 0) != 0 {
		c = 1
		goto c
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	q = Fn10003(m, a)
	b = m.M
	c = base.B2i32(q == 0)
	goto c
}
func Fn3959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, k, l, n, c, d, o, p, q, r, s int32
	var e, f, g, h, t, u, i, v, w, x, y, z, A int64
	var B, C float64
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
	Fn8678(m, b+112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = n + c
	B = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = B
	f = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	g = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	Fn9888(m, b+80, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+80))
	i = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = C
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = Fn10113(m, q+330, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(r)
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == p {
		goto e
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2160
	return
b:
	return
e:
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn3993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, f, e, d, p, q, g, r, s, t int32
	var u, v, w float64
	var h, i, x, j, c, k, y, z, A int64
	l = m.G0
	b = l - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, l1, 2)
	a = m.M
	d = f + e
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = u
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	v = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = v
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(f+p)))
	g = f + q
	x = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	w = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = w
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = Fn10113(m, r+6894, e)
	a = m.M
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(s)
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn4072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, c, d, o, e, p, q, r, s, t int32
	var u float64
	var f, g, h, i, v, w, x, y, z, A, B, C, D int64
	j = m.G0
	b = j - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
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
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = n + c
	u = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = u
	f = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	p = Fn10113(m, e+388, o)
	a = m.M
	q = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(p)
	Fn10056(m, c)
	a = m.M
	r = Fn10113(m, e+389, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(r)
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	h = 4683573188163010560
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn9183(m, b+80, b+64, b+48, b+32, -1561142076)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2176
	return
b:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto e
}
func Fn4161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, f, e, d, p, q, g, r, s, t int32
	var u, v, w float64
	var h, i, x, j, c, k, y, z, A int64
	l = m.G0
	b = l - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, l1, 2)
	a = m.M
	d = f + e
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = u
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	v = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = v
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(f+p)))
	g = f + q
	x = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	w = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = w
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = Fn10113(m, r+6896, e)
	a = m.M
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(s)
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn4377(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, h, c, d, e, u, f, g, v, i, j, k, w int32
	var x int32
	var l, y, z, A, n, o, p, B, C, D int64
	var q, E, F float64
	r = m.G0
	b = r - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	q = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = q
	if l == 7 {
		goto e
	}
	e = h
f:
	if e == 0 {
		f = h
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = u
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[56])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	i = c + v
	j = g & 65535
	k = j << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	E = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = E
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	F = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = F
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
e:
	e = base.I32_trunc_sat_f64_u(q)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	Fn9162(m, b+64, b+48, 290408, 3291504)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn4423(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, f, q, r, g int32
	var c, h, s, t, u, v, w, x, y, z, A, B int64
	var e, i, j, d float64
	k = m.G0
	b = k - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+112)) < 131073 {
		goto d
	}
	Fn8678(m, b+112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(h+-1) {
		goto e
	}
	e = float64(0)
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(i, e)|base.F64_lt(i, e) == 1 {
		goto b
	}
	d = e
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2160
	return
a:
	return
b:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	Fn10157(m, b+96, b+48, 97528, 3267384)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	f = Fn10129(m, b+32, 104368, 18)
	a = m.M
	if f != 0 {
		g = f
		goto f
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	Fn10157(m, b+80, b+16, 97528, 3267456)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	r = Fn10129(m, b, 104392, 18)
	a = m.M
	g = r
f:
	d = base.F64_convert_i32_s(g)
	goto c
e:
	j = float64(0)
	if h == 0 {
		d = j
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	o = Fn10003(m, b+64)
	a = m.M
	if o == 0 {
		d = j
		goto c
	}
	goto b
	goto b
}
func Fn4478(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v int32
	var k, w, x, y, z, l, n, A, B, C, D, E, F int64
	var G, H float64
	o = m.G0
	b = o - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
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
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[57])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	H = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = H
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	Fn10157(m, b+96, b+48, 442024, 4004160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2176
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(G)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn9162(m, b+80, b+64, 441472, 4004088)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var n, o, p, q, c, r, s, t, u, v, w, x, y, z, A, B int64
	var C, D, E int64
	var d, e float64
	f = m.G0
	b = f - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	Fn9886(m, b+144, b+112, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(c+-1) {
		goto e
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+144))
	e = float64(0)
	if base.F64_gt(d, e)|base.F64_lt(d, e) == 1 {
		goto b
	}
d:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn9901(m, b+128, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
f:
	m.G0 = b + 2208
	return
a:
	return
b:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	Fn9900(m, l0, b+64, b+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto f
e:
	if c == 0 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	j = Fn10003(m, b+80)
	a = m.M
	if j == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn4642(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, g, c, d, s, e, f, t, h, i, j, u, v int32
	var w, x float64
	var y, z, A, B, k, l, n, o, C, D, E, F int64
	p = m.G0
	b = p - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[58])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + t
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	x = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = x
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = 4681474770221400064
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(w)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn9162(m, b+96, b+64, 244232, 3328224)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn4669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, f, e, d, p, q, g, r, s, t int32
	var u, v, w float64
	var h, i, x, j, c, k, y, z, A int64
	l = m.G0
	b = l - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, l1, 2)
	a = m.M
	d = f + e
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = u
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	v = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = v
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(f+p)))
	g = f + q
	x = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	w = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = w
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = Fn10113(m, r+6888, e)
	a = m.M
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(s)
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn4712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, f, e, d, p, q, g, r, s, t int32
	var u, v, w float64
	var h, i, x, j, c, k, y, z, A int64
	l = m.G0
	b = l - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, l1, 2)
	a = m.M
	d = f + e
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = u
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	v = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = v
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(f+p)))
	g = f + q
	x = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	w = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = w
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = Fn10113(m, r+6890, e)
	a = m.M
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(s)
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn4713(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5816472)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+1944))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[60]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+1952)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn4863(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, g, c, d, p, e, f, q, h, i, j, r, s int32
	var t, u, v, w float64
	var x, y, z, A, B, k, C, D, E, F, G int64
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
	Fn8678(m, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 7 {
		goto f
	}
	d = g
g:
	if d == 0 {
		e = g
		goto h
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = p
h:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[61])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + q
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	v = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = v
i:
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	C = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	if y != 1 {
		goto d
	}
	if k != 1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	w = *(*float64)(unsafe.Add(a, uint32(b)+64))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(u, w)
e:
	m.G0 = b + 2128
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(t)
	goto g
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	Fn9162(m, b+48, b+32, 262312, 2988960)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto i
d:
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9558(m, l0, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4897(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5816616)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+2824))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[63]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2832)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn5000(m *base.Module, l0 int32) {
	a := m.M
	var o, b, p, q, r, e, f, c, g, h, s, t int32
	var i, j, d, k, u, l, n, v, w, x int64
	var y, z float64
	o = m.G0
	b = o - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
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
	i = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	Fn8869(m, b+144, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+144))
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	e = 3
	Fn9120(m, l0, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = f + base.I32_trunc_sat_f64_u(z)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(u)
	g = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(g)
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	h = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	if h != 0 {
		goto c
	}
	s = Fn10115(m, 664736)
	a = m.M
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(s)
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn9394(m, b+144, b+16, 2421600, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	m.G0 = b + 2208
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto d
}
func Fn5020(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, d, o, p, q, e int32
	var f, g, r, s, t, u, v, h, w, x, y, z, A int64
	var B, i, j, C float64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4633359591634108416
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r != g {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_ge(B, float64(58))
	if c != 0 {
		goto f
	}
	i = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if c != 0 {
		goto c
	}
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4639059459912499200
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w != h {
		goto h
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(C, float64(138))
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
e:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	d = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if uint32(d) < 2 {
		goto j
	}
	j = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	if 1 < uint32(d) {
		goto d
	}
	goto c
f:
	i = float64(1)
	goto g
j:
	j = float64(1)
	goto k
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	p = Fn10149(m, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(p < 1)
	goto i
}
func Fn5046(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, e, f, l, n, g, o, p, q, r int32
	var s, t float64
	var h, u, v, w, x, c, y, z, A, B, d, C, D, E, F int64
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
	Fn8678(m, a+240)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	f = e + l1
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	n = *(*int32)(unsafe.Add(b, uint32(e+l)))
	g = e + n
	s = *(*float64)(unsafe.Add(b, uint32(g)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = s
	h = int64(*(*uint8)(unsafe.Add(b, uint32(g)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	u = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+208, a+112, 485432, 4424280)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	v = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = v
	t = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = t
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = x
	Fn10157(m, a+176, a+96, 511200, 4424352)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	y = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	Fn9870(m, a+160, a+80, a+64, a+48)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	C = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = F
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 2288
		return
	}
a:
	return
}
func Fn5079(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, g, c, d, s, e, f, t, h, i, j, u, v int32
	var w, x float64
	var y, z, A, B, k, l, n, o, C, D, E, F int64
	p = m.G0
	b = p - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[65])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + t
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	x = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = x
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = 4681747998860902400
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(w)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn9162(m, b+96, b+64, 244232, 3328152)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn5215(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, h, c, d, e, u, f, g, v, i, j, k, w int32
	var x int32
	var l, y, z, A, n, o, p, B, C, D int64
	var q, E, F float64
	r = m.G0
	b = r - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	q = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = q
	if l == 7 {
		goto e
	}
	e = h
f:
	if e == 0 {
		f = h
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = u
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[66])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	i = c + v
	j = g & 65535
	k = j << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	E = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = E
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	F = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = F
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
e:
	e = base.I32_trunc_sat_f64_u(q)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	Fn9162(m, b+64, b+48, 289792, 3279480)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn5365(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, g, c, d, s, e, f, t, h, i, j, u, v int32
	var w, x float64
	var y, z, A, B, k, l, n, o, C, D, E, F int64
	p = m.G0
	b = p - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[67])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + t
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	x = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = x
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = 4681583072116736000
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(w)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn9162(m, b+96, b+64, 244232, 3328296)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn5405(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l, n, o, p int32
	var q, d, e float64
	var f, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	g = m.G0
	a = g - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[0]))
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
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	c = j + l1
	q = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = q
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	r = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	Fn10157(m, a+144, a+96, 139696, 4882848)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9870(m, a+128, a+80, a+64, a+48)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	Fn10157(m, a+112, a+32, 139696, 4882920)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	o = Fn10129(m, a+16, 263232, 7)
	b = m.M
	if o != 0 {
		e = float64(1)
		goto c
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	p = Fn10129(m, a, 645296, 7)
	b = m.M
	if p != 0 {
		goto d
	}
	d = float64(0)
e:
	e = d
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = e
	m.G0 = a + 2224
	return
a:
	return
d:
	d = float64(1)
	goto e
}
func Fn5485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var f, a, g, h, i, j, k, l, n, o, p int32
	var c, d, q, r, s, t, u, v, w, x, y, z, e int64
	var A float64
	f = m.G0
	a = f - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+144)) < 131073 {
		goto b
	}
	Fn8678(m, a+144)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto d
	}
	A = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto c
	}
d:
	q = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	Fn10157(m, a+128, a+64, 214592, 4445088)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = t
	j = *(*int32)(unsafe.Add(b, uint32(a)+136))
	Fn10157(m, a+112, a+48, 127048, 4445520)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	Fn5486(m, a+96, l1, a+32)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	Fn9166(m, a+80, a+16, 127048, a, 4445592, 1)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		e = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
		*(*int64)(unsafe.Add(b, uint32(l0))) = e
		m.G0 = a + 2192
		return
	}
a:
	return
e:
	Fn10017(m, 42, 96824)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn5489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var f, a, g, h, i, j, k, l, n, o, p int32
	var c, d, q, r, s, t, u, v, w, x, y, z, e int64
	var A float64
	f = m.G0
	a = f - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+144)) < 131073 {
		goto b
	}
	Fn8678(m, a+144)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto d
	}
	A = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto c
	}
d:
	q = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	Fn10157(m, a+128, a+64, 214592, 4445664)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = t
	j = *(*int32)(unsafe.Add(b, uint32(a)+136))
	Fn10157(m, a+112, a+48, 127032, 4445736)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	Fn5486(m, a+96, l1, a+32)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	Fn9166(m, a+80, a+16, 127032, a, 4445808, 1)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		e = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
		*(*int64)(unsafe.Add(b, uint32(l0))) = e
		m.G0 = a + 2192
		return
	}
a:
	return
e:
	Fn10017(m, 42, 96824)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn5573(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, d, o, p, q, e int32
	var f, g, r, s, t, u, v, h, w, x, y, z, A int64
	var B, i, j, C float64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4628855992006737920
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r != g {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_ge(B, float64(29))
	if c != 0 {
		goto f
	}
	i = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if c != 0 {
		goto c
	}
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4629841154425225216
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w != h {
		goto h
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(C, float64(33))
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
e:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	d = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if uint32(d) < 2 {
		goto j
	}
	j = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	if 1 < uint32(d) {
		goto d
	}
	goto c
f:
	i = float64(1)
	goto g
j:
	j = float64(1)
	goto k
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	p = Fn10149(m, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(p < 1)
	goto i
}
func Fn5575(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, d, o, p, q, e int32
	var f, g, r, s, t, u, v, h, w, x, y, z, A int64
	var B, i, j, C float64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4627448617123184640
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r != g {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_ge(B, float64(24))
	if c != 0 {
		goto f
	}
	i = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if c != 0 {
		goto c
	}
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4627730092099895296
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w != h {
		goto h
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(C, float64(25))
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
e:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	d = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if uint32(d) < 2 {
		goto j
	}
	j = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	if 1 < uint32(d) {
		goto d
	}
	goto c
f:
	i = float64(1)
	goto g
j:
	j = float64(1)
	goto k
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	p = Fn10149(m, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(p < 1)
	goto i
}
func Fn5636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, f, d, c, q, r, s, t int32
	var e, g, h, i, u, v, j, w, x, y, z, A, k int64
	var B, C, D float64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	f = 3
	d = Fn10114(m, l1, f)
	a = m.M
	c = p + d
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = B
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < uint32(f) {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	C = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = C
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	D = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = D
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	Fn10157(m, b+96, b+48, 214544, 5273376)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = Fn10113(m, r+8103, d)
	a = m.M
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(s)
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	Fn9870(m, b+64, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn5681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l, n, o int32
	var p, q float64
	var d, e, f, r, s, t, u, v, w, x, y, z, A, B, C int64
	g = m.G0
	a = g - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(h-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	c = j + l1
	p = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = p
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[68]))))
	q = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	r = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	s = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	t = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	u = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = s
	Fn9876(m, a+176, a+112, a+96, a+80, a+64)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	Fn10157(m, a+160, a+48, 633880, 5859960)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y
	Fn5677(m, a+144, l1, a+32)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = B
	C = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	Fn5678(m, l0, a+16, a)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn5705(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, n, o, p, q int32
	var e, f, d, g, h, c, r, s, t, u, v, i int64
	j = m.G0
	a = j - 2304
	m.G0 = a
	if 33030144 <= uint32(a+256) {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+256)) < 131073 {
		goto a
	}
	Fn8678(m, a+256)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	e = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	g = 7
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	Fn9121(m, a+240, a+112, a+96, a+80)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[8]))
	p = Fn10113(m, o+8341, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = base.F64_convert_i32_u(p)
	h = 6
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	r = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a))) = v
	Fn5560(m, a+128, a+64, l1, a+48, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		i = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = i
		*(*int64)(unsafe.Add(b, uint32(l0))) = i
		m.G0 = a + 2304
		return
	}
b:
	return
}
func Fn5864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o, p int32
	var d, e, q, r, s, t, u, v, w, f, x, y, z, A, B, g int64
	var C, D float64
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
	Fn8678(m, b+160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = k + l1
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l != 5 {
		goto d
	}
	C = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = C
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn10157(m, b+128, b+48, 639584, 4816824)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn9870(m, b+112, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2208
	return
a:
	return
d:
	D = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = D
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn9901(m, b+112, b+96, b+80, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5940(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, p, q, r, s, t, u int32
	var v, w float64
	var d, x, y, z, e, A, B, C, D, E, f int64
	g = m.G0
	b = g - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+128)) < 131073 {
		goto c
	}
	Fn8678(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = j + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = v
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	k = Fn10129(m, b+48, 127608, 1)
	a = m.M
	if k != 0 {
		goto f
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	l = Fn10129(m, b+32, 127592, 1)
	a = m.M
	if l != 0 {
		goto g
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	if base.I32_wrap_i64(e) != 0 {
		goto d
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.I32_trunc_sat_f64_u(w) != 0 {
		goto d
	}
	Fn5922(m, b+96, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	Fn5925(m, b+80, l1, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	Fn10015(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2176
	return
e:
	Fn10056(m, l1)
	a = m.M
	goto b
d:
	Fn5922(m, b+64, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693142856334835712
	goto e
g:
	Fn5922(m, b+96, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4663679724281659392
	goto e
f:
	Fn5922(m, b+96, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5961(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, c, l, n, o, p, q, r, s int32
	var t float64
	var d, e, u, v, w, f, g, x, y, z, A, B, C int64
	h = m.G0
	a = h - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+176)) < 131073 {
		goto b
	}
	Fn8678(m, a+176)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	c = k + l1
	t = *(*float64)(unsafe.Add(b, uint32(c)+472))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = base.F64_convert_i32_u(l1)
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+480)))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	u = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	l = Fn10129(m, a+80, 45632, 1)
	b = m.M
	if l != 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	n = Fn10129(m, a+64, 125264, 1)
	b = m.M
	if n == 0 {
		goto d
	}
c:
	Fn5922(m, a+128, l1)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	g = 4689163929912344576
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	Fn5923(m, l0, l1, a+48, a+32)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2224
		return
	}
a:
	return
d:
	Fn5922(m, a+144, l1)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	Fn5925(m, a+96, l1, a+16)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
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
func Fn5963(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, c, l, n, o, p, q, r, s int32
	var t float64
	var d, e, u, v, w, f, g, x, y, z, A, B, C int64
	h = m.G0
	a = h - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+176)) < 131073 {
		goto b
	}
	Fn8678(m, a+176)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	c = k + l1
	t = *(*float64)(unsafe.Add(b, uint32(c)+472))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = base.F64_convert_i32_u(l1)
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+480)))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	u = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	l = Fn10129(m, a+80, 45632, 1)
	b = m.M
	if l != 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	n = Fn10129(m, a+64, 25632, 1)
	b = m.M
	if n == 0 {
		goto d
	}
c:
	Fn5922(m, a+128, l1)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	g = 4689163929912344576
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	Fn5923(m, l0, l1, a+48, a+32)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2224
		return
	}
a:
	return
d:
	Fn5922(m, a+144, l1)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	Fn5925(m, a+96, l1, a+16)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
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
func Fn5974(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, d, o, p, q, e int32
	var f, g, r, s, t, u, v, h, w, x, y, z, A int64
	var B, i, j, C float64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4631952216750555136
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r != g {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_ge(B, float64(48))
	if c != 0 {
		goto f
	}
	i = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if c != 0 {
		goto c
	}
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4632937379169042432
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w != h {
		goto h
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(C, float64(55))
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
e:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	d = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if uint32(d) < 2 {
		goto j
	}
	j = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	if 1 < uint32(d) {
		goto d
	}
	goto c
f:
	i = float64(1)
	goto g
j:
	j = float64(1)
	goto k
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	p = Fn10149(m, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(p < 1)
	goto i
}
func Fn6059(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l, n int32
	var o, p, q, c, r, s, t, u, v, w, x, y, z, A int64
	var B, C, D float64
	_, _ = h, k
	e = m.G0
	b = e - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(f-(b+240)) < 131073 {
		goto a
	}
	Fn8678(m, b+240)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	d = i + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	B = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = B
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	C = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = C
	q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	D = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = D
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = Fn10113(m, j+7589, l1)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn6055(m, l0, b+112, l, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2288
		return
	}
b:
	return
}
func Fn6147(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, n, f, o, p int32
	var c, q, r, s, t, u, v, w, x, y, z, A, B int64
	var d, g float64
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
	Fn8678(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	Fn10157(m, b+112, b+80, 139696, 4883424)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	e = Fn10129(m, b+64, 624264, 12)
	a = m.M
	if e != 0 {
		f = e
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	Fn10157(m, l0, b+48, 139696, 4883496)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	n = Fn10129(m, b+32, 624280, 12)
	a = m.M
	f = n
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	d = base.F64_convert_i32_s(f)
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	g = float64(0)
	if base.F64_gt(d, g)|base.F64_lt(d, g) != 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	Fn10157(m, b+96, b+16, 139696, 4883568)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	p = Fn10129(m, b, 624016, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(p)
d:
	m.G0 = b + 2176
	return
a:
	return
}
func Fn6178(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5816760)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+1816))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[71]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+1824)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn6657(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, d, o, p, q, e int32
	var f, g, r, s, t, u, v, h, w, x, y, z, A int64
	var B, i, j, C float64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4631952216750555136
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r != g {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_ge(B, float64(48))
	if c != 0 {
		goto f
	}
	i = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if c != 0 {
		goto c
	}
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4632937379169042432
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w != h {
		goto h
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(C, float64(55))
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
e:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	d = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if uint32(d) < 2 {
		goto j
	}
	j = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	if 1 < uint32(d) {
		goto d
	}
	goto c
f:
	i = float64(1)
	goto g
j:
	j = float64(1)
	goto k
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	p = Fn10149(m, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(p < 1)
	goto i
}
func Fn6941(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, g, c, h, d, s, e, f, t, i, j, k, u int32
	var v, w, x int32
	var l, y, z, A, B, C, n, D, E, F, G, H int64
	var o, I float64
	p = m.G0
	b = p - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	h = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	o = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	if l == 7 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[72])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + t
	j = f & 65535
	k = j << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	I = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = I
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = Fn10113(m, v+2337, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(w)
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(o)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	Fn9162(m, b+64, b+48, 307864, 3554880)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn6974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p int32
	var c, q, r, d, s, t, u, v, w, x, y, z, A, B, e int64
	var f, g float64
	h = m.G0
	a = h - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+160)) < 131073 {
		goto d
	}
	Fn8678(m, a+160)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	q = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	Fn10157(m, a+144, a+80, 593160, 6089712)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+152))
	if 1 < uint64(d+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(b, uint32(a)+144))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto b
	}
c:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(l0))) = e
	m.G0 = a + 2208
	return
a:
	return
b:
	u = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	Fn10157(m, a+128, a+48, 183536, 6089784)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn10157(m, a+112, a+32, 111736, 6089856)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn9887(m, a+96, a+16, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
e:
	if d == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	l = Fn10003(m, a+64)
	b = m.M
	if l == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn7005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, c, d, k, l, n, o, e, p, q int32
	var r, s float64
	var f, t, g, u, v, w, x, y, z, A, B, C, D, E, F, G int64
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
	Fn8678(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	r = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = r
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+144, b+96, 468616, 4232328)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c+l)))
	o = *(*int32)(unsafe.Add(a, uint32(c+n)))
	e = c + o
	s = *(*float64)(unsafe.Add(a, uint32(e)+8))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = s
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2224
	return
a:
	return
c:
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto d
}
func Fn7083(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, g, c, d, s, e, f, t, h, i, j, u, v int32
	var w, x float64
	var y, z, A, B, k, l, n, o, C, D, E, F int64
	p = m.G0
	b = p - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[73])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + t
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	x = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = x
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = 4683955818209476608
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(w)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn9162(m, b+96, b+64, 244232, 2960664)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn7204(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, g, c, d, s, e, f, t, h, i, j, u, v int32
	var w, x float64
	var y, z, A, B, k, l, n, o, C, D, E, F int64
	p = m.G0
	b = p - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[74])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + t
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	x = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = x
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = 4682032222616682496
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(w)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn9162(m, b+96, b+64, 245008, 3347880)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn7210(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p int32
	var q, r, s, t, u, v, w, x, c, d, e, f, y, z, A, B int64
	var g int64
	h = m.G0
	a = h - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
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
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = r
	Fn10157(m, a+160, a+112, 268120, 3705648)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	Fn10157(m, a+144, a+96, 433096, 3705720)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = x
	Fn9881(m, a+176, a+80, a+64)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	d = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	Fn10157(m, a+128, a+48, 433072, 3705792)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn9870(m, a+128, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		g = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(b, uint32(l0))) = g
		m.G0 = a + 2240
		return
	}
a:
	return
}
func Fn7302(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, h, c, d, e, u, f, g, v, i, j, k, w int32
	var x int32
	var l, y, z, A, n, o, p, B, C, D int64
	var q, E, F float64
	r = m.G0
	b = r - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	q = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = q
	if l == 7 {
		goto e
	}
	e = h
f:
	if e == 0 {
		f = h
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = u
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[75])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	i = c + v
	j = g & 65535
	k = j << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	E = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = E
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	F = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = F
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
e:
	e = base.I32_trunc_sat_f64_u(q)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	Fn9162(m, b+64, b+48, 308600, 3617808)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn7387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v, w float64
	var x, y, z, A, k, l, B, C, D, E, F, G, n int64
	o = m.G0
	b = o - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[76])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	w = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = w
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9876(m, b+80, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 2160
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(v)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn9162(m, b+80, b+64, 872224, 5924256)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn7402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var i, b, j, k, l, n, e, o, d, p int32
	var q, f float64
	var c, g, r, s, t, u, v, w, x, h, y, z, A, B, C, D int64
	i = m.G0
	b = i - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+176)) < 131073 {
		goto a
	}
	Fn8678(m, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	e = n + l1
	q = *(*float64)(unsafe.Add(a, uint32(e)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn9933(m, b+128, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+128))
	h = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if h != 1 {
		goto d
	}
	d = base.F64_eq(f, float64(0))
c:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(d)
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
b:
	return
d:
	if base.I32_wrap_i64(h) != 1 {
		d = l
		goto c
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(f) == 0)
	goto c
e:
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn7460(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, d, o, p, q, e int32
	var f, g, r, s, t, u, v, h, w, x, y, z, A int64
	var B, i, j, C float64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4638496509959077888
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r != g {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_ge(B, float64(125))
	if c != 0 {
		goto f
	}
	i = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if c != 0 {
		goto c
	}
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4638813169307877376
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w != h {
		goto h
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(C, float64(131))
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
e:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	d = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if uint32(d) < 2 {
		goto j
	}
	j = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	if 1 < uint32(d) {
		goto d
	}
	goto c
f:
	i = float64(1)
	goto g
j:
	j = float64(1)
	goto k
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	p = Fn10149(m, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(p < 1)
	goto i
}
func Fn7473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var e, b, f, g, h, i int32
	var c, d, j, k, l, n, o, p, q, r, s, t, u, v, w, x int64
	var y, z, A, B, C, D, E, F int64
	e = m.G0
	b = e - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(f-(b+208)) < 131073 {
		goto a
	}
	Fn8678(m, b+208)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	d = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn7474(m, b+192, l1, b+160, b+144, b+128, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2256
	return
b:
	return
c:
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto d
}
func Fn7509(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5816904)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+1832))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[77])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[78]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+1840)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn7531(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, k, d, c, l, n, e, o, p, q int32
	var r, s, t, u, f, v, w, x, y, z, A, B, C, D int64
	var E float64
	g = m.G0
	a = g - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[0]))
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
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	Fn10157(m, a+176, a+96, 430584, 4160328)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	Fn10157(m, a+160, a+80, 98832, 4160400)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9120(m, a+144, 2)
	b = m.M
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	E = *(*float64)(unsafe.Add(b, uint32(a)+144))
	c = d + base.I32_trunc_sat_f64_u(E)
	l = 7
	*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(l)
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = 0
	n = 1
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(n)
	e = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[79])))
	if e != 0 {
		goto c
	}
	o = Fn10115(m, 462608)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(o)
	f = 72
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	Fn9394(m, a+112, a+64, 2277384, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	y = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(e)
	goto d
}
func Fn7566(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5817048)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+2936))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[81]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2944)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn7704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v, w float64
	var x, y, z, A, k, l, B, C, D, E, F, G, n int64
	o = m.G0
	b = o - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[82])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	w = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = w
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9876(m, b+80, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 2160
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(v)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn9162(m, b+80, b+64, 692520, 5924472)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn7716(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, d, o, p, q, e int32
	var f, g, r, s, t, u, v, h, w, x, y, z, A int64
	var B, i, j, C float64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4633359591634108416
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r != g {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_ge(B, float64(58))
	if c != 0 {
		goto f
	}
	i = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if c != 0 {
		goto c
	}
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4638918722424143872
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w != h {
		goto h
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(C, float64(134))
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
e:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	d = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if uint32(d) < 2 {
		goto j
	}
	j = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	if 1 < uint32(d) {
		goto d
	}
	goto c
f:
	i = float64(1)
	goto g
j:
	j = float64(1)
	goto k
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	p = Fn10149(m, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(p < 1)
	goto i
}
func Fn7772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, d, o, p, q, e int32
	var f, g, r, s, t, u, v, h, w, x, y, z, A int64
	var B, i, j, C float64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4638285403726544896
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r != g {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_ge(B, float64(122))
	if c != 0 {
		goto f
	}
	i = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if c != 0 {
		goto c
	}
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4638426141214900224
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w != h {
		goto h
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(C, float64(124))
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
e:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	d = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if uint32(d) < 2 {
		goto j
	}
	j = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	if 1 < uint32(d) {
		goto d
	}
	goto c
f:
	i = float64(1)
	goto g
j:
	j = float64(1)
	goto k
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	p = Fn10149(m, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(p < 1)
	goto i
}
func Fn7783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, d, e, p, q, r int32
	var f, s, t, u, v, w, x, y, z int64
	var g, h, i, j, c, k float64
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
	Fn8678(m, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(f+-1) {
		goto e
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = float64(0)
	d = base.F64_gt(g, h) | base.F64_lt(g, h)
	if d != 0 {
		goto d
	}
	if d != 0 {
		goto f
	}
	i = float64(1)
g:
	c = i
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	k = float64(0)
	if base.F64_gt(c, k)|base.F64_lt(c, k) != 0 {
		goto h
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	r = Fn10129(m, b, 127608, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(r)
h:
	m.G0 = b + 2128
	return
c:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	Fn9919(m, b+64, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	q = Fn10129(m, b+16, 460432, 1)
	a = m.M
	c = base.F64_convert_i32_s(q)
	goto a
e:
	if base.B2i32(f == 0) == 0 {
		goto i
	}
	c = float64(1)
	goto a
f:
	i = float64(0)
	goto g
i:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	e = Fn10003(m, b+48)
	a = m.M
	if e != 0 {
		goto d
	}
	if e != 0 {
		goto j
	}
	j = float64(1)
k:
	c = j
	goto a
j:
	j = float64(0)
	goto k
}
func Fn7826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, r, d, s, i, j, h, e, t, u, v, w, c int32
	var k, x, f, y, z int32
	var A, l, B, C, D, n, g, E, F, G, H, I, J, K, L, N int64
	var O, P float64
	o = m.G0
	b = o - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+192)) < 131073 {
		goto a
	}
	Fn8678(m, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	d = r + l1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	O = *(*float64)(unsafe.Add(a, uint32(d)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	s = 2
	i = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[83]))))
	h = i * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	if uint32(t) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84]))) = e + j
	u = *(*int32)(unsafe.Add(a, _consts[86]))
	v = 72
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(e)>>4)))) = uint8(v)
	c = e
d:
	k = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	f = x + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	P = *(*float64)(unsafe.Add(a, uint32(d)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = P
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	Fn10109(m, c, 0, b+96)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	Fn10109(m, c, 1, b+80)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(c)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn9870(m, b+144, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto e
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
f:
	m.G0 = b + 2240
	return
b:
	return
c:
	w = Fn10019(m, j, 72)
	a = m.M
	c = w
	goto d
e:
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto f
}
func Fn7957(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, d, o, p, q, e int32
	var f, g, r, s, t, u, v, h, w, x, y, z, A int64
	var B, i, j, C float64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4636033603912859648
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r != g {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_ge(B, float64(90))
	if c != 0 {
		goto f
	}
	i = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if c != 0 {
		goto c
	}
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4636174341401214976
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w != h {
		goto h
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(C, float64(92))
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
e:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	d = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if uint32(d) < 2 {
		goto j
	}
	j = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	if 1 < uint32(d) {
		goto d
	}
	goto c
f:
	i = float64(1)
	goto g
j:
	j = float64(1)
	goto k
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	p = Fn10149(m, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(p < 1)
	goto i
}
func Fn7978(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, f, d, h, g, q, r, s, i, c, t, u, j int32
	var v, w int32
	var e, k, l, x, y, z, A, B int64
	var C, D float64
	n = m.G0
	b = n - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, l1, 1)
	a = m.M
	h = f + d
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = C
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	q = Fn10113(m, g+4078, d)
	a = m.M
	r = Fn10113(m, g+4079, d)
	a = m.M
	s = Fn10113(m, g+4081, d)
	a = m.M
	i = 3
	Fn9120(m, b+64, i)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(b)+64))
	c = f + base.I32_trunc_sat_f64_u(D)
	t = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	u = 1542
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(u)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(s)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	if j != 0 {
		goto d
	}
	v = Fn10115(m, 483912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(v)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9394(m, b+32, b+16, 2295384, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
e:
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2128
	return
b:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	goto e
}
func Fn8032(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q int32
	var r, s, d, t, u, v, w, c, x, y, z, A, B int64
	var e, f, g, h float64
	i = m.G0
	b = i - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+96)) < 131073 {
		goto d
	}
	Fn8678(m, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
d:
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	Fn8030(m, b+80, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 1 < uint64(d+-1) {
		goto g
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+80))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) != 1 {
		goto c
	}
e:
	c = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	if 1 < uint64(c+-1) {
		goto h
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+80))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) != 1 {
		goto a
	}
f:
	m.G0 = b + 2144
	return
b:
	return
c:
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn8031(m, b+80, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto e
g:
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	n = Fn10003(m, b+48)
	a = m.M
	if n != 0 {
		goto e
	}
	goto c
a:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	q = Fn10129(m, b, 6344, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(q)
	goto f
h:
	if c == 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	p = Fn10003(m, b+16)
	a = m.M
	if p != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn8137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var i, b, j, k, l, n, e, o, d, p int32
	var q, f float64
	var c, g, r, s, t, u, v, w, x, h, y, z, A, B, C, D int64
	i = m.G0
	b = i - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+176)) < 131073 {
		goto a
	}
	Fn8678(m, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	e = n + l1
	q = *(*float64)(unsafe.Add(a, uint32(e)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn9933(m, b+128, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+128))
	h = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if h != 1 {
		goto d
	}
	d = base.F64_eq(f, float64(0))
c:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(d ^ 1)
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
b:
	return
d:
	if base.I32_wrap_i64(h) != 1 {
		d = l
		goto c
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(f) == 0)
	goto c
e:
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn8154(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, e, d, k, f, l, n, o, p, q int32
	var r, s float64
	var g, t, u, v, w, x, y, z, A, c, B, C, D, E int64
	h = m.G0
	a = h - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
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
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	d = e + l1
	r = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + k
	t = int64(*(*uint8)(unsafe.Add(b, uint32(f)+3456)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = t
	s = *(*float64)(unsafe.Add(b, uint32(f)+3448))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = s
	u = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	Fn10157(m, a+176, a+96, 721928, 5831232)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = w
	Fn10157(m, a+160, a+80, 722080, 5831304)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	Fn10157(m, a+144, a+64, 710072, 5831376)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	Fn9551(m, a+128, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn8266(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, f, e, n, o, c, p, q int32
	var r, s, t float64
	var g, u, d, h, i, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	a = j - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = f + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = r
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5817192)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	c = f + o
	s = *(*float64)(unsafe.Add(b, uint32(c)+2360))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = s
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[88])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[89]))))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2368)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn9876(m, a+144, a+96, a+80, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn8383(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, c, d, o, f, p, q, r, g, s, t int32
	var h, u, v float64
	var e, w, i, x, j, y, z, A, B, C, D, E, F, G int64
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
	Fn8678(m, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	f = c + o
	h = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = h
	e = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	Fn10157(m, b+160, b+96, 503584, 4418952)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c+q)))
	g = c + r
	u = *(*float64)(unsafe.Add(a, uint32(g)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = u
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	Fn10157(m, b+128, b+80, 504096, 4419024)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = v
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn8384(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn8387(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, c, d, o, f, p, q, r, g, s, t int32
	var h, u, v float64
	var e, w, i, x, j, y, z, A, B, C, D, E, F, G int64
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
	Fn8678(m, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	f = c + o
	h = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = h
	e = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	Fn10157(m, b+160, b+96, 482192, 4422480)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c+q)))
	g = c + r
	u = *(*float64)(unsafe.Add(a, uint32(g)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = u
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	Fn10157(m, b+128, b+80, 504096, 4422552)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = v
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn8384(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn8427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, d, r int32
	var c, e, s, t, u, v, w, x, y, f, z, A, B int64
	var g, h, C, D, E float64
	i = m.G0
	b = i - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+96)) < 131073 {
		goto d
	}
	Fn8678(m, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(e+-1) {
		goto e
	}
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) == 1 {
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	d = q + l1
	E = *(*float64)(unsafe.Add(a, uint32(d)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = E
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn10157(m, b+64, b, 590280, 4533432)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2144
	return
a:
	return
b:
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	Fn10157(m, l0, b+32, 590280, 4533288)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto g
	}
	C = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(C) == 0 {
		goto c
	}
g:
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	Fn10157(m, b+80, b+16, 590280, 4533360)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+80))
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(l0))) = D
	goto f
e:
	if e == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	l = Fn10003(m, b+48)
	a = m.M
	if l == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn8443(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var k, a, l, n, e, d, o, p, f, q, r int32
	var s, t float64
	var g, u, h, i, c, j, v, w, x, y, z, A, B, C, D int64
	k = m.G0
	a = k - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	d = e + l1
	s = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = s
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	Fn10157(m, a+192, a+112, 721656, 5836128)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + p
	t = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[90])))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = t
	h = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	j = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[91]))))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	v = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn9876(m, a+160, a+96, a+80, a+64, a+48)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn8455(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, e, q, f, d, r, s, c int32
	var t, g, h float64
	var i, j, u, k, v, w, x, y, z, A, B, C int64
	l = m.G0
	b = l - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	e = p + l1
	t = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = t
	i = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	Fn10157(m, b+80, b+64, 265936, 5031600)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	h = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if j != 1 {
		goto d
	}
	c = base.B2i32(k != 1) | base.F64_ne(g, h)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 2160
	return
c:
	return
d:
	f = base.I32_wrap_i64(k)
	d = base.I32_wrap_i64(j)
	if d&-129 != 67 {
		goto e
	}
	if f&-129 == 67 {
		v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
		w = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
		x = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b))) = x
		y = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
		r = Fn10130(m, b+16, b)
		a = m.M
		c = base.B2i32(r == 0)
		goto a
	}
e:
	if d != f {
		c = 1
		goto a
	}
	if d == 4 {
		z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
		A = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
		C = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
		s = Fn10146(m, b+48, b+32)
		a = m.M
		c = base.B2i32(s != 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(g) != base.I32_trunc_sat_f64_u(h))
	goto a
}
func Fn8526(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, d, r int32
	var c, e, s, t, u, v, w, x, y, f, z, A, B int64
	var g, h, C, D, E float64
	i = m.G0
	b = i - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+96)) < 131073 {
		goto d
	}
	Fn8678(m, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(e+-1) {
		goto e
	}
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) == 1 {
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	d = q + l1
	E = *(*float64)(unsafe.Add(a, uint32(d)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = E
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn10157(m, b+64, b, 590264, 4533216)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2144
	return
a:
	return
b:
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	Fn10157(m, l0, b+32, 590264, 4533072)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto g
	}
	C = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(C) == 0 {
		goto c
	}
g:
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	Fn10157(m, b+80, b+16, 590264, 4533144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+80))
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(l0))) = D
	goto f
e:
	if e == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	l = Fn10003(m, b+48)
	a = m.M
	if l == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn8617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, f, c, e, q, g, r, s, t int32
	var h, d, i, u, v, w, x, y, z, A, j, B, C int64
	var k, D, E float64
	l = m.G0
	b = l - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	c = f + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = k
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_extend_i32_u(e)
	if e == p {
		goto c
	}
	if e != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + q
	D = *(*float64)(unsafe.Add(a, uint32(g)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = D
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn9870(m, b+112, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9891(m, b+80, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+80))
	j = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = E
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto e
	}
	Fn10056(m, l1)
	a = m.M
e:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2208
	return
a:
	return
c:
	Fn10017(m, 42, 97192)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8731(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, t, o, R, S, T, j, g, U, c, u, V, p, v, q int32
	var w, W, X, Y, e, k, Z, d, x, aa, r, y, s, z, ab, ac int32
	var ad, f int32
	var A, B, C, D, l, E, ae, F, G, n, H, af, I float64
	var J, K, ag, ah, ai, aj, ak, al, am, an, ao, ap, L, h, aq, ar int64
	var as, N, at, au, O, i, av, aw, ax, P int64
	_, _ = V, aa
	Q = m.G0
	b = Q - 112
	m.G0 = b
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K != 1 {
		goto j
	}
	if J != 1 {
		goto a
	}
	if base.F64_ne(A, B) != 0 {
		goto a
	}
d:
	I = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 112
	return
a:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T != 1 {
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	j = b + 96
	g = b + 16
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	L = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
	if L == 1 {
		goto l
	}
	C = float64(0)
m:
	*(*float64)(unsafe.Add(a, uint32(j))) = C
	if L != 1 {
		goto n
	}
	D = *(*float64)(unsafe.Add(a, uint32(g)))
	h = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	aq = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = as
	u = Fn10151(m, c+16, c)
	a = m.M
	if u != 2 {
		e = u
		goto b
	}
	V = base.B2i32(base.I32_wrap_i64(h) == 2)
	if base.I32_wrap_i64(h) == 2 {
		goto o
	}
	l = D
p:
	if base.I32_wrap_i64(h) == 2 {
		goto q
	}
	N = h
r:
	p = base.I32_wrap_i64(N)
	v = p & -129
	if v != 67 {
		goto f
	}
	if p != 1 {
		goto f
	}
	if base.F64_eq(l, float64(0)) != 0 {
		goto g
	}
	e = 0
b:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	if e != 0 {
		goto s
	}
	E = float64(1)
t:
	*(*float64)(unsafe.Add(a, uint32(j))) = E
n:
	m.G0 = c + 32
	ae = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_eq(ae, float64(0)) != 0 {
		goto e
	}
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	k = b + 96
	Z = m.G0
	d = Z - 32
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	O = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if O == 1 {
		goto u
	}
	F = float64(0)
v:
	*(*float64)(unsafe.Add(a, uint32(k))) = F
	if O != 1 {
		goto w
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)))
	i = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	av = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ax
	x = Fn10151(m, d+16, d)
	a = m.M
	if x != 2 {
		f = x
		goto c
	}
	aa = base.B2i32(base.I32_wrap_i64(i) == 2)
	if base.I32_wrap_i64(i) == 2 {
		goto x
	}
	n = G
y:
	if base.I32_wrap_i64(i) == 2 {
		goto z
	}
	P = i
A:
	r = base.I32_wrap_i64(P)
	y = r & -129
	if y != 67 {
		goto h
	}
	if r != 1 {
		goto h
	}
	if base.F64_eq(n, float64(0)) != 0 {
		goto i
	}
	f = 0
c:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	if f != 0 {
		goto B
	}
	H = float64(1)
C:
	*(*float64)(unsafe.Add(a, uint32(k))) = H
w:
	m.G0 = d + 32
	af = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_ne(af, float64(0)) != 0 {
		goto d
	}
e:
	I = float64(0)
	goto k
j:
	t = base.I32_wrap_i64(J)
	o = base.I32_wrap_i64(K)
	if o&-129 != 67 {
		goto D
	}
	if t&-129 == 67 {
		goto E
	}
D:
	if o != t {
		goto a
	}
	if o != 4 {
		goto F
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	R = Fn10146(m, b+80, b+64)
	a = m.M
	if R == 0 {
		goto d
	}
	goto a
E:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	S = Fn10130(m, b+48, b+32)
	a = m.M
	if S != 0 {
		goto d
	}
	goto a
F:
	if base.I32_trunc_sat_f64_u(A) == base.I32_trunc_sat_f64_u(B) {
		goto d
	}
	goto a
l:
	C = float64(1)
	goto m
o:
	l = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(D))
	goto p
g:
	w = base.I32_trunc_sat_f64_u(l)
	if w != 0 {
		goto G
	}
	e = 1
	goto b
f:
	q = 0
	if p != 1 {
		e = q
		goto b
	}
	if v != 67 {
		e = q
		goto b
	}
	if base.F64_ne(l, float64(0)) != 0 {
		e = q
		goto b
	}
	goto g
q:
	N = 1
	goto r
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+w)))
	e = base.B2i32(Y == W)
	goto b
s:
	E = float64(0)
	goto t
u:
	F = float64(1)
	goto v
x:
	n = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(G))
	goto y
i:
	z = base.I32_trunc_sat_f64_u(n)
	if z != 0 {
		goto H
	}
	f = 1
	goto c
h:
	s = 0
	if r != 1 {
		f = s
		goto c
	}
	if y != 67 {
		f = s
		goto c
	}
	if base.F64_ne(n, float64(0)) != 0 {
		f = s
		goto c
	}
	goto i
z:
	P = 1
	goto A
H:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+z)))
	f = base.B2i32(ad == ab)
	goto c
B:
	H = float64(0)
	goto C
}
func Fn8849(m *base.Module, l0 int32) {
	a := m.M
	var N, b, f, s, i, j, t, k, u, c, v, l, O, w, g, n int32
	var d, P, Q, R, S, T, U, V, e, x, y, z, A, B, C, D int32
	var h, o, E, W, p, q, F, G, H, r, X, Y, Z, I, J, aa int32
	var ab, K float64
	var ac, L int64
	_, _ = X, aa
	N = m.G0
	b = N - 16
	m.G0 = b
	ab = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_ne(ab, float64(0)) != 0 {
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, _consts[93])) = f
		s = *(*int32)(unsafe.Add(a, _consts[1]))
		i = s + 29492
		j = f
		t = f
		k = f
		for {
			u = int32(*(*int8)(unsafe.Add(a, uint32(i+j))))
			c = int32(int64(u&127<<(uint(k)%32)) | int64(t))
			v = j + 1
			if u < 0 {
				j = v
				t = c
				k = k + 7
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, _consts[93])) = v
		l = c * 5
		if uint32(l) < 8193 {
			w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[94]))))
			g = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[83]))))
			n = w * 12
			d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
			P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
			if uint32(P) <= uint32(d) {
				V = Fn10019(m, g, 0)
				a = m.M
				e = V
			} else {
				*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84]))) = d + g
				Q = 0
				R = *(*int32)(unsafe.Add(a, _consts[86]))
				S = 254
				*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(d)>>4)))) = uint8(S)
				if g == Q {
					e = d
				} else {
					T = 0
					U = *(*int32)(unsafe.Add(a, _consts[1]))
					base.MemoryFill(m, U+d, T, g)
					e = d
				}
			}
		} else {
			O = Fn10019(m, l, 0)
			a = m.M
			e = O
		}
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 195
		x = 2147483647
		if uint32(e) < uint32(x) {
			y = e
		} else {
			y = x
		}
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(y)
		ac = *(*int64)(unsafe.Add(a, uint32(b)+8))
		K = *(*float64)(unsafe.Add(a, uint32(b)))
		if c < 1 {
		} else {
			z = base.I32_trunc_sat_f64_u(K)
			A = 2147483647
			if uint32(z) < uint32(A) {
				B = z
			} else {
				B = A
			}
			C = s + B
			D = 0
			h = D
			o = D
			for {
				*(*int32)(unsafe.Add(a, uint32(C+h<<2))) = o
				E = 0
				W = *(*int32)(unsafe.Add(a, _consts[93]))
				p = E
				q = W
				F = E
				for {
					G = int32(*(*int8)(unsafe.Add(a, uint32(i+q))))
					H = int32(int64(G&127<<(uint(p)%32)) | int64(F))
					r = q + 1
					if G < 0 {
						p = p + 7
						q = r
						F = H
						continue
					}
					break
					break
				}
				X = 0
				*(*int32)(unsafe.Add(a, _consts[93])) = r
				Y = int32(*(*uint8)(unsafe.Add(a, uint32(i+r))))
				*(*uint8)(unsafe.Add(a, uint32(C+c<<2+h))) = uint8(Y)
				Z = *(*int32)(unsafe.Add(a, _consts[93]))
				I = 1
				*(*int32)(unsafe.Add(a, _consts[93])) = Z + I
				J = h + I
				if J != c {
					h = J
					o = H + o
					continue
				}
				break
				break
			}
		}
		*(*int64)(unsafe.Add(a, _consts[95])) = ac
		aa = 0
		*(*float64)(unsafe.Add(a, _consts[92])) = K
		*(*int32)(unsafe.Add(a, _consts[96])) = c
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	m.G0 = b + 16
	return
}
func Fn8854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aA, D, i, q, E, F, G, j, H, I, J, K, r, k, l int32
	var L, N, s, O, P, n, Q, R, S, t, aB, T, U, V, W, X int32
	var Y, Z, aa, e, ab, aC, aD, ac, ad, aE, aF, ae, af, ag int32
	var b, o, ah, ai, f, aj, ak, c, aG float64
	var g, u, d, al, am, an, ao, ap, aq, ar, as, at, au, av, v, w int64
	var x, y, aw, ax, z, A, p, B, ay, C, az int64
	if 18 < uint32(l0+-4352) {
		goto k
	}
	if !(20 < uint32(l1+-4449)) {
		return (l0*21+l1)*28 + -2639516
	}
k:
	h = l0 + -44032
	if 11171 < uint32(h) {
		goto b
	}
	if 26 < uint32(l1+-4520) {
		goto b
	}
	b = base.F64_convert_i32_u(h)
	if h == 0 {
		goto c
	}
	if base.F64_ne(b, b) != 0 {
		goto c
	}
	aA = base.I32_rem_u_s(h&65535, int32(28))
	aj = base.F64_convert_i32_u(aA)
l:
	ak = float64(0)
	if base.F64_eq(aj, ak) != 0 {
		goto m
	}
	c = ak
n:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto d
	}
	return base.I32_trunc_sat_f64_s(c)
b:
	S = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = *(*int32)(unsafe.Add(a, _consts[97]))
	T = t + aB
	U = (l1*3 + l0*67) & 2047
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<2)))
	if V == S {
		ag = S
		goto e
	}
	aG = *(*float64)(unsafe.Add(a, _consts[98]))
	W = base.I32_trunc_sat_f64_u(aG)
	X = 2147483647
	if uint32(W) < uint32(X) {
		goto o
	}
	Y = X
p:
	Z = t + Y
	aa = *(*int32)(unsafe.Add(a, _consts[99]))
	e = V
	ab = U
q:
	if 196607 < e {
		ac = aa
		goto r
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(Z+e>>8))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(Z+768+aC<<9+e<<1&510))))
	ac = aD<<2 + aa
r:
	ad = t + ac
	aE = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if aE != l0 {
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if aF == l1 {
		ag = e
		goto e
	}
s:
	ae = (ab + 1) & 2047
	af = *(*int32)(unsafe.Add(a, uint32(T+ae<<2)))
	if af != 0 {
		e = af
		ab = ae
		goto q
	}
	return 0
c:
	o = float64(28)
	g = base.I64_reinterpret_f64(o)
	u = g << 1
	if u == 0 {
		goto f
	}
	if base.F64_ne(o, o) != 0 {
		goto f
	}
	d = base.I64_reinterpret_f64(b)
	D = 2047
	i = base.I32_wrap_i64(int64(uint64(d)>>52)) & D
	if i != D {
		goto t
	}
f:
	ah = base.F64_mul(b, o)
	f = base.F64_div(ah, ah)
a:
	aj = f
	goto l
t:
	al = d << 1
	if uint64(u) < uint64(al) {
		goto u
	}
	if al == u {
		goto v
	}
	ai = b
w:
	f = ai
	goto a
u:
	q = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	if i != 0 {
		goto x
	}
	E = 0
	am = d << 12
	if am < 0 {
		j = E
		goto y
	}
	an = am
	F = E
z:
	G = F + -1
	ao = an << 1
	if -1 < ao {
		an = ao
		F = G
		goto z
	}
	j = G
y:
	ap = d << (uint(base.I64_extend_i32_u(1-j)) % 64)
	if q != 0 {
		ar = ap
		H = j
		goto g
	}
	as = ap
	I = j
A:
	at = g << 12
	if 0 <= at {
		goto B
	}
	r = 0
C:
	v = g << (uint(base.I64_extend_i32_u(1-r)) % 64)
	w = as
	k = I
	l = r
D:
	if k <= l {
		z = w
		s = k
		goto h
	}
	x = w
	L = k
E:
	y = x - v
	if y <= -1 {
		aw = x
		goto i
	}
	if y != 0 {
		aw = y
		goto i
	}
	f = base.F64_mul(b, float64(0))
	goto a
v:
	ai = base.F64_mul(b, float64(0))
	goto w
g:
	v = g&4503599627370495 | 4503599627370496
	w = ar
	k = H
	l = q
	goto D
x:
	aq = d&4503599627370495 | 4503599627370496
	if q == 0 {
		as = aq
		I = i
		goto A
	}
	ar = aq
	H = i
	goto g
B:
	au = at
	J = 0
F:
	K = J + -1
	av = au << 1
	if -1 < av {
		au = av
		J = K
		goto F
	}
	r = K
	goto C
h:
	A = z - v
	if A <= -1 {
		p = z
		goto j
	}
	if A != 0 {
		p = A
		goto j
	}
	f = base.F64_mul(b, float64(0))
	goto a
G:
	z = ax
	s = l
	goto h
i:
	ax = aw << 1
	N = L + -1
	if l < N {
		x = ax
		L = N
		goto E
	}
	goto G
j:
	if 4503599627370495 < uint64(p) {
		C = p
		n = s
		goto H
	}
	B = p
	O = s
I:
	P = O + -1
	ay = B << 1
	if uint64(B) < 2251799813685248 {
		B = ay
		O = P
		goto I
	}
	C = ay
	n = P
H:
	if n <= 0 {
		goto J
	}
	az = C + -4503599627370496 | base.I64_extend_i32_u(n)<<52
K:
	f = base.F64_reinterpret_i64(az | d&int64(-9223372036854775807-1))
	goto a
J:
	az = int64(uint64(C) >> (uint(base.I64_extend_i32_u(1-n)) % 64))
	goto K
d:
	if base.F64_lt(c, float64(0)) != 0 {
		goto L
	}
	Q = 2147483647
M:
	if base.F64_ne(c, c) != 0 {
		goto N
	}
	R = Q
O:
	return R
m:
	c = base.F64_convert_i32_u(l0 + l1 + -4519)
	goto n
L:
	Q = -2147483648
	goto M
N:
	R = 0
	goto O
e:
	return ag
o:
	Y = W
	goto p
}
func Fn9036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, r, C, D, k, l, s, X, c, h, Y, Z, aa, t, ab, n int32
	var u, d, ac, ad, ae, af, ag, v, ah, ai, aj, ak, E, o, w, e int32
	var al, am, an, ao, ap, f, i, aq, ar, as, x, at, p, y, g, au int32
	var av, aw, ax, ay, z, az, aA, aB, aC, j, F, q, A, aD, G, H int32
	var I, J, aE, B, K, L, N, O, P, Q, R, aF, S, T, U int32
	var aG, aH, V, aI, aJ, aK, aL, W, aM, aN int64
	_, _, _, _, _, _ = Z, ah, ak, ar, az, aC
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	r = b + l0
	C = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = *(*int32)(unsafe.Add(a, uint32(r)+8))
	k = 32
h:
	l = k << 1
	if k < l1<<1 {
		k = l
		goto h
	}
	s = k + -1
	if C != 0 {
		K = C
		goto d
	}
	if uint32(l) < 8193 {
		goto i
	}
	X = m.G0
	c = X - 32
	m.G0 = c
	h = l
e:
	Y = *(*int32)(unsafe.Add(a, _consts[100]))
	if Y != 0 {
		goto j
	}
	Fn10023(m)
	a = m.M
	goto e
d:
	L = b + K
	N = l2 & s
	O = int32(*(*uint16)(unsafe.Add(a, uint32(L+N<<1))))
	if O == 0 {
		goto f
	}
	P = O
	Q = N
k:
	R = P & 65535
	aF = *(*int32)(unsafe.Add(a, uint32(b+D+-4+R*12)))
	if aF == l2 {
		goto l
	}
	S = 1
	T = (Q + S) & s
	U = int32(*(*uint16)(unsafe.Add(a, uint32(L+T<<(uint(S)%32)))))
	if U == 0 {
		goto f
	}
	P = U
	Q = T
	goto k
a:
	F = 2147483647
	if uint32(j) < uint32(F) {
		goto m
	}
	q = F
n:
	if l1 < 1 {
		goto o
	}
	A = 0
p:
	aD = *(*int32)(unsafe.Add(a, uint32(b+D+8+A*12)))
	G = aD
q:
	H = G & s
	I = 1
	J = b + q + H<<(uint(I)%32)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if aE != 0 {
		G = H + I
		goto q
	}
	B = A + 1
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(B)
	if B < l1 {
		A = B
		goto p
	}
o:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	K = q
	goto d
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>3))+uint32(_consts[94]))))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[83]))))
	w = E * 12
	e = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[84])))
	al = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[85])))
	if uint32(al) <= uint32(e) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[84]))) = e + o
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[86]))
	ao = 254
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(e)>>4)))) = uint8(ao)
	if o == am {
		j = e
		goto a
	}
	base.MemoryFill(m, b+e, int32(0), o)
	j = e
	goto a
s:
	j = v
	goto a
t:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aJ = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aJ) >> 20)
	aj = *(*int32)(unsafe.Add(a, _consts[29]))
	ak = Fn9991(m, aj, 33555012, c)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[84]))) = d + n
	ad = *(*int32)(unsafe.Add(a, _consts[86]))
	ae = -2
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(d)>>4)))) = uint8(ae)
	if n == 0 {
		v = d
		goto b
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ag+d, af, n)
	v = d
	goto b
j:
	Z = 0
	aG = *(*int64)(unsafe.Add(a, _consts[103]))
	aH = *(*int64)(unsafe.Add(a, _consts[104]))
	V = aG + aH
	aI = Fn10050(m)
	a = m.M
	if V < aI {
		goto v
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn10051(m, V)
	a = m.M
v:
	if !(uint32(h) < 8193) {
		aa = Fn10052(m, h, 0)
		a = m.M
		v = aa
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[94]))))
	ab = Fn10048(m, t)
	a = m.M
	if ab == 0 {
		goto t
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[83]))))
	u = t * 12
	d = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[84])))
	ac = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[85])))
	if uint32(ac) <= uint32(d) {
		h = n
		goto e
	}
	goto u
r:
	ap = m.G0
	f = ap - 32
	m.G0 = f
	i = o
g:
	aq = *(*int32)(unsafe.Add(a, _consts[100]))
	if aq != 0 {
		goto w
	}
	Fn10023(m)
	a = m.M
	goto g
x:
	j = z
	goto a
y:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aA
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	aN = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(aN) >> 20)
	aB = *(*int32)(unsafe.Add(a, _consts[29]))
	aC = Fn9991(m, aB, 33555012, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = f + 32
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84]))) = g + p
	av = *(*int32)(unsafe.Add(a, _consts[86]))
	aw = -2
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(g)>>4)))) = uint8(aw)
	if p == 0 {
		z = g
		goto c
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ay+g, ax, p)
	z = g
	goto c
w:
	ar = 0
	aK = *(*int64)(unsafe.Add(a, _consts[103]))
	aL = *(*int64)(unsafe.Add(a, _consts[104]))
	W = aK + aL
	aM = Fn10050(m)
	a = m.M
	if W < aM {
		goto A
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn10051(m, W)
	a = m.M
A:
	if !(uint32(i) < 8193) {
		as = Fn10052(m, i, 0)
		a = m.M
		z = as
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[94]))))
	at = Fn10048(m, x)
	a = m.M
	if at == 0 {
		goto y
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[83]))))
	y = x * 12
	g = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	au = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[85])))
	if uint32(au) <= uint32(g) {
		i = p
		goto g
	}
	goto z
m:
	q = j
	goto n
f:
	return 0
l:
	return R
}
func Fn9060(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, g, l, p, q, F, r, h, G, i, j, s, d, t, u int32
	var e, v, n, H, w, o, f, x, y, z, I, J, K, L, N, O int32
	var A, B, P int32
	var c, Q, R, k, S, T, C float64
	var U, V, D, W, X, Y, Z, aa, ab, ac, ad int64
	E = m.G0
	b = E - 80
	m.G0 = b
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = base.I32_trunc_sat_f64_u(Q)
	p = *(*int32)(unsafe.Add(a, uint32(g+l)))
	if p != -1 {
		z = p
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	q = b + 48
	F = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*float64)(unsafe.Add(a, uint32(q)))
	h = r + base.I32_trunc_sat_f64_u(R)
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(r+(G-i)+-4)))
	if F <= j {
		goto g
	}
	f = -1
a:
	x = 0
	if x < f {
		goto h
	}
	y = x
i:
	z = y
f:
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if D != 1 {
		goto j
	}
	S = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = S
k:
	if (base.F64_lt(c, float64(0))|base.F64_ge(c, base.F64_convert_i32_s(z))^-1)&base.F64_eq(base.F64_trunc(C), c) != 0 {
		goto l
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9290(m, l0, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto m
	}
d:
	m.G0 = b + 80
	return
g:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if -1 < s {
		o = s
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 83 <= d {
		goto n
	}
	e = 1
c:
	v = -1
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if v < n {
		goto o
	}
	if j < i {
		o = v
		goto b
	}
	k = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(e)))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto e
	}
	f = base.I32_trunc_sat_f64_s(k)
	goto a
b:
	f = o
	goto a
n:
	if !(85 <= uint32(d)) {
		e = 2
		goto c
	}
	if !(87 <= uint32(d)) {
		e = 4
		goto c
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
	goto c
p:
	t = 4
	goto q
r:
	u = 2
	goto s
o:
	if j < n*e+i {
		goto t
	}
	w = n
u:
	o = w
	goto b
e:
	H = Fn10005(m, k)
	a = m.M
	f = H
	goto a
t:
	w = -1
	goto u
h:
	y = f
	goto i
j:
	if base.I32_wrap_i64(D) != 1 {
		goto v
	}
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
w:
	T = *(*float64)(unsafe.Add(a, uint32(b)+64))
	C = T
	goto k
v:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	Fn9062(m, b+64, b+32)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto w
	}
m:
	return
l:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 195 {
		L = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(c, base.F64_convert_i32_u(l))))+4)))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(L<<3 + 704)
		goto d
	}
	N = 1
	O = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	A = Fn10049(m, O, 67)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	B = g + A
	*(*int32)(unsafe.Add(a, uint32(B))) = N
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(A)
	P = int32(*(*uint16)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(c, c), base.F64_convert_i32_u(l))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(P)
	goto d
}
func Fn9159(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, A, c, d, b, g, l, B, C, D, E, F, G, n, H, h int32
	var o, i, e, f, I, p, J, q, K, L, r, N, s, t, O, u int32
	var v, P, Q, R, w, S, T, j, U, V, W, k, X, Y, x, Z int32
	var aa, ab int32
	var ac float64
	var ad, ae, af, ag, y int64
	_ = C
	z = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(ac)
	g = d + b
	l = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if l == z {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if B&16 == 0 {
		goto c
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = D + 1
c:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[107]))
	G = *(*int32)(unsafe.Add(a, uint32(d+F+l*24)+8))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ae
	H = Fn9161(m, c)
	a = m.M
	if n == E {
		goto d
	}
	h = G
	o = n
	i = H
e:
	e = d + i
	f = d + h
	I = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	p = 12
	J = *(*int32)(unsafe.Add(a, uint32(f+p)))
	*(*int32)(unsafe.Add(a, uint32(e+4))) = J
	q = 16
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f+q))))
	*(*uint8)(unsafe.Add(a, uint32(e+q))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f+17))))
	*(*uint8)(unsafe.Add(a, uint32(e+18))) = uint8(L)
	r = o + -1
	if r != 0 {
		h = h + p
		o = r
		i = i + 20
		goto e
	}
d:
	if b == 0 {
		goto a
	}
	N = 0
	s = *(*int32)(unsafe.Add(a, _consts[100]))
	if s == N {
		goto a
	}
	t = int32(uint32(b) >> 4)
	if uint32(b) < uint32(s) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, _consts[109]))
	u = int32(uint32(b) >> 5)
	v = O + u&134217472 + u&224
	af = *(*int64)(unsafe.Add(a, uint32(v)))
	ag = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if af&(int64(1)<<(uint(base.I64_extend_i32_u(t))%64))&(ag^-1) == 0 {
		goto g
	}
f:
	P = *(*int32)(unsafe.Add(a, _consts[108]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(b)>>9)))) = uint8(Q)
g:
	R = *(*int32)(unsafe.Add(a, _consts[86]))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(R+t))))
	if w == 7 {
		goto a
	}
	if w == 246 {
		goto a
	}
	S = 7
	T = *(*int32)(unsafe.Add(a, _consts[110]))
	j = int32(uint32(b) >> 13)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+j))))
	switch U + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
a:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = c + 16
	return
b:
	ab = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(b)>>4)))) = uint8(S)
	goto a
i:
	if b&8191 != 0 {
		goto a
	}
	goto b
h:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[111]))
	k = W + j*12
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if X&8 == V {
		x = j
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	x = Y
j:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	aa = base.I32_rem_u_s(b-x<<13, Z)
	if aa == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9173(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, c, p, q, e, r, f, d, s, t, u int32
	var g, h, i, v, w, x, y, z, A, B, C, j int64
	var D, k, E, l, n float64
	o = m.G0
	b = o - 80
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.I32_wrap_i64(g)
	if c != 9 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(D))+4)))
	if l2&q != 0 {
		goto e
	}
	k = float64(0)
f:
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
g:
	m.G0 = b + 80
	return
d:
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = 0
	if base.B2i32(g&4294967295 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(E) != e) == e {
		goto a
	}
	Fn9435(m, b+64, 9)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = *(*int64)(unsafe.Add(a, uint32(b)+72))
	n = *(*float64)(unsafe.Add(a, uint32(b)+64))
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if i != 1 {
		goto h
	}
	if h != 1 {
		goto a
	}
	if base.F64_eq(l, n) != 0 {
		goto b
	}
a:
	Fn10017(m, 42, 51216)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = float64(1)
	goto f
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto g
c:
	return
h:
	f = base.I32_wrap_i64(h)
	d = base.I32_wrap_i64(i)
	if d&-129 != 67 {
		goto i
	}
	if f&-129 == 67 {
		goto j
	}
i:
	if d != f {
		goto a
	}
	if d != 4 {
		goto k
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	s = Fn10146(m, b+48, b+32)
	a = m.M
	if s == 0 {
		goto b
	}
	goto a
k:
	if base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(n) {
		goto b
	}
	goto a
j:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	t = Fn10130(m, b+16, b)
	a = m.M
	if t == 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9278(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, T, b, c, k, U, V, W, X, Y, Z, aa, u, j, ab, ac int32
	var ad, ae, af, ag, v, w, x, ah, y, ai, aj, ak, al, z, A, B int32
	var d, l, n, o, C, am, an, ao, ap, aq, ar, as, D, E, at, p int32
	var au, av, aw, ax, e, f, F, G, q, ay, H, g, I, J, az, aA int32
	var aB, K, L, N, h, r, s int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, i, t, O, P, aK float64
	var Q, R, aL int64
	_, _, _, _, _, _, _, _, _ = S, V, Y, ac, an, aq, au, az, aA
	S = 0
	T = m.G0
	b = T - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[112]))
	k = *(*int32)(unsafe.Add(a, _consts[113]))
	if k <= c {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[113]))
	if U <= c {
		u = -1
		goto b
	}
	aC = *(*float64)(unsafe.Add(a, _consts[114]))
	if base.F64_eq(aC, float64(0)) != 0 {
		goto k
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = *(*float64)(unsafe.Add(a, _consts[115]))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W+base.I32_trunc_sat_f64_u(aD)+c<<1)+4)))
	j = X
l:
	switch j + -42 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	if j == 63 {
		goto o
	}
	if j != 123 {
		goto a
	}
	Fn9279(m, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_eq(aF, float64(0)) != 0 {
		goto p
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[113]))
	ae = *(*int32)(unsafe.Add(a, _consts[112]))
	af = *(*int32)(unsafe.Add(a, _consts[116]))
	ag = *(*int32)(unsafe.Add(a, _consts[117]))
	d = ae
	l = ad
	n = af
	o = ag
d:
	C = 1
	if l <= d {
		p = C
		goto e
	}
	am = *(*int32)(unsafe.Add(a, _consts[113]))
	if am <= d {
		D = -1
		goto f
	}
	aG = *(*float64)(unsafe.Add(a, _consts[114]))
	if base.F64_eq(aG, float64(0)) != 0 {
		goto q
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = *(*float64)(unsafe.Add(a, _consts[115]))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao+base.I32_trunc_sat_f64_u(aH)+d<<1)+4)))
	E = ap
r:
	if E != 63 {
		p = C
		goto e
	}
	at = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = d + 1
	p = at
e:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = 10
	ax = m.G0
	e = ax - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, _consts[118]))
	F = f + 1
	G = F * 24
	q = *(*int32)(unsafe.Add(a, _consts[119]))
	if q < G {
		goto s
	}
	aJ = *(*float64)(unsafe.Add(a, _consts[120]))
	P = aJ
t:
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[118])) = F
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	K = f*24 + base.I32_trunc_sat_f64_u(P)
	L = 2147483647
	if uint32(K) < uint32(L) {
		goto u
	}
	N = L
v:
	h = aB + N
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aw)
	m.G0 = e + 16
	aK = *(*float64)(unsafe.Add(a, _consts[120]))
	r = av + f*24 + base.I32_trunc_sat_f64_u(aK)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	s = f
g:
	m.G0 = b + 48
	return s
a:
	s = l0
	goto g
h:
	d = A
	l = k
	n = -1
	o = B
	goto d
m:
	al = 0
	z = c + 1
	*(*int32)(unsafe.Add(a, _consts[112])) = z
	A = z
	B = al
	goto h
p:
	ai = 0
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if aj&144 == ai {
		s = l0
		goto g
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = 4676353794815033344
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn9243(m, b, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	x = 1
	ah = 0
	y = c + x
	*(*int32)(unsafe.Add(a, _consts[112])) = y
	d = y
	l = k
	n = x
	o = ah
	goto d
n:
	v = 1
	w = c + v
	*(*int32)(unsafe.Add(a, _consts[112])) = w
	A = w
	B = v
	goto h
b:
	j = u
	goto l
k:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = *(*float64)(unsafe.Add(a, _consts[115]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+base.I32_trunc_sat_f64_u(aE)+c)+4)))
	u = aa
	goto b
c:
	return 0
f:
	E = D
	goto r
q:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = *(*float64)(unsafe.Add(a, _consts[115]))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+base.I32_trunc_sat_f64_u(aI)+d)+4)))
	D = as
	goto f
s:
	if q != 0 {
		goto w
	}
	i = float64(8192)
x:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto i
	}
	H = base.I32_trunc_sat_f64_s(i)
y:
	g = H
z:
	if g < G {
		g = g << 1
		goto z
	}
	Fn8829(m, e, g)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(e)+8))
	t = *(*float64)(unsafe.Add(a, uint32(e)))
	O = *(*float64)(unsafe.Add(a, _consts[120]))
	if base.F64_eq(O, float64(0)) != 0 {
		goto j
	}
	I = f * 24
	if I == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, J+base.I32_trunc_sat_f64_u(t), J+base.I32_trunc_sat_f64_u(O), I)
j:
	*(*int64)(unsafe.Add(a, _consts[122])) = aL
	az = 0
	*(*float64)(unsafe.Add(a, _consts[120])) = t
	*(*int32)(unsafe.Add(a, _consts[119])) = g
	P = t
	goto t
i:
	ay = Fn10005(m, i)
	a = m.M
	H = ay
	goto y
w:
	i = base.F64_convert_i32_s(q)
	goto x
u:
	N = K
	goto v
}
func Fn9358(m *base.Module) int32 {
	b := m.M
	var j, a, k, l, n, o, p, q int32
	var d, e, f, g, h, c, r, s, t, u, i, v, w, x, y, z int64
	j = m.G0
	a = j - 240
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	k = *(*int32)(unsafe.Add(b, _consts[123]))
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[123])) = 1
	e = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	Fn9295(m, a+224, a+112)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	h = 4680844200302870528
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	r = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	t = *(*int64)(unsafe.Add(b, _consts[124]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, _consts[125]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	Fn9341(m, a+160, a+96, a+80, a+64, a+48, 3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4645322278144311296
	o = Fn9359(m)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(o)
	i = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	Fn9136(m, a+160, a+32, a+16, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = a + 240
	return 87808
a:
	return 0
}
func Fn9374(m *base.Module) int32 {
	b := m.M
	var j, a, k, l, n, o, p, q int32
	var d, e, f, g, h, c, r, s, t, u, i, v, w, x, y, z int64
	j = m.G0
	a = j - 240
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	k = *(*int32)(unsafe.Add(b, _consts[126]))
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[126])) = 1
	e = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	Fn9295(m, a+224, a+112)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	h = 4681250469849333760
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	r = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	t = *(*int64)(unsafe.Add(b, _consts[124]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, _consts[125]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	Fn9341(m, a+160, a+96, a+80, a+64, a+48, 3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4645322278144311296
	o = Fn9375(m)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(o)
	i = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	Fn9136(m, a+160, a+32, a+16, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = a + 240
	return 87872
a:
	return 0
}
func Fn9475(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, f, q, r int32
	var g, s, t, h, i, u, v, j, k, w, x int64
	var e, c, l, n, d float64
	o = m.G0
	b = o - 128
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(g) != 1 {
		d = float64(0)
		goto a
	}
	if g == 1 {
		f = l1
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	Fn9067(m, b+112, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	f = b + 112
d:
	e = float64(0)
	c = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_gt(c, e) == 0 {
		goto c
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto c
	}
	l = base.F64_trunc(c)
	if base.F64_eq(c, l) != 0 {
		goto b
	}
	if base.F64_eq(base.F64_copysign(base.F64_sub(c, l), c), float64(0)) != 0 {
		goto b
	}
	d = e
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 128
	return
e:
	return
b:
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	i = -4377498837804122113
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	q = Fn10148(m, b+48, b+32)
	a = m.M
	if 1 < uint32(q) {
		d = e
		goto a
	}
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	k = 4845873199050653695
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	r = Fn10148(m, b+16, b)
	a = m.M
	if r < 1 {
		goto f
	}
	n = float64(0)
g:
	d = n
	goto a
c:
	if base.F64_ne(base.F64_sub(c, base.F64_trunc(c)), float64(0)) != 0 {
		d = e
		goto a
	}
	goto b
f:
	n = float64(1)
	goto g
}
func Fn9488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, u, f, g, v, w, x, h, i, j, y, z, k, A, B, C int32
	var l, n, o, D, E, p, F, q, G, r, H, s, I, J, K, L int32
	var c, U, N, O, P, Q, d, e, R, S int32
	var b float64
	var T int64
	if l3 < 1 {
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	f = u + l1
	g = t
	v = t
c:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[93]))
	h = w
	i = x
	j = f + 2 + x
	y = w
d:
	z = 1
	k = i + z
	A = int32(*(*int8)(unsafe.Add(a, uint32(f+i))))
	B = int32(int64(A&127<<(uint(h)%32)) | int64(y))
	if A < 0 {
		h = h + 7
		i = k
		j = j + z
		y = B
		goto d
	}
	C = 0
	*(*int32)(unsafe.Add(a, _consts[93])) = k
	l = k
	n = C
	o = j
	D = C
e:
	E = 1
	p = l + E
	F = int32(*(*int8)(unsafe.Add(a, uint32(f+l))))
	q = int32(int64(F&127<<(uint(n)%32)) | int64(D))
	if F < 0 {
		l = p
		n = n + 7
		o = o + E
		D = q
		goto e
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[93])) = p
	r = o
	H = p
	s = G
	I = G
f:
	J = 1
	K = H + J
	L = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	c = int32(int64(L&127<<(uint(s)%32)) | int64(I))
	if L < 0 {
		r = r + J
		H = K
		s = s + 7
		I = c
		goto f
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[93])) = K
	if c&1 == U {
		goto g
	}
	N = 1
	b = base.F64_neg(base.F64_convert_i32_s((c + N) >> (uint(N) % 32)))
h:
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto a
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto a
	}
	Q = base.I32_trunc_sat_f64_s(b)
i:
	d = u + l2 + g<<4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	e = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q&e + e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q >> (uint(e) % 32)
	R = B + v
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	S = g + e
	if S != l3 {
		g = S
		v = R
		goto c
	}
b:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	return
g:
	b = base.F64_convert_i32_s(c >> 1)
	goto h
a:
	if base.F64_lt(b, float64(0)) != 0 {
		goto j
	}
	O = 2147483647
k:
	if base.F64_ne(b, b) != 0 {
		goto l
	}
	P = O
m:
	Q = P
	goto i
j:
	O = -2147483648
	goto k
l:
	P = 0
	goto m
}
func Fn9558(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, c, d, n, o int32
	var e, f, g, p, q, r, s, h, i, t, u, v, w, x, y, z int64
	var A, B, C, D, E int64
	j = m.G0
	b = j - 176
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	f = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	Fn9293(m, b+160, b+112, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	h = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	Fn9293(m, b+160, b+80, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l2))) = w
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == 5 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == 5 {
		goto b
	}
	if c == 4 {
		goto c
	}
	if d != 4 {
		goto d
	}
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9070(m, l0, 0, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	m.G0 = b + 176
	return
a:
	return
b:
	Fn10017(m, 42, 72952)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn10147(m, l0, b+48, b+32)
	a = m.M
	goto e
}
func Fn9681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, d, o, p, q, e int32
	var f, g, r, s, t, u, v, h, w, x, y, z, A int64
	var B, i, j, C float64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4631952216750555136
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r != g {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_ge(B, float64(48))
	if c != 0 {
		goto f
	}
	i = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if c != 0 {
		goto c
	}
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4633218854145753088
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w != h {
		goto h
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(C, float64(57))
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
e:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	d = Fn10149(m, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if uint32(d) < 2 {
		goto j
	}
	j = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	if 1 < uint32(d) {
		goto d
	}
	goto c
f:
	i = float64(1)
	goto g
j:
	j = float64(1)
	goto k
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	p = Fn10149(m, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(p < 1)
	goto i
}
func Fn9798(m *base.Module) {
	a := m.M
	var k, l, b, e, n, f, o int32
	var d, c, p, q, g, h, i, j, r, s int64
	_, _ = k, n
	k = 0
	d = 0
	l = m.G0
	b = l - 128
	m.G0 = b
	e = 2
	Fn9120(m, b+112, e)
	a = m.M
	n = 8
	c = 6
	*(*int64)(unsafe.Add(a, _consts[127])) = c
	*(*int64)(unsafe.Add(a, _consts[128])) = 4680878285163331584
	*(*int64)(unsafe.Add(a, _consts[129])) = c
	*(*int64)(unsafe.Add(a, _consts[130])) = 4680880484186587136
	*(*int64)(unsafe.Add(a, _consts[131])) = c
	*(*int64)(unsafe.Add(a, _consts[132])) = 4680877185651703808
	*(*int64)(unsafe.Add(a, _consts[133])) = c
	*(*int64)(unsafe.Add(a, _consts[134])) = 4680882683209842688
	*(*int64)(unsafe.Add(a, _consts[135])) = c
	*(*int64)(unsafe.Add(a, _consts[136])) = 4681227380105150464
	p = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, _consts[137])) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, _consts[138])) = q
	f = b + 96
	Fn9120(m, f, e)
	a = m.M
	g = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, _consts[139])) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, _consts[140])) = h
	i = 4680779329116831744
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	Fn9127(m, f, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, _consts[141])) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, _consts[142])) = s
	m.G0 = b + 128
	return
}
func Fn10015(m *base.Module, l0 int32) {
	a := m.M
	var v, w, b, x, k, y, z, A, d, l, B, C, n, c, D, o int32
	var e, E, p, f, q, F, g, G, H, r, h, I, i, J, K, s int32
	var L, N, O, P, Q, R, t, S, T, U, u, j, V int32
	var W, X, Y, Z int64
	var aa float64
	_, _, _, _, _, _, _ = v, D, H, K, N, Q, V
	v = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, _consts[143])) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, _consts[144])) = X
	Fn10016(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[145]))
	if 1 <= k {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if y != 0 {
		goto b
	}
	z = 1
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(z)
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn9072(m, b+32, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+32))
	d = base.I32_trunc_sat_f64_u(aa)
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l != 195 {
		goto f
	}
	if d != 0 {
		goto g
	}
f:
	if l != 67 {
		goto b
	}
	if d == 0 {
		goto b
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(C+d)))
	c = *(*int32)(unsafe.Add(a, _consts[29]))
	D = Fn9970(m, 33554826, 9, 1, c)
	a = m.M
	if n == B {
		goto h
	}
	o = n
	e = d + 4
i:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(E+e))))
	if uint32(p) < 128 {
		goto j
	}
	f = 63
k:
	q = f & 255
	F = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if q == F {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g == G {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g + 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(f)
l:
	r = o + -1
	if r != 0 {
		o = r
		e = e + 2
		goto i
	}
h:
	h = 10
	I = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if h == I {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i == J {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i + 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(h)
m:
	Fn9989(m)
	a = m.M
	Fn9843(m)
	a = m.M
	Fn9820(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	t = R + d
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4
	T = *(*int32)(unsafe.Add(a, _consts[29]))
	U = m.G0
	u = 16
	j = U - u
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	V = Fn9976(m, T, 33554839, b)
	a = m.M
	m.G0 = j + u
	Fn9989(m)
	a = m.M
	Fn9843(m)
	a = m.M
	Fn9820(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = *(*int32)(unsafe.Add(a, _consts[146]))
	Fn66(m, O+k*164+-164, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = 1
	L = *(*int32)(unsafe.Add(a, _consts[29]))
	N = Fn9970(m, 33554880, 19, s, L)
	a = m.M
	Fn9989(m)
	a = m.M
	Fn9843(m)
	a = m.M
	Fn9820(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f = p
	goto k
c:
	H = Fn9987(m, c, q)
	a = m.M
	goto l
d:
	K = Fn9987(m, c, h)
	a = m.M
	goto m
}
func Fn10033(m *base.Module, l0 int32) {
	a := m.M
	var d, h, i, C, D, j, k, p, e, b, E, F, q, r, G, H int32
	var s, t, u, n, I, J, f, v, l, w, x, y, g, c, K int32
	var L, z, N, O, o, A, P, B, Q, R int64
	_ = K
	d = l0 * 12
	if 23 < uint32(l0+-32) {
		e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
		b = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
		if uint32(e) <= uint32(b) {
			g = b
			c = e
		} else {
			E = 0
			F = *(*int32)(unsafe.Add(a, _consts[111]))
			q = int32(uint32(b) >> 13)
			r = F + q*12
			G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
			if G&8 == E {
				s = q
			} else {
				H = *(*int32)(unsafe.Add(a, uint32(r)+8))
				s = H
			}
			t = 4
			u = int32(uint32(b) >> (uint(t) % 32))
			n = int32(uint32(e) >> (uint(t) % 32))
			if uint32(n) <= uint32(u) {
				g = b
				c = e
			} else {
				I = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[149]))))
				J = *(*int32)(unsafe.Add(a, _consts[109]))
				f = u
				for {
					v = int32(uint32(f) >> 1)
					l = J + v&2147483392 + v&224
					O = *(*int64)(unsafe.Add(a, uint32(l)))
					o = -1
					w = f & -64
					x = n - w
					if uint32(x) < 64 {
						A = o<<(uint(base.I64_extend_i32_u(x))%64) ^ o
					} else {
						A = o
					}
					P = *(*int64)(unsafe.Add(a, uint32(I<<3+35115136+int32(uint32(f-s<<9&268434944)>>3)&536870904)))
					B = A & (int64(-1) << (uint(base.I64_extend_i32_u(f)) % 64)) & P
					*(*int64)(unsafe.Add(a, uint32(l))) = O | B
					Q = *(*int64)(unsafe.Add(a, uint32(l)+16))
					*(*int64)(unsafe.Add(a, uint32(l)+16)) = Q | B
					y = w + 64
					if uint32(y) < uint32(n) {
						f = y
						continue
					}
					break
					break
				}
				g = b
				c = e
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
		i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
		if uint32(i) <= uint32(h) {
			g = h
			c = i
		} else {
			C = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[83]))))
			D = *(*int32)(unsafe.Add(a, _consts[109]))
			j = h
			for {
				k = D + int32(uint32(j)>>5)&134217696
				L = *(*int64)(unsafe.Add(a, uint32(k)))
				z = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(j)>>4))) % 64)
				*(*int64)(unsafe.Add(a, uint32(k))) = L | z
				N = *(*int64)(unsafe.Add(a, uint32(k)+16))
				*(*int64)(unsafe.Add(a, uint32(k)+16)) = N | z
				p = j + C
				if uint32(p) < uint32(i) {
					j = p
					continue
				}
				break
				break
			}
			g = h
			c = i
		}
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148]))) = c
	K = 0
	R = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, _consts[104])) = R + base.I64_extend_i32_u(c-g)
	return
}
func Fn10144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, p, P, Q, R, g, q int64
	var b, r, c, h, i, s, t, u float64
	var v, d, w, e, j, x, k, y, z, f, A, B, C, D, E, F int32
	var G, l, n, H, I, J, K, L, N, o int32
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	p = 4
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = float64(2.251799813685248e+15)
	v = base.B2i32(O == p) & base.F64_ge(b, r)
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = base.B2i32(P == p) & base.F64_ge(c, r)
	if d != 0 {
		goto b
	}
	if v != 0 {
		goto b
	}
	if base.F64_lt(c, float64(0)) != 0 {
		goto c
	}
	h = c
d:
	if base.F64_lt(b, float64(0)) != 0 {
		goto e
	}
	i = b
f:
	if base.F64_lt(h, i) != 0 {
		goto g
	}
	w = base.F64_gt(h, i)
h:
	return w
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if d == v {
		goto i
	}
	if d != 0 {
		goto j
	}
	s = b
k:
	j = e + base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
	x = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 2 < uint32(x) {
		k = 1
		goto l
	}
	if x != 2 {
		goto m
	}
	Q = *(*int64)(unsafe.Add(a, uint32(j+8)))
	g = Q
n:
	if d != 0 {
		goto o
	}
	t = c
p:
	q = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	k = base.B2i32(uint64(q) < uint64(g)) - base.B2i32(uint64(g) < uint64(q))
l:
	if d != 0 {
		goto q
	}
	y = 0 - k
r:
	return y
c:
	h = base.F64_neg(c)
	goto d
e:
	i = base.F64_neg(b)
	goto f
g:
	w = -1
	goto h
i:
	u = float64(-2.251799813685248e+15)
	z = base.I32_trunc_sat_f64_u(base.F64_add(c, u))
	f = *(*int32)(unsafe.Add(a, uint32(e+z)+4))
	A = base.I32_trunc_sat_f64_u(base.F64_add(b, u))
	B = *(*int32)(unsafe.Add(a, uint32(e+A)+4))
	if f == B {
		goto s
	}
	if uint32(f) < uint32(B) {
		goto t
	}
	C = 1
u:
	return C
j:
	s = c
	goto k
m:
	R = int64(*(*uint32)(unsafe.Add(a, uint32(j+8))))
	g = R
	goto n
o:
	t = b
	goto p
q:
	y = k
	goto r
s:
	D = 0
	if uint32(f+1) < 2 {
		o = D
		goto a
	}
	E = 2
	F = f << (uint(E) % 32)
	G = 4
	l = A + F + e + G
	n = z + F + e + G
	H = f + E
v:
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if I != J {
		goto w
	}
	K = -4
	L = H + -1
	if uint32(L) < 3 {
		o = D
		goto a
	}
	l = l + K
	n = n + K
	H = L
	goto v
t:
	C = -1
	goto u
a:
	return o
w:
	if uint32(I) < uint32(J) {
		goto x
	}
	N = 1
y:
	o = N
	goto a
x:
	N = -1
	goto y
}
func Fn10160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, b, e, v, f, c, w, g, x, y, z, k, l, A, n, o int32
	var B, C, D, E, F, G, h, H, I, J, i, K, L, p, N, O int32
	var P int32
	var Q, q, r, s, t, R, j, S, T, U int64
	var d float64
	u = 0
	b = Fn10049(m, 2, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+116)))
	*(*int64)(unsafe.Add(a, uint32(b+e))) = Q
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	r = q + -1
	if 3 < uint64(r) {
		goto b
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto e
	}
	s = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(s) {
		goto f
	}
	t = s
g:
	f = e
	j = t
c:
	c = f + b
	w = 11
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*uint8)(unsafe.Add(a, uint32(x+b)+33)) = uint8(g)
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(y+b)+40)) = S
	if b == g {
		goto a
	}
	z = 0
	k = *(*int32)(unsafe.Add(a, _consts[100]))
	if k == z {
		goto a
	}
	l = int32(uint32(b) >> 4)
	if uint32(b) < uint32(k) {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, _consts[109]))
	n = int32(uint32(b) >> 5)
	o = A + n&134217472 + n&224
	T = *(*int64)(unsafe.Add(a, uint32(o)))
	U = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if T&(int64(1)<<(uint(base.I64_extend_i32_u(l))%64))&(U^-1) == 0 {
		goto i
	}
h:
	B = *(*int32)(unsafe.Add(a, _consts[108]))
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(B+int32(uint32(b)>>9)))) = uint8(C)
i:
	D = *(*int32)(unsafe.Add(a, _consts[86]))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+l))))
	switch E + -246 {
	case 0, 2:
		goto a
	default:
	}
	F = 248
	G = *(*int32)(unsafe.Add(a, _consts[110]))
	h = int32(uint32(b) >> 13)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+h))))
	switch H + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
a:
	return b
b:
	f = e
	j = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto c
e:
	if base.F64_ge(d, float64(0)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
l:
	R = Fn9997(m, d)
	a = m.M
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	f = v
	j = R
	goto c
f:
	t = 9221120237041090560
	goto g
d:
	P = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(b)>>4)))) = uint8(F)
	goto a
k:
	if b&8191 != 0 {
		goto a
	}
	goto d
j:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[111]))
	i = J + h*12
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if K&8 == I {
		p = h
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	p = L
m:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	O = base.I32_rem_u_s(b-p<<13, N)
	if O == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn15408(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var f, a, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	a = f - 272
	m.G0 = a
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e
	g = *(*int32)(unsafe.Add(b, _consts[1]))
	h = *(*int32)(unsafe.Add(b, uint32(g+d)+4))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	j = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	Fn5422(m, l0, a+160, h, a+144, a+128, a+112, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = a + 272
	return
}
