package p326

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p325"
	"math"
	"unsafe"
)

func Fn60(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, d, e, c, k, f, l, n int32
	var o, p float64
	var q, g, r, s, t int64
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
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = 2
	Fn9120(m, l0, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(p)
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4693956494939389952
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	if f != 0 {
		goto c
	}
	l = Fn10115(m, 700784)
	a = m.M
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(l)
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9394(m, b+32, b+16, 2461632, b)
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
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
}
func Fn86(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k int32
	var l float64
	var c, e, n, o, p, q, r, s, t int64
	f = m.G0
	b = f - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	l = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	Fn9881(m, b+80, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto d
}
func Fn109(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, d, e, c, k, f, l, n int32
	var o, p float64
	var q, g, r, s, t int64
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
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = 2
	Fn9120(m, l0, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(p)
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4693956494939389952
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	if f != 0 {
		goto c
	}
	l = Fn10115(m, 698472)
	a = m.M
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(l)
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9394(m, b+32, b+16, 2459976, b)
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
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
}
func Fn153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, e, d, l, f, n int32
	var o, p float64
	var c, g, h, q, r, s, t, u, v int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	p = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	p = *(*float64)(unsafe.Add(a, uint32(d)+3176))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3184)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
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
	Fn9166(m, b+64, b+16, 96504, b, 4375680, 1)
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
func Fn328(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, e, d, n, f, o int32
	var p, q float64
	var g, c, h, r, s, t, u, i int64
	j = m.G0
	b = j - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + n
	p = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn9876(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l0))) = i
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var c, i, j, k, l, n, o, p, q int64
	d = m.G0
	a = d - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(e-(a+128)) < 131073 {
		goto a
	}
	Fn8678(m, a+128)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	i = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	Fn8818(m, a+112, a+64, a+48, a+32)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if h == 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2176
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(l0))) = q
	goto d
}
func Fn397(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, c, k int32
	var l, n float64
	var d, e, f, o, p, q, r int64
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn423(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, j int32
	var c, k, l, n, o, p, q, r, s, d int64
	var t float64
	e = m.G0
	b = e - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 2 {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(t) == 1 {
		goto d
	}
c:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	Fn10157(m, b+80, b+48, 241168, 3863472)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn9870(m, b+64, b+32, b+16, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2144
	return
a:
	return
}
func Fn537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, c, l, n, o, f, d, b, p, q int32
	var r, s, t float64
	var g, h, i, j, u, e int64
	k = m.G0
	c = k - 2048
	m.G0 = c
	if 33030144 <= uint32(c) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-c) < 131073 {
		goto a
	}
	Fn8678(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	f = 3
	d = Fn10114(m, l1, f)
	a = m.M
	b = o + d
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = r
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < uint32(f) {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = s
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	i = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if i != 0 {
		e = i
		goto e
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = j
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = u
	e = j
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(e)
	t = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = t
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	q = Fn10113(m, p+4867, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	m.G0 = c + 2048
	return
b:
	return
}
func Fn635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, e, k, c, l int32
	var n, o float64
	var d, f, g, p, q, r, s int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	c = e + k
	n = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	o = *(*float64)(unsafe.Add(a, uint32(c)+1544))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1552)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k int32
	var l float64
	var c, e, n, o, p, q, r, s, t int64
	f = m.G0
	b = f - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	l = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	Fn9881(m, b+80, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto d
}
func Fn773(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, g, c, d, o, e, f, p, h, i, j, q int32
	var r, s float64
	var t, u, v, w, x, y int64
	k = m.G0
	b = k - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+32)) < 131073 {
		goto a
	}
	Fn8678(m, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if t == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = o
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[11])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + p
	i = f & 65535
	j = i << 3
	u = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	s = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = s
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2080
	return
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(r)
	goto f
c:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn9162(m, b+16, b, 128032, 5472528)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn799(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, l, n int32
	var d, o, p, q, r, e, s int64
	var t, u float64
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
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
c:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = t
	if d != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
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
d:
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn9166(m, b+64, b+32, 214592, b+16, 3084648, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = u
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn10015(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn855(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, d, n, o, c int32
	var p, e, f float64
	var g, q, r, s, h, t, u int64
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
	d = l + l1
	p = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	Fn9889(m, b+48, b+32, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if 1 < uint64(h+-1) {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+48))
	f = float64(0)
	c = base.F64_gt(e, f) | base.F64_lt(e, f) ^ 1
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 2128
	return
b:
	return
d:
	if base.B2i32(h == 0) != 0 {
		c = 1
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	o = Fn10003(m, b)
	a = m.M
	c = base.B2i32(o == 0)
	goto c
}
func Fn859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k int32
	var l float64
	var d, n, o, p, q, r, s, t, u, v int64
	e = m.G0
	b = e - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = l
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn860(m, b+64, i, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2144
	return
b:
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto d
}
func Fn1028(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, l, n int32
	var d, c, e, f, g, h, o, p int64
	i = m.G0
	a = i - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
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
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	f = 4692008778810261504
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	h = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn9118(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	Fn10015(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn1062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var f, g, q, r, s, t, u, v, w, x int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	p = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	Fn9878(m, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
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
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto d
}
func Fn1089(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, d, e, c, k, f, l, n int32
	var o, p float64
	var q, g, r, s, t int64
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
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = 2
	Fn9120(m, l0, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694199968045465600
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	if f != 0 {
		goto c
	}
	l = Fn10115(m, 892512)
	a = m.M
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(l)
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9394(m, b+32, b+16, 2609808, b)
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
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
}
func Fn1091(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, g, c, h, d, i, j, k int32
	var l, n, o, p, q, r, s, t, u int64
	var v float64
	e = m.G0
	a = e - 2160
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(f-(a+112)) < 131073 {
		goto b
	}
	Fn8678(m, a+112)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(b, _consts[0]))
	h = *(*int32)(unsafe.Add(b, uint32(c+l1)))
	d = c + h
	l = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1248)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = l
	v = *(*float64)(unsafe.Add(b, uint32(d)+1240))
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = v
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = o
	Fn10157(m, a+80, a+48, 3152, 5389080)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	Fn10157(m, a+64, a+32, 3152, 5389152)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	Fn9886(m, l0, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 2160
		return
	}
a:
	return
}
func Fn1127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, d, k, e, l, n int32
	var f, o, c, g, p, q, r, s, t int64
	var u float64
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o&4294967167 != 67 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	e = d + k
	u = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = u
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.G0 = b + 2144
	return
a:
	return
d:
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	Fn9896(m, l0, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l int32
	var n float64
	var d, o, e, f, p, q, r, s, t, u int64
	g = m.G0
	a = g - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(h-(a+128)) < 131073 {
		goto a
	}
	Fn8678(m, a+128)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(b, uint32(c)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = n
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	o = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	Fn10157(m, a+96, a+64, 503416, 4420464)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	f = 4692596055458447360
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	p = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	r = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	u = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	Fn1260(m, l0, a+48, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2176
		return
	}
b:
	return
}
func Fn1264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s, t, u int64
	e = m.G0
	b = e - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn9886(m, b+64, b+48, b+32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2144
	return
b:
	return
c:
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto d
}
func Fn1304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l int32
	var n float64
	var c, e, o, p, q, r, s, t, u, f int64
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn9876(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto d
}
func Fn1355(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, e, k, c, l int32
	var n, o float64
	var d, f, g, p, q, r, s int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	c = e + k
	n = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	o = *(*float64)(unsafe.Add(a, uint32(c)+1576))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1584)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn1424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, c, d, j, k, l, n int32
	var e, o, p, q, r, s, t int64
	var u float64
	f = m.G0
	b = f - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = i + c
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(e)
	u = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = u
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = Fn10113(m, k+406, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(l)
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == j {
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
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2096
	return
b:
	return
d:
	s = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto e
}
func Fn1436(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, d, n, o, c int32
	var p, e, f float64
	var g, q, r, s, h, t, u int64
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
	d = l + l1
	p = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	Fn9886(m, b+48, b+32, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if 1 < uint64(h+-1) {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+48))
	f = float64(0)
	c = base.F64_gt(e, f) | base.F64_lt(e, f) ^ 1
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 2128
	return
b:
	return
d:
	if base.B2i32(h == 0) != 0 {
		c = 1
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	o = Fn10003(m, b)
	a = m.M
	c = base.B2i32(o == 0)
	goto c
}
func Fn1468(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, c, k int32
	var l, n float64
	var d, e, f, o, p, q, r int64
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn1469(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, g, h, c, i, j, k int32
	var l float64
	var d, n, o, p, q, r, s, t, u, v int64
	e = m.G0
	a = e - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(f-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	c = h + l1
	l = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = l
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	n = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = n
	Fn10157(m, a+96, a+64, 660208, 4931808)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p
	Fn10157(m, a+80, a+48, 183536, 4931880)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = v
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 2176
		return
	}
a:
	return
}
func Fn1663(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i int32
	var j, k, l, n, o, c, d, e int64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j&4294967167 != 67 {
		goto d
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
c:
	c = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	d = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4687006138342834176
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4688875720426913792
	Fn10143(m, l0, 3, b+16)
	a = m.M
	m.G0 = b + 2144
	return
b:
	return
d:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn9072(m, b+64, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1664(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var f, g, q, r, s, t, u, v, w, x int64
	h = m.G0
	b = h - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	p = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	Fn9878(m, b+80, b+64, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn1760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	var h, i, j, k, l, n, o, p, q, r, s, t int64
	c = m.G0
	b = c - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(d-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	Fn1757(m, b+80, l1, b+64, b+48, b+32, float64(1))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g == 0 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2144
	return
b:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto d
}
func Fn1768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n float64
	var d, e, o, p, q, r, s, f int64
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	k = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4607182418800017408
	n = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn9876(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		f = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn1816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l int32
	var n float64
	var d, o, e, f, p, q, r, s, t, u int64
	g = m.G0
	a = g - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(h-(a+128)) < 131073 {
		goto a
	}
	Fn8678(m, a+128)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(b, uint32(c)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = n
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	o = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	Fn10157(m, a+96, a+64, 503416, 4420536)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	f = 4692596055458447360
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	p = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	r = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	u = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	Fn1813(m, l0, a+48, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2176
		return
	}
b:
	return
}
func Fn1968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, e, k, c, l int32
	var n, o float64
	var d, f, g, p, q, r, s int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	c = e + k
	n = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	o = *(*float64)(unsafe.Add(a, uint32(c)+1576))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1584)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn1998(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, j int32
	var k, l, n, o, p, q, r, c, d, e int64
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
	k = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	Fn1988(m, a+112, l1, a+16)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if n&4294967167 != 67 {
		goto d
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = p
c:
	c = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	d = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4693622312124022784
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 0
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
d:
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = r
	Fn9072(m, a+80, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2056(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l, n, o int32
	var p float64
	var d, q, e, r, s, t, u, v, f int64
	g = m.G0
	a = g - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(h-(a+128)) < 131073 {
		goto a
	}
	Fn8678(m, a+128)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	p = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = p
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	q = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q
	Fn10157(m, a+96, a+48, 711616, 5444304)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[8]))
	n = Fn10113(m, l+7284, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+80)) = base.F64_convert_i32_u(n)
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	r = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = v
	Fn9870(m, a+64, a+32, a+16, a)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		f = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = f
		*(*int64)(unsafe.Add(b, uint32(l0))) = f
		m.G0 = a + 2176
		return
	}
b:
	return
}
func Fn2095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	p = *(*float64)(unsafe.Add(a, uint32(d)+3144))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3152)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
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
	Fn9166(m, b+64, b+16, 96504, b, 4374600, 1)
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
func Fn2163(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, c, k int32
	var l, n float64
	var d, e, f, o, p, q, r int64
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn2210(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, c, k int32
	var l, n float64
	var d, e, f, o, p, q, r int64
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn2234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var g, a, h, i, j, d, k int32
	var l float64
	var c, e, f, n, o, p, q, r int64
	g = m.G0
	a = g - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(h-(a+128)) < 131073 {
		goto a
	}
	Fn8678(m, a+128)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	d = j + l1
	l = *(*float64)(unsafe.Add(b, uint32(d)+280))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = l
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	e = 2
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	f = int64(*(*uint8)(unsafe.Add(b, uint32(d)+288)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	n = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = r
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	Fn9933(m, l0, a+64, a+48, a+32, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 2176
		return
	}
b:
	return
}
func Fn2276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var f, g, q, r, s, t, u, v, w, x int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	p = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	Fn9878(m, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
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
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto d
}
func Fn2302(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, d, e, c, k, f, l, n int32
	var o, p float64
	var q, g, r, s, t int64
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
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = 2
	Fn9120(m, l0, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694199968045465600
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	if f != 0 {
		goto c
	}
	l = Fn10115(m, 892608)
	a = m.M
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(l)
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9394(m, b+32, b+16, 2610024, b)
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
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
}
func Fn2328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var f, g, q, r, s, t, u, v, w, x int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	p = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	Fn9878(m, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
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
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto d
}
func Fn2338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s, t, u int64
	e = m.G0
	b = e - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn9886(m, b+64, b+48, b+32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2144
	return
b:
	return
c:
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto d
}
func Fn2363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var f, g, q, r, s, t, u, v, w, x int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	p = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	Fn9878(m, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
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
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto d
}
func Fn2389(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, d, c, j, e, k, l int32
	var n, o float64
	var p, f, q, r, s int64
	g = m.G0
	b = g - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Fn9120(m, l0, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = n
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	if e != 0 {
		goto c
	}
	k = Fn10115(m, 518464)
	a = m.M
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(k)
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn9394(m, b+32, b+16, 2315400, b)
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
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
}
func Fn2426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, c, d, j, k, l, n int32
	var o float64
	var e, p, q, r, s, t, u int64
	f = m.G0
	b = f - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = i + c
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = o
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = Fn10113(m, k+3963, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(l)
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == j {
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
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2096
	return
b:
	return
d:
	t = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto e
}
func Fn2433(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var f, g, q, r, s, t, u, v, w, x int64
	h = m.G0
	b = h - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	p = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	Fn9878(m, b+80, b+64, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn2434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, e, k, c, l int32
	var n, o float64
	var d, f, g, p, q, r, s int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	c = e + k
	n = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	o = *(*float64)(unsafe.Add(a, uint32(c)+1544))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1552)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn2501(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, d, n, o, c int32
	var p, e, f float64
	var g, q, r, s, h, t, u int64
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
	d = l + l1
	p = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	Fn9889(m, b+48, b+32, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if 1 < uint64(h+-1) {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+48))
	f = float64(0)
	c = base.F64_gt(e, f) | base.F64_lt(e, f) ^ 1
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 2128
	return
b:
	return
d:
	if base.B2i32(h == 0) != 0 {
		c = 1
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	o = Fn10003(m, b)
	a = m.M
	c = base.B2i32(o == 0)
	goto c
}
func Fn2639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var d, a, e, f, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t, c int64
	d = m.G0
	a = d - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(e-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	j = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	Fn10157(m, a+112, a+64, 463512, 6100728)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = n
	Fn10157(m, a+96, a+48, 183536, 6100800)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	r = *(*int64)(unsafe.Add(b, uint32(l4)))
	s = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	Fn9870(m, a+80, a+32, a+16, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
		m.G0 = a + 2176
		return
	}
a:
	return
}
func Fn2680(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var f, q, g, r, s, t, u, v, w, x int64
	h = m.G0
	b = h - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	o = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = o
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+96, b+64, 741016, 5832960)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn2716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, v, w int64
	var e float64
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
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	i = *(*int32)(unsafe.Add(a, _consts[25]))
	if i != 0 {
		e = float64(87936)
		goto c
	}
	j = Fn9390(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = base.F64_convert_i32_u(j)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = e
	d = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn2717(m, b+64, l1, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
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
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2144
	return
a:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto e
}
func Fn2718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n int32
	var c, d, o, p, q, r, s, t, u, v, w int64
	var e float64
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
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	i = *(*int32)(unsafe.Add(a, _consts[26]))
	if i != 0 {
		e = float64(87808)
		goto c
	}
	j = Fn9358(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = base.F64_convert_i32_u(j)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = e
	d = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn2717(m, b+64, l1, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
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
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2144
	return
a:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto e
}
func Fn2770(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, g, h, f, d, q, r, s, t, c, i, u int32
	var e, v, w, j, x int32
	var y, z, k, A, B, C, D, E int64
	var F float64
	l = m.G0
	b = l - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(n-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	p = 2
	g = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[28]))))
	f = g * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	if uint32(q) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = d + h
	r = *(*int32)(unsafe.Add(a, _consts[31]))
	s = 72
	*(*uint8)(unsafe.Add(a, uint32(r+int32(uint32(d)>>4)))) = uint8(s)
	c = d
d:
	i = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	e = u + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	v = 0
	Fn10109(m, c, v, b+48)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	j = w + l1
	F = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = F
	k = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	Fn9878(m, b+64, b+32, b+16)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		D = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b))) = E
		Fn10112(m, c, 1, b)
		a = m.M
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
		m.G0 = b + 2144
		return
	}
b:
	return
c:
	t = Fn10019(m, h, 72)
	a = m.M
	c = t
	goto d
}
func Fn2814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k int32
	var l float64
	var c, e, n, o, p, q, r, s, t int64
	f = m.G0
	b = f - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	l = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	Fn9881(m, b+80, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto d
}
func Fn3004(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, d, e, c, f, k, l int32
	var n, o, p float64
	var q, r, g, s, t, u int64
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
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = 2
	Fn9120(m, l0, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	if f != 0 {
		goto c
	}
	k = Fn10115(m, 637480)
	a = m.M
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(k)
	s = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9394(m, b+32, b+16, 2390712, b)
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
func Fn3065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var d, a, e, f, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t, c int64
	d = m.G0
	a = d - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(e-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	j = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	Fn10157(m, a+112, a+64, 463512, 6100872)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = n
	Fn10157(m, a+96, a+48, 183536, 6100944)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	r = *(*int64)(unsafe.Add(b, uint32(l4)))
	s = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	Fn9870(m, a+80, a+32, a+16, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
		m.G0 = a + 2176
		return
	}
a:
	return
}
func Fn3068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s, t, u int64
	e = m.G0
	b = e - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn9886(m, b+64, b+48, b+32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2144
	return
b:
	return
c:
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto d
}
func Fn3207(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, i, c, j, k int32
	var l, n float64
	var o, e, p, d, q, r, s, t int64
	f = m.G0
	a = f - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(g-(a+128)) < 131073 {
		goto a
	}
	Fn8678(m, a+128)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	c = i + l1
	l = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = l
	o = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = o
	n = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = n
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	p = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p
	Fn10157(m, a+80, a+48, 111736, 5860608)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	q = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 2176
		return
	}
b:
	return
}
func Fn3252(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var f, q, g, r, s, t, u, v, w, x int64
	h = m.G0
	b = h - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	o = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = o
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+96, b+64, 741544, 5833104)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn3274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k int32
	var l float64
	var c, e, n, o, p, q, r, s, t int64
	f = m.G0
	b = f - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	l = *(*float64)(unsafe.Add(a, uint32(d)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	Fn9881(m, b+80, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto d
}
func Fn3296(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, e, c, j, d, k, l, n int32
	var o, p float64
	var q, f, r, s, t, u, v, w, x int64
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	d = e + j
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	Fn10157(m, b+64, b+48, 111688, 5555904)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn3294(m, l0, l, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn3405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, e, f, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t, c int64
	d = m.G0
	a = d - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(e-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	j = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	Fn10157(m, a+112, a+64, 463512, 6100584)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = n
	Fn10157(m, a+96, a+48, 183536, 6100656)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	r = *(*int64)(unsafe.Add(b, uint32(l3)))
	s = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	Fn9870(m, a+80, a+32, a+16, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
		m.G0 = a + 2176
		return
	}
a:
	return
}
func Fn3435(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var f, g, q, r, s, t, u, v, w, x int64
	h = m.G0
	b = h - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	p = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	Fn9878(m, b+80, b+64, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn3550(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l int32
	var n, o float64
	var e, p, q, r, d, f, s, t, u int64
	g = m.G0
	a = g - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(h-(a+128)) < 131073 {
		goto a
	}
	Fn8678(m, a+128)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = n
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	p = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	Fn9878(m, a+112, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	o = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = o
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2176
		return
	}
b:
	return
}
func Fn3614(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, g, c, d, o, e, f, p, h, i, j, q int32
	var r, s float64
	var t, u, v, w, x, y int64
	k = m.G0
	b = k - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+32)) < 131073 {
		goto a
	}
	Fn8678(m, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if t == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = o
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[33])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + p
	i = f & 65535
	j = i << 3
	u = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	s = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = s
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2080
	return
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(r)
	goto f
c:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn9162(m, b+16, b, 392, 5868240)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3641(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, c, d, j, k, l, n int32
	var e, f, o, p, q, r, s int64
	var t, u float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn8678(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	t = *(*float64)(unsafe.Add(a, uint32(d)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = t
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn9878(m, b+48, b+32, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k != 72 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	u = *(*float64)(unsafe.Add(a, uint32(b)+48))
	l = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(u))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
c:
	m.G0 = b + 2128
	return
a:
	return
d:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn9872(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3654(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, e, c, l, d, n, o int32
	var f, g, h, p, q, r, s, t int64
	var u, v, w float64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = v
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	d = e + l
	w = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = w
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn3653(m, l0, n, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn3692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var g, a, h, i, j, k int32
	var d, c, e, f, l, n int64
	g = m.G0
	a = g - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(h-(a+160)) < 131073 {
		goto b
	}
	Fn8678(m, a+160)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	f = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn9118(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn10015(m, a)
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
}
func Fn3783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k int32
	var l float64
	var d, n, o, p, q, r, s, t, u, v int64
	e = m.G0
	b = e - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = l
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn3784(m, b+64, i, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2144
	return
b:
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto d
}
func Fn3794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k int32
	var l, d, c, e, f float64
	var g, n, o, p, q, r, s int64
	h = m.G0
	b = h - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 2
	l = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(l) != 0 {
		goto c
	}
	d = float64(1)
d:
	g = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if g == 7 {
		goto e
	}
	c = float64(0)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = c
	e = float64(0)
	if base.F64_gt(c, e)|base.F64_lt(c, e) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 2
	if g == 0 {
		goto h
	}
	f = float64(0)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = f
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto j
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
k:
	m.G0 = b + 2096
	return
b:
	return
c:
	d = float64(0)
	goto d
e:
	c = d
	goto f
h:
	f = d
	goto i
j:
	r = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto k
}
func Fn3874(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l int32
	var d, c, e, f, g, n, o, p, q int64
	h = m.G0
	a = h - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(i-(a+144)) < 131073 {
		goto a
	}
	Fn8678(m, a+144)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = 4691089037333626880
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	Fn9329(m, a+128, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = g
	n = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	*(*int64)(unsafe.Add(b, uint32(a))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
	Fn9898(m, l0, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2192
		return
	}
b:
	return
}
func Fn3893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	p = *(*float64)(unsafe.Add(a, uint32(d)+952))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+960)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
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
	Fn9166(m, b+64, b+16, 96504, b, 4525872, 1)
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
func Fn3989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, k int32
	var l, n float64
	var d, e, f, o, p, q, r, s, t int64
	g = m.G0
	b = g - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn4049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s, t, u int64
	e = m.G0
	b = e - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn9878(m, b+64, b+48, b+32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2144
	return
b:
	return
c:
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto d
}
func Fn4075(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i int32
	var j, k, l, n, o, c, d, e int64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j&4294967167 != 67 {
		goto d
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
c:
	c = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	d = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4687006138342834176
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4688871322380402688
	Fn10143(m, l0, 3, b+16)
	a = m.M
	m.G0 = b + 2144
	return
b:
	return
d:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn9072(m, b+64, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k int32
	var l float64
	var d, n, o, p, q, r, s, t, u, v int64
	e = m.G0
	b = e - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = l
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn4093(m, b+64, i, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2144
	return
b:
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto d
}
func Fn4164(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, c, k int32
	var l, n float64
	var d, e, f, o, p, q, r int64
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn4166(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, e, k, c, l int32
	var n, o float64
	var d, f, g, p, q, r, s int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	c = e + k
	n = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn4351(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, e, c, l, d, n, o int32
	var f, g, h, p, q, r, s, t int64
	var u, v, w float64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = v
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	d = e + l
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	w = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = w
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn4349(m, l0, n, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn4385(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, g, c, d, o, e, f, p, h, i, j, q int32
	var r, s float64
	var t, u, v, w, x, y int64
	k = m.G0
	b = k - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+32)) < 131073 {
		goto a
	}
	Fn8678(m, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if t == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = o
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[38])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + p
	i = f & 65535
	j = i << 3
	u = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	s = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = s
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2080
	return
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(r)
	goto f
c:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn9162(m, b+16, b, 486368, 4346520)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn4407(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, d, e, c, k, f, l, n int32
	var o, p float64
	var q, g, r, s, t int64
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
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = 2
	Fn9120(m, l0, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(p)
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4693956494939389952
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	if f != 0 {
		goto c
	}
	l = Fn10115(m, 883672)
	a = m.M
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(l)
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9394(m, b+32, b+16, 2597712, b)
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
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
}
func Fn4477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var f, g, q, r, s, t, u, v, w, x int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	p = *(*float64)(unsafe.Add(a, uint32(e)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	Fn9878(m, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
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
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto d
}
func Fn4489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, e, k, c, l int32
	var n, o float64
	var d, f, g, p, q, r, s int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	c = e + k
	n = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	o = *(*float64)(unsafe.Add(a, uint32(c)+1544))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1552)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn4501(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, c, k int32
	var l, n float64
	var d, e, f, o, p, q, r int64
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn4540(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var d, e, f, n, o, p, q, r int64
	var s, t, u float64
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	s = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = u
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	p = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn4536(m, l0, k, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn4579(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, d, e, c, k, f, l, n int32
	var o, p float64
	var q, g, r, s, t int64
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
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = 2
	Fn9120(m, l0, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694199968045465600
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	if f != 0 {
		goto c
	}
	l = Fn10115(m, 892160)
	a = m.M
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(l)
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9394(m, b+32, b+16, 2609016, b)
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
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
}
func Fn4689(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, l, n int32
	var d, c, e, f, g, h, o, p int64
	i = m.G0
	a = i - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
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
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	f = 4691367763531268096
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	h = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn9118(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	Fn10015(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn4822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k int32
	var l float64
	var c, e, n, o, p, q, r, s, t int64
	f = m.G0
	b = f - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	l = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	Fn9881(m, b+80, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto d
}
func Fn4850(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, d, e, c, k, f, l, n int32
	var o, p float64
	var q, g, r, s, t int64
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
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = 2
	Fn9120(m, l0, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694199968045465600
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	if f != 0 {
		goto c
	}
	l = Fn10115(m, 892352)
	a = m.M
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(l)
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9394(m, b+32, b+16, 2609448, b)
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
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
}
func Fn4905(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, d, e, c, k, f, l, n int32
	var o, p float64
	var q, g, r, s, t int64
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
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = 2
	Fn9120(m, l0, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694199968045465600
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	if f != 0 {
		goto c
	}
	l = Fn10115(m, 892544)
	a = m.M
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(l)
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9394(m, b+32, b+16, 2609880, b)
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
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
}
func Fn4936(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, g, h, i, c, j, k int32
	var l, n, d, o, p, q, r, s, t, u int64
	var v float64
	e = m.G0
	a = e - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(f-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	l = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	Fn10157(m, a+112, a+64, 503584, 4417296)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	c = i + l1
	v = *(*float64)(unsafe.Add(b, uint32(c)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = v
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	o = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = o
	Fn10157(m, a+80, a+48, 504096, 4417368)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	Fn4937(m, l0, a+32, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 2176
		return
	}
a:
	return
}
func Fn4938(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l int32
	var n float64
	var d, o, e, f, p, q, r, s int64
	g = m.G0
	a = g - 2160
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(h-(a+112)) < 131073 {
		goto a
	}
	Fn8678(m, a+112)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(b, uint32(c)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = n
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	o = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = o
	Fn10157(m, a+80, a+48, 503416, 4420392)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	f = 4692596055458447360
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = f
	p = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	r = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	Fn4937(m, l0, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2160
		return
	}
b:
	return
}
func Fn4939(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, g, h, i, c, j, k int32
	var l, n, d, o, p, q, r, s, t, u int64
	var v float64
	e = m.G0
	a = e - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(f-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	l = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	Fn10157(m, a+112, a+64, 482192, 4421544)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	c = i + l1
	v = *(*float64)(unsafe.Add(b, uint32(c)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = v
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	o = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = o
	Fn10157(m, a+80, a+48, 504096, 4421616)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	Fn4937(m, l0, a+32, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 2176
		return
	}
a:
	return
}
func Fn5137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o int32
	var c, d, p, q, r, s, t, e int64
	var u float64
	f = m.G0
	b = f - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c == 0 {
		goto c
	}
	if c != 7 {
		goto d
	}
	u = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(u) == 0 {
		goto c
	}
d:
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = Fn10113(m, j+3981, i)
	a = m.M
	d = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(k)
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn9892(m, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto e
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
f:
	m.G0 = b + 2112
	return
a:
	return
c:
	Fn10017(m, 42, 97192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto f
}
func Fn5140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k int32
	var l float64
	var c, e, n, o, p, q, r, s, t int64
	f = m.G0
	b = f - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	l = *(*float64)(unsafe.Add(a, uint32(d)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	Fn9881(m, b+80, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto d
}
func Fn5198(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var f, q, g, r, s, t, u, v, w, x int64
	h = m.G0
	b = h - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	o = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = o
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+96, b+64, 221328, 5833248)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn5219(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j int32
	var k, l, n, o, p, c, d, e, f int64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if k&4294967167 != 67 {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
c:
	c = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	d = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	f = 4683926956029247488
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	Fn10143(m, l0, 3, b+16)
	a = m.M
	m.G0 = b + 2144
	return
b:
	return
d:
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	Fn9072(m, b+64, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k int32
	var c, l, n, o, p, q, r, s, t int64
	var u float64
	d = m.G0
	b = d - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(e-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g != 72 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*float64)(unsafe.Add(a, uint32(l3)))
	i = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(u))))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(i)
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto e
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2112
	return
b:
	return
c:
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	Fn9872(m, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto d
e:
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto f
}
func Fn5311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s, t, u int64
	e = m.G0
	b = e - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn9886(m, b+64, b+48, b+32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2144
	return
b:
	return
c:
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto d
}
func Fn5325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k int32
	var l float64
	var c, e, n, o, p, q, r, s, t int64
	f = m.G0
	b = f - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	l = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	Fn9881(m, b+80, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto d
}
func Fn5441(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h, c, i, j, k, l int32
	var n float64
	var d, o, p, q, r, s, t, u int64
	e = m.G0
	a = e - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(f-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	c = h + l1
	n = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = n
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	o = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = o
	Fn10157(m, a+96, a+48, 721928, 5649000)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	Fn10157(m, a+80, a+32, 721248, 5649072)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s
	Fn10157(m, a+64, a+16, 721928, 5649144)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn10157(m, l0, a, 137896, 5649216)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2176
		return
	}
a:
	return
}
func Fn5482(m *base.Module, l0 int32) {
	b := m.M
	var i, a, j, k, l, n int32
	var d, c, e, f, g, h, o, p int64
	i = m.G0
	a = i - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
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
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	f = 4692109796441063424
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	h = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn9118(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	Fn10015(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn5487(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, d int32
	var e, k, l, c int64
	var n, f float64
	g = m.G0
	b = g - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+32)) < 131073 {
		goto b
	}
	Fn8678(m, b+32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
b:
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto a
	}
	if e != 7 {
		goto f
	}
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto a
	}
f:
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn10157(m, b+16, b, 434784, 4445160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if c == 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+16))
	d = base.I32_trunc_sat_f64_u(f)
	if c != 7 {
		goto d
	}
	if d != 0 {
		goto d
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
e:
	m.G0 = b + 2080
	return
c:
	return
d:
	if base.I32_wrap_i64(c) != 2 {
		goto g
	}
	if d == 1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4611686018427387904
		goto e
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	goto e
}
func Fn5579(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var j, d, k, l, f, b, n, o int32
	var e, g, h, a float64
	var i int64
	_, _ = n, o
	j = m.G0
	d = j - 2048
	m.G0 = d
	if 33030144 <= uint32(d) {
		goto c
	}
	k = *(*int32)(unsafe.Add(c, _consts[2]))
	if uint32(k-d) < 131073 {
		goto c
	}
	Fn8678(m, d)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
c:
	e = *(*float64)(unsafe.Add(c, uint32(l1)))
	i = *(*int64)(unsafe.Add(c, uint32(l1)+8))
	if i != 1 {
		goto e
	}
	g = float64(1)
	if base.F64_eq(e, float64(10)) != 0 {
		a = g
		goto a
	}
	if base.F64_eq(e, float64(13)) != 0 {
		a = g
		goto a
	}
	if base.F64_eq(e, float64(8232)) != 0 {
		a = g
		goto a
	}
	if base.F64_ne(e, float64(8233)) != 0 {
		goto b
	}
	a = g
a:
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(c, uint32(l0))) = a
	m.G0 = d + 2048
	return
d:
	return
b:
	a = float64(0)
	goto a
e:
	f = base.I32_trunc_sat_f64_u(e)
	h = float64(1)
	b = base.I32_wrap_i64(i)
	n = base.B2i32(b != 1)
	if b != 1 {
		goto f
	}
	if f == 10 {
		a = h
		goto a
	}
f:
	if b != 1 {
		goto g
	}
	if f == 13 {
		a = h
		goto a
	}
g:
	o = base.B2i32(b != 1)
	if b != 1 {
		goto h
	}
	if f == 8232 {
		a = h
		goto a
	}
h:
	if b != 1 {
		goto b
	}
	if f == 8233 {
		a = h
		goto a
	}
	goto b
	goto b
}
func Fn5702(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, l int32
	var d, e, c, f, n, o, p, q, g int64
	h = m.G0
	a = h - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(i-(a+160)) < 131073 {
		goto a
	}
	Fn8678(m, a+160)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	Fn9121(m, a+144, a+64, a+48, a+32)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q
	Fn5568(m, a+80, l1, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		g = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(b, uint32(l0))) = g
		m.G0 = a + 2208
		return
	}
b:
	return
}
func Fn5896(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, l, n int32
	var d, c, e, f, g, h, o, p int64
	i = m.G0
	a = i - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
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
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	f = 4691193216060358656
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	h = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn9118(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	Fn10015(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn5902(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, l, n int32
	var d, c, e, f, g, h, o, p int64
	i = m.G0
	a = i - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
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
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	f = 4691191704231870464
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	h = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn9118(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	Fn10015(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn5908(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var c, d, n, o, p, q int64
	var r, s, e float64
	f = m.G0
	b = f - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+80)) < 131073 {
		goto b
	}
	Fn8678(m, b+80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	d = 4695426679424679936
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn8774(m, l0, b+32, b+16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_eq(r, float64(0)) != 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn9551(m, b+48, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(s))))
	if l == 1 {
		goto d
	}
	e = float64(0)
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
c:
	m.G0 = b + 2128
	return
a:
	return
d:
	e = float64(1)
	goto e
}
func Fn5915(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, l, n int32
	var d, c, e, f, g, h, o, p int64
	i = m.G0
	a = i - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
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
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	f = 4691728403345178624
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	h = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn9118(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	Fn10015(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn5965(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l, n, o int32
	var p float64
	var d, q, r, s, t, u, e int64
	f = m.G0
	b = f - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	Fn10157(m, b+80, b+32, 97528, 4490304)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	k = Fn10129(m, b+16, 249552, 3)
	a = m.M
	if k == 0 {
		goto c
	}
	Fn5933(m, b+64, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn10015(m, b)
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
	Fn5931(m, b+48, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2160
	return
}
func Fn5967(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l, n, o int32
	var p float64
	var d, q, r, s, t, u, e int64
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	Fn10157(m, b+64, b+32, 97528, 4490952)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	k = Fn10129(m, b+16, 249552, 3)
	a = m.M
	if k == 0 {
		goto c
	}
	Fn5933(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn10015(m, b)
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
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+656)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = 4693150415477276672
	Fn10056(m, l1)
	a = m.M
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2144
	return
}
func Fn5968(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l, n, o int32
	var p float64
	var d, q, r, s, t, u, e int64
	f = m.G0
	b = f - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	Fn10157(m, b+80, b+32, 97528, 4491024)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	k = Fn10129(m, b+16, 249552, 3)
	a = m.M
	if k == 0 {
		goto c
	}
	Fn5933(m, b+64, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn10015(m, b)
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
	Fn5931(m, b+48, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2160
	return
}
func Fn5987(m *base.Module, l0 int32) {
	b := m.M
	var i, a, j, k, l, n int32
	var d, c, e, f, g, h, o, p int64
	i = m.G0
	a = i - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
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
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	f = 4684439053569884160
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	h = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn9118(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	Fn10015(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn5990(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, l, n int32
	var d, c, e, f, g, h, o, p int64
	i = m.G0
	a = i - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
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
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	f = 4691112814272577536
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	h = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn9118(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	Fn10015(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn6013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, e, k, c, l int32
	var n, o float64
	var d, f, g, p, q, r, s int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	c = e + k
	n = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	o = *(*float64)(unsafe.Add(a, uint32(c)+1544))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1552)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn6038(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j int32
	var k, l, n, o, p, c, d, e, f int64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if k&4294967167 != 67 {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
c:
	c = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	d = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	f = 4687006138342834176
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	Fn10143(m, l0, 3, b+16)
	a = m.M
	m.G0 = b + 2144
	return
b:
	return
d:
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	Fn9072(m, b+64, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6041(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, l, n int32
	var d, c, e, f, g, h, o, p int64
	i = m.G0
	a = i - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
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
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	f = 4692004380763750400
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	h = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn9118(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	Fn10015(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn6073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k int32
	var l float64
	var c, e, n, o, p, q, r, s, t int64
	f = m.G0
	b = f - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	l = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	Fn9881(m, b+80, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto d
}
func Fn6097(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l, n int32
	var o, c, p, q, r, s, t, u int64
	var v float64
	_, _ = h, k
	e = m.G0
	b = e - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	v = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = v
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = Fn10113(m, j+7566, l1)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn6098(m, l0, b+64, l, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2192
		return
	}
b:
	return
}
func Fn6164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var f, g, q, r, s, t, u, v, w, x int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	p = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	Fn9878(m, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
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
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto d
}
func Fn6173(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, c, d, k, l, e, n, o int32
	var p, q float64
	var f, r, g, s, t, u, v, w int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(c+k)))
	e = c + l
	p = *(*float64)(unsafe.Add(a, uint32(e)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	Fn10157(m, b+80, b+48, 183536, 5422776)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	w = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn6224(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h, c, i, j, k, l int32
	var n float64
	var d, o, p, q, r, s, t, u int64
	e = m.G0
	a = e - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(f-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	c = h + l1
	n = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = n
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	o = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = o
	Fn10157(m, a+96, a+48, 721928, 5649360)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	Fn10157(m, a+80, a+32, 721248, 5649432)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s
	Fn10157(m, a+64, a+16, 721928, 5649504)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn10157(m, l0, a, 753968, 5649576)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2176
		return
	}
a:
	return
}
func Fn6276(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, e, k, c, l int32
	var n, o float64
	var d, f, g, p, q, r, s int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	c = e + k
	n = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn6630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var f, g, q, r, s, t, u, v, w, x int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	p = *(*float64)(unsafe.Add(a, uint32(e)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	Fn9878(m, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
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
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto d
}
func Fn6639(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, l, n int32
	var d, c, e, f, g, h, o, p int64
	i = m.G0
	a = i - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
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
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	f = 4692867634830508032
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	h = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn9118(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	Fn10015(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn6670(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	var i, j, k, l, n, o, p, q, r, s, t, u int64
	c = m.G0
	b = c - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(d-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	Fn10157(m, b+112, b+64, 368, 4512408)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	Fn10157(m, b+96, b+48, 3152, 4512480)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn9873(m, b+80, b+32, b+16, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
		u = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = u
		m.G0 = b + 2176
		return
	}
a:
	return
}
func Fn6712(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	var i, j, k, l, n, o, p, q, r, s, t, u int64
	c = m.G0
	b = c - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(d-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	Fn10157(m, b+112, b+64, 368, 4520184)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	Fn10157(m, b+96, b+48, 3152, 4520256)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn9873(m, b+80, b+32, b+16, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
		u = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = u
		m.G0 = b + 2176
		return
	}
a:
	return
}
func Fn6757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, j int32
	var d, c, e, k, l, n, o, p, q int64
	f = m.G0
	a = f - 2160
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(g-(a+112)) < 131073 {
		goto a
	}
	Fn8678(m, a+112)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	d = 4692698035161923584
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	e = 4692697073089249280
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	Fn9329(m, a+96, a+48, a+32)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if j == 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2160
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(l0))) = q
	goto d
}
func Fn6821(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, i, c, j, k, l, n int32
	var o, p float64
	var d, q, r, s, e, t, u, v int64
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
	o = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = o
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	q = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q
	Fn10157(m, a+96, a+48, 597000, 4830072)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = s
	Fn10157(m, a+80, a+32, 596928, 4830144)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = p
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	t = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	v = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a))) = v
	Fn6813(m, l0, l, a+16, a)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 2176
		return
	}
a:
	return
}
func Fn6832(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j int32
	var k, l, n, o, p, c, d, e, f int64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(h-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if k&4294967167 != 67 {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
c:
	c = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	d = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	f = 4683926956029247488
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	Fn10143(m, l0, 3, b+16)
	a = m.M
	m.G0 = b + 2144
	return
b:
	return
d:
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	Fn9072(m, b+64, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6862(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, d, l, e, f, n, o int32
	var g, c, h int64
	i = m.G0
	a = i - 2160
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(j-(a+112)) < 131073 {
		goto a
	}
	Fn8678(m, a+112)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	d = 0
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	e = 2
	f = Fn10106(m, d, e)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(l+f))) = d
	g = 4696371847107706880
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	h = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = base.I64_extend_i32_u(f) | -1618481116086272
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	n = *(*int32)(unsafe.Add(b, _consts[8]))
	Fn9927(m, l0, e, n+4336, a+40, d, a+24, a+8, 1, a+56)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 2160
		return
	}
b:
	return
}
func Fn6863(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, d, l, e, f, n, o int32
	var g, c, h int64
	i = m.G0
	a = i - 2160
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(j-(a+112)) < 131073 {
		goto a
	}
	Fn8678(m, a+112)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	d = 0
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	e = 2
	f = Fn10106(m, d, e)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(l+f))) = d
	g = 4696371847107706880
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	h = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = base.I64_extend_i32_u(f) | -1618481116086272
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	n = *(*int32)(unsafe.Add(b, _consts[8]))
	Fn9927(m, l0, e, n+4336, a+40, d, a+24, a+8, 1, a+56)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 2160
		return
	}
b:
	return
}
func Fn7009(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, l, n int32
	var d, c, e, f, g, h, o, p int64
	i = m.G0
	a = i - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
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
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	f = 4692725385513664512
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	h = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn9118(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	Fn10015(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn7072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, e, d, l, f, n int32
	var o, p float64
	var c, g, h, q, r, s, t, u, v int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	p = *(*float64)(unsafe.Add(a, uint32(f)+3160))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3168)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn7074(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var f, q, g, r, s, t, u, v, w, x int64
	h = m.G0
	b = h - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	o = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = o
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+96, b+64, 741416, 5833392)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn7108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, e, d, l, f, n int32
	var o, p float64
	var c, g, h, q, r, s, t, u, v int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	p = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn7111(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var f, q, g, r, s, t, u, v, w, x int64
	h = m.G0
	b = h - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	o = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = o
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+96, b+64, 741376, 5833536)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn7146(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i int32
	var j, k, l, n, o, c, d, e int64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j&4294967167 != 67 {
		goto d
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
c:
	c = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	d = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4686836538674249728
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4686836813552156672
	Fn10143(m, l0, 3, b+16)
	a = m.M
	m.G0 = b + 2144
	return
b:
	return
d:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn9072(m, b+64, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn7170(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, d, e, c, f, k, l int32
	var n, o, p float64
	var q, r, g, s, t, u int64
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
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = 2
	Fn9120(m, l0, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	if f != 0 {
		goto c
	}
	k = Fn10115(m, 437784)
	a = m.M
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(k)
	s = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9394(m, b+32, b+16, 2258016, b)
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
func Fn7233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, c, d, k, l, n, o, p, q int32
	var r, s, t, u, e int64
	f = m.G0
	b = f - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, i, 1)
	a = m.M
	d = j + c
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4692037915868397568
	Fn10056(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = Fn10113(m, l+4977, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(n)
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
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
c:
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn9166(m, b+32, b+16, 96504, b, 4492968, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2112
	return
}
func Fn7242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, e, d, l, f, n int32
	var o, p float64
	var c, g, h, q, r, s, t, u, v int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	p = *(*float64)(unsafe.Add(a, uint32(f)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3408)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn7282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, e, d, l, f, n int32
	var o, p float64
	var c, g, h, q, r, s, t, u, v int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	p = *(*float64)(unsafe.Add(a, uint32(f)+3304))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3312)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn7324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var h, a, i, j, k, d, l int32
	var n float64
	var c, e, f, g, o, p, q, r, s int64
	h = m.G0
	a = h - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(i-(a+128)) < 131073 {
		goto a
	}
	Fn8678(m, a+128)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	d = k + l1
	n = *(*float64)(unsafe.Add(b, uint32(d)+280))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = n
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	e = 2
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	f = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+288)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	o = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	Fn9933(m, l0, a+64, a+48, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2176
		return
	}
b:
	return
}
func Fn7480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, f, g, h, i int32
	var c, d, j, k, l, n, o, p, q, r, s, t int64
	e = m.G0
	b = e - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	d = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	Fn7481(m, b+96, l1, b+64, b+48, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto d
}
func Fn7491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, g, c, d, o, e, f, p, h, i, j, q int32
	var r, s float64
	var t, u, v, w, x, y int64
	k = m.G0
	b = k - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+32)) < 131073 {
		goto a
	}
	Fn8678(m, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if t == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = o
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[50])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + p
	i = f & 65535
	j = i << 3
	u = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	s = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = s
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2080
	return
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(r)
	goto f
c:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn9162(m, b+16, b, 97256, 3776496)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn7495(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, d, c, l, e, n, o int32
	var p, q float64
	var f, r, g, s, t, u, v, w, h int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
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
	c = d + l1
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + l
	p = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	Fn10157(m, b+96, b+48, 473552, 4293600)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	Fn9901(m, b+64, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn7524(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i int32
	var j, k, l, n, o, c, d, e int64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j&4294967167 != 67 {
		goto d
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
c:
	c = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	d = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4687006138342834176
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4688918326502490112
	Fn10143(m, l0, 3, b+16)
	a = m.M
	m.G0 = b + 2144
	return
b:
	return
d:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn9072(m, b+64, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn7611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, d, e, c, k, f, l, n int32
	var o, p float64
	var q, g, r, s, t int64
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
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = 2
	Fn9120(m, l0, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694199968045465600
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	if f != 0 {
		goto c
	}
	l = Fn10115(m, 892128)
	a = m.M
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(l)
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9394(m, b+32, b+16, 2608944, b)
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
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
}
func Fn7649(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, c, k int32
	var l, n float64
	var d, e, f, o, p, q, r int64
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn7670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var f, g, q, r, s, t, u, v, w, x int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	p = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	Fn9878(m, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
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
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto d
}
func Fn7692(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var f, q, g, r, s, t, u, v int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	o = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn10157(m, b+80, b+48, 123896, 5635392)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = p
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn7691(m, l0, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn7693(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var f, q, g, r, s, t, u, v int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	o = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn10157(m, b+80, b+48, 177440, 5635752)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = p
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn7691(m, l0, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn7707(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, d, e, c, k, f, l, n int32
	var o, p float64
	var q, g, r, s, t int64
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
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = 2
	Fn9120(m, l0, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694199968045465600
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	if f != 0 {
		goto c
	}
	l = Fn10115(m, 892320)
	a = m.M
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(l)
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9394(m, b+32, b+16, 2609376, b)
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
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
}
func Fn7942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, e, d, l, f, n int32
	var o, p float64
	var c, g, h, q, r, s, t, u, v int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	p = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
}
func Fn7969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l int32
	var n float64
	var c, e, o, p, q, r, s, t, u, f int64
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn9876(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto d
}
func Fn8095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, i int32
	var c, j, k, l, n, o, p, q, r, s, t, u int64
	var d float64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if j != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	d = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_add(d, d)
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto e
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2128
	return
b:
	return
c:
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn9558(m, b+64, b+48, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto d
e:
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto f
}
func Fn8102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k int32
	var l float64
	var c, e, n, o, p, q, r, s, t int64
	f = m.G0
	b = f - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(g-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	l = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	Fn9881(m, b+80, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto d
}
func Fn8155(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, c, k int32
	var l, n float64
	var d, e, f, o, p, q, r int64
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn8158(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, e, k, c, l int32
	var n, o float64
	var d, f, g, p, q, r, s int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	c = e + k
	n = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn8276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var f, g, q, r, s, t, u, v, w, x int64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + k
	p = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	Fn9878(m, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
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
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2160
	return
b:
	return
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto d
}
func Fn8295(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, j int32
	var d, c, e, k, l, n, o, p, q int64
	f = m.G0
	a = f - 2160
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(g-(a+112)) < 131073 {
		goto a
	}
	Fn8678(m, a+112)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	d = 4692694874065993728
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	e = 4692697073089249280
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	Fn9329(m, a+96, a+48, a+32)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if j == 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2160
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(l0))) = q
	goto d
}
func Fn8324(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, l, n int32
	var d, c, e, f, g, h, o, p int64
	i = m.G0
	a = i - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[2]))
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
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	f = 4691110340371415040
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	h = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn9118(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	Fn10015(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn8493(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, c, k int32
	var l, n float64
	var d, e, f, o, p, q, r int64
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn8629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, e, d, l, c, n, o int32
	var f, g, h, p, q, r, s, t int64
	var u, v, w float64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = u
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	c = e + l
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = v
	w = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = w
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn8627(m, l0, n, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn8631(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, d, e, l, c, n, o, p int32
	var f, g, h, q, r, s, t, u int64
	var v, w, x float64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	v = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = v
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	c = d + l
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = x
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d+n)))
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn8627(m, l0, o, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn8632(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, d, e, l, c, n, o, p int32
	var f, g, h, q, r, s, t, u int64
	var v, w, x float64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(j-(b+112)) < 131073 {
		goto a
	}
	Fn8678(m, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	v = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = v
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	c = d + l
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = x
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d+n)))
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn8627(m, l0, o, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn8660(m *base.Module, l0 float64) float64 {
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
func Fn8670(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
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
func Fn8705(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, c, d, k, l int32
	var e, f, n float64
	var o, p, g, q, r, s, h int64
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
	Fn9168(m, b+64, b+16, b)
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
	k = Fn10003(m, b+32)
	a = m.M
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn8720(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, f, e, k, l, n, o int32
	var p, q float64
	var g, c, h, d, i int64
	j = m.G0
	b = j - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = f + base.I32_trunc_sat_f64_u(p)
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(k) < 2 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(l) {
		goto d
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
a:
	d = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	i = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	if d == 0 {
		goto e
	}
	if d != 7 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(q) != 0 {
		goto b
	}
e:
	Fn10017(m, 42, 25856)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(f+n)+8))
	if c == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(b))) = h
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
b:
	m.G0 = b + 32
	return
f:
	return
}
func Fn8793(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, k, e, f, c float64
	var l, b, n, g, o, p, q, r int32
	var s, t, h, i, u, v int64
	d = float64(0)
	l = m.G0
	b = l - 96
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n != 9 {
		c = d
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn8778(m, b+80, b+32)
	a = m.M
	j = *(*float64)(unsafe.Add(a, uint32(b)+80))
	g = base.I32_trunc_sat_f64_u(j)
	if g == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o+g))))
	if p != 0 {
		c = d
		goto a
	}
b:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = 4676441755745255424
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn8791(m, b+64, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+64))
	if base.I32_trunc_sat_f64_u(k) == 94680 {
		goto d
	}
	e = float64(0)
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 6 {
		goto f
	}
	f = float64(0)
g:
	c = f
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 96
	return
c:
	return
d:
	e = float64(1)
	goto e
f:
	f = e
	goto g
}
func Fn8830(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, d, y, j, h, k, l, n, b, z, o, g, i, e, A int32
	var B, C, D, E, F, G, f, p, q, H, r, s, I int32
	var c, t, u float64
	var J, v int64
	_, _ = w, I
	w = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, _consts[65]))
	j = y + l1
	h = *(*int32)(unsafe.Add(a, _consts[66]))
	if j <= h {
		goto d
	}
	if h != 0 {
		goto e
	}
	c = float64(4096)
f:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto b
	}
	n = base.I32_trunc_sat_f64_s(c)
g:
	b = n
h:
	if b < j {
		b = b << 1
		goto h
	}
	if uint32(b) < 8193 {
		goto i
	}
	z = Fn10019(m, b, 0)
	a = m.M
	f = z
a:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 195
	p = 2147483647
	if uint32(f) < uint32(p) {
		goto j
	}
	q = p
k:
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(q)
	J = *(*int64)(unsafe.Add(a, uint32(d)+8))
	t = *(*float64)(unsafe.Add(a, uint32(d)))
	u = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(u, float64(0)) != 0 {
		goto c
	}
	H = 0
	r = *(*int32)(unsafe.Add(a, _consts[65]))
	if r == H {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, s+base.I32_trunc_sat_f64_u(t), s+base.I32_trunc_sat_f64_u(u), r)
c:
	*(*int64)(unsafe.Add(a, _consts[68])) = J
	I = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = t
	*(*int32)(unsafe.Add(a, _consts[66])) = b
d:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = d + 16
	return
b:
	if base.F64_lt(c, float64(0)) != 0 {
		goto l
	}
	k = 2147483647
m:
	if base.F64_ne(c, c) != 0 {
		goto n
	}
	l = k
o:
	n = l
	goto g
e:
	c = base.F64_convert_i32_s(h)
	goto f
l:
	k = -2147483648
	goto m
n:
	l = 0
	goto o
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[69]))))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[28]))))
	i = o * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	A = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if uint32(A) <= uint32(e) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29]))) = e + g
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[31]))
	D = 254
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(e)>>4)))) = uint8(D)
	if g == B {
		f = e
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, F+e, E, g)
	f = e
	goto a
p:
	G = Fn10019(m, g, 0)
	a = m.M
	f = G
	goto a
j:
	q = f
	goto k
}
func Fn8924(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var j, a, f, g, c, k, l, n int32
	var o, e float64
	var h, p, d, q, r, s, t, i int64
	j = m.G0
	a = j - 144
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = 72
	o = *(*float64)(unsafe.Add(b, _consts[70]))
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
	k = *(*int32)(unsafe.Add(b, _consts[65]))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = base.F64_convert_i32_s(k)
	h = 1
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = h
	p = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	Fn10112(m, f, c, a)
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
	l = *(*int32)(unsafe.Add(b, _consts[65]))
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
	Fn9292(m, a+96, a+48, a+32, a+16)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		goto e
	}
	return
}
func Fn8926(m *base.Module, l0 int32) int32 {
	var c, d, b, e, f, g, h, a int32
	c = 1
	d = l0 + -36
	if 27 < uint32(d) {
		goto d
	}
	if int32(1)<<(uint(d)%32)&134221041 != 0 {
		a = c
		goto a
	}
d:
	if uint32(l0+-91) < 4 {
		a = c
		goto a
	}
	if uint32(l0+-123) < 3 {
		a = c
		goto a
	}
	if uint32(l0+-9) < 5 {
		a = 2
		goto a
	}
	b = 3
	if l0&-18 == 44 {
		a = b
		goto a
	}
	if 95 < l0 {
		goto e
	}
	e = l0 + -37
	if 27 < uint32(e) {
		goto c
	}
	if int32(1)<<(uint(e)%32)&174063623 == 0 {
		goto c
	}
	a = b
a:
	return a
b:
	if l0&-2048 != 55296 {
		goto f
	}
	g = 3
g:
	if uint32(l0+-8203) < 4294967285 {
		goto h
	}
	h = 3
i:
	a = h
	goto a
c:
	if uint32(l0+-32) < 4 {
		a = b
		goto a
	}
	goto b
e:
	if 8231 < l0 {
		goto j
	}
	if 159 < l0 {
		goto k
	}
	if l0 == 96 {
		a = b
		goto a
	}
	if l0 != 126 {
		goto b
	}
	a = b
	goto a
j:
	if 8286 < l0 {
		goto l
	}
	f = l0 + -8232
	if 7 < uint32(f) {
		goto b
	}
	if int32(1)<<(uint(f)%32)&131 == 0 {
		goto b
	}
	a = b
	goto a
k:
	if l0 == 160 {
		a = b
		goto a
	}
	if l0 != 5760 {
		goto b
	}
	a = b
	goto a
l:
	if l0 == 8287 {
		a = b
		goto a
	}
	if l0 == 12288 {
		a = b
		goto a
	}
	if l0 == 65279 {
		a = b
		goto a
	}
	goto b
f:
	g = 0
	goto g
h:
	h = g
	goto i
}
func Fn8983(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[71]))
	k = j + 1
	*(*int32)(unsafe.Add(a, _consts[71])) = k
	A = *(*int32)(unsafe.Add(a, _consts[72]))
	if j < A {
		p = k
		goto b
	}
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[71]))
	d = *(*int32)(unsafe.Add(a, _consts[72]))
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
	*(*int32)(unsafe.Add(a, _consts[72])) = c
	n = c
f:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[73]))
	o = Fn8674(m, D, n*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[73])) = o
	if o != 0 {
		goto j
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = L + -1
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
	Fn9116(m, b+32, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto l
	}
	goto c
b:
	F = *(*int32)(unsafe.Add(a, _consts[73]))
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
	E = *(*int32)(unsafe.Add(a, _consts[71]))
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
	Fn66(m, f, u)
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
func Fn9067(m *base.Module, l0 int32, l1 int32) {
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
	i = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	Fn9293(m, b+48, b+32, b+16)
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
	if g != 4 {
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
	if g == 1 {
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
	Fn9062(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn9074(m *base.Module, l0 int32, l1 int32) {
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
	i = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	Fn9293(m, b+48, b+32, b+16)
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
	Fn9072(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn9077(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, g, h, l, n, o, p int32
	var q, r, s, c, e, i, j, d, f float64
	var t, u int64
	k = m.G0
	b = k - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn9062(m, b+16, b)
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
func Fn9146(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, g, i, z, A, j, k, h, l, n, B, c, d, o, C int32
	var D, p int32
	var q, r, s, E, F, G, H, I, J, f, K, L, N, O, t, P int64
	var Q, u, R int64
	var S, T, v, w, U, e, x, V float64
	y = m.G0
	b = y - 112
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g&-129 == 67 {
		goto a
	}
	if g < 6 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = 0
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(S) == i) == i {
		goto d
	}
a:
	Fn10017(m, 42, 60800)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn9303(m, b+96, b+48, b+32, 1083501751)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	j = 64
	k = b + j
	h = b + 16
	l = 1
	n = 0
	B = m.G0
	c = B - 128
	m.G0 = c
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = f
	d = Fn10106(m, n, 6)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = L
	Fn10112(m, d, n, c+j)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = O
	Fn10112(m, d, l, c+48)
	a = m.M
	t = 2
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	Fn10112(m, d, 2, c+32)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o != 54 {
		goto e
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.I32_trunc_sat_f64_u(T) == 89768 {
		goto f
	}
	v = float64(0)
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C == 6 {
		goto h
	}
	w = float64(0)
i:
	e = w
j:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto c
	}
	p = base.I32_trunc_sat_f64_s(e)
k:
	if p&1 != 0 {
		goto l
	}
	x = base.F64_convert_i32_s(l)
m:
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = x
	u = 1
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	R = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	Fn10112(m, d, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(d)
	m.G0 = c + 128
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	V = *(*float64)(unsafe.Add(a, uint32(b)+64))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(V))
	m.G0 = b + 112
	return
b:
	return
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	Fn9024(m, c+80, o, c+16)
	a = m.M
	U = *(*float64)(unsafe.Add(a, uint32(c)+80))
	e = U
	goto j
f:
	v = float64(1)
	goto g
h:
	w = v
	goto i
c:
	D = Fn10005(m, e)
	a = m.M
	p = D
	goto k
l:
	x = float64(4)
	goto m
}
func Fn9199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, b, K, L, N, O, ap, P, l, aq, n, o, Q, h, R, S int32
	var i, y, ar, z, A, as, T, B, U, V, at, W, p, au, q, r int32
	var X, j, Y, Z, k, C, av, D, E, aw, aa, e, s, ab, ac, F int32
	var ad, ae, ax, G, af, H, t, ag, ay, ah, f, I, J, ai, az, aA int32
	var aj, ak, al, am, an, g int32
	var aB, u, aC, v, c, aD, w, aE, x, d float64
	var aF, aG, aH, aI, aJ, aK int64
	ao = m.G0
	b = ao - 32
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*float64)(unsafe.Add(a, uint32(l0)))
	L = K + base.I32_trunc_sat_f64_u(aB)
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != -1 {
		B = N
		goto n
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	O = b + 16
	u = float64(0)
	ap = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*float64)(unsafe.Add(a, uint32(O)))
	l = P + base.I32_trunc_sat_f64_u(aC)
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = *(*int32)(unsafe.Add(a, uint32(P+(aq-n)+-4)))
	if o < ap {
		c = u
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if -1 < Q {
		A = Q
		goto g
	}
	aH = *(*int64)(unsafe.Add(a, uint32(O)+8))
	h = base.I32_wrap_i64(aH)
	if 83 <= h {
		goto o
	}
	i = 1
d:
	y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if -1 < y {
		goto p
	}
	if o < n {
		c = u
		goto b
	}
	v = base.F64_floor(base.F64_div(base.F64_convert_i32_s(o-n), base.F64_convert_i32_u(i)))
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto h
	}
	z = base.I32_trunc_sat_f64_s(v)
q:
	if z < 0 {
		c = u
		goto b
	}
	A = z
g:
	c = base.F64_convert_i32_u(A)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto i
	}
	T = base.I32_trunc_sat_f64_s(c)
r:
	B = T
n:
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = K + base.I32_trunc_sat_f64_u(aD)
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V != -1 {
		e = V
		goto s
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	w = float64(0)
	at = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*float64)(unsafe.Add(a, uint32(b)))
	p = W + base.I32_trunc_sat_f64_u(aE)
	au = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	r = *(*int32)(unsafe.Add(a, uint32(W+(au-q)+-4)))
	if r < at {
		d = w
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if -1 < X {
		E = X
		goto j
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	j = base.I32_wrap_i64(aK)
	if 83 <= j {
		goto t
	}
	k = 1
e:
	C = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if -1 < C {
		goto u
	}
	if r < q {
		d = w
		goto c
	}
	x = base.F64_floor(base.F64_div(base.F64_convert_i32_s(r-q), base.F64_convert_i32_u(k)))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto k
	}
	D = base.I32_trunc_sat_f64_s(x)
v:
	if D < 0 {
		d = w
		goto c
	}
	E = D
j:
	d = base.F64_convert_i32_u(E)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aa = base.I32_trunc_sat_f64_s(d)
w:
	e = aa
s:
	s = -1
	if B-l2 < e {
		g = s
		goto a
	}
	if e != 0 {
		goto x
	}
	g = l2
a:
	m.G0 = b + 32
	return g
o:
	if !(85 <= uint32(h)) {
		i = 2
		goto d
	}
	if !(87 <= uint32(h)) {
		i = 4
		goto d
	}
	if h == 90 {
		goto y
	}
	R = 8
z:
	if h == 89 {
		goto A
	}
	S = R
B:
	i = S
	goto d
y:
	R = 4
	goto z
A:
	S = 2
	goto B
h:
	ar = Fn10005(m, v)
	a = m.M
	z = ar
	goto q
p:
	if y*i+n <= o {
		A = y
		goto g
	}
	c = u
	goto b
i:
	as = Fn10005(m, c)
	a = m.M
	T = as
	goto r
t:
	if !(85 <= uint32(j)) {
		k = 2
		goto e
	}
	if !(87 <= uint32(j)) {
		k = 4
		goto e
	}
	if j == 90 {
		goto C
	}
	Y = 8
D:
	if j == 89 {
		goto E
	}
	Z = Y
F:
	k = Z
	goto e
C:
	Y = 4
	goto D
E:
	Z = 2
	goto F
k:
	av = Fn10005(m, x)
	a = m.M
	D = av
	goto v
u:
	if C*k+q <= r {
		E = C
		goto j
	}
	d = w
	goto c
l:
	aw = Fn10005(m, d)
	a = m.M
	aa = aw
	goto w
x:
	ab = B - e
	if ab < l2 {
		g = s
		goto a
	}
	ac = 4
	F = L + ac
	ad = F + ab
	ae = U + ac
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	G = F + l2
G:
	af = ad + 1 - G
	H = 0
	if af == H {
		f = H
		goto f
	}
	t = G
	ag = af
H:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ay == ax&255 {
		goto I
	}
	ah = ag + -1
	if ah == 0 {
		f = H
		goto f
	}
	t = t + 1
	ag = ah
	goto H
m:
	g = s
	goto a
J:
	if f == 0 {
		g = s
		goto a
	}
	if e == 0 {
		goto K
	}
	I = f
	J = ae
	ai = e
L:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aj = az - aA
	if aj != 0 {
		am = aj
		goto M
	}
	ak = 1
	al = ai + -1
	if al != 0 {
		I = I + ak
		J = J + ak
		ai = al
		goto L
	}
K:
	am = 0
M:
	if am != 0 {
		goto N
	}
	g = f - F
	goto a
f:
	goto J
I:
	f = t
	goto f
N:
	an = f + 1
	if uint32(an) <= uint32(ad) {
		G = an
		goto G
	}
	goto m
	goto m
}
func Fn9202(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h int32
	var i, j, k, l int64
	var c, d, e float64
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 1 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
c:
	c = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_eq(c, c) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
a:
	m.G0 = b + 32
	return
b:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	Fn9062(m, b+16, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
	return
d:
	d = float64(0)
	if base.F64_gt(c, d)|base.F64_lt(c, d) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto a
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*float64)(unsafe.Add(a, uint32(l0))) = c
		goto a
	}
	e = base.F64_trunc(c)
	if base.F64_ne(e, float64(0)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	goto a
}
func Fn9225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	K = Fn10005(m, n)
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
	L = Fn10005(m, b)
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
func Fn9459(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, h, i, o, p, q, r int32
	var s, t, u, c, e, j, k, d, f float64
	var v, w, l, g int64
	n = m.G0
	b = n - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn9062(m, b+16, b)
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
func Fn9508(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn9167(m, b+48, b+16, b)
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
	k = Fn10003(m, b+32)
	a = m.M
	if k != 0 {
		goto b
	}
	goto a
d:
	return
}
func Fn9643(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn9873(m, b+64, b+32, b+16, b)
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
	Fn9872(m, b+80, b+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn9676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j int32
	var k, l, n, o, p, q, r, s, t, u, c int64
	d = m.G0
	b = d - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(e-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g != 0 {
		goto c
	}
	Fn10017(m, 42, 1103040)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn9166(m, b+80, b+64, 1140952, b+48, 6341712, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn8810(m, b+80, b+32, b+16, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2144
	return
}
func Fn9702(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t int64
	c = m.G0
	a = c - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(d-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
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
	l = *(*int64)(unsafe.Add(b, _consts[76]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	n = *(*int64)(unsafe.Add(b, _consts[77]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = n
	Fn9677(m, a+112, a+64, a+48)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = p
	Fn10157(m, a+96, a+32, 1140968, 6342504)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	Fn9691(m, a+80, a+16)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	Fn9692(m, l0, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 2176
		return
	}
a:
	return
}
func Fn9710(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t int64
	c = m.G0
	a = c - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(d-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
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
	l = *(*int64)(unsafe.Add(b, _consts[76]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	n = *(*int64)(unsafe.Add(b, _consts[77]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = n
	Fn9677(m, a+112, a+64, a+48)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = p
	Fn10157(m, a+96, a+32, 1140968, 6343080)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	Fn9691(m, a+80, a+16)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	Fn10157(m, l0, a, 1110280, 6343152)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 2176
		return
	}
a:
	return
}
func Fn9800(m *base.Module, l0 int32, l1 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[2]))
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
	p = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn9881(m, b+48, b+16, b)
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
	Fn10056(m, l1)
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
func Fn9822(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[78]))
	L = *(*int32)(unsafe.Add(a, _consts[79]))
	if c != L {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[80]))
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
	n = Fn8672(m, d+16, 4)
	a = m.M
	if n != 0 {
		goto j
	}
i:
	N = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = 48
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
	j = Fn8671(m, i)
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
	*(*int32)(unsafe.Add(a, _consts[79])) = l
	*(*int32)(unsafe.Add(a, _consts[80])) = f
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
	Q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(A)&65535)%64))+-4))) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[82]))) = h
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
	R = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(D)&65535)%64))<<(uint(C)%32)+-4))) = R
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[83]))) = h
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
	*(*int32)(unsafe.Add(a, _consts[78])) = c + 1
	W = *(*int32)(unsafe.Add(a, _consts[80]))
	H = W + c<<3
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	return V
}
func Fn9846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = Fn9845(m, l2)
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
func Fn9872(m *base.Module, l0 int32, l1 int32) {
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
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(z-(b+32)) < 131073 {
		goto c
	}
	Fn8678(m, b+32)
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
	B = *(*int32)(unsafe.Add(a, _consts[0]))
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
	D = *(*int32)(unsafe.Add(a, _consts[0]))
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
	r = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn10157(m, l0, b, 352, 6352376)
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
	G = Fn10005(m, j)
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
	H = Fn10005(m, c)
	a = m.M
	v = H
	goto o
}
func Fn9970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn10000(m *base.Module, l0 int32) {
	a := m.M
	var B, b, k, C, D, E, d, l, g, F, c, n, e, G, o, h int32
	var i, H, p, q, f, j, r, s, I, t, u, v, J, K, L, w int32
	var x, y, z, N, O int32
	var A int64
	_, _, _ = B, C, N
	if l0 == 0 {
		goto b
	}
	B = 0
	b = *(*int32)(unsafe.Add(a, _consts[84]))
	k = *(*int32)(unsafe.Add(a, _consts[85]))
	if b == k {
		goto c
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[87]))
	E = *(*int32)(unsafe.Add(a, _consts[86]))
	w = b
	x = k
	y = D
	z = E
d:
	*(*int32)(unsafe.Add(a, uint32(z+(x+-1)&(w+y)<<2))) = l0
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = O + 1
b:
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if b != 0 {
		goto f
	}
	d = 64
g:
	l = d << 2
	g = Fn8672(m, l+16, 4)
	a = m.M
	if g == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(l)<<5 | 4
	c = g + 16
i:
	if c == 0 {
		goto e
	}
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[86]))
	if b == n {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, _consts[87]))
	o = b
	h = G
	i = c
k:
	H = *(*int32)(unsafe.Add(a, uint32(e+h&(b+-1)<<2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	p = o + -1
	if p != 0 {
		o = p
		h = h + 1
		i = i + 4
		goto k
	}
j:
	if e == 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(e+-8)))
	q = int32(1) << (uint(base.I32_wrap_i64(A)) % 32)
	f = e - q
	j = int32(int64(base.I32_wrap_i64(int64(uint64(A)>>5))) + int64(q))
	if 32768 < uint32(j+4) {
		goto l
	}
	r = 32 - base.I32_clz(j+3)
	s = r & 65535 << 2
	I = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(r)&65535)%64))+-4))) = I
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[82]))) = f
m:
	K = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = d
	*(*int32)(unsafe.Add(a, _consts[86])) = c
	*(*int32)(unsafe.Add(a, _consts[87])) = K
	L = *(*int32)(unsafe.Add(a, _consts[84]))
	w = L
	x = d
	y = n
	z = c
	goto d
f:
	d = b << 1
	goto g
h:
	F = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = 48
	c = F
	goto i
a:
	goto m
l:
	t = 16
	u = 32 - base.I32_clz(int32(uint32(j+65543)>>(uint(t)%32))+-1)
	v = u & 65535 << 2
	J = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(u)&65535)%64))<<(uint(t)%32)+-4))) = J
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[83]))) = f
	goto a
}
func Fn10013(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var C, D, o, b, E, c, F, G, H, k, p, I, q, r, s, t int32
	var u, e, v, f, J, w, x, K, L, N, O, l, y, d, z, n int32
	var A, g, P int32
	var Q, R, S, B, h, i, T, U, j float64
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	_ = G
	C = 0
	D = m.G0
	o = 32
	b = D - o
	m.G0 = b
	E = m.G0
	c = E - o
	m.G0 = c
	Q = *(*float64)(unsafe.Add(a, _consts[88]))
	if base.F64_ge(l0, Q) == C {
		goto b
	}
	F = 0
	R = *(*float64)(unsafe.Add(a, _consts[89]))
	if base.F64_lt(l0, R) == F {
		goto b
	}
	if b == 0 {
		goto d
	}
	G = 0
	V = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
d:
	S = *(*float64)(unsafe.Add(a, _consts[94]))
	j = S
a:
	m.G0 = c + 32
	k = base.I32_trunc_sat_f64_s(base.F64_div(j, float64(60000)))
	if k < 0 {
		goto e
	}
	p = 43
f:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(p)
	I = 10272
	*(*uint16)(unsafe.Add(a, uint32(l1)+5)) = uint16(I)
	q = k >> 31
	r = k ^ q - q
	s = 60
	t = base.I32_div_u_s(r, s)
	u = base.I32_rem_u_s(t, int32(100))
	e = 10
	v = base.I32_div_u_s(u, e)
	f = 48
	J = v | f
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(J)
	w = r - t*s
	x = base.I32_div_u_s(w&255, e)
	K = x | f
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(K)
	L = u - v*e | f
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(L)
	N = w - x*e | f
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if O != 0 {
		goto g
	}
	l = 33554813
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y != 0 {
		goto i
	}
	g = 7
c:
	P = 41
	*(*uint8)(unsafe.Add(a, uint32(l1+g))) = uint8(P)
	m.G0 = b + 32
	return g + 1
b:
	B = float64(3.6e+06)
	h = base.F64_mul(base.F64_floor(base.F64_div(l0, B)), B)
	i = Fn10010(m, h, c)
	a = m.M
	T = Fn10010(m, base.F64_add(h, float64(3.599e+06)), 0)
	a = m.M
	if base.F64_ne(i, T) != 0 {
		goto j
	}
	H = 0
	*(*float64)(unsafe.Add(a, _consts[88])) = h
	*(*float64)(unsafe.Add(a, _consts[94])) = i
	Z = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[93])) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[92])) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, _consts[91])) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, _consts[90])) = ac
	*(*float64)(unsafe.Add(a, _consts[89])) = base.F64_add(h, float64(3.6e+06))
	if b == H {
		j = i
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	j = i
	goto a
j:
	U = Fn10010(m, l0, b)
	a = m.M
	j = U
	goto a
e:
	p = 45
	goto f
i:
	d = 7
	z = y
k:
	*(*uint8)(unsafe.Add(a, uint32(l1+d))) = uint8(z)
	n = d + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l+d+-6))))
	if A == 0 {
		g = n
		goto c
	}
	if uint32(d) < 45 {
		d = n
		z = A
		goto k
	}
	g = n
	goto c
g:
	l = b
	goto h
}
func Fn10038(m *base.Module, l0 float64, l1 int32) {
	a := m.M
	var h, c, g, i, d, e, b, j, k, l, f int32
	var n float64
	_ = i
	h = *(*int32)(unsafe.Add(a, _consts[95]))
	if h == 0 {
		Fn10067(m, l0, l1)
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
	g = *(*int32)(unsafe.Add(a, _consts[96]))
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
	d = *(*int32)(unsafe.Add(a, _consts[97]))
	e = *(*int32)(unsafe.Add(a, _consts[98]))
	if e != 16 {
		goto e
	}
	b = d << 4
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = l1
	n = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = l0
	*(*int32)(unsafe.Add(a, _consts[97])) = (d + 1) & 15
	Fn10067(m, n, k)
	a = m.M
	return
a:
	return
e:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = e + 1
	f = (d + e) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99]))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100]))) = l1
	*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[101]))) = l0
	goto a
}
func Fn10046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, s, t, c, i, j, k, e, u, v, b, l, n, f, o int32
	var p, d int32
	var w, q, x, y, r int64
	g = int32(uint32(l0) >> 4)
	h = l1 << 1
	if 23 < uint32(l1+-32) {
		goto c
	}
	if uint32(l3) <= uint32(l2) {
		d = l2
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[28]))))
	t = *(*int32)(unsafe.Add(a, _consts[102]))
	c = l2
d:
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
		goto d
	}
	d = e
a:
	return d
b:
	return l3
c:
	if uint32(l3) <= uint32(l2) {
		goto b
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[103]))))
	if l4 != 0 {
		goto e
	}
	q = -1
f:
	v = *(*int32)(unsafe.Add(a, _consts[102]))
	b = l2 & -64
	l = l2
g:
	x = *(*int64)(unsafe.Add(a, uint32(u<<3+35115136+int32(uint32(b)>>3))))
	n = int32(uint32(g+b) >> 1)
	y = *(*int64)(unsafe.Add(a, uint32(v+n&2147483392+n&224)))
	r = x & (int64(-1) << (uint(base.I64_extend_i32_u(l)) % 64)) & (y ^ q)
	if r != 0 {
		goto h
	}
	f = b + 64
	if uint32(l3) <= uint32(f) {
		goto b
	}
	b = f
	l = f
	goto g
e:
	q = 0
	goto f
h:
	o = base.I32_wrap_i64(base.I64_ctz(r)) + b
	if uint32(o) < uint32(l3) {
		goto i
	}
	p = l3
j:
	d = p
	goto a
i:
	p = o
	goto j
}
func Fn10055(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, d, l, n, o, e, p, q, h, r, s, t, u, v int32
	var w, b, x, f, y, z, A, g, B, C, i, D, E, F, G int32
	_ = t
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[96]))
	if c == j {
		goto a
	}
	if l1 < 1 {
		b = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[104]))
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
	x = *(*int32)(unsafe.Add(a, _consts[104]))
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
	u = *(*int32)(unsafe.Add(a, _consts[31]))
	v = 250
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(l1)>>4)))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, _consts[96]))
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
	o = *(*int32)(unsafe.Add(a, _consts[105]))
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
	F = *(*int32)(unsafe.Add(a, _consts[31]))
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
	A = *(*int32)(unsafe.Add(a, _consts[105]))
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
func Fn10129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, C, D, E, F int64
	var G float64
	var d, H, l, n, I, o, p, e, f, q, J, K, r, s, t, u int32
	var v, b, c, w, g, h, i, x, y, z, A, j, L, N, B, O int32
	var P int32
	k = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if k&-129 != 67 {
		return 0
	}
	G = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = base.I32_trunc_sat_f64_u(G)
	if l1 == d {
		goto b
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
		goto d
	}
	if l2 != 0 {
		goto e
	}
	u = 1
f:
	return u
b:
	return 1
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	B = -4
	O = *(*int32)(unsafe.Add(a, uint32(b+l2+B)))
	P = *(*int32)(unsafe.Add(a, uint32(c+l2+B)))
	return base.B2i32(L == N) & base.B2i32(O == P)
a:
	return j
d:
	v = 4
	b = n + v
	c = l + l1 + v
	if 8 < uint32(l2+-8) {
		goto h
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	D = *(*int64)(unsafe.Add(a, uint32(c)))
	w = -8
	E = *(*int64)(unsafe.Add(a, uint32(b+l2+w)))
	F = *(*int64)(unsafe.Add(a, uint32(c+l2+w)))
	return base.B2i32(C == D) & base.B2i32(E == F)
e:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = 4
	e = o + l1 + p
	f = o + d + p
	q = l2
i:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if J != K {
		goto j
	}
	r = 1
	s = q + -1
	if s == 0 {
		t = r
		goto c
	}
	e = e + r
	f = f + 2
	q = s
	goto i
c:
	u = t
	goto f
j:
	t = 0
	goto c
h:
	if l2&-4 == 4 {
		goto g
	}
	if l2 == 0 {
		goto b
	}
	g = b
	h = c
	i = l2 + -1
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	z = base.B2i32(x == y)
	if x != y {
		j = z
		goto a
	}
	A = 1
	if i != 0 {
		g = g + A
		h = h + A
		i = i + -1
		goto k
	}
	j = z
	goto a
}
func Fn10146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, b, aa, ab, ac, i, ad, ae, af, u, v, w, x, e, y, f int32
	var j, z, k, A, B, g, C, D, E, F, G, H, I, l, n, J int32
	var K, L, N, O, P, o, h, Q, R int32
	var p, q, c, S, d, r, s, T, U, V float64
	var ag, ah, ai, aj, ak, W, X, al, am, an, t, Y int64
	Z = m.G0
	b = Z - 32
	m.G0 = b
	p = *(*float64)(unsafe.Add(a, uint32(l0)))
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if ag != 4 {
		goto c
	}
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15))))))
	i = base.B2i32(ac != aa)
f:
	q = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah != 4 {
		goto d
	}
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto d
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15))))))
	u = base.B2i32(af != ad)
g:
	if i == u {
		goto h
	}
	if i != 0 {
		goto i
	}
	v = 1
j:
	R = v
k:
	m.G0 = b + 32
	return R
c:
	i = base.F64_lt(p, float64(0))
	goto f
d:
	u = base.F64_lt(q, float64(0))
	goto g
h:
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	w = b + 16
	X = 4
	c = *(*float64)(unsafe.Add(a, uint32(b)))
	S = float64(2.251799813685248e+15)
	x = base.B2i32(W == X) & base.F64_ge(c, S)
	al = *(*int64)(unsafe.Add(a, uint32(w)+8))
	d = *(*float64)(unsafe.Add(a, uint32(w)))
	e = base.B2i32(al == X) & base.F64_ge(d, S)
	if e != 0 {
		goto e
	}
	if x != 0 {
		goto e
	}
	if base.F64_lt(d, float64(0)) != 0 {
		goto l
	}
	r = d
m:
	if base.F64_lt(c, float64(0)) != 0 {
		goto n
	}
	s = c
o:
	if base.F64_lt(r, s) != 0 {
		goto p
	}
	y = base.F64_gt(r, s)
q:
	h = y
a:
	if i != 0 {
		goto r
	}
	Q = h
s:
	R = Q
	goto k
i:
	v = -1
	goto j
e:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if e == x {
		goto t
	}
	if e != 0 {
		goto u
	}
	T = c
v:
	j = f + base.I32_trunc_sat_f64_u(base.F64_add(T, float64(-2.251799813685248e+15)))
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 2 < uint32(z) {
		k = 1
		goto w
	}
	if z != 2 {
		goto x
	}
	am = *(*int64)(unsafe.Add(a, uint32(j+8)))
	t = am
y:
	if e != 0 {
		goto z
	}
	U = d
A:
	Y = base.I64_trunc_sat_f64_u(base.F64_abs(U))
	k = base.B2i32(uint64(Y) < uint64(t)) - base.B2i32(uint64(t) < uint64(Y))
w:
	if e != 0 {
		goto B
	}
	A = 0 - k
C:
	h = A
	goto a
l:
	r = base.F64_neg(d)
	goto m
n:
	s = base.F64_neg(c)
	goto o
p:
	y = -1
	goto q
t:
	V = float64(-2.251799813685248e+15)
	B = base.I32_trunc_sat_f64_u(base.F64_add(d, V))
	g = *(*int32)(unsafe.Add(a, uint32(f+B)+4))
	C = base.I32_trunc_sat_f64_u(base.F64_add(c, V))
	D = *(*int32)(unsafe.Add(a, uint32(f+C)+4))
	if g == D {
		goto D
	}
	if uint32(g) < uint32(D) {
		goto E
	}
	E = 1
F:
	h = E
	goto a
u:
	T = d
	goto v
x:
	an = int64(*(*uint32)(unsafe.Add(a, uint32(j+8))))
	t = an
	goto y
z:
	U = c
	goto A
B:
	A = k
	goto C
D:
	F = 0
	if uint32(g+1) < 2 {
		o = F
		goto b
	}
	G = 2
	H = g << (uint(G) % 32)
	I = 4
	l = C + H + f + I
	n = B + H + f + I
	J = g + G
G:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if K != L {
		goto H
	}
	N = -4
	O = J + -1
	if uint32(O) < 3 {
		o = F
		goto b
	}
	l = l + N
	n = n + N
	J = O
	goto G
E:
	E = -1
	goto F
b:
	h = o
	goto a
H:
	if uint32(K) < uint32(L) {
		goto I
	}
	P = 1
J:
	o = P
	goto b
I:
	P = -1
	goto J
r:
	Q = 0 - h
	goto s
}
func Fn10154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, e, d, h, i, c int32
	var f, j, k, l, n, o, p, q, r, s int64
	var t, u, v, w float64
	g = m.G0
	b = g - 64
	m.G0 = b
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if f != 1 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*float64)(unsafe.Add(a, uint32(l0)))
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.B2i32(j == 1) & base.F64_eq(t, u)
a:
	m.G0 = b + 64
	return c
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(f)
	if d&-129 != 67 {
		goto c
	}
	if e&-129 == 67 {
		k = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
		l = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
		n = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b))) = n
		o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
		h = Fn10130(m, b+16, b)
		a = m.M
		c = h
		goto a
	}
c:
	if d != e {
		c = 0
		goto a
	}
	if d == 4 {
		p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
		q = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
		r = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
		s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
		i = Fn10146(m, b+48, b+32)
		a = m.M
		c = base.B2i32(i == 0)
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(l0)))
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.B2i32(base.I32_trunc_sat_f64_u(v) == base.I32_trunc_sat_f64_u(w))
	goto a
}
func Fn10156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, n, b, d, c, o, e, f, p, h, i, j, k, q int32
	var r, s float64
	var t, l, u, v, w, x, y, z int64
	g = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if t == 7 {
		goto c
	}
	c = g
d:
	if c == 0 {
		e = g
		goto e
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = o
e:
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+l4+e<<2&28)))
	if int32(uint32(f)>>16) != e {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	h = d + p
	i = f & 65535
	j = 3
	k = i << (uint(j) % 32)
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h+k+f&65528)+8)) = s
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(h+i+k&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(j) {
		goto b
	}
	Fn10056(m, c)
	a = m.M
b:
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 48
	return
c:
	c = base.I32_trunc_sat_f64_u(r)
	goto d
a:
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	m.T0[l6].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+32, b+16, l2, b, l4, l5)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto b
	}
	return
}
func Fn12871(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn6729(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn12879(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn6055(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn13168(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn511(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn13302(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn8452(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn13354(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn5671(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn14061(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn3533(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn14835(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 176
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn2508(m, l0, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn16078(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 176
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn4877(m, l0, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn16432(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 176
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn7786(m, l0, f, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn17023(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 176
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn1718(m, l0, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn17404(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 176
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn4607(m, l0, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn17405(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 176
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn2914(m, l0, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn17406(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 176
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn431(m, l0, f, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn17445(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 160
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn2147(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 160
	return
}
func Fn17450(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 160
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn1919(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 160
	return
}
func Fn17490(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 176
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn8197(m, l0, f, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn17972(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	p := m.M
	var d, e, f, g, h, i, j, a, k int32
	var b, l, c, n, o int64
	d = 35128272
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
							j = 35128280
						} else {
							j = 35128296
						}
						a = j
					} else {
						a = 35128288
					}
				} else {
					if l1 == l3 {
						g = base.B2i32(uint64(l0) < uint64(l2))
					} else {
						g = base.B2i32(l1 < l3)
					}
					if g == 0 {
						if l0^l2|(l1^l3) == 0 {
							i = 35128280
						} else {
							i = 35128296
						}
						a = i
					} else {
						a = 35128288
					}
				}
			} else {
				a = 35128280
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
func Fn17973(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	p := m.M
	var d, e, f, g, h, i, j, a, k int32
	var b, l, c, n, o int64
	d = 35128272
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
							j = 35128280
						} else {
							j = 35128296
						}
						a = j
					} else {
						a = 35128288
					}
				} else {
					if l1 == l3 {
						g = base.B2i32(uint64(l0) < uint64(l2))
					} else {
						g = base.B2i32(l1 < l3)
					}
					if g == 0 {
						if l0^l2|(l1^l3) == 0 {
							i = 35128280
						} else {
							i = 35128296
						}
						a = i
					} else {
						a = 35128288
					}
				}
			} else {
				a = 35128280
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
func Fn17976(m *base.Module, l0 int64, l1 int64) int32 {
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
