package p330

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p329"
	"math"
	"unsafe"
)

func Fn84(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c int32
	var d, k, l int64
	var e, f float64
	g = m.G0
	b = g - 2064
	m.G0 = b
	if 33030144 <= uint32(b+16) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+16)) < 131073 {
		goto a
	}
	Fn8678(m, b+16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(d+-1) {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = float64(0)
	c = base.F64_gt(e, f) | base.F64_lt(e, f)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = b + 2064
	return
c:
	return
d:
	if base.B2i32(d == 0) != 0 {
		c = 0
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	j = Fn10003(m, b)
	a = m.M
	c = j
	goto b
}
func Fn160(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h int32
	var i, j, k, l, n, o int64
	c = m.G0
	a = c - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(d-(a+80)) < 131073 {
		goto b
	}
	Fn8678(m, a+80)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	i = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn10157(m, a+64, a+32, 181432, 5391600)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	Fn10157(m, a+48, a+16, 3152, 5391672)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = o
	Fn10157(m, l0, a, 3152, 5391744)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 2128
		return
	}
a:
	return
}
func Fn361(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn9878(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
}
func Fn363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, d, k, l int32
	var n, o float64
	var e, f int64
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
	Fn8678(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = j + c
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = n
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = o
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = Fn10113(m, k+2796, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	m.G0 = b + 2048
	return
b:
	return
}
func Fn376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn502(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var i, j, k, l, n, o, c int64
	d = m.G0
	a = d - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn10157(m, a+64, a+32, 211104, 5403048)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9881(m, a+48, a+16, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn551(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, c, j int32
	var d, k, l, n, o, p int64
	var e, q float64
	f = m.G0
	b = f - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	c = i + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	e = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = e
	if d != 1 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(e, q)
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	l = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn9558(m, l0, b+16, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn661(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var i, j, k, l, n, o, c int64
	d = m.G0
	a = d - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn10157(m, a+64, a+32, 211104, 3710976)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9881(m, a+48, a+16, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	var h, i, j, k, l, n, o, p int64
	c = m.G0
	a = c - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(d-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	h = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	Fn10157(m, a+64, a+48, 482192, 4421400)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a))) = o
	p = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = p
	Fn718(m, l0, l1, a+32, a+16, a)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn825(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var i, j, k, l, n, o, c int64
	d = m.G0
	a = d - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn10157(m, a+64, a+32, 211104, 4555536)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9881(m, a+48, a+16, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn855(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, d, n, o int32
	var c, e, f, g int64
	_ = o
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= j {
		goto c
	}
	e = -2251799813685248
d:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
a:
	f = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 32
	return
b:
	l = m.G0
	d = l - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(d))) = 33554836
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = Fn9991(m, n, 33554854, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	c = *(*int64)(unsafe.Add(a, uint32(l1+k)+168))
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		goto a
	}
	if c&4398046511104 == 0 {
		e = c
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	goto a
	goto a
}
func Fn897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn911(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, d, j int32
	var k float64
	var c, e, l, n, o int64
	f = m.G0
	a = f - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	d = i + l1
	k = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = k
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	l = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn1027(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, c, d, l, n int32
	var o, p float64
	var e, f int64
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
	Fn8678(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, j, 2)
	a = m.M
	d = k + c
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = o
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	p = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = p
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = Fn10113(m, l+4896, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	m.G0 = b + 2048
	return
b:
	return
}
func Fn1031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	var h, i, j, k, l, n, o, p int64
	c = m.G0
	b = c - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	Fn10157(m, b+48, b+32, 392, 5488080)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2112
	return
b:
	return
c:
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto d
}
func Fn1039(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var c, k, l, n, o int64
	var d, e float64
	f = m.G0
	b = f - 2064
	m.G0 = b
	if 33030144 <= uint32(b+16) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+16)) < 131073 {
		goto b
	}
	Fn8678(m, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(c+-1) {
		goto d
	}
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = float64(0)
	if base.F64_gt(d, e)|base.F64_lt(d, e) != 1 {
		goto a
	}
e:
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2064
	return
c:
	return
a:
	Fn10017(m, 42, 887024)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c == 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	i = Fn10003(m, b)
	a = m.M
	if i != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn1091(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, c, g, h, i int32
	var j, k, l, n, o, p int64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	c = 0
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	h = Fn10113(m, g+402, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(h)
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == c {
		goto c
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
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto d
}
func Fn1100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn1127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, d, j int32
	var k float64
	var c, e, l, n, o int64
	f = m.G0
	a = f - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	d = i + l1
	k = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = k
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	l = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn1150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn1207(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, g, h, i, c, j int32
	var k, l, d, n, o, p int64
	var q float64
	e = m.G0
	a = e - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(f-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	k = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = l
	Fn10157(m, a+64, a+32, 484664, 4425000)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	c = i + l1
	q = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+48)) = q
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	n = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	p = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	Fn9878(m, l0, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn1366(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var i, j, k, l, n, o, c int64
	d = m.G0
	a = d - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn10157(m, a+64, a+32, 211104, 5418672)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9881(m, a+48, a+16, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn1523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn1586(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var i, j, k, l, n, o, c int64
	d = m.G0
	a = d - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn10157(m, a+64, a+32, 211104, 4555392)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9881(m, a+48, a+16, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn1593(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var c, k, l, n, o int64
	var d, e float64
	f = m.G0
	b = f - 2064
	m.G0 = b
	if 33030144 <= uint32(b+16) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+16)) < 131073 {
		goto b
	}
	Fn8678(m, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(c+-1) {
		goto d
	}
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = float64(0)
	if base.F64_gt(d, e)|base.F64_lt(d, e) != 1 {
		goto a
	}
e:
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2064
	return
c:
	return
a:
	Fn10017(m, 42, 464832)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c == 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	i = Fn10003(m, b)
	a = m.M
	if i != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn1605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, d, k, l int32
	var n, o float64
	var e, f int64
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
	Fn8678(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = j + c
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = n
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = o
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = Fn10113(m, k+1598, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	m.G0 = b + 2048
	return
b:
	return
}
func Fn1624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn1685(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var i, j, k, l, n, o, c int64
	d = m.G0
	a = d - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn10157(m, a+64, a+32, 211104, 5418528)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9881(m, a+48, a+16, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn1760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn1776(m *base.Module, l0 int32) {
	b := m.M
	var g, a, h, i, j int32
	var d, c, e, f int64
	g = m.G0
	a = g - 2144
	m.G0 = a
	if 33030144 <= uint32(a+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(h-(a+96)) < 131073 {
		goto a
	}
	Fn8678(m, a+96)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	f = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	Fn9121(m, l0, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2144
		return
	}
b:
	return
}
func Fn1863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn1864(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn9878(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
}
func Fn1882(m *base.Module, l0 int32) {
	b := m.M
	var g, a, h, i, j int32
	var d, c, e, f int64
	g = m.G0
	a = g - 2144
	m.G0 = a
	if 33030144 <= uint32(a+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(h-(a+96)) < 131073 {
		goto a
	}
	Fn8678(m, a+96)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	f = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	Fn9121(m, l0, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2144
		return
	}
b:
	return
}
func Fn1943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, d, k, l int32
	var n, o float64
	var e, f int64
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
	Fn8678(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = j + c
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = n
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = o
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = Fn10113(m, k+2869, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	m.G0 = b + 2048
	return
b:
	return
}
func Fn1974(m *base.Module, l0 int32) {
	b := m.M
	var g, a, h, i, j int32
	var d, c, e, f int64
	g = m.G0
	a = g - 2144
	m.G0 = a
	if 33030144 <= uint32(a+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(h-(a+96)) < 131073 {
		goto a
	}
	Fn8678(m, a+96)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	f = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	Fn9121(m, l0, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2144
		return
	}
b:
	return
}
func Fn2053(m *base.Module, l0 int32) {
	b := m.M
	var g, a, h, i, j int32
	var d, c, e, f int64
	g = m.G0
	a = g - 2144
	m.G0 = a
	if 33030144 <= uint32(a+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(h-(a+96)) < 131073 {
		goto a
	}
	Fn8678(m, a+96)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	f = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	Fn9121(m, l0, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2144
		return
	}
b:
	return
}
func Fn2129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn2182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn2259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	var i, j, k, l, n, o int64
	c = m.G0
	b = c - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d-(b+48)) < 131073 {
		goto b
	}
	Fn8678(m, b+48)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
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
c:
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9166(m, b+32, b+16, 97528, b, 3095448, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2096
	return
}
func Fn2316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	var h, i, j, k, l, n, o, p int64
	c = m.G0
	b = c - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	Fn10157(m, b+48, b+32, 127912, 4045416)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2112
	return
b:
	return
c:
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto d
}
func Fn2331(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, d, i, c int32
	var e, j, k, l, n int64
	f = m.G0
	b = f - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+32)) < 131073 {
		goto a
	}
	Fn8678(m, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(d&-5) < 3 {
		c = l1
		goto c
	}
	if d&-129 == 67 {
		c = l1
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	Fn10157(m, b+16, b, 130592, 5495424)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = b + 16
c:
	l = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2080
	return
b:
	return
}
func Fn2380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn2516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn2529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i int32
	var j, k float64
	var d, l, n, o, p, q, r int64
	e = m.G0
	b = e - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = j
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn9951(m, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
		k = *(*float64)(unsafe.Add(a, uint32(c)+8))
		*(*float64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2128
		return
	}
b:
	return
}
func Fn2608(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn9878(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
}
func Fn2609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn2766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn3071(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, d, j int32
	var k float64
	var c, e, l, n, o int64
	f = m.G0
	a = f - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	d = i + l1
	k = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = k
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	l = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn3133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn3134(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, d, j int32
	var k float64
	var c, e, l, n, o int64
	f = m.G0
	a = f - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	d = i + l1
	k = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = k
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	l = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn3227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	var h, i, j, k, l, n, o, p int64
	c = m.G0
	b = c - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	Fn9552(m, b+48, b+32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2112
	return
b:
	return
c:
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto d
}
func Fn3231(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, c, d, l, n int32
	var o, p float64
	var e, f int64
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
	Fn8678(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, j, 2)
	a = m.M
	d = k + c
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = o
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	p = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = p
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = Fn10113(m, l+5031, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	m.G0 = b + 2048
	return
b:
	return
}
func Fn3371(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, d, j int32
	var k float64
	var c, e, l, n, o int64
	f = m.G0
	a = f - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	d = i + l1
	k = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = k
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	l = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn3373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn3428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn3489(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h int32
	var i, j, k, l, n, o int64
	c = m.G0
	a = c - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(d-(a+80)) < 131073 {
		goto b
	}
	Fn8678(m, a+80)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	i = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn10157(m, a+64, a+32, 594632, 5103312)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	Fn10157(m, a+48, a+16, 183536, 5103384)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = o
	Fn10157(m, l0, a, 111736, 5103456)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 2128
		return
	}
a:
	return
}
func Fn3491(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h int32
	var i, j, c int64
	var k, d float64
	e = m.G0
	a = e - 2080
	m.G0 = a
	if 33030144 <= uint32(a+32) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(f-(a+32)) < 131073 {
		goto a
	}
	Fn8678(m, a+32)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = i
	j = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j
	Fn10157(m, a+16, a, 214592, 4543944)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(b, uint32(a)+24))
	if base.B2i32(c == 0) == 0 {
		goto c
	}
	d = float64(0)
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = d
	m.G0 = a + 2080
	return
b:
	return
c:
	k = *(*float64)(unsafe.Add(b, uint32(a)+16))
	d = base.F64_convert_i32_u(base.B2i32(c != 7) | base.B2i32(base.I32_trunc_sat_f64_u(k) != 0))
	goto d
}
func Fn3541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn3640(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, i int32
	var c, d, e, j, k int64
	f = m.G0
	a = f - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	d = 4692043550865489920
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	j = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn3740(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, d, j int32
	var k float64
	var c, e, l, n, o int64
	f = m.G0
	a = f - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	d = i + l1
	k = *(*float64)(unsafe.Add(b, uint32(d)+264))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = k
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+272)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	l = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn3807(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var i, j, k, l int64
	var c float64
	d = m.G0
	a = d - 2096
	m.G0 = a
	if 33030144 <= uint32(a+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+48)) < 131073 {
		goto a
	}
	Fn8678(m, a+48)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = j
	Fn10157(m, a+32, a+16, 139696, 5284032)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+40))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+32))
	*(*int64)(unsafe.Add(b, uint32(a))) = l
	h = Fn10129(m, a, 597280, 4)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	if h != 0 {
		goto c
	}
	c = float64(1)
d:
	*(*float64)(unsafe.Add(b, uint32(l0))) = c
	m.G0 = a + 2096
	return
b:
	return
c:
	c = float64(0)
	goto d
}
func Fn3836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn3876(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, d, j int32
	var k float64
	var c, e, l, n, o int64
	f = m.G0
	a = f - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	d = i + l1
	k = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = k
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	l = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn3879(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k int32
	var l, n, o, p, q, d int64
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
	Fn8678(m, b+64)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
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
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn9166(m, b+32, b+16, 434784, b, 4259184, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2112
	return
}
func Fn3890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn3930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn3977(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, d, j int32
	var k float64
	var c, e, l, n, o int64
	f = m.G0
	a = f - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	d = i + l1
	k = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = k
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	l = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn3984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn4051(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q int64
	e = m.G0
	a = e - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(f-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	c = h + l1
	k = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	l = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	Fn10157(m, a+48, a+32, 3152, 5622072)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q
	Fn4049(m, l0, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn4138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn4175(m *base.Module, l0 int32, l1 int32) {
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
	Fn8678(m, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	h = Fn10129(m, b+16, 123896, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_convert_i32_s(h)
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	d = float64(0)
	if base.F64_gt(c, d)|base.F64_lt(c, d) != 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	i = Fn10129(m, b, 177440, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(i)
c:
	m.G0 = b + 2080
	return
b:
	return
}
func Fn4193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	var h, i, j, k, l, n, o, p int64
	c = m.G0
	b = c - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	Fn10157(m, b+48, b+32, 473744, 4299144)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2112
	return
b:
	return
c:
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto d
}
func Fn4342(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, c, d, l, n int32
	var o, p float64
	var e, f int64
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
	Fn8678(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, j, 2)
	a = m.M
	d = k + c
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = o
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	p = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = p
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = Fn10113(m, l+4592, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	m.G0 = b + 2048
	return
b:
	return
}
func Fn4436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn4514(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h int32
	var i, j, c int64
	var k, d float64
	e = m.G0
	a = e - 2080
	m.G0 = a
	if 33030144 <= uint32(a+32) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(f-(a+32)) < 131073 {
		goto a
	}
	Fn8678(m, a+32)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = i
	j = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j
	Fn10157(m, a+16, a, 214592, 4540344)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(b, uint32(a)+24))
	if base.B2i32(c == 0) == 0 {
		goto c
	}
	d = float64(0)
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = d
	m.G0 = a + 2080
	return
b:
	return
c:
	k = *(*float64)(unsafe.Add(b, uint32(a)+16))
	d = base.F64_convert_i32_u(base.B2i32(c != 7) | base.B2i32(base.I32_trunc_sat_f64_u(k) != 0))
	goto d
}
func Fn4702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, d, k, l int32
	var n, o float64
	var e, f int64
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
	Fn8678(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = j + c
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = n
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = o
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = Fn10113(m, k+5043, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	m.G0 = b + 2048
	return
b:
	return
}
func Fn4717(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h int32
	var i, j, k, l, n, o int64
	c = m.G0
	a = c - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(d-(a+80)) < 131073 {
		goto b
	}
	Fn8678(m, a+80)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	i = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn10157(m, a+64, a+32, 594632, 5107776)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	Fn10157(m, a+48, a+16, 183536, 5107848)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = o
	Fn10157(m, l0, a, 111736, 5107920)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 2128
		return
	}
a:
	return
}
func Fn4762(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var c, k, l, n, o int64
	var d, e float64
	f = m.G0
	b = f - 2064
	m.G0 = b
	if 33030144 <= uint32(b+16) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+16)) < 131073 {
		goto b
	}
	Fn8678(m, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(c+-1) {
		goto d
	}
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = float64(0)
	if base.F64_gt(d, e)|base.F64_lt(d, e) != 1 {
		goto a
	}
e:
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2064
	return
c:
	return
a:
	Fn10017(m, 42, 872272)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c == 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	i = Fn10003(m, b)
	a = m.M
	if i != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn4833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn4840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, d, k, l int32
	var n, o float64
	var e, f int64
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
	Fn8678(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = j + c
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = n
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = o
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = Fn10113(m, k+5047, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	m.G0 = b + 2048
	return
b:
	return
}
func Fn4881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn4940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn4958(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, d, j int32
	var k float64
	var c, e, l, n, o int64
	f = m.G0
	a = f - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	d = i + l1
	k = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = k
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	l = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn4985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn5011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var i, j, k, l, n, o, c int64
	d = m.G0
	a = d - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn10157(m, a+64, a+32, 3152, 4769088)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn441(m, a+48, l1, a+16, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn5029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j int32
	var k, l, n, o, c int64
	d = m.G0
	b = d - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+64)) < 131073 {
		goto b
	}
	Fn8678(m, b+64)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	h = Fn10115(m, 432480)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(h)
	if g != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn9166(m, b+32, b+16, 96504, b, 3700968, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2112
	return
}
func Fn5037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn5061(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, d, j int32
	var k float64
	var c, e, l, n, o int64
	f = m.G0
	a = f - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	d = i + l1
	k = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = k
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	l = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn5147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	var h, i, j, k, l, n, o, p int64
	c = m.G0
	b = c - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	Fn10157(m, b+48, b+32, 392, 5499744)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2112
	return
b:
	return
c:
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto d
}
func Fn5178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	var h, i, j, k, l, n, o, p int64
	c = m.G0
	b = c - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	h = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	Fn5177(m, b+48, l1, b+32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g == 0 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2112
	return
b:
	return
c:
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto d
}
func Fn5190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn5232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn5303(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, d, j int32
	var k float64
	var c, e, l, n, o int64
	f = m.G0
	a = f - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	d = i + l1
	k = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = k
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	l = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn5329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, j int32
	var k float64
	var d, l, n, o, p, q, e int64
	f = m.G0
	b = f - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+80)) < 131073 {
		goto a
	}
	Fn8678(m, b+80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	c = i + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn9873(m, b+48, b+32, b+16, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		e = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
		*(*int64)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 2128
		return
	}
b:
	return
}
func Fn5390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn5439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn5513(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h int32
	var c, i, j, k, l int64
	var n float64
	d = m.G0
	b = d - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+32)) < 131073 {
		goto a
	}
	Fn8678(m, b+32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 7 {
		goto c
	}
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(n) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 2080
	return
b:
	return
c:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	Fn10157(m, b+16, b, 3152, 4652232)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto d
}
func Fn5668(m *base.Module, l0 int32, l1 int32) {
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
	Fn8678(m, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	h = Fn10129(m, b+16, 142488, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_convert_i32_s(h)
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	d = float64(0)
	if base.F64_gt(c, d)|base.F64_lt(c, d) != 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	i = Fn10129(m, b, 123640, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(i)
c:
	m.G0 = b + 2080
	return
b:
	return
}
func Fn5915(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var i, j, k, l, n, o, c int64
	d = m.G0
	a = d - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn10157(m, a+64, a+32, 211104, 4555608)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9881(m, a+48, a+16, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn5917(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var i, j, k, l int64
	var c float64
	d = m.G0
	a = d - 2096
	m.G0 = a
	if 33030144 <= uint32(a+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+48)) < 131073 {
		goto a
	}
	Fn8678(m, a+48)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = j
	Fn10157(m, a+32, a+16, 139696, 3343992)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+40))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+32))
	*(*int64)(unsafe.Add(b, uint32(a))) = l
	h = Fn10129(m, a, 3120, 3)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	if h != 0 {
		goto c
	}
	c = float64(1)
d:
	*(*float64)(unsafe.Add(b, uint32(l0))) = c
	m.G0 = a + 2096
	return
b:
	return
c:
	c = float64(0)
	goto d
}
func Fn6049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn6134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn6179(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+32)) < 131073 {
		goto a
	}
	Fn8678(m, b+32)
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
	Fn9878(m, l0, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn6223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn6310(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var i, j, k, l, n, o, c int64
	d = m.G0
	a = d - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn10157(m, a+64, a+32, 211104, 4580952)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9881(m, a+48, a+16, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn6762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, g, h, f, d, o, p, q, r, c, i, s int32
	var e int32
	var t, u, v, w, x, y int64
	j = m.G0
	b = j - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	n = 3
	g = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[7]))))
	f = g * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	if uint32(o) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = d + h
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = 72
	*(*uint8)(unsafe.Add(a, uint32(p+int32(uint32(d)>>4)))) = uint8(q)
	c = d
d:
	i = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	e = s + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn10109(m, c, 0, b+32)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn10109(m, c, 1, b+16)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn10109(m, c, 2, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 2096
	return
b:
	return
c:
	r = Fn10019(m, h, 72)
	a = m.M
	c = r
	goto d
}
func Fn6780(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var c, k, l, n, o int64
	var d, e float64
	f = m.G0
	b = f - 2064
	m.G0 = b
	if 33030144 <= uint32(b+16) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+16)) < 131073 {
		goto b
	}
	Fn8678(m, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(c+-1) {
		goto d
	}
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = float64(0)
	if base.F64_gt(d, e)|base.F64_lt(d, e) != 1 {
		goto a
	}
e:
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2064
	return
c:
	return
a:
	Fn10017(m, 42, 539496)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c == 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	i = Fn10003(m, b)
	a = m.M
	if i != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn6825(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var i, j, k, l, n, o, c int64
	d = m.G0
	a = d - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn10157(m, a+64, a+32, 211104, 5402976)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9881(m, a+48, a+16, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn6878(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var i, j, k, l, n, o, c int64
	d = m.G0
	a = d - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn10157(m, a+64, a+32, 211104, 4555464)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9881(m, a+48, a+16, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn6907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn7007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn7056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn7073(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h int32
	var i, j, k, l, n, o int64
	c = m.G0
	a = c - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(d-(a+80)) < 131073 {
		goto b
	}
	Fn8678(m, a+80)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	i = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn10157(m, a+64, a+32, 214592, 4639704)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	Fn10157(m, a+48, a+16, 3152, 4639776)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = o
	Fn10157(m, l0, a, 3152, 4639848)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 2128
		return
	}
a:
	return
}
func Fn7078(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn9878(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
}
func Fn7099(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k int32
	var l, n, o, p, q, d int64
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
	Fn8678(m, b+64)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	r = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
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
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn9166(m, b+32, b+16, 97528, b, 4160616, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2112
	return
}
func Fn7105(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q int64
	e = m.G0
	a = e - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(f-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	c = h + l1
	k = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	l = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	Fn10157(m, a+48, a+32, 306992, 4344432)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q
	Fn9881(m, l0, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn7232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn7233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, d, k, l int32
	var n, o float64
	var e, f int64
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
	Fn8678(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = j + c
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = n
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = o
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = Fn10113(m, k+5045, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	m.G0 = b + 2048
	return
b:
	return
}
func Fn7283(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q int64
	e = m.G0
	a = e - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(f-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	c = h + l1
	k = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	l = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	Fn10157(m, a+48, a+32, 724152, 5648856)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q
	Fn9881(m, l0, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn7314(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h int32
	var d, i, c, j, k, l, n int64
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
	Fn8678(m, b+48)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if i&4294967167 != 67 {
		goto c
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn8889(m, l0, b+16, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto d
}
func Fn7342(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var i, j, k, l, n, o, c int64
	d = m.G0
	a = d - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn10157(m, a+64, a+32, 211104, 5418744)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9881(m, a+48, a+16, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn7491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e, a, f, g, h int32
	var c, d, i, j, k, l int64
	e = m.G0
	a = e - 2112
	m.G0 = a
	if 33030144 <= uint32(a+64) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(f-(a+64)) < 131073 {
		goto a
	}
	Fn8678(m, a+64)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	c = 2
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	d = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = k
	l = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	Fn7489(m, l0, l1, a+32, a+16, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 2112
		return
	}
b:
	return
}
func Fn7502(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var i, j, k, l, n, o, c int64
	d = m.G0
	a = d - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn10157(m, a+64, a+32, 211104, 4264656)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9881(m, a+48, a+16, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn7538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, d, k, l int32
	var n, o float64
	var e, f int64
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
	Fn8678(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = j + c
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = n
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = o
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = Fn10113(m, k+4710, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	m.G0 = b + 2048
	return
b:
	return
}
func Fn7639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	b = d - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == g {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2096
	return
b:
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
}
func Fn7714(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, c int32
	var d, j, k, l, n, o int64
	var p float64
	e = m.G0
	b = e - 2096
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(f-(b+32)) < 131073 {
		goto a
	}
	Fn8678(m, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 4636174341401214976
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j != d {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.F64_le(p, float64(92))
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 2096
	return
b:
	return
c:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	h = Fn10149(m, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = base.B2i32(h < 1)
	goto d
}
func Fn7836(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn9878(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
}
func Fn7924(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, d, n, o int32
	var c, e, f, g int64
	_ = o
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= j {
		goto c
	}
	e = -2251799813685248
d:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
a:
	f = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 32
	return
b:
	l = m.G0
	d = l - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(d))) = 33554836
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = Fn9991(m, n, 33554854, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	c = *(*int64)(unsafe.Add(a, uint32(l1+k)+168))
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		goto a
	}
	if c&4398046511104 == 0 {
		e = c
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	goto a
	goto a
}
func Fn8012(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, i, j, f, d, r, s, t, u, c, k, v int32
	var e, g, w, l int32
	var x, y, h, z int64
	n = m.G0
	b = n - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+48)) < 131073 {
		goto a
	}
	Fn8678(m, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	q = 2
	i = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[7]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	if uint32(r) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = d + j
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	t = 72
	*(*uint8)(unsafe.Add(a, uint32(s+int32(uint32(d)>>4)))) = uint8(t)
	c = d
d:
	k = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	e = v + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	g = 0
	Fn10109(m, c, g, b+16)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	l = Fn10106(m, g, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+l))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(l)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn10112(m, c, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 2096
	return
b:
	return
c:
	u = Fn10019(m, j, 72)
	a = m.M
	c = u
	goto d
}
func Fn8022(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn8678(m, b+32)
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
	h = Fn10129(m, b+16, 280280, 8)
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
	i = Fn10129(m, b, 280296, 13)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(i)
c:
	m.G0 = b + 2080
	return
b:
	return
}
func Fn8178(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, c, d, l, n int32
	var o, p float64
	var e, f int64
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
	Fn8678(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, j, 2)
	a = m.M
	d = k + c
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = o
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	p = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = p
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = Fn10113(m, l+2512, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	m.G0 = b + 2048
	return
b:
	return
}
func Fn8199(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h int32
	var i, j, c int64
	var k, d float64
	e = m.G0
	a = e - 2080
	m.G0 = a
	if 33030144 <= uint32(a+32) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(f-(a+32)) < 131073 {
		goto a
	}
	Fn8678(m, a+32)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = i
	j = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j
	Fn10157(m, a+16, a, 585576, 4535952)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(b, uint32(a)+24))
	if base.B2i32(c == 0) == 0 {
		goto c
	}
	d = float64(0)
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = d
	m.G0 = a + 2080
	return
b:
	return
c:
	k = *(*float64)(unsafe.Add(b, uint32(a)+16))
	d = base.F64_convert_i32_u(base.B2i32(c != 7) | base.B2i32(base.I32_trunc_sat_f64_u(k) != 0))
	goto d
}
func Fn8357(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var i, j, k, l, n, o, c int64
	d = m.G0
	a = d - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn10157(m, a+64, a+32, 211104, 5418600)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	Fn9881(m, a+48, a+16, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(l0))) = c
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn8418(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, d, j, e, k int32
	var l float64
	var c, f, n int64
	g = m.G0
	a = g - 2112
	m.G0 = a
	if 33030144 <= uint32(a+64) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(h-(a+64)) < 131073 {
		goto a
	}
	Fn8678(m, a+64)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	j = *(*int32)(unsafe.Add(b, uint32(d+l1)))
	e = d + j
	l = *(*float64)(unsafe.Add(b, uint32(e)+440))
	*(*float64)(unsafe.Add(b, uint32(a)+48)) = l
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+448)))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = f
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	n = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = n
	Fn9881(m, l0, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 2112
		return
	}
b:
	return
}
func Fn8450(m *base.Module, l0 int32, l1 int32) {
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
	Fn8678(m, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	h = Fn10129(m, b+16, 896256, 14)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_convert_i32_s(h)
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	d = float64(0)
	if base.F64_gt(c, d)|base.F64_lt(c, d) != 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	i = Fn10129(m, b, 896312, 18)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(i)
c:
	m.G0 = b + 2080
	return
b:
	return
}
func Fn8451(m *base.Module, l0 int32, l1 int32) {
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
	Fn8678(m, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	h = Fn10129(m, b+16, 896312, 18)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_convert_i32_s(h)
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	d = float64(0)
	if base.F64_gt(c, d)|base.F64_lt(c, d) != 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	i = Fn10129(m, b, 896336, 23)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(i)
c:
	m.G0 = b + 2080
	return
b:
	return
}
func Fn8471(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn9878(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2112
		return
	}
b:
	return
}
func Fn8477(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h, c, i, j int32
	var k float64
	var d, l, n, o, p, q int64
	e = m.G0
	a = e - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(f-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	c = h + l1
	k = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = k
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	l = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	Fn10157(m, a+48, a+32, 486016, 4344360)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q
	Fn9881(m, l0, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn8522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	var h, i, j, k, l, n, o, p int64
	c = m.G0
	b = c - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	Fn10157(m, b+48, b+32, 127912, 4045848)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2112
	return
b:
	return
c:
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto d
}
func Fn8580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var c, k, l, n, o int64
	var d, e float64
	f = m.G0
	b = f - 2064
	m.G0 = b
	if 33030144 <= uint32(b+16) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+16)) < 131073 {
		goto b
	}
	Fn8678(m, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(c+-1) {
		goto d
	}
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = float64(0)
	if base.F64_gt(d, e)|base.F64_lt(d, e) != 1 {
		goto a
	}
e:
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2064
	return
c:
	return
a:
	Fn10017(m, 42, 742632)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c == 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	i = Fn10003(m, b)
	a = m.M
	if i != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn8591(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, c, h, i int32
	var j, k, l, n, o, p, q int64
	var r float64
	d = m.G0
	a = d - 2128
	m.G0 = a
	if 33030144 <= uint32(a+80) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+80)) < 131073 {
		goto a
	}
	Fn8678(m, a+80)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(b, _consts[1]))
	c = g + l1
	j = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j
	r = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = r
	k = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = l
	Fn10157(m, a+48, a+32, 593888, 6085824)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q
	Fn9886(m, l0, a+16, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 2128
		return
	}
b:
	return
}
func Fn8611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	var h, i, j, k, l, n, o, p int64
	c = m.G0
	b = c - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	Fn10157(m, b+48, b+32, 3152, 4233192)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2112
	return
b:
	return
c:
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto d
}
func Fn8651(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8664(m *base.Module, l0 float64, l1 int32) float64 {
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
func Fn8665(m *base.Module, l0 float64) float64 {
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
	as = *(*float64)(unsafe.Add(q, uint32(G<<3)+uint32(_consts[12])))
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
	at = Fn17953(m, am, I)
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
	aq = *(*float64)(unsafe.Add(q, uint32(D<<3)+uint32(_consts[12])))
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
	ar = Fn17953(m, ae, F)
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
func Fn8709(m *base.Module, l0 int32, l1 int32) {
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
	Fn9067(m, b+48, b+16)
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
	Fn9067(m, b+32, b)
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
func Fn8747(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, l, g, e, A, c, n, B, i, o, j, p, C int32
	var D, E, d, F, G int32
	var H, q, r, s, h, t, I float64
	var k, J, u, f, K, L, N, v, w, O int64
	_ = B
	x = m.G0
	b = x - 64
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y != 10 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*float64)(unsafe.Add(a, uint32(z+base.I32_trunc_sat_f64_u(H))))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = q
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	J = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	l = 32
	g = b + l
	e = b + 16
	A = m.G0
	c = A - l
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	u = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	if u == k {
		goto f
	}
	r = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(g))) = r
	if u != 1 {
		goto h
	}
	s = *(*float64)(unsafe.Add(a, uint32(e)))
	f = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = L
	N = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	n = Fn10151(m, c+16, c)
	a = m.M
	if n != 2 {
		d = n
		goto a
	}
	B = base.B2i32(base.I32_wrap_i64(f) == 2)
	if base.I32_wrap_i64(f) == 2 {
		goto i
	}
	h = s
j:
	if base.I32_wrap_i64(f) == 2 {
		goto k
	}
	v = f
l:
	i = base.I32_wrap_i64(v)
	o = i & -129
	if o != 67 {
		goto b
	}
	if i != 1 {
		goto b
	}
	if base.F64_eq(h, float64(0)) != 0 {
		goto c
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	if d != 0 {
		goto m
	}
	t = float64(1)
n:
	*(*float64)(unsafe.Add(a, uint32(g))) = t
h:
	m.G0 = c + 32
	I = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_ne(I, float64(0)) == 0 {
		*(*float64)(unsafe.Add(a, uint32(b)+48)) = q
		w = 1
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
		O = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(b))) = O
		Fn9113(m, l0, b)
		a = m.M
		m.G0 = b + 64
		return
	}
	Fn10017(m, 45, 57776)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 57712)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = float64(1)
	goto g
i:
	h = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(s))
	goto j
c:
	p = base.I32_trunc_sat_f64_u(h)
	if p != 0 {
		goto o
	}
	d = 1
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
	if base.F64_ne(h, float64(0)) != 0 {
		d = j
		goto a
	}
	goto c
k:
	v = 1
	goto l
o:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(D+p)))
	d = base.B2i32(E == C)
	goto a
m:
	t = float64(0)
	goto n
d:
	return
}
func Fn8752(m *base.Module, l0 int32, l1 int32) {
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
	Fn9297(m, l0, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
c:
	m.G0 = b + 48
	return
a:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn9295(m, b+32, b)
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
func Fn8755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, d, e, i, j, f, k, l, c int32
	var n float64
	var o, p, g, q, r, s, t, u int64
	h = m.G0
	b = h - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(n))+8))
	if e != 0 {
		goto c
	}
	c = -1
a:
	m.G0 = b + 80
	return c
c:
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	i = Fn9426(m, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_s(i)
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	f = Fn8756(m, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f == -1 {
		c = -1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+e+f<<2)))
	c = l + -1
	goto a
b:
	return 0
}
func Fn8809(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, d, j, k, l int32
	var e, n, o, f, c float64
	var g, p, q, r int64
	h = m.G0
	b = h - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 31 {
		goto c
	}
	e = float64(0)
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d&-129 == 67 {
		c = e
		goto a
	}
	if d < 5 {
		c = e
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(n) == 0) != 0 {
		c = e
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(o))
	g = 12
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	j = Fn8755(m, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != -1 {
		goto d
	}
	f = float64(0)
e:
	c = f
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 48
	return
c:
	Fn10017(m, 42, 26280)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
d:
	f = float64(1)
	goto e
}
func Fn8829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, g, A, B, C, n, D, j, o, c, E, F, G, H, I int32
	var p, J, K, L, N, u, k, q, d, O, P, Q, R, S, T, U int32
	var e, h, V, W, X, r, Y, l, s, f, Z, aa, ab, ac, ad, t int32
	var ae, af, ag, ah, i, v, w int32
	var ai, aj, x, ak, al, am, an, y, ao, ap int64
	_, _, _, _, _, _ = B, J, N, W, ae, ah
	if uint32(l1) < 8193 {
		goto f
	}
	z = m.G0
	b = z - 32
	m.G0 = b
	g = l1
d:
	A = *(*int32)(unsafe.Add(a, _consts[13]))
	if A != 0 {
		goto g
	}
	Fn10023(m)
	a = m.M
	goto d
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	v = 2147483647
	if uint32(i) < uint32(v) {
		goto h
	}
	w = v
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(w)
	return
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1+7)>>3))+uint32(_consts[14]))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[7]))))
	q = u * 12
	d = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	O = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	if uint32(O) <= uint32(d) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8]))) = d + k
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = 254
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(d)>>4)))) = uint8(R)
	if k == P {
		i = d
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, T+d, S, k)
	i = d
	goto a
k:
	i = p
	goto a
l:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	al = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(al) >> 20)
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = Fn9991(m, L, 33555012, b)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 32
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8]))) = c + j
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = -2
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(c)>>4)))) = uint8(G)
	if j == 0 {
		p = c
		goto b
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, I+c, H, j)
	p = c
	goto b
g:
	B = 0
	ai = *(*int64)(unsafe.Add(a, _consts[17]))
	aj = *(*int64)(unsafe.Add(a, _consts[18]))
	x = ai + aj
	ak = Fn10050(m)
	a = m.M
	if x < ak {
		goto n
	}
	*(*int64)(unsafe.Add(a, _consts[17])) = 0
	Fn10051(m, x)
	a = m.M
n:
	if !(uint32(g) < 8193) {
		C = Fn10052(m, g, 0)
		a = m.M
		p = C
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[14]))))
	D = Fn10048(m, n)
	a = m.M
	if D == 0 {
		goto l
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[7]))))
	o = n * 12
	c = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	E = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	if uint32(E) <= uint32(c) {
		g = j
		goto d
	}
	goto m
j:
	U = m.G0
	e = U - 32
	m.G0 = e
	h = k
e:
	V = *(*int32)(unsafe.Add(a, _consts[13]))
	if V != 0 {
		goto o
	}
	Fn10023(m)
	a = m.M
	goto e
p:
	i = t
	goto a
q:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = af
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	ap = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(ap) >> 20)
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = Fn9991(m, ag, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 32
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8]))) = f + l
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	ab = -2
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(f)>>4)))) = uint8(ab)
	if l == 0 {
		t = f
		goto c
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ad+f, ac, l)
	t = f
	goto c
o:
	W = 0
	am = *(*int64)(unsafe.Add(a, _consts[17]))
	an = *(*int64)(unsafe.Add(a, _consts[18]))
	y = am + an
	ao = Fn10050(m)
	a = m.M
	if y < ao {
		goto s
	}
	*(*int64)(unsafe.Add(a, _consts[17])) = 0
	Fn10051(m, y)
	a = m.M
s:
	if !(uint32(h) < 8193) {
		X = Fn10052(m, h, 0)
		a = m.M
		t = X
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[14]))))
	Y = Fn10048(m, r)
	a = m.M
	if Y == 0 {
		goto q
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[7]))))
	s = r * 12
	f = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	Z = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	if uint32(Z) <= uint32(f) {
		h = l
		goto e
	}
	goto r
h:
	w = i
	goto i
}
func Fn8870(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, p, b, d float64
	var e, q, r, g, h, i, j, s, t, c, k, l, n int32
	var o int64
	f = float64(0)
	e = Fn10106(m, 0, 4)
	a = m.M
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_eq(p, f) != 0 {
		b = f
		goto b
	}
	q = Fn10106(m, 0, 4)
	a = m.M
	b = base.F64_convert_i32_u(q)
b:
	r = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	g = Fn10049(m, r, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	if -1 < e {
		j = e
		goto c
	}
	d = base.F64_convert_i32_u(e)
	if base.F64_lt(d, float64(0)) != 0 {
		goto d
	}
	h = 2147483647
e:
	if base.F64_ne(d, d) != 0 {
		goto f
	}
	i = h
g:
	j = i
c:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	c = t + g
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if base.F64_gt(b, float64(-2.147483649e+09)) == s {
		goto a
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto a
	}
	n = base.I32_trunc_sat_f64_s(b)
h:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o
	return
d:
	h = -2147483648
	goto e
f:
	i = 0
	goto g
a:
	if base.F64_lt(b, float64(0)) != 0 {
		goto i
	}
	k = 2147483647
j:
	if base.F64_ne(b, b) != 0 {
		goto k
	}
	l = k
l:
	n = l
	goto h
i:
	k = -2147483648
	goto j
k:
	l = 0
	goto l
}
func Fn8921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, i, c, b, j, k int32
	var l, n, o, p float64
	var d, e, f, g int64
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Fn10114(m, h, 4)
	a = m.M
	b = i + c
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = l
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(d)
	if uint32(base.I32_wrap_i64(d)) < 3 {
	} else {
		Fn10056(m, c)
		a = m.M
	}
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = n
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
	} else {
		Fn10056(m, c)
		a = m.M
	}
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = o
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
	} else {
		Fn10056(m, c)
		a = m.M
	}
	p = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = p
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < 3 {
	} else {
		Fn10056(m, c)
		a = m.M
	}
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	k = Fn10113(m, j+13, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	return
}
func Fn9008(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, c, l, d, n, e, o, v, f, g, h, i, j, p, k int32
	var q, w, r, x, s, t int64
	u = 0
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	c = b + l0
	l = b + l1
	d = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = d + 2
	if uint32(n) < 3 {
		k = u
	} else {
		e = 8
		o = b + l2
		v = *(*int32)(unsafe.Add(a, uint32(o)+4))
		f = c + e
		g = o + e
		h = l + e
		i = 0
		q = 0
		for {
			if uint32(v+2) <= uint32(i+2) {
				r = 0
			} else {
				w = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
				r = w
			}
			x = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
			s = q + x + r
			*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(s)
			j = 4
			t = int64(uint64(s) >> 32)
			p = i + 1
			if d != p {
				f = f + j
				g = g + j
				h = h + j
				i = p
				q = t
				continue
			}
			break
			break
		}
		k = base.I32_wrap_i64(t)
	}
	*(*int32)(unsafe.Add(a, uint32(c+n<<2))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + k
	return
}
func Fn9024(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, c, d, j, e, f, k, g, h, b float64
	var l, n, o int32
	switch l1 + -53 {
	case 0:
		k = *(*float64)(unsafe.Add(a, uint32(l2)))
		if base.I32_trunc_sat_f64_u(k) == 89608 {
			g = float64(1)
		} else {
			g = float64(0)
		}
		o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		if o == 6 {
			h = g
		} else {
			h = float64(0)
		}
		b = h
	case 1:
		i = *(*float64)(unsafe.Add(a, uint32(l2)))
		if base.I32_trunc_sat_f64_u(i) == 89768 {
			c = float64(1)
		} else {
			c = float64(0)
		}
		l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		if l == 6 {
			d = c
		} else {
			d = float64(0)
		}
		b = d
	case 2:
		j = *(*float64)(unsafe.Add(a, uint32(l2)))
		if base.I32_trunc_sat_f64_u(j) == 89784 {
			e = float64(1)
		} else {
			e = float64(0)
		}
		n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		if n == 6 {
			f = e
		} else {
			f = float64(0)
		}
		b = f
	default:
		b = float64(0)
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn9044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn8975(m, b+96, b+64)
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
	Fn9894(m, l0, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 112
		return
	}
b:
	return
}
func Fn9138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, E, F, b, e, i, o, G, H, I, p, q, J, K, d, f int32
	var c, j, r, L, N, O, P, Q, R, s, S, k, t, l, g, h int32
	var T, u, U, v, V, W, w, X, x, y, Y, z, A, Z, aa, ab int32
	var B, ac, ad, ae, af int32
	var ag, ah float64
	var ai, aj, ak, al, am, an, C, D int64
	_, _ = N, ad
	n = l3
	E = 0
	F = m.G0
	b = F - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = e + base.I32_trunc_sat_f64_u(ag)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if o == E {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[22]))
	H = *(*int32)(unsafe.Add(a, uint32(e+G+o*24)+8))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e+H+l2*12+16))))
	if n == I {
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	p = 16
	q = b + p
	J = 0
	K = m.G0
	d = K - p
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*float64)(unsafe.Add(a, uint32(b)))
	c = base.I32_trunc_sat_f64_u(ah)
	j = f + c
	r = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if r == J {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if L&16 == 0 {
		goto d
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = O + 1
d:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[22]))
	R = *(*int32)(unsafe.Add(a, uint32(f+Q+r*24)+8))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = al
	S = Fn9161(m, d)
	a = m.M
	if s == P {
		goto e
	}
	k = R
	t = s
	l = S
f:
	g = f + l
	h = f + k
	T = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	u = 12
	U = *(*int32)(unsafe.Add(a, uint32(h+u)))
	*(*int32)(unsafe.Add(a, uint32(g+4))) = U
	v = 16
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h+v))))
	*(*uint8)(unsafe.Add(a, uint32(g+v))) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h+17))))
	*(*uint8)(unsafe.Add(a, uint32(g+18))) = uint8(W)
	w = t + -1
	if w != 0 {
		k = k + u
		t = w
		l = l + 20
		goto f
	}
e:
	if c == 0 {
		goto a
	}
	X = 0
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	if x == X {
		goto a
	}
	y = int32(uint32(c) >> 4)
	if uint32(c) < uint32(x) {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, _consts[24]))
	z = int32(uint32(c) >> 5)
	A = Y + z&134217472 + z&224
	am = *(*int64)(unsafe.Add(a, uint32(A)))
	an = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if am&(int64(1)<<(uint(base.I64_extend_i32_u(y))%64))&(an^-1) == 0 {
		goto h
	}
g:
	Z = *(*int32)(unsafe.Add(a, _consts[23]))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(c)>>9)))) = uint8(aa)
h:
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ab+y))))
	if B == 7 {
		goto a
	}
	if B == 246 {
		goto a
	}
	Fn10053(m, c, 7)
	a = m.M
a:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(q))) = C
	m.G0 = d + 16
b:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ac&16 == 0 {
		goto i
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = ae + 1
i:
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(e+af+l2*20)+16)) = uint8(n)
c:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 32
	return
}
func Fn9160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, n, o, f, c, g, h, b, i, j, p, k, q, r int32
	var s float64
	var l int64
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = d + base.I32_trunc_sat_f64_u(s)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if n&40 != 8 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = d + o
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	g = int32(int64(f) + int64(int32(20)<<(uint(c)%32)))
	h = l3
c:
	b = h & int32(int64(int32(2)<<(uint(c)%32))+int64(int32(-1)))
	if int32(1)<<(uint(c)%32) < 32769 {
		goto d
	}
	i = 2
	j = g + int32(uint32(b)>>(uint(i)%32))*20 + b<<(uint(i)%32)&12
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = l2 + 1
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	return
e:
	r = l2 + 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	goto b
a:
	h = b + 1
	goto c
d:
	k = g + b>>3*20 + b<<1&14
	q = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if q == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn9243(m *base.Module, l0 int32, l1 int32) {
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
	e = 4680776580337762304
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
	Fn9124(m, a+128, a+64, a+48, a+32, a+16)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn10015(m, a)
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
func Fn9277(m *base.Module) int32 {
	a := m.M
	var k, b, c, l, n, o, e, f, p, q, r, g, s, t, d int32
	var h, i, u, v, j int64
	var w float64
	_, _ = n, o
	k = m.G0
	b = k - 48
	m.G0 = b
	c = Fn9274(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	n = 0
	u = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	o = 8
	v = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	w = *(*float64)(unsafe.Add(a, _consts[25]))
	j = int64(*(*uint32)(unsafe.Add(a, _consts[26])))
	e = Fn10151(m, b+16, b)
	a = m.M
	if e != 2 {
		g = e
		goto d
	}
	if j == 2 {
		goto b
	}
	if j&4294967167 != 67 {
		goto b
	}
	f = base.I32_trunc_sat_f64_u(w)
	if f == 0 {
		d = c
		goto c
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(q+f)))
	g = base.B2i32(r == p)
d:
	if g != 0 {
		d = c
		goto c
	}
b:
	s = Fn8852(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
c:
	m.G0 = b + 48
	return d
a:
	return 0
}
func Fn9315(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn9299(m, b+32, b+16, b)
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
	Fn10017(m, 42, 63816)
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
func Fn9412(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j int32
	var c, d, e, k, l, n, o, p, f int64
	g = m.G0
	b = g - 112
	m.G0 = b
	h = Fn9357(m)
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
	Fn9151(m, b+64, b+48, b+32, b+16, b)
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
func Fn9423(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn10017(m, 42, 57520)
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
func Fn9438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var u, j, v, w, x, b, d, y, z, A, h, B, f, i, c, C int32
	var D, E, F, G, g, H, I, J, K, L, k, N, l, n, o, p int32
	var q, r, e int32
	var O, P, s, Q, R, t int64
	_, _, _ = z, H, K
	u = 0
	j = *(*int32)(unsafe.Add(a, _consts[27]))
	if j == u {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	l = j
	n = v
e:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	o = 15
	p = l2 ^ l1<<(uint(o)%32)
	q = (int32(uint32(p)>>(uint(o)%32)) ^ p) * -2048144777
	r = (int32(uint32(q)>>13) ^ q) * -1028477379
	e = n + l + (int32(uint32(r)>>16)^r)&4095*20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	return
d:
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	d = 81920
b:
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	if y != 0 {
		goto f
	}
	Fn10023(m)
	a = m.M
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[27])) = g
	L = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, g+k, L, int32(81920))
	N = *(*int32)(unsafe.Add(a, _consts[27]))
	l = N
	n = k
	goto e
h:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = I
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	R = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(R) >> 20)
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = Fn9991(m, J, 33555012, b)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8]))) = c + f
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = -2
	*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(c)>>4)))) = uint8(E)
	if f == 0 {
		g = c
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, G+c, F, f)
	g = c
	goto a
f:
	z = 0
	O = *(*int64)(unsafe.Add(a, _consts[17]))
	P = *(*int64)(unsafe.Add(a, _consts[18]))
	s = O + P
	Q = Fn10050(m)
	a = m.M
	if s < Q {
		goto i
	}
	*(*int64)(unsafe.Add(a, _consts[17])) = 0
	Fn10051(m, s)
	a = m.M
i:
	if !(uint32(d) < 8193) {
		A = Fn10052(m, d, w)
		a = m.M
		g = A
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[14]))))
	B = Fn10048(m, h)
	a = m.M
	if B == 0 {
		goto h
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[7]))))
	i = h * 12
	c = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	C = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	if uint32(C) <= uint32(c) {
		d = f
		goto b
	}
	goto c
	goto c
}
func Fn9456(m *base.Module, l0 float64, l1 int64, l2 int64) float64 {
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
func Fn9482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, c, f, g, h, i, e, d, j, k, l int32
	var o float64
	_ = n
	if l4 <= l0 {
		l = l4
	} else {
		n = 0
		b = *(*int32)(unsafe.Add(a, _consts[1]))
		o = *(*float64)(unsafe.Add(a, _consts[28]))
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
					*(*int32)(unsafe.Add(a, uint32(b+l3+j)+uint32(_consts[29]))) = e
				} else {
					*(*int32)(unsafe.Add(a, uint32(b+l2+j)+uint32(_consts[30]))) = e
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
func Fn9568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, j, b, k, c, e, l, n, f, g, h, i, o int32
	var p float64
	var q, r, s, t, u, v, w, x int64
	d = 0
	j = m.G0
	b = j - 64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = k + base.I32_trunc_sat_f64_u(p)
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if l == d {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn9569(m, l0, b+48, b+32, l3, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
c:
	m.G0 = b + 64
	return
a:
	if e&33 == 0 {
		i = d
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = 0
	if g < f {
		goto e
	}
	h = g
f:
	i = h
d:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn8839(m, l0, b+16, b, l3, i)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
b:
	return
e:
	h = f
	goto f
}
func Fn9579(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, b, k, d, l, n, e, f, g, o int32
	var p, c, h float64
	var q, r, s, t int64
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = k + base.I32_trunc_sat_f64_u(p)
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9568(m, b+32, b+16, b, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto a
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto a
	}
	g = base.I32_trunc_sat_f64_s(c)
c:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	o = *(*int32)(unsafe.Add(a, _consts[31]))
	if g == -1 {
		goto d
	}
	h = base.F64_convert_i32_s(o)
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 48
	return
b:
	return
a:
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
	goto c
f:
	e = -2147483648
	goto g
h:
	f = 0
	goto i
d:
	h = float64(-1)
	goto e
}
func Fn9699(m *base.Module, l0 int32, l1 int32) {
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
	Fn8678(m, a+96)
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
	l = *(*int64)(unsafe.Add(b, _consts[32]))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	n = *(*int64)(unsafe.Add(b, _consts[33]))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	Fn9677(m, a+80, a+48, a+32)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = 2
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	o = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = p
	Fn9808(m, l0, a+16, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 2144
		return
	}
b:
	return
}
func Fn9701(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	var h, i, j, k, l, n int64
	c = m.G0
	a = c - 2112
	m.G0 = a
	if 33030144 <= uint32(a+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(d-(a+64)) < 131073 {
		goto a
	}
	Fn8678(m, a+64)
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
	j = *(*int64)(unsafe.Add(b, _consts[32]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	k = *(*int64)(unsafe.Add(b, _consts[33]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	Fn9677(m, a+48, a+32, a+16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn10157(m, l0, a, 1140976, 6342432)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 2112
		return
	}
b:
	return
}
func Fn9703(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	var h, i, j, k, l, n int64
	c = m.G0
	a = c - 2112
	m.G0 = a
	if 33030144 <= uint32(a+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(d-(a+64)) < 131073 {
		goto a
	}
	Fn8678(m, a+64)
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
	j = *(*int64)(unsafe.Add(b, _consts[32]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	k = *(*int64)(unsafe.Add(b, _consts[33]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	Fn9677(m, a+48, a+32, a+16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn10157(m, l0, a, 1141408, 6342576)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 2112
		return
	}
b:
	return
}
func Fn9704(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	var h, i, j, k, l, n int64
	c = m.G0
	a = c - 2112
	m.G0 = a
	if 33030144 <= uint32(a+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(d-(a+64)) < 131073 {
		goto a
	}
	Fn8678(m, a+64)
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
	j = *(*int64)(unsafe.Add(b, _consts[32]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	k = *(*int64)(unsafe.Add(b, _consts[33]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	Fn9677(m, a+48, a+32, a+16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn10157(m, l0, a, 1141440, 6342648)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 2112
		return
	}
b:
	return
}
func Fn9705(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	var h, i, j, k, l, n int64
	c = m.G0
	a = c - 2112
	m.G0 = a
	if 33030144 <= uint32(a+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(d-(a+64)) < 131073 {
		goto a
	}
	Fn8678(m, a+64)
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
	j = *(*int64)(unsafe.Add(b, _consts[32]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	k = *(*int64)(unsafe.Add(b, _consts[33]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	Fn9677(m, a+48, a+32, a+16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn10157(m, l0, a, 1141416, 6342720)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 2112
		return
	}
b:
	return
}
func Fn9706(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	var h, i, j, k, l, n int64
	c = m.G0
	a = c - 2112
	m.G0 = a
	if 33030144 <= uint32(a+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(d-(a+64)) < 131073 {
		goto a
	}
	Fn8678(m, a+64)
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
	j = *(*int64)(unsafe.Add(b, _consts[32]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	k = *(*int64)(unsafe.Add(b, _consts[33]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	Fn9677(m, a+48, a+32, a+16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn10157(m, l0, a, 1141424, 6342792)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 2112
		return
	}
b:
	return
}
func Fn9707(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	var h, i, j, k, l, n int64
	c = m.G0
	a = c - 2112
	m.G0 = a
	if 33030144 <= uint32(a+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(d-(a+64)) < 131073 {
		goto a
	}
	Fn8678(m, a+64)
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
	j = *(*int64)(unsafe.Add(b, _consts[32]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	k = *(*int64)(unsafe.Add(b, _consts[33]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	Fn9677(m, a+48, a+32, a+16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn10157(m, l0, a, 1141432, 6342864)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 2112
		return
	}
b:
	return
}
func Fn9709(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	var h, i, j, k, l, n int64
	c = m.G0
	a = c - 2112
	m.G0 = a
	if 33030144 <= uint32(a+64) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(d-(a+64)) < 131073 {
		goto a
	}
	Fn8678(m, a+64)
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
	j = *(*int64)(unsafe.Add(b, _consts[32]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	k = *(*int64)(unsafe.Add(b, _consts[33]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	Fn9677(m, a+48, a+32, a+16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+56))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+48))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn10157(m, l0, a, 1141456, 6343008)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 2112
		return
	}
b:
	return
}
func Fn9743(m *base.Module, l0 int32) {
	b := m.M
	var f, a, g, h, i int32
	var d, c, e int64
	f = m.G0
	a = f - 2144
	m.G0 = a
	if 33030144 <= uint32(a+96) {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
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
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	e = 4697539803334311936
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	Fn9732(m, l0, a+32, a+16, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 2144
		return
	}
b:
	return
}
func Fn9821(m *base.Module) {
	a := m.M
	var B, d, C, D, e, o, E, F, h, i, G, b, H, I, J, K int32
	var f, L, p, j, k, q, N, c, O, r, s, P, Q, t, l, u int32
	var g, n, v, w, R, x, y, z, S int32
	var A int64
	_, _ = K, N
	B = m.G0
	d = B - 16
	m.G0 = d
	C = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if C&1 != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if D&1 != 0 {
		goto b
	}
	e = 3
j:
	o = Fn8696(m, e, d+8)
	a = m.M
	if o == 0 {
		goto k
	}
	if o != 8 {
		goto c
	}
	E = 1
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(E)
b:
	m.G0 = d + 16
	return
d:
	Fn8702(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8702(m, 71)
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
	i = Fn8672(m, h+17, 4)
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
	H = Fn8697(m, e, b, h)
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
	f = *(*int32)(unsafe.Add(a, _consts[35]))
	L = *(*int32)(unsafe.Add(a, _consts[36]))
	if f != L {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, _consts[37]))
	if f != 0 {
		goto n
	}
	j = 4
o:
	k = Fn8675(m, 8, j)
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
	R = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(v)&65535)%64))+-4))) = R
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[38]))) = g
e:
	e = e + 1
	goto j
l:
	G = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = 48
	b = G
	goto m
f:
	Fn9333(m)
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
	s = Fn8650(m, c)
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
	*(*int32)(unsafe.Add(a, _consts[36])) = j
	*(*int32)(unsafe.Add(a, _consts[37])) = k
	Fn8673(m, p)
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
	*(*int32)(unsafe.Add(a, _consts[35])) = f + 1
	Q = *(*int32)(unsafe.Add(a, _consts[37]))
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
	S = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(y)&65535)%64))<<(uint(x)%32)+-4))) = S
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[40]))) = g
	goto i
}
func Fn9848(m *base.Module, l0 int32) int32 {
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
	d = Fn9845(m, l0)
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
func Fn9983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	p = Fn9844(m, l3)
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
func Fn10010(m *base.Module, l0 float64, l1 int32) float64 {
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
	r = *(*int32)(unsafe.Add(a, _consts[41]))
	if -1 < r {
		e = r
		goto a
	}
	j = 1
	f = Fn9967(m, 33554792)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = j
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
	k = Fn9967(m, 33554795)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H == 47 {
		goto e
	}
	t = 33554554
f:
	if k != 0 {
		goto g
	}
	v = 33554562
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	w = c + 16
	J = Fn9982(m, w, 1024, t, c)
	a = m.M
	g = Fn9842(m, w, 33554769)
	a = m.M
	if g == 0 {
		goto b
	}
	x = 4
	K = Fn9983(m, c+12, 1, x, g)
	a = m.M
	if K != x {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != 1718180436 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 1
i:
	Q = Fn9861(m, g)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn9984(m, p, y, b+40, b+44, y, b+48)
	a = m.M
	X = int64(*(*int32)(unsafe.Add(a, uint32(n)+36)))
	S = Fn9985(m, p+X, n)
	a = m.M
	if -1 < S {
		z = n
		goto l
	}
k:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = 61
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
	o = 33555185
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
	t = 33554538
	goto f
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I != 0 {
		goto u
	}
	u = 33554562
v:
	v = u
	goto h
u:
	u = k
	goto v
b:
	N = Fn8652(m, d, 44)
	a = m.M
	if N != 0 {
		l = 0
		goto w
	}
	O = Fn8652(m, d, 47)
	a = m.M
	l = base.B2i32(O == 0)
w:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = l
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
func Fn10036(m *base.Module) {
	a := m.M
	var n, j, d, k, o, p, q, e, r, f, s, t, g, h, b, u int32
	var v, w, i, l, x int32
	var c, y float64
	_, _ = o, t
	n = *(*int32)(unsafe.Add(a, _consts[42]))
	if n < 1 {
		goto b
	}
	j = 0
	d = j
	k = j
c:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[43]))
	q = *(*int32)(unsafe.Add(a, uint32(p+d)))
	c = base.F64_convert_i32_u(q)
	e = 29
	r = *(*int32)(unsafe.Add(a, _consts[44]))
	if r != 0 {
		goto d
	}
	Fn10067(m, c, e)
	a = m.M
a:
	l = k + 1
	x = *(*int32)(unsafe.Add(a, _consts[42]))
	if l < x {
		d = d + 4
		k = l
		goto c
	}
b:
	return
d:
	f = base.I32_trunc_sat_f64_s(c)
	if f != 0 {
		goto e
	}
f:
	goto a
e:
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	if f < 1 {
		goto g
	}
	if !(uint32(f) < uint32(s)) {
	}
g:
	t = 0
	g = *(*int32)(unsafe.Add(a, _consts[45]))
	h = *(*int32)(unsafe.Add(a, _consts[46]))
	if h == 16 {
		b = g << 4
		u = 0
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = u
		v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
		y = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = c
		*(*int32)(unsafe.Add(a, _consts[45])) = (g + 1) & 15
		Fn10067(m, y, v)
		a = m.M
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = h + 1
	i = (g + h) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47]))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48]))) = e
	*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[49]))) = c
	goto f
}
func Fn10043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, s, d, t, g, b, h, e, u, v, i, f, w, c, j, x int32
	var y, k, z, A, l int32
	var n, o, B, p, C, D, E, q, F int64
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	d = s + l0<<8&134217472
	n = *(*int64)(unsafe.Add(a, uint32(d)+16))
	o = n & 1
	t = *(*int32)(unsafe.Add(a, _consts[50]))
	g = t + l0*12
	b = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l1 == r {
		goto c
	}
	if base.I32_wrap_i64(o) == 0 {
		B = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l3))) = B + base.I64_extend_i32_u(b)<<13
		return
	}
c:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = n & -2
	p = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if base.I32_wrap_i64(p)&1 != 0 {
		goto d
	}
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(h)
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = C & -2
	if b == h {
		goto a
	}
	e = 0
e:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(v+l0+e))) = uint8(u)
	i = e + 1
	if b != i {
		e = i
		goto e
	}
	if 15 <= uint32(b+-2) {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))))
	if 7 < uint32(f) {
		goto b
	}
	w = f + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b<<5+f<<2)+uint32(_consts[56]))) = l0
f:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p & -2
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	q = base.I64_extend_i32_u(b) << 13
	*(*int64)(unsafe.Add(a, uint32(l3))) = E + q
	if o == 0 {
		goto g
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = F + q
g:
	return
a:
	goto f
b:
	c = l0
	j = b
h:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(y+c))) = uint8(x)
	k = int32(uint32(c)>>3) & 536870904
	D = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[52]))) = D | int64(1)<<(uint(base.I64_extend_i32_u(c))%64)
	z = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = z + 1
	A = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(A) <= uint32(c) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = c
i:
	l = j + -1
	if l != 0 {
		c = c + 1
		j = l
		goto h
	}
	goto a
	goto a
}
func Fn10065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, n, o, p, q, r, s, g, t, Y, Z, u, aa, h, b int32
	var c, d, ab, v, i, w, x, y, z, A, B, C, ac, D, E, F int32
	var G, H, I, J, K, L, N, ad, ae, O int32
	var j, P, Q, R, S, T, e, U, V, af, ag, k, W, X, ah, ai int64
	_, _, _ = Y, aa, ad
	f = 0
	l = *(*int32)(unsafe.Add(a, _consts[57]))
	if l == f {
		g = f
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[58]))
	p = l + -1
	j = base.I64_extend_i32_u(l0)<<8 | base.I64_extend_i32_u(l1&255) | int64(-9223372036854775807-1)
	P = 33
	Q = (int64(uint64(j)>>(uint(P)%64)) ^ j) * -49064778989728563
	q = p & base.I32_wrap_i64(int64(uint64(Q)>>(uint(P)%64))^Q)
	R = *(*int64)(unsafe.Add(a, uint32(o+q<<3)))
	if R == 0 {
		g = n
		goto a
	}
	r = q
	S = R
b:
	if S != j {
		goto c
	}
	t = 1
d:
	if t != 0 {
		O = f
		goto e
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[59]))
	u = *(*int32)(unsafe.Add(a, _consts[57]))
	if Z<<1 < u {
		D = u
		goto f
	}
	aa = 0
	h = *(*int32)(unsafe.Add(a, _consts[58]))
	b = *(*int32)(unsafe.Add(a, _consts[57]))
	if b != 0 {
		goto g
	}
	c = 1024
h:
	d = Fn8675(m, c, 8)
	a = m.M
	if d == 0 {
		goto i
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = c
	*(*int32)(unsafe.Add(a, _consts[58])) = d
	if h == ab {
		goto j
	}
	if b < 1 {
		goto k
	}
	v = c + -1
	i = 0
l:
	e = *(*int64)(unsafe.Add(a, uint32(h+i<<3)))
	if e == 0 {
		goto m
	}
	U = 33
	V = (int64(uint64(e)>>(uint(U)%64)) ^ e) * -49064778989728563
	w = v & base.I32_wrap_i64(int64(uint64(V)>>(uint(U)%64))^V)
	x = d + w<<3
	af = *(*int64)(unsafe.Add(a, uint32(x)))
	if af == 0 {
		B = x
		goto n
	}
	y = w
o:
	z = (y + 1) & v
	A = d + z<<3
	ag = *(*int64)(unsafe.Add(a, uint32(A)))
	if ag != 0 {
		y = z
		goto o
	}
	B = A
n:
	*(*int64)(unsafe.Add(a, uint32(B))) = e
m:
	C = i + 1
	if C != b {
		i = C
		goto l
	}
k:
	Fn8673(m, h)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, _consts[57]))
	D = ac
f:
	E = *(*int32)(unsafe.Add(a, _consts[58]))
	F = D + -1
	k = base.I64_extend_i32_u(l0)<<8 | base.I64_extend_i32_u(l1&255) | int64(-9223372036854775807-1)
	W = 33
	X = (int64(uint64(k)>>(uint(W)%64)) ^ k) * -49064778989728563
	G = F & base.I32_wrap_i64(int64(uint64(X)>>(uint(W)%64))^X)
	H = E + G<<3
	ah = *(*int64)(unsafe.Add(a, uint32(H)))
	if ah == 0 {
		L = H
		goto p
	}
	I = G
q:
	J = (I + 1) & F
	K = E + J<<3
	ai = *(*int64)(unsafe.Add(a, uint32(K)))
	if ai != 0 {
		I = J
		goto q
	}
	L = K
p:
	*(*int64)(unsafe.Add(a, uint32(L))) = k
	N = 1
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = ae + N
	O = N
e:
	return O
a:
	t = g
	goto d
r:
	g = n
	goto a
c:
	s = (r + 1) & p
	T = *(*int64)(unsafe.Add(a, uint32(o+s<<3)))
	if T != 0 {
		r = s
		S = T
		goto b
	}
	goto r
i:
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c = b << 1
	goto h
}
func Fn10066(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var d, b, z, h, i, j, k, l, n, o, p, e, q, A, f, r int32
	var B, C, c int32
	var s float64
	var g, t, u, v, w, x, D, y, E, F int64
	d = 1
	if uint32(l1) < 3 {
		c = d
		goto a
	}
	if l1 != 4 {
		s = l0
		goto e
	}
	if base.F64_lt(l0, float64(2.251799813685248e+15)) != 0 {
		c = d
		goto a
	}
	s = base.F64_add(l0, float64(-2.251799813685248e+15))
e:
	b = base.I32_trunc_sat_f64_s(s)
	if b == 0 {
		c = d
		goto a
	}
	if b < 1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(z) <= uint32(b) {
		goto c
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[57]))
	if i == h {
		e = h
		goto b
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[58]))
	l = i + -1
	g = base.I64_extend_i32_u(b)<<8 | base.I64_extend_i32_u(l1&255) | int64(-9223372036854775807-1)
	t = 33
	u = (int64(uint64(g)>>(uint(t)%64)) ^ g) * -49064778989728563
	n = l & base.I32_wrap_i64(int64(uint64(u)>>(uint(t)%64))^u)
	v = *(*int64)(unsafe.Add(a, uint32(k+n<<3)))
	if v == 0 {
		e = j
		goto b
	}
	o = n
	w = v
f:
	if w != g {
		goto g
	}
	q = 1
h:
	return q
a:
	return c
c:
	A = *(*int32)(unsafe.Add(a, _consts[24]))
	f = A + int32(uint32(b)>>5)&134217696
	D = *(*int64)(unsafe.Add(a, uint32(f)))
	r = int32(uint32(b) >> 4)
	y = int64(1) << (uint(base.I64_extend_i32_u(r)) % 64)
	if D&y == 0 {
		c = 0
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[60]))
	if C == B {
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(E&y == 0) == 0 {
		goto d
	}
	return 1
b:
	q = e
	goto h
i:
	e = j
	goto b
g:
	p = (o + 1) & l
	x = *(*int64)(unsafe.Add(a, uint32(k+p<<3)))
	if x != 0 {
		o = p
		w = x
		goto f
	}
	goto i
d:
	F = *(*int64)(unsafe.Add(a, uint32(f)+8))
	c = base.I32_wrap_i64(int64(uint64(F)>>(uint(base.I64_extend_i32_u(r&63))%64))) & 1
	goto a
}
func Fn10082(m *base.Module, l0 int32) {
	a := m.M
	var D, o, E, g, F, G, H, I, J, c, K, b, p, L, d, e int32
	var q, h, i, r, s, j, t, u, k, v, l, n, f, N, O, w int32
	var x, y, z, A, B int32
	var P int64
	var C float64
	if l0 < 1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[24]))
	o = int32(uint32(l0) >> 5)
	P = *(*int64)(unsafe.Add(a, uint32(D+o&67108608+o&224)))
	if int64(uint64(P)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[51]))
	g = int32(uint32(l0) >> 13)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+g))))
	switch F + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	b = 0
c:
	p = 0
	if uint32(b) <= uint32(p) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[13]))
	d = p
h:
	e = d & 7
	q = d & -8
	h = q + 8
	if uint32(b) < uint32(h) {
		goto i
	}
	i = h
j:
	r = i - q
	if uint32(r) <= uint32(e) {
		goto k
	}
	s = 3
	j = int32(uint32(d)>>(uint(s)%32)) * 72
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = e << (uint(s) % 32)
	k = t + l0 + e
	v = e
	l = t + (l0 + 8) + u
	n = l0 + u
l:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(k+j))))
	if uint32(f) < 3 {
		goto a
	}
	if f != 255 {
		goto m
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	w = O + j + n
	x = *(*int32)(unsafe.Add(a, uint32(w+12)))
	y = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if y == N {
		goto n
	}
	Fn10038(m, base.F64_convert_i32_u(y), 6)
	a = m.M
n:
	if x == 0 {
		goto a
	}
	Fn10038(m, base.F64_convert_i32_u(x), 6)
	a = m.M
a:
	z = 1
	A = 8
	B = v + z
	if uint32(B) < uint32(r) {
		k = k + z
		v = B
		l = l + A
		n = n + A
		goto l
	}
k:
	if uint32(h) < uint32(b) {
		d = i
		goto h
	}
b:
	return
o:
	K = base.I32_div_u_s(c, int32(72))
	b = K << 3
	goto c
d:
	if 71 < uint32(c) {
		goto o
	}
	if uint32(c) <= 7 {
		goto g
	}
	b = int32(uint32(c+-8) >> 3)
	goto c
f:
	I = *(*int32)(unsafe.Add(a, _consts[50]))
	J = *(*int32)(unsafe.Add(a, uint32(I+g*12)+8))
	c = J << 13
	goto d
e:
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G+g*12))))
	c = H
	goto d
i:
	i = b
	goto j
m:
	C = *(*float64)(unsafe.Add(a, uint32(l+j)))
	if f&127 != 67 {
		goto p
	}
	if uint32(base.I32_trunc_sat_f64_u(C)) < uint32(L) {
		goto a
	}
p:
	Fn10038(m, C, f)
	a = m.M
	goto a
}
func Fn10087(m *base.Module, l0 int32) {
	a := m.M
	var b, K, C, L, N, O, o, P, f, D, Q, p, q, c, R, S int32
	var T, r, U, V, W, s, X, g, E, Y, t, u, d, Z, aa, ab int32
	var v, ac, F, h, ad, i, ae, af, ag, w, G, x, ah, y, ai, aj int32
	var z, A, e, ak, al, am, B, an, H, I int32
	var ao, ap, j, aq, J int64
	var k, ar, l, as, n, at float64
	_, _, _, _, _ = L, Q, U, Y, aj
	if l0 < 1 {
		goto b
	}
	b = l0
h:
	K = *(*int32)(unsafe.Add(a, _consts[24]))
	C = int32(uint32(b) >> 5)
	ao = *(*int64)(unsafe.Add(a, uint32(K+C&67108608+C&224)))
	if int64(uint64(ao)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto b
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(N+b)+4))
	k = base.F64_convert_i32_u(O)
	o = 195
	P = *(*int32)(unsafe.Add(a, _consts[44]))
	if P != 0 {
		goto i
	}
	Fn10067(m, k, o)
	a = m.M
c:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(V+b)+8))
	l = base.F64_convert_i32_u(W)
	s = 195
	X = *(*int32)(unsafe.Add(a, _consts[44]))
	if X != 0 {
		goto j
	}
	Fn10067(m, l, s)
	a = m.M
d:
	ac = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(F+b)+12))
	if h == ac {
		w = F
		goto k
	}
	if 1 <= h {
		goto l
	}
m:
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	w = ag
k:
	G = *(*int32)(unsafe.Add(a, uint32(w+b)+16))
	if G == 0 {
		H = w
		goto n
	}
	n = base.F64_convert_i32_s(G)
	x = 72
	ah = *(*int32)(unsafe.Add(a, _consts[44]))
	if ah != 0 {
		goto o
	}
	Fn10067(m, n, x)
	a = m.M
e:
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	H = an
n:
	I = *(*int32)(unsafe.Add(a, uint32(H+b)))
	if 0 < I {
		b = I
		goto h
	}
b:
	return
i:
	f = base.I32_trunc_sat_f64_s(k)
	if f != 0 {
		goto p
	}
f:
	goto c
p:
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(f) < uint32(D) {
		goto f
	}
	if f < 1 {
		goto q
	}
	if !(uint32(f) < uint32(D)) {
	}
q:
	Q = 0
	p = *(*int32)(unsafe.Add(a, _consts[45]))
	q = *(*int32)(unsafe.Add(a, _consts[46]))
	if q == 16 {
		c = p << 4
		R = 0
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = R
		S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = o
		ar = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = k
		*(*int32)(unsafe.Add(a, _consts[45])) = (p + 1) & 15
		Fn10067(m, ar, S)
		a = m.M
		goto c
	}
	T = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = q + 1
	r = (p + q) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[47]))) = T
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48]))) = o
	*(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[49]))) = k
	goto f
j:
	g = base.I32_trunc_sat_f64_s(l)
	if g != 0 {
		goto r
	}
g:
	goto d
r:
	E = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(g) < uint32(E) {
		goto g
	}
	if g < 1 {
		goto s
	}
	if !(uint32(g) < uint32(E)) {
	}
s:
	Y = 0
	t = *(*int32)(unsafe.Add(a, _consts[45]))
	u = *(*int32)(unsafe.Add(a, _consts[46]))
	if u == 16 {
		d = t << 4
		Z = 0
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))) = Z
		aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48]))) = s
		as = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))) = l
		*(*int32)(unsafe.Add(a, _consts[45])) = (t + 1) & 15
		Fn10067(m, as, aa)
		a = m.M
		goto d
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = u + 1
	v = (t + u) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47]))) = ab
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[48]))) = s
	*(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[49]))) = l
	goto g
l:
	ad = *(*int32)(unsafe.Add(a, _consts[24]))
	i = ad + int32(uint32(h)>>5)&67108832
	ap = *(*int64)(unsafe.Add(a, uint32(i)))
	j = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(h)>>4))) % 64)
	if ap&j == 0 {
		goto a
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[60]))
	if af == ae {
		goto t
	}
	aq = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if aq&j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = 1
t:
	J = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if J&j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = J | j
a:
	goto m
o:
	y = base.I32_trunc_sat_f64_s(n)
	if y != 0 {
		goto u
	}
v:
	goto e
u:
	ai = *(*int32)(unsafe.Add(a, _consts[13]))
	if y < 1 {
		goto w
	}
	if !(uint32(y) < uint32(ai)) {
	}
w:
	aj = 0
	z = *(*int32)(unsafe.Add(a, _consts[45]))
	A = *(*int32)(unsafe.Add(a, _consts[46]))
	if A == 16 {
		e = z << 4
		ak = 0
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47]))) = ak
		al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48]))) = x
		at = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
		*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))) = n
		*(*int32)(unsafe.Add(a, _consts[45])) = (z + 1) & 15
		Fn10067(m, at, al)
		a = m.M
		goto e
	}
	am = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = A + 1
	B = (z + A) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[47]))) = am
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[48]))) = x
	*(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[49]))) = n
	goto v
}
func Fn10102(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, z, A, d, B, C, D, E, F, e, n, f, o, p, g int32
	var q, G, H, I, h, r, s, i, b, t, J, u, v, K, j, L int32
	var N, k, O, P, Q, R, S, l, T, U, w int32
	var c, V int64
	_ = G
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(l0)>>4)))))
	switch z + -245 {
	case 0, 1, 4:
		goto a
	default:
	case 5:
		goto e
	}
	if l0 < 1 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[24]))
	u = int32(uint32(l0) >> 5)
	V = *(*int64)(unsafe.Add(a, uint32(J+u&67108608+u&224)))
	v = int32(uint32(l0) >> 4)
	if int64(uint64(V)>>(uint(base.I64_extend_i32_u(v))%64))&1 == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(K+v))))
	switch j + -245 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto a
	case 8:
		goto l
	}
	if 194 < uint32((j+-1)&255) {
		goto a
	}
	Fn10076(m, l0, j)
	a = m.M
a:
	return
e:
	A = *(*int32)(unsafe.Add(a, _consts[51]))
	d = int32(uint32(l0) >> 13)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+d))))
	switch B + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		e = x
	}
c:
	n = e + l0
	if uint32(n) < uint32(l2) {
		goto o
	}
	f = l2
p:
	o = l1 - l0
	if uint32(l1) < uint32(o) {
		goto q
	}
	p = o
r:
	g = p&-8 + l0
	if uint32(f) <= uint32(g) {
		goto a
	}
	q = int32(uint32(f-g) >> 3)
	if q == 0 {
		goto s
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, _consts[13]))
	h = H + g
	r = q
t:
	c = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(c) < 18444492273895866368 {
		goto b
	}
	s = base.I32_wrap_i64(int64(uint64(c) >> 43))
	i = s & 255
	if uint32(i) < 3 {
		goto b
	}
	b = base.I32_wrap_i64(c)
	if i != 4 {
		goto u
	}
	if c&4398046511104 == 0 {
		goto b
	}
	Fn10038(m, base.F64_add(base.F64_convert_i32_u(b), float64(2.251799813685248e+15)), 4)
	a = m.M
b:
	t = r + -1
	if t != 0 {
		h = h + 8
		r = t
		goto t
	}
s:
	return
n:
	E = *(*int32)(unsafe.Add(a, _consts[50]))
	F = *(*int32)(unsafe.Add(a, uint32(E+d*12)+8))
	e = F << 13
	goto c
m:
	C = *(*int32)(unsafe.Add(a, _consts[50]))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C+d*12))))
	e = D
	goto c
o:
	f = n
	goto p
q:
	p = 0
	goto r
u:
	if b == 0 {
		goto b
	}
	if uint32(I) <= uint32(b) {
		goto v
	}
	if s&127 == 67 {
		goto b
	}
v:
	Fn10038(m, base.F64_convert_i32_u(b), i)
	a = m.M
	goto b
g:
	Fn9868(m, l0)
	a = m.M
	goto a
h:
	Fn10072(m, l0)
	a = m.M
	goto a
l:
	Fn10087(m, l0)
	a = m.M
	goto a
k:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(U+l0)+4))
	if w == T {
		goto a
	}
	Fn10038(m, base.F64_convert_i32_s(w), 37)
	a = m.M
	goto a
j:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[51]))
	k = int32(uint32(l0) >> 13)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+k))))
	switch O + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		l = L
	}
d:
	Fn10068(m, l0, int32(uint32(l)>>3))
	a = m.M
	goto a
f:
	Fn10082(m, l0)
	a = m.M
	goto a
i:
	Fn10084(m, l0)
	a = m.M
	goto a
x:
	R = *(*int32)(unsafe.Add(a, _consts[50]))
	S = *(*int32)(unsafe.Add(a, uint32(R+k*12)+8))
	l = S << 13
	goto d
w:
	P = *(*int32)(unsafe.Add(a, _consts[50]))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P+k*12))))
	l = Q
	goto d
}
func Fn10108(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b float64
	var d, e, f, g, j, c, h int64
	var k, i int32
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e = d + -1
	if 3 < uint64(e) {
		goto a
	}
	switch base.I32_wrap_i64(e) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto c
	}
	f = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(f) {
		goto d
	}
	g = f
e:
	c = g
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	i = k + l0
	*(*int32)(unsafe.Add(a, uint32(i))) = l1 + 1
	if c == 0 {
		goto f
	}
	h = c
g:
	*(*int64)(unsafe.Add(a, uint32(i+l1<<3)+16)) = h
	return
a:
	c = d<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
c:
	if base.F64_ge(b, float64(0)) == 0 {
		goto h
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
h:
	j = Fn9997(m, b)
	a = m.M
	c = j
	goto b
d:
	g = 9221120237041090560
	goto e
f:
	h = -2243003720663040
	goto g
}
func Fn10109(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b float64
	var d, e, f, g, j, c, h int64
	var k, i int32
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e = d + -1
	if 3 < uint64(e) {
		goto a
	}
	switch base.I32_wrap_i64(e) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto c
	}
	f = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(f) {
		goto d
	}
	g = f
e:
	c = g
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	i = k + l0
	*(*int32)(unsafe.Add(a, uint32(i))) = l1 + 1
	if c == 0 {
		goto f
	}
	h = c
g:
	*(*int64)(unsafe.Add(a, uint32(i+l1<<3)+16)) = h
	return
a:
	c = d<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
c:
	if base.F64_ge(b, float64(0)) == 0 {
		goto h
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
h:
	j = Fn9997(m, b)
	a = m.M
	c = j
	goto b
d:
	g = 9221120237041090560
	goto e
f:
	h = -2243003720663040
	goto g
}
func Fn10124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, A, b, g, B, C, D, n, E, j, o, c, F, G, H int32
	var I, J, p, K, L, N, O, w, k, q, d, P, Q, R, S, T int32
	var U, V, e, h, W, X, Y, r, Z, l, s, f, aa, ab, ac, ad int32
	var ae, t, af, ag, ah, ai, i, aj, x int32
	var ak, al, y, am, an, ao, ap, z, aq, ar int64
	_, _, _, _, _, _ = C, K, O, X, af, ai
	u = l0 << (uint(l1) % 32)
	v = int32(int64(u) + int64(int32(12)))
	if uint32(v) < 8193 {
		goto g
	}
	A = m.G0
	b = A - 32
	m.G0 = b
	g = v
d:
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	if B != 0 {
		goto h
	}
	Fn10023(m)
	a = m.M
	goto d
a:
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	x = aj + i
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l0
	return i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(u)+int64(int32(19))))>>3))+uint32(_consts[14]))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[7]))))
	q = w * 12
	d = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	P = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	if uint32(P) <= uint32(d) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8]))) = d + k
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	S = 254
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(d)>>4)))) = uint8(S)
	if k == Q {
		i = d
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, U+d, T, k)
	i = d
	goto a
j:
	i = p
	goto a
k:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = L
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	an = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(an) >> 20)
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = Fn9991(m, N, 33555012, b)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 32
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8]))) = c + j
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = -2
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(c)>>4)))) = uint8(H)
	if j == 0 {
		p = c
		goto b
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, J+c, I, j)
	p = c
	goto b
h:
	C = 0
	ak = *(*int64)(unsafe.Add(a, _consts[17]))
	al = *(*int64)(unsafe.Add(a, _consts[18]))
	y = ak + al
	am = Fn10050(m)
	a = m.M
	if y < am {
		goto m
	}
	*(*int64)(unsafe.Add(a, _consts[17])) = 0
	Fn10051(m, y)
	a = m.M
m:
	if !(uint32(g) < 8193) {
		D = Fn10052(m, g, 0)
		a = m.M
		p = D
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[14]))))
	E = Fn10048(m, n)
	a = m.M
	if E == 0 {
		goto k
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[7]))))
	o = n * 12
	c = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	F = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	if uint32(F) <= uint32(c) {
		g = j
		goto d
	}
	goto l
i:
	V = m.G0
	e = V - 32
	m.G0 = e
	h = k
e:
	W = *(*int32)(unsafe.Add(a, _consts[13]))
	if W != 0 {
		goto n
	}
	Fn10023(m)
	a = m.M
	goto e
o:
	i = t
	goto a
p:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = ag
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	ar = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(ar) >> 20)
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = Fn9991(m, ah, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 32
	goto o
f:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8]))) = f + l
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	ac = -2
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(f)>>4)))) = uint8(ac)
	if l == 0 {
		t = f
		goto c
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ae+f, ad, l)
	t = f
	goto c
n:
	X = 0
	ao = *(*int64)(unsafe.Add(a, _consts[17]))
	ap = *(*int64)(unsafe.Add(a, _consts[18]))
	z = ao + ap
	aq = Fn10050(m)
	a = m.M
	if z < aq {
		goto q
	}
	*(*int64)(unsafe.Add(a, _consts[17])) = 0
	Fn10051(m, z)
	a = m.M
q:
	if !(uint32(h) < 8193) {
		Y = Fn10052(m, h, 0)
		a = m.M
		t = Y
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[14]))))
	Z = Fn10048(m, r)
	a = m.M
	if Z == 0 {
		goto p
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[7]))))
	s = r * 12
	f = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	aa = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	if uint32(aa) <= uint32(f) {
		h = l
		goto e
	}
	goto f
	goto f
}
func Fn10155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn10157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn9162(m, l0, b, l2, l3)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto e
	}
	return
}
func Fn10571(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn305(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11025(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn6009(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11047(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5313(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11059(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn6744(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11061(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4677(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11084(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn931(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11085(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4413(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11088(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2934(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11090(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn6784(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11108(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn7523(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11112(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn3767(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11123(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn3568(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11125(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4916(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11131(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn605(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11135(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn7866(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11140(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn3617(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11151(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn699(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11154(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn7815(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11184(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn213(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11215(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn7082(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11221(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn7294(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn11839(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2198(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn12280(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn963(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn12282(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn6772(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn12283(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn8211(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn12284(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn3901(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn12316(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1454(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn12337(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5914(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn12681(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn7124(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn12778(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5549(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn12779(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5748(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn12813(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5821(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn12839(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4002(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn12860(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn6093(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn12865(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn6103(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn12969(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5731(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13002(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5015(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13077(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn507(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13099(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn510(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13134(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4576(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13174(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn7863(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13203(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn3953(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13272(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4519(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13291(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5882(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13292(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5887(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13300(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2791(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13303(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn8455(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13367(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var e, b, f int32
	var d, c, g, h, i, j, k, l, n, o, p int64
	e = m.G0
	b = e - 128
	m.G0 = b
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(l1))
	d = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	g = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	Fn832(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 128
	return
}
func Fn13384(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5739(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13394(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5565(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13395(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5866(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13406(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4626(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13407(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5607(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13409(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5609(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13417(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5814(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13430(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn8161(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13434(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1172(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13468(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5722(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13484(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn7445(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13615(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn6980(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn13624(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn3912(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn14003(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn7084(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn14038(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn8556(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn14071(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4315(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn14083(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn3914(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn14218(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1548(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn14222(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4818(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn14246(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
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
	q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn4268(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn14267(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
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
	q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn8227(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn14368(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5317(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn14666(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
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
	q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn7724(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn14778(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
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
	q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn118(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn14832(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn3215(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn14930(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn6629(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn14931(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn3869(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn15008(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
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
	q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn7669(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn15041(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn6890(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn15263(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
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
	q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn7627(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn15320(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4873(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn15341(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1192(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn15426(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1054(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn15493(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1428(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn15649(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn8329(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn15651(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn8567(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn15652(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5178(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn15653(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4598(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn15664(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1748(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn15669(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2654(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn15671(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5472(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn15672(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2591(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn15675(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5179(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn15735(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4691(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn16040(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4875(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn16203(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn620(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn16271(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn8244(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn16323(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn3076(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn16351(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn232(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn16372(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn3128(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn16381(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5380(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn16402(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn3979(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn16403(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5334(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn16408(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn848(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn16445(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn5091(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn16487(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn7637(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn16544(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1903(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn16559(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn6217(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn16677(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn424(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn16912(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2428(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn16920(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn5288(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn17052(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1670(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn17106(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4742(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn17165(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn17290(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4379(m, l0, f, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 112
	return
}
