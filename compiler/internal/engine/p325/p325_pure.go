package p325

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p324"
	"math"
	"unsafe"
)

func Fn37(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var g, a, h, i, j, e, k, l int32
	var n float64
	var c, f, o, p, q, d, r, s, t, u int64
	g = m.G0
	a = g - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+160)) < 131073 {
		goto a
	}
	Fn8678(m, a+160)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	e = j + l1
	n = *(*float64)(unsafe.Add(b, uint32(e)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = n
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	o = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	Fn9870(m, a+128, a+80, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	r = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	u = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2208
		return
	}
b:
	return
}
func Fn58(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u int64
	g = m.G0
	a = g - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+144)) < 131073 {
		goto a
	}
	Fn8678(m, a+144)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = n
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	o = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[2])))
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = f
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = r
	Fn9876(m, a+96, a+64, a+48, a+32, a+16)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn10157(m, l0, a, 621792, 5910360)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2192
		return
	}
b:
	return
}
func Fn247(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, i, j, k, l, n int32
	var o, p, q, r, c, d, s, t, e int64
	f = m.G0
	a = f - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[1]))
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
	o = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p
	Fn10157(m, a+112, a+48, 721928, 5578512)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = r
	Fn10157(m, a+96, a+32, 723760, 5578584)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+104))
	if k != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
	b = m.M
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
	c = 4678082227093897216
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	s = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	Fn9166(m, a+80, a+16, 752320, a, 5578656, 1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(l0))) = e
	m.G0 = a + 2176
	return
}
func Fn255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k, l int32
	var n float64
	var c, e, o, p, q, r, s, t, u, v, w int64
	f = m.G0
	b = f - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+3208))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3216)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	Fn9881(m, b+112, b+64, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	Fn10157(m, b+96, b+32, 723152, 5489448)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2192
	return
a:
	return
c:
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto d
}
func Fn296(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u int64
	g = m.G0
	a = g - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+144)) < 131073 {
		goto a
	}
	Fn8678(m, a+144)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = n
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	o = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[4])))
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = f
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = r
	Fn9876(m, a+96, a+64, a+48, a+32, a+16)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn10157(m, l0, a, 621792, 5853264)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2192
		return
	}
b:
	return
}
func Fn358(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, j, k int32
	var l, n, o, p, c, d, q, r, s, t, u, v, e int64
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
	l = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = n
	Fn10157(m, a+144, a+80, 268120, 3709752)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	Fn10157(m, a+128, a+64, 433048, 3709824)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	d = 4683277419535138816
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	q = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = v
	Fn9876(m, a+96, a+48, a+32, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		e = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
		*(*int64)(unsafe.Add(b, uint32(l0))) = e
		m.G0 = a + 2208
		return
	}
a:
	return
}
func Fn370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e, a, f, g, h, i, j int32
	var c, d, k, l, n, o, p, q, r, s, t, u int64
	e = m.G0
	a = e - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[1]))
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
	c = 4684424210162909184
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	k = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	Fn9900(m, a+112, a+64, a+48)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = o
	Fn369(m, a+96, l1, a+32)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if j == 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = r
	s = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2176
	return
a:
	return
c:
	t = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(l0))) = u
	goto d
}
func Fn483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k, l int32
	var n float64
	var c, e, o, p, q, r, s, t, u, v, w int64
	f = m.G0
	b = f - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	Fn9881(m, b+112, b+64, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	Fn10157(m, b+96, b+32, 6328, 4474968)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2192
	return
a:
	return
c:
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto d
}
func Fn628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, g, c, h, d, r, e, f, s, i, j, k, t int32
	var l, u float64
	var n, v, w, x, y, z int64
	o = m.G0
	b = o - 2096
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = *(*float64)(unsafe.Add(a, uint32(h)+8))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = l
	if n == 7 {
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[6])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + s
	j = f & 65535
	k = j << 3
	v = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	u = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = u
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2096
	return
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(l)
	goto f
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn9162(m, b+16, b, 268120, 4323984)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn737(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, f, p, c, q, g, r, h, s, t, d, u, v int32
	var i, j, k, l, w, e, x, y, z int64
	var A, B, C, D float64
	_ = v
	n = m.G0
	b = n - 160
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if o != 0 {
		t = m.G0
		d = t - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33554495
		*(*int32)(unsafe.Add(a, uint32(d))) = 33554836
		u = *(*int32)(unsafe.Add(a, _consts[7]))
		v = Fn9991(m, u, 33554854, d)
		a = m.M
		Fn9333(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = *(*int32)(unsafe.Add(a, _consts[0]))
		p = *(*int32)(unsafe.Add(a, uint32(l1)+124))
		c = f + p
		i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
		A = *(*float64)(unsafe.Add(a, uint32(c)+8))
		*(*float64)(unsafe.Add(a, uint32(b)+112)) = A
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		g = f + q
		j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
		B = *(*float64)(unsafe.Add(a, uint32(g)+8))
		*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
		r = *(*int32)(unsafe.Add(a, uint32(g)))
		h = f + r
		C = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
		*(*float64)(unsafe.Add(a, uint32(b)+144)) = C
		k = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
		D = *(*float64)(unsafe.Add(a, uint32(c)+24))
		l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+96)) = D
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
		w = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
		e = 0
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
		x = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		y = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
		z = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b))) = z
		Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
		a = m.M
		s = m.ExcPending
		if s != 0 {
			return
		}
		m.G0 = b + 160
		return
	}
}
func Fn741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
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
	Fn9886(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
	p = *(*float64)(unsafe.Add(a, uint32(e)+952))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+960)))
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
func Fn826(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, k, l, n int32
	var o, p, q, r, c, s, d, e, t, u, f int64
	g = m.G0
	a = g - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	o = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p
	Fn10157(m, a+112, a+48, 721928, 5574336)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = r
	Fn10157(m, a+96, a+32, 723760, 5574408)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	s = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	if base.I32_wrap_i64(c) != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
	b = m.M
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
	d = 4694467149371015168
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	t = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	Fn9166(m, a+80, a+16, 444352, a, 5574480, 1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	m.G0 = a + 2176
	return
}
func Fn836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn9886(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
	p = *(*float64)(unsafe.Add(a, uint32(e)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+176)))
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
func Fn990(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, j, c, k, l int32
	var n, o, d, p, e, q, r, s, t, u int64
	var v, w float64
	f = m.G0
	a = f - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[1]))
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
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = o
	Fn10157(m, a+128, a+64, 183536, 5228448)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	v = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = v
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	p = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p
	Fn10157(m, a+96, a+48, 111736, 5228520)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+80)) = w
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	q = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	u = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn991(m, l0, a, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2192
		return
	}
a:
	return
}
func Fn1023(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p int32
	var c, d, q, r, e, f, s, t, u, g int64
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
	c = 4683467085290930176
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	Fn9900(m, a+112, a+48, a+32)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if e == 0 {
		goto d
	}
	if e != 7 {
		goto c
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+112))
	if base.I32_trunc_sat_f64_u(v) != 0 {
		goto c
	}
d:
	Fn10017(m, 42, 97192)
	b = m.M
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
	n = *(*int32)(unsafe.Add(b, _consts[14]))
	o = Fn10113(m, n+3958, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = base.F64_convert_i32_u(o)
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn9892(m, a+64, a+16, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = a + 2176
	return
}
func Fn1025(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p, q int32
	var c, d, r, s, e, f, t, u, v, g int64
	var w float64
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
	c = 4683467085290930176
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	Fn9900(m, a+112, a+48, a+32)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if e == 0 {
		goto d
	}
	if e != 7 {
		goto c
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+112))
	if base.I32_trunc_sat_f64_u(w) != 0 {
		goto c
	}
d:
	Fn10017(m, 42, 97192)
	b = m.M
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
	n = 0
	o = *(*int32)(unsafe.Add(b, _consts[14]))
	p = Fn10113(m, o+3960, n)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = base.F64_convert_i32_u(p)
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = v
	Fn9892(m, a+64, a+16, a)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = a + 2176
	return
}
func Fn1074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j int32
	var c, k, l, n, o, p, q, r, s, t, u, v, w, x, y int64
	d = m.G0
	b = d - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if g != 4 {
		goto d
	}
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn9896(m, b+80, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto e
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10004(m, l0, b+16, b)
	a = m.M
a:
	m.G0 = b + 2144
	return
c:
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto f
	}
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	Fn10004(m, l0, b+64, b+48)
	a = m.M
	goto a
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto a
f:
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto a
}
func Fn1159(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, c int32
	var r, d, e float64
	var s, t, f, g, u, v, w, x int64
	h = m.G0
	b = h - 2128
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
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 72 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(r))))
	e = base.F64_convert_i32_u(n)
d:
	c = base.F64_gt(e, float64(0))
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 2128
	return
a:
	return
f:
	u = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	p = Fn10149(m, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = base.B2i32(p == 1)
	goto e
c:
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn9872(m, b+2112, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	f = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 0
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g
	if f != g {
		goto f
	}
	e = d
	goto d
}
func Fn1324(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, i, d, j, k, l int32
	var n float64
	var e, o, c, p, q, r, s, t, u int64
	f = m.G0
	a = f - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[1]))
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
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	d = i + l1
	n = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = n
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	o = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	Fn10157(m, a+112, a+64, 710216, 5811432)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	p = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	Fn9870(m, a+96, a+48, a+32, a+16)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn10157(m, l0, a, 710232, 5811504)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2192
		return
	}
a:
	return
}
func Fn1417(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l, n int32
	var o float64
	var d, p, e, f, q, r, s, t, u, v int64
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
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	o = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = o
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	p = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	Fn10157(m, a+112, a+64, 710216, 5811648)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	q = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = t
	Fn9870(m, a+96, a+48, a+32, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = v
	Fn10157(m, l0, a, 710232, 5811720)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 2192
		return
	}
a:
	return
}
func Fn1574(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, e, c, o, d, p, q int32
	var r, s, t, u float64
	var f, g, h, v, w, x, i, j int64
	k = m.G0
	b = k - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = e + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = r
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	s = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = s
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	d = e + o
	t = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = t
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn1575(m, b+48, p, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+48))
	i = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = u
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, l1)
	a = m.M
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2160
	return
b:
	return
}
func Fn1712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k int32
	var l float64
	var c, e, n, o, p, q, r, s, t, u, v, w, x int64
	f = m.G0
	b = f - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	l = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	n = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2192
	return
b:
	return
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto d
}
func Fn1736(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, d, n int32
	var o, p float64
	var e, c, f, g, q, r, s, t, h int64
	i = m.G0
	b = i - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	d = l + l1
	o = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	p = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn9933(m, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn1755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l, n int32
	var o, p float64
	var d, q, r, s, t, u, e, v, w, x, y int64
	f = m.G0
	b = f - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = o
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+96, b+64, 440984, 3776640)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn9881(m, l0, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	p = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	if e != 0 {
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
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9166(m, b+80, b+16, 441744, b, 3776712, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.G0 = b + 2176
	return
}
func Fn1792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
	p = *(*float64)(unsafe.Add(a, uint32(e)+1000))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1008)))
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
func Fn1814(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, f, e, n, c, o, p int32
	var q, r, s float64
	var g, h, i, t, u, d, v, w, x int64
	j = m.G0
	b = j - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	q = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = q
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	c = f + n
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	s = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = s
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	Fn1815(m, l0, o, b+64, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = b + 2192
		return
	}
b:
	return
}
func Fn1918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k int32
	var l float64
	var d, n, o, p, q, r, s, t, u, v, w, x int64
	e = m.G0
	b = e - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = l
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	n = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	Fn9305(m, b+96, b+64, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn10157(m, b+80, b+32, 3104, 4512984)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2176
	return
a:
	return
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto d
}
func Fn1960(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, e, f, l, n, g, o, p int32
	var q, r float64
	var c, h, s, t, d, u, v, w, x int64
	i = m.G0
	a = i - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+160)) < 131073 {
		goto a
	}
	Fn8678(m, a+160)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	f = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = q
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = h
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	n = *(*int32)(unsafe.Add(b, uint32(e+l)))
	g = e + n
	s = int64(*(*uint8)(unsafe.Add(b, uint32(g)+160)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = s
	r = *(*float64)(unsafe.Add(b, uint32(g)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = r
	t = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	Fn9881(m, a+112, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	u = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = x
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2208
		return
	}
b:
	return
}
func Fn1995(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, j int32
	var k, l, n, o, p, q, r, c, d, e int64
	f = m.G0
	a = f - 2176
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[1]))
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
	k = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	Fn1984(m, a+2160, l1, a+16)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	if n&4294967167 != 67 {
		goto d
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = p
c:
	c = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	d = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4687689759697403904
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4683344489744433152
	Fn10143(m, l0, 3, a+32)
	b = m.M
	m.G0 = a + 2176
	return
a:
	return
d:
	q = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+2160))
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
func Fn2037(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, e, f, l, n, g, o, p int32
	var q, r float64
	var c, h, s, t, d, u, v, w, x int64
	i = m.G0
	a = i - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+160)) < 131073 {
		goto a
	}
	Fn8678(m, a+160)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	f = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = q
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = h
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	n = *(*int32)(unsafe.Add(b, uint32(e+l)))
	g = e + n
	s = int64(*(*uint8)(unsafe.Add(b, uint32(g)+160)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = s
	r = *(*float64)(unsafe.Add(b, uint32(g)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = r
	t = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	Fn9881(m, a+112, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	u = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = x
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2208
		return
	}
b:
	return
}
func Fn2190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k int32
	var l float64
	var d, n, o, p, q, r, s, t, u, v, w, x int64
	e = m.G0
	b = e - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = l
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	n = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	Fn9305(m, b+96, b+64, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn10157(m, b+80, b+32, 3104, 4513128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2176
	return
a:
	return
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto d
}
func Fn2191(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, c, n, d, o, p int32
	var q, r, e, s, t, u int64
	var f, v, w, g, h, i float64
	j = m.G0
	b = j - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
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
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	c = Fn10129(m, b+32, 164720, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if c != 0 {
		goto c
	}
	f = float64(1)
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	if c != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	d = n + l1
	v = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = v
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn9878(m, b+48, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	w = *(*float64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	g = float64(1)
	if base.I32_trunc_sat_f64_u(w) != 0 {
		goto f
	}
	h = float64(0)
g:
	if p != 0 {
		goto h
	}
	i = h
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
e:
	m.G0 = b + 2128
	return
b:
	return
c:
	f = float64(0)
	goto d
f:
	h = g
	goto g
h:
	i = g
	goto i
}
func Fn2220(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, c, q, d int32
	var e, f, r, s, g, t, u int64
	var h, i, j, k float64
	l = m.G0
	b = l - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+32)) < 131073 {
		goto d
	}
	Fn8678(m, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(f+-1) {
		goto f
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto a
	}
g:
	c = 2
h:
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(g+-1) {
		goto i
	}
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto b
	}
	d = c
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 2080
	return
e:
	return
a:
	c = 0
	goto h
f:
	if f == 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	p = Fn10003(m, b+16)
	a = m.M
	if p != 0 {
		goto g
	}
	goto a
b:
	d = c | 1
	goto c
i:
	if g == 0 {
		d = c
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	q = Fn10003(m, b)
	a = m.M
	if q == 0 {
		d = c
		goto c
	}
	goto b
	goto b
}
func Fn2402(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h, c, i, j, k, l int32
	var n float64
	var d, o, p, q, r, s, t, u, v, w int64
	e = m.G0
	a = e - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(f-(a+144)) < 131073 {
		goto b
	}
	Fn8678(m, a+144)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	c = h + l1
	n = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = n
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	o = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	Fn10157(m, a+112, a+64, 721928, 5845488)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q
	Fn10157(m, a+96, a+48, 722080, 5845560)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = s
	Fn10157(m, a+80, a+32, 724152, 5845632)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	Fn9881(m, l0, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2192
		return
	}
a:
	return
}
func Fn2475(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, e, f, g int32
	var h, i, j, k, t, u, v, w int64
	var c, l, d, n float64
	o = m.G0
	b = o - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+80)) < 131073 {
		goto b
	}
	Fn8678(m, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(i) != 4 {
		goto c
	}
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	k = 4632796641680687104
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn9070(m, l0, 8, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	if i == 1 {
		e = l1
		goto e
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn9067(m, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = b + 48
e:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	g = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(g ^ 54)
	goto d
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		f = 0
		goto h
	}
	l = float64(4.294967296e+09)
	d = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), l)), c)
	if base.F64_lt(d, float64(0)) != 0 {
		goto i
	}
	n = d
j:
	f = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
h:
	g = f
	goto g
i:
	n = base.F64_add(d, l)
	goto j
}
func Fn2628(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k int32
	var l, n, o float64
	var p, d, q, e, r, s, t, u, v, w, x int64
	f = m.G0
	b = f - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = l
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+96, b+64, 177440, 5638272)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+40))
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	r = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn2625(m, l0, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 2192
		return
	}
b:
	return
}
func Fn2629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k int32
	var l, n, o float64
	var p, d, q, e, r, s, t, u, v, w, x int64
	f = m.G0
	b = f - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = l
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn10157(m, b+96, b+64, 123896, 5638560)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+40))
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	r = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn2625(m, l0, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 2192
		return
	}
b:
	return
}
func Fn2635(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, e, n, o, p, q, c int32
	var r, s, f, g float64
	var h, t, u, v, i int64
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	r = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = r
	h = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	Fn10157(m, b+48, b+16, 710344, 5807616)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o != 72 {
		goto d
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+48))
	p = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(s))))
	g = base.F64_convert_i32_u(p)
e:
	c = base.F64_eq(g, float64(0))
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 2128
	return
a:
	return
f:
	if base.I32_wrap_i64(i) != 1 {
		c = 0
		goto c
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(f) == 0)
	goto c
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9872(m, b+32, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+32))
	i = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if i != 1 {
		goto f
	}
	g = f
	goto e
}
func Fn2745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, c, n, d, o int32
	var p, q, e, f, r, s, t, u, v, g int64
	var w, x float64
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
		goto c
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	k = Fn10129(m, b+48, 164720, 8)
	a = m.M
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = w
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto a
	}
	Fn10056(m, l1)
	a = m.M
a:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2144
	return
c:
	return
d:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	d = n + l1
	x = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = x
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9901(m, b+64, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn2804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
	p = *(*float64)(unsafe.Add(a, uint32(e)+1016))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1024)))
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
func Fn2847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
	p = *(*float64)(unsafe.Add(a, uint32(e)+984))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+992)))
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
func Fn2898(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n int32
	var o, p, q, r, e, s, t, u, v int64
	var d, f, g, c float64
	h = m.G0
	b = h - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+96)) < 131073 {
		goto d
	}
	Fn8678(m, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn9906(m, b+80, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 1 < uint64(e+-1) {
		goto e
	}
	d = float64(0)
	f = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_gt(f, d)|base.F64_lt(f, d) == 1 {
		goto b
	}
	c = d
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2144
	return
a:
	return
b:
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9907(m, b+64, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = float64(1)
	goto c
e:
	g = float64(0)
	if e == 0 {
		c = g
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	l = Fn10003(m, b+16)
	a = m.M
	if l == 0 {
		c = g
		goto c
	}
	goto b
	goto b
}
func Fn2910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var g, a, h, i, j, e, k, l int32
	var n float64
	var c, f, o, p, q, d, r, s, t, u int64
	g = m.G0
	a = g - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+160)) < 131073 {
		goto a
	}
	Fn8678(m, a+160)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	e = j + l1
	n = *(*float64)(unsafe.Add(b, uint32(e)+280))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = n
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+288)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	o = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	Fn9870(m, a+128, a+80, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	r = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	u = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2208
		return
	}
b:
	return
}
func Fn2960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, l, n int32
	var c, d, e, f, o, p, q, r, s, t, u, v, g int64
	h = m.G0
	b = h - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	d = 4681375814174900224
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	e = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	Fn2955(m, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn2956(m, b+80, b+16, b)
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
func Fn2978(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, e, c, n, f, o int32
	var p, q, r float64
	var g, h, i, s, d, t, u, v, w int64
	j = m.G0
	b = j - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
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
	p = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = q
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	r = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2192
		return
	}
b:
	return
}
func Fn3033(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var d, n, o, p, q, r, s, t, u int64
	var e, f float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn10157(m, b+80, b+48, 148536, 4256664)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	c = Fn10129(m, b+32, 97528, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if c != 0 {
		goto c
	}
	e = float64(1)
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	if c != 0 {
		goto e
	}
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	Fn10157(m, b+64, b+16, 148536, 4256736)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	l = Fn10129(m, b, 123920, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if l != 0 {
		goto f
	}
	f = float64(1)
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
e:
	m.G0 = b + 2144
	return
a:
	return
c:
	e = float64(0)
	goto d
f:
	f = float64(0)
	goto g
}
func Fn3156(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, k, l, c int32
	var n, o, p, q, r, s, d, t, u int64
	var e, f float64
	g = m.G0
	a = g - 2144
	m.G0 = a
	if 33030144 <= uint32(a+96) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+96)) < 131073 {
		goto b
	}
	Fn8678(m, a+96)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = o
	Fn10157(m, a+80, a+48, 101728, 4586928)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s
	Fn9881(m, a+64, a+32, a+16)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+72))
	if 1 < uint64(d+-1) {
		goto d
	}
	e = *(*float64)(unsafe.Add(b, uint32(a)+64))
	f = float64(0)
	c = base.F64_gt(e, f) | base.F64_lt(e, f) ^ 1
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = a + 2144
	return
a:
	return
d:
	if base.B2i32(d == 0) != 0 {
		c = 1
		goto c
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	l = Fn10003(m, a)
	b = m.M
	c = base.B2i32(l == 0)
	goto c
}
func Fn3208(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, k, l, c int32
	var n, o, p, q, r, s, d, t, u int64
	var e, f float64
	g = m.G0
	a = g - 2144
	m.G0 = a
	if 33030144 <= uint32(a+96) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+96)) < 131073 {
		goto b
	}
	Fn8678(m, a+96)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = o
	Fn10157(m, a+80, a+48, 104176, 4597440)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s
	Fn9881(m, a+64, a+32, a+16)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+72))
	if 1 < uint64(d+-1) {
		goto d
	}
	e = *(*float64)(unsafe.Add(b, uint32(a)+64))
	f = float64(0)
	c = base.F64_gt(e, f) | base.F64_lt(e, f) ^ 1
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = a + 2144
	return
a:
	return
d:
	if base.B2i32(d == 0) != 0 {
		c = 1
		goto c
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	l = Fn10003(m, a)
	b = m.M
	c = base.B2i32(l == 0)
	goto c
}
func Fn3246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var a9, c, ba, bb, bc, aa, bd, be, ab, j, A, ac, ad, ae, k, af int32
	var ag, ah, ai, B, l, n, aj, ak, C, al, am, o, an, p, D, ao int32
	var ap, aq, q, ar, as, at, au, E, r, s, av, aw, F, ax, ay, t int32
	var az, aA, u int32
	var bf, bg, f, G, d, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var H, I, J, K, aM, aN, L, N, v, O, aO, P, aP, g, Q, e int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, R, S, T, U, a1 int64
	var a2, V, W, w, X, a3, Y, a4, bh, bi int64
	var a, x, a5, a6, h, y, a7, a8, i, z, Z float64
	a9 = m.G0
	c = a9 - 2080
	m.G0 = c
	if 33030144 <= uint32(c+32) {
		goto d
	}
	ba = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ba-(c+32)) < 131073 {
		goto d
	}
	Fn8678(m, c+32)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto e
	}
d:
	bf = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(c))) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = bg
	Fn8819(m, c+16, c)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto e
	}
	a = *(*float64)(unsafe.Add(b, uint32(c)+16))
	if base.F64_gt(a, float64(0)) == 0 {
		goto c
	}
	if base.F64_le(a, float64(2.147483647e+09)) == 0 {
		goto c
	}
	if base.F64_ne(a, base.F64_trunc(a)) != 0 {
		goto c
	}
	aa = base.I32_trunc_sat_f64_s(a)
	bd = base.I32_rem_s(aa, int32(100))
	be = base.I32_rem_s(aa, int32(10))
	z = base.F64_convert_i32_s(be)
	Z = base.F64_convert_i32_s(bd)
r:
	if base.F64_ge(Z, float64(11)) == 0 {
		goto f
	}
	if base.F64_le(Z, float64(19)) == 0 {
		goto f
	}
	u = l4
g:
	bh = *(*int64)(unsafe.Add(b, uint32(u)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(u)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bi
	m.G0 = c + 2080
	return
e:
	return
c:
	x = float64(100)
	f = base.I64_reinterpret_f64(x)
	G = f << 1
	if G == 0 {
		goto h
	}
	if base.F64_ne(x, x) != 0 {
		goto h
	}
	d = base.I64_reinterpret_f64(a)
	ab = 2047
	j = base.I32_wrap_i64(int64(uint64(d)>>52)) & ab
	if j != ab {
		goto s
	}
h:
	a5 = base.F64_mul(a, x)
	h = base.F64_div(a5, a5)
a:
	y = float64(10)
	g = base.I64_reinterpret_f64(y)
	Q = g << 1
	if Q == 0 {
		goto i
	}
	if base.F64_ne(y, y) != 0 {
		goto i
	}
	e = base.I64_reinterpret_f64(a)
	an = 2047
	p = base.I32_wrap_i64(int64(uint64(e)>>52)) & an
	if p != an {
		goto t
	}
i:
	a7 = base.F64_mul(a, y)
	i = base.F64_div(a7, a7)
b:
	z = i
	Z = h
	goto r
s:
	aB = d << 1
	if uint64(G) < uint64(aB) {
		goto u
	}
	if aB == G {
		goto v
	}
	a6 = a
w:
	h = a6
	goto a
u:
	A = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if j != 0 {
		goto x
	}
	ac = 0
	aC = d << 12
	if aC < 0 {
		k = ac
		goto y
	}
	aD = aC
	ad = ac
z:
	ae = ad + -1
	aE = aD << 1
	if -1 < aE {
		aD = aE
		ad = ae
		goto z
	}
	k = ae
y:
	aF = d << (uint(base.I64_extend_i32_u(1-k)) % 64)
	if A != 0 {
		aH = aF
		af = k
		goto j
	}
	aI = aF
	ag = k
A:
	aJ = f << 12
	if 0 <= aJ {
		goto B
	}
	B = 0
C:
	H = f << (uint(base.I64_extend_i32_u(1-B)) % 64)
	I = aI
	l = ag
	n = B
D:
	if l <= n {
		L = I
		C = l
		goto k
	}
	J = I
	aj = l
E:
	K = J - H
	if K <= -1 {
		aM = J
		goto l
	}
	if K != 0 {
		aM = K
		goto l
	}
	h = base.F64_mul(a, float64(0))
	goto a
v:
	a6 = base.F64_mul(a, float64(0))
	goto w
j:
	H = f&4503599627370495 | 4503599627370496
	I = aH
	l = af
	n = A
	goto D
x:
	aG = d&4503599627370495 | 4503599627370496
	if A == 0 {
		aI = aG
		ag = j
		goto A
	}
	aH = aG
	af = j
	goto j
B:
	aK = aJ
	ah = 0
F:
	ai = ah + -1
	aL = aK << 1
	if -1 < aL {
		aK = aL
		ah = ai
		goto F
	}
	B = ai
	goto C
k:
	N = L - H
	if N <= -1 {
		v = L
		goto m
	}
	if N != 0 {
		v = N
		goto m
	}
	h = base.F64_mul(a, float64(0))
	goto a
G:
	L = aN
	C = n
	goto k
l:
	aN = aM << 1
	ak = aj + -1
	if n < ak {
		J = aN
		aj = ak
		goto E
	}
	goto G
m:
	if 4503599627370495 < uint64(v) {
		P = v
		o = C
		goto H
	}
	O = v
	al = C
I:
	am = al + -1
	aO = O << 1
	if uint64(O) < 2251799813685248 {
		O = aO
		al = am
		goto I
	}
	P = aO
	o = am
H:
	if o <= 0 {
		goto J
	}
	aP = P + -4503599627370496 | base.I64_extend_i32_u(o)<<52
K:
	h = base.F64_reinterpret_i64(aP | d&int64(-9223372036854775807-1))
	goto a
J:
	aP = int64(uint64(P) >> (uint(base.I64_extend_i32_u(1-o)) % 64))
	goto K
t:
	aQ = e << 1
	if uint64(Q) < uint64(aQ) {
		goto L
	}
	if aQ == Q {
		goto M
	}
	a8 = a
N:
	i = a8
	goto b
L:
	D = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	if p != 0 {
		goto O
	}
	ao = 0
	aR = e << 12
	if aR < 0 {
		q = ao
		goto P
	}
	aS = aR
	ap = ao
Q:
	aq = ap + -1
	aT = aS << 1
	if -1 < aT {
		aS = aT
		ap = aq
		goto Q
	}
	q = aq
P:
	aU = e << (uint(base.I64_extend_i32_u(1-q)) % 64)
	if D != 0 {
		aW = aU
		ar = q
		goto n
	}
	aX = aU
	as = q
R:
	aY = g << 12
	if 0 <= aY {
		goto S
	}
	E = 0
T:
	R = g << (uint(base.I64_extend_i32_u(1-E)) % 64)
	S = aX
	r = as
	s = E
U:
	if r <= s {
		V = S
		F = r
		goto o
	}
	T = S
	av = r
V:
	U = T - R
	if U <= -1 {
		a1 = T
		goto p
	}
	if U != 0 {
		a1 = U
		goto p
	}
	i = base.F64_mul(a, float64(0))
	goto b
M:
	a8 = base.F64_mul(a, float64(0))
	goto N
n:
	R = g&4503599627370495 | 4503599627370496
	S = aW
	r = ar
	s = D
	goto U
O:
	aV = e&4503599627370495 | 4503599627370496
	if D == 0 {
		aX = aV
		as = p
		goto R
	}
	aW = aV
	ar = p
	goto n
S:
	aZ = aY
	at = 0
W:
	au = at + -1
	a0 = aZ << 1
	if -1 < a0 {
		aZ = a0
		at = au
		goto W
	}
	E = au
	goto T
o:
	W = V - R
	if W <= -1 {
		w = V
		goto q
	}
	if W != 0 {
		w = W
		goto q
	}
	i = base.F64_mul(a, float64(0))
	goto b
X:
	V = a2
	F = s
	goto o
p:
	a2 = a1 << 1
	aw = av + -1
	if s < aw {
		T = a2
		av = aw
		goto V
	}
	goto X
q:
	if 4503599627370495 < uint64(w) {
		Y = w
		t = F
		goto Y
	}
	X = w
	ax = F
Z:
	ay = ax + -1
	a3 = X << 1
	if uint64(X) < 2251799813685248 {
		X = a3
		ax = ay
		goto Z
	}
	Y = a3
	t = ay
Y:
	if t <= 0 {
		goto aa
	}
	a4 = Y + -4503599627370496 | base.I64_extend_i32_u(t)<<52
ab:
	i = base.F64_reinterpret_i64(a4 | e&int64(-9223372036854775807-1))
	goto b
aa:
	a4 = int64(uint64(Y) >> (uint(base.I64_extend_i32_u(1-t)) % 64))
	goto ab
f:
	if base.F64_eq(z, float64(1)) != 0 {
		u = l2
		goto g
	}
	if base.F64_le(z, float64(4)) != 0 {
		goto ac
	}
	az = l4
ad:
	if base.F64_ge(z, float64(2)) != 0 {
		goto ae
	}
	aA = l4
af:
	u = aA
	goto g
ac:
	az = l3
	goto ad
ae:
	aA = az
	goto af
}
func Fn3277(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, g, c, h, d, r, e, f, s, i, j, k, t int32
	var l, u float64
	var n, v, w, x, y, z int64
	o = m.G0
	b = o - 2096
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = *(*float64)(unsafe.Add(a, uint32(h)+8))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = l
	if n == 7 {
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
	i = c + s
	j = f & 65535
	k = j << 3
	v = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	u = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = u
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2096
	return
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(l)
	goto f
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn9162(m, b+16, b, 125304, 4323912)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3341(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, e, f, g int32
	var h, i, j, k, t, u, v, w int64
	var c, l, d, n float64
	o = m.G0
	b = o - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+80)) < 131073 {
		goto b
	}
	Fn8678(m, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(i) != 4 {
		goto c
	}
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	k = 4636174341401214976
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn9070(m, l0, 8, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	m.G0 = b + 2128
	return
a:
	return
c:
	if i == 1 {
		e = l1
		goto e
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn9067(m, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = b + 48
e:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	g = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(g ^ 92)
	goto d
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		f = 0
		goto h
	}
	l = float64(4.294967296e+09)
	d = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), l)), c)
	if base.F64_lt(d, float64(0)) != 0 {
		goto i
	}
	n = d
j:
	f = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
h:
	g = f
	goto g
i:
	n = base.F64_add(d, l)
	goto j
}
func Fn3395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var a9, c, ba, bb, bc, aa, bd, be, ab, j, A, ac, ad, ae, k, af int32
	var ag, ah, ai, B, l, n, aj, ak, C, al, am, o, an, p, D, ao int32
	var ap, aq, q, ar, as, at, au, E, r, s, av, aw, F, ax, ay, t int32
	var az, aA, u int32
	var bf, bg, f, G, d, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var H, I, J, K, aM, aN, L, N, v, O, aO, P, aP, g, Q, e int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, R, S, T, U, a1 int64
	var a2, V, W, w, X, a3, Y, a4, bh, bi int64
	var a, x, a5, a6, h, y, a7, a8, i, z, Z float64
	a9 = m.G0
	c = a9 - 2080
	m.G0 = c
	if 33030144 <= uint32(c+32) {
		goto d
	}
	ba = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ba-(c+32)) < 131073 {
		goto d
	}
	Fn8678(m, c+32)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto e
	}
d:
	bf = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(c))) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = bg
	Fn8819(m, c+16, c)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto e
	}
	a = *(*float64)(unsafe.Add(b, uint32(c)+16))
	if base.F64_gt(a, float64(0)) == 0 {
		goto c
	}
	if base.F64_le(a, float64(2.147483647e+09)) == 0 {
		goto c
	}
	if base.F64_ne(a, base.F64_trunc(a)) != 0 {
		goto c
	}
	aa = base.I32_trunc_sat_f64_s(a)
	bd = base.I32_rem_s(aa, int32(100))
	be = base.I32_rem_s(aa, int32(10))
	z = base.F64_convert_i32_s(be)
	Z = base.F64_convert_i32_s(bd)
r:
	if base.F64_ge(Z, float64(11)) == 0 {
		goto f
	}
	if base.F64_le(Z, float64(19)) == 0 {
		goto f
	}
	u = l4
g:
	bh = *(*int64)(unsafe.Add(b, uint32(u)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(u)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bi
	m.G0 = c + 2080
	return
e:
	return
c:
	x = float64(100)
	f = base.I64_reinterpret_f64(x)
	G = f << 1
	if G == 0 {
		goto h
	}
	if base.F64_ne(x, x) != 0 {
		goto h
	}
	d = base.I64_reinterpret_f64(a)
	ab = 2047
	j = base.I32_wrap_i64(int64(uint64(d)>>52)) & ab
	if j != ab {
		goto s
	}
h:
	a5 = base.F64_mul(a, x)
	h = base.F64_div(a5, a5)
a:
	y = float64(10)
	g = base.I64_reinterpret_f64(y)
	Q = g << 1
	if Q == 0 {
		goto i
	}
	if base.F64_ne(y, y) != 0 {
		goto i
	}
	e = base.I64_reinterpret_f64(a)
	an = 2047
	p = base.I32_wrap_i64(int64(uint64(e)>>52)) & an
	if p != an {
		goto t
	}
i:
	a7 = base.F64_mul(a, y)
	i = base.F64_div(a7, a7)
b:
	z = i
	Z = h
	goto r
s:
	aB = d << 1
	if uint64(G) < uint64(aB) {
		goto u
	}
	if aB == G {
		goto v
	}
	a6 = a
w:
	h = a6
	goto a
u:
	A = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if j != 0 {
		goto x
	}
	ac = 0
	aC = d << 12
	if aC < 0 {
		k = ac
		goto y
	}
	aD = aC
	ad = ac
z:
	ae = ad + -1
	aE = aD << 1
	if -1 < aE {
		aD = aE
		ad = ae
		goto z
	}
	k = ae
y:
	aF = d << (uint(base.I64_extend_i32_u(1-k)) % 64)
	if A != 0 {
		aH = aF
		af = k
		goto j
	}
	aI = aF
	ag = k
A:
	aJ = f << 12
	if 0 <= aJ {
		goto B
	}
	B = 0
C:
	H = f << (uint(base.I64_extend_i32_u(1-B)) % 64)
	I = aI
	l = ag
	n = B
D:
	if l <= n {
		L = I
		C = l
		goto k
	}
	J = I
	aj = l
E:
	K = J - H
	if K <= -1 {
		aM = J
		goto l
	}
	if K != 0 {
		aM = K
		goto l
	}
	h = base.F64_mul(a, float64(0))
	goto a
v:
	a6 = base.F64_mul(a, float64(0))
	goto w
j:
	H = f&4503599627370495 | 4503599627370496
	I = aH
	l = af
	n = A
	goto D
x:
	aG = d&4503599627370495 | 4503599627370496
	if A == 0 {
		aI = aG
		ag = j
		goto A
	}
	aH = aG
	af = j
	goto j
B:
	aK = aJ
	ah = 0
F:
	ai = ah + -1
	aL = aK << 1
	if -1 < aL {
		aK = aL
		ah = ai
		goto F
	}
	B = ai
	goto C
k:
	N = L - H
	if N <= -1 {
		v = L
		goto m
	}
	if N != 0 {
		v = N
		goto m
	}
	h = base.F64_mul(a, float64(0))
	goto a
G:
	L = aN
	C = n
	goto k
l:
	aN = aM << 1
	ak = aj + -1
	if n < ak {
		J = aN
		aj = ak
		goto E
	}
	goto G
m:
	if 4503599627370495 < uint64(v) {
		P = v
		o = C
		goto H
	}
	O = v
	al = C
I:
	am = al + -1
	aO = O << 1
	if uint64(O) < 2251799813685248 {
		O = aO
		al = am
		goto I
	}
	P = aO
	o = am
H:
	if o <= 0 {
		goto J
	}
	aP = P + -4503599627370496 | base.I64_extend_i32_u(o)<<52
K:
	h = base.F64_reinterpret_i64(aP | d&int64(-9223372036854775807-1))
	goto a
J:
	aP = int64(uint64(P) >> (uint(base.I64_extend_i32_u(1-o)) % 64))
	goto K
t:
	aQ = e << 1
	if uint64(Q) < uint64(aQ) {
		goto L
	}
	if aQ == Q {
		goto M
	}
	a8 = a
N:
	i = a8
	goto b
L:
	D = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	if p != 0 {
		goto O
	}
	ao = 0
	aR = e << 12
	if aR < 0 {
		q = ao
		goto P
	}
	aS = aR
	ap = ao
Q:
	aq = ap + -1
	aT = aS << 1
	if -1 < aT {
		aS = aT
		ap = aq
		goto Q
	}
	q = aq
P:
	aU = e << (uint(base.I64_extend_i32_u(1-q)) % 64)
	if D != 0 {
		aW = aU
		ar = q
		goto n
	}
	aX = aU
	as = q
R:
	aY = g << 12
	if 0 <= aY {
		goto S
	}
	E = 0
T:
	R = g << (uint(base.I64_extend_i32_u(1-E)) % 64)
	S = aX
	r = as
	s = E
U:
	if r <= s {
		V = S
		F = r
		goto o
	}
	T = S
	av = r
V:
	U = T - R
	if U <= -1 {
		a1 = T
		goto p
	}
	if U != 0 {
		a1 = U
		goto p
	}
	i = base.F64_mul(a, float64(0))
	goto b
M:
	a8 = base.F64_mul(a, float64(0))
	goto N
n:
	R = g&4503599627370495 | 4503599627370496
	S = aW
	r = ar
	s = D
	goto U
O:
	aV = e&4503599627370495 | 4503599627370496
	if D == 0 {
		aX = aV
		as = p
		goto R
	}
	aW = aV
	ar = p
	goto n
S:
	aZ = aY
	at = 0
W:
	au = at + -1
	a0 = aZ << 1
	if -1 < a0 {
		aZ = a0
		at = au
		goto W
	}
	E = au
	goto T
o:
	W = V - R
	if W <= -1 {
		w = V
		goto q
	}
	if W != 0 {
		w = W
		goto q
	}
	i = base.F64_mul(a, float64(0))
	goto b
X:
	V = a2
	F = s
	goto o
p:
	a2 = a1 << 1
	aw = av + -1
	if s < aw {
		T = a2
		av = aw
		goto V
	}
	goto X
q:
	if 4503599627370495 < uint64(w) {
		Y = w
		t = F
		goto Y
	}
	X = w
	ax = F
Z:
	ay = ax + -1
	a3 = X << 1
	if uint64(X) < 2251799813685248 {
		X = a3
		ax = ay
		goto Z
	}
	Y = a3
	t = ay
Y:
	if t <= 0 {
		goto aa
	}
	a4 = Y + -4503599627370496 | base.I64_extend_i32_u(t)<<52
ab:
	i = base.F64_reinterpret_i64(a4 | e&int64(-9223372036854775807-1))
	goto b
aa:
	a4 = int64(uint64(Y) >> (uint(base.I64_extend_i32_u(1-t)) % 64))
	goto ab
f:
	if base.F64_eq(z, float64(1)) != 0 {
		u = l2
		goto g
	}
	if base.F64_le(z, float64(4)) != 0 {
		goto ac
	}
	az = l4
ad:
	if base.F64_ge(z, float64(2)) != 0 {
		goto ae
	}
	aA = l4
af:
	u = aA
	goto g
ac:
	az = l3
	goto ad
ae:
	aA = az
	goto af
}
func Fn3477(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, i, j int32
	var k, l, n, o, p, q, r, c, d, e int64
	f = m.G0
	a = f - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[1]))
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
	k = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	Fn10157(m, a+112, a+16, 482192, 4416216)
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
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 4692522250740432896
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
func Fn3493(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, f, p, c, q, g, r, h, s, t, d, u, v int32
	var i, j, k, l, w, e, x, y, z int64
	var A, B, C, D float64
	_ = v
	n = m.G0
	b = n - 160
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if o != 0 {
		t = m.G0
		d = t - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33554495
		*(*int32)(unsafe.Add(a, uint32(d))) = 33554836
		u = *(*int32)(unsafe.Add(a, _consts[7]))
		v = Fn9991(m, u, 33554854, d)
		a = m.M
		Fn9333(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = *(*int32)(unsafe.Add(a, _consts[0]))
		p = *(*int32)(unsafe.Add(a, uint32(l1)+124))
		c = f + p
		i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
		A = *(*float64)(unsafe.Add(a, uint32(c)+8))
		*(*float64)(unsafe.Add(a, uint32(b)+112)) = A
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		g = f + q
		j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
		B = *(*float64)(unsafe.Add(a, uint32(g)+8))
		*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
		r = *(*int32)(unsafe.Add(a, uint32(g)))
		h = f + r
		C = *(*float64)(unsafe.Add(a, uint32(h)+3416))
		*(*float64)(unsafe.Add(a, uint32(b)+144)) = C
		k = int64(*(*uint8)(unsafe.Add(a, uint32(h)+3424)))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
		D = *(*float64)(unsafe.Add(a, uint32(c)+24))
		l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+96)) = D
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
		w = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
		e = 0
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
		x = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		y = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
		z = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b))) = z
		Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
		a = m.M
		s = m.ExcPending
		if s != 0 {
			return
		}
		m.G0 = b + 160
		return
	}
}
func Fn3501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e, a, f, g, h, i, j, k int32
	var c, d, l, n, o, p, q, r, s, t, u int64
	e = m.G0
	a = e - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(f-(a+176)) < 131073 {
		goto a
	}
	Fn8678(m, a+176)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(b, _consts[14]))
	i = Fn10113(m, h+7481, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = base.F64_convert_i32_u(i)
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	l = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	Fn5816(m, a+160, a+96, l1, a+80, a+64, a+48, a+32)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	Fn6915(m, l0, l1, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 2224
		return
	}
b:
	return
}
func Fn3660(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, i, g, t, j, u, k, l, h, d, v, w, x int32
	var y, c, n, z, e, A int32
	var B, o, C, D, E, p, f, F, G, H int64
	var I, J float64
	q = m.G0
	b = q - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	g = i + l1
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	j = i + t
	B = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	I = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = I
	u = 2
	k = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[21]))))
	h = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	if uint32(v) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22]))) = d + l
	w = *(*int32)(unsafe.Add(a, _consts[24]))
	x = 72
	*(*uint8)(unsafe.Add(a, uint32(w+int32(uint32(d)>>4)))) = uint8(x)
	c = d
d:
	n = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	e = z + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	J = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = J
	o = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn10109(m, c, 0, b+64)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn10109(m, c, 1, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(c)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = b + 2192
		return
	}
b:
	return
c:
	y = Fn10019(m, l, 72)
	a = m.M
	c = y
	goto d
}
func Fn3681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
	p = *(*float64)(unsafe.Add(a, uint32(e)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+192)))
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
func Fn3711(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l, c, d, n, o, e int32
	var p, q, r, s, t, u, v, w, x int64
	var f, y float64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	Fn10157(m, b+80, b+48, 244576, 5138808)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn10157(m, b+64, b+32, 128040, 5138880)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	f = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = base.I64_extend_i32_u(d) & 255
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if t != 1 {
		goto c
	}
	if d&255 != 1 {
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+64))
	e = base.F64_gt(y, f)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	m.G0 = b + 2160
	return
a:
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	n = Fn10149(m, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = base.B2i32(n == 1)
	goto d
}
func Fn3722(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l int32
	var c, e, n, o, p, q, d int64
	var r, f float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e == c {
		goto d
	}
	if e != 7 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(r) != 0 {
		goto c
	}
d:
	Fn10017(m, 42, 96968)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	Fn10157(m, b+80, b+16, 97528, 2955264)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	l = Fn10129(m, b, 98352, 14)
	a = m.M
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4687011635900973056
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4687006138342834176
	if l != 0 {
		goto e
	}
	f = float64(226168)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = f
	Fn10143(m, l0, 3, b+32)
	a = m.M
	m.G0 = b + 2144
	return
e:
	f = float64(226152)
	goto f
}
func Fn3736(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, d, n, o, p, q, r, s int32
	var e, f, c, g, h float64
	var i, t, u, v, w, x int64
	j = m.G0
	b = j - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+64)) < 131073 {
		goto c
	}
	Fn8678(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	e = float64(1)
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 6 {
		goto d
	}
	f = float64(0)
e:
	if d&-129 == 67 {
		goto f
	}
	c = f
g:
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	g = float64(0)
	if base.F64_gt(c, g)|base.F64_lt(c, g) != 0 {
		goto b
	}
	if d != 33 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, _consts[26]))
	if n != 0 {
		h = float64(87864)
		goto i
	}
	o = Fn9372(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = base.F64_convert_i32_u(o)
i:
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = h
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn9164(m, l0, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 2112
	return
a:
	return
d:
	f = e
	goto e
f:
	c = e
	goto g
h:
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	r = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn9034(m, l0, b+32, 9, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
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
	Fn9886(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn3929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t, u, v int64
	c = m.G0
	b = c - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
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
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	Fn10157(m, b+112, b+64, 214592, 4247880)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	Fn10157(m, b+96, b+48, 139232, 4247952)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	h = Fn10129(m, b+32, 139328, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_s(h)
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2176
	return
a:
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto d
}
func Fn4064(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n int32
	var g, o, p, q, r, s, t, u, v, c, d int64
	var e, f float64
	h = m.G0
	b = h - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	Fn10157(m, b+96, b+48, 183536, 4781112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn10157(m, b+80, b+32, 111736, 4781184)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9900(m, b+64, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if c == 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+64))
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
	m.G0 = b + 2160
	return
a:
	return
}
func Fn4083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, d, c, k, e, l, n int32
	var o, p float64
	var q, f, r, s, t, u, v, w, x, y, z, g int64
	h = m.G0
	b = h - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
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
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = o
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	Fn9878(m, b+96, b+64, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn9873(m, b+80, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2192
		return
	}
b:
	return
}
func Fn4139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
	p = *(*float64)(unsafe.Add(a, uint32(e)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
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
func Fn4214(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, f, p, c, q, g, r, h, s, t, d, u, v int32
	var i, j, k, l, w, e, x, y, z int64
	var A, B, C, D float64
	_ = v
	n = m.G0
	b = n - 160
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if o != 0 {
		t = m.G0
		d = t - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33554495
		*(*int32)(unsafe.Add(a, uint32(d))) = 33554836
		u = *(*int32)(unsafe.Add(a, _consts[7]))
		v = Fn9991(m, u, 33554854, d)
		a = m.M
		Fn9333(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = *(*int32)(unsafe.Add(a, _consts[0]))
		p = *(*int32)(unsafe.Add(a, uint32(l1)+124))
		c = f + p
		i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
		A = *(*float64)(unsafe.Add(a, uint32(c)+8))
		*(*float64)(unsafe.Add(a, uint32(b)+112)) = A
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		g = f + q
		j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
		B = *(*float64)(unsafe.Add(a, uint32(g)+8))
		*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
		r = *(*int32)(unsafe.Add(a, uint32(g)))
		h = f + r
		C = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
		*(*float64)(unsafe.Add(a, uint32(b)+144)) = C
		k = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[30]))))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
		D = *(*float64)(unsafe.Add(a, uint32(c)+24))
		l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+96)) = D
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
		w = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
		e = 0
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
		x = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		y = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
		z = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b))) = z
		Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
		a = m.M
		s = m.ExcPending
		if s != 0 {
			return
		}
		m.G0 = b + 160
		return
	}
}
func Fn4330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
	p = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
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
func Fn4337(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l int32
	var d, c, e, f, g, n, o, p, q int64
	h = m.G0
	a = h - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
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
	d = 4692555236089266176
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	e = 4686004483249930240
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
	g = 4692555648406126592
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
func Fn4397(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var ba, b, bb, bc, bd, aa, be, bf, ab, j, y, ac, ad, ae, k, af int32
	var ag, ah, ai, z, l, n, aj, ak, A, al, am, o, an, p, B, ao int32
	var ap, aq, q, ar, as, at, au, C, r, s, av, aw, D, ax, ay, t int32
	var bg, bh, f, E, d, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var F, G, H, I, aK, aL, J, K, u, L, aM, N, aN, g, O, e int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, P, Q, R, S, aZ int64
	var a0, T, U, v, V, a1, W, a2 int64
	var a, w, a3, a4, h, x, a5, a6, i, X, Y, Z, a7, a8, a9 float64
	ba = m.G0
	b = ba - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto d
	}
	bb = *(*int32)(unsafe.Add(c, _consts[1]))
	if uint32(bb-(b+32)) < 131073 {
		goto d
	}
	Fn8678(m, b+32)
	c = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto e
	}
d:
	bg = *(*int64)(unsafe.Add(c, uint32(l1)))
	*(*int64)(unsafe.Add(c, uint32(b))) = bg
	bh = *(*int64)(unsafe.Add(c, uint32(l1)+8))
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = bh
	Fn8819(m, b+16, b)
	c = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto e
	}
	a = *(*float64)(unsafe.Add(c, uint32(b)+16))
	if base.F64_gt(a, float64(0)) == 0 {
		goto c
	}
	if base.F64_le(a, float64(2.147483647e+09)) == 0 {
		goto c
	}
	if base.F64_ne(a, base.F64_trunc(a)) != 0 {
		goto c
	}
	aa = base.I32_trunc_sat_f64_s(a)
	be = base.I32_rem_s(aa, int32(100))
	bf = base.I32_rem_s(aa, int32(10))
	X = base.F64_convert_i32_s(bf)
	Y = base.F64_convert_i32_s(be)
p:
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = 195
	if base.F64_eq(X, float64(1)) != 0 {
		goto q
	}
	Z = float64(764192)
r:
	if base.F64_le(Y, float64(19)) != 0 {
		goto s
	}
	a7 = Z
t:
	if base.F64_ge(Y, float64(11)) != 0 {
		goto u
	}
	a8 = Z
v:
	if base.F64_ne(X, float64(0)) != 0 {
		goto w
	}
	a9 = float64(764200)
x:
	*(*float64)(unsafe.Add(c, uint32(l0))) = a9
	m.G0 = b + 2080
	return
e:
	return
c:
	w = float64(100)
	f = base.I64_reinterpret_f64(w)
	E = f << 1
	if E == 0 {
		goto f
	}
	if base.F64_ne(w, w) != 0 {
		goto f
	}
	d = base.I64_reinterpret_f64(a)
	ab = 2047
	j = base.I32_wrap_i64(int64(uint64(d)>>52)) & ab
	if j != ab {
		goto y
	}
f:
	a3 = base.F64_mul(a, w)
	h = base.F64_div(a3, a3)
a:
	x = float64(10)
	g = base.I64_reinterpret_f64(x)
	O = g << 1
	if O == 0 {
		goto g
	}
	if base.F64_ne(x, x) != 0 {
		goto g
	}
	e = base.I64_reinterpret_f64(a)
	an = 2047
	p = base.I32_wrap_i64(int64(uint64(e)>>52)) & an
	if p != an {
		goto z
	}
g:
	a5 = base.F64_mul(a, x)
	i = base.F64_div(a5, a5)
b:
	X = i
	Y = h
	goto p
y:
	az = d << 1
	if uint64(E) < uint64(az) {
		goto A
	}
	if az == E {
		goto B
	}
	a4 = a
C:
	h = a4
	goto a
A:
	y = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if j != 0 {
		goto D
	}
	ac = 0
	aA = d << 12
	if aA < 0 {
		k = ac
		goto E
	}
	aB = aA
	ad = ac
F:
	ae = ad + -1
	aC = aB << 1
	if -1 < aC {
		aB = aC
		ad = ae
		goto F
	}
	k = ae
E:
	aD = d << (uint(base.I64_extend_i32_u(1-k)) % 64)
	if y != 0 {
		aF = aD
		af = k
		goto h
	}
	aG = aD
	ag = k
G:
	aH = f << 12
	if 0 <= aH {
		goto H
	}
	z = 0
I:
	F = f << (uint(base.I64_extend_i32_u(1-z)) % 64)
	G = aG
	l = ag
	n = z
J:
	if l <= n {
		J = G
		A = l
		goto i
	}
	H = G
	aj = l
K:
	I = H - F
	if I <= -1 {
		aK = H
		goto j
	}
	if I != 0 {
		aK = I
		goto j
	}
	h = base.F64_mul(a, float64(0))
	goto a
B:
	a4 = base.F64_mul(a, float64(0))
	goto C
h:
	F = f&4503599627370495 | 4503599627370496
	G = aF
	l = af
	n = y
	goto J
D:
	aE = d&4503599627370495 | 4503599627370496
	if y == 0 {
		aG = aE
		ag = j
		goto G
	}
	aF = aE
	af = j
	goto h
H:
	aI = aH
	ah = 0
L:
	ai = ah + -1
	aJ = aI << 1
	if -1 < aJ {
		aI = aJ
		ah = ai
		goto L
	}
	z = ai
	goto I
i:
	K = J - F
	if K <= -1 {
		u = J
		goto k
	}
	if K != 0 {
		u = K
		goto k
	}
	h = base.F64_mul(a, float64(0))
	goto a
M:
	J = aL
	A = n
	goto i
j:
	aL = aK << 1
	ak = aj + -1
	if n < ak {
		H = aL
		aj = ak
		goto K
	}
	goto M
k:
	if 4503599627370495 < uint64(u) {
		N = u
		o = A
		goto N
	}
	L = u
	al = A
O:
	am = al + -1
	aM = L << 1
	if uint64(L) < 2251799813685248 {
		L = aM
		al = am
		goto O
	}
	N = aM
	o = am
N:
	if o <= 0 {
		goto P
	}
	aN = N + -4503599627370496 | base.I64_extend_i32_u(o)<<52
Q:
	h = base.F64_reinterpret_i64(aN | d&int64(-9223372036854775807-1))
	goto a
P:
	aN = int64(uint64(N) >> (uint(base.I64_extend_i32_u(1-o)) % 64))
	goto Q
z:
	aO = e << 1
	if uint64(O) < uint64(aO) {
		goto R
	}
	if aO == O {
		goto S
	}
	a6 = a
T:
	i = a6
	goto b
R:
	B = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	if p != 0 {
		goto U
	}
	ao = 0
	aP = e << 12
	if aP < 0 {
		q = ao
		goto V
	}
	aQ = aP
	ap = ao
W:
	aq = ap + -1
	aR = aQ << 1
	if -1 < aR {
		aQ = aR
		ap = aq
		goto W
	}
	q = aq
V:
	aS = e << (uint(base.I64_extend_i32_u(1-q)) % 64)
	if B != 0 {
		aU = aS
		ar = q
		goto l
	}
	aV = aS
	as = q
X:
	aW = g << 12
	if 0 <= aW {
		goto Y
	}
	C = 0
Z:
	P = g << (uint(base.I64_extend_i32_u(1-C)) % 64)
	Q = aV
	r = as
	s = C
aa:
	if r <= s {
		T = Q
		D = r
		goto m
	}
	R = Q
	av = r
ab:
	S = R - P
	if S <= -1 {
		aZ = R
		goto n
	}
	if S != 0 {
		aZ = S
		goto n
	}
	i = base.F64_mul(a, float64(0))
	goto b
S:
	a6 = base.F64_mul(a, float64(0))
	goto T
l:
	P = g&4503599627370495 | 4503599627370496
	Q = aU
	r = ar
	s = B
	goto aa
U:
	aT = e&4503599627370495 | 4503599627370496
	if B == 0 {
		aV = aT
		as = p
		goto X
	}
	aU = aT
	ar = p
	goto l
Y:
	aX = aW
	at = 0
ac:
	au = at + -1
	aY = aX << 1
	if -1 < aY {
		aX = aY
		at = au
		goto ac
	}
	C = au
	goto Z
m:
	U = T - P
	if U <= -1 {
		v = T
		goto o
	}
	if U != 0 {
		v = U
		goto o
	}
	i = base.F64_mul(a, float64(0))
	goto b
ad:
	T = a0
	D = s
	goto m
n:
	a0 = aZ << 1
	aw = av + -1
	if s < aw {
		R = a0
		av = aw
		goto ab
	}
	goto ad
o:
	if 4503599627370495 < uint64(v) {
		W = v
		t = D
		goto ae
	}
	V = v
	ax = D
af:
	ay = ax + -1
	a1 = V << 1
	if uint64(V) < 2251799813685248 {
		V = a1
		ax = ay
		goto af
	}
	W = a1
	t = ay
ae:
	if t <= 0 {
		goto ag
	}
	a2 = W + -4503599627370496 | base.I64_extend_i32_u(t)<<52
ah:
	i = base.F64_reinterpret_i64(a2 | e&int64(-9223372036854775807-1))
	goto b
ag:
	a2 = int64(uint64(W) >> (uint(base.I64_extend_i32_u(1-t)) % 64))
	goto ah
q:
	Z = float64(764184)
	goto r
s:
	a7 = float64(764200)
	goto t
u:
	a8 = a7
	goto v
w:
	a9 = a8
	goto x
}
func Fn4431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t, u, v, w, x int64
	c = m.G0
	a = c - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(d-(a+144)) < 131073 {
		goto b
	}
	Fn8678(m, a+144)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	j = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = k
	Fn4428(m, a+128, l1, a+80)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = n
	Fn10157(m, a+112, a+64, 427456, 3674616)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = r
	Fn9881(m, a+96, a+48, a+32)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if i == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	v = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = v
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2192
	return
a:
	return
c:
	w = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(l0))) = x
	goto d
}
func Fn4604(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, e, d, n, f, o, p int32
	var q, r float64
	var g, s, c, h, t, u, v, w, x, i int64
	j = m.G0
	b = j - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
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
	q = *(*float64)(unsafe.Add(a, uint32(f)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	Fn10157(m, b+128, b+64, 484608, 4426944)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn9876(m, b+80, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l0))) = i
		m.G0 = b + 2208
		return
	}
b:
	return
}
func Fn4615(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, k, l, n int32
	var o, p, q, r, c, s, d, e, t, u, f int64
	g = m.G0
	a = g - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+128)) < 131073 {
		goto b
	}
	Fn8678(m, a+128)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	o = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p
	Fn10157(m, a+112, a+48, 721928, 5573688)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = r
	Fn10157(m, a+96, a+32, 723760, 5573760)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	s = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	if base.I32_wrap_i64(c) != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
	b = m.M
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
	d = 4694466668334678016
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	t = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	Fn9166(m, a+80, a+16, 444352, a, 5573832, 1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	m.G0 = a + 2176
	return
}
func Fn4655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, o, d, p, c, q int32
	var r, e, s, t, f, u, v, w, x, y, g int64
	var z, h, i float64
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
		goto c
	}
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	d = o + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	z = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = z
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(e+-1) {
		goto d
	}
	h = *(*float64)(unsafe.Add(a, uint32(l3)))
	i = float64(0)
	c = base.F64_gt(h, i) | base.F64_lt(h, i)
b:
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_s(c)
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn9873(m, b+64, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2160
		return
	}
c:
	return
d:
	if e == 0 {
		c = n
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	p = Fn10003(m, b+48)
	a = m.M
	c = p
	goto b
}
func Fn4697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, d, n, f, o int32
	var p, q float64
	var c, g, h, i, r, s, t, u int64
	j = m.G0
	b = j - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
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
	p = *(*float64)(unsafe.Add(a, uint32(f)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = p
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = q
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	g = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	r = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2192
		return
	}
b:
	return
}
func Fn4744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k, l int32
	var n float64
	var c, e, o, p, q, r, s, t, u, v, w int64
	f = m.G0
	b = f - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	Fn9881(m, b+112, b+64, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	Fn10157(m, b+96, b+32, 6328, 4475760)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2192
	return
a:
	return
c:
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto d
}
func Fn4745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, d, l int32
	var n float64
	var c, e, f, g, o, p, q, r, s, t, u int64
	h = m.G0
	b = h - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	d = k + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	f = 4692888319393005568
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn9933(m, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
		u = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = u
		m.G0 = b + 2192
		return
	}
b:
	return
}
func Fn4759(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, f, p, c, q, g, r, h, s, t, d, u, v int32
	var i, j, k, l, w, e, x, y, z int64
	var A, B, C, D float64
	_ = v
	n = m.G0
	b = n - 160
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if o != 0 {
		t = m.G0
		d = t - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33554495
		*(*int32)(unsafe.Add(a, uint32(d))) = 33554836
		u = *(*int32)(unsafe.Add(a, _consts[7]))
		v = Fn9991(m, u, 33554854, d)
		a = m.M
		Fn9333(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = *(*int32)(unsafe.Add(a, _consts[0]))
		p = *(*int32)(unsafe.Add(a, uint32(l1)+124))
		c = f + p
		i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
		A = *(*float64)(unsafe.Add(a, uint32(c)+8))
		*(*float64)(unsafe.Add(a, uint32(b)+112)) = A
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		g = f + q
		j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
		B = *(*float64)(unsafe.Add(a, uint32(g)+8))
		*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
		r = *(*int32)(unsafe.Add(a, uint32(g)))
		h = f + r
		C = *(*float64)(unsafe.Add(a, uint32(h)+3320))
		*(*float64)(unsafe.Add(a, uint32(b)+144)) = C
		k = int64(*(*uint8)(unsafe.Add(a, uint32(h)+3328)))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
		D = *(*float64)(unsafe.Add(a, uint32(c)+24))
		l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+96)) = D
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
		w = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
		e = 0
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
		x = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		y = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
		z = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b))) = z
		Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
		a = m.M
		s = m.ExcPending
		if s != 0 {
			return
		}
		m.G0 = b + 160
		return
	}
}
func Fn4829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, g, q, d, r, s, t int32
	var c, f, h, i, e, j, k int64
	_ = s
	l = m.G0
	b = l - 112
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= o {
		goto c
	}
	f = -2251799813685248
d:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
a:
	h = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	j = 4683885724343205888
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	m.G0 = b + 112
	return
b:
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(d))) = 33554836
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = Fn9991(m, r, 33554854, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	c = *(*int64)(unsafe.Add(a, uint32(l1+p)+168))
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
		goto a
	}
	if c&4398046511104 == 0 {
		f = c
		goto d
	}
	g = b + 80
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	goto a
e:
	return
}
func Fn4889(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, l, n int32
	var c, d, o, p, e, f, g, h, q, r int64
	i = m.G0
	a = i - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+144)) < 131073 {
		goto a
	}
	Fn8678(m, a+144)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	c = 1
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	d = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = o
	Fn9904(m, a+128, a+64, a+48)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = 1
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	f = 4658850669212467200
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	h = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	q = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = r
	Fn9948(m, l0, a+32, a+16, a)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 2192
		return
	}
b:
	return
}
func Fn4917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
	p = *(*float64)(unsafe.Add(a, uint32(e)+856))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+864)))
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
func Fn5012(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, k, c int32
	var d, l, n, o, p, q, r, e, s, t, u, v int64
	var w float64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	Fn10157(m, l0, b+48, 593888, 5264232)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn9900(m, b+80, b+32, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if e == 0 {
		c = l1
		goto c
	}
	if e != 7 {
		goto d
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.I32_trunc_sat_f64_u(w) == 0 {
		c = l1
		goto c
	}
d:
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	Fn10157(m, b+64, b, 183536, 5264304)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = b + 64
c:
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2144
	return
a:
	return
}
func Fn5029(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, f, c, d, p, g, e, q, r, s, t int32
	var u, h float64
	var i, j, v, w, x, k int64
	l = m.G0
	b = l - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = f + c
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = u
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	g = f + p
	h = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = h
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(e)
	if e == 0 {
		goto e
	}
	if e != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		goto c
	}
e:
	Fn10017(m, 42, 97192)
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
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	s = Fn10113(m, r+2566, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(s)
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn9892(m, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2128
	return
}
func Fn5042(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, j, e, k, l, n int32
	var o float64
	var c, f, p, d, q, r, s, t, u, v int64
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
	e = j + l1
	o = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = o
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	p = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = p
	Fn9881(m, a+144, a+80, a+64)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	q = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
	Fn9870(m, a+128, a+48, a+32, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = v
	Fn10157(m, l0, a, 483120, 4343424)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 2224
		return
	}
a:
	return
}
func Fn5106(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, f, p, c, q, g, r, h, s, t, d, u, v int32
	var i, j, k, l, w, e, x, y, z int64
	var A, B, C, D float64
	_ = v
	n = m.G0
	b = n - 160
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if o != 0 {
		t = m.G0
		d = t - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33554495
		*(*int32)(unsafe.Add(a, uint32(d))) = 33554836
		u = *(*int32)(unsafe.Add(a, _consts[7]))
		v = Fn9991(m, u, 33554854, d)
		a = m.M
		Fn9333(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = *(*int32)(unsafe.Add(a, _consts[0]))
		p = *(*int32)(unsafe.Add(a, uint32(l1)+124))
		c = f + p
		i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
		A = *(*float64)(unsafe.Add(a, uint32(c)+8))
		*(*float64)(unsafe.Add(a, uint32(b)+112)) = A
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		g = f + q
		j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
		B = *(*float64)(unsafe.Add(a, uint32(g)+8))
		*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
		r = *(*int32)(unsafe.Add(a, uint32(g)))
		h = f + r
		C = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
		*(*float64)(unsafe.Add(a, uint32(b)+144)) = C
		k = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[32]))))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
		D = *(*float64)(unsafe.Add(a, uint32(c)+24))
		l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+96)) = D
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
		w = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
		e = 0
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
		x = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		y = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
		z = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b))) = z
		Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
		a = m.M
		s = m.ExcPending
		if s != 0 {
			return
		}
		m.G0 = b + 160
		return
	}
}
func Fn5414(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l int32
	var c, e, n, o, p, q, d int64
	var r, f float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e == c {
		goto d
	}
	if e != 7 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(r) != 0 {
		goto c
	}
d:
	Fn10017(m, 42, 96968)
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	Fn10157(m, b+80, b+16, 97528, 2955336)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	l = Fn10129(m, b, 98856, 14)
	a = m.M
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4687022905895157760
	if l != 0 {
		goto e
	}
	f = float64(123656)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = f
	Fn10143(m, l0, 3, b+32)
	a = m.M
	m.G0 = b + 2144
	return
e:
	f = float64(123616)
	goto f
}
func Fn5431(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, e, c, d, l, f, n, o, p int32
	var q, r float64
	var g, s, h, t, u, v, w, x int64
	i = m.G0
	b = i - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = q
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	r = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = r
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	o = Fn10113(m, n+4859, c)
	a = m.M
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(o)
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	x = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	Fn9873(m, l0, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = b + 2128
		return
	}
b:
	return
}
func Fn5439(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, f, e, n, c, o int32
	var p, q, r float64
	var g, h, i, s, d, t, u, v, w int64
	j = m.G0
	b = j - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	c = f + n
	p = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	q = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = q
	i = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	r = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2192
		return
	}
b:
	return
}
func Fn5542(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l int32
	var c, n, o, d, p, q, r, s, t, u int64
	var e, f float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+80)) < 131073 {
		goto c
	}
	Fn8678(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn5108(m, b+48, l1, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if 1 < uint64(d+-1) {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+48))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) == 1 {
		goto b
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
f:
	m.G0 = b + 2128
	return
a:
	return
b:
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn10157(m, b+64, b, 598376, 4646616)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto f
e:
	if d == 0 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	k = Fn10003(m, b+16)
	a = m.M
	if k == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn5615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t, u, v, c int64
	d = m.G0
	b = d - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	Fn10157(m, b+128, b+80, 692704, 5266608)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	Fn10157(m, b+112, b+64, 127048, 5266680)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9876(m, b+96, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(l0))) = c
		m.G0 = b + 2192
		return
	}
a:
	return
}
func Fn5678(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, e, d, f, g, c, n, h, o, p int32
	var q, r, s float64
	var t, u, i, v, w, x int64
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
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10106(m, e, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	g = 3
	Fn9120(m, l0, g)
	a = m.M
	s = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	n = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(f)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if h != 0 {
		goto c
	}
	o = Fn10115(m, 841056)
	a = m.M
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(o)
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn9394(m, b+32, b+16, 2537376, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
d:
	m.G0 = b + 2112
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto d
}
func Fn5687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var e, a, f, g, h, i, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w, d int64
	var x float64
	e = m.G0
	a = e - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	n = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = o
	Fn10157(m, a+112, a+64, 183536, 6027288)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	Fn10157(m, a+80, a+48, 368, 6027360)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+88))
	if j != 7 {
		goto c
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+80))
	if base.I32_trunc_sat_f64_u(x) != 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = s
	Fn10157(m, a+96, a+32, 183536, 6027432)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a))) = v
	w = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	Fn5685(m, a+80, l1, a+16, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(l0))) = d
	m.G0 = a + 2176
	return
a:
	return
}
func Fn5727(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l int32
	var n, o, p, q, r, s, c, t, u, v, w, d int64
	var x float64
	e = m.G0
	b = e - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn10157(m, b+96, b+64, 183536, 4776072)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9900(m, b+112, b+48, b+32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if c == 0 {
		goto c
	}
	if c != 7 {
		goto d
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.I32_trunc_sat_f64_u(x) == 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn9166(m, b+80, b+16, 183536, b, 4776144, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2176
	return
a:
	return
e:
	Fn10017(m, 42, 96824)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5818(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var d, k, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	Fn10157(m, b+80, b+48, 139696, 4864272)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	c = Fn10129(m, b+32, 48096, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(c)
	if c == 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	Fn10157(m, b+64, b+16, 607976, 4864344)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	j = Fn10129(m, b, 648800, 10)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(j)
c:
	m.G0 = b + 2144
	return
a:
	return
}
func Fn5859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k int32
	var l, n, o, p, q, r, s, t, u, v, w, d int64
	var x float64
	e = m.G0
	b = e - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	x = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = x
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn10157(m, b+112, b+64, 183536, 4814232)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn10157(m, b+96, b+48, 111736, 4814304)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn9901(m, b+80, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(l0))) = d
		m.G0 = b + 2192
		return
	}
a:
	return
}
func Fn5962(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, c, o, p, q, r int32
	var s float64
	var d, e, t, f, g, u, v, h int64
	i = m.G0
	b = i - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = s
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	o = Fn10129(m, b+32, 25632, 1)
	a = m.M
	if o == l {
		goto c
	}
	Fn5922(m, b+80, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	g = 4689163929912344576
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn5923(m, l0, l1, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	m.G0 = b + 2144
	return
a:
	return
c:
	r = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4659149736375222272
	Fn10056(m, l1)
	a = m.M
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto d
}
func Fn6007(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l int32
	var n, o float64
	var d, p, f, q, r, s, e, t, u, v, w int64
	g = m.G0
	a = g - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+176)) < 131073 {
		goto a
	}
	Fn8678(m, a+176)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = n
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	p = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = p
	o = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = o
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	q = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	Fn9870(m, a+128, a+80, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2224
		return
	}
b:
	return
}
func Fn6094(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l int32
	var d, c, e, f, g, n, o, p, q int64
	h = m.G0
	a = h - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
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
	d = 4683926956029247488
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	e = 4686004483249930240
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
	g = 4693144230724370432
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
func Fn6102(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, k int32
	var c, d, e, l, n, o, p, q, r, s, t int64
	var u float64
	f = m.G0
	b = f - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	d = 4694350120102133760
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	Fn8774(m, b+80, b+48, b+32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_eq(u, float64(0)) != 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	Fn10157(m, b+96, b, 710472, 5434152)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
c:
	m.G0 = b + 2160
	return
a:
	return
d:
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	Fn6096(m, l0, l1, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6106(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k int32
	var d, l, n, o, p, q, r, s, t int64
	var e float64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	Fn10157(m, b+80, b+48, 139696, 5253360)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	c = Fn10129(m, b+32, 605104, 12)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(c)
	if c == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	Fn10157(m, b+64, b+16, 368, 5253432)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	k = Fn10129(m, b, 130592, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if k != 0 {
		goto d
	}
	e = float64(1)
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
c:
	m.G0 = b + 2144
	return
a:
	return
d:
	e = float64(0)
	goto e
}
func Fn6190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, e, j, d, k, l, n, o int32
	var p float64
	var f, q, r, s, c, t, u, v, w int64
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
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	j = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	d = e + j
	p = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = p
	f = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	q = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	Fn9900(m, a+112, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	t = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn6187(m, a+96, l, a+32, a+16)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	Fn10157(m, l0, a, 682592, 5200152)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 2192
		return
	}
a:
	return
}
func Fn6264(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l int32
	var n, o float64
	var d, p, f, q, r, s, e, t, u, v, w int64
	g = m.G0
	a = g - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+176)) < 131073 {
		goto a
	}
	Fn8678(m, a+176)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = n
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	p = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = p
	o = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = o
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	q = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	Fn9870(m, a+128, a+80, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2224
		return
	}
b:
	return
}
func Fn6294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k, l int32
	var n float64
	var c, e, o, p, q, r, s, t, u, v, w int64
	f = m.G0
	b = f - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	Fn9881(m, b+112, b+64, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	Fn10157(m, b+96, b+32, 313552, 4475040)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2192
	return
a:
	return
c:
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto d
}
func Fn6633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, c, l, d, n, o int32
	var p float64
	var e, q, f, g, r, s, t, u, h int64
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	d = c + l
	p = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn10157(m, b+96, b+48, 473552, 4292592)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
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
func Fn6667(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, e, f, l, n, g, o, p int32
	var q, r float64
	var c, h, s, t, d, u, v, w, x int64
	i = m.G0
	a = i - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+160)) < 131073 {
		goto a
	}
	Fn8678(m, a+160)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	f = e + l1
	q = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = q
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = h
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	n = *(*int32)(unsafe.Add(b, uint32(e+l)))
	g = e + n
	s = int64(*(*uint8)(unsafe.Add(b, uint32(g)+160)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = s
	r = *(*float64)(unsafe.Add(b, uint32(g)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = r
	t = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	Fn9881(m, a+112, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	u = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = x
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2208
		return
	}
b:
	return
}
func Fn6682(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u int64
	g = m.G0
	a = g - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+144)) < 131073 {
		goto a
	}
	Fn8678(m, a+144)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = n
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	o = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[34])))
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = f
	s = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = r
	Fn9876(m, a+96, a+64, a+48, a+32, a+16)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn10157(m, l0, a, 139696, 5853336)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2192
		return
	}
b:
	return
}
func Fn6792(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n int32
	var c, d, o, p, e, q, r, s, t, u, v int64
	var f, g float64
	h = m.G0
	b = h - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+96)) < 131073 {
		goto c
	}
	Fn8678(m, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	c = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	Fn9904(m, b+80, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(e+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto b
	}
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn9902(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
f:
	m.G0 = b + 2144
	return
a:
	return
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto f
e:
	if e == 0 {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	l = Fn10003(m, b+16)
	a = m.M
	if l == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn6833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var c, d, e, k, l, n, o, p, q, r, s, t, u int64
	var v float64
	f = m.G0
	b = f - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d == c {
		goto d
	}
	if d != 7 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(v) != 0 {
		goto c
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto f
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
g:
	m.G0 = b + 2128
	return
b:
	return
c:
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	Fn10157(m, b+48, b+32, 429224, 3684408)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	goto e
f:
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto g
}
func Fn6845(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, c, d, n, o, p, q int32
	var r float64
	var e, f, g, h, s, t, u int64
	i = m.G0
	b = i - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = Fn10114(m, l1, 1)
	a = m.M
	d = l + c
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = r
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	o = Fn10113(m, n+3585, c)
	a = m.M
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	g = 4691639342903328768
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn6846(m, l0, p, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = b + 2128
		return
	}
b:
	return
}
func Fn6850(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, d, n, o int32
	var c, e, f, p, g, h, q, r, s, t int64
	var u, v float64
	i = m.G0
	b = i - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	d = l + l1
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	Fn9878(m, l2, b+32, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g == 0 {
		goto d
	}
	if g != 7 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(v) != 0 {
		goto c
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
e:
	m.G0 = b + 2144
	return
a:
	return
c:
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn10157(m, b+64, b, 458312, 4108560)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto e
}
func Fn6878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w int64
	g = m.G0
	b = g - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+1784))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1792)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	Fn9870(m, b+96, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2192
	return
b:
	return
c:
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto d
}
func Fn6960(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l int32
	var c, n, o, p, q, r, s, t, u, v, w int64
	var x float64
	d = m.G0
	b = d - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn10157(m, b+64, b+48, 3152, 5625816)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h != 0 {
		goto c
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+64))
	if base.I32_trunc_sat_f64_u(x) != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	Fn10157(m, b+80, b+32, 721296, 5625888)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn9166(m, b+64, b+16, 3152, b, 5625960, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2144
	return
a:
	return
d:
	Fn10017(m, 42, 96824)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, q, r, c, d, s, h, t, e, u int32
	var i, v, j, w, f float64
	var k, g, x, l, y int64
	n = m.G0
	b = n - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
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
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = v
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn9881(m, b+80, b+32, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+80))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = f
	l = base.I64_extend_i32_u(e) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9045(m, l0, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2144
		return
	}
c:
	return
}
func Fn7200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
	p = *(*float64)(unsafe.Add(a, uint32(e)+1048))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1056)))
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
func Fn7430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	n = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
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
func Fn7537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var g, a, h, i, j, e, k, l int32
	var n float64
	var c, f, o, p, q, d, r, s, t, u int64
	g = m.G0
	a = g - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+160)) < 131073 {
		goto a
	}
	Fn8678(m, a+160)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	e = j + l1
	n = *(*float64)(unsafe.Add(b, uint32(e)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = n
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	o = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	Fn9870(m, a+128, a+80, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	r = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	u = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2208
		return
	}
b:
	return
}
func Fn7567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w int64
	g = m.G0
	b = g - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+2904))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2912)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	Fn9870(m, b+96, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2192
	return
b:
	return
c:
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto d
}
func Fn7575(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(b, _consts[1]))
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
func Fn7586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p int32
	var q, r float64
	var d, f, s, e, g, t, u, v, h int64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = q
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	Fn9881(m, b+80, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	Fn9881(m, b+80, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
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
	m.G0 = b + 2176
	return
a:
	return
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto d
}
func Fn7596(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, e, c, d, l, f, n, o, p int32
	var q, r float64
	var g, s, h, t, u, v, w, x int64
	i = m.G0
	b = i - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = q
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	r = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = r
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	o = Fn10113(m, n+4861, c)
	a = m.M
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(o)
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	x = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	Fn9873(m, l0, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = b + 2128
		return
	}
b:
	return
}
func Fn7700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k int32
	var l float64
	var c, e, n, o, p, q, r, s, t, u, v int64
	f = m.G0
	b = f - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	l = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	n = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	Fn9870(m, b+96, b+64, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2176
	return
b:
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto d
}
func Fn7720(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var d, n, o, p, q, r, s, t, u int64
	var c, e float64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn10157(m, b+80, b+48, 148536, 3210000)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	j = Fn10129(m, b+32, 97528, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_convert_i32_s(j)
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	e = float64(0)
	if base.F64_gt(c, e)|base.F64_lt(c, e) != 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	Fn10157(m, b+64, b+16, 148536, 3210072)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	l = Fn10129(m, b, 123920, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2144
	return
a:
	return
}
func Fn7738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	var i, j, k, l, n, o, p, q, r, s, t, u, v, w int64
	c = m.G0
	b = c - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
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
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	Fn10157(m, b+112, b+80, 453440, 4035912)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn9870(m, b+96, b+64, b+48, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2176
	return
a:
	return
c:
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto d
}
func Fn7794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var g, a, h, i, j, e, k, l int32
	var n float64
	var c, f, o, p, q, d, r, s, t, u int64
	g = m.G0
	a = g - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+160)) < 131073 {
		goto a
	}
	Fn8678(m, a+160)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	e = j + l1
	n = *(*float64)(unsafe.Add(b, uint32(e)+296))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = n
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+304)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	o = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	Fn9870(m, a+128, a+80, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	r = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	u = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2208
		return
	}
b:
	return
}
func Fn7822(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j int32
	var d, k, l, n, o, p, q, r, s int64
	e = m.G0
	b = e - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	Fn10157(m, b+80, b+48, 97528, 3483024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	c = Fn10129(m, b+32, 102208, 10)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(c)
	if c == 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	Fn10157(m, b+64, b+16, 368, 3483096)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	j = Fn10129(m, b, 111704, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(j)
c:
	m.G0 = b + 2144
	return
a:
	return
}
func Fn7823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, d, n, o, p, q int32
	var r, s float64
	var e, f, g, t, u, v, h int64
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
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = l + c
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = r
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if f == 0 {
		goto e
	}
	if f != 7 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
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
	o = *(*int32)(unsafe.Add(a, _consts[14]))
	p = Fn10113(m, o+2347, c)
	a = m.M
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(p)
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9892(m, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2112
	return
}
func Fn7836(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, l, h, n, f, g int32
	var d, e, i float64
	var b int64
	_ = n
	j = m.G0
	c = j - 2048
	m.G0 = c
	if 33030144 <= uint32(c) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-c) < 131073 {
		goto b
	}
	Fn8678(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
b:
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b != 1 {
		goto e
	}
	if base.F64_ne(d, float64(156)) != 0 {
		goto f
	}
g:
	e = float64(1)
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	i = float64(0)
	if base.F64_gt(e, i)|base.F64_lt(e, i) != 0 {
		goto i
	}
	if b != 1 {
		goto j
	}
	g = base.F64_eq(d, float64(209))
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
i:
	m.G0 = c + 2048
	return
d:
	return
a:
	e = base.F64_convert_i32_u(f)
	goto h
f:
	f = base.F64_eq(d, float64(201))
	goto a
e:
	h = base.I32_trunc_sat_f64_u(d)
	n = base.B2i32(base.I32_wrap_i64(b) != 1)
	if base.I32_wrap_i64(b) != 1 {
		goto k
	}
	if h == 156 {
		goto g
	}
k:
	if base.I32_wrap_i64(b) != 1 {
		f = 0
		goto a
	}
	f = base.B2i32(h == 201)
	goto a
j:
	if base.I32_wrap_i64(b) != 1 {
		g = 0
		goto c
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(d) == 209)
	goto c
}
func Fn7860(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, j, e, k, l, n, o int32
	var f, p, q, r, s, t, c, u, v, w, x int64
	var y float64
	g = m.G0
	b = g - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	e = d + j
	p = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	y = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = y
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k != 9 {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	Fn8799(m, b+96, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2176
		return
	}
a:
	return
d:
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	Fn10157(m, b+96, b+64, 46288, 5598168)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7971(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, d, e, o, p, f, q int32
	var r, s float64
	var c, g, h, i, j, t, u, v, w int64
	k = m.G0
	b = k - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(d+o)))
	f = d + p
	r = *(*float64)(unsafe.Add(a, uint32(f)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	g = 4683517662825807872
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	s = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = s
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = b + 2192
		return
	}
b:
	return
}
func Fn7984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, d, e, c, o, p, q, r, f, s, t int32
	var u, v float64
	var g, h, i, w, x, y, z, j int64
	k = m.G0
	b = k - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	c = d + e
	u = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = u
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	q = Fn10113(m, p+4074, e)
	a = m.M
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(q)
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	f = d + r
	v = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = v
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	s = *(*int32)(unsafe.Add(a, uint32(d+o)))
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn7985(m, b+48, s, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		m.G0 = b + 2144
		return
	}
b:
	return
}
func Fn7991(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var n, o, c, p, q, r, s, t, u, v, w int64
	var d, e float64
	f = m.G0
	b = f - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+112)) < 131073 {
		goto d
	}
	Fn8678(m, b+112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn10157(m, b+96, b+64, 123752, 4336224)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if 1 < uint64(c+-1) {
		goto e
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+96))
	e = float64(0)
	if base.F64_gt(d, e)|base.F64_lt(d, e) == 1 {
		goto b
	}
c:
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn10015(m, b)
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
b:
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	Fn9929(m, b+80, b+32, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
e:
	if c == 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	j = Fn10003(m, b+48)
	a = m.M
	if j == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn8080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
	p = *(*float64)(unsafe.Add(a, uint32(e)+968))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+976)))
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
func Fn8121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
	p = *(*float64)(unsafe.Add(a, uint32(e)+1032))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1040)))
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
func Fn8147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t, u, v, w, x int64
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
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	Fn8763(m, b+128, b+80)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	Fn9141(m, b+112, b+64)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn9311(m, b+96, b+48, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2192
	return
a:
	return
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto d
}
func Fn8243(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, d, e, l, f, c, g, n, o int32
	var p, q, r float64
	var s, h, t, u, v int64
	i = m.G0
	b = i - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	p = *(*float64)(unsafe.Add(a, uint32(e)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = 2
	Fn9120(m, l0, f)
	a = m.M
	r = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = p
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	if g != 0 {
		goto c
	}
	n = Fn10115(m, 462760)
	a = m.M
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(n)
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn9394(m, b+32, b+16, 2277672, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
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
func Fn8244(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, d, e, l, f, c, g, n, o int32
	var p, q, r float64
	var s, h, t, u, v int64
	i = m.G0
	b = i - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+64)) < 131073 {
		goto a
	}
	Fn8678(m, b+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	p = *(*float64)(unsafe.Add(a, uint32(e)+24))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = 2
	Fn9120(m, l0, f)
	a = m.M
	r = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = p
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	if g != 0 {
		goto c
	}
	n = Fn10115(m, 462728)
	a = m.M
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(n)
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn9394(m, b+32, b+16, 2277600, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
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
func Fn8250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, d, n, o, p, q int32
	var r, s float64
	var e, f, g, t, u, v, h int64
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
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = l + c
	r = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = r
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f == 0 {
		goto e
	}
	if f != 7 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	o = *(*int32)(unsafe.Add(a, _consts[14]))
	p = Fn10113(m, o+3643, c)
	a = m.M
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(p)
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9892(m, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2112
	return
}
func Fn8268(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l int32
	var n, o, d, p, q, e int64
	var r, c, f, s, g float64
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	Fn10157(m, b+32, b+16, 703000, 5893512)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if d == 0 {
		c = float64(0)
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+32))
	c = base.F64_convert_i32_u(base.B2i32(d != 7) | base.B2i32(base.I32_trunc_sat_f64_u(r) != 0))
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	f = float64(0)
	if base.F64_gt(c, f)|base.F64_lt(c, f) != 0 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn10157(m, b+32, b, 703016, 5893584)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if base.B2i32(e == 0) == 0 {
		goto e
	}
	g = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
d:
	m.G0 = b + 2096
	return
a:
	return
e:
	s = *(*float64)(unsafe.Add(a, uint32(b)+32))
	g = base.F64_convert_i32_u(base.B2i32(e != 7) | base.B2i32(base.I32_trunc_sat_f64_u(s) != 0))
	goto f
}
func Fn8301(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, i, j, k, l, n int32
	var o, p, q, r, c, d, s, t, e int64
	f = m.G0
	a = f - 2176
	m.G0 = a
	if 33030144 <= uint32(a+128) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[1]))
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
	o = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p
	Fn10157(m, a+112, a+48, 721928, 5577144)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = r
	Fn10157(m, a+96, a+32, 723760, 5577216)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+104))
	if k != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
	b = m.M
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
	c = 4692700783940993024
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	s = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	Fn9166(m, a+80, a+16, 752320, a, 5577288, 1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(l0))) = e
	m.G0 = a + 2176
	return
}
func Fn8386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n float64
	var d, o, e, f, p, q, r, s, t, u, v, w int64
	g = m.G0
	b = g - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	o = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	Fn10157(m, b+112, b+80, 503416, 4420608)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	f = 4692596055458447360
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn8384(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 2192
		return
	}
b:
	return
}
func Fn8478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, d, c, l, e, n, o, p int32
	var q float64
	var g, f, r, s, t, u, v, w int64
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
	Fn8678(m, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 4)
	a = m.M
	c = k + d
	q = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = q
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	l = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(l)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	o = Fn10113(m, n+4144, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(o)
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == e {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2096
	return
b:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto e
}
func Fn8659(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, C, k, l, n, e, o, f, p, g, D, q, r, E, s int32
	var t, u, v, w, h, x, i, y, j, F, z, b int32
	var A, B int64
	a = l0
c:
	d = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if uint32(d+-9) < 5 {
		goto b
	}
	switch d + -32 {
	case 0:
		goto b
	default:
		s = a
		t = d
	case 11:
		goto d
	case 13:
		goto e
	}
f:
	u = t + -48
	if uint32(u&255) <= 9 {
		goto g
	}
	return 0
a:
	return b
d:
	r = a + 1
	E = int32(*(*uint8)(unsafe.Add(c, uint32(r))))
	s = r
	t = E
	goto f
e:
	C = int32(*(*uint8)(unsafe.Add(c, uint32(a+1))))
	k = C + -48
	if uint32(k&255) <= 9 {
		goto h
	}
	return 0
b:
	a = a + 1
	goto c
h:
	l = 0
	n = k
	e = a + 2
i:
	o = -2147483648
	A = base.I64_extend_i32_s(l) * 10
	f = base.I32_wrap_i64(A)
	if base.I32_wrap_i64(int64(uint64(A)>>32)) != f>>31 {
		b = o
		goto a
	}
	p = n & 255
	g = f - p
	if base.B2i32(0 < p)^base.B2i32(g < f) != 0 {
		b = o
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	q = D + -48
	if uint32(q&255) < 10 {
		l = g
		n = q
		e = e + 1
		goto i
	}
	b = g
	goto a
g:
	v = 0
	w = u
	h = s + 1
j:
	x = 2147483647
	B = base.I64_extend_i32_s(v) * 10
	i = base.I32_wrap_i64(B)
	if base.I32_wrap_i64(int64(uint64(B)>>32)) != i>>31 {
		b = x
		goto a
	}
	y = w & 255
	j = i + y
	if base.B2i32(y < 0)^base.B2i32(j < i) != 0 {
		b = x
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	z = F + -48
	if uint32(z&255) < 10 {
		v = j
		w = z
		h = h + 1
		goto j
	}
	b = j
	goto a
}
func Fn8680(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, d, F, G, r, g, s, t, H, b, e, I, J, K, l, L int32
	var u, n, h, N, O, v, P, Q, R, S, w, x, o, i, T, U int32
	var V, y, W, c, f, X, Y, Z, p, aa, z, q, j, ab, ac, A int32
	var ad, ae, af, ag, k, ah, ai, B, aj int32
	var ak, al float64
	var am, an, C, ao, ap, aq, ar, D, as, at int64
	_, _, _, _, _, _ = J, P, S, Y, ad, ag
	E = m.G0
	d = E - 2048
	m.G0 = d
	if 33030144 <= uint32(d) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-d) < 131073 {
		goto b
	}
	Fn8678(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto h
	}
b:
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = base.I32_trunc_sat_f64_u(ak)
	g = r << 1
	s = g + 4
	if uint32(s) < 8193 {
		goto i
	}
	t = 67
	H = m.G0
	b = H - 32
	m.G0 = b
	e = s
c:
	I = *(*int32)(unsafe.Add(a, _consts[48]))
	if I != 0 {
		goto j
	}
	Fn10023(m)
	a = m.M
	goto c
h:
	return
a:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	B = ai + k
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	if g == ah {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, _consts[49]))
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, B+4, aj+base.I32_trunc_sat_f64_u(al)<<1, g)
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	m.G0 = d + 2048
	return
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+11)>>3))+uint32(_consts[50]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[21]))))
	o = w * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	T = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[23])))
	if uint32(T) <= uint32(i) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22]))) = i + x
	U = *(*int32)(unsafe.Add(a, _consts[24]))
	V = 67
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(i)>>4)))) = uint8(V)
	k = i
	goto a
m:
	k = v
	goto a
n:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = Q
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	ap = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(ap) >> 20)
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	S = Fn9991(m, R, 33555012, b)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 32
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22]))) = h + u
	O = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(h)>>4)))) = uint8(t)
	v = h
	goto d
j:
	J = 0
	am = *(*int64)(unsafe.Add(a, _consts[53]))
	an = *(*int64)(unsafe.Add(a, _consts[54]))
	C = am + an
	ao = Fn10050(m)
	a = m.M
	if C < ao {
		goto p
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn10051(m, C)
	a = m.M
p:
	if !(uint32(e) < 8193) {
		K = Fn10052(m, e, t)
		a = m.M
		v = K
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[50]))))
	L = Fn10048(m, l)
	a = m.M
	if L == 0 {
		goto n
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[21]))))
	n = l * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	N = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	if uint32(N) <= uint32(h) {
		e = u
		goto c
	}
	goto o
l:
	y = 67
	W = m.G0
	c = W - 32
	m.G0 = c
	f = x
e:
	X = *(*int32)(unsafe.Add(a, _consts[48]))
	if X != 0 {
		goto q
	}
	Fn10023(m)
	a = m.M
	goto e
r:
	k = A
	goto a
s:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ae
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	at = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(at) >> 20)
	af = *(*int32)(unsafe.Add(a, _consts[7]))
	ag = Fn9991(m, af, 33555012, c)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = c + 32
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22]))) = j + z
	ac = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(j)>>4)))) = uint8(y)
	A = j
	goto f
q:
	Y = 0
	aq = *(*int64)(unsafe.Add(a, _consts[53]))
	ar = *(*int64)(unsafe.Add(a, _consts[54]))
	D = aq + ar
	as = Fn10050(m)
	a = m.M
	if D < as {
		goto t
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn10051(m, D)
	a = m.M
t:
	if !(uint32(f) < 8193) {
		Z = Fn10052(m, f, y)
		a = m.M
		A = Z
		goto f
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[50]))))
	aa = Fn10048(m, p)
	a = m.M
	if aa == 0 {
		goto s
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[21]))))
	q = p * 12
	j = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	ab = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[23])))
	if uint32(ab) <= uint32(j) {
		f = z
		goto e
	}
	goto g
	goto g
}
func Fn8710(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, o, i, f, D, c, p, E, k, q, l, r, F, G, H int32
	var e, I, J int32
	var K, L, s, h, N, O, P, t, Q, R int64
	var u, v, j, w, S, T, U, g, n, x, y, d, z, A, B float64
	_ = E
	C = m.G0
	b = C - 48
	m.G0 = b
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	o = 32
	i = b + o
	f = b + 16
	D = m.G0
	c = D - o
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	s = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if s == 1 {
		goto e
	}
	u = float64(0)
f:
	*(*float64)(unsafe.Add(a, uint32(i))) = u
	if s != 1 {
		goto g
	}
	v = *(*float64)(unsafe.Add(a, uint32(f)))
	h = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	N = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto a
	}
	E = base.B2i32(base.I32_wrap_i64(h) == 2)
	if base.I32_wrap_i64(h) == 2 {
		goto h
	}
	j = v
i:
	if base.I32_wrap_i64(h) == 2 {
		goto j
	}
	t = h
k:
	k = base.I32_wrap_i64(t)
	q = k & -129
	if q != 67 {
		goto c
	}
	if k != 1 {
		goto c
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto d
	}
	e = 0
a:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	if e != 0 {
		goto l
	}
	w = float64(1)
m:
	*(*float64)(unsafe.Add(a, uint32(i))) = w
g:
	m.G0 = c + 32
	S = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_ne(S, float64(0)) != 0 {
		B = math.Float64frombits(uint64(0x7ff8000000000000))
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I != 1 {
		goto o
	}
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = T
p:
	n = float64(0)
	if base.F64_gt(g, n)|base.F64_lt(g, n) != 1 {
		d = n
		goto b
	}
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto q
	}
	d = g
b:
	if base.F64_le(d, float64(99)) != 0 {
		goto r
	}
	z = d
s:
	if base.F64_ge(d, float64(0)) != 0 {
		goto t
	}
	A = d
u:
	B = A
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 48
	return
e:
	u = float64(1)
	goto f
h:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(v))
	goto i
d:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto v
	}
	e = 1
	goto a
c:
	l = 0
	if k != 1 {
		e = l
		goto a
	}
	if q != 67 {
		e = l
		goto a
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = l
		goto a
	}
	goto d
j:
	t = 1
	goto k
v:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(G+r)))
	e = base.B2i32(H == F)
	goto a
l:
	w = float64(0)
	goto m
o:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn9062(m, b+32, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		U = *(*float64)(unsafe.Add(a, uint32(b)+32))
		g = U
		goto p
	}
	return
q:
	x = float64(0)
	y = base.F64_trunc(g)
	if base.F64_eq(y, x) != 0 {
		d = x
		goto b
	}
	d = y
	goto b
r:
	z = base.F64_add(d, float64(1900))
	goto s
t:
	A = z
	goto u
}
func Fn8715(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, h, r, f, i, g, j, s, t, u, c int32
	var k, d, v, w, x, l int64
	var n, o, e, p float64
	_ = r
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if k == 1 {
		goto d
	}
	n = float64(0)
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	if k != 1 {
		goto f
	}
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	h = Fn10151(m, b+16, b)
	a = m.M
	if h != 2 {
		c = h
		goto a
	}
	r = base.B2i32(base.I32_wrap_i64(d) == 2)
	if base.I32_wrap_i64(d) == 2 {
		goto g
	}
	e = o
h:
	if base.I32_wrap_i64(d) == 2 {
		goto i
	}
	l = d
j:
	f = base.I32_wrap_i64(l)
	i = f & -129
	if i != 67 {
		goto b
	}
	if f != 1 {
		goto b
	}
	if base.F64_eq(e, float64(0)) != 0 {
		goto c
	}
	c = 0
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if c != 0 {
		goto k
	}
	p = float64(1)
l:
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
f:
	m.G0 = b + 32
	return
d:
	n = float64(1)
	goto e
g:
	e = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(o))
	goto h
c:
	j = base.I32_trunc_sat_f64_u(e)
	if j != 0 {
		goto m
	}
	c = 1
	goto a
b:
	g = 0
	if f != 1 {
		c = g
		goto a
	}
	if i != 67 {
		c = g
		goto a
	}
	if base.F64_ne(e, float64(0)) != 0 {
		c = g
		goto a
	}
	goto c
i:
	l = 1
	goto j
m:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*int32)(unsafe.Add(a, uint32(t+j)))
	c = base.B2i32(u == s)
	goto a
k:
	p = float64(0)
	goto l
}
func Fn8831(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, d, k, h, l, i, n, o, p, b, y, q, g, j, e, z int32
	var A, B, C, D, E, F, f, r, s, t, G, H int32
	var c, u, v float64
	var I, w int64
	_ = G
	x = m.G0
	d = x - 16
	m.G0 = d
	k = 20
	h = l1 * k
	l = h + k
	i = *(*int32)(unsafe.Add(a, _consts[55]))
	if l <= i {
		goto d
	}
	if i != 0 {
		goto e
	}
	c = float64(8192)
f:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto b
	}
	p = base.I32_trunc_sat_f64_s(c)
g:
	b = p
h:
	if b < l {
		b = b << 1
		goto h
	}
	if 67108865 <= b {
		goto i
	}
	if uint32(b) < 8193 {
		goto j
	}
	y = Fn10019(m, b, 0)
	a = m.M
	f = y
a:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 195
	r = 2147483647
	if uint32(f) < uint32(r) {
		goto k
	}
	s = r
l:
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(s)
	I = *(*int64)(unsafe.Add(a, uint32(d)+8))
	u = *(*float64)(unsafe.Add(a, uint32(d)))
	v = *(*float64)(unsafe.Add(a, _consts[56]))
	if base.F64_eq(v, float64(0)) != 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, t+base.I32_trunc_sat_f64_u(u), t+base.I32_trunc_sat_f64_u(v), h)
c:
	*(*int64)(unsafe.Add(a, _consts[57])) = I
	G = 0
	*(*float64)(unsafe.Add(a, _consts[56])) = u
	*(*int32)(unsafe.Add(a, _consts[55])) = b
d:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = d + 16
	return
i:
	Fn10017(m, 45, 45248)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
	goto g
e:
	c = base.F64_convert_i32_s(i)
	goto f
n:
	n = -2147483648
	goto o
p:
	o = 0
	goto q
j:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[50]))))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[21]))))
	j = q * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	if uint32(z) <= uint32(e) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22]))) = e + g
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[24]))
	C = 254
	*(*uint8)(unsafe.Add(a, uint32(B+int32(uint32(e)>>4)))) = uint8(C)
	if g == A {
		f = e
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, E+e, D, g)
	f = e
	goto a
r:
	F = Fn10019(m, g, 0)
	a = m.M
	f = F
	goto a
k:
	s = f
	goto l
m:
	return
}
func Fn8886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, h, f, b, d int32
	var g, c, i, j, k, l, n, o, p, q int64
	e = 0
	h = m.G0
	f = 160
	b = h - f
	m.G0 = b
	d = Fn10106(m, e, 7)
	a = m.M
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	Fn10112(m, d, e, b+96)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	Fn10112(m, d, 1, b+80)
	a = m.M
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	Fn10112(m, d, 2, b+64)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	Fn10112(m, d, 3, b+48)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	Fn10112(m, d, 4, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn10112(m, d, 5, b+16)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn10112(m, d, 6, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 51
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + f
	return
}
func Fn8890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, g, c, p, q, r, h, i, f, j, k, e int32
	var s, t, d float64
	var u, l, v, w, x int64
	n = m.G0
	b = n - 64
	m.G0 = b
	if l2 <= l1 {
		e = l1
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = o + base.I32_trunc_sat_f64_u(s)
	u = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	c = l1
d:
	if c < 0 {
		goto b
	}
	if u != 195 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p <= c {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g+4+c))))
	d = base.F64_convert_i32_u(q)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto c
	}
	f = base.I32_trunc_sat_f64_s(d)
f:
	if 32 < f {
		e = c
		goto a
	}
	j = f + -9
	if 23 < uint32(j) {
		e = c
		goto a
	}
	if int32(1)<<(uint(j)%32)&8388627 == 0 {
		e = c
		goto a
	}
	k = c + 1
	if l2 != k {
		c = k
		goto d
	}
	e = l2
a:
	m.G0 = b + 64
	return e
b:
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_s(c)
	v = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l0)))
	x = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	Fn8876(m, b+48, b+16, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		t = *(*float64)(unsafe.Add(a, uint32(b)+48))
		d = t
		goto e
	}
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
	f = i
	goto f
g:
	h = -2147483648
	goto h
i:
	i = 0
	goto j
}
func Fn8898(m *base.Module, l0 int32, l1 int32) {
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
	Fn9062(m, b+16, b)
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
	r = Fn8645(m, float64(1), q+-11)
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
func Fn8899(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, e, u, v, f, i, j, k, l int32
	var w, x, y, z, A, B, C, D, E, F int64
	var c, d, n, g, o, p, h, q float64
	r = m.G0
	b = r - 48
	m.G0 = b
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 1 {
		e = l1
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s != 1 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	e = b + 32
a:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if B == 1 {
		f = l2
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u != 1 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	f = b + 32
b:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l * j)
	m.G0 = b + 48
	return
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	Fn9062(m, b+32, b+16)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		e = b + 32
		goto a
	}
i:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	Fn9062(m, b+32, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto i
	}
	f = b + 32
	goto b
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		i = 0
		goto j
	}
	n = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), n)), c)
	if base.F64_lt(g, float64(0)) != 0 {
		goto k
	}
	o = g
l:
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
j:
	j = i
	goto f
k:
	o = base.F64_add(g, n)
	goto l
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		k = 0
		goto m
	}
	p = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), p)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto n
	}
	q = h
o:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
m:
	l = k
	goto h
n:
	q = base.F64_add(h, p)
	goto o
}
func Fn8974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, h, i, c, j, k, l, n, o, p int64
	var q, b, f, g, r, s, t int32
	var u float64
	d = 0
	q = m.G0
	b = q - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 6 {
		goto c
	}
	if f != 33 {
		goto d
	}
c:
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e == 0 {
		goto e
	}
	if e != 7 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(u) != 0 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58]))) = 2
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[59]))) = 9007886449508352
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 72
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4701758320212443136
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn9894(m, l0, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.G0 = b + 112
	return
d:
	Fn10017(m, 42, 26168)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	Fn8975(m, b+96, b+64)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto f
	}
b:
	return
}
func Fn9013(m *base.Module, l0 float64) float64 {
	a := m.M
	var x, e, b, k, c, f, d, y, l, n, o, p, q, i, j, r int32
	var s, g, z int32
	var A, B, t, u int64
	var C, h, v, w float64
	if base.F64_lt(l0, float64(2.251799813685248e+15)) != 0 {
		w = l0
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	e = x + base.I32_trunc_sat_f64_u(base.F64_add(l0, float64(-2.251799813685248e+15)))
	b = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = 2
	c = e + 4 + b<<(uint(k)%32)
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if b != k {
		goto d
	}
	A = int64(*(*uint32)(unsafe.Add(a, uint32(c+-4))))
	h = base.F64_convert_i64_u(base.I64_extend_i32_u(f)<<32 | A)
b:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z != 0 {
		goto e
	}
	v = h
f:
	w = v
c:
	return w
d:
	if !(3 <= uint32(b)) {
		h = base.F64_convert_i32_u(f)
		goto b
	}
	B = int64(*(*uint32)(unsafe.Add(a, uint32(c+-4))))
	t = base.I64_extend_i32_u(f)<<32 | B
	d = base.I32_clz(f)
	if d != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	n = y
	u = t
h:
	o = n << (uint(d) % 32)
	p = base.B2i32(o != 0)
	if o != 0 {
		g = p
		goto a
	}
	q = 3
	if b == q {
		g = p
		goto a
	}
	i = e + 8
	j = q
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = base.B2i32(r != 0)
	if r != 0 {
		g = s
		goto a
	}
	if base.B2i32(uint32(b+-1) <= uint32(j)) == 0 {
		i = i + 4
		j = j + 1
		goto i
	}
	g = s
a:
	C = Fn8645(m, base.F64_convert_i64_u(u|base.I64_extend_i32_u(g)), b<<5-d+-64)
	a = m.M
	h = C
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	n = l
	u = t<<(uint(base.I64_extend_i32_u(d))%64) | base.I64_extend_i32_u(int32(uint32(l)>>(uint(32-d)%32)))
	goto h
e:
	v = base.F64_neg(h)
	goto f
}
func Fn9016(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, c, f, g, o, d, p, h, b, q, i, j, r, s, e, k int32
	var t, u, v, w, x, l, n, E, y, z int32
	var F, A, G, H, B, C int64
	D = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = c + l0
	g = f + 8
	o = c + l2
	d = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = c + l1
	h = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = d + h
	q = b << 2
	if q == D {
		goto b
	}
	base.MemoryFill(m, g, int32(0), q)
b:
	if h == 0 {
		goto c
	}
	i = 0
	j = g
d:
	r = i << 2
	s = 0
	if d == s {
		w = s
		goto e
	}
	F = int64(*(*uint32)(unsafe.Add(a, uint32(p+r+8))))
	e = j
	k = o + 8
	A = 0
	t = d
f:
	G = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	H = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	B = A + G + H*F
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(B)
	C = int64(uint64(B) >> 32)
	u = 4
	v = t + -1
	if v != 0 {
		e = e + u
		k = k + u
		A = C
		t = v
		goto f
	}
	w = base.I32_wrap_i64(C)
e:
	*(*int32)(unsafe.Add(a, uint32(g+r+d<<2))) = w
	x = i + 1
	if x != h {
		i = x
		j = j + 4
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	if b == 0 {
		goto a
	}
	l = l0 + b<<2 + c + 4
	n = b + -1
g:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	y = -1
	z = n + y
	if z != y {
		l = l + -4
		n = z
		goto g
	}
a:
	return
}
func Fn9076(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, i, j, r, s, t, u int32
	var v, w, x, c, d, k, l, e, n, o, f, g float64
	var y, z, p, h int64
	q = m.G0
	b = q - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(v)
	r = *(*int32)(unsafe.Add(a, uint32(i+j)))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s != 1 {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = w
d:
	d = float64(0)
	if base.F64_gt(c, d)|base.F64_lt(c, d) != 1 {
		e = d
		goto a
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	e = c
a:
	p = 0
	n = base.F64_convert_i32_s(r)
	if base.F64_lt(e, float64(0)) != 0 {
		goto f
	}
	o = math.Float64frombits(uint64(0x8000000000000000))
g:
	f = base.F64_add(e, o)
	if base.F64_lt(f, float64(0)) != 0 {
		g = d
		h = p
		goto b
	}
	if base.F64_ge(f, n) != 0 {
		g = d
		h = p
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(base.F64_add(f, base.F64_convert_i32_u(j))))+4)))
	g = base.F64_convert_i32_u(u<<3 + 704)
	h = 195
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 32
	return
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn9062(m, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		x = *(*float64)(unsafe.Add(a, uint32(b)+16))
		c = x
		goto d
	}
	return
e:
	k = float64(0)
	l = base.F64_trunc(c)
	if base.F64_eq(l, k) != 0 {
		e = k
		goto a
	}
	e = l
	goto a
f:
	o = n
	goto g
}
func Fn9129(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, d, f, g, h, c, i, j, k int32
	var l float64
	var n, o, p, q, r, s, t, u, v, w int64
	e = m.G0
	b = e - 112
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		goto a
	}
	if d < 6 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(l) == 0) != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	f = Fn10129(m, b+64, 2856, 6)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	g = Fn10129(m, b+48, 6328, 7)
	a = m.M
	if f|g == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4658498825491578880
	c = b + 96
d:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 195
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn9056(m, l0, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.G0 = b + 112
	return
e:
	Fn10017(m, 42, 62072)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn10017(m, 42, 62008)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	h = Fn10129(m, b+32, 216, 6)
	a = m.M
	if h == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4641803840935428096
	c = b + 80
	goto d
b:
	return
}
func Fn9174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ao, b, ap, s, aq, ar, t, u, c, n, d, as, v, w, at, x int32
	var y, au, av, aw, ax, ay, z, A, az, B, C, aA, aB, aC, D, E int32
	var F, e, o, f, aD, G, H, aE, I, J, aF, aG, aH, aI, aJ, K int32
	var L, aK, N, O, aL, aM, aN, P, i, aO, Q, R, aP, aQ, aR, S int32
	var T, aS, U, V, aT, aU, aV, aW, j, aX, W, aY, aZ, a0, X, Y int32
	var a1, Z, aa, a2, a3, a4, a5 int32
	var ab, a6, a7, a8, a9, ba, bb, ac, bc, bd, be, bf, bg, bh, ad, bi int64
	var bj, g, bk, bl, ae, af, ag, ah, bm, p, bn, bo, ai, bp, bq, h int64
	var br, q, aj, ak, al, bs, r, bt, bu, am, an int64
	var bv, bw, bx, by, k, bz, l float64
	ao = m.G0
	b = ao - 128
	m.G0 = b
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = ap + base.I32_trunc_sat_f64_u(bv)
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+34)) = uint8(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s)+32)))
	switch ar {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	j = b + 112
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, uint32(b+16)))
	h = *(*int64)(unsafe.Add(a, uint32(aX+base.I32_trunc_sat_f64_u(bz))))
	if 18444492273895866367 < uint64(h) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(j))) = h
i:
	br = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	W = b + 96
	l = *(*float64)(unsafe.Add(a, uint32(b)))
	aj = q + -1
	if 3 < uint64(aj) {
		goto c
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto q
	}
	ak = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ak) {
		goto r
	}
	al = ak
s:
	r = al
j:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(aZ+l3)+16)) = r
	if l3 == aY {
		goto d
	}
	a0 = 0
	X = *(*int32)(unsafe.Add(a, _consts[48]))
	if X == a0 {
		goto d
	}
	Y = int32(uint32(l3) >> 4)
	if uint32(l3) < uint32(X) {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[61]))
	Z = int32(uint32(l3) >> 5)
	aa = a1 + Z&134217472 + Z&224
	bt = *(*int64)(unsafe.Add(a, uint32(aa)))
	bu = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if bt&(int64(1)<<(uint(base.I64_extend_i32_u(Y))%64))&(bu^-1) == 0 {
		goto u
	}
t:
	a2 = *(*int32)(unsafe.Add(a, _consts[60]))
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(l3)>>9)))) = uint8(a3)
u:
	a4 = *(*int32)(unsafe.Add(a, _consts[24]))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+Y))))
	switch a5 + -246 {
	case 0, 2:
		goto d
	default:
	}
	Fn10053(m, l3, 248)
	a = m.M
d:
	Fn10000(m, l3)
	a = m.M
	am = 0
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(W))) = am
k:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	m.G0 = b + 128
	return
o:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	i = b + 112
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*float64)(unsafe.Add(a, uint32(b+80)))
	g = *(*int64)(unsafe.Add(a, uint32(aO+base.I32_trunc_sat_f64_u(by))))
	if 18444492273895866367 < uint64(g) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(i))) = g
l:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	Q = b + 96
	R = b + 64
	k = *(*float64)(unsafe.Add(a, uint32(R)))
	ae = *(*int64)(unsafe.Add(a, uint32(R)+8))
	af = ae + -1
	if 3 < uint64(af) {
		goto e
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto w
	}
	ag = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ag) {
		goto x
	}
	ah = ag
y:
	p = ah
m:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(aQ+l2)+16)) = p
	if l2 == aP {
		goto f
	}
	aR = 0
	S = *(*int32)(unsafe.Add(a, _consts[48]))
	if S == aR {
		goto f
	}
	T = int32(uint32(l2) >> 4)
	if uint32(l2) < uint32(S) {
		goto z
	}
	aS = *(*int32)(unsafe.Add(a, _consts[61]))
	U = int32(uint32(l2) >> 5)
	V = aS + U&134217472 + U&224
	bn = *(*int64)(unsafe.Add(a, uint32(V)))
	bo = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if bn&(int64(1)<<(uint(base.I64_extend_i32_u(T))%64))&(bo^-1) == 0 {
		goto A
	}
z:
	aT = *(*int32)(unsafe.Add(a, _consts[60]))
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(l2)>>9)))) = uint8(aU)
A:
	aV = *(*int32)(unsafe.Add(a, _consts[24]))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+T))))
	switch aW + -246 {
	case 0, 2:
		goto f
	default:
	}
	Fn10053(m, l2, 248)
	a = m.M
f:
	Fn10000(m, l2)
	a = m.M
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(Q))) = ai
	goto k
n:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	t = b + 96
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*float64)(unsafe.Add(a, uint32(b+48)))
	c = base.I32_trunc_sat_f64_u(bw)
	n = u + c
	d = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if d != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l2
g:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l2
	if c == 0 {
		goto a
	}
	ay = 0
	z = *(*int32)(unsafe.Add(a, _consts[48]))
	if z == ay {
		goto a
	}
	A = int32(uint32(c) >> 4)
	if uint32(c) < uint32(z) {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, _consts[61]))
	B = int32(uint32(c) >> 5)
	C = az + B&134217472 + B&224
	ba = *(*int64)(unsafe.Add(a, uint32(C)))
	bb = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if ba&(int64(1)<<(uint(base.I64_extend_i32_u(A))%64))&(bb^-1) == 0 {
		goto D
	}
C:
	aA = *(*int32)(unsafe.Add(a, _consts[60]))
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(c)>>9)))) = uint8(aB)
D:
	aC = *(*int32)(unsafe.Add(a, _consts[24]))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aC+A))))
	if D == 32 {
		goto a
	}
	if D == 246 {
		goto a
	}
	Fn10053(m, c, 32)
	a = m.M
a:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(t))) = ac
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	E = b + 96
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*float64)(unsafe.Add(a, uint32(b+32)))
	e = base.I32_trunc_sat_f64_u(bx)
	o = F + e
	f = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if f != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l3
h:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = l3
	if e == 0 {
		goto b
	}
	aJ = 0
	K = *(*int32)(unsafe.Add(a, _consts[48]))
	if K == aJ {
		goto b
	}
	L = int32(uint32(e) >> 4)
	if uint32(e) < uint32(K) {
		goto F
	}
	aK = *(*int32)(unsafe.Add(a, _consts[61]))
	N = int32(uint32(e) >> 5)
	O = aK + N&134217472 + N&224
	bg = *(*int64)(unsafe.Add(a, uint32(O)))
	bh = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if bg&(int64(1)<<(uint(base.I64_extend_i32_u(L))%64))&(bh^-1) == 0 {
		goto G
	}
F:
	aL = *(*int32)(unsafe.Add(a, _consts[60]))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(e)>>9)))) = uint8(aM)
G:
	aN = *(*int32)(unsafe.Add(a, _consts[24]))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aN+L))))
	if P == 32 {
		goto b
	}
	if P == 246 {
		goto b
	}
	Fn10053(m, e, 32)
	a = m.M
b:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(E))) = ad
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(u+d)+24)) = l2
	as = 0
	v = *(*int32)(unsafe.Add(a, _consts[48]))
	if v == as {
		goto g
	}
	w = int32(uint32(d) >> 4)
	if uint32(d) < uint32(v) {
		goto H
	}
	at = *(*int32)(unsafe.Add(a, _consts[61]))
	x = int32(uint32(d) >> 5)
	y = at + x&134217472 + x&224
	a8 = *(*int64)(unsafe.Add(a, uint32(y)))
	a9 = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if a8&(int64(1)<<(uint(base.I64_extend_i32_u(w))%64))&(a9^-1) == 0 {
		goto I
	}
H:
	au = *(*int32)(unsafe.Add(a, _consts[60]))
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(d)>>9)))) = uint8(av)
I:
	aw = *(*int32)(unsafe.Add(a, _consts[24]))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+w))))
	switch ax + -246 {
	case 0, 2:
		goto g
	default:
	}
	Fn10053(m, d, 248)
	a = m.M
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(F+f)+24)) = l3
	aD = 0
	G = *(*int32)(unsafe.Add(a, _consts[48]))
	if G == aD {
		goto h
	}
	H = int32(uint32(f) >> 4)
	if uint32(f) < uint32(G) {
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, _consts[61]))
	I = int32(uint32(f) >> 5)
	J = aE + I&134217472 + I&224
	be = *(*int64)(unsafe.Add(a, uint32(J)))
	bf = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if be&(int64(1)<<(uint(base.I64_extend_i32_u(H))%64))&(bf^-1) == 0 {
		goto K
	}
J:
	aF = *(*int32)(unsafe.Add(a, _consts[60]))
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(f)>>9)))) = uint8(aG)
K:
	aH = *(*int32)(unsafe.Add(a, _consts[24]))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+H))))
	switch aI + -246 {
	case 0, 2:
		goto h
	default:
	}
	Fn10053(m, f, 248)
	a = m.M
	goto h
v:
	if g&4398046511104 != 0 {
		Fn9998(m, i, g)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto l
e:
	p = ae<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto m
w:
	if base.F64_ge(k, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
L:
	bm = Fn9997(m, k)
	a = m.M
	p = bm
	goto m
x:
	ah = 9221120237041090560
	goto y
p:
	if h&4398046511104 != 0 {
		Fn9998(m, j, h)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
c:
	r = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto j
q:
	if base.F64_ge(l, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	bs = Fn9997(m, l)
	a = m.M
	r = bs
	goto j
r:
	al = 9221120237041090560
	goto s
}
func Fn9182(m *base.Module, l0 int32) int32 {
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
func Fn9233(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e int32
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int64
	var w, x, y, z int64
	c = m.G0
	b = c - 80
	m.G0 = b
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f&4294967167 == 67 {
		goto b
	}
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g&4294967167 != 67 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = n
b:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o&4294967167 == 67 {
		goto e
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p&4294967167 != 67 {
		goto f
	}
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
a:
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = v
e:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn9234(m, l0, b+16, b)
	a = m.M
	m.G0 = b + 80
	return
c:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	Fn9072(m, b+64, b+48)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto d
	}
g:
	return
f:
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn9072(m, b+64, b+32)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto g
	}
	goto a
	goto a
}
func Fn9249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, b9, G, H, an, b, I, ao, ca, ap, g, aq, ar, as, at, au int32
	var av, aw, cb, ax, ay, J, az, aA, aB, aC, aD, K, cc, s, t, aE int32
	var u, c, aF, L, N, aG, aH, aI, cd, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, v, aR, O, w, ce, aS, cf, d, cg, aT, aU, ch, P, Q, aV int32
	var e, R, aW, ci, aX, h, aY, aZ, a0, a1, a2, a3, a4, cj, a5, a6 int32
	var S, a7, a8, a9, ba, bb, T, ck, x, y, bc, z, f, bd, U, V int32
	var be, bf, bg, cl, bh, bi, bj, bk, bl, bm, bn, bo, A, bp, W, X int32
	var Y, cm, cn, B, Z, co, bq, C, aa, ab, br, bs, bt, cp, cq, bu int32
	var bv, bw, bx, by, cr, cs, bz, D, bA, bB, ac, E, ad, ct, cu, cv int32
	var bC, bD, bE, bF, cw, cx, bG, bH, ae, bI, bJ, bK, af, ag, bL, cy int32
	var cz, cA, cB, cC, i, F, bM, bN, ah, cD, bO, j, bP, bQ, cE, cF int32
	var cG, bR, bS, bT, k, cH, cI, cJ, l, n, bU, bV, ai, cK, bW, o int32
	var bX, bY, cL, cM, cN, bZ, b0, b1, p, b2 int32
	var cO, cP, cQ, cR, cS, cT, aj, b3, b4, cU, cV, cW, cX, q, ak, b5 float64
	var b6, cY, r, al, b7, b8, cZ float64
	var c0, c1 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = b9, cc, ch, ck, cp, cr, ct, cw, cE, cF, cL, cM
	am = l1 + l0
	if l1 < 2 {
		goto n
	}
	b9 = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	cO = *(*float64)(unsafe.Add(a, _consts[62]))
	H = base.I32_trunc_sat_f64_u(cO)
	an = G + H
	b = l0 + 1
o:
	I = b << 3
	ao = an + I
	ca = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if b <= l0 {
		J = I
		goto b
	}
	g = I
	aq = b + -1
p:
	ar = an + g
	as = *(*int32)(unsafe.Add(a, uint32(ar+-8)))
	if as <= ap {
		J = g
		goto b
	}
	at = H + g
	au = 2147483647
	if uint32(at) < uint32(au) {
		goto q
	}
	av = au
r:
	aw = G + av
	cb = *(*int32)(unsafe.Add(a, uint32(ar+-4)))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(aw))) = as
	ax = g + -8
	ay = aq + -1
	if l0 <= ay {
		g = ax
		aq = ay
		goto p
	}
	J = ax
b:
	az = J + H
	aA = 2147483647
	if uint32(az) < uint32(aA) {
		goto s
	}
	aB = aA
t:
	aC = G + aB
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(aC))) = ap
	aD = b + 1
	if aD < b {
		goto u
	}
	K = aD
v:
	if K < am {
		b = K
		goto o
	}
n:
	if l1 < 1 {
		O = l0
		goto w
	}
	cc = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	cP = *(*float64)(unsafe.Add(a, _consts[62]))
	t = base.I32_trunc_sat_f64_u(cP)
	aE = s + t
	u = s + (t + l0<<3)
	c = l0
	aF = l0
x:
	L = c << 3
	N = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if c <= l0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aE+L+-4)))
	if aH+1 < aG {
		goto c
	}
	if N <= aH {
		v = c
		goto d
	}
	aI = L + -8
	cd = *(*int32)(unsafe.Add(a, uint32(aE+aI)))
	aJ = aI + t
	aK = 2147483647
	if uint32(aJ) < uint32(aK) {
		goto y
	}
	aL = aK
z:
	aM = s + aL
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aM))) = cd
	v = c
d:
	aR = aF + 1
	if aR < am {
		u = u + 8
		c = v
		aF = aR
		goto x
	}
	O = v
w:
	*(*int32)(unsafe.Add(a, _consts[63])) = O
	w = O - l0
	ce = 0
	aS = *(*int32)(unsafe.Add(a, _consts[64]))
	if aS&2 == ce {
		d = w
		goto e
	}
	if w < 1 {
		d = w
		goto e
	}
	cf = Fn9247(m, l0, w, base.B2i32(aS&144 == 0))
	a = m.M
	d = cf
e:
	cQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ne(cQ, float64(0)) != 0 {
		goto A
	}
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	af = d
	ag = cg
B:
	if af != 1 {
		goto a
	}
	cW = *(*float64)(unsafe.Add(a, _consts[62]))
	bL = ag + base.I32_trunc_sat_f64_u(cW) + l0<<3
	cy = *(*int32)(unsafe.Add(a, uint32(bL)))
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if cz < 1114111 {
		goto a
	}
	cA = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = l0
	cB = 3
	cC = m.G0
	i = cC - 16
	m.G0 = i
	F = *(*int32)(unsafe.Add(a, _consts[65]))
	bM = F + 1
	bN = bM * 24
	ah = *(*int32)(unsafe.Add(a, _consts[66]))
	if ah < bN {
		goto C
	}
	cX = *(*float64)(unsafe.Add(a, _consts[67]))
	b6 = cX
D:
	cF = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = bM
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = F*24 + base.I32_trunc_sat_f64_u(b6)
	bS = 2147483647
	if uint32(bR) < uint32(bS) {
		goto E
	}
	bT = bS
F:
	k = cG + bT
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(cA)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(cB)
	m.G0 = i + 16
	return F
q:
	av = at
	goto r
s:
	aB = az
	goto t
u:
	K = 2147483647
	goto v
c:
	aN = L + t
	aO = 2147483647
	if uint32(aN) < uint32(aO) {
		goto G
	}
	aP = aO
H:
	aQ = s + aP
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aG
	v = c + 1
	goto d
y:
	aL = aJ
	goto z
G:
	aP = aN
	goto H
A:
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = d + l0
	if d < 2 {
		goto I
	}
	ch = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	cR = *(*float64)(unsafe.Add(a, _consts[62]))
	Q = base.I32_trunc_sat_f64_u(cR)
	aV = P + Q
	e = l0 + 1
J:
	R = e << 3
	aW = aV + R
	ci = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if e <= l0 {
		S = R
		goto f
	}
	h = R
	aY = e + -1
K:
	aZ = aV + h
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+-8)))
	if a0 <= aX {
		S = h
		goto f
	}
	a1 = Q + h
	a2 = 2147483647
	if uint32(a1) < uint32(a2) {
		goto L
	}
	a3 = a2
M:
	a4 = P + a3
	cj = *(*int32)(unsafe.Add(a, uint32(aZ+-4)))
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(a4))) = a0
	a5 = h + -8
	a6 = aY + -1
	if l0 <= a6 {
		h = a5
		aY = a6
		goto K
	}
	S = a5
f:
	a7 = S + Q
	a8 = 2147483647
	if uint32(a7) < uint32(a8) {
		goto N
	}
	a9 = a8
O:
	ba = P + a9
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(ba))) = aX
	bb = e + 1
	if bb < e {
		goto P
	}
	T = bb
Q:
	if T < aU {
		e = T
		goto J
	}
I:
	if d < 1 {
		W = l0
		goto R
	}
	ck = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	cS = *(*float64)(unsafe.Add(a, _consts[62]))
	y = base.I32_trunc_sat_f64_u(cS)
	bc = x + y
	z = x + (y + l0<<3)
	f = l0
	bd = l0
S:
	U = f << 3
	V = *(*int32)(unsafe.Add(a, uint32(z+4)))
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if f <= l0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(bc+U+-4)))
	if bf+1 < be {
		goto g
	}
	if V <= bf {
		A = f
		goto h
	}
	bg = U + -8
	cl = *(*int32)(unsafe.Add(a, uint32(bc+bg)))
	bh = bg + y
	bi = 2147483647
	if uint32(bh) < uint32(bi) {
		goto T
	}
	bj = bi
U:
	bk = x + bj
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(bk))) = cl
	A = f
h:
	bp = bd + 1
	if bp < aU {
		z = z + 8
		f = A
		bd = bp
		goto S
	}
	W = A
R:
	*(*int32)(unsafe.Add(a, _consts[63])) = W
	X = W - l0
	Y = 1114111
	cm = 0
	cn = m.G0
	B = cn - 16
	m.G0 = B
	Z = *(*int32)(unsafe.Add(a, _consts[63]))
	if X < 1 {
		E = cm
		ad = Z
		goto i
	}
	co = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	cT = *(*float64)(unsafe.Add(a, _consts[62]))
	C = bq + l0<<3
	aa = l0 + 1
	ab = co
	br = Z
	aj = cT
V:
	bs = base.I32_trunc_sat_f64_u(aj)
	bt = *(*int32)(unsafe.Add(a, uint32(C+bs)))
	if bt <= ab {
		D = br
		b4 = aj
		bA = bs
		goto W
	}
	Fn8835(m, B, 1)
	a = m.M
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[63]))
	b3 = *(*float64)(unsafe.Add(a, _consts[62]))
	bu = base.I32_trunc_sat_f64_u(b3)
	bv = cq<<3 + bu
	bw = 2147483647
	if uint32(bv) < uint32(bw) {
		goto X
	}
	bx = bw
Y:
	by = bq + bx
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = bt + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ab
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[63]))
	bz = cs + 1
	*(*int32)(unsafe.Add(a, _consts[63])) = bz
	D = bz
	b4 = b3
	bA = bu
W:
	bB = *(*int32)(unsafe.Add(a, uint32(C+bA+4)))
	ac = bB + 1
	if Y <= bB {
		E = ac
		ad = D
		goto i
	}
	if aa < X+l0 {
		C = C + 8
		aa = aa + 1
		ab = ac
		br = D
		aj = b4
		goto V
	}
	E = ac
	ad = D
i:
	if Y < E {
		bH = ad
		goto Z
	}
	Fn8835(m, B, 1)
	a = m.M
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = *(*int32)(unsafe.Add(a, _consts[63]))
	cU = *(*float64)(unsafe.Add(a, _consts[62]))
	bC = cv<<3 + base.I32_trunc_sat_f64_u(cU)
	bD = 2147483647
	if uint32(bC) < uint32(bD) {
		goto aa
	}
	bE = bD
ab:
	bF = cu + bE
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(bF))) = E
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[63]))
	bG = cx + 1
	*(*int32)(unsafe.Add(a, _consts[63])) = bG
	bH = bG
Z:
	m.G0 = B + 16
	ae = bH - Z
	bI = ae << 3
	if bI == 0 {
		goto ac
	}
	cV = *(*float64)(unsafe.Add(a, _consts[62]))
	bJ = aT + base.I32_trunc_sat_f64_u(cV)
	bK = 3
	base.MemoryCopy(m, bJ+l0<<(uint(bK)%32), bJ+(X+l0)<<(uint(bK)%32), bI)
ac:
	*(*int32)(unsafe.Add(a, _consts[63])) = ae + l0
	af = ae
	ag = aT
	goto B
L:
	a3 = a1
	goto M
N:
	a9 = a7
	goto O
P:
	T = 2147483647
	goto Q
g:
	bl = U + y
	bm = 2147483647
	if uint32(bl) < uint32(bm) {
		goto ad
	}
	bn = bm
ae:
	bo = x + bn
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(bo))) = be
	A = f + 1
	goto h
T:
	bj = bh
	goto U
ad:
	bn = bl
	goto ae
X:
	bx = bv
	goto Y
aa:
	bE = bC
	goto ab
a:
	cH = 2
	cI = 0
	cJ = m.G0
	l = cJ - 16
	m.G0 = l
	n = *(*int32)(unsafe.Add(a, _consts[65]))
	bU = n + 1
	bV = bU * 24
	ai = *(*int32)(unsafe.Add(a, _consts[66]))
	if ai < bV {
		goto af
	}
	cY = *(*float64)(unsafe.Add(a, _consts[67]))
	b8 = cY
ag:
	cM = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = bU
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = n*24 + base.I32_trunc_sat_f64_u(b8)
	b0 = 2147483647
	if uint32(bZ) < uint32(b0) {
		goto ah
	}
	b1 = b0
ai:
	p = cN + b1
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(cI)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cH)
	m.G0 = l + 16
	cZ = *(*float64)(unsafe.Add(a, _consts[67]))
	b2 = ag + n*24 + base.I32_trunc_sat_f64_u(cZ)
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = l0
	return n
C:
	if ah != 0 {
		goto aj
	}
	q = float64(8192)
ak:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto j
	}
	bO = base.I32_trunc_sat_f64_s(q)
al:
	j = bO
am:
	if j < bN {
		j = j << 1
		goto am
	}
	Fn8829(m, i, j)
	a = m.M
	c0 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	ak = *(*float64)(unsafe.Add(a, uint32(i)))
	b5 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(b5, float64(0)) != 0 {
		goto k
	}
	bP = F * 24
	if bP == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, bQ+base.I32_trunc_sat_f64_u(ak), bQ+base.I32_trunc_sat_f64_u(b5), bP)
k:
	*(*int64)(unsafe.Add(a, _consts[68])) = c0
	cE = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = ak
	*(*int32)(unsafe.Add(a, _consts[66])) = j
	b6 = ak
	goto D
j:
	cD = Fn10005(m, q)
	a = m.M
	bO = cD
	goto al
aj:
	q = base.F64_convert_i32_s(ah)
	goto ak
E:
	bT = bR
	goto F
af:
	if ai != 0 {
		goto an
	}
	r = float64(8192)
ao:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto l
	}
	bW = base.I32_trunc_sat_f64_s(r)
ap:
	o = bW
aq:
	if o < bV {
		o = o << 1
		goto aq
	}
	Fn8829(m, l, o)
	a = m.M
	c1 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	al = *(*float64)(unsafe.Add(a, uint32(l)))
	b7 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(b7, float64(0)) != 0 {
		goto m
	}
	bX = n * 24
	if bX == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, bY+base.I32_trunc_sat_f64_u(al), bY+base.I32_trunc_sat_f64_u(b7), bX)
m:
	*(*int64)(unsafe.Add(a, _consts[68])) = c1
	cL = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = al
	*(*int32)(unsafe.Add(a, _consts[66])) = o
	b8 = al
	goto ag
l:
	cK = Fn10005(m, r)
	a = m.M
	bW = cK
	goto ap
an:
	r = base.F64_convert_i32_s(ai)
	goto ao
ah:
	b1 = bZ
	goto ai
}
func Fn9311(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, e, l, n, o, c, d, f, g, h, p, q, r, s int32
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
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	c = Fn10049(m, o, 7)
	a = m.M
	d = n + c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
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
	Fn9306(m, b+64, b+48, b+32)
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
	Fn9139(m, b+64, b+16, b)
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
	Fn10017(m, 42, 4736)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = f
	goto d
a:
	return
}
func Fn9344(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, e, j, k, c, l, n, o, p int32
	var q, r, f, s, t, u, v, w, x int64
	var g, h, y, d float64
	i = m.G0
	b = i - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 7 {
		goto a
	}
	if e != 33 {
		goto e
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn8776(m, b+64, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if 1 < uint64(f+-1) {
		goto f
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+64))
	h = float64(0)
	c = base.F64_gt(g, h) | base.F64_lt(g, h) ^ 1
c:
	d = base.F64_convert_i32_u(c)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 80
	return
a:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(y))+4)))
	d = base.F64_convert_i32_u(p & 1)
	goto d
e:
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9295(m, b+48, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n != 7 {
		d = float64(0)
		goto d
	}
	goto a
b:
	return
f:
	if base.B2i32(f == 0) != 0 {
		c = 1
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	k = Fn10003(m, b+16)
	a = m.M
	c = base.B2i32(k == 0)
	goto c
}
func Fn9473(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	y = Fn9454(m, f, c)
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
	Fn9062(m, b+32, b+16)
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
	Fn9062(m, b+32, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	e = b + 32
	goto b
}
func Fn9484(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, I, d, e, q, f, g, r, h, s, t, u, v, w, i, j int32
	var x, k, y, z, A, l, n, B, o, C, D, E, F, G, H int32
	var p, c float64
	b = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = b
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	d = I + l1
	e = b
	q = b
	f = b
c:
	g = e + 1
	r = int32(*(*int8)(unsafe.Add(a, uint32(d+e))))
	h = int32(int64(r&127<<(uint(f)%32)) | int64(q))
	if r < 0 {
		e = g
		q = h
		f = f + 7
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = g
	p = float64(0)
	if h < 1 {
		c = p
		goto a
	}
	s = 0
	t = g
	u = s
	v = s
d:
	w = 0
	i = t
	j = w
	x = w
e:
	k = i + 1
	y = int32(*(*int8)(unsafe.Add(a, uint32(d+i))))
	z = int32(int64(y&127<<(uint(j)%32)) | int64(x))
	if y < 0 {
		i = k
		j = j + 7
		x = z
		goto e
	}
	A = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = k
	l = k
	n = A
	B = A
f:
	o = l + 1
	C = int32(*(*int8)(unsafe.Add(a, uint32(d+l))))
	D = int32(int64(C&127<<(uint(n)%32)) | int64(B))
	if C < 0 {
		l = o
		n = n + 7
		B = D
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = o
	E = z + v
	if l2 < E {
		c = p
		goto a
	}
	F = D + E
	if F < l2 {
		goto g
	}
	c = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	return
b:
	c = p
	goto a
g:
	G = 1
	H = u + G
	if H != h {
		t = o
		u = H
		v = F + G
		goto d
	}
	goto b
	goto b
}
func Fn9559(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g int32
	var h, i, j, k, l, n, o, c, d, p, q, r, s, t, u, v int64
	var w int64
	e = m.G0
	b = e - 112
	m.G0 = b
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if h&4294967167 != 67 {
		goto a
	}
	i = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if i != 1 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j&4294967167 != 67 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
c:
	c = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	d = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	Fn10122(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 112
	return
a:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	Fn9558(m, l0, b+64, b+48)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	goto d
b:
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	Fn9072(m, b+80, b+32)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
e:
	return
}
func Fn9565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var i, a, j, k int32
	var l, e, f float64
	var g, c, n, o, p, h, d, q, r, s int64
	i = m.G0
	a = i - 176
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = 0
	l = *(*float64)(unsafe.Add(b, uint32(l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(l))
	e = base.F64_convert_i32_s(l4)
	f = base.F64_convert_i32_s(l3)
	if l2 != 195 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = e
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	c = 1
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	n = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	o = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	Fn9531(m, l0, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
c:
	m.G0 = a + 176
	return
a:
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = e
	h = 67
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	d = 1
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	q = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	r = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = s
	Fn9566(m, l0, a+80, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		goto c
	}
b:
	return
}
func Fn9679(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l int32
	var c, d, e, f, g, n, o, p int64
	h = m.G0
	a = h - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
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
	k = Fn10115(m, 1197096)
	b = m.M
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	d = 4697892059372060672
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	e = 72
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	f = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	g = 4697892231170752512
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(k)
	n = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	o = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	p = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	*(*int64)(unsafe.Add(b, uint32(a))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	Fn9646(m, l0, a+64, a+48, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2192
		return
	}
b:
	return
}
func Fn9708(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, k, d, l int32
	var n, o, p, q, r, s, t, u, v, w int64
	var c, e float64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	Fn9677(m, l0, b+64, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn10157(m, b+80, b+32, 1141440, 6342936)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	k = Fn10129(m, b+16, 560, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = base.F64_convert_i32_s(k)
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	e = float64(0)
	if base.F64_gt(c, e)|base.F64_lt(c, e) != 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	d = 0
	l = Fn10129(m, b, d, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2144
	return
a:
	return
}
func Fn9824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, O, P, f, s, Q, R, t, g, S, T, U, V, u, d int32
	var W, v, w, X, h, o, i, x, k, l, Y, b, y, p, q, z int32
	var Z, aa, A, B, C, D, n, ab, E, F, ac, G, H, ad, j, e int32
	var I, J, r, K, L int32
	N = m.G0
	c = N - 16
	m.G0 = c
	O = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if O&1 != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if P&1 != 0 {
		goto b
	}
	f = 3
f:
	s = Fn8696(m, f, c+8)
	a = m.M
	if s == 0 {
		goto g
	}
	if s != 8 {
		goto c
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(Q)
b:
	m.G0 = c + 16
	u = l0 + -1
h:
	d = u + 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if W == 47 {
		u = d
		goto h
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[74]))
	if w == v {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, _consts[75]))
	h = v
	o = w
	i = -1
j:
	x = X + o<<3
	k = *(*int32)(unsafe.Add(a, uint32(x+-8)))
	l = 0
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	if Y != 0 {
		l = l + 1
		goto k
	}
	b = l + 0
	if i == -1 {
		goto l
	}
	if uint32(b) <= uint32(h) {
		j = h
		e = i
		goto a
	}
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b != 0 {
		goto m
	}
	if y&255 != 47 {
		goto d
	}
m:
	if b == 0 {
		goto n
	}
	p = d
	q = k
	z = b
o:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	A = Z - aa
	if A != 0 {
		D = A
		goto p
	}
	B = 1
	C = z + -1
	if C != 0 {
		p = p + B
		q = q + B
		z = C
		goto o
	}
n:
	D = 0
p:
	if D != 0 {
		j = h
		e = i
		goto a
	}
	if b == 0 {
		G = y
		goto q
	}
	n = b
r:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k+-1+n))))
	if ab != 47 {
		F = n
		goto s
	}
	E = n + -1
	if E != 0 {
		n = E
		goto r
	}
	F = 0
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+F))))
	G = ac
q:
	H = G & 255
	if H == 47 {
		goto d
	}
	if H != 0 {
		j = h
		e = i
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	ad = *(*int32)(unsafe.Add(a, uint32(x+-4)))
	j = b
	e = ad
a:
	I = o + -1
	if I != 0 {
		h = j
		o = I
		i = e
		goto j
	}
	if e != -1 {
		goto t
	}
i:
	*(*int32)(unsafe.Add(a, _consts[76])) = 44
	return -1
e:
	Fn9820(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn9820(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if R != 0 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = Fn8671(m, t+1)
	a = m.M
	if g == 0 {
		goto e
	}
	S = Fn8697(m, f, g, t)
	a = m.M
	if S != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(g+T))) = uint8(U)
	V = Fn9822(m, f, g)
	a = m.M
	if V != 0 {
		goto e
	}
	Fn8673(m, g)
	a = m.M
u:
	f = f + 1
	goto f
t:
	J = d + j + -1
v:
	r = J + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if K == 47 {
		J = r
		goto v
	}
	if K != 0 {
		goto w
	}
	L = 33554817
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	return e
w:
	L = r
	goto x
}
func Fn9833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn8700(m, H, b, s, f+12)
	a = m.M
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = t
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
	*(*int32)(unsafe.Add(a, _consts[76])) = 28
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
	E = Fn8700(m, Q, g, l, h+12)
	a = m.M
	if E != 0 {
		*(*int32)(unsafe.Add(a, _consts[76])) = E
		i = -1
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = S
	goto c
}
func Fn9871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n int32
	var c float64
	var f, g, h, i, o, e, d, p, q, r, s int64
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
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	Fn9895(m, l0, b+40, b+24, b+8, 1, b+72)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	m.G0 = b + 80
	return
d:
	Fn10017(m, 42, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto b
e:
	if base.F64_ge(c, float64(0)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
h:
	o = Fn9997(m, c)
	a = m.M
	e = o
	goto b
f:
	i = 9221120237041090560
	goto g
c:
	return
}
func Fn9902(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, r, E, f, F, d, h, n, g, s, G, t, u int32
	var o, i, H, I, J, K, e, v, p, w, x, j, q, c, k, y int32
	var z, A, L, N int32
	var l, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac float64
	B = m.G0
	b = B - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+96)) < 131073 {
		goto c
	}
	Fn8678(m, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 195 {
		goto i
	}
	if r != 67 {
		goto j
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Fn9500(m, l0, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	m.G0 = b + 2144
	return
a:
	return
j:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Fn10157(m, b+80, b+32, 1236784, 6360008)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn9881(m, l0, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
i:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	f = b + 64
	F = m.G0
	d = F - 32
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(f)))
	n = base.I32_trunc_sat_f64_u(ac)
	g = *(*int32)(unsafe.Add(a, uint32(h+n)))
	s = g + 6
	if uint32(s) < 8193 {
		goto k
	}
	G = Fn10019(m, s, 195)
	a = m.M
	e = G
e:
	*(*int32)(unsafe.Add(a, uint32(h+e))) = g
	if g < 1 {
		goto f
	}
	v = 2147483647
	if uint32(n) < uint32(v) {
		goto l
	}
	p = v
m:
	w = 2147483647
	if uint32(e) < uint32(w) {
		goto n
	}
	x = w
o:
	j = x
	q = p
p:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(h+4+q))))
	if uint32(c) < 97 {
		k = c
		goto b
	}
	if uint32(c) <= 122 {
		goto g
	}
	if uint32(c) < 224 {
		goto q
	}
	if c == 247 {
		k = c
		goto b
	}
	if c != 255 {
		goto g
	}
	S = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = T
	Fn9461(m, l0, d, 1)
	a = m.M
h:
	m.G0 = d + 32
	goto d
k:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+13)>>3))+uint32(_consts[50]))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[21]))))
	o = t * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	H = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[23])))
	if !(uint32(H) <= uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22]))) = i + u
		I = *(*int32)(unsafe.Add(a, _consts[24]))
		J = 195
		*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(i)>>4)))) = uint8(J)
		e = i
		goto e
	}
	K = Fn10019(m, u, 195)
	a = m.M
	e = K
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto h
l:
	p = n
	goto m
n:
	x = e
	goto o
b:
	*(*uint8)(unsafe.Add(a, uint32(h+j)+4)) = uint8(k)
	y = j + 1
	if y < j {
		goto r
	}
	z = y
s:
	A = q + 1
	if A < p+g {
		j = z
		q = A
		goto p
	}
	goto f
g:
	k = c + -32
	goto b
q:
	if c == 223 {
		goto t
	}
	if c != 181 {
		k = c
		goto b
	}
t:
	U = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = V
	Fn9461(m, l0, d+16, 1)
	a = m.M
	goto h
r:
	z = 2147483647
	goto s
}
func Fn9914(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, e, k, f, l, g, c, n, o int32
	var d, p, q, r, s, t, u, v, w, x, y, z, A int64
	h = m.G0
	b = h - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+96)) < 131073 {
		goto c
	}
	Fn8678(m, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 195 {
		goto d
	}
	if e != 67 {
		goto e
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn9621(m, l0, b+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 2144
	return
a:
	return
e:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn10157(m, b+80, b+32, 1236864, 6361016)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9881(m, l0, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	f = b + 64
	l = m.G0
	g = 16
	c = l - g
	m.G0 = c
	t = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	Fn9533(m, l0, c)
	a = m.M
	m.G0 = c + g
	goto b
	goto b
}
func Fn9918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, o, y, j, z, A, e, p, k, d, q, r, s int32
	var c, l, h, n, t, u, f, g, B, C int32
	var i, D, E, F, G, H, I, J, K, L, N, O, P int64
	var Q float64
	v = m.G0
	b = v - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+96)) < 131073 {
		goto d
	}
	Fn8678(m, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 195 {
		goto h
	}
	if o != 67 {
		goto i
	}
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn9619(m, l0, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	m.G0 = b + 2144
	return
a:
	return
i:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	Fn10157(m, b+80, b+32, 1236896, 6361304)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn9881(m, l0, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
h:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	j = b + 64
	z = 0
	A = m.G0
	e = A - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*float64)(unsafe.Add(a, uint32(j)))
	k = base.I32_trunc_sat_f64_u(Q)
	d = *(*int32)(unsafe.Add(a, uint32(p+k)))
	if d < 1 {
		f = z
		g = d
		goto b
	}
	q = 2147483647
	if uint32(k) < uint32(q) {
		goto j
	}
	r = q
k:
	s = r + p
	c = 0
l:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(s+4+c))))
	if uint32(l+-9) < 5 {
		goto c
	}
	if l == 32 {
		goto c
	}
	if l == 160 {
		goto c
	}
	if d <= c {
		f = c
		g = d
		goto b
	}
	h = d
m:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(s+3+h))))
	if uint32(n+-9) < 5 {
		goto f
	}
	if n == 160 {
		goto f
	}
	if n != 32 {
		f = c
		g = h
		goto b
	}
f:
	t = h + -1
	if c < t {
		h = t
		goto m
	}
	f = c
	g = c
b:
	H = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e))) = I
	Fn9529(m, l0, e, f, g)
	a = m.M
	m.G0 = e + 16
	goto e
j:
	r = k
	goto k
g:
	f = d
	g = d
	goto b
c:
	u = c + 1
	if d != u {
		c = u
		goto l
	}
	goto g
	goto g
}
func Fn9919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, p, F, f, j, e, q, G, r, s, k, g, H int32
	var I, J, K, d, t, l, u, v, n, h, c, w, x, y, o, z int32
	var A, B, L, N int32
	var i, O, P, Q, R, S, T, U, V, W, X int64
	var Y float64
	C = m.G0
	b = C - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 195 {
		goto f
	}
	if p != 67 {
		goto g
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Fn9499(m, l0, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	m.G0 = b + 2144
	return
a:
	return
g:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	Fn10157(m, b+80, b+32, 1236904, 6361376)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9881(m, l0, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
f:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(b+64)))
	j = base.I32_trunc_sat_f64_u(Y)
	e = *(*int32)(unsafe.Add(a, uint32(f+j)))
	q = e + 6
	if uint32(q) < 8193 {
		goto h
	}
	G = Fn10019(m, q, 195)
	a = m.M
	d = G
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(f+d))) = e
	if e < 1 {
		goto i
	}
	t = 2147483647
	if uint32(j) < uint32(t) {
		goto j
	}
	l = t
k:
	u = 2147483647
	if uint32(d) < uint32(u) {
		goto l
	}
	v = u
m:
	n = l
	h = v
n:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f+4+n))))
	if 90 < uint32(c) {
		goto o
	}
	if 64 < uint32(c) {
		goto p
	}
	w = c
q:
	o = w
e:
	*(*uint8)(unsafe.Add(a, uint32(f+h)+4)) = uint8(o)
	z = h + 1
	if z < h {
		goto r
	}
	A = z
s:
	B = n + 1
	if B < l+e {
		n = B
		h = A
		goto n
	}
i:
	goto c
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+13)>>3))+uint32(_consts[50]))))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[21]))))
	k = r * 12
	g = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	H = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	if !(uint32(H) <= uint32(g)) {
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22]))) = g + s
		I = *(*int32)(unsafe.Add(a, _consts[24]))
		J = 195
		*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(g)>>4)))) = uint8(J)
		d = g
		goto d
	}
	K = Fn10019(m, s, 195)
	a = m.M
	d = K
	goto d
j:
	l = j
	goto k
l:
	v = d
	goto m
o:
	if uint32(c) < 192 {
		o = c
		goto e
	}
	if c != 215 {
		goto t
	}
	x = c
u:
	if uint32(c) < 223 {
		goto v
	}
	y = c
w:
	o = y
	goto e
p:
	w = c + 32
	goto q
t:
	x = c + 32
	goto u
v:
	y = x
	goto w
r:
	A = 2147483647
	goto s
}
func Fn9935(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, d, i, e, j, k int32
	var c, l, n, o, p, q, r, s, t, u, v, w, x int64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+96)) < 131073 {
		goto c
	}
	Fn8678(m, b+96)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 195 {
		goto d
	}
	if d != 67 {
		goto e
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	Fn9501(m, l0, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	m.G0 = b + 2144
	return
a:
	return
e:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn10157(m, b+80, b+32, 1236920, 6362096)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9881(m, l0, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	e = b + 64
	q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto b
	goto b
}
func Fn9950(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, k, t, g, u, v, c, l, h, d, n, o, e int32
	var i, p, j, w, x int32
	var f, y, z, A, B, C, D, E, F, G, H, I, J int64
	var K float64
	q = m.G0
	b = q - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 195 {
		goto f
	}
	if k != 67 {
		goto g
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9547(m, l0, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.G0 = b + 2144
	return
a:
	return
g:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	Fn10157(m, b+80, b+32, 1237040, 6363176)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn9881(m, l0, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
f:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	g = b + 64
	u = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*float64)(unsafe.Add(a, uint32(g)))
	h = base.I32_trunc_sat_f64_u(K)
	d = *(*int32)(unsafe.Add(a, uint32(l+h)))
	if d < 1 {
		j = u
		goto d
	}
	n = 2147483647
	if uint32(h) < uint32(n) {
		goto h
	}
	o = n
i:
	e = 0
j:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(o+l+4+e))))
	if uint32(i+-9) < 5 {
		goto e
	}
	if i == 160 {
		goto e
	}
	if i != 32 {
		j = e
		goto d
	}
e:
	p = e + 1
	if d != p {
		e = p
		goto j
	}
	j = d
d:
	C = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	Fn9529(m, l0, c, j, d)
	a = m.M
	m.G0 = c + 16
	goto c
h:
	o = h
	goto i
}
func Fn9952(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, k, s, f, t, c, l, g, h, n, o, d, i int32
	var j, u, v int32
	var e, w, x, y, z, A, B, C, D, E, F, G, H int64
	var I float64
	p = m.G0
	b = p - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 195 {
		goto f
	}
	if k != 67 {
		goto g
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn9620(m, l0, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.G0 = b + 2144
	return
a:
	return
g:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn10157(m, b+80, b+32, 1237056, 6363320)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn9881(m, l0, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
f:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	f = b + 64
	t = m.G0
	c = t - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(f)))
	g = base.I32_trunc_sat_f64_u(I)
	h = *(*int32)(unsafe.Add(a, uint32(l+g)))
	if 1 <= h {
		goto h
	}
	j = h
d:
	A = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	Fn9529(m, l0, c, 0, j)
	a = m.M
	m.G0 = c + 16
	goto c
h:
	n = 2147483647
	if uint32(g) < uint32(n) {
		goto i
	}
	o = n
j:
	d = h
k:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(o+l+3+d))))
	if uint32(i+-9) < 5 {
		goto e
	}
	if i == 160 {
		goto e
	}
	if i != 32 {
		j = d
		goto d
	}
e:
	if 1 < d {
		d = d + -1
		goto k
	}
	j = 0
	goto d
i:
	o = g
	goto j
}
func Fn9974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, g, k, l, n, h, i, o, p, q, c, d, r, s int32
	var t, u, j int32
	a = l1
	if l0 == 0 {
		j = 1
		goto a
	}
	if 127 < uint32(a) {
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return 1
a:
	return j
b:
	e = *(*int32)(unsafe.Add(b, _consts[77]))
	if e != 0 {
		g = e
		goto c
	}
	f = 35128704
	*(*int32)(unsafe.Add(b, _consts[77])) = f
	g = f
c:
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	if k != 0 {
		goto d
	}
	if a&-128 == 57216 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[76])) = 25
f:
	j = -1
	goto a
d:
	if 2047 < uint32(a) {
		goto g
	}
	l = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(l)
	n = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(n)
	return 2
e:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return 1
g:
	if uint32(a) < 55296 {
		goto h
	}
	if a&-8192 != 57344 {
		goto i
	}
h:
	h = 63
	i = 128
	o = a&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(o)
	p = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(p)
	q = int32(uint32(a)>>6)&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(q)
	return 3
i:
	if !(1048575 < uint32(a+-65536)) {
		c = 63
		d = 128
		r = a&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(r)
		s = int32(uint32(a)>>18) | 240
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(s)
		t = int32(uint32(a)>>6)&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(t)
		u = int32(uint32(a)>>12)&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(u)
		return 4
	}
	*(*int32)(unsafe.Add(b, _consts[76])) = 25
	goto f
}
func Fn10003(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int64
	var d, e, c float64
	var f, g, h int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if b != 1 {
		c = *(*float64)(unsafe.Add(a, uint32(l0)))
		if b&-129 != 67 {
			if b != 4 {
				return base.B2i32(base.I32_trunc_sat_f64_u(c) != 0)
			}
			return base.F64_ne(c, float64(0))
		}
		f = 0
		g = *(*int32)(unsafe.Add(a, _consts[0]))
		h = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(c))))
		return base.B2i32(h != f)
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = float64(0)
	return base.F64_gt(d, e) | base.F64_lt(d, e)
}
func Fn10077(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	T = *(*int32)(unsafe.Add(a, _consts[48]))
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
	W = *(*int32)(unsafe.Add(a, _consts[78]))
	if W != 0 {
		goto l
	}
	Fn10067(m, j, s)
	a = m.M
b:
	if N == 0 {
		goto a
	}
	k = base.F64_convert_i32_u(N)
	x = 6
	ac = *(*int32)(unsafe.Add(a, _consts[78]))
	if ac != 0 {
		goto m
	}
	Fn10067(m, k, x)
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
	ai = *(*int32)(unsafe.Add(a, _consts[78]))
	if ai != 0 {
		goto o
	}
	Fn10067(m, f, b)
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
	X = *(*int32)(unsafe.Add(a, _consts[48]))
	if t < 1 {
		goto r
	}
	if !(uint32(t) < uint32(X)) {
	}
r:
	Y = 0
	u = *(*int32)(unsafe.Add(a, _consts[79]))
	v = *(*int32)(unsafe.Add(a, _consts[80]))
	if v == 16 {
		c = u << 4
		Z = 0
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = Z
		aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = s
		an = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
		*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))) = j
		*(*int32)(unsafe.Add(a, _consts[79])) = (u + 1) & 15
		Fn10067(m, an, aa)
		a = m.M
		goto b
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = v + 1
	w = (u + v) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[81]))) = ab
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[82]))) = s
	*(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[83]))) = j
	goto q
m:
	y = base.I32_trunc_sat_f64_s(k)
	if y != 0 {
		goto s
	}
t:
	goto a
s:
	ad = *(*int32)(unsafe.Add(a, _consts[48]))
	if y < 1 {
		goto u
	}
	if !(uint32(y) < uint32(ad)) {
	}
u:
	ae = 0
	z = *(*int32)(unsafe.Add(a, _consts[79]))
	A = *(*int32)(unsafe.Add(a, _consts[80]))
	if A == 16 {
		d = z << 4
		af = 0
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81]))) = af
		ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = x
		ao = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
		*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = k
		*(*int32)(unsafe.Add(a, _consts[79])) = (z + 1) & 15
		Fn10067(m, ao, ag)
		a = m.M
		goto a
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = A + 1
	B = (z + A) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[81]))) = ah
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[82]))) = x
	*(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[83]))) = k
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
	P = *(*int32)(unsafe.Add(a, _consts[48]))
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
	C = *(*int32)(unsafe.Add(a, _consts[79]))
	D = *(*int32)(unsafe.Add(a, _consts[80]))
	if D != 16 {
		goto y
	}
	e = C << 4
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82]))) = b
	ap = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[83]))) = f
	*(*int32)(unsafe.Add(a, _consts[79])) = (C + 1) & 15
	Fn10067(m, ap, al)
	a = m.M
	goto d
c:
	goto d
y:
	am = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = D + 1
	E = (C + D) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[81]))) = am
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[82]))) = b
	*(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[83]))) = f
	goto c
}
func Fn10103(m *base.Module, l0 int32) {
	a := m.M
	var c, e, G, f, H, I, J, g, r, K, L, s, N, t, O, b int32
	var h, P, u, v, Q, R, S, T, i, U, V, W, X, Y, j, w int32
	var k, x, y, l, Z, z, A, aa, ab, B, d, ac, ad, C, ae, af int32
	var ag, ah, n, ai, aj, ak, al, am, o, D, p, E, F, q int32
	var an, ao, ap, aq int64
	c = l0 << 9
	e = c + 512
	G = *(*int32)(unsafe.Add(a, _consts[84]))
	f = int32(uint32(c) >> 13)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+f))))
	switch H + -1 {
	case 0:
		goto g
	case 1:
		B = f
		goto d
	case 2:
		goto h
	default:
	}
a:
	return
d:
	d = B << 13
	ac = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(d) < uint32(ac) {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, _consts[61]))
	C = ad + int32(uint32(d)>>5)
	ap = *(*int64)(unsafe.Add(a, uint32(C)))
	aq = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if ap&(aq^-1)&1 == 0 {
		goto a
	}
i:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[24]))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(d)>>4)))))
	switch ag + -245 {
	case 0, 1, 4:
		goto b
	default:
	case 5:
		goto j
	}
	Fn10089(m, d)
	a = m.M
b:
	goto a
h:
	aa = *(*int32)(unsafe.Add(a, _consts[85]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+f*12)+8))
	B = ab
	goto d
g:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[85]))
	g = J + f*12
	r = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if K&8 == I {
		s = f
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	s = L
k:
	N = base.I32_rem_u_s(c-s<<13, r)
	t = c - N
	if uint32(e) <= uint32(t) {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[48]))
	b = t
	h = O
l:
	if uint32(b) < uint32(h) {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[61]))
	u = int32(uint32(b) >> 5)
	v = P + u&134217472 + u&224
	an = *(*int64)(unsafe.Add(a, uint32(v)))
	ao = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if an&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(ao^-1) == 0 {
		z = h
		goto n
	}
m:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[24]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(b)>>4)))))
	switch S + -245 {
	case 0, 1, 4:
		goto c
	default:
	case 5:
		goto o
	}
	Fn10089(m, b)
	a = m.M
c:
	Z = *(*int32)(unsafe.Add(a, _consts[48]))
	z = Z
n:
	A = b + r
	if uint32(A) < uint32(e) {
		b = A
		h = z
		goto l
	}
	goto a
o:
	T = *(*int32)(unsafe.Add(a, _consts[84]))
	i = int32(uint32(b) >> 13)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+i))))
	switch U + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		j = Q
	}
e:
	w = j + b
	if uint32(w) < uint32(e) {
		goto r
	}
	k = e
s:
	x = c - b
	if uint32(c) < uint32(x) {
		goto t
	}
	y = x
u:
	l = y&-8 + b
	if uint32(k) <= uint32(l) {
		goto c
	}
	Fn10068(m, l, int32(uint32(k-l)>>3))
	a = m.M
	goto c
q:
	X = *(*int32)(unsafe.Add(a, _consts[85]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+i*12)+8))
	j = Y << 13
	goto e
p:
	V = *(*int32)(unsafe.Add(a, _consts[85]))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V+i*12))))
	j = W
	goto e
r:
	k = w
	goto s
t:
	y = 0
	goto u
j:
	ah = *(*int32)(unsafe.Add(a, _consts[84]))
	n = int32(uint32(d) >> 13)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+n))))
	switch ai + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		o = ae
	}
f:
	D = o + d
	if uint32(D) < uint32(e) {
		goto x
	}
	p = e
y:
	E = c - d
	if uint32(c) < uint32(E) {
		goto z
	}
	F = E
A:
	q = F&-8 + d
	if uint32(p) <= uint32(q) {
		goto b
	}
	Fn10068(m, q, int32(uint32(p-q)>>3))
	a = m.M
	goto b
w:
	al = *(*int32)(unsafe.Add(a, _consts[85]))
	am = *(*int32)(unsafe.Add(a, uint32(al+n*12)+8))
	o = am << 13
	goto f
v:
	aj = *(*int32)(unsafe.Add(a, _consts[85]))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj+n*12))))
	o = ak
	goto f
x:
	p = D
	goto y
z:
	F = 0
	goto A
}
func Fn10130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, g, h, t, i, c, j, S, k, T, u, d, e, b, v, U int32
	var V, w, W, X, Y, Z, x, aa, ab, ac, ad, l, n, y, ae, af int32
	var z, A, B, C, D, E, o, p, F, ag, ah, G, H, I, J, K int32
	var L, q, r, N, ai, aj, O, P, Q, R, f int32
	var ak, al float64
	var am, an, ao, ap int64
	s = 1
	ak = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = base.I32_trunc_sat_f64_u(ak)
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.I32_trunc_sat_f64_u(al)
	if g == h {
		f = s
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	i = t + g
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	j = t + h
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if c != S {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != T {
		goto e
	}
	u = 4
	d = j + u
	e = i + u
	b = c << (uint(base.B2i32(k == 67)) % 32)
	if 8 < uint32(int32(int64(b)+int64(int32(-8)))) {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(e)))
	an = *(*int64)(unsafe.Add(a, uint32(d)))
	v = -8
	ao = *(*int64)(unsafe.Add(a, uint32(int32(int64(e)+int64(b))+v)))
	ap = *(*int64)(unsafe.Add(a, uint32(int32(int64(d)+int64(b))+v)))
	return base.B2i32(am == an) & base.B2i32(ao == ap)
b:
	return 0
a:
	return f
e:
	if k != 195 {
		goto g
	}
	if c != 0 {
		goto h
	}
	J = 1
i:
	return J
f:
	if b&-4 == 4 {
		U = *(*int32)(unsafe.Add(a, uint32(e)))
		V = *(*int32)(unsafe.Add(a, uint32(d)))
		w = -4
		W = *(*int32)(unsafe.Add(a, uint32(int32(int64(e)+int64(b))+w)))
		X = *(*int32)(unsafe.Add(a, uint32(int32(int64(d)+int64(b))+w)))
		return base.B2i32(U == V) & base.B2i32(W == X)
	}
	if 3 < uint32(b) {
		goto j
	}
	if b == 0 {
		f = s
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Y != Z {
		goto b
	}
	x = 1
	if b == x {
		f = x
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if aa != ab {
		f = 0
		goto a
	}
	if b == 2 {
		f = 1
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	return base.B2i32(ac == ad)
j:
	if b == 0 {
		goto k
	}
	l = e
	n = d
	y = b
l:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	z = ae - af
	if z != 0 {
		C = z
		goto m
	}
	A = 1
	B = y + -1
	if B != 0 {
		l = l + A
		n = n + A
		y = B
		goto l
	}
k:
	C = 0
m:
	return base.B2i32(C == 0)
g:
	if c != 0 {
		goto n
	}
	R = 1
o:
	f = R
	goto a
h:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	E = 4
	o = D + g + E
	p = D + h + E
	F = c
p:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ag != ah {
		goto q
	}
	G = 1
	H = F + -1
	if H == 0 {
		I = G
		goto c
	}
	o = o + G
	p = p + 2
	F = H
	goto p
c:
	J = I
	goto i
q:
	I = 0
	goto c
n:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = 4
	q = K + h + L
	r = K + g + L
	N = c
r:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ai != aj {
		goto s
	}
	O = 1
	P = N + -1
	if P == 0 {
		Q = O
		goto d
	}
	q = q + O
	r = r + 2
	N = P
	goto r
d:
	R = Q
	goto o
s:
	Q = 0
	goto d
}
func Fn10168(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, q, c, r, e, s, f, g, t, u, v, w, x int32
	var y, z, A, B, d, C, h, D, i, j, E, F, k, l int32
	var G, H, I, J, K, L, N, O, P, Q, R, S, T, U int64
	_ = v
	n = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 1
	p = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = p
	G = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = G
	H = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = H
	q = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = q
	c = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if c == n {
		goto a
	}
	r = 0
	e = *(*int32)(unsafe.Add(a, _consts[48]))
	if e == r {
		goto a
	}
	if uint32(c) < uint32(e) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	f = int32(uint32(c) >> 5)
	g = s + f&134217472 + f&224
	I = *(*int64)(unsafe.Add(a, uint32(g)))
	J = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if I&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(J^-1) == 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, _consts[60]))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(t+int32(uint32(c)>>9)))) = uint8(u)
a:
	v = 0
	K = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, _consts[88])) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, _consts[87])) = L
	w = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[89])) = w
	Fn9954(m, b, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if y != 0 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = O
e:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, _consts[86])) = A
	P = *(*int64)(unsafe.Add(a, _consts[87]))
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, _consts[87])) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = P
	R = *(*int64)(unsafe.Add(a, _consts[88]))
	S = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, _consts[88])) = S
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = R
	B = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, _consts[89])) = B
	d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if d == z {
		goto b
	}
	C = 0
	h = *(*int32)(unsafe.Add(a, _consts[48]))
	if h == C {
		goto b
	}
	if uint32(d) < uint32(h) {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[61]))
	i = int32(uint32(d) >> 5)
	j = D + i&134217472 + i&224
	T = *(*int64)(unsafe.Add(a, uint32(j)))
	U = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if T&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(U^-1) == 0 {
		goto b
	}
f:
	E = *(*int32)(unsafe.Add(a, _consts[60]))
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(E+int32(uint32(d)>>9)))) = uint8(F)
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if k != 0 {
		goto g
	}
	l = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = l
	m.G0 = b + 16
	return base.B2i32(k == 0)
d:
	return 0
g:
	l = 2
	goto h
}
func Fn10924(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn8549(m, l0, f, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn10926(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn8554(m, l0, f, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn11110(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn7143(m, l0, f, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn11111(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1238(m, l0, f, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn14254(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn8278(m, l0, f, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn14529(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1795(m, l0, f, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn14592(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1612(m, l0, f, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn14648(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn6830(m, l0, f, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn14659(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn8020(m, l0, f, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn14838(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn2224(m, l0, f, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn15205(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn6943(m, l0, f, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn15257(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn4871(m, l0, f, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn15605(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 192
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn7482(m, l0, f, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 192
	return
}
func Fn16360(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn4088(m, l0, f, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn16362(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn3377(m, l0, f, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn17403(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e int32
	var c, f, g, h, i, j, k, l, n, o, p int64
	d = m.G0
	a = d - 208
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	g = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	h = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	Fn4296(m, l0, a+128, a+112, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 208
	return
}
func Fn17953(m *base.Module, l0 float64, l1 int32) float64 {
	var a, c, f, g, h, i int64
	var b, j, k, d, l, n, o int32
	var e float64
	if base.F64_ne(l0, l0) != 0 {
		e = l0
		goto a
	}
	a = base.I64_reinterpret_f64(l0)
	if 9218868437227405312 <= uint64(a&9223372036854775807) {
		e = l0
		goto a
	}
	c = a & int64(-9223372036854775807-1)
	f = a << 1
	g = int64(uint64(f) >> 53)
	if g == 0 {
		goto b
	}
	b = base.I32_wrap_i64(g)
c:
	if l1 < 0 {
		goto d
	}
	if l1 <= 2046-b {
		goto e
	}
	return base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), l0)
f:
	return base.F64_reinterpret_i64(a - base.I64_extend_i32_u(d)<<52)
a:
	return e
b:
	b = 11 - base.I32_wrap_i64(base.I64_clz(f))
	goto c
d:
	k = 0
	d = k - l1
	if k-b < l1 {
		goto f
	}
	if -52-b <= l1 {
		goto g
	}
	return base.F64_reinterpret_i64(c)
e:
	j = b + l1
	if !(0 < j) {
		return base.F64_reinterpret_i64(a<<(uint(base.I64_extend_i32_u(l1))%64) | c)
	}
	if !(0 < b) {
		return base.F64_reinterpret_i64(a<<(uint(base.I64_extend_i32_u(1-b))%64)&4503599627370495 | base.I64_extend_i32_u(j)<<52 | c)
	}
	return base.F64_reinterpret_i64(base.I64_extend_i32_u(l1)<<52 + a)
g:
	if 0 < b {
		goto h
	}
	h = 0
i:
	l = 1 - (l1 + b)
	if d < l {
		goto j
	}
	n = l
k:
	o = n + -1
	i = 1
	e = base.F64_copysign(base.F64_reinterpret_i64(int64(uint64(int64(uint64(h|a&4503599627370495)>>(uint(base.I64_extend_i32_u(o))%64))+i)>>(uint(i)%64))&(base.I64_extend_i32_u(base.B2i32(base.I64_ctz(a) == base.I64_extend_i32_u(o&63)))^-1)), l0)
	goto a
h:
	h = 4503599627370496
	goto i
j:
	n = d
	goto k
}
