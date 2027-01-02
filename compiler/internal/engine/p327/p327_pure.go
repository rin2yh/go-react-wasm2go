package p327

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p326"
	"math"
	"unsafe"
)

func Fn24(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2947200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn57(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, e, d, l, f, n int32
	var o, p float64
	var c, g, h, q, r, s, t int64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	p = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn69(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2947272)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn100(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2947344)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn155(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, e, k, l, c, d, f, n int32
	var o, p, q, r, g, s int64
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
	e = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	c = Fn10049(m, l, 72)
	a = m.M
	d = k + c
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	f = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + f
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	Fn10109(m, c, e, b+32)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	Fn10109(m, c, 1, b+f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(c)
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn8761(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
}
func Fn179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 487128, 4348248)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, e, d, l, f, n int32
	var o, p float64
	var c, g, h, q, r, s, t int64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	p = *(*float64)(unsafe.Add(a, uint32(f)+3480))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3488)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 123464, 2694192)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2946408)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn341(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn388(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn406(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i int32
	var j, k, l, n, o, c, d, e int64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4686830766238203904
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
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
func Fn430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 123592, 4481016)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn444(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, d, e, n, o, f, p int32
	var q, r float64
	var c, g, h, s, t, i int64
	j = m.G0
	b = j - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(d+n)))
	f = d + o
	q = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = r
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn9870(m, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l0))) = i
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2945328)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 520000, 4474032)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn495(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn504(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, j, k int32
	var c, d, e, f, l, n, o, p int64
	g = m.G0
	a = g - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+144)) < 131073 {
		goto b
	}
	Fn8678(m, a+144)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	e = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	l = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn9118(m, a+128, a+64, a+48, a+32, a+16)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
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
func Fn508(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i int32
	var j, k, l, n, o, c, d, e int64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4693603757865304064
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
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
func Fn518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+752)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2948136)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+544)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2947128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2945400)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 482744, 4474104)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn689(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i int32
	var j, k, l, n, o, c, d, e int64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4693621487490301952
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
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
func Fn703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2947848)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn732(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn780(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn821(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn868(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var c, k, l, d, e, n, o, p, q int64
	var r float64
	f = m.G0
	b = f - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	Fn10157(m, b+48, b+16, 664648, 4998048)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto d
	}
	if d != 7 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.I32_trunc_sat_f64_u(r) != 0 {
		goto c
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
e:
	m.G0 = b + 2112
	return
a:
	return
c:
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn10157(m, b+32, b, 128032, 4998120)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto e
}
func Fn1021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 489872, 4375752)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn1045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2946480)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn1196(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, e, p, q, c, r, s, f, t, u, d, v, w int32
	var g, h, i, j, k, l int64
	_ = w
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if o != 0 {
		u = m.G0
		d = u - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33554495
		*(*int32)(unsafe.Add(a, uint32(d))) = 33554836
		v = *(*int32)(unsafe.Add(a, _consts[5]))
		w = Fn9991(m, v, 33554854, d)
		a = m.M
		Fn9333(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+132))
		if e < 1 {
			c = e
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l1)+128))
			g = *(*int64)(unsafe.Add(a, uint32(l1+p)+168))
			h = -2247401767174144
			if g&h != h {
				c = e
			} else {
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
				*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
				q = *(*int32)(unsafe.Add(a, uint32(l1)+132))
				c = q
			}
		}
		if c < 2 {
			f = c
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(l1)+128))
			i = *(*int64)(unsafe.Add(a, uint32(l1+r)+176))
			j = -2247401767174144
			if i&j != j {
				f = c
			} else {
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
				*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
				s = *(*int32)(unsafe.Add(a, uint32(l1)+132))
				f = s
			}
		}
		if f < 3 {
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(l1)+128))
			k = *(*int64)(unsafe.Add(a, uint32(l1+t)+184))
			l = -2247401767174144
			if k&l != l {
			} else {
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
				*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
			}
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		m.G0 = b + 16
		return
	}
}
func Fn1209(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, c, d, o, e int32
	var f, g, p, q, r int64
	var h, i, s float64
	j = m.G0
	b = j - 2064
	m.G0 = b
	if 33030144 <= uint32(b+16) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+16)) < 131073 {
		goto b
	}
	Fn8678(m, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(g+-1) {
		goto d
	}
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto a
	}
e:
	c = 48
	d = 40
f:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	e = o + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e+c))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*float64)(unsafe.Add(a, uint32(e+d)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2064
	return
c:
	return
a:
	c = 64
	d = 56
	goto f
d:
	if g == 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	n = Fn10003(m, b)
	a = m.M
	if n != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn1228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 123592, 2694480)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn1278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2946552)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn1313(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn1314(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, d, k int32
	var l, e float64
	var f, n, o, p, c, q, r int64
	g = m.G0
	b = g - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	l = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = l
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	n = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn9878(m, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(e) == 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
e:
	m.G0 = b + 2112
	return
b:
	return
c:
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto e
}
func Fn1328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2947920)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn1361(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn1375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+712))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+720)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2947992)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn1387(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, c, d, o, e int32
	var f, g, p, q, r int64
	var h, i, s float64
	j = m.G0
	b = j - 2064
	m.G0 = b
	if 33030144 <= uint32(b+16) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+16)) < 131073 {
		goto b
	}
	Fn8678(m, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(g+-1) {
		goto d
	}
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto a
	}
e:
	c = 48
	d = 40
f:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	e = o + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e+c))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*float64)(unsafe.Add(a, uint32(e+d)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2064
	return
c:
	return
a:
	c = 64
	d = 56
	goto f
d:
	if g == 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	n = Fn10003(m, b)
	a = m.M
	if n != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn1441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 123464, 4480728)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn1546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2945544)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn1645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 128456, 2759208)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn1688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+800)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2948352)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn1810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 123480, 4480800)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn1844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 112656, 2693976)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn1870(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn1906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 538280, 4474680)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn1926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i int32
	var j, k, l, n, o, c, d, e int64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4681418695128383488
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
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
func Fn1958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 520152, 4474536)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn1967(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn2021(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l int32
	var n, o float64
	var d, p, e, q, r, s, t int64
	f = m.G0
	b = f - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = n
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	p = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	Fn9915(m, l0, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	o = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = o
	if e != 0 {
		goto c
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
c:
	q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9166(m, b+48, b+16, 97256, b, 3776568, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.G0 = b + 2128
	return
}
func Fn2032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 517632, 4474392)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn2058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2945616)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn2288(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn2289(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, d, k int32
	var l, e float64
	var f, n, o, p, c, q, r int64
	g = m.G0
	b = g - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	l = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = l
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	n = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn9878(m, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(e) == 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
e:
	m.G0 = b + 2112
	return
b:
	return
c:
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto e
}
func Fn2306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+808))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+816)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2948424)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn2446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 128424, 2759280)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn2465(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, e, d, l, f, n int32
	var o, p float64
	var c, g, h, q, r, s, t int64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = o
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	p = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn2542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2945688)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn2563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 523112, 4475112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn2658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 474072, 4311960)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn2691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2945760)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn2722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 537696, 4475184)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn2734(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn2796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+824))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+832)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2948496)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn2831(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn2841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 128408, 2759640)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn2891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2945832)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn2908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 537840, 4475256)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn2936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2945904)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn2968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 537864, 4475328)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn3008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 123480, 2694264)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn3162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 123528, 2694336)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn3208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2947776)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn3243(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn3280(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, d, j, e, k, l int32
	var n float64
	var f, o, c, p, q, r, s int64
	g = m.G0
	a = g - 2160
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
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
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	j = *(*int32)(unsafe.Add(b, uint32(d+l1)))
	e = d + j
	n = *(*float64)(unsafe.Add(b, uint32(e)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = n
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	o = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = o
	Fn10157(m, a+80, a+48, 504696, 4427160)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	p = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = r
	s = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2160
		return
	}
b:
	return
}
func Fn3311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+840))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+848)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2948568)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn3341(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn3388(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn3391(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn3396(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, c, i, d, j, k int32
	var l float64
	var e, n, o, p, q, r, s, t int64
	f = m.G0
	a = f - 2144
	m.G0 = a
	if 33030144 <= uint32(a+96) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(g-(a+96)) < 131073 {
		goto a
	}
	Fn8678(m, a+96)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(b, _consts[0]))
	i = *(*int32)(unsafe.Add(b, uint32(c+l1)))
	d = c + i
	l = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(b, uint32(a)+80)) = l
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	n = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = n
	Fn10157(m, a+64, a+48, 189064, 5321688)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 2144
		return
	}
b:
	return
}
func Fn3450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+528)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2947056)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn3483(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn3487(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, c, h, i, j int32
	var k, l, n, o, p, q, r, s, t int64
	var u float64
	d = m.G0
	a = d - 2160
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(e-(a+112)) < 131073 {
		goto b
	}
	Fn8678(m, a+112)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	c = g + l1
	k = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = k
	u = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = u
	l = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = n
	Fn10157(m, a+80, a+48, 183536, 6085392)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = p
	Fn10157(m, a+64, a+32, 593888, 6085464)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	Fn9886(m, l0, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2160
		return
	}
a:
	return
}
func Fn3525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+512)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2946984)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn3556(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn3569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2945976)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn3591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 537944, 4475400)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn3601(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i int32
	var j, k, l, n, o, c, d, e int64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4691518808941133824
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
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
func Fn3607(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn3619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2946048)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn3642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 538080, 4475472)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn3657(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn3669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2946120)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn3684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 538104, 4475544)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn3731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 487272, 4348176)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn3756(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn3859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 112680, 2694048)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn3897(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn3909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 112704, 2694120)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn3944(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn3992(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn4016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 112264, 2758776)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn4068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2946192)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn4095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 538136, 4475616)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn4105(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn4122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+488))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+496)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2946912)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn4153(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn4168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+856))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+864)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2948640)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn4174(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, d, j, e, k int32
	var l, n, o, p, q, r int64
	var c, f float64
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
	Fn8678(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	d = Fn10129(m, b+32, 124312, 7)
	a = m.M
	if d != 0 {
		e = d
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	j = Fn10129(m, b+16, 124344, 6)
	a = m.M
	e = j
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_convert_i32_s(e)
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	f = float64(0)
	if base.F64_gt(c, f)|base.F64_lt(c, f) != 0 {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	k = Fn10129(m, b, 124328, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(k)
d:
	m.G0 = b + 2096
	return
b:
	return
}
func Fn4207(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn4250(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn4284(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, d, j, e, k, l int32
	var n float64
	var f, o, c, p, q, r, s int64
	g = m.G0
	a = g - 2160
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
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
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	j = *(*int32)(unsafe.Add(b, uint32(d+l1)))
	e = d + j
	n = *(*float64)(unsafe.Add(b, uint32(e)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = n
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	o = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = o
	Fn10157(m, a+80, a+48, 504696, 4427448)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	p = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = r
	s = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2160
		return
	}
b:
	return
}
func Fn4299(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn4316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+880)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2948712)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn4366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+888))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+896)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2948784)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn4395(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn4423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	var i, j, k, l, n, o, p, q, r, s int64
	c = m.G0
	b = c - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(d-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	i = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	Fn4421(m, b+80, l1, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+64, b+32, 318752, 3675120)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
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
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2144
	return
a:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn4461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2946264)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn4479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 520072, 4474248)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn4492(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn4539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2945472)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn4561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 520056, 4474176)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn4570(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn4590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2946336)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn4607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 537720, 4475688)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn4682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2946840)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn4739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 474488, 4305048)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn4754(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn4790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 473744, 4311816)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn4874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, c, i int32
	var d float64
	var e, j, k, l, n, o, p int64
	f = m.G0
	b = f - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	d = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if e != 1 {
		goto d
	}
	c = base.F64_eq(d, float64(4))
b:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(c)
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto e
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2096
	return
c:
	return
d:
	if base.I32_wrap_i64(e) != 1 {
		c = 0
		goto b
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(d) == 4)
	goto b
e:
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto f
}
func Fn4954(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn4973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l int32
	var c, d, n, o, p, q, r, s int64
	var t float64
	e = m.G0
	b = e - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(f-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d == c {
		goto d
	}
	if d != 7 {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(t) != 0 {
		goto c
	}
d:
	Fn10017(m, 42, 97192)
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(i+l1)))
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	Fn4974(m, b+48, j, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn9891(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.G0 = b + 2112
	return
}
func Fn5058(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn5073(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k int32
	var l float64
	var c, e, n, o, p, q, r int64
	f = m.G0
	b = f - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	Fn9870(m, b+80, b+48, b+32, b+16)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		q = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
		r = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b))) = r
		k = Fn10129(m, b, 211864, 15)
		a = m.M
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(k)
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn5103(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn5122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2948856)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn5201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn5246(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn5298(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, e, d, l, f, n int32
	var o, p float64
	var c, g, h, q, r, s, t int64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	p = *(*float64)(unsafe.Add(a, uint32(f)+3768))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3776)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn5351(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn5419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2946696)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn5450(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, e, d, l, f, n int32
	var o, p float64
	var c, g, h, q, r, s, t int64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	p = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn5456(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, c, h, i, j int32
	var k, l, n, o, p, q, r, s, t int64
	var u float64
	d = m.G0
	a = d - 2160
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(e-(a+112)) < 131073 {
		goto b
	}
	Fn8678(m, a+112)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	c = g + l1
	k = int64(*(*uint8)(unsafe.Add(b, uint32(c)+1232)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = k
	u = *(*float64)(unsafe.Add(b, uint32(c)+1224))
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = u
	l = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = n
	Fn10157(m, a+80, a+48, 3152, 5390520)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = p
	Fn10157(m, a+64, a+32, 3152, 5390592)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	Fn9886(m, l0, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2160
		return
	}
a:
	return
}
func Fn5459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 177664, 2758920)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn5518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var c, a, d, e, f, g, h int32
	var i, j, k, l, n, o, p, q, r, s int64
	c = m.G0
	a = c - 2144
	m.G0 = a
	if 33030144 <= uint32(a+96) {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(d-(a+96)) < 131073 {
		goto b
	}
	Fn8678(m, a+96)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	i = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = j
	Fn10157(m, a+80, a+48, 183536, 4671024)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	Fn5512(m, a+64, a, a+32)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if h == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	q = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2144
	return
a:
	return
c:
	r = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(l0))) = s
	goto d
}
func Fn5984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 244040, 4474608)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn5992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 128528, 2758848)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn6013(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, c, j, k int32
	var l float64
	var d, n, o, p, q, r, s, t, e int64
	f = m.G0
	a = f - 2160
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[1]))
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
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	c = i + l1
	l = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = l
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	n = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = n
	Fn10157(m, a+80, a+48, 457408, 4262640)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	Fn9870(m, a+64, a+32, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		e = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
		*(*int64)(unsafe.Add(b, uint32(l0))) = e
		m.G0 = a + 2160
		return
	}
b:
	return
}
func Fn6014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 471408, 4311888)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn6095(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n int32
	var g, o, p, q, r, c, d int64
	var e, f float64
	h = m.G0
	b = h - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+48)) < 131073 {
		goto b
	}
	Fn8678(m, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 5 {
		goto e
	}
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn9238(m, b+32, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto f
	}
	if c != 7 {
		f = e
		d = c
		goto d
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		f = e
		d = c
		goto d
	}
f:
	f = float64(0)
	d = 195
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2096
	return
a:
	return
e:
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn10157(m, b+32, b+16, 592344, 5436672)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 166864, 2759352)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn6169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 490328, 4379928)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn6196(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i int32
	var j, k, l, n, o, c, d, e int64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4664559333583880192
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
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
func Fn6202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2946768)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn6232(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, e, d, l, f, n int32
	var o, p float64
	var c, g, h, q, r, s, t int64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	p = *(*float64)(unsafe.Add(a, uint32(f)+3096))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3104)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn6267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 520096, 4474320)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn6283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 112408, 2759424)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn6298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 501528, 4380072)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn6647(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, e, d, l, f, n int32
	var o, p float64
	var c, g, h, q, r, s, t int64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	p = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn6674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 520120, 4474464)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn6701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 166832, 2759496)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn6712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 490168, 4380144)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn6760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 488904, 4380216)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn6787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2945184)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn6801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 504616, 4473888)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn6834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2945256)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn6869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 519968, 4473960)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn6951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 112704, 4480656)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn7085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+656)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2947632)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn7182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 123528, 4480872)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn7331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 538296, 4474752)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn7371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 102032, 3940368)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn7455(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, h, f, d, o, p, q, r, c, i, s int32
	var e, t, u int32
	var v, w, x, y, z, A, B, C int64
	j = m.G0
	b = j - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	n = 2
	g = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[12]))))
	f = g * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	if uint32(o) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))) = d + h
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	q = 72
	*(*uint8)(unsafe.Add(a, uint32(p+int32(uint32(d)>>4)))) = uint8(q)
	c = d
d:
	i = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	e = s + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	Fn10157(m, b+80, b+48, 708576, 5417664)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	Fn7439(m, b+64, b+32)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		z = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
		Fn10112(m, c, 0, b+16)
		a = m.M
		B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
		C = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b))) = C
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
	r = Fn10019(m, h, 72)
	a = m.M
	c = r
	goto d
}
func Fn7466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+760))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+768)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2948208)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn7713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2948280)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn7819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+608)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2947416)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn7896(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, e, d, l, f, n int32
	var o, p float64
	var c, g, h, q, r, s, t int64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	p = *(*float64)(unsafe.Add(a, uint32(f)+3528))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn7929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 112656, 4480512)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn7993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 112680, 4480584)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn8016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 128504, 2758992)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn8076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 112280, 2759064)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn8120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 123560, 2694408)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn8169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+624)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2947488)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn8263(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, e, d, l, f, n int32
	var o, p float64
	var c, g, h, q, r, s, t int64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	p = *(*float64)(unsafe.Add(a, uint32(f)+2968))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2976)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 2160
		return
	}
b:
	return
}
func Fn8277(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, e, f int32
	var c, g, h float64
	var d int64
	i = m.G0
	b = i - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-b) < 131073 {
		goto a
	}
	Fn8678(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
a:
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d != 1 {
		goto e
	}
	e = base.F64_eq(c, float64(91))
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	g = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) != 0 {
		goto f
	}
	if d != 1 {
		goto g
	}
	f = base.F64_eq(c, float64(123))
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
f:
	m.G0 = b + 2048
	return
d:
	return
e:
	if base.I32_wrap_i64(d) != 1 {
		e = 0
		goto b
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(c) == 91)
	goto b
g:
	if base.I32_wrap_i64(d) != 1 {
		f = 0
		goto c
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(c) == 123)
	goto c
}
func Fn8282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 102240, 3948360)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn8318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+728))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+736)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2948064)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn8323(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, j, c int32
	var d, k, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(f-(b+80)) < 131073 {
		goto b
	}
	Fn8678(m, b+80)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn10157(m, b+64, b+32, 97528, 3246720)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	i = Fn10129(m, b+16, 102184, 18)
	a = m.M
	if i == 0 {
		c = l2
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	Fn10157(m, b+48, b, 133880, 3246792)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = b + 48
c:
	r = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2128
	return
a:
	return
}
func Fn8385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 123560, 4480944)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn8462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2947560)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn8489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, g, o int32
	var h, i, p, q, r, c, d int64
	var s, e, f float64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9878(m, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if c != 7 {
		d = c
		f = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		d = c
		f = e
		goto c
	}
d:
	d = 7
	f = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2112
	return
b:
	return
}
func Fn8555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 128488, 2759136)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn8601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 6328, 2946624)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2128
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto d
}
func Fn8666(m *base.Module, l0 float64) float64 {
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
func Fn8690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, d, k, l int32
	var e, c, n, o int64
	f = 0
	g = m.G0
	b = g - 128
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = h + 1
	*(*int32)(unsafe.Add(a, _consts[17])) = f
	e = 0
	*(*int64)(unsafe.Add(a, _consts[18])) = e
	i = 0
	*(*int64)(unsafe.Add(a, _consts[19])) = e
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	if j == i {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = 1
	*(*int32)(unsafe.Add(a, _consts[20])) = d
	Fn10032(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[21])) = d
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(l0)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	n = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn9895(m, b+48, b+32, b+16, b, 3, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn9171(m, b+48)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 128
		return 35200672
	}
b:
	return 0
}
func Fn8754(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, c, h, i, j int32
	var k, l, n, o, d, p, q, r, s, t int64
	var e float64
	f = m.G0
	b = f - 112
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 12 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	c = Fn8755(m, b+64, b+48)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != -1 {
		goto c
	}
	e = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 112
	return
b:
	Fn10017(m, 42, 50904)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_s(c)
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn9429(m, b+80, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		e = float64(1)
		goto d
	}
a:
	return
}
func Fn8773(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, d, f, g, o, p, q, r, s, t, h int32
	var u, v, i, w, c float64
	var x, y, j, e, k int64
	_ = p
	l = m.G0
	b = l - 32
	m.G0 = b
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = u
c:
	d = base.I32_trunc_sat_f64_u(i)
	f = n + d
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if g&16 != 0 {
		goto d
	}
	o = g | 16
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(o)
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = q + 1
d:
	if d == base.I32_trunc_sat_f64_u(v) {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn8752(m, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if base.I32_wrap_i64(j) == 0 {
		goto e
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+16))
	c = w
	e = j
f:
	h = base.I32_trunc_sat_f64_u(c)
	if h == d {
		goto a
	}
	if e&4294967295 != 7 {
		goto a
	}
	if h == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l1))) = c
	i = c
	goto c
g:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 32
	return
a:
	goto g
b:
	return
e:
	s = Fn9364(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = base.F64_convert_i32_u(s)
	e = 7
	goto f
}
func Fn8801(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, c, h, i, j int32
	var k, l, n, o, d, p, q, r, s, t int64
	var e float64
	f = m.G0
	b = f - 112
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 11 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	c = Fn8755(m, b+64, b+48)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != -1 {
		goto c
	}
	e = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 112
	return
b:
	Fn10017(m, 42, 50848)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_s(c)
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn9429(m, b+80, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		e = float64(1)
		goto d
	}
a:
	return
}
func Fn8865(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k int32
	var l, n, c, e, f, g, d float64
	var o, p int64
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 1 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = l
c:
	e = float64(0)
	if base.F64_gt(c, e)|base.F64_lt(c, e) != 1 {
		d = e
		goto a
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto d
	}
	d = c
a:
	if base.F64_lt(d, float64(0)) != 0 {
		goto e
	}
	if base.F64_gt(d, float64(9.007199254740991e+15)) == 0 {
		goto f
	}
e:
	Fn10017(m, 45, 52128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn9062(m, b+16, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		n = *(*float64)(unsafe.Add(a, uint32(b)+16))
		c = n
		goto c
	}
g:
	return
d:
	f = float64(0)
	g = base.F64_trunc(c)
	if base.F64_eq(g, f) != 0 {
		d = f
		goto a
	}
	d = g
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 32
	return
}
func Fn8925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, i, t, u, j, k, v, w, l, n, d, o, e, f, c int32
	var p, g, h, q int32
	var r float64
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	b = s + l0
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_eq(r, float64(0)) != 0 {
		k = b + l2
		v = 92
		*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(v)
		w = base.B2i32(l3 < 256)
		if l3 < 256 {
			l = 120
		} else {
			l = 117
		}
		*(*uint8)(unsafe.Add(a, uint32(k+5))) = uint8(l)
		n = w
	} else {
		i = b + l2<<1
		t = 92
		*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(t)
		u = base.B2i32(l3 < 256)
		if l3 < 256 {
			j = 120
		} else {
			j = 117
		}
		*(*uint16)(unsafe.Add(a, uint32(i+6))) = uint16(j)
		n = u
	}
	if n != 0 {
		d = 1
	} else {
		d = 3
	}
	o = 1
	e = d << 2
	f = b + l2<<(uint(o)%32) + 8
	c = l2
	p = d + o
	for {
		g = l3 >> (uint(e&28) % 32) & 15
		if uint32(g) < 10 {
			h = g | 48
		} else {
			h = g + 87
		}
		if base.F64_eq(r, float64(0)) != 0 {
			*(*uint8)(unsafe.Add(a, uint32(b+6+c))) = uint8(h)
		} else {
			*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(h)
		}
		q = p + -1
		if 0 < q {
			e = e + -4
			f = f + 2
			c = c + 1
			p = q
			continue
		}
		break
		break
	}
	return c + 3
}
func Fn9038(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, f, g, h, i, d, j, q, r, s, t, k, l, n, u int32
	var c, o int64
	var v, e float64
	_ = r
	p = m.G0
	b = p - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + l1
	c = *(*int64)(unsafe.Add(a, uint32(g)))
	if 18444492273895866367 < uint64(c) {
		if c&4398046511104 == 0 {
			e = base.F64_convert_i32_u(base.I32_wrap_i64(c))
		} else {
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
			*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
			v = *(*float64)(unsafe.Add(a, uint32(b)))
			e = v
		}
	} else {
		e = base.F64_reinterpret_i64(c)
	}
	h = base.I32_trunc_sat_f64_u(e)
	i = 2147483647
	if uint32(h) < uint32(i) {
		d = h
	} else {
		d = i
	}
	j = (int32(uint32(d)>>16) ^ d) * 2146121005
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[25]))
	t = *(*int32)(unsafe.Add(a, _consts[26]))
	k = int32(uint32(j)>>15) ^ q ^ j
	for {
		l = k & (t + -1)
		n = f + s + l<<2
		u = *(*int32)(unsafe.Add(a, uint32(n)))
		if u != 0 {
			k = l + 1
			continue
		}
		break
		break
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(n))) = l2 + 1
	m.G0 = b + 16
	return
}
func Fn9120(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, s, l, t, u, H, b, e, I, J, K, n, L, v, o, h int32
	var N, O, w, P, Q, R, S, x, y, p, i, T, U, V, z, W int32
	var c, f, X, Y, Z, q, aa, A, r, j, ab, ac, B, ad, ae, af int32
	var ag, g, ah, ai, k, C, D, E int32
	var aj, ak, F, al, am, an, ao, G, ap, aq int64
	_, _, _, _, _, _ = J, P, S, Y, ad, ag
	if 8 < l1 {
		goto f
	}
	d = l1
g:
	s = 9
	if d < s {
		goto h
	}
	l = d * s
i:
	t = l + 16
	if uint32(t) < 8193 {
		goto j
	}
	u = 7
	H = m.G0
	b = H - 32
	m.G0 = b
	e = t
b:
	I = *(*int32)(unsafe.Add(a, _consts[27]))
	if I != 0 {
		goto k
	}
	Fn10023(m)
	a = m.M
	goto b
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	k = ai + g
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ah)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	C = g + 16
	D = 2147483647
	if uint32(C) < uint32(D) {
		goto l
	}
	E = D
m:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = E
	return
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+23)>>3))+uint32(_consts[28]))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[12]))))
	p = x * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	T = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	if uint32(T) <= uint32(i) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13]))) = i + y
	U = *(*int32)(unsafe.Add(a, _consts[15]))
	V = 7
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(i)>>4)))) = uint8(V)
	g = i
	goto a
f:
	d = (l1 + 7) & 2147483640
	goto g
h:
	l = d<<3 + 8
	goto i
o:
	g = w
	goto a
p:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = Q
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	am = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(am) >> 20)
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	S = Fn9991(m, R, 33555012, b)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13]))) = h + v
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(h)>>4)))) = uint8(u)
	w = h
	goto c
k:
	J = 0
	aj = *(*int64)(unsafe.Add(a, _consts[31]))
	ak = *(*int64)(unsafe.Add(a, _consts[32]))
	F = aj + ak
	al = Fn10050(m)
	a = m.M
	if F < al {
		goto r
	}
	*(*int64)(unsafe.Add(a, _consts[31])) = 0
	Fn10051(m, F)
	a = m.M
r:
	if !(uint32(e) < 8193) {
		K = Fn10052(m, e, u)
		a = m.M
		w = K
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[28]))))
	L = Fn10048(m, n)
	a = m.M
	if L == 0 {
		goto p
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[12]))))
	o = n * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	N = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	if uint32(N) <= uint32(h) {
		e = v
		goto b
	}
	goto q
n:
	z = 7
	W = m.G0
	c = W - 32
	m.G0 = c
	f = y
d:
	X = *(*int32)(unsafe.Add(a, _consts[27]))
	if X != 0 {
		goto s
	}
	Fn10023(m)
	a = m.M
	goto d
t:
	g = B
	goto a
u:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ae
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	aq = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aq) >> 20)
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = Fn9991(m, af, 33555012, c)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13]))) = j + A
	ac = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(j)>>4)))) = uint8(z)
	B = j
	goto e
s:
	Y = 0
	an = *(*int64)(unsafe.Add(a, _consts[31]))
	ao = *(*int64)(unsafe.Add(a, _consts[32]))
	G = an + ao
	ap = Fn10050(m)
	a = m.M
	if G < ap {
		goto w
	}
	*(*int64)(unsafe.Add(a, _consts[31])) = 0
	Fn10051(m, G)
	a = m.M
w:
	if !(uint32(f) < 8193) {
		Z = Fn10052(m, f, z)
		a = m.M
		B = Z
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[28]))))
	aa = Fn10048(m, q)
	a = m.M
	if aa == 0 {
		goto u
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[12]))))
	r = q * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	if uint32(ab) <= uint32(j) {
		f = A
		goto d
	}
	goto v
l:
	E = C
	goto m
}
func Fn9245(m *base.Module, l0 int32, l1 int32) {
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
	av = *(*float64)(unsafe.Add(a, _consts[33]))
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
			aw = *(*float64)(unsafe.Add(a, _consts[33]))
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
					Fn9245(m, n, r)
					a = m.M
					at = 0
					ax = *(*float64)(unsafe.Add(a, _consts[33]))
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
			ay = *(*float64)(unsafe.Add(a, _consts[33]))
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
func Fn9348(m *base.Module) int32 {
	b := m.M
	var g, a, h, i, j, k, l int32
	var c, d, e, f, n, o, p, q, r int64
	g = m.G0
	a = g - 144
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = *(*int32)(unsafe.Add(b, _consts[34]))
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[34])) = 1
	d = 4680767234488926208
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	Fn9295(m, a+128, a+48)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4645322278144311296
	j = Fn9349(m)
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
	Fn9136(m, a+64, a+32, a+16, a, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = a + 144
	return 87760
a:
	return 0
}
func Fn9350(m *base.Module) int32 {
	b := m.M
	var g, a, h, i, j, k, l int32
	var c, d, e, f, n, o, p, q, r int64
	g = m.G0
	a = g - 144
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = *(*int32)(unsafe.Add(b, _consts[35]))
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[35])) = 1
	d = 4680767784244740096
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	Fn9295(m, a+128, a+48)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4645322278144311296
	j = Fn9351(m)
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
	Fn9136(m, a+64, a+32, a+16, a, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = a + 144
	return 87768
a:
	return 0
}
func Fn9354(m *base.Module) int32 {
	b := m.M
	var g, a, h, i, j, k, l int32
	var c, d, e, f, n, o, p, q, r int64
	g = m.G0
	a = g - 144
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = *(*int32)(unsafe.Add(b, _consts[36]))
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[36])) = 1
	d = 4680769433512181760
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	Fn9295(m, a+128, a+48)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4645322278144311296
	j = Fn9355(m)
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
	Fn9136(m, a+64, a+32, a+16, a, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = a + 144
	return 87792
a:
	return 0
}
func Fn9390(m *base.Module) int32 {
	b := m.M
	var g, a, h, i, j, k, l int32
	var c, d, e, f, n, o, p, q, r int64
	g = m.G0
	a = g - 144
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = *(*int32)(unsafe.Add(b, _consts[37]))
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[37])) = 1
	d = 4680779329116831744
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	Fn9295(m, a+128, a+48)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4645322278144311296
	j = Fn9391(m)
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
	Fn9136(m, a+64, a+32, a+16, a, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = a + 144
	return 87936
a:
	return 0
}
func Fn9392(m *base.Module) int32 {
	b := m.M
	var g, a, h, i, j, k, l int32
	var c, d, e, f, n, o, p, q, r int64
	g = m.G0
	a = g - 144
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	h = *(*int32)(unsafe.Add(b, _consts[38]))
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[38])) = 1
	d = 4680779878872645632
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	Fn9295(m, a+128, a+48)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4645322278144311296
	j = Fn9393(m)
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
	Fn9136(m, a+64, a+32, a+16, a, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = a + 144
	return 87944
a:
	return 0
}
func Fn9415(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn9062(m, b+32, b+16)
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
	Fn9062(m, b+32, b)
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
		H = Fn8667(m, d)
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
		I = *(*float64)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[39])))
		c = I
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[40])))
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
	J = Fn8667(m, base.F64_abs(base.F64_div(d, f)))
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
func Fn9532(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, H, g, p, k, c, q, r, s, b, l, h, n, t, u, d int32
	var e, v, w, x, I, f, y, J, z, A, o, i, K, L, N, O int32
	var j, B, C, D, E, F int32
	var P, Q float64
	var R, S int64
	G = 0
	H = m.G0
	g = H - 16
	m.G0 = g
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = base.I32_trunc_sat_f64_u(P)
	c = *(*int32)(unsafe.Add(a, uint32(p+k)))
	if c < 1 {
		d = G
		e = c
		goto a
	}
	q = 2147483647
	if uint32(k) < uint32(q) {
		goto e
	}
	r = q
f:
	s = r + p
	b = 0
g:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(s+4+b))))
	if uint32(l+-9) < 5 {
		goto b
	}
	if l == 32 {
		goto b
	}
	if l == 160 {
		goto b
	}
	if c <= b {
		d = b
		e = c
		goto a
	}
	h = c
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(s+3+h))))
	if uint32(n+-9) < 5 {
		goto c
	}
	if n == 160 {
		goto c
	}
	if n != 32 {
		d = b
		e = h
		goto a
	}
c:
	t = h + -1
	if b < t {
		h = t
		goto h
	}
	d = b
	e = b
a:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(g))) = S
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*float64)(unsafe.Add(a, uint32(g)))
	w = base.I32_trunc_sat_f64_u(Q)
	x = v + w
	if d != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if e == I {
		F = w
		goto j
	}
i:
	f = e - d
	y = f + 6
	if uint32(y) < 8193 {
		goto k
	}
	J = Fn10019(m, y, 195)
	a = m.M
	j = J
d:
	B = v + j
	if f == 0 {
		goto l
	}
	C = 4
	base.MemoryCopy(m, B+C, x+d+C, f)
l:
	D = 0
	if D < f {
		goto m
	}
	E = D
n:
	*(*int32)(unsafe.Add(a, uint32(B))) = E
	F = j
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(F)
	m.G0 = g + 16
	return
e:
	r = k
	goto f
o:
	d = c
	e = c
	goto a
b:
	u = b + 1
	if c != u {
		b = u
		goto g
	}
	goto o
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[28]))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[12]))))
	o = z * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	K = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	if !(uint32(K) <= uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13]))) = i + A
		L = *(*int32)(unsafe.Add(a, _consts[15]))
		N = 195
		*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(i)>>4)))) = uint8(N)
		j = i
		goto d
	}
	O = Fn10019(m, A, 195)
	a = m.M
	j = O
	goto d
m:
	E = f
	goto n
}
func Fn9570(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i int32
	var j, k, c, e, f, d float64
	var l, n int64
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 1 {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = j
d:
	e = float64(0)
	if base.F64_gt(c, e)|base.F64_lt(c, e) != 1 {
		goto a
	}
	if base.F64_eq(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		d = c
		goto e
	}
	f = base.F64_trunc(c)
	if base.F64_eq(f, float64(0)) != 0 {
		goto a
	}
	d = f
e:
	if base.F64_le(d, float64(0)) == 0 {
		goto f
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 32
	return
c:
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn9062(m, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		k = *(*float64)(unsafe.Add(a, uint32(b)+16))
		c = k
		goto d
	}
	return
f:
	if base.F64_gt(d, float64(9.007199254740991e+15)) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4845873199050653695
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto b
}
func Fn9582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, s, t, K, k, f, u, v, L, b, d, N, O, P, l, Q int32
	var w, n, g, R, S, x, T, U, V, W, y, z, o, h, X, Y int32
	var Z, A, aa, c, e, ab, ac, ad, p, ae, B, q, i, af, ag, C int32
	var ah, ai, aj, ak, j, D, E, F, G, H int32
	var al float64
	var am, an, I, ao, ap, aq, ar, J, as, at int64
	_, _, _, _, _, _ = O, T, W, ac, ah, ak
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(al)
	t = r + s
	if l2 != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if l3 == K {
		H = s
		goto b
	}
g:
	k = l3 - l2
	f = k << 1
	u = f + 6
	if uint32(u) < 8193 {
		goto h
	}
	v = 67
	L = m.G0
	b = L - 32
	m.G0 = b
	d = u
c:
	N = *(*int32)(unsafe.Add(a, _consts[27]))
	if N != 0 {
		goto i
	}
	Fn10023(m)
	a = m.M
	goto c
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(H)
	return
a:
	D = r + j
	if f == 0 {
		goto j
	}
	E = 4
	base.MemoryCopy(m, D+E, t+l2<<1+E, f)
j:
	F = 0
	if F < k {
		goto k
	}
	G = F
l:
	*(*int32)(unsafe.Add(a, uint32(D))) = G
	H = j
	goto b
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[28]))))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[12]))))
	o = y * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	X = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	if uint32(X) <= uint32(h) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13]))) = h + z
	Y = *(*int32)(unsafe.Add(a, _consts[15]))
	Z = 67
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(h)>>4)))) = uint8(Z)
	j = h
	goto a
n:
	j = x
	goto a
o:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = U
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	ap = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(ap) >> 20)
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	W = Fn9991(m, V, 33555012, b)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 32
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13]))) = g + w
	S = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(g)>>4)))) = uint8(v)
	x = g
	goto d
i:
	O = 0
	am = *(*int64)(unsafe.Add(a, _consts[31]))
	an = *(*int64)(unsafe.Add(a, _consts[32]))
	I = am + an
	ao = Fn10050(m)
	a = m.M
	if I < ao {
		goto q
	}
	*(*int64)(unsafe.Add(a, _consts[31])) = 0
	Fn10051(m, I)
	a = m.M
q:
	if !(uint32(d) < 8193) {
		P = Fn10052(m, d, v)
		a = m.M
		x = P
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[28]))))
	Q = Fn10048(m, l)
	a = m.M
	if Q == 0 {
		goto o
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[12]))))
	n = l * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	R = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	if uint32(R) <= uint32(g) {
		d = w
		goto c
	}
	goto p
m:
	A = 67
	aa = m.G0
	c = aa - 32
	m.G0 = c
	e = z
e:
	ab = *(*int32)(unsafe.Add(a, _consts[27]))
	if ab != 0 {
		goto r
	}
	Fn10023(m)
	a = m.M
	goto e
s:
	j = C
	goto a
t:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	at = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(at) >> 20)
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = Fn9991(m, aj, 33555012, c)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = c + 32
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13]))) = i + B
	ag = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(i)>>4)))) = uint8(A)
	C = i
	goto f
r:
	ac = 0
	aq = *(*int64)(unsafe.Add(a, _consts[31]))
	ar = *(*int64)(unsafe.Add(a, _consts[32]))
	J = aq + ar
	as = Fn10050(m)
	a = m.M
	if J < as {
		goto v
	}
	*(*int64)(unsafe.Add(a, _consts[31])) = 0
	Fn10051(m, J)
	a = m.M
v:
	if !(uint32(e) < 8193) {
		ad = Fn10052(m, e, A)
		a = m.M
		C = ad
		goto f
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[28]))))
	ae = Fn10048(m, p)
	a = m.M
	if ae == 0 {
		goto t
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[12]))))
	q = p * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	af = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	if uint32(af) <= uint32(i) {
		e = B
		goto e
	}
	goto u
k:
	G = k
	goto l
}
func Fn9828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn8695(m, l0, j&4095)
	a = m.M
	if f != 0 {
		goto f
	}
	b = 0
	goto a
d:
	e = Fn8694(m, l0, c+8)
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
func Fn10023(m *base.Module) {
	a := m.M
	var f, n, g, o, d, p, c, q, r, h, s, b, i, t, u, j int32
	var v, w int32
	var k, e, l int64
	_, _, _, _, _ = n, r, s, u, w
	f = base.MemoryGrow(m, int32(16384))
	a = m.M
	if f == -1 {
		goto a
	}
	n = 0
	k = 1073741824
	*(*int64)(unsafe.Add(a, _consts[42])) = k
	g = 16
	*(*int32)(unsafe.Add(a, _consts[0])) = f << (uint(g) % 32)
	o = *(*int32)(unsafe.Add(a, _consts[43]))
	d = (o + 8191) & -8192
	*(*int32)(unsafe.Add(a, _consts[27])) = d
	*(*int32)(unsafe.Add(a, _consts[29])) = d
	e = base.I64_extend_i32_u(d + 65536)
	p = m.G0
	c = p - g
	m.G0 = c
	if uint64(e) <= uint64(k) {
		goto b
	}
	l = e&-1048576 + 1048576
	if 1073741825 <= uint64(e) {
		goto c
	}
	*(*int64)(unsafe.Add(a, _consts[42])) = l
b:
	m.G0 = c + 16
	h = base.MemoryGrow(m, int32(1672))
	a = m.M
	if h != -1 {
		s = 0
		b = h << 16
		*(*int32)(unsafe.Add(a, _consts[15])) = b
		*(*int32)(unsafe.Add(a, _consts[44])) = b + 67108864
		*(*int32)(unsafe.Add(a, _consts[45])) = b + 100663296
		*(*int32)(unsafe.Add(a, _consts[46])) = b + 102760448
		*(*int32)(unsafe.Add(a, _consts[47])) = b + 103284736
		return
	}
	j = 1
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = Fn9970(m, 33554900, 39, j, v)
	a = m.M
	Fn9989(m)
	a = m.M
	Fn9843(m)
	a = m.M
	Fn9820(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = 1
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = Fn9970(m, 33554940, 33, i, t)
	a = m.M
	Fn9989(m)
	a = m.M
	Fn9843(m)
	a = m.M
	Fn9820(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn9991(m, q, 33554974, c)
	a = m.M
	Fn9990(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10115(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, c, d, i, e, r, s, t, f, g, h, u, v int32
	var j, k int32
	var l, n, w int64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(q+l0)))
	d = Fn10106(m, c, c)
	a = m.M
	i = c << 3
	if i == o {
	} else {
		e = *(*int32)(unsafe.Add(a, _consts[0]))
		r = *(*int32)(unsafe.Add(a, uint32(e+d)+4))
		base.MemoryCopy(m, e+r, e+l0+16, i)
	}
	if c < 1 {
	} else {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[0]))
		f = l0 + 16
		g = s
		h = t
		for {
			l = *(*int64)(unsafe.Add(a, uint32(h+f)))
			if l&-8796093022208 != -1618481116086272 {
				j = h
			} else {
				u = Fn10115(m, base.I32_wrap_i64(l))
				a = m.M
				*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(u)
				n = 72
				*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
				w = *(*int64)(unsafe.Add(a, uint32(b)+16))
				*(*int64)(unsafe.Add(a, uint32(b))) = w
				Fn10112(m, d, g, b)
				a = m.M
				v = *(*int32)(unsafe.Add(a, _consts[0]))
				j = v
			}
			k = g + 1
			if c != k {
				f = f + 8
				g = k
				h = j
				continue
			}
			break
			break
		}
	}
	m.G0 = b + 32
	return d
}
func Fn10899(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn4014(m, l0, f, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 64
	return
}
func Fn11024(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn5166(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn11048(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn3354(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn11049(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn930(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn11064(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn3567(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn11113(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn4585(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn11148(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn3062(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn11149(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn4460(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn11216(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn2406(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn13072(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn693(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn13308(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn5890(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn13429(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn258(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn13529(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn4859(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn14053(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn2409(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn14654(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn7398(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn15201(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn4549(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn15355(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn4422(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn15523(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn7363(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn15526(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn7365(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn15619(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn4650(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn15676(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn2592(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn16087(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn4553(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn16093(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn4695(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn16428(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn7785(m, l0, f, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn16750(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn7745(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn17133(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn7546(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn17135(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn7549(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn17428(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i, j, k, l, n int64
	d = m.G0
	a = d - 160
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	Fn3089(m, l0, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 160
	return
}
func Fn17980(m *base.Module, l0 int32, l1 float64) {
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
