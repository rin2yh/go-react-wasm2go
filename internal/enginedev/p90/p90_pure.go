package p90

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p89"
	"math"
	"unsafe"
)

func Fn23(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o int32
	var p, q, r float64
	var d, s, t, u, e, v, w, x, f, y, z, A, g int64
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
	Fn1427(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn400(m, b+96, l1, b+80, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = q
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn400(m, b+96, l1, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn400(m, b+96, l1, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2176
		return
	}
a:
	return
}
func Fn102(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, d, c, k, e, l, n, o, p, q int32
	var r, s, t, f, u, v, w, x, y, z, A int64
	var B, C float64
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
	Fn1427(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	Fn1334(m, b+112, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	Fn1511(m, b+96, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = d + base.I32_trunc_sat_f64_u(B)
	C = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = C
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	if e != 0 {
		goto c
	}
	l = Fn3774(m, 188520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l)
	f = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn2020(m, b+64, b+48, 1072664, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if o != 0 {
		goto e
	}
	Fn3694(m, 42, 85048)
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
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(e)
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn1559(m, l0, b+16, 149152, b, 1397744, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = b + 2176
	return
}
func Fn106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, o, g, h, f, d, p, q, r, s, c, i int32
	var t, e, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J int64
	var K float64
	j = m.G0
	b = j - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+128)) < 131073 {
		goto b
	}
	Fn1427(m, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	Fn1334(m, b+112, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 2
	g = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[4]))))
	f = g * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	if uint32(p) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5]))) = d + h
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = 72
	*(*uint8)(unsafe.Add(a, uint32(q+int32(uint32(d)>>4)))) = uint8(r)
	c = d
e:
	i = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	e = t + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn3768(m, c, 0, b+48)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u != 0 {
		goto c
	}
	K = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(K) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
f:
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn3768(m, c, 1, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(c)
	v = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if v != 0 {
		goto g
	}
	Fn3694(m, 42, 85048)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	s = Fn3696(m, h, 72)
	a = m.M
	c = s
	goto e
c:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	goto f
g:
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn1559(m, b+64, b+16, 149152, b, 1394432, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2176
	return
}
func Fn114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, p, c, d, e int32
	var q, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	var E float64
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
	Fn1427(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681147665512136704
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(l1)
	Fn3723(m, l1)
	a = m.M
	Fn93(m, b+80, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	Fn94(m, b+80, l1, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn106(m, b+96, l1, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	E = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(E) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2160
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, e, f, g int32
	var r, s float64
	var d, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	Fn1427(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	n = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = 4681148765023764480
	Fn3723(m, l1)
	a = m.M
	Fn93(m, b+112, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn2464(m, b+96, b+64, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	A = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2176
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, p, c, d, e int32
	var q, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	var E float64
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
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681161959163297792
	Fn3723(m, l1)
	a = m.M
	Fn93(m, b+80, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	Fn94(m, b+80, l1, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn97(m, b+80, l1, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	E = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(E) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2144
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, p, c, d, e int32
	var q, r, s, t, u, v, w, x, y, z, A, B, C, D, E, F int64
	var G float64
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
	Fn1427(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681172954279575552
	Fn3723(m, l1)
	a = m.M
	Fn93(m, b+96, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	Fn94(m, b+96, l1, b+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn1347(m, b+112, l1, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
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
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	G = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(G) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	C = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
f:
	m.G0 = b + 2176
	return
a:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l, n, o int32
	var p, q, d, r, s, t, u, v, w, x, e int64
	var y float64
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
	Fn1427(m, b+96)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = 4681174603547017216
	Fn3723(m, l1)
	a = m.M
	Fn93(m, b+80, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	Fn94(m, b+80, l1, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = y
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn1345(m, b+64, l1, float64(4), b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
d:
	m.G0 = b + 2144
	return
a:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, p, c, d, e int32
	var q, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	var E float64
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
	Fn1427(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681183949395853312
	Fn3723(m, l1)
	a = m.M
	Fn93(m, b+80, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	Fn94(m, b+80, l1, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn105(m, b+96, l1, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	E = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(E) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2160
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D float64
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
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681199342558642176
	Fn3723(m, l1)
	a = m.M
	Fn93(m, b+80, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn96(m, b+80, l1, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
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
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(D) != 0) != 0 {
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
	m.G0 = b + 2144
	return
a:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, p, c, d, e int32
	var q, r, s, t, u, v, w, x, y, z, A, B int64
	var C float64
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
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681675980849283072
	Fn3723(m, l1)
	a = m.M
	Fn93(m, b+64, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn95(m, b+64, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn1344(m, b+80, l1, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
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
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	C = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(C) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2144
	return
a:
	return
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681146016244695040
	Fn3723(m, l1)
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
	Fn1344(m, b+80, l1, b+48, b+32)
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681147665512136704
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l1)
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+64, l1)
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681183949395853312
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+64, l1)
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
func Fn139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, p, c, d, e int32
	var q, r, s, t, u, v, w, x, y, z, A, B int64
	var C float64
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
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681675980849283072
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+64, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn95(m, b+64, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn1344(m, b+80, l1, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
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
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	C = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(C) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2144
	return
a:
	return
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681147665512136704
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+64, l1)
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681147665512136704
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+64, l1)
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681194394756317184
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+64, l1)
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
func Fn244(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, d, o, p, q, r int32
	var e float64
	var f, c, g, h, s, t, i int64
	j = m.G0
	b = j - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	d = n + l1
	e = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))))
	if f != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		goto c
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	g = 4687110591947472896
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1509(m, b+144, b+64, b+48, b+32, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	Fn3692(m, b)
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
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	q = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))) = uint8(q)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))) = i
	Fn3723(m, l1)
	a = m.M
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[17]))) = i
	m.G0 = b + 2208
	return
}
func Fn254(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q int32
	var r, d, s, t, u, e float64
	var h, v, f, i, w, x, y, z, A, B, g int64
	j = m.G0
	b = j - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+96)) < 131073 {
		goto b
	}
	Fn1427(m, b+96)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = r
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	Fn3806(m, b+64, b+32, 85736, 1518056)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+72))
	d = *(*float64)(unsafe.Add(a, uint32(b)+64))
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	s = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = s
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	t = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = t
	if i == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn1559(m, b+48, b+16, 85736, b, 1518128, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if base.I32_wrap_i64(f) != 7 {
		g = f
		e = d
		goto c
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		g = f
		e = d
		goto c
	}
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	u = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	g = B
	e = u
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2144
	return
a:
	return
d:
	Fn3694(m, 42, 85048)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn255(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l int32
	var n, o, p, q float64
	var d, r, s, e, t, u, v, w, x int64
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
	Fn1427(m, b+96)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn3806(m, b+64, b+32, 85744, 1518200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+64))
	s = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	p = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = q
	if e != 0 {
		goto c
	}
	Fn3694(m, 42, 85048)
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
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1559(m, b+48, b+16, 85744, b, 1518272, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.G0 = b + 2144
	return
}
func Fn272(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l int32
	var d, n, o, p, q, r, s, t int64
	var u, v float64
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
	Fn1427(m, b+96)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	u = *(*float64)(unsafe.Add(a, uint32(c)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	n = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	Fn3806(m, b+64, b+48, 85744, 1104992)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j != 7 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+64))
	if base.I32_trunc_sat_f64_u(v) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 2144
	return
a:
	return
c:
	o = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	Fn3806(m, b+80, b+32, 90680, 1105064)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn2475(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn293(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, f, n, g, c, o, p, h, q, r int32
	var s, t, u float64
	var v, e, i, w, x, y int64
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
	Fn1427(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	f = d + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))))
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g = 5
	Fn1511(m, l0, g)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(n)
	o = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(o)
	p = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+19)) = uint16(p)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = s
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if h != 0 {
		goto c
	}
	q = Fn3774(m, 147040)
	a = m.M
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(q)
	w = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn2020(m, b+32, b+16, 1064744, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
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
func Fn384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, c, d, e, o int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var f int64
	var F float64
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
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	j = Fn3786(m, b+64, 46760, 5)
	a = m.M
	if j != 0 {
		goto e
	}
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	k = Fn3786(m, b+48, 154544, 6)
	a = m.M
	if k == 0 {
		goto f
	}
e:
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn380(m, b+80, l1, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto g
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
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(F) != 0) != 0 {
		e = c
		goto h
	}
d:
	e = b
h:
	z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
a:
	m.G0 = b + 2144
	return
c:
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto i
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto a
g:
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto a
i:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto a
}
func Fn397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, c, d, e int32
	var f, o, p, q, r, s, t, u, v, w, x, y, z, A, B int64
	var C float64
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
	Fn1427(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn3806(m, b+96, b+64, 86568, 1145528)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	k = Fn3786(m, b+48, 137904, 8)
	a = m.M
	if k == 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn374(m, b+80, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto f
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
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	C = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(C) != 0) != 0 {
		e = c
		goto g
	}
c:
	e = b
g:
	y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
h:
	m.G0 = b + 2160
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	goto e
f:
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto h
}
func Fn416(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+80)) < 131073 {
		goto b
	}
	Fn1427(m, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = t
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	p = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	Fn3806(m, b+48, b+16, 91560, 1589552)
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
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	u = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	Fn3806(m, b+32, b, 176192, 1589624)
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
func Fn489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, c, e, p, q, r int32
	var f, g, d, s, h, t, u, v, w, i int64
	var x, j, y float64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+80)) < 131073 {
		goto b
	}
	Fn1427(m, b+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	c = o + l1
	x = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = x
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(e) & 255
	g = 7
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if d != g {
		goto c
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		h = g
		goto d
	}
c:
	y = *(*float64)(unsafe.Add(a, uint32(c)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = y
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+944)))
	h = s
d:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	if e&255 == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn1559(m, b+32, b+16, 85904, b, 1158992, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+960)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(c)+952)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+928)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(c)+920)) = j
	if uint32(base.I32_wrap_i64(d)) < 3 {
		goto f
	}
	Fn3723(m, l1)
	a = m.M
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2128
	return
a:
	return
e:
	Fn3694(m, 42, 85048)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, p int32
	var d, q, r, s, t, e, u, v, w, x, y, z, f int64
	var A, B float64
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
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = A
	if d == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn1559(m, b+64, b+48, 171216, b+32, 1275992, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = B
	if e == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1559(m, b+64, b+16, 171232, b, 1276064, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2144
	return
a:
	return
d:
	Fn3694(m, 42, 85048)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn3694(m, 42, 85048)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto f
}
func Fn696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, l int32
	var n, o, p, q, r, s, t, u, d, v, w, x, y, z, A, B int64
	var e int64
	var C float64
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
	Fn1427(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn695(m, b+128, l1, b+96, b+80, b+64, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	C = *(*float64)(unsafe.Add(a, uint32(c)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = C
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	y = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn2466(m, b+112, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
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
func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, c, d, e int32
	var p, q float64
	var g, r, s, t, u, v, w, x, y, z, A, B, C, D int64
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
	Fn1427(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	Fn3806(m, b+96, b+64, 92360, 1147472)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn2475(m, b+80, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2176
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, g, h, d, i, j, k int32
	var l, n, o, p, q, c, r, s, t, u, v, w int64
	var x float64
	e = m.G0
	a = e - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(f-(a+160)) < 131073 {
		goto b
	}
	Fn1427(m, a+160)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	d = h + l1
	l = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = l
	x = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = x
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = o
	Fn3806(m, a+128, a+80, 96368, 1471184)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = q
	Fn3806(m, a+112, a+64, 96528, 1471256)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	r = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	Fn2469(m, l0, a+48, a+32, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 2208
		return
	}
a:
	return
}
func Fn712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, p, g, q, r, d, e, f int32
	var h, i, c, j, s, t, u, v, w, x, y, z, A, B, C int64
	var D, E float64
	k = m.G0
	b = k - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+176)) < 131073 {
		goto b
	}
	Fn1427(m, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	h = 4680706761349398528
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	Fn1978(m, b+160, b+80, 492411378)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	g = p + l1
	D = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = D
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn2464(m, b+128, b+64, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	E = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(E) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn718(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l int32
	var d, n, o, p, q, r, s, t int64
	var u, v float64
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
	Fn1427(m, b+96)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	u = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	n = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	Fn3806(m, b+64, b+48, 85744, 1122992)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j != 7 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+64))
	if base.I32_trunc_sat_f64_u(v) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 2144
	return
a:
	return
c:
	o = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	Fn3806(m, b+80, b+32, 90680, 1123064)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn2475(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn732(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, d, y, j, k, l, n, o, p, z int32
	var f, A, B int64
	var g, C, c, q, h, r, e, s, i, t float64
	u = m.G0
	b = u - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+48)) < 131073 {
		goto a
	}
	Fn1427(m, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	d = x + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1104)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	g = *(*float64)(unsafe.Add(a, uint32(d)+1096))
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = g
	if f == 1 {
		c = g
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn1523(m, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+16))
	c = C
c:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
e:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1104)) = uint8(l)
	n = k << (uint(l) % 32)
	e = base.F64_convert_i32_s(n)
	*(*float64)(unsafe.Add(a, uint32(d)+1096)) = e
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		p = n
		goto f
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		o = 0
		goto g
	}
	s = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), s)), e)
	if base.F64_lt(i, float64(0)) != 0 {
		goto h
	}
	t = i
i:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
g:
	p = o
f:
	if p&62914560 != 0 {
		goto j
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1104)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(d)+1096)) = 4706261610602168320
j:
	m.G0 = b + 2096
	return
b:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		j = 0
		goto k
	}
	q = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), q)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto l
	}
	r = h
m:
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
k:
	k = j
	goto e
l:
	r = base.F64_add(h, q)
	goto m
h:
	t = base.F64_add(i, s)
	goto i
}
func Fn742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, e, f, g int32
	var q, r, s float64
	var d, h, i, t, u, v, w, x, y, z, A, B, C int64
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
	Fn1427(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = q
	r = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn2464(m, b+96, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
f:
	m.G0 = b + 2192
	return
b:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn745(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var n, o, p, q, c, d, r, s, t, u, v, w, e int64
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
	Fn1427(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn3806(m, b+128, b+64, 84560, 1336688)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn3806(m, b+112, b+48, 84576, 1336760)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	d = 4685319487505825792
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	Fn2464(m, b+80, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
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
func Fn751(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, i, j, k, l int32
	var c, n, o, p, q, d, e, r, s, t, u, v, w int64
	var x float64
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
	Fn1427(m, a+144)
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
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if i != 7 {
		goto c
	}
	x = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(x) != 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(b, _consts[32]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	o = *(*int64)(unsafe.Add(b, _consts[31]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	Fn3806(m, a+128, a+64, 84560, 1361240)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q
	Fn3806(m, a+112, a+48, 84576, 1361312)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	e = 4685425315499999232
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	*(*int64)(unsafe.Add(b, uint32(a))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	r = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	Fn2464(m, a+80, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	v = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = w
	m.G0 = a + 2192
	return
a:
	return
}
func Fn793(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var n, o, p, q, c, d, r, s, t, u, v, w, e int64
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
	Fn1427(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn3806(m, b+128, b+64, 84560, 1165760)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn3806(m, b+112, b+48, 84576, 1165832)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	d = 4684324429482688512
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	Fn2464(m, b+80, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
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
func Fn819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var n, o, p, q, c, d, r, s, t, u, v, w, x, y, e int64
	f = m.G0
	b = f - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn3806(m, b+144, b+80, 84560, 1370672)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn3806(m, b+128, b+64, 84576, 1370744)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	d = 4685542963244171264
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn2469(m, b+96, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
d:
	m.G0 = b + 2208
	return
a:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn826(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var n, o, p, q, c, d, r, s, t, u, v, w, e int64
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
	Fn1427(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn3806(m, b+128, b+64, 84560, 1252808)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn3806(m, b+112, b+48, 84576, 1252880)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	d = 4684832128976814080
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	Fn2464(m, b+80, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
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
func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+112)) < 131073 {
		goto a
	}
	Fn1427(m, b+112)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[4]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	if uint32(w) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5]))) = d + j
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = 37
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(d)>>4)))) = uint8(y)
	c = d
d:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(A+c))) = l1
	k = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	l = B + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(C+c)+4)) = 1
	g = h + c
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = I
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto e
	}
	Fn3723(m, c)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	n = h + D
	K = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	J = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = J
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[36]))
	o = Fn3674(m, E, 6)
	a = m.M
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	p = o + G
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1047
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
	Fn2464(m, b+48, b+32, b+16, b)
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
	z = Fn3696(m, j, 37)
	a = m.M
	c = z
	goto d
}
func Fn848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D float64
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
	Fn1427(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn842(m, b+128, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	Fn3806(m, b+112, b+80, 87704, 1093040)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn2464(m, b+96, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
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
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(D) != 0) != 0 {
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
	m.G0 = b + 2192
	return
a:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D, E int64
	var F float64
	f = m.G0
	b = f - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn842(m, b+144, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	Fn3806(m, b+128, b+96, 93296, 1114496)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn2469(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(F) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	B = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
f:
	m.G0 = b + 2208
	return
a:
	return
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto f
}
func Fn860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D, E int64
	var F float64
	f = m.G0
	b = f - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn842(m, b+144, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	Fn3806(m, b+128, b+96, 93456, 1115000)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn2469(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(F) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	B = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
f:
	m.G0 = b + 2208
	return
a:
	return
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto f
}
func Fn861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D, E int64
	var F float64
	f = m.G0
	b = f - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn842(m, b+144, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	Fn3806(m, b+128, b+96, 93480, 1115144)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn2469(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(F) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	B = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
f:
	m.G0 = b + 2208
	return
a:
	return
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto f
}
func Fn863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D float64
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
	Fn1427(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn842(m, b+128, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	Fn3806(m, b+112, b+80, 93624, 1115576)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn2464(m, b+96, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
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
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(D) != 0) != 0 {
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
	m.G0 = b + 2192
	return
a:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D, E, F, G int64
	var H float64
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
	Fn1427(m, b+176)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn842(m, b+160, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	Fn3806(m, b+144, b+112, 93664, 1115864)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	Fn3633(m, b+128, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(H) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto f
}
func Fn868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D, E int64
	var F float64
	f = m.G0
	b = f - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn842(m, b+144, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	Fn3806(m, b+128, b+96, 93960, 1116584)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn2469(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(F) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	B = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
f:
	m.G0 = b + 2208
	return
a:
	return
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto f
}
func Fn869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D, E int64
	var F float64
	f = m.G0
	b = f - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+160)) < 131073 {
		goto b
	}
	Fn1427(m, b+160)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn842(m, b+144, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	Fn3806(m, b+128, b+96, 93976, 1116728)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn2469(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(F) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	B = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
f:
	m.G0 = b + 2208
	return
a:
	return
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto f
}
func Fn870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D, E, F, G int64
	var H float64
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
	Fn1427(m, b+176)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn842(m, b+160, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	Fn3806(m, b+144, b+112, 94000, 1116872)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	Fn3633(m, b+128, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(H) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto f
}
func Fn871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D float64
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
	Fn1427(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn842(m, b+128, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	Fn3806(m, b+112, b+80, 94016, 1117016)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn2464(m, b+96, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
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
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(D) != 0) != 0 {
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
	m.G0 = b + 2192
	return
a:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D float64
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
	Fn1427(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn842(m, b+128, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	Fn3806(m, b+112, b+80, 94032, 1117160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn2464(m, b+96, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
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
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(D) != 0) != 0 {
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
	m.G0 = b + 2192
	return
a:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D, E, F, G int64
	var H float64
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
	Fn1427(m, b+176)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn842(m, b+160, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	Fn3806(m, b+144, b+112, 94048, 1117304)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	Fn3633(m, b+128, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(H) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto f
}
func Fn875(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, d, e, f int32
	var c, g, h, o, p, q, r, s, t, u, v int64
	var w float64
	i = m.G0
	b = i - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+176)) < 131073 {
		goto a
	}
	Fn1427(m, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	g = 4680655634058706944
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	Fn1509(m, b+160, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+160))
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
	m.G0 = b + 2224
	return
b:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, e, f, g int32
	var q, r, s float64
	var d, h, i, t, u, v, w, x, y, z, A, B, C int64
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
	Fn1427(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = q
	r = *(*float64)(unsafe.Add(a, uint32(c)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+656)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn2464(m, b+96, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
f:
	m.G0 = b + 2192
	return
b:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n int32
	var o, p, c, q, r, s, t, u, v, w, x, d int64
	var e, f float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto c
	}
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	Fn1188(m, b+80, l1, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 1 < uint64(c+-1) {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+80))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) == 1 {
		goto d
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto f
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
g:
	m.G0 = b + 2144
	return
a:
	return
d:
	s = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn2498(m, b+64, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	if c == 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	k = Fn3680(m, b+32)
	a = m.M
	if k == 0 {
		goto b
	}
	goto d
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	goto g
}
func Fn919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, j, k, c, d, e int32
	var l, n, o, p, q, r, s, t, u, v, w, x, y, z, A, B int64
	var C, D int64
	var E float64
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
	Fn1427(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	Fn3806(m, b+128, b+96, 207432, 1488968)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn2469(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	E = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(E) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2192
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, e, f, g int32
	var r, s float64
	var d, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	Fn1427(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	n = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = 4681148765023764480
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+112, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn2464(m, b+96, b+64, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	A = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2176
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D float64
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
	Fn1427(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681199342558642176
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+80, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn96(m, b+96, l1, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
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
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(D) != 0) != 0 {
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
a:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto b
	}
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681146016244695040
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+64, l1)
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
	Fn1344(m, b+80, l1, b+48, b+32)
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
func Fn937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, e, f, g int32
	var r, s float64
	var d, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	Fn1427(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	n = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = 4681148765023764480
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+112, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn2464(m, b+96, b+64, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	A = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2176
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn1427(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681197143535386624
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l1)
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn914(m, b+64, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn3806(m, b+48, b+32, 149152, 1416824)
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
func Fn940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D float64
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
	Fn1427(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681199342558642176
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+80, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1338(m, b+96, l1, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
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
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(D) != 0) != 0 {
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
a:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn1427(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681171854767947776
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l1)
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn914(m, b+64, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn3806(m, b+48, b+32, 149152, 1418264)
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
	var i, b, j, k, l, c, n, o, p, q, e, f, g int32
	var r, s float64
	var d, h, t, u, v, w, x, y, z, A, B, C, D int64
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
	Fn1427(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	n = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = 4681148765023764480
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+112, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn2464(m, b+96, b+64, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	A = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2176
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D float64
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
	Fn1427(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(l1)
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681199342558642176
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+80, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1338(m, b+96, l1, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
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
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(D) != 0) != 0 {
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
a:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn1024(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, g, c, n, o, h, p, q, r, s, d, e, f int32
	var t, u float64
	var i, v, w, x, y, z, A, B, C, D, E, F, G, H int64
	j = m.G0
	b = j - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+128)) < 131073 {
		goto b
	}
	Fn1427(m, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	Fn1511(m, b+112, 2)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*float64)(unsafe.Add(a, uint32(b)+112))
	c = g + base.I32_trunc_sat_f64_u(t)
	n = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	if h != 0 {
		goto d
	}
	p = Fn3774(m, 91576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn2020(m, b+80, b+64, 1055528, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn1871(m, b+80, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 0 {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(u) != 0) != 0 {
		f = d
		goto g
	}
c:
	f = b
g:
	E = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
h:
	m.G0 = b + 2176
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto e
f:
	G = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto h
}
func Fn1027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, c, d, e int32
	var p, q float64
	var g, r, s, t, u, v, w, x, y, z, A, B, C, D int64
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
	Fn1427(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(f)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	Fn3806(m, b+96, b+64, 92360, 1124000)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn2475(m, b+80, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2176
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn1028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, A, B, k, l, n, g, e, C, D, E, F, c, G, f int32
	var o, p, H, q, I, r, s, J, d, K, t, u, L, N, v, O int32
	var w, P, h, i, j int32
	var x, y, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa float64
	z = m.G0
	b = z - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+48)) < 131073 {
		goto a
	}
	Fn1427(m, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[4]))))
	g = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	C = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	if uint32(C) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))) = e + n
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = 37
	*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(e)>>4)))) = uint8(E)
	c = e
e:
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(G+c))) = l1
	f = c + 32
	o = 0
f:
	p = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	q = H + f
	*(*uint8)(unsafe.Add(a, uint32(q+-16))) = uint8(p)
	x = 0
	*(*int64)(unsafe.Add(a, uint32(q+-24))) = x
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	r = I + f
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = x
	s = o + 2
	if 2 != s {
		f = f + 32
		o = s
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(J+c)+4)) = 2
	d = k + c
	Y = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = Y
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto g
	}
	Fn3723(m, c)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	t = k + K
	Z = *(*float64)(unsafe.Add(a, uint32(t)+136))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+144)))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = Z
	if uint32(u) < 3 {
		goto h
	}
	Fn3723(m, c)
	a = m.M
h:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[36]))
	v = Fn3674(m, L, 6)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	w = v + O
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 167
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(v)
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto i
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto b
	}
	if i&2147483519 == 67 {
		goto b
	}
	aa = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aa) != 0) != 0 {
		j = h
		goto j
	}
b:
	j = b
j:
	U = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
k:
	m.G0 = b + 2096
	return
c:
	return
d:
	F = Fn3696(m, n, 37)
	a = m.M
	c = F
	goto e
i:
	W = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto k
}
func Fn1044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, d, e, f int32
	var o, p, q, r, c, s, t, u, v, w, x, y, z, A, B, C int64
	var D int64
	var E float64
	g = m.G0
	b = g - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+176)) < 131073 {
		goto b
	}
	Fn1427(m, b+176)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	Fn3806(m, b+160, b+96, 86600, 1359080)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	Fn3806(m, b+144, b+80, 86584, 1359152)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn2464(m, b+128, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	E = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(E) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	A = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn1054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l, n int32
	var o float64
	var d, p, q, r, s, t, u, v, w, x, y, z, e int64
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
	Fn1427(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = o
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	Fn3806(m, b+112, b+64, 96520, 1138688)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	Fn3806(m, b+96, b+48, 96376, 1138760)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn2464(m, b+80, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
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
func Fn1065(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, e, K, L, N, O, i, j, h, f, P, Q, R, S, b, T int32
	var g, k, l, U, n, V, o, p, W, c, X, d, q, Y, r, s int32
	var Z, t, aa, u, v, ab, w, ac, x, y, ad, z, ae, A, B, af int32
	var C, ag, D, E, ah, F, ai, G int32
	var H, I int64
	var aj float64
	J = m.G0
	e = J - 2048
	m.G0 = e
	if 33030144 <= uint32(e) {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-e) < 131073 {
		goto a
	}
	Fn1427(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
a:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	O = 12
	i = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[4]))))
	h = i * O
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	if uint32(P) <= uint32(f) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5]))) = f + j
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	R = 37
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(f)>>4)))) = uint8(R)
	b = f
d:
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(T+b))) = l1
	g = b + 32
	k = 0
e:
	l = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	n = U + g
	*(*uint8)(unsafe.Add(a, uint32(n+-16))) = uint8(l)
	H = 0
	*(*int64)(unsafe.Add(a, uint32(n+-24))) = H
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	o = V + g
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(o+-8))) = H
	p = k + 2
	if 6 != p {
		g = g + 32
		k = p
		goto e
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(W+b)+4)) = 6
	c = N + b
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aj
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto f
	}
	Fn3723(m, b)
	a = m.M
f:
	X = 0
	d = *(*int32)(unsafe.Add(a, _consts[36]))
	q = Fn3674(m, X, 6)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	r = q + Y
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(r))) = d + 553
	s = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(q)
	Fn3723(m, b)
	a = m.M
	Z = 0
	t = Fn3674(m, Z, s)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	u = t + aa
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(u))) = d + 554
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(t)
	Fn3723(m, b)
	a = m.M
	ab = 0
	w = Fn3674(m, ab, v)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	x = w + ac
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(x))) = d + 555
	y = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(w)
	Fn3723(m, b)
	a = m.M
	ad = 0
	z = Fn3674(m, ad, y)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	A = z + ae
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(A))) = d + 556
	B = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(z)
	Fn3723(m, b)
	a = m.M
	af = 0
	C = Fn3674(m, af, B)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	D = C + ag
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(D))) = d + 562
	E = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = base.F64_convert_i32_u(C)
	Fn3723(m, b)
	a = m.M
	ah = 0
	F = Fn3674(m, ah, E)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	G = F + ai
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(G))) = d + 563
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(F)
	m.G0 = e + 2048
	return
b:
	return
c:
	S = Fn3696(m, j, 37)
	a = m.M
	b = S
	goto d
}
func Fn1076(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var n, o, p, q, c, d, r, s, t, u, v, w, e int64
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
	Fn1427(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn3806(m, b+128, b+64, 84560, 1253096)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn3806(m, b+112, b+48, 84576, 1253168)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	d = 4684840650191929344
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	Fn2464(m, b+80, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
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
func Fn1115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, p int32
	var d, q, r, s, t, e, u, v, w, x, y, z, f int64
	var A, B float64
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
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = A
	if d == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn1559(m, b+64, b+48, 171216, b+32, 1511288, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = B
	if e == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1559(m, b+64, b+16, 171232, b, 1511360, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2144
	return
a:
	return
d:
	Fn3694(m, 42, 85048)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn3694(m, 42, 85048)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto f
}
func Fn1125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, d, n, o int32
	var p, q float64
	var c, e, f, g, r, s, t, u, h int64
	i = m.G0
	b = i - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+144)) < 131073 {
		goto a
	}
	Fn1427(m, b+144)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	d = l + l1
	p = *(*float64)(unsafe.Add(a, uint32(d)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = p
	q = *(*float64)(unsafe.Add(a, uint32(d)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = q
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn2469(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
d:
	m.G0 = b + 2192
	return
b:
	return
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto d
}
func Fn1146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, g, r, h, s, t, d, e, f int32
	var c, i, j, k, u, v, w, x, y, z, A, B, C int64
	var D float64
	l = m.G0
	b = l - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+144)) < 131073 {
		goto a
	}
	Fn1427(m, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[36]))
	g = Fn3674(m, p, 6)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	h = g + r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1121
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(g)
	c = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	i = 4679805711570436096
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn1862(m, b+112, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	D = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(D) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
f:
	m.G0 = b + 2192
	return
b:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn1148(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var n, o, p, q, c, d, r, s, t, u, v, w, e int64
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
	Fn1427(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn3806(m, b+128, b+64, 84560, 1359296)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn3806(m, b+112, b+48, 84576, 1359368)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	d = 4685407723313954816
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	Fn2464(m, b+80, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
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
func Fn1155(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, e, n, o, p, q int32
	var r float64
	var f, g, c, d, h, s, t, u, v, w int64
	i = m.G0
	b = i - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+176)) < 131073 {
		goto b
	}
	Fn1427(m, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	e = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(e)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = r
	f = 4625759767262920704
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	d = 7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn1151(m, l0, l1, b+80, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto c
	}
	Fn3694(m, 42, 85048)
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
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn1559(m, b+96, b+16, 147208, b, 1588328, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = b + 2224
	return
}
func Fn1171(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o int32
	var p, q, r float64
	var s, t, d, u, v, e, f int64
	g = m.G0
	b = g - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+48)) < 131073 {
		goto c
	}
	Fn1427(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	if k != 7 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	if base.I32_trunc_sat_f64_u(p) != 0 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	Fn3806(m, b+32, b+16, 88496, 1592576)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if d == 0 {
		goto f
	}
	if d != 7 {
		goto d
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.I32_trunc_sat_f64_u(q) != 0 {
		goto d
	}
f:
	n = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = 0
e:
	Fn3723(m, l1)
	a = m.M
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2096
	return
a:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn3806(m, b+32, b, 88496, 1592648)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+32))
	e = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = uint8(e)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = r
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto b
	}
	goto e
	goto e
}
func Fn1172(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+64)) < 131073 {
		goto b
	}
	Fn1427(m, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn418(m, b+48, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+48))
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d = 2
	Fn1511(m, l0, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = e + base.I32_trunc_sat_f64_u(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = p
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	if f != 0 {
		goto c
	}
	l = Fn3774(m, 217480)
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
	Fn2020(m, b+48, b+16, 1084184, b)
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
func Fn1178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n int32
	var c, o, p, d, q, r, s, t, u, v, w, x, y, z, e int64
	var f float64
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
	Fn1427(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	Fn3806(m, b+64, b+48, 149152, 1313144)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	d = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	f = *(*float64)(unsafe.Add(a, uint32(b)+64))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = f
	if base.I32_wrap_i64(d) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(f) == 0 {
		goto d
	}
c:
	q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn3806(m, b+80, b+32, 160728, 1313216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
d:
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1177(m, b+64, l1, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2176
	return
a:
	return
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto f
}
func Fn1197(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, d, e, f int32
	var c, g, h, o, p, q, r, s, t, u, v int64
	var w float64
	i = m.G0
	b = i - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+176)) < 131073 {
		goto a
	}
	Fn1427(m, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	g = 4680655634058706944
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	Fn1509(m, b+160, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+160))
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
	m.G0 = b + 2224
	return
b:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn1211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, d, e, f int32
	var p, q, r float64
	var g, h, s, t, u, v, w, x, y, z, A, B, C, D int64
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
	Fn1427(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	q = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn1207(m, b+80, b, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	A = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2176
	return
b:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn1216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, c, o, p int32
	var d, e, q, r, f, s, t, g int64
	var u float64
	h = m.G0
	b = h - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+80)) < 131073 {
		goto b
	}
	Fn1427(m, b+80)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1978(m, b+64, b+16, -199021106)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn3806(m, b+32, b, 141552, 1355624)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+32))
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	f = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = u
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto c
	}
	Fn3723(m, l1)
	a = m.M
c:
	Fn1217(m, b+32, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
e:
	m.G0 = b + 2128
	return
a:
	return
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto e
}
func Fn1262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, c, d, e int32
	var p, q float64
	var g, r, s, t, u, v, w, x, y, z, A, B, C, D int64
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
	Fn1427(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	Fn3806(m, b+96, b+64, 92360, 1147400)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn2475(m, b+80, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2176
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn1264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, p int32
	var d, q, r, s, t, e, u, v, w, x, y, z, f int64
	var A, B float64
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
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = A
	if d == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn1559(m, b+64, b+48, 171216, b+32, 1448792, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = B
	if e == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1559(m, b+64, b+16, 171232, b, 1448864, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
f:
	m.G0 = b + 2144
	return
a:
	return
d:
	Fn3694(m, 42, 85048)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn3694(m, 42, 85048)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto f
}
func Fn1284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l, n int32
	var o float64
	var d, p, q, r, s, t, u, v, w, x, e int64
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
	Fn1427(m, b+128)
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
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	Fn3806(m, b+96, b+48, 176328, 1321424)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn3806(m, b+80, b+32, 141456, 1321496)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn2475(m, b+64, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
d:
	m.G0 = b + 2176
	return
a:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn1322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, A, h, i, g, d, B, C, D, E, c, F, e int32
	var j, k, G, l, H, n, o, I, f, J, K, L, p, N, q, O int32
	var r, s, t, u, v, P, Q, R, w int64
	var S, T, U float64
	x = m.G0
	b = x - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+64)) < 131073 {
		goto b
	}
	Fn1427(m, b+64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[4]))))
	g = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	if uint32(B) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))) = d + i
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = 37
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(D)
	c = d
e:
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(F+c))) = l1
	e = c + 32
	j = 0
f:
	k = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	l = G + e
	*(*uint8)(unsafe.Add(a, uint32(l+-16))) = uint8(k)
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l+-24))) = r
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	n = H + e
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(n+-8))) = r
	o = j + 2
	if 2 != o {
		e = e + 32
		j = o
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(I+c)+4)) = 2
	f = A + c
	S = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = S
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto g
	}
	Fn3723(m, c)
	a = m.M
g:
	T = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = T
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto h
	}
	Fn3723(m, c)
	a = m.M
h:
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if u == 0 {
		goto i
	}
	if u != 7 {
		goto c
	}
	U = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(U) != 0 {
		goto c
	}
i:
	Fn3694(m, 42, 87936)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	E = Fn3696(m, i, 37)
	a = m.M
	c = E
	goto e
c:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[36]))
	p = Fn3674(m, K, 6)
	a = m.M
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	q = p + N
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 937
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(p)
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn2491(m, b+32, b+16, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2112
	return
}
func Fn1354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D float64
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
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681172954279575552
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+80, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1347(m, b+80, l1, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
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
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(D) != 0) != 0 {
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
	m.G0 = b + 2144
	return
a:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn1355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+80)) < 131073 {
		goto b
	}
	Fn1427(m, b+80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = 4681174603547017216
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+64, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = o
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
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
	Fn1345(m, b+48, l1, float64(4), b+32, b+16, b)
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
func Fn1359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+80)) < 131073 {
		goto b
	}
	Fn1427(m, b+80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = 4681161959163297792
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+64, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = o
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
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
	Fn1339(m, b+48, l1, float64(2048), b+32, b+16, b)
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
func Fn1360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D float64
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
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681172954279575552
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+80, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1348(m, b+80, l1, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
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
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(D) != 0) != 0 {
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
	m.G0 = b + 2144
	return
a:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn1361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o, p, d, e, f int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E int64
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
	Fn1427(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	l = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = 4681174603547017216
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+96, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn1339(m, b+80, l1, float64(4), b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	B = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
f:
	m.G0 = b + 2160
	return
a:
	return
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto f
}
func Fn1362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o, p, d, e, f int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E int64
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
	Fn1427(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	l = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = 4681183949395853312
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+96, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn1339(m, b+80, l1, float64(4), b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	B = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
f:
	m.G0 = b + 2160
	return
a:
	return
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto f
}
func Fn1363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+80)) < 131073 {
		goto b
	}
	Fn1427(m, b+80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = 4681161959163297792
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+64, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = o
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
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
	Fn1339(m, b+48, l1, float64(2048), b+32, b+16, b)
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
func Fn1364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D float64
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
	Fn1427(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = 4681172954279575552
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+80, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1348(m, b+80, l1, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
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
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(D) != 0) != 0 {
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
	m.G0 = b + 2144
	return
a:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn1365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o, p, d, e, f int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E int64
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
	Fn1427(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	l = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = 4681174603547017216
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+96, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn1339(m, b+80, l1, float64(4), b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	B = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
f:
	m.G0 = b + 2160
	return
a:
	return
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto f
}
func Fn1366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o, p, d, e, f int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E int64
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
	Fn1427(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	l = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = 4681183949395853312
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+96, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn1339(m, b+80, l1, float64(4), b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	B = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
f:
	m.G0 = b + 2160
	return
a:
	return
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto f
}
func Fn1368(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, c, d, o, p int32
	var e, f, g float64
	var q, r, h, s, t, i int64
	j = m.G0
	b = j - 2096
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+32)) < 131073 {
		goto c
	}
	Fn1427(m, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))))
	e = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = base.I64_extend_i32_u(d) & 255
	if 1 < uint32((d+-1)&255) {
		goto e
	}
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) == 1 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2096
	return
d:
	return
a:
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = h
	g = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = g
	if h != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(g) == 0 {
		goto b
	}
f:
	s = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	Fn3692(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if d&255 == 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	o = Fn3680(m, b+16)
	a = m.M
	if o == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1377(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, e, o, p, q, f int32
	var g, d, r, s, c, t, u, v, w, x, y, z, h int64
	var i, A, B float64
	j = m.G0
	b = j - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+112)) < 131073 {
		goto b
	}
	Fn1427(m, b+112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	e = n + l1
	i = *(*float64)(unsafe.Add(a, uint32(e)+120))
	d = int64(*(*uint8)(unsafe.Add(a, uint32(e)+128)))
	if d != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
e:
	m.G0 = b + 2160
	return
a:
	return
c:
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	Fn2464(m, b+96, b+48, b+32, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p != 0 {
		goto d
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.I32_trunc_sat_f64_u(A) != 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = l2
	h = w
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	B = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
	goto e
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn3806(m, b+80, b, 91560, 1361024)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	f = b + 80
	h = z
	goto f
}
func Fn1379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k int32
	var c, d, l, n, o, p, q, r, s, t, u, v, w, x, y, z int64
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
	Fn1427(m, b+128)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	c = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn1151(m, b+112, l1, b+80, b+64, b+48, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l2))) = t
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		goto c
	}
	Fn3694(m, 42, 85048)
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
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1559(m, b+112, b+16, 148216, b, 1368080, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2176
	return
}
func Fn1380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n int32
	var c, d, e, f, o, p, q, r, s, t, u, v, w, x, y, z int64
	g = m.G0
	b = g - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+144)) < 131073 {
		goto b
	}
	Fn1427(m, b+144)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn1151(m, b+128, l1, b+80, b+64, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l2))) = t
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k != 0 {
		goto c
	}
	Fn3694(m, 42, 85048)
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
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1559(m, b+128, b+16, 148216, b, 1376720, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2192
	return
}
func Fn1383(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l int32
	var n, o, p, q, c, r, s, t, u, v, w, x, d int64
	var y float64
	e = m.G0
	b = e - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(f-(b+112)) < 131073 {
		goto b
	}
	Fn1427(m, b+112)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn3806(m, b+96, b+48, 85032, 1372112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	Fn3806(m, b+80, b+32, 88000, 1372184)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	if base.I32_wrap_i64(c) != 0 {
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(y) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if j != 0 {
		goto d
	}
	Fn3694(m, 42, 85048)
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
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1559(m, b+64, b+16, 88000, b, 1372256, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2160
	return
}
func Fn1396(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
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
			Fn3848(m, a+64, l1, l2, 0, 32088147345014784)
			b = m.M
			l = *(*int64)(unsafe.Add(b, uint32(a)+72))
			n = *(*int64)(unsafe.Add(b, uint32(a)+64))
			if uint32(l3) <= 4294934644 {
				Fn3848(m, a+48, n, l, 0, 32088147345014784)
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
		Fn3848(m, a+32, l1, l2, 0, 9222809086901354496)
		b = m.M
		j = *(*int64)(unsafe.Add(b, uint32(a)+40))
		k = *(*int64)(unsafe.Add(b, uint32(a)+32))
		if 32767 <= uint32(l3) {
			Fn3848(m, a+16, k, j, 0, 9222809086901354496)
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
	Fn3848(m, a, d, e, 0, base.I64_extend_i32_u(c+16383)<<48)
	b = m.M
	t = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = u
	m.G0 = a + 80
	return
}
func Fn1408(m *base.Module, l0 int32) int32 {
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
func Fn1421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, d, n, o, p, q, r, s, e, z, t, u, f, b int32
	var g, A, h, v, i, B, w, x, j, y int32
	k = l0 + 4
	if uint32(k) < uint32(l0) {
		goto a
	}
	c = k
b:
	l = int32(1) << (uint(l1) % 32)
	if uint32(l) < uint32(c) {
		goto c
	}
	d = l
d:
	n = base.I32_clz(d + -1)
	if n != 0 {
		goto e
	}
	y = 0
f:
	return y
e:
	o = 32 - n
	p = o&65535 + -3
	if uint32(p) < 13 {
		goto g
	}
	q = 32 - base.I32_clz(int32(uint32(d+65539)>>16)+-1)
	r = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(q)&65535) % 64))
	s = q & 65535 << 2
	e = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57])))
	if e == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(r<<16+e+-4)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57]))) = z
	return e
a:
	c = -1
	goto b
c:
	d = c
	goto d
g:
	f = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(o)&65535) % 64))
	b = p << 2
	g = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if g == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(f+g+-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = A
	return g
h:
	t = base.MemoryGrow(m, r)
	a = m.M
	if t == -1 {
		goto j
	}
	u = t << 16
k:
	return u
j:
	u = 0
	goto k
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	if h&65535 != 0 {
		goto l
	}
	v = 0
	i = *(*int32)(unsafe.Add(a, _consts[57]))
	if i == v {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, _consts[57])) = B
	j = i
n:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = j + f
	return j
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = h + f
	return h
m:
	w = 1
	x = base.MemoryGrow(m, w)
	a = m.M
	if uint32(x+w) < 2 {
		y = v
		goto f
	}
	j = x << 16
	goto n
}
func Fn1446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, B, C, D, E, l, n, g, e, F, G, H, I, c, J int32
	var f, o, p, K, q, L, r, h, N, O, s, P, d, Q, R, t int32
	var S, u, T, i, j, k int32
	var v, w, x, y, z, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af float64
	A = m.G0
	b = A - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+48)) < 131073 {
		goto a
	}
	Fn1427(m, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
a:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[4]))))
	g = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	if uint32(F) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))) = e + n
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	H = 37
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(e)>>4)))) = uint8(H)
	c = e
e:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(J+c))) = D
	f = c + 32
	o = 0
f:
	p = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	q = K + f
	*(*uint8)(unsafe.Add(a, uint32(q+-16))) = uint8(p)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(q+-24))) = w
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	r = L + f
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = w
	h = o + 2
	if 2 != h {
		f = f + 32
		o = h
		goto f
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	s = O + c + h<<4
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(N)
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(P+c)+4)) = 3
	d = E + c
	ac = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ac
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto g
	}
	Fn3723(m, c)
	a = m.M
g:
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(y)
	ad = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ad
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto h
	}
	Fn3723(m, c)
	a = m.M
h:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(z)
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ae
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto i
	}
	Fn3723(m, c)
	a = m.M
i:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[60]))
	t = Fn3674(m, Q, 6)
	a = m.M
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	u = t + S
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 27
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(t)
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T == 0 {
		goto j
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto b
	}
	if j&2147483519 == 67 {
		goto b
	}
	af = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(af) != 0) != 0 {
		k = i
		goto k
	}
b:
	k = b
k:
	Y = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
l:
	m.G0 = b + 2096
	return
c:
	return
d:
	I = Fn3696(m, n, 37)
	a = m.M
	c = I
	goto e
j:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto l
}
func Fn1521(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = Fn3786(m, b+64, 2856, 6)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	g = Fn3786(m, b+48, 6328, 7)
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
	Fn2234(m, l0, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.G0 = b + 112
	return
e:
	Fn3694(m, 42, 54392)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn3694(m, 42, 54328)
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
	h = Fn3786(m, b+32, 216, 6)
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
func Fn1529(m *base.Module, l0 int32, l1 int32) {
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
func Fn1565(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, c, p, q, d, r, e, f, s, t int32
	var g, h, i, u, v, w, x, j int64
	var y, k, z, l, n float64
	o = m.G0
	b = o - 48
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.I32_wrap_i64(g)
	if c != 9 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(y))+4)))
	if l2&q != 0 {
		goto e
	}
	k = float64(0)
f:
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
g:
	m.G0 = b + 48
	return
a:
	Fn3694(m, 42, 50984)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = 0
	if base.B2i32(g&4294967295 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(z) != d) == d {
		goto a
	}
	Fn1880(m, b+32, 9)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = *(*int64)(unsafe.Add(a, uint32(b)+40))
	n = *(*float64)(unsafe.Add(a, uint32(b)+32))
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if i != 1 {
		goto h
	}
	if h != 1 {
		goto a
	}
	if base.F64_ne(l, n) != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto g
e:
	k = float64(1)
	goto f
c:
	return
h:
	e = base.I32_wrap_i64(h)
	f = base.I32_wrap_i64(i)
	if f&-129 != 67 {
		goto i
	}
	if e&-129 == 67 {
		goto j
	}
i:
	if f != e {
		goto a
	}
	if base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(n) {
		goto b
	}
	goto a
j:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	s = Fn3787(m, b+16, b)
	a = m.M
	if s == 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1579(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, f, k, l, n, o, g, p, q, r, s int32
	var t, u, v, w, h float64
	var d, i, x, y, z, A, B, C, D, e int64
	j = m.G0
	b = j - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&-129 == 67 {
		goto b
	}
	if c < 6 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(t) == 0) != 0 {
		goto b
	}
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto c
	}
	if d != 7 {
		goto f
	}
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(u) == 0 {
		goto c
	}
f:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	f = base.I32_wrap_i64(i)
	if f == 7 {
		goto d
	}
	if f != 33 {
		goto g
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	Fn1769(m, b+32, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+40))
	v = *(*float64)(unsafe.Add(a, uint32(b)+32))
	e = A
	h = v
h:
	if base.I32_wrap_i64(e) == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
i:
	m.G0 = b + 64
	return
c:
	Fn3694(m, 42, 5120)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn3694(m, 42, 51456)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1880(m, l0, base.I32_wrap_i64(d))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto i
d:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*float64)(unsafe.Add(a, uint32(b)+48))
	g = o + base.I32_trunc_sat_f64_u(w)
	D = int64(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = D
	h = base.F64_convert_i32_s(p)
	goto h
g:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn1767(m, b+48, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if n != 7 {
		goto e
	}
	goto d
a:
	return
}
func Fn1650(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, h, t, f, i, j, g, k, l, u, v, w, c int32
	var n, d, x, y, z, o int64
	var p, q, e, r float64
	_ = t
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if n == 1 {
		goto d
	}
	p = float64(0)
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	if n != 1 {
		goto f
	}
	q = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	h = Fn3801(m, b+16, b)
	a = m.M
	if h != 2 {
		c = h
		goto a
	}
	t = base.B2i32(base.I32_wrap_i64(d) == 2)
	if base.I32_wrap_i64(d) == 2 {
		goto g
	}
	e = q
h:
	if base.I32_wrap_i64(d) == 2 {
		goto i
	}
	o = d
j:
	f = base.I32_wrap_i64(o)
	i = f & -129
	if i != 67 {
		goto b
	}
	if f != 1 {
		goto b
	}
	if base.F64_eq(e, float64(0)) != 0 {
		goto k
	}
	c = 0
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if c != 0 {
		goto l
	}
	r = float64(1)
m:
	*(*float64)(unsafe.Add(a, uint32(l0))) = r
f:
	m.G0 = b + 32
	return
d:
	p = float64(1)
	goto e
g:
	e = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(q))
	goto h
c:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(v+l)))
	c = base.B2i32(w == u)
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
	k = base.I32_trunc_sat_f64_u(e)
	if k != 0 {
		l = k
		goto c
	}
	c = 1
	goto a
i:
	o = 1
	goto j
k:
	j = base.I32_trunc_sat_f64_u(e)
	if j != 0 {
		l = j
		goto c
	}
	c = 1
	goto a
l:
	r = float64(0)
	goto m
}
func Fn1658(m *base.Module, l0 int32) int32 {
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
func Fn1661(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1514(m, b+16, b)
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
func Fn1710(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1709(m, l0, b+16, b)
	a = m.M
	m.G0 = b + 80
	return
c:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	Fn1506(m, b+64, b+48)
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
	Fn1506(m, b+64, b+32)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto g
	}
	goto a
	goto a
}
func Fn1719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, I, b, l, n, f, J, K, L, o, p, q, j, r, N, O int32
	var c, s, t, g, P, Q, R, u, v, w, k, x, y, z, A int32
	var S, B, C, T, D, E, F, U, V, d, G, W, X, e float64
	var h, Y, Z, i, aa, ab int64
	_, _ = H, N
	H = 0
	I = m.G0
	b = I - 64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, _consts[61]))
	n = l1
c:
	B = float64(0)
	f = l + base.I32_trunc_sat_f64_u(S) + n*24
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch J + -4 {
	case 0:
		goto d
	default:
		e = B
	case 2, 5:
		goto e
	case 4:
		goto f
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 64
	return
g:
	e = B
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A != -1 {
		n = A
		goto c
	}
	goto g
f:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q != -1 {
		goto h
	}
	e = float64(1)
	goto a
d:
	K = *(*int32)(unsafe.Add(a, _consts[62]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(L)
	if K&4 != 0 {
		goto i
	}
	C = float64(0)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	o = Fn3801(m, b+16, b)
	a = m.M
	if o == 2 {
		goto k
	}
	p = o
l:
	e = base.F64_convert_i32_s(p)
	goto a
i:
	C = float64(16)
	goto j
k:
	p = 0
	goto l
h:
	j = q
m:
	r = b + 48
	N = 0
	O = m.G0
	c = O - 64
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*float64)(unsafe.Add(a, _consts[61]))
	t = j
n:
	D = float64(0)
	g = s + base.I32_trunc_sat_f64_u(T) + t*24
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch P + -4 {
	case 0:
		goto o
	default:
		d = D
	case 2, 5:
		goto p
	case 4:
		goto q
	}
b:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(r))) = d
	m.G0 = c + 64
	G = float64(0)
	W = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_eq(W, G) != 0 {
		e = G
		goto a
	}
	X = *(*float64)(unsafe.Add(a, _consts[61]))
	z = *(*int32)(unsafe.Add(a, uint32(l+j*24+base.I32_trunc_sat_f64_u(X))+16))
	if z != -1 {
		j = z
		goto m
	}
	e = float64(1)
	goto a
r:
	d = D
	goto b
p:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y != -1 {
		t = y
		goto n
	}
	goto r
q:
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w != -1 {
		goto s
	}
	d = float64(1)
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, _consts[62]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(R)
	if Q&4 != 0 {
		goto t
	}
	E = float64(0)
u:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = E
	i = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	aa = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c))) = ab
	u = Fn3801(m, c+16, c)
	a = m.M
	if u == 2 {
		goto v
	}
	v = u
w:
	d = base.F64_convert_i32_s(v)
	goto b
t:
	E = float64(16)
	goto u
v:
	v = 0
	goto w
s:
	k = w
x:
	Fn1719(m, c+48, k)
	a = m.M
	F = float64(0)
	U = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if base.F64_eq(U, F) != 0 {
		d = F
		goto b
	}
	V = *(*float64)(unsafe.Add(a, _consts[61]))
	x = *(*int32)(unsafe.Add(a, uint32(s+k*24+base.I32_trunc_sat_f64_u(V))+16))
	if x != -1 {
		k = x
		goto x
	}
	d = float64(1)
	goto b
}
func Fn1721(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, g, I, J, K, d, o, j, L, p, b, N, q, h, k, c int32
	var O, P, Q, R, S, T, U, e, r, l, V, W, s, t, X, Y int32
	var i, Z, u, v, w, x, aa, ab, n, ac, y, z, ad, ae, af, A int32
	var B, C, ag, D, E int32
	var f, F, ah, ai, aj, ak float64
	var G int64
	_, _, _ = K, X, Y
	H = m.G0
	g = H - 16
	m.G0 = g
	I = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if I&2 != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	C = J
f:
	ag = 0
	D = Fn1607(m, 1, ag)
	a = m.M
	ak = *(*float64)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(C+D*24+base.I32_trunc_sat_f64_u(ak))+4)) = l0
	E = D
g:
	m.G0 = g + 16
	return E
e:
	K = 0
	d = *(*int32)(unsafe.Add(a, _consts[63]))
	o = (d + 1) << 3
	j = *(*int32)(unsafe.Add(a, _consts[64]))
	if o <= j {
		goto h
	}
	if j != 0 {
		goto i
	}
	f = float64(4096)
j:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto b
	}
	p = base.I32_trunc_sat_f64_s(f)
k:
	b = p
l:
	if b < o {
		b = b << 1
		goto l
	}
	if uint32(b) < 8193 {
		goto m
	}
	N = Fn3696(m, b, 0)
	a = m.M
	e = N
a:
	r = 2147483647
	if uint32(e) < uint32(r) {
		goto n
	}
	l = r
o:
	F = *(*float64)(unsafe.Add(a, _consts[65]))
	if base.F64_eq(F, float64(0)) != 0 {
		goto c
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[63]))
	s = W << 3
	if s == V {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, t+l, t+base.I32_trunc_sat_f64_u(F), s)
c:
	*(*int64)(unsafe.Add(a, _consts[66])) = 195
	X = 0
	*(*float64)(unsafe.Add(a, _consts[65])) = base.F64_convert_i32_u(l)
	*(*int32)(unsafe.Add(a, _consts[64])) = b
h:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(g))) = G
	Y = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, _consts[63]))
	ah = *(*float64)(unsafe.Add(a, _consts[65]))
	u = Z<<3 + base.I32_trunc_sat_f64_u(ah)
	v = 2147483647
	if uint32(u) < uint32(v) {
		goto p
	}
	w = v
q:
	x = i + w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(x))) = l0
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[63]))
	n = 1
	*(*int32)(unsafe.Add(a, _consts[63])) = ab + n
	ac = *(*int32)(unsafe.Add(a, _consts[62]))
	y = Fn1722(m, d, n, base.B2i32(ac&144 == aa))
	a = m.M
	if n < y {
		goto d
	}
	ai = *(*float64)(unsafe.Add(a, _consts[65]))
	z = i + base.I32_trunc_sat_f64_u(ai) + d<<3
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if ad != l0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ae == l0 {
		goto r
	}
d:
	af = 0
	A = Fn1607(m, 2, af)
	a = m.M
	aj = *(*float64)(unsafe.Add(a, _consts[61]))
	B = i + A*24 + base.I32_trunc_sat_f64_u(aj)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	E = A
	goto g
b:
	L = Fn3683(m, f)
	a = m.M
	p = L
	goto k
i:
	f = base.F64_convert_i32_s(j)
	goto j
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[67]))))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[4]))))
	k = q * 12
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	O = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	if uint32(O) <= uint32(c) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5]))) = c + h
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	R = 254
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(c)>>4)))) = uint8(R)
	if h == P {
		e = c
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, T+c, S, h)
	e = c
	goto a
s:
	U = Fn3696(m, h, 0)
	a = m.M
	e = U
	goto a
n:
	l = e
	goto o
p:
	w = u
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[63])) = d
	C = i
	goto f
}
func Fn1724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b6 = *(*float64)(unsafe.Add(a, _consts[65]))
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
	b7 = *(*float64)(unsafe.Add(a, _consts[65]))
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
	*(*int32)(unsafe.Add(a, _consts[63])) = D
	n = D - l0
	bH = 0
	aE = *(*int32)(unsafe.Add(a, _consts[62]))
	if aE&2 == bH {
		d = n
		goto e
	}
	if n < 1 {
		d = n
		goto e
	}
	bI = Fn1722(m, l0, n, base.B2i32(aE&144 == 0))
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
	ce = *(*float64)(unsafe.Add(a, _consts[65]))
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
	*(*int32)(unsafe.Add(a, _consts[63])) = l0
	b4 = Fn1607(m, 3, b3)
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
	b9 = *(*float64)(unsafe.Add(a, _consts[65]))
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
	ca = *(*float64)(unsafe.Add(a, _consts[65]))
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
	*(*int32)(unsafe.Add(a, _consts[63])) = L
	N = L - l0
	O = 1114111
	bP = 0
	bQ = m.G0
	s = bQ - 16
	m.G0 = s
	P = *(*int32)(unsafe.Add(a, _consts[63]))
	if N < 1 {
		v = bP
		T = P
		goto i
	}
	bR = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = *(*float64)(unsafe.Add(a, _consts[65]))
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
	Fn1609(m, s, 1)
	a = m.M
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[63]))
	bA = *(*float64)(unsafe.Add(a, _consts[65]))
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
	bV = *(*int32)(unsafe.Add(a, _consts[63]))
	bl = bV + 1
	*(*int32)(unsafe.Add(a, _consts[63])) = bl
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
	Fn1609(m, s, 1)
	a = m.M
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*int32)(unsafe.Add(a, _consts[63]))
	cc = *(*float64)(unsafe.Add(a, _consts[65]))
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
	b0 = *(*int32)(unsafe.Add(a, _consts[63]))
	bs = b0 + 1
	*(*int32)(unsafe.Add(a, _consts[63])) = bs
	bt = bs
R:
	m.G0 = s + 16
	U = bt - P
	bu = U << 3
	if bu == 0 {
		goto U
	}
	cd = *(*float64)(unsafe.Add(a, _consts[65]))
	bv = aF + base.I32_trunc_sat_f64_u(cd)
	bw = 3
	base.MemoryCopy(m, bv+l0<<(uint(bw)%32), bv+(N+l0)<<(uint(bw)%32), bu)
U:
	*(*int32)(unsafe.Add(a, _consts[63])) = U + l0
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
	by = Fn1607(m, 2, b5)
	a = m.M
	cf = *(*float64)(unsafe.Add(a, _consts[61]))
	bz = W + by*24 + base.I32_trunc_sat_f64_u(cf)
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = l0
	return by
}
func Fn1785(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, g, r, h, i, j, e, c, s, t, u, d, f, k, l int32
	var n, v, w, x, y int32
	var o, z float64
	var p, A, B, C, D, E, F, G int64
	q = m.G0
	b = q - 96
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g < 6 {
		goto b
	}
	if g&-129 == 67 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[4]))))
	e = h * 12
	c = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	if uint32(s) <= uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))) = c + j
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(t+int32(uint32(c)>>4)))) = uint8(i)
	d = c
d:
	f = r + d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474976841728
	k = d + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	o = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1786(m, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w != 0 {
		goto g
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto h
	}
g:
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn1534(m, b+64, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 96
	return
b:
	Fn3694(m, 42, 4736)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = Fn3696(m, j, i)
	a = m.M
	d = u
	goto d
e:
	n = k
	goto f
a:
	return
}
func Fn1808(m *base.Module) int32 {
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
	j = *(*int32)(unsafe.Add(b, _consts[68]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[68])) = 1
	d = 4679800214012297216
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn1767(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4645322278144311296
	l = Fn1809(m)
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
	Fn1531(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[69]))
	if p != 0 {
		goto c
	}
	q = Fn1810(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4679802413035552768
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn1786(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 73688
a:
	return 0
}
func Fn1833(m *base.Module) int32 {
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
	j = *(*int32)(unsafe.Add(b, _consts[70]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[70])) = 1
	d = 4679806811082063872
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn1767(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4645322278144311296
	l = Fn1834(m)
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
	Fn1531(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[69]))
	if p != 0 {
		goto c
	}
	q = Fn1810(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4679802413035552768
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn1786(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 73784
a:
	return 0
}
func Fn1835(m *base.Module) int32 {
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
	j = *(*int32)(unsafe.Add(b, _consts[71]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[71])) = 1
	d = 4679807360837877760
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn1767(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4645322278144311296
	l = Fn1836(m)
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
	Fn1531(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[69]))
	if p != 0 {
		goto c
	}
	q = Fn1810(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4679802413035552768
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn1786(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 73792
a:
	return 0
}
func Fn1844(m *base.Module) int32 {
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
	j = *(*int32)(unsafe.Add(b, _consts[72]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[72])) = 1
	d = 4679810109616947200
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn1767(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4645322278144311296
	l = Fn1845(m)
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
	Fn1531(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[69]))
	if p != 0 {
		goto c
	}
	q = Fn1810(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4679802413035552768
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn1786(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 73832
a:
	return 0
}
func Fn1846(m *base.Module) int32 {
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
	j = *(*int32)(unsafe.Add(b, _consts[73]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[73])) = 1
	d = 4679810659372761088
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn1767(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4645322278144311296
	l = Fn1847(m)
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
	Fn1531(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[69]))
	if p != 0 {
		goto c
	}
	q = Fn1810(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4679802413035552768
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn1786(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 73840
a:
	return 0
}
func Fn1848(m *base.Module) int32 {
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
	j = *(*int32)(unsafe.Add(b, _consts[74]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[74])) = 1
	d = 4679811209128574976
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn1767(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4645322278144311296
	l = Fn1849(m)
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
	Fn1531(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[69]))
	if p != 0 {
		goto c
	}
	q = Fn1810(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4679802413035552768
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn1786(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 73848
a:
	return 0
}
func Fn1873(m *base.Module, l0 int32, l1 int32) {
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
	Fn1817(m, b+48, b+32)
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
	Fn1767(m, b+48, b)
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
	j = Fn3680(m, b+16)
	a = m.M
	c = base.F64_convert_i32_u(base.B2i32(j == 0))
	goto a
}
func Fn1883(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, g, d, h, i, s, t, u, j, v, w, x, k, y, z int32
	var A, l int32
	var B, C, n, D, E, o, c float64
	var p, F, G, H, I, J, K, L, e, f, q int64
	_ = t
	r = m.G0
	b = r - 64
	m.G0 = b
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = B
d:
	d = base.I32_trunc_sat_f64_u(n)
	h = g + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if i&16 != 0 {
		goto e
	}
	s = i | 16
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(s)
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = u + 1
e:
	if d == base.I32_trunc_sat_f64_u(C) {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	j = base.I32_wrap_i64(p)
	if j == 7 {
		goto c
	}
	if j != 33 {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	Fn1769(m, b+32, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+40))
	D = *(*float64)(unsafe.Add(a, uint32(b)+32))
	o = D
	e = I
g:
	if base.I32_wrap_i64(e) != 0 {
		c = o
		f = e
		goto h
	}
i:
	z = Fn1830(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = base.F64_convert_i32_u(z)
	f = 7
h:
	l = base.I32_trunc_sat_f64_u(c)
	if l == d {
		goto a
	}
	if f&4294967295 != 7 {
		goto a
	}
	if l == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l1))) = c
	n = c
	goto d
j:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 64
	return
a:
	goto j
c:
	E = *(*float64)(unsafe.Add(a, uint32(b)+48))
	k = g + base.I32_trunc_sat_f64_u(E)
	L = int64(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	o = base.F64_convert_i32_s(y)
	e = L
	goto g
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn1767(m, b+48, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x != 7 {
		goto i
	}
	goto c
b:
	return
}
func Fn1891(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, h, w, i, f, x, y, z, j, A, c, k, B, l, g int32
	var C, D, E, F, G, H, I, J, K int32
	var L, N, O, P float64
	var n, d, o, p, q, r, e, s, t, u int64
	v = m.G0
	b = v - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 6 {
		goto e
	}
	if h != 33 {
		goto f
	}
	w = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = i + base.I32_trunc_sat_f64_u(L)
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x == w {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if y != 0 {
		goto h
	}
g:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
a:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	A = m.G0
	c = A - 48
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 6 {
		goto i
	}
	if k != 33 {
		goto j
	}
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	g = l + base.I32_trunc_sat_f64_u(N)
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if C == B {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if D != 0 {
		goto l
	}
k:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
b:
	t = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	Fn1891(m, l0, c)
	a = m.M
c:
	m.G0 = c + 48
d:
	m.G0 = b + 48
	return
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I+base.I32_trunc_sat_f64_u(P))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[76]))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(K)>>4) & 1)
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
h:
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(i+z)))
	if d == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		j = b + 32
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*float64)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(O))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[76]))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(H)>>4) & 1)
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
l:
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(l+E)))
	if e == 0 {
		s = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn3675(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
}
func Fn1895(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, b, h, f, v, w, x, i, j, y, z, c, k, g, A int32
	var B, C, l int32
	var D, E float64
	var n, d, o, p, F, G, H, q, e, r, s, I, J, K int64
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = h + base.I32_trunc_sat_f64_u(D)
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v == t {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if w != 0 {
		goto f
	}
e:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
a:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	j = base.I32_wrap_i64(p)
	if j == 33 {
		goto g
	}
	if j != 6 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
c:
	m.G0 = b + 48
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+x)))
	if d == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		i = b + 32
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
g:
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	y = 0
	z = m.G0
	c = z - 48
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*float64)(unsafe.Add(a, uint32(b)))
	g = k + base.I32_trunc_sat_f64_u(E)
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A == y {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if B != 0 {
		goto j
	}
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
b:
	s = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	I = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	l = base.I32_wrap_i64(s)
	if l == 33 {
		goto k
	}
	if l != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
d:
	m.G0 = c + 48
	goto c
j:
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(k+C)))
	if e == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn3675(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
k:
	J = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	Fn1895(m, l0, c)
	a = m.M
	goto d
}
func Fn1896(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, e, d, n, o, p, f, g int32
	var q, r float64
	var h, c, i, j, s, t, u int64
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = e + base.I32_trunc_sat_f64_u(q)
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == k {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o != 0 {
		goto d
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
a:
	j = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	s = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	g = base.I32_wrap_i64(j)
	if g == 33 {
		goto e
	}
	if g != 6 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4673067354559610880
b:
	m.G0 = b + 48
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int64)(unsafe.Add(a, uint32(e+p)))
	if c == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		f = b + 32
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4673071752606121984
	goto b
e:
	t = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn1896(m, b+32, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	r = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(r))
	goto b
}
func Fn1911(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, o, p, q, r, k, d, B, C, D, l, b, s, c, t, E int32
	var e, u, F, f, v, G, g, w, H, h, x, I, i, y, J, j int32
	var z, K, n, L int32
	var N float64
	A = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	q = 195
	r = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[4]))))
	k = p * 12
	d = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	B = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	if uint32(B) <= uint32(d) {
		D = Fn3696(m, r, q)
		a = m.M
		l = D
	} else {
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5]))) = d + r
		C = *(*int32)(unsafe.Add(a, _consts[7]))
		*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(q)
		l = d
	}
	b = o + l
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(N))+4)))
	if c&64 == s {
		e = A
	} else {
		t = 1
		*(*int32)(unsafe.Add(a, uint32(b))) = t
		E = 100
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(E)
		e = t
	}
	if c&1 != 0 {
		u = e + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = u
		F = 103
		*(*uint8)(unsafe.Add(a, uint32(b+e)+4)) = uint8(F)
		f = u
	} else {
		f = e
	}
	if c&2 != 0 {
		v = f + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = v
		G = 105
		*(*uint8)(unsafe.Add(a, uint32(b+f)+4)) = uint8(G)
		g = v
	} else {
		g = f
	}
	if c&4 != 0 {
		w = g + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = w
		H = 109
		*(*uint8)(unsafe.Add(a, uint32(b+g)+4)) = uint8(H)
		h = w
	} else {
		h = g
	}
	if c&8 != 0 {
		x = h + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = x
		I = 115
		*(*uint8)(unsafe.Add(a, uint32(b+h)+4)) = uint8(I)
		i = x
	} else {
		i = h
	}
	if c&16 != 0 {
		y = i + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = y
		J = 117
		*(*uint8)(unsafe.Add(a, uint32(b+i)+4)) = uint8(J)
		j = y
	} else {
		j = i
	}
	if c&128 != 0 {
		z = j + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = z
		K = 118
		*(*uint8)(unsafe.Add(a, uint32(b+j)+4)) = uint8(K)
		n = z
	} else {
		n = j
	}
	if c&32 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
		L = 121
		*(*uint8)(unsafe.Add(a, uint32(b+n)+4)) = uint8(L)
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	return
}
func Fn1945(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, q, f, F, G, aq, c, g, ar, as, at, r, au, H, s, j int32
	var av, aw, I, ax, ay, az, aA, J, K, t, k, aB, aC, aD, L, aE int32
	var d, h, aF, aG, aH, u, aI, N, v, l, aJ, aK, O, aL, aM, aN int32
	var aO, e, P, w, Q, R, x, n, b, S, T, U, y, V, W, X int32
	var aP float64
	var aQ, aR, Y, z, aS, aT, Z, aa, A, ab, B, ac, ad, o, ae, af int64
	var ag, aU, aV, aW, ah, C, aX, aY, ai, aj, D, ak, E, al, am, p int64
	var an, ao, ap, aZ int64
	_, _, _, _, _, _ = as, ax, aA, aG, aL, aO
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = base.I32_trunc_sat_f64_u(aP)
	f = *(*int32)(unsafe.Add(a, uint32(i+q)))
	F = f + 6
	if uint32(F) < 8193 {
		goto g
	}
	G = 195
	aq = m.G0
	c = aq - 32
	m.G0 = c
	g = F
b:
	ar = *(*int32)(unsafe.Add(a, _consts[78]))
	if ar != 0 {
		goto h
	}
	Fn3698(m)
	a = m.M
	goto b
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(i+e))) = f
	if f < 1 {
		goto i
	}
	P = 2147483647
	if uint32(q) < uint32(P) {
		goto j
	}
	w = P
k:
	Q = 2147483647
	if uint32(e) < uint32(Q) {
		goto l
	}
	R = Q
m:
	x = w
	n = R
n:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(i+4+x))))
	if 90 < uint32(b) {
		goto o
	}
	if 64 < uint32(b) {
		goto p
	}
	S = b
q:
	y = S
c:
	*(*uint8)(unsafe.Add(a, uint32(i+n)+4)) = uint8(y)
	V = n + 1
	if V < n {
		goto r
	}
	W = V
s:
	X = x + 1
	if X < w+f {
		x = X
		n = W
		goto n
	}
i:
	return
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[67]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[4]))))
	t = J * 12
	k = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	if uint32(aB) <= uint32(k) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5]))) = k + K
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	aD = 195
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(k)>>4)))) = uint8(aD)
	e = k
	goto a
u:
	e = I
	goto a
v:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ay
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	aU = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aU) >> 20)
	az = *(*int32)(unsafe.Add(a, _consts[81]))
	aA = Fn3668(m, az, 33562026, c)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5]))) = j + H
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(j)>>4)))) = uint8(G)
	I = j
	goto d
h:
	as = 0
	aQ = *(*int64)(unsafe.Add(a, _consts[82]))
	aR = *(*int64)(unsafe.Add(a, _consts[83]))
	Y = aQ + aR
	z = int64(*(*uint32)(unsafe.Add(a, _consts[84])))
	aS = *(*int64)(unsafe.Add(a, _consts[85]))
	if aS < 51 {
		B = z
		goto x
	}
	aT = *(*int64)(unsafe.Add(a, _consts[86]))
	Z = aT << 1
	aa = 134217728
	if Z < aa {
		goto y
	}
	A = aa
z:
	if z < A {
		goto A
	}
	ab = z
B:
	B = ab
x:
	ac = 134217728
	ad = int64(*(*uint32)(unsafe.Add(a, _consts[79])))
	if uint64(ad) < uint64(ac) {
		goto C
	}
	o = 0
D:
	ae = 1048576
	if uint64(ae) < uint64(o) {
		goto E
	}
	af = ae
F:
	if uint64(o) < uint64(B) {
		goto G
	}
	ag = B
H:
	if Y < ag {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[82])) = 0
	Fn3717(m, Y)
	a = m.M
I:
	if uint32(g) < 8193 {
		goto J
	}
	at = Fn3718(m, g, G)
	a = m.M
	I = at
	goto d
y:
	A = Z
	goto z
A:
	ab = A
	goto B
C:
	o = int64(uint64(ac-ad) >> 2)
	goto D
E:
	af = o
	goto F
G:
	ag = af
	goto H
J:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[67]))))
	au = Fn3716(m, r)
	a = m.M
	if au == 0 {
		goto v
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[4]))))
	s = r * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	av = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	if uint32(av) <= uint32(j) {
		g = H
		goto b
	}
	goto w
t:
	L = 195
	aE = m.G0
	d = aE - 32
	m.G0 = d
	h = K
e:
	aF = *(*int32)(unsafe.Add(a, _consts[78]))
	if aF != 0 {
		goto K
	}
	Fn3698(m)
	a = m.M
	goto e
L:
	e = O
	goto a
M:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aM
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	aZ = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aZ) >> 20)
	aN = *(*int32)(unsafe.Add(a, _consts[81]))
	aO = Fn3668(m, aN, 33562026, d)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = d + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5]))) = l + N
	aK = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(l)>>4)))) = uint8(L)
	O = l
	goto f
K:
	aG = 0
	aV = *(*int64)(unsafe.Add(a, _consts[82]))
	aW = *(*int64)(unsafe.Add(a, _consts[83]))
	ah = aV + aW
	C = int64(*(*uint32)(unsafe.Add(a, _consts[84])))
	aX = *(*int64)(unsafe.Add(a, _consts[85]))
	if aX < 51 {
		E = C
		goto O
	}
	aY = *(*int64)(unsafe.Add(a, _consts[86]))
	ai = aY << 1
	aj = 134217728
	if ai < aj {
		goto P
	}
	D = aj
Q:
	if C < D {
		goto R
	}
	ak = C
S:
	E = ak
O:
	al = 134217728
	am = int64(*(*uint32)(unsafe.Add(a, _consts[79])))
	if uint64(am) < uint64(al) {
		goto T
	}
	p = 0
U:
	an = 1048576
	if uint64(an) < uint64(p) {
		goto V
	}
	ao = an
W:
	if uint64(p) < uint64(E) {
		goto X
	}
	ap = E
Y:
	if ah < ap {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[82])) = 0
	Fn3717(m, ah)
	a = m.M
Z:
	if uint32(h) < 8193 {
		goto aa
	}
	aH = Fn3718(m, h, L)
	a = m.M
	O = aH
	goto f
P:
	D = ai
	goto Q
R:
	ak = D
	goto S
T:
	p = int64(uint64(al-am) >> 2)
	goto U
V:
	ao = p
	goto W
X:
	ap = ao
	goto Y
aa:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[67]))))
	aI = Fn3716(m, u)
	a = m.M
	if aI == 0 {
		goto M
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[4]))))
	v = u * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	if uint32(aJ) <= uint32(l) {
		h = N
		goto e
	}
	goto N
j:
	w = q
	goto k
l:
	R = e
	goto m
o:
	if uint32(b) < 192 {
		y = b
		goto c
	}
	if b != 215 {
		goto ab
	}
	T = b
ac:
	if uint32(b) < 223 {
		goto ad
	}
	U = b
ae:
	y = U
	goto c
p:
	S = b + 32
	goto q
ab:
	T = b + 32
	goto ac
ad:
	U = T
	goto ae
r:
	W = 2147483647
	goto s
}
func Fn1947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87]))) = 2
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[88]))) = 4505317614288896
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 72
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4697256060614868992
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
	Fn3639(m, l0, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.G0 = b + 112
	return
d:
	Fn3694(m, 42, 48968)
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
	Fn1627(m, b+96, b+64)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto f
	}
b:
	return
}
func Fn1963(m *base.Module, l0 int32, l1 int32) {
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
	X = Fn1395(m, j, j, base.F64_mul(r, r))
	a = m.M
	e = base.F64_sqrt(X)
	G = base.F64_mul(e, e)
	Y = Fn1395(m, e, e, base.F64_neg(G))
	a = m.M
	H = base.F64_mul(j, j)
	Z = Fn1395(m, base.F64_neg(r), r, base.F64_sub(G, H))
	a = m.M
	aa = Fn1395(m, j, j, base.F64_neg(H))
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
	Fn1514(m, b+16, b)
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
		ab = Fn1395(m, k, k, base.F64_mul(s, s))
		a = m.M
		f = base.F64_sqrt(ab)
		I = base.F64_mul(f, f)
		ac = Fn1395(m, f, f, base.F64_neg(I))
		a = m.M
		J = base.F64_mul(k, k)
		ad = Fn1395(m, base.F64_neg(s), s, base.F64_sub(I, J))
		a = m.M
		ae = Fn1395(m, k, k, base.F64_neg(J))
		a = m.M
		t = base.F64_mul(base.F64_sub(f, base.F64_div(base.F64_sub(base.F64_add(ac, ad), ae), base.F64_add(f, f))), y)
		goto d
	}
	af = Fn1395(m, c, c, base.F64_mul(d, d))
	a = m.M
	g = base.F64_sqrt(af)
	K = base.F64_mul(g, g)
	ag = Fn1395(m, g, g, base.F64_neg(K))
	a = m.M
	L = base.F64_mul(c, c)
	ah = Fn1395(m, base.F64_neg(d), d, base.F64_sub(K, L))
	a = m.M
	ai = Fn1395(m, c, c, base.F64_neg(L))
	a = m.M
	h = base.F64_sub(g, base.F64_div(base.F64_sub(base.F64_add(ag, ah), ai), base.F64_add(g, g)))
	goto a
}
func Fn1974(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l int32
	var c, d, e, n, o, p, q, f, g, r, s, t, u, v, w, x int64
	var y, z int64
	h = m.G0
	b = h - 144
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	d = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	Fn1765(m, b+128, b+80, b+64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l1))) = q
	f = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn1765(m, b+128, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l2))) = u
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 5 {
		goto b
	}
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if v != 5 {
		goto c
	}
b:
	Fn3694(m, 42, 65128)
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
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn3798(m, l0, b+16, b)
	a = m.M
	m.G0 = b + 144
	return
}
func Fn1995(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, n, c, e, o, p, f, g, h, i, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int64
	var I float64
	j = m.G0
	b = j - 96
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 9 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s&4294967167 == 67 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if t&4294967167 != 67 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
e:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = z
c:
	d = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = n + base.I32_trunc_sat_f64_u(I)
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if o == d {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn1737(m, l0, b+48, b+32, 0, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
g:
	m.G0 = b + 96
	return
b:
	Fn3694(m, 42, 46640)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	Fn1506(m, b+80, b+64)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto e
	}
a:
	return
f:
	if e&33 == 0 {
		i = d
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = 0
	if g < f {
		goto i
	}
	h = g
j:
	i = h
h:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn1603(m, l0, b+16, b, 0, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
i:
	h = f
	goto j
}
func Fn2032(m *base.Module, l0 int32, l1 int32) {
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
	Fn1514(m, b+16, b)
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
	r = Fn1394(m, float64(1), q+-11)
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
func Fn2046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var H, ah, b, u, I, J, K, v, k, w, L, ai, x, N, O, P int32
	var aj, Q, l, y, c, ak, al, am, an, ao, f, R, n, o, S, T int32
	var g, h, z, ap, aq, ar, U, V, W, X, as, Y, d, A, p, B int32
	var Z, at, C, aa, ab, ac, au, ad, q, D, e, av, aw, ax, ay, az int32
	var i, ae, r, s, af, ag, t, j, E, aA int32
	var F float64
	var G, aB, aC int64
	H = l2
	ah = m.G0
	b = ah - 32
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	I = u + l0
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J <= l1 {
		d = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J + -1
	F = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(G) != 0 {
		goto g
	}
	K = base.I32_trunc_sat_f64_u(F)
	if K == 0 {
		d = l0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = F
	if K != 0 {
		goto d
	}
	d = l0
a:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	p = A + d
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = B + 1
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if Z <= at {
		t = d
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aa = Z << 1
	ab = aa << (uint(C) % 32)
	ac = int32(int64(ab) + int64(int32(12)))
	if uint32(ac) < 8193 {
		goto h
	}
	au = Fn3696(m, ac, 0)
	a = m.M
	i = au
b:
	ae = 2147483647
	if uint32(i) < uint32(ae) {
		goto i
	}
	r = ae
j:
	s = A + r
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	af = B << (uint(C&31) % 32)
	if af == 0 {
		t = r
		goto e
	}
	ag = 12
	base.MemoryCopy(m, s+ag, p+ag, af)
	t = r
e:
	j = u + t
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aA == 0 {
		goto k
	}
	*(*uint16)(unsafe.Add(a, uint32(j+E<<1)+12)) = uint16(H)
l:
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	m.G0 = b + 32
	return t
d:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	k = v + l0
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	L = w + 1
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if L <= ai {
		g = l0
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+8))
	N = L << 1
	O = N << (uint(x) % 32)
	P = int32(int64(O) + int64(int32(12)))
	if uint32(P) < 8193 {
		goto m
	}
	aj = Fn3696(m, P, 0)
	a = m.M
	f = aj
c:
	R = 2147483647
	if uint32(f) < uint32(R) {
		goto n
	}
	n = R
o:
	o = v + n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	S = w << (uint(x&31) % 32)
	if S == 0 {
		g = n
		goto f
	}
	T = 12
	base.MemoryCopy(m, o+T, k+T, S)
	g = n
f:
	h = u + g
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ap == 0 {
		goto p
	}
	aq = 10
	*(*uint16)(unsafe.Add(a, uint32(h+z<<1)+12)) = uint16(aq)
q:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = z + U
	if l3 < U {
		d = g
		goto a
	}
	V = g
	W = l3
r:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	X = Fn1683(m, V, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto s
	}
	Y = W + -1
	if Y != 0 {
		V = X
		W = Y
		goto r
	}
	d = X
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = F
	goto d
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(O)+int64(int32(19))))>>3))+uint32(_consts[67]))))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[4]))))
	y = Q * 12
	c = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	ak = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	if uint32(ak) <= uint32(c) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5]))) = c + l
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	an = 254
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(c)>>4)))) = uint8(an)
	if l == al {
		f = c
		goto c
	}
	base.MemoryFill(m, v+c, int32(0), l)
	f = c
	goto c
t:
	ao = Fn3696(m, l, 0)
	a = m.M
	f = ao
	goto c
n:
	n = f
	goto o
p:
	ar = 10
	*(*uint8)(unsafe.Add(a, uint32(h+z)+12)) = uint8(ar)
	goto q
s:
	return 0
h:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(ab)+int64(int32(19))))>>3))+uint32(_consts[67]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[4]))))
	D = ad * 12
	e = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	av = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	if uint32(av) <= uint32(e) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5]))) = e + q
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	ay = 254
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(e)>>4)))) = uint8(ay)
	if q == aw {
		i = e
		goto b
	}
	base.MemoryFill(m, A+e, int32(0), q)
	i = e
	goto b
u:
	az = Fn3696(m, q, 0)
	a = m.M
	i = az
	goto b
i:
	r = i
	goto j
k:
	*(*uint8)(unsafe.Add(a, uint32(j+E)+12)) = uint8(H)
	goto l
}
func Fn2051(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[78]))
	if p == N {
		goto a
	}
	q = int32(uint32(b) >> 4)
	if uint32(b) < uint32(p) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[90]))
	r = int32(uint32(b) >> 5)
	s = O + r&134217472 + r&224
	af = *(*int64)(unsafe.Add(a, uint32(s)))
	ag = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if af&(int64(1)<<(uint(base.I64_extend_i32_u(q))%64))&(ag^-1) == 0 {
		goto h
	}
g:
	P = *(*int32)(unsafe.Add(a, _consts[89]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(b)>>9)))) = uint8(Q)
h:
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(R+q))))
	if t == 32 {
		goto a
	}
	if t == 246 {
		goto a
	}
	S = 32
	T = *(*int32)(unsafe.Add(a, _consts[91]))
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
	j = *(*int32)(unsafe.Add(a, _consts[78]))
	if j == w {
		goto b
	}
	k = int32(uint32(c) >> 4)
	if uint32(c) < uint32(j) {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, _consts[90]))
	l = int32(uint32(c) >> 5)
	n = x + l&134217472 + l&224
	ad = *(*int64)(unsafe.Add(a, uint32(n)))
	ae = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if ad&(int64(1)<<(uint(base.I64_extend_i32_u(k))%64))&(ae^-1) == 0 {
		goto l
	}
k:
	y = *(*int32)(unsafe.Add(a, _consts[89]))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(c)>>9)))) = uint8(z)
l:
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+k))))
	switch B + -246 {
	case 0, 2:
		goto b
	default:
	}
	C = 248
	D = *(*int32)(unsafe.Add(a, _consts[91]))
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
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(c)>>4)))) = uint8(C)
	goto c
n:
	if c&8191 != 0 {
		goto c
	}
	goto d
m:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[92]))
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
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(b)>>4)))) = uint8(S)
	goto a
j:
	if b&8191 != 0 {
		goto a
	}
	goto e
i:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[92]))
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
func Fn2053(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b float64
	var u, v, w, x, y, k, V, W, z int64
	var X, A, Y, l, B, C, Z, aa, ab, D, E, ac, F, G, ad, ae int32
	var af, ag, ah, ai, n, aj, ak, al, o, am, an, H, ao, ap, aq, ar int32
	var c, I, as, at, au, i, f, J, d, K, g, L, e, p, j, h int32
	var av, N, aw, ax, ay, q, r, s, O, t, az, P, Q, aA, R, S int32
	var T, U, aB, aC int32
	_, _, _ = ar, as, aB
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto g
	}
	w = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(w) {
		goto h
	}
	x = w
i:
	k = x
c:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(aa+l1)+16)) = k
	if l1 == Z {
		goto a
	}
	ab = 0
	D = *(*int32)(unsafe.Add(a, _consts[78]))
	if D == ab {
		goto a
	}
	E = int32(uint32(l1) >> 4)
	if uint32(l1) < uint32(D) {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, _consts[90]))
	F = int32(uint32(l1) >> 5)
	G = ac + F&134217472 + F&224
	V = *(*int64)(unsafe.Add(a, uint32(G)))
	W = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if V&(int64(1)<<(uint(base.I64_extend_i32_u(E))%64))&(W^-1) == 0 {
		goto k
	}
j:
	ad = *(*int32)(unsafe.Add(a, _consts[89]))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(l1)>>9)))) = uint8(ae)
k:
	af = *(*int32)(unsafe.Add(a, _consts[7]))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+E))))
	switch ag + -246 {
	case 0, 2:
		goto a
	default:
	}
	ah = 248
	ai = *(*int32)(unsafe.Add(a, _consts[91]))
	n = int32(uint32(l1) >> 13)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+n))))
	switch aj + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
a:
	if l1 == 0 {
		goto n
	}
	ar = 0
	c = *(*int32)(unsafe.Add(a, _consts[93]))
	I = *(*int32)(unsafe.Add(a, _consts[94]))
	if c == I {
		goto o
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[95]))
	au = *(*int32)(unsafe.Add(a, _consts[96]))
	R = c
	S = I
	T = at
	U = au
p:
	*(*int32)(unsafe.Add(a, uint32(U+(S+-1)&(R+T)<<2))) = l1
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = aC + 1
n:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	return
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto c
g:
	if base.F64_ge(b, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto b
	}
q:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto d
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto d
	}
	C = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
r:
	k = base.I64_extend_i32_u(C) | -2212217395085312
	goto c
h:
	x = 9221120237041090560
	goto i
d:
	X = 0
	A = Fn3674(m, X, 4)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	l = A + Y
	y = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l))) = base.F64_lt(b, float64(0))
	if uint64(y) < 4294967296 {
		goto s
	}
	B = 2
t:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	C = A
	goto r
s:
	B = 1
	goto t
e:
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(l1)>>4)))) = uint8(ah)
	goto a
m:
	if l1&8191 != 0 {
		goto a
	}
	goto e
l:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[92]))
	o = al + n*12
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if am&8 == ak {
		H = n
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	H = an
u:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	ap = base.I32_rem_u_s(l1-H<<13, ao)
	if ap == 0 {
		goto e
	}
	goto a
v:
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if c != 0 {
		goto w
	}
	i = 64
x:
	f = Fn1420(m, i<<2)
	a = m.M
	if f == 0 {
		goto v
	}
	J = 0
	d = *(*int32)(unsafe.Add(a, _consts[96]))
	if c == J {
		goto f
	}
	K = c & 3
	g = c + -1
	L = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(c) < 4 {
		r = J
		goto y
	}
	e = f
	p = 0
z:
	j = L + p
	h = 2
	av = *(*int32)(unsafe.Add(a, uint32(d+j&g<<(uint(h)%32))))
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	N = 4
	aw = *(*int32)(unsafe.Add(a, uint32(d+(j+1)&g<<(uint(h)%32))))
	*(*int32)(unsafe.Add(a, uint32(e+N))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d+(j+h)&g<<(uint(h)%32))))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d+(j+3)&g<<(uint(h)%32))))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ay
	q = p + N
	if c&-4 != q {
		e = e + 16
		p = q
		goto z
	}
	if K == 0 {
		goto f
	}
	r = q
y:
	s = r + L
	O = K
	t = f + r<<2
A:
	az = *(*int32)(unsafe.Add(a, uint32(d+s&g<<2)))
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	P = O + -1
	if P != 0 {
		s = s + 1
		O = P
		t = t + 4
		goto A
	}
f:
	Fn1422(m, d)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = i
	*(*int32)(unsafe.Add(a, _consts[96])) = f
	*(*int32)(unsafe.Add(a, _consts[95])) = Q
	aA = *(*int32)(unsafe.Add(a, _consts[93]))
	R = aA
	S = i
	T = Q
	U = f
	goto p
w:
	i = c << 1
	goto x
}
func Fn2054(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, t, u, v, w, x, y, h, z, e, i, j int32
	var d, A, B, f, C, k, l, n, o, g, p int64
	var D, b, q float64
	_, _ = s, v
	r = m.G0
	c = r - 16
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, _consts[97]))
	if 18444492273895866367 < uint64(d) {
		goto e
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int64)(unsafe.Add(a, uint32(t+l1)+40))
	*(*int64)(unsafe.Add(a, _consts[97])) = A
	Fn1893(m, c, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	q = base.F64_reinterpret_i64(d)
f:
	n = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(n) {
		goto g
	}
	o = n
h:
	g = o
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	*(*int64)(unsafe.Add(a, _consts[97])) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	m.G0 = c + 16
	return
e:
	if d&4398046511104 == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	B = *(*int64)(unsafe.Add(a, uint32(c)+8))
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	b = D
	f = B
j:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int64)(unsafe.Add(a, uint32(w+l1)+40))
	*(*int64)(unsafe.Add(a, _consts[97])) = C
	Fn1893(m, c, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	k = f + -1
	if 3 < uint64(k) {
		goto a
	}
	switch base.I32_wrap_i64(k) {
	default:
		q = b
		goto f
	case 1, 2:
		goto a
	case 3:
		goto k
	}
b:
	return
i:
	b = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	f = int64(uint64(d)>>43) & 255
	goto j
a:
	g = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto c
k:
	if base.F64_ge(b, float64(0)) == 0 {
		goto l
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
l:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto d
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto d
	}
	j = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
m:
	g = base.I64_extend_i32_u(j) | -2212217395085312
	goto c
d:
	y = 0
	h = Fn3674(m, y, 4)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	e = h + z
	l = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = base.F64_lt(b, float64(0))
	if uint64(l) < 4294967296 {
		goto n
	}
	i = 2
o:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	j = h
	goto m
n:
	i = 1
	goto o
g:
	o = 9221120237041090560
	goto h
}
func Fn2057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, q, aE, K, aF, L, N, O, P, Q, R, S, T, aG, U, r int32
	var s, V, t, u, aH, h, v, aI, aJ, W, X, i, Y, w, aK, x int32
	var aL, Z, j, y, aa, ab, ac, k, ad, ae, af, ag, z, l, n, ah int32
	var ai, A, aj, ak, o, aM, d int32
	var aN, b, e, al, am, f, an float64
	var g, B, c, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, C, D int64
	var E, F, az, aA, G, H, p, I, aB, J, aC int64
	_, _, _ = aE, aF, aH
	aD = m.G0
	q = aD - 16
	m.G0 = q
	Fn1616(m, q, l0)
	a = m.M
	aE = base.B2i32(l0 == 2)
	if l0 == 2 {
		goto i
	}
	K = 34167000
j:
	aF = base.B2i32(l0 == 1)
	if l0 == 1 {
		goto k
	}
	L = K
l:
	if l0 != 0 {
		goto m
	}
	N = 34166952
n:
	aN = *(*float64)(unsafe.Add(a, uint32(N)))
	O = base.I32_trunc_sat_f64_u(aN)
	if l0 == 2 {
		goto o
	}
	P = 34169416
p:
	if l0 == 1 {
		goto q
	}
	Q = P
r:
	if l0 != 0 {
		goto s
	}
	R = 34169404
t:
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = S + -1
	if T < 1 {
		goto u
	}
	aG = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	r = aG
	s = T
v:
	V = 1
	t = int32(uint32(s+r+V) >> (uint(V) % 32))
	u = *(*int32)(unsafe.Add(a, uint32(U+O+t<<4)))
	aH = base.B2i32(l1 < u)
	if l1 < u {
		goto w
	}
	h = t
x:
	if l1 < u {
		goto y
	}
	v = s
z:
	if h < v {
		r = h
		s = v
		goto v
	}
	W = h << 4
	X = U
A:
	i = X + O + W
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if l1 < Y {
		d = l1
		goto a
	}
	w = l1 - Y
	b = base.F64_convert_i32_s(w)
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = base.F64_convert_i32_s(x)
	if w < 1 {
		goto c
	}
	if x < 1 {
		goto c
	}
	aL = base.I32_rem_u_s(w, x)
	an = base.F64_convert_i32_u(aL)
B:
	if base.F64_ne(an, float64(0)) != 0 {
		d = l1
		goto a
	}
	if base.F64_ge(base.F64_div(b, e), base.F64_convert_i32_s(aK)) != 0 {
		d = l1
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = aM + l1
a:
	m.G0 = q + 16
	return d
i:
	K = 34166984
	goto j
k:
	L = 34166968
	goto l
m:
	N = L
	goto n
u:
	if S == 0 {
		d = l1
		goto a
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	W = aI
	X = aJ
	goto A
o:
	P = 34169412
	goto p
q:
	Q = 34169408
	goto r
s:
	R = Q
	goto t
w:
	h = r
	goto x
y:
	v = t + -1
	goto z
c:
	g = base.I64_reinterpret_f64(e)
	B = g << 1
	if B == 0 {
		goto d
	}
	if base.F64_ne(e, e) != 0 {
		goto d
	}
	c = base.I64_reinterpret_f64(b)
	Z = 2047
	j = base.I32_wrap_i64(int64(uint64(c)>>52)) & Z
	if j != Z {
		goto C
	}
d:
	al = base.F64_mul(b, e)
	f = base.F64_div(al, al)
b:
	an = f
	goto B
C:
	ao = c << 1
	if uint64(B) < uint64(ao) {
		goto D
	}
	if ao == B {
		goto E
	}
	am = b
F:
	f = am
	goto b
D:
	y = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	if j != 0 {
		goto G
	}
	aa = 0
	ap = c << 12
	if ap < 0 {
		k = aa
		goto H
	}
	aq = ap
	ab = aa
I:
	ac = ab + -1
	ar = aq << 1
	if -1 < ar {
		aq = ar
		ab = ac
		goto I
	}
	k = ac
H:
	as = c << (uint(base.I64_extend_i32_u(1-k)) % 64)
	if y != 0 {
		au = as
		ad = k
		goto e
	}
	av = as
	ae = k
J:
	aw = g << 12
	if 0 <= aw {
		goto K
	}
	z = 0
L:
	C = g << (uint(base.I64_extend_i32_u(1-z)) % 64)
	D = av
	l = ae
	n = z
M:
	if l <= n {
		G = D
		A = l
		goto f
	}
	E = D
	ah = l
N:
	F = E - C
	if F <= -1 {
		az = E
		goto g
	}
	if F != 0 {
		az = F
		goto g
	}
	f = base.F64_mul(b, float64(0))
	goto b
E:
	am = base.F64_mul(b, float64(0))
	goto F
e:
	C = g&4503599627370495 | 4503599627370496
	D = au
	l = ad
	n = y
	goto M
G:
	at = c&4503599627370495 | 4503599627370496
	if y == 0 {
		av = at
		ae = j
		goto J
	}
	au = at
	ad = j
	goto e
K:
	ax = aw
	af = 0
O:
	ag = af + -1
	ay = ax << 1
	if -1 < ay {
		ax = ay
		af = ag
		goto O
	}
	z = ag
	goto L
f:
	H = G - C
	if H <= -1 {
		p = G
		goto h
	}
	if H != 0 {
		p = H
		goto h
	}
	f = base.F64_mul(b, float64(0))
	goto b
P:
	G = aA
	A = n
	goto f
g:
	aA = az << 1
	ai = ah + -1
	if n < ai {
		E = aA
		ah = ai
		goto N
	}
	goto P
h:
	if 4503599627370495 < uint64(p) {
		J = p
		o = A
		goto Q
	}
	I = p
	aj = A
R:
	ak = aj + -1
	aB = I << 1
	if uint64(I) < 2251799813685248 {
		I = aB
		aj = ak
		goto R
	}
	J = aB
	o = ak
Q:
	if o <= 0 {
		goto S
	}
	aC = J + -4503599627370496 | base.I64_extend_i32_u(o)<<52
T:
	f = base.F64_reinterpret_i64(aC | c&int64(-9223372036854775807-1))
	goto b
S:
	aC = int64(uint64(J) >> (uint(base.I64_extend_i32_u(1-o)) % 64))
	goto T
}
func Fn2061(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn1654(m, b+96, b+48, b+32)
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
	Fn1654(m, b+96, b+16, b)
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
func Fn2111(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, q, e, F, i, G, H, f, r, I, s, b, J, K, aq, c int32
	var g, ar, as, at, t, au, L, u, j, av, aw, N, ax, ay, az, aA int32
	var O, P, v, k, aB, aC, aD, Q, aE, d, h, aF, aG, aH, w, aI int32
	var R, x, l, aJ, aK, S, aL, aM, aN, aO, n, T, U, V, W, y int32
	var aP float64
	var aQ, aR, X, z, aS, aT, Y, Z, A, aa, B, ab, ac, o, ad, ae int64
	var af, aU, aV, aW, ag, C, aX, aY, ah, ai, D, aj, E, ak, al, p int64
	var am, an, ao, aZ int64
	_, _, _, _, _, _ = as, ax, aA, aG, aL, aO
	ap = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(aP)
	F = q + e
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	if i < 1 {
		y = e
		goto a
	}
	G = 2147483647
	if uint32(e) < uint32(G) {
		goto h
	}
	H = G
i:
	f = ap
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(H+q+4+f))))
	if uint32(r+-9) < 5 {
		goto c
	}
	if r == 160 {
		goto c
	}
	if r != 32 {
		goto k
	}
c:
	I = f + 1
	if i != I {
		f = I
		goto j
	}
	s = i
l:
	b = i - s
	J = b + 6
	if uint32(J) < 8193 {
		goto m
	}
	K = 195
	aq = m.G0
	c = aq - 32
	m.G0 = c
	g = J
d:
	ar = *(*int32)(unsafe.Add(a, _consts[78]))
	if ar != 0 {
		goto n
	}
	Fn3698(m)
	a = m.M
	goto d
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(y)
	return
h:
	H = e
	goto i
k:
	if f == 0 {
		y = e
		goto a
	}
	s = f
	goto l
b:
	T = q + n
	if b == 0 {
		goto o
	}
	U = 4
	base.MemoryCopy(m, T+U, F+s+U, b)
o:
	V = 0
	if V < b {
		goto p
	}
	W = V
q:
	*(*int32)(unsafe.Add(a, uint32(T))) = W
	y = n
	goto a
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+13)>>3))+uint32(_consts[67]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[4]))))
	v = O * 12
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	aB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	if uint32(aB) <= uint32(k) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5]))) = k + P
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	aD = 195
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(k)>>4)))) = uint8(aD)
	n = k
	goto b
s:
	n = N
	goto b
t:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ay
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	aU = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aU) >> 20)
	az = *(*int32)(unsafe.Add(a, _consts[81]))
	aA = Fn3668(m, az, 33562026, c)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5]))) = j + L
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(j)>>4)))) = uint8(K)
	N = j
	goto e
n:
	as = 0
	aQ = *(*int64)(unsafe.Add(a, _consts[82]))
	aR = *(*int64)(unsafe.Add(a, _consts[83]))
	X = aQ + aR
	z = int64(*(*uint32)(unsafe.Add(a, _consts[84])))
	aS = *(*int64)(unsafe.Add(a, _consts[85]))
	if aS < 51 {
		B = z
		goto v
	}
	aT = *(*int64)(unsafe.Add(a, _consts[86]))
	Y = aT << 1
	Z = 134217728
	if Y < Z {
		goto w
	}
	A = Z
x:
	if z < A {
		goto y
	}
	aa = z
z:
	B = aa
v:
	ab = 134217728
	ac = int64(*(*uint32)(unsafe.Add(a, _consts[79])))
	if uint64(ac) < uint64(ab) {
		goto A
	}
	o = 0
B:
	ad = 1048576
	if uint64(ad) < uint64(o) {
		goto C
	}
	ae = ad
D:
	if uint64(o) < uint64(B) {
		goto E
	}
	af = B
F:
	if X < af {
		goto G
	}
	*(*int64)(unsafe.Add(a, _consts[82])) = 0
	Fn3717(m, X)
	a = m.M
G:
	if uint32(g) < 8193 {
		goto H
	}
	at = Fn3718(m, g, K)
	a = m.M
	N = at
	goto e
w:
	A = Y
	goto x
y:
	aa = A
	goto z
A:
	o = int64(uint64(ab-ac) >> 2)
	goto B
C:
	ae = o
	goto D
E:
	af = ae
	goto F
H:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[67]))))
	au = Fn3716(m, t)
	a = m.M
	if au == 0 {
		goto t
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[4]))))
	u = t * 12
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	av = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	if uint32(av) <= uint32(j) {
		g = L
		goto d
	}
	goto u
r:
	Q = 195
	aE = m.G0
	d = aE - 32
	m.G0 = d
	h = P
f:
	aF = *(*int32)(unsafe.Add(a, _consts[78]))
	if aF != 0 {
		goto I
	}
	Fn3698(m)
	a = m.M
	goto f
J:
	n = S
	goto b
K:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aM
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	aZ = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aZ) >> 20)
	aN = *(*int32)(unsafe.Add(a, _consts[81]))
	aO = Fn3668(m, aN, 33562026, d)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = d + 32
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5]))) = l + R
	aK = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(l)>>4)))) = uint8(Q)
	S = l
	goto g
I:
	aG = 0
	aV = *(*int64)(unsafe.Add(a, _consts[82]))
	aW = *(*int64)(unsafe.Add(a, _consts[83]))
	ag = aV + aW
	C = int64(*(*uint32)(unsafe.Add(a, _consts[84])))
	aX = *(*int64)(unsafe.Add(a, _consts[85]))
	if aX < 51 {
		E = C
		goto M
	}
	aY = *(*int64)(unsafe.Add(a, _consts[86]))
	ah = aY << 1
	ai = 134217728
	if ah < ai {
		goto N
	}
	D = ai
O:
	if C < D {
		goto P
	}
	aj = C
Q:
	E = aj
M:
	ak = 134217728
	al = int64(*(*uint32)(unsafe.Add(a, _consts[79])))
	if uint64(al) < uint64(ak) {
		goto R
	}
	p = 0
S:
	am = 1048576
	if uint64(am) < uint64(p) {
		goto T
	}
	an = am
U:
	if uint64(p) < uint64(E) {
		goto V
	}
	ao = E
W:
	if ag < ao {
		goto X
	}
	*(*int64)(unsafe.Add(a, _consts[82])) = 0
	Fn3717(m, ag)
	a = m.M
X:
	if uint32(h) < 8193 {
		goto Y
	}
	aH = Fn3718(m, h, Q)
	a = m.M
	S = aH
	goto g
N:
	D = ah
	goto O
P:
	aj = D
	goto Q
R:
	p = int64(uint64(ak-al) >> 2)
	goto S
T:
	an = p
	goto U
V:
	ao = an
	goto W
Y:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[67]))))
	aI = Fn3716(m, w)
	a = m.M
	if aI == 0 {
		goto K
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[4]))))
	x = w * 12
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	if uint32(aJ) <= uint32(l) {
		h = R
		goto f
	}
	goto L
p:
	W = b
	goto q
}
func Fn2136(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1514(m, b+32, b+16)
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
	Fn1514(m, b+32, b)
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
func Fn2138(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	y = Fn2085(m, f, c)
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
	Fn1514(m, b+32, b+16)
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
	Fn1514(m, b+32, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	e = b + 32
	goto b
}
func Fn2151(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn3801(m, b+16, b)
	a = m.M
	switch u {
	case 0, 2:
		goto f
	default:
	}
	Fn3694(m, 42, 57000)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn3694(m, 42, 56936)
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
func Fn2161(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[78]))
	if p == N {
		goto a
	}
	q = int32(uint32(b) >> 4)
	if uint32(b) < uint32(p) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[90]))
	r = int32(uint32(b) >> 5)
	s = O + r&134217472 + r&224
	af = *(*int64)(unsafe.Add(a, uint32(s)))
	ag = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if af&(int64(1)<<(uint(base.I64_extend_i32_u(q))%64))&(ag^-1) == 0 {
		goto h
	}
g:
	P = *(*int32)(unsafe.Add(a, _consts[89]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(b)>>9)))) = uint8(Q)
h:
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(R+q))))
	if t == 32 {
		goto a
	}
	if t == 246 {
		goto a
	}
	S = 32
	T = *(*int32)(unsafe.Add(a, _consts[91]))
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
	j = *(*int32)(unsafe.Add(a, _consts[78]))
	if j == w {
		goto b
	}
	k = int32(uint32(c) >> 4)
	if uint32(c) < uint32(j) {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, _consts[90]))
	l = int32(uint32(c) >> 5)
	n = x + l&134217472 + l&224
	ad = *(*int64)(unsafe.Add(a, uint32(n)))
	ae = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if ad&(int64(1)<<(uint(base.I64_extend_i32_u(k))%64))&(ae^-1) == 0 {
		goto l
	}
k:
	y = *(*int32)(unsafe.Add(a, _consts[89]))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(c)>>9)))) = uint8(z)
l:
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+k))))
	switch B + -246 {
	case 0, 2:
		goto b
	default:
	}
	C = 248
	D = *(*int32)(unsafe.Add(a, _consts[91]))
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
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(c)>>4)))) = uint8(C)
	goto c
n:
	if c&8191 != 0 {
		goto c
	}
	goto d
m:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[92]))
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
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(b)>>4)))) = uint8(S)
	goto a
j:
	if b&8191 != 0 {
		goto a
	}
	goto e
i:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[92]))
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
func Fn2177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, u, b, am, K, L, an, c, i, ao, ap, aq, v, ar, l, w int32
	var d, as, at, au, av, aw, x, ax, ay, az, aA, N, n, y, e, aB int32
	var aC, aD, aE, aF, f, j, aG, aH, aI, z, aJ, o, A, g, aK, aL int32
	var aM, aN, aO, B, aP, aQ, aR, aS, k, O, C, P, Q, p, R, D int32
	var q, S, T, r int32
	var aT, aU, U, E, aV, aW, V, W, F, X, G, Y, Z, s, aa, ab int64
	var ac, aX, aY, aZ, ad, H, a0, a1, ae, af, I, ag, J, ah, ai, t int64
	var aj, ak, al, a2 int64
	_, _, _, _, _, _ = ap, ax, aA, aH, aP, aS
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	u = h + l0
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	am = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if b != am {
		p = l0
		goto e
	}
	K = b << 3
	L = K + 8
	if uint32(L) < 8193 {
		goto h
	}
	an = m.G0
	c = an - 32
	m.G0 = c
	i = L
f:
	ao = *(*int32)(unsafe.Add(a, _consts[78]))
	if ao != 0 {
		goto i
	}
	Fn3698(m)
	a = m.M
	goto f
e:
	R = h + p
	*(*int32)(unsafe.Add(a, uint32(R))) = b + 1
	if l2 == 0 {
		r = b
		goto b
	}
	if b < 1 {
		r = b
		goto b
	}
	D = p + b<<2 + h + 8
	q = b
j:
	S = D + -4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T&255 <= l2 {
		r = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T
	if 1 < q {
		D = S
		q = q + -1
		goto j
	}
	r = 0
b:
	*(*int32)(unsafe.Add(a, uint32(R+r<<2)+8)) = l1<<8 | l2
	return p
a:
	O = 2147483647
	if uint32(k) < uint32(O) {
		goto k
	}
	C = O
l:
	P = h + C
	Q = b<<2 + 8
	if Q == 0 {
		goto m
	}
	base.MemoryCopy(m, P, u, Q)
m:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = b << 1
	p = C
	goto e
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+15)>>3))+uint32(_consts[67]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[4]))))
	y = N * 12
	e = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	aB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	if uint32(aB) <= uint32(e) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5]))) = e + n
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[7]))
	aE = 254
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(e)>>4)))) = uint8(aE)
	if n == aC {
		k = e
		goto a
	}
	base.MemoryFill(m, h+e, int32(0), n)
	k = e
	goto a
o:
	k = x
	goto a
p:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ay
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	aX = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aX) >> 20)
	az = *(*int32)(unsafe.Add(a, _consts[81]))
	aA = Fn3668(m, az, 33562026, c)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 32
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5]))) = d + l
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	au = -2
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(d)>>4)))) = uint8(au)
	if l == 0 {
		x = d
		goto c
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aw+d, av, l)
	x = d
	goto c
i:
	ap = 0
	aT = *(*int64)(unsafe.Add(a, _consts[82]))
	aU = *(*int64)(unsafe.Add(a, _consts[83]))
	U = aT + aU
	E = int64(*(*uint32)(unsafe.Add(a, _consts[84])))
	aV = *(*int64)(unsafe.Add(a, _consts[85]))
	if aV < 51 {
		G = E
		goto r
	}
	aW = *(*int64)(unsafe.Add(a, _consts[86]))
	V = aW << 1
	W = 134217728
	if V < W {
		goto s
	}
	F = W
t:
	if E < F {
		goto u
	}
	X = E
v:
	G = X
r:
	Y = 134217728
	Z = int64(*(*uint32)(unsafe.Add(a, _consts[79])))
	if uint64(Z) < uint64(Y) {
		goto w
	}
	s = 0
x:
	aa = 1048576
	if uint64(aa) < uint64(s) {
		goto y
	}
	ab = aa
z:
	if uint64(s) < uint64(G) {
		goto A
	}
	ac = G
B:
	if U < ac {
		goto C
	}
	*(*int64)(unsafe.Add(a, _consts[82])) = 0
	Fn3717(m, U)
	a = m.M
C:
	if uint32(i) < 8193 {
		goto D
	}
	aq = Fn3718(m, i, 0)
	a = m.M
	x = aq
	goto c
s:
	F = V
	goto t
u:
	X = F
	goto v
w:
	s = int64(uint64(Y-Z) >> 2)
	goto x
y:
	ab = s
	goto z
A:
	ac = ab
	goto B
D:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[67]))))
	ar = Fn3716(m, v)
	a = m.M
	if ar == 0 {
		goto p
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[4]))))
	w = v * 12
	d = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	as = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	if uint32(as) <= uint32(d) {
		i = l
		goto f
	}
	goto q
n:
	aF = m.G0
	f = aF - 32
	m.G0 = f
	j = n
g:
	aG = *(*int32)(unsafe.Add(a, _consts[78]))
	if aG != 0 {
		goto E
	}
	Fn3698(m)
	a = m.M
	goto g
F:
	k = B
	goto a
G:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aQ
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	a2 = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(a2) >> 20)
	aR = *(*int32)(unsafe.Add(a, _consts[81]))
	aS = Fn3668(m, aR, 33562026, f)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = f + 32
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5]))) = g + o
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	aM = -2
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(g)>>4)))) = uint8(aM)
	if o == 0 {
		B = g
		goto d
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aO+g, aN, o)
	B = g
	goto d
E:
	aH = 0
	aY = *(*int64)(unsafe.Add(a, _consts[82]))
	aZ = *(*int64)(unsafe.Add(a, _consts[83]))
	ad = aY + aZ
	H = int64(*(*uint32)(unsafe.Add(a, _consts[84])))
	a0 = *(*int64)(unsafe.Add(a, _consts[85]))
	if a0 < 51 {
		J = H
		goto I
	}
	a1 = *(*int64)(unsafe.Add(a, _consts[86]))
	ae = a1 << 1
	af = 134217728
	if ae < af {
		goto J
	}
	I = af
K:
	if H < I {
		goto L
	}
	ag = H
M:
	J = ag
I:
	ah = 134217728
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[79])))
	if uint64(ai) < uint64(ah) {
		goto N
	}
	t = 0
O:
	aj = 1048576
	if uint64(aj) < uint64(t) {
		goto P
	}
	ak = aj
Q:
	if uint64(t) < uint64(J) {
		goto R
	}
	al = J
S:
	if ad < al {
		goto T
	}
	*(*int64)(unsafe.Add(a, _consts[82])) = 0
	Fn3717(m, ad)
	a = m.M
T:
	if uint32(j) < 8193 {
		goto U
	}
	aI = Fn3718(m, j, 0)
	a = m.M
	B = aI
	goto d
J:
	I = ae
	goto K
L:
	ag = I
	goto M
N:
	t = int64(uint64(ah-ai) >> 2)
	goto O
P:
	ak = t
	goto Q
R:
	al = ak
	goto S
U:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[67]))))
	aJ = Fn3716(m, z)
	a = m.M
	if aJ == 0 {
		goto G
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[4]))))
	A = z * 12
	g = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	aK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	if uint32(aK) <= uint32(g) {
		j = o
		goto g
	}
	goto H
k:
	C = k
	goto l
}
func Fn2225(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, c, e, f, p, g, h, q, r, i, s, t, u int32
	var v, w, j, k, d float64
	var x, y, l, z, A, B, C, D int64
	n = m.G0
	b = n - 96
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 31 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c&-129 == 67 {
		goto b
	}
	if c < 5 {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = 0
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(v) == e) == e {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
f:
	m.G0 = b + 96
	return
d:
	Fn3694(m, 42, 25264)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 12
	f = base.I32_trunc_sat_f64_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(f)
	j = float64(0)
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+f)+8))
	if h == p {
		d = j
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	q = Fn2101(m, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_s(q)
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	i = Fn2102(m, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i == -1 {
		d = j
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(g+h+i<<2)))
	if t != 0 {
		goto g
	}
	k = float64(0)
h:
	d = k
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto f
a:
	return
g:
	k = float64(1)
	goto h
}
func Fn2229(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = Fn2101(m, b+48)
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
	g = Fn2102(m, b+32, b+16, b)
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
	Fn3694(m, 42, 54968)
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
func Fn2242(m *base.Module, l0 int32, l1 int32) {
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
	Fn1427(m, b+48)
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
	Fn2279(m, l0, b)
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
	Fn2465(m, b+32, b+16)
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
func Fn2302(m *base.Module, l0 int32, l1 int32) {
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
	Fn1427(m, b+96)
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
	p = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	Fn2272(m, l0, b+64, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	Fn3806(m, b+80, b+32, 401944, 1712672)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	k = Fn3786(m, b+16, 560, 4)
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
	l = Fn3786(m, b, d, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
c:
	m.G0 = b + 2144
	return
a:
	return
}
func Fn2330(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, A, i, j, h, e, B, C, D, E, c, F int32
	var f, k, l, G, n, H, o, p, I, g, J, K, L, q, N, r int32
	var s, t, d, u, O, P, v int64
	var Q, R float64
	w = m.G0
	b = w - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+96)) < 131073 {
		goto a
	}
	Fn1427(m, b+96)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[4]))))
	h = i * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	if uint32(B) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5]))) = e + j
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = 37
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(e)>>4)))) = uint8(D)
	c = e
d:
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(F+c))) = z
	f = c + 32
	k = 0
e:
	l = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	n = G + f
	*(*uint8)(unsafe.Add(a, uint32(n+-16))) = uint8(l)
	s = 0
	*(*int64)(unsafe.Add(a, uint32(n+-24))) = s
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	o = H + f
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(o+-8))) = s
	p = k + 2
	if 2 != p {
		f = f + 32
		k = p
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(I+c)+4)) = 2
	g = A + c
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = Q
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn3723(m, c)
	a = m.M
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	O = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn2464(m, b+80, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+80))
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = R
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto g
	}
	Fn3723(m, c)
	a = m.M
g:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[102]))
	q = Fn3674(m, K, 6)
	a = m.M
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	r = q + N
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 18
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	m.G0 = b + 2144
	return
b:
	return
c:
	E = Fn3696(m, j, 37)
	a = m.M
	c = E
	goto d
}
func Fn2343(m *base.Module, l0 int32, l1 int32) {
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
	Fn1427(m, a+192)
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
	n = *(*int64)(unsafe.Add(b, _consts[103]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = n
	o = *(*int64)(unsafe.Add(b, _consts[104]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = o
	Fn2475(m, a+176, a+96, a+80)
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
	Fn2471(m, a+160, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	e = 4689990350339571712
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	f = 4689989388266897408
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	Fn2327(m, l0, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
}
func Fn2426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn1642(m, H, b, s, f+12)
	a = m.M
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = t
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
	*(*int32)(unsafe.Add(a, _consts[105])) = 28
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
	E = Fn1642(m, Q, g, l, h+12)
	a = m.M
	if E != 0 {
		*(*int32)(unsafe.Add(a, _consts[105])) = E
		i = -1
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = S
	goto c
}
func Fn2434(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = 33561786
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
	l = Fn1421(m, 1160, 4)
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
	*(*int32)(unsafe.Add(a, _consts[105])) = 28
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
	*(*int32)(unsafe.Add(a, _consts[105])) = 28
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
	*(*int32)(unsafe.Add(a, _consts[105])) = 28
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
	*(*int32)(unsafe.Add(a, _consts[105])) = 28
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
	V = Fn1636(m, l0, h+8)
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
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	Y = Fn2431(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	if y == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = b
J:
	*(*int32)(unsafe.Add(a, uint32(Y))) = b
	Fn2432(m)
	a = m.M
	z = b
	goto d
n:
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = 48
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
	N = Fn1637(m, l0, ao&4095)
	a = m.M
	if N != 0 {
		goto O
	}
	goto a
z:
	L = Fn1636(m, l0, f+8)
	a = m.M
	if L != 0 {
		*(*int32)(unsafe.Add(a, _consts[105])) = L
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
	*(*int32)(unsafe.Add(a, _consts[105])) = N
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	ar = *(*int32)(unsafe.Add(a, 0))
	Q = Fn1637(m, l0, ar&4095)
	a = m.M
	if Q != 0 {
		goto Q
	}
	c = 0
	goto c
D:
	P = Fn1636(m, l0, e+8)
	a = m.M
	if P == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = P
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
	*(*int32)(unsafe.Add(a, _consts[105])) = Q
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d + 4
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	S = Fn1637(m, l0, at&4095)
	a = m.M
	if S != 0 {
		goto V
	}
	goto b
G:
	R = Fn1636(m, l0, g+8)
	a = m.M
	if R != 0 {
		*(*int32)(unsafe.Add(a, _consts[105])) = R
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
	*(*int32)(unsafe.Add(a, _consts[105])) = S
	goto b
e:
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = x
	X = ax
	goto I
}
func Fn2446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, l, n, o, A, p, q, r, h, i, s, t, u int32
	var c, v, w, j, d, x, y, B, k, z int32
	if l3 != 0 {
		goto d
	}
	b = 34165696
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 != 0 {
		goto f
	}
	if e != 0 {
		goto a
	}
	return 0
d:
	b = l3
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	return -2
b:
	return k
a:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = 25
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	k = -1
	goto b
f:
	if l2 == 0 {
		k = -2
		goto b
	}
	if e == 0 {
		goto g
	}
	h = l1
	i = e
	s = l2
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(uint32(t) >> 3)
	if 7 < uint32(u+-16|(i>>26+u)) {
		goto a
	}
	c = s + -1
	v = i
	w = t
	j = h + 1
i:
	d = w&255 + -128 | v<<6
	if d < 0 {
		goto j
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if l0 == x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
k:
	return l2 - c
g:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = base.I32_extend8_s(f)
	if g < 0 {
		goto l
	}
	if l0 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
m:
	return base.B2i32(g != 0)
l:
	l = *(*int32)(unsafe.Add(a, _consts[106]))
	if l != 0 {
		o = l
		goto n
	}
	n = 34165668
	*(*int32)(unsafe.Add(a, _consts[106])) = n
	o = n
n:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if A != 0 {
		goto o
	}
	if l0 == 0 {
		k = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g & 57343
	return 1
o:
	p = f + -194
	if 50 < uint32(p) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[107])))
	r = l2 + -1
	if r == 0 {
		z = q
		goto c
	}
	h = l1 + 1
	i = q
	s = r
	goto h
j:
	if c == 0 {
		z = d
		goto c
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if y < -64 {
		c = c + -1
		v = d
		w = y
		j = j + 1
		goto i
	}
	goto a
	goto a
}
func Fn2464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn2463(m, l0, b+112, b+96, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	o = *(*int32)(unsafe.Add(a, _consts[81]))
	p = Fn3668(m, o, 33561868, d)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(A)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 2646 <= uint32(f) {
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
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[108])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn2475(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2474(m, l0, b+96, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	o = *(*int32)(unsafe.Add(a, _consts[81]))
	p = Fn3668(m, o, 33561868, d)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(w)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 2646 <= uint32(f) {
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
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[108])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e), b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn3018(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn529(m, l0, b+128, h, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 208
	return
}
func Fn3042(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn565(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn3202(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1323(m, l0, b+128, h, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 208
	return
}
func Fn3651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = *(*int32)(unsafe.Add(b, _consts[106]))
	if e != 0 {
		g = e
		goto c
	}
	f = 34165668
	*(*int32)(unsafe.Add(b, _consts[106])) = f
	g = f
c:
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	if k != 0 {
		goto d
	}
	if a&-128 == 57216 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[105])) = 25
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
	*(*int32)(unsafe.Add(b, _consts[105])) = 25
	goto f
}
func Fn3653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = Fn3654(m, i, l1, b+280, b+80, b+240)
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
	C = Fn3654(m, l0, l1, b+280, b+80, b+240)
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
func Fn3686(m *base.Module) int32 {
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
	J = *(*int32)(unsafe.Add(a, _consts[109]))
	if -1 < J {
		h = J
		goto a
	}
	K = 1
	i = 33561806
	Fn3642(m)
	a = m.M
	L = Fn1397(m, i, 61)
	a = m.M
	if L != i {
		goto h
	}
	e = 0
i:
	an = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = 1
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
	k = 33561809
	Fn3642(m)
	a = m.M
	R = Fn1397(m, k, 61)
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
	V = 33561573
n:
	if n != 0 {
		goto o
	}
	X = 33561581
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	w = 16
	au = m.G0
	x = au - w
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b
	av = Fn3657(m, b+w, 1024, V, b)
	a = m.M
	m.G0 = x + w
	Y = 33561783
	aw = int32(*(*int8)(unsafe.Add(a, _consts[110])))
	ax = Fn1403(m, 33561786, aw, 4)
	a = m.M
	if ax != 0 {
		goto q
	}
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = 28
	g = ay
r:
	if g == 0 {
		goto d
	}
	ab = 4
	aB = Fn3660(m, b+12, 1, ab, g)
	a = m.M
	if aB != ab {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aC != 1718180436 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = 1
s:
	aI = Fn2454(m, g)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[109]))
	h = aJ
a:
	m.G0 = b + 1040
	return h
h:
	j = 0
	o = L - i
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[111]))))
	if aj != 0 {
		d = j
		goto b
	}
	ak = 0
	p = *(*int32)(unsafe.Add(a, _consts[112]))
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
	al = Fn1402(m, i, q, o)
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
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[113]))))
	if ao != 0 {
		f = l
		goto c
	}
	ap = 0
	t = *(*int32)(unsafe.Add(a, _consts[112]))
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
	aq = Fn1402(m, k, u, s)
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
	V = 33561557
	goto n
o:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if at != 0 {
		goto z
	}
	W = 33561581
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
	*(*int32)(unsafe.Add(a, _consts[109])) = I
	if g == aH {
		h = I
		goto a
	}
	goto s
q:
	Z = 0
	az = Fn2412(m, Y)
	a = m.M
	y = Fn2420(m, b+16, az)
	a = m.M
	if y < Z {
		z = Z
		goto g
	}
	aa = Fn2434(m, y, Y)
	a = m.M
	if aa != 0 {
		z = aa
		goto g
	}
	aA = Fn1425(m, y)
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
func Fn3698(m *base.Module) {
	a := m.M
	var n, b, f, o, p, d, g, h, q, i, c, j, r, s, t, u int32
	var k, e, v, l, w, x int32
	_, _, _, _, _ = o, q, s, v, x
	n = m.G0
	b = n - 16
	m.G0 = b
	f = base.MemoryGrow(m, int32(2048))
	a = m.M
	if f == -1 {
		j = 1
		r = *(*int32)(unsafe.Add(a, _consts[81]))
		s = Fn3647(m, 33561954, 33, j, r)
		a = m.M
		Fn3666(m)
		a = m.M
		Fn2436(m)
		a = m.M
		Fn2413(m, j)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		o = 0
		*(*int64)(unsafe.Add(a, _consts[114])) = 134217728
		*(*int32)(unsafe.Add(a, _consts[0])) = f << 16
		p = *(*int32)(unsafe.Add(a, _consts[115]))
		d = (p + 8191) & -8192
		*(*int32)(unsafe.Add(a, _consts[78])) = d
		*(*int32)(unsafe.Add(a, _consts[79])) = d
		g = d + 65536
		if 134217729 <= uint32(g) {
			*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(g&-1048576) + 1048576
			t = *(*int32)(unsafe.Add(a, _consts[81]))
			u = m.G0
			k = 16
			e = u - k
			m.G0 = e
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
			v = Fn3653(m, t, 33561988, b)
			a = m.M
			m.G0 = e + k
			Fn3666(m)
			a = m.M
			Fn2436(m)
			a = m.M
			Fn2413(m, 1)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			h = base.MemoryGrow(m, int32(300))
			a = m.M
			if h == -1 {
				l = 1
				w = *(*int32)(unsafe.Add(a, _consts[81]))
				x = Fn3647(m, 33561914, 39, l, w)
				a = m.M
				Fn3666(m)
				a = m.M
				Fn2436(m)
				a = m.M
				Fn2413(m, l)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				q = 0
				i = 16
				c = h << (uint(i) % 32)
				*(*int32)(unsafe.Add(a, _consts[7])) = c
				*(*int32)(unsafe.Add(a, _consts[90])) = c + 8388608
				*(*int32)(unsafe.Add(a, _consts[89])) = c + 12582912
				*(*int32)(unsafe.Add(a, _consts[91])) = c + 12845056
				*(*int32)(unsafe.Add(a, _consts[92])) = c + 13369344
				m.G0 = b + i
				return
			}
		}
	}
}
func Fn3710(m *base.Module) {
	a := m.M
	var H, I, n, o, p, J, h, f, K, i, d, L, N, O, P, b int32
	var g, Q, e, R, S, T, j, q, U, V, r, W, s, X, c, k int32
	var Y, t, u, Z, v, w, aa, ab, x, l, ac, ad, y, z, ae, A int32
	var af, B, ag, ah, ai, C, aj, D, E, ak, al, am, an, F, G int32
	var ao, ap, aq, ar, as int64
	var at float64
	_, _, _, _ = H, ae, aj, al
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[78]))
	n = 9
	o = int32(uint32(I) >> (uint(n) % 32))
	p = o & 8388600
	J = *(*int32)(unsafe.Add(a, _consts[79]))
	h = int32(uint32(J) >> (uint(n) % 32))
	if uint32(h) <= uint32(p) {
		goto c
	}
	f = p
g:
	K = *(*int32)(unsafe.Add(a, _consts[89]))
	ao = *(*int64)(unsafe.Add(a, uint32(K+f)))
	if ao == 0 {
		goto d
	}
	i = 0
h:
	d = i | f
	if uint32(d) < uint32(o) {
		goto b
	}
	if uint32(h) <= uint32(d) {
		goto b
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[89]))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+d))))
	if O == L {
		goto b
	}
	P = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = P
	b = d << 9
	g = b + 512
	Q = *(*int32)(unsafe.Add(a, _consts[91]))
	e = int32(uint32(b) >> 13)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+e))))
	switch R + -1 {
	case 0:
		goto i
	case 1:
		x = e
		goto e
	case 2:
		goto j
	default:
	}
a:
	z = *(*int32)(unsafe.Add(a, _consts[117]))
	if z < 1 {
		goto k
	}
	ae = 0
	A = z + -1
	*(*int32)(unsafe.Add(a, _consts[117])) = A
	af = *(*int32)(unsafe.Add(a, _consts[118]))
	B = af + A<<3
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	ah = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn3708(m, ag, ah)
	a = m.M
	goto a
c:
	return
d:
	G = f + 8
	if uint32(G) < uint32(h) {
		f = G
		goto g
	}
	goto c
b:
	F = i + 1
	if F != 8 {
		i = F
		goto h
	}
	goto d
e:
	l = x << 13
	ac = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(l) < uint32(ac) {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, _consts[90]))
	y = ad + int32(uint32(l)>>5)
	ar = *(*int64)(unsafe.Add(a, uint32(y)))
	as = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if ar&(as^-1)&1 == 0 {
		goto a
	}
l:
	Fn3762(m, l, b, g)
	a = m.M
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, _consts[92]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+e*12)+8))
	x = ab
	goto e
i:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[92]))
	j = T + e*12
	q = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if U&8 == S {
		r = e
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+8))
	r = V
m:
	W = base.I32_rem_u_s(b-r<<13, q)
	s = b - W
	if uint32(g) <= uint32(s) {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[78]))
	c = s
	k = X
n:
	if uint32(c) < uint32(k) {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, _consts[90]))
	t = int32(uint32(c) >> 5)
	u = Y + t&134217472 + t&224
	ap = *(*int64)(unsafe.Add(a, uint32(u)))
	aq = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if ap&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aq^-1) == 0 {
		v = k
		goto p
	}
o:
	Fn3762(m, c, b, g)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, _consts[78]))
	v = Z
p:
	w = c + q
	if uint32(w) < uint32(g) {
		c = w
		k = v
		goto n
	}
	goto a
f:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[89]))
	an = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*uint8)(unsafe.Add(a, uint32(am+d))) = uint8(an)
	goto b
k:
	ai = 0
	C = *(*int32)(unsafe.Add(a, _consts[119]))
	if C == ai {
		goto f
	}
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = C + -1
	D = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = (D + 1) & 15
	E = D << 4
	at = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[121])))
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[122])))
	Fn3709(m, at, ak)
	a = m.M
	goto a
	goto f
}
func Fn3715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, z, i, ae, e, c, j, b, A, af, ag, k, B, C, D, r int32
	var ah, ai, f, E, F, s, G, H, l, g, aj, I, d, J, K, L int32
	var ak, al, n, N, O, P, t, am, an, h, Q, R, u, S, T, o int32
	var p, v, U, V, W, X, ao, ap, Y, q, aq, w, ar, x, as, y int32
	var Z, aa int32
	var at, au, av, ab, aw, ax, ay, ac int64
	_ = ap
	ad = 0
	z = 1
	i = l1 << 13
	ae = *(*int32)(unsafe.Add(a, _consts[92]))
	e = ae + l1*12
	c = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	j = l0 << (uint(z) % 32)
	b = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[123]))))
	A = int32(uint32(i) >> 4)
	if 23 < uint32(l0+-32) {
		goto e
	}
	if uint32(b) <= uint32(c) {
		l = c
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))))
	ag = *(*int32)(unsafe.Add(a, _consts[90]))
	k = c
f:
	B = A + k
	C = 1
	D = int32(uint32(B) >> (uint(C) % 32))
	at = *(*int64)(unsafe.Add(a, uint32(ag+D&2147483392+D&224)))
	if base.I32_wrap_i64(int64(uint64(at)>>(uint(base.I64_extend_i32_u(B))%64)))&C == ad {
		l = k
		goto a
	}
	r = k + int32(uint32(af)>>4)
	if uint32(r) < uint32(b) {
		k = r
		goto f
	}
	l = r
a:
	g = l
c:
	if !(uint32(g) < uint32(b)) {
		*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(b)
		return 0
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))))
	I = 4
	d = g + int32(uint32(aj)>>(uint(I)%32))
	J = 1
	K = int32(uint32(i) >> (uint(I) % 32))
	L = l0 << (uint(J) % 32)
	if 23 < uint32(l0+-32) {
		goto g
	}
	if uint32(b) <= uint32(d) {
		o = d
		goto b
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(L)+uint32(_consts[4]))))
	al = *(*int32)(unsafe.Add(a, _consts[90]))
	n = d
h:
	N = K + n
	O = 1
	P = int32(uint32(N) >> (uint(O) % 32))
	aw = *(*int64)(unsafe.Add(a, uint32(al+P&2147483392+P&224)))
	if base.I32_wrap_i64(int64(uint64(aw)>>(uint(base.I64_extend_i32_u(N))%64)))&O == J {
		o = n
		goto b
	}
	t = n + int32(uint32(ak)>>4)
	if uint32(t) < uint32(b) {
		n = t
		goto h
	}
	o = t
b:
	p = o
d:
	v = l0 * 12
	U = 4
	V = g<<(uint(U)%32) + i
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124]))) = V
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5]))) = V
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6]))) = p<<(uint(U)%32) + i
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if W&1 != 0 {
		aa = z
		goto i
	}
	X = 1
	ao = W | X
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ao)
	ap = 0
	Y = *(*int32)(unsafe.Add(a, _consts[125]))
	q = *(*int32)(unsafe.Add(a, _consts[126]))
	aq = *(*int32)(unsafe.Add(a, _consts[127]))
	if q != aq {
		y = q
		Z = Y
		goto j
	}
	if q != 0 {
		goto k
	}
	w = 64
l:
	*(*int32)(unsafe.Add(a, _consts[127])) = w
	ar = 0
	x = Fn1423(m, Y, w<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[125])) = x
	if x == ar {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, _consts[126]))
	y = as
	Z = x
j:
	*(*int32)(unsafe.Add(a, _consts[126])) = y + 1
	*(*int32)(unsafe.Add(a, uint32(Z+y<<2))) = l1
	aa = X
i:
	return aa
e:
	if !(uint32(c) < uint32(b)) {
		g = b
		goto c
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[128]))))
	ai = *(*int32)(unsafe.Add(a, _consts[90]))
	f = c & -64
	E = c
n:
	au = *(*int64)(unsafe.Add(a, uint32(ah<<3+34152032+int32(uint32(f)>>3))))
	F = int32(uint32(A+f) >> 1)
	av = *(*int64)(unsafe.Add(a, uint32(ai+F&2147483392+F&224)))
	ab = au & (int64(-1) << (uint(base.I64_extend_i32_u(E)) % 64)) & (av ^ -1)
	if ab != 0 {
		goto o
	}
	s = f + 64
	if uint32(s) < uint32(b) {
		f = s
		E = s
		goto n
	}
	g = b
	goto c
o:
	G = base.I32_wrap_i64(base.I64_ctz(ab)) + f
	if uint32(G) < uint32(b) {
		goto p
	}
	H = b
q:
	l = H
	goto a
p:
	H = G
	goto q
g:
	if !(uint32(d) < uint32(b)) {
		p = b
		goto d
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(L)+uint32(_consts[128]))))
	an = *(*int32)(unsafe.Add(a, _consts[90]))
	h = d & -64
	Q = d
r:
	ax = *(*int64)(unsafe.Add(a, uint32(am<<3+34152032+int32(uint32(h)>>3))))
	R = int32(uint32(K+h) >> 1)
	ay = *(*int64)(unsafe.Add(a, uint32(an+R&2147483392+R&224)))
	ac = ax & (int64(-1) << (uint(base.I64_extend_i32_u(Q)) % 64)) & (ay ^ 0)
	if ac != 0 {
		goto s
	}
	u = h + 64
	if uint32(u) < uint32(b) {
		h = u
		Q = u
		goto r
	}
	p = b
	goto d
s:
	S = base.I32_wrap_i64(base.I64_ctz(ac)) + h
	if uint32(S) < uint32(b) {
		goto t
	}
	T = b
u:
	o = T
	goto b
t:
	T = S
	goto u
m:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	w = q << 1
	goto l
}
func Fn3717(m *base.Module, l0 int64) {
	a := m.M
	var am, u, c, an, e, ao, v, ap, aq, ar, p, w, x, q, f, y int32
	var z, as, A, at, B, au, av, aw, ax, g int32
	var C, D, E, ay, az, aA, F, r, G, H, s, I, J, K, aB, aC int64
	var L, N, aD, aE, O, d, P, t, Q, R, aF, S, T, U, V, W int64
	var X, Y, Z, aa, b, aG, h, ab, aH, i, ac, aI, j, ad, aJ, k int64
	var ae, aK, l, af, aL, n, ag, aM, o, ah, aN, ai, aO, aj, ak, al int64
	_, _, _, _, _ = ap, as, at, au, av
	am = m.G0
	u = 16
	c = am - u
	m.G0 = c
	an = m.G0
	e = an - u
	m.G0 = e
	ao = *(*int32)(unsafe.Add(a, _consts[129]))
	v = Fn1635(m, ao, 1, e+8)
	a = m.M
	if v == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = v
g:
	m.G0 = e + 16
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = 1
	az = *(*int64)(unsafe.Add(a, _consts[131]))
	aA = *(*int64)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = base.I32_div_s(aq, int32(1000000))
	F = aA*1000 + base.I64_extend_i32_s(ar)
	*(*int64)(unsafe.Add(a, _consts[131])) = F
	r = *(*int64)(unsafe.Add(a, _consts[86]))
	G = r << 3
	H = 1048576
	if uint64(H) < uint64(G) {
		goto h
	}
	s = H
i:
	I = 8388608
	if uint64(s) < uint64(I) {
		goto j
	}
	J = I
k:
	if 8388607 < uint64(r) {
		goto l
	}
	p = base.I32_wrap_i64(J)
m:
	K = F - az
	if 49 < K {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, _consts[84]))
	x = w << 1
	if uint32(p) < uint32(x) {
		f = w
		goto c
	}
	z = x
o:
	*(*int32)(unsafe.Add(a, _consts[84])) = z
a:
	as = 0
	aB = *(*int64)(unsafe.Add(a, _consts[85]))
	A = base.B2i32(8388607 < uint64(r)) & base.B2i32(aB < 51)
	Fn3704(m, A)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, _consts[132]))
	L = 1
	if L < l0 {
		goto p
	}
	N = L
q:
	aD = base.I64_div_s(aC*100, N)
	*(*int64)(unsafe.Add(a, _consts[85])) = aD
	if A != 1 {
		goto d
	}
	at = 0
	B = 1
	aE = *(*int64)(unsafe.Add(a, _consts[133]))
	O = aE + 0
	d = *(*int64)(unsafe.Add(a, _consts[86]))
	P = 134217728
	if uint64(P) < uint64(d) {
		goto r
	}
	t = P
s:
	Q = 268435456
	if uint64(t) < uint64(Q) {
		goto t
	}
	R = Q
u:
	if R < O {
		g = B
		goto b
	}
	au = 0
	aF = *(*int64)(unsafe.Add(a, _consts[134]))
	S = *(*int64)(unsafe.Add(a, _consts[135]))
	T = *(*int64)(unsafe.Add(a, _consts[136]))
	U = *(*int64)(unsafe.Add(a, _consts[137]))
	V = *(*int64)(unsafe.Add(a, _consts[138]))
	W = *(*int64)(unsafe.Add(a, _consts[139]))
	X = *(*int64)(unsafe.Add(a, _consts[140]))
	Y = *(*int64)(unsafe.Add(a, _consts[141]))
	Z = *(*int64)(unsafe.Add(a, _consts[142]))
	if uint64(Z) < uint64(d) {
		goto v
	}
	aa = d
w:
	av = 0
	b = *(*int64)(unsafe.Add(a, _consts[143]))
	aG = *(*int64)(unsafe.Add(a, _consts[144]))
	if b-aG < 8 {
		goto x
	}
	h = d
y:
	if uint64(Y) < uint64(h) {
		goto z
	}
	ab = h
A:
	aH = *(*int64)(unsafe.Add(a, _consts[145]))
	if b-aH < 8 {
		goto B
	}
	i = h
C:
	if uint64(X) < uint64(i) {
		goto D
	}
	ac = i
E:
	aI = *(*int64)(unsafe.Add(a, _consts[146]))
	if b-aI < 8 {
		goto F
	}
	j = i
G:
	if uint64(W) < uint64(j) {
		goto H
	}
	ad = j
I:
	aJ = *(*int64)(unsafe.Add(a, _consts[147]))
	if b-aJ < 8 {
		goto J
	}
	k = j
K:
	if uint64(V) < uint64(k) {
		goto L
	}
	ae = k
M:
	aK = *(*int64)(unsafe.Add(a, _consts[148]))
	if b-aK < 8 {
		goto N
	}
	l = k
O:
	if uint64(U) < uint64(l) {
		goto P
	}
	af = l
Q:
	aL = *(*int64)(unsafe.Add(a, _consts[149]))
	if b-aL < 8 {
		goto R
	}
	n = l
S:
	if uint64(T) < uint64(n) {
		goto T
	}
	ag = n
U:
	aM = *(*int64)(unsafe.Add(a, _consts[150]))
	if b-aM < 8 {
		goto V
	}
	o = n
W:
	if uint64(S) < uint64(o) {
		goto X
	}
	ah = o
Y:
	aN = *(*int64)(unsafe.Add(a, _consts[151]))
	if b-aN < 8 {
		goto Z
	}
	ai = o
aa:
	aO = *(*int64)(unsafe.Add(a, _consts[85]))
	aj = ai << (uint(base.I64_extend_i32_u(base.B2i32(25 < aO))) % 64)
	ak = 268435456
	if uint64(aj) < uint64(ak) {
		goto ab
	}
	al = ak
ac:
	if al < aF {
		g = B
		goto b
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(ax) < 1073741825 {
		g = aw
		goto b
	}
	g = base.B2i32(67108864 < O)
b:
	if g == 0 {
		goto d
	}
	Fn3704(m, 0)
	a = m.M
d:
	m.G0 = c + 16
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	C = *(*int64)(unsafe.Add(a, uint32(e)+8))
	D = 1000000000
	E = base.I64_div_u_s(C, D)
	*(*int64)(unsafe.Add(a, uint32(c))) = E
	ay = C - E*D
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(ay)
	goto g
h:
	s = G
	goto i
j:
	J = s
	goto k
l:
	p = 33554432
	goto m
e:
	z = int32(uint32(y) >> 1)
	goto o
ad:
	if uint32(q) < 1048577 {
		goto a
	}
	y = q
	goto e
c:
	if uint32(f) <= uint32(p) {
		goto a
	}
	if 1048576 < uint32(f) {
		y = f
		goto e
	}
	goto a
n:
	q = *(*int32)(unsafe.Add(a, _consts[84]))
	if 1000 < uint64(K) {
		goto ad
	}
	f = q
	goto c
p:
	N = l0
	goto q
r:
	t = d
	goto s
t:
	R = t
	goto u
v:
	aa = Z
	goto w
x:
	h = aa
	goto y
z:
	ab = Y
	goto A
B:
	i = ab
	goto C
D:
	ac = X
	goto E
F:
	j = ac
	goto G
H:
	ad = W
	goto I
J:
	k = ad
	goto K
L:
	ae = V
	goto M
N:
	l = ae
	goto O
P:
	af = U
	goto Q
R:
	n = af
	goto S
T:
	ag = T
	goto U
V:
	o = ag
	goto W
X:
	ah = S
	goto Y
Z:
	ai = ah
	goto aa
ab:
	al = aj
	goto ac
}
func Fn3721(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, e, f, q, r, g, s, h, i, t, u, v, j, k int32
	var w, c, x, y, z, d, A, B, l, C, D, E int32
	var F, n, G, H, I int64
	o = 0
	b = *(*int32)(unsafe.Add(a, _consts[78]))
	if b == o {
		goto a
	}
	if l1&15 != 0 {
		goto b
	}
	if uint32(l1) < uint32(b) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[90]))
	e = int32(uint32(l1) >> 5)
	f = p + e&134217472 + e&224
	F = *(*int64)(unsafe.Add(a, uint32(f)))
	n = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l1)>>4))) % 64)
	if F&n == 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if G&n == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[89]))
		r = 1
		*(*uint8)(unsafe.Add(a, uint32(q+int32(uint32(l2)>>9)))) = uint8(r)
		return
	}
a:
	return
b:
	if l0 == 0 {
		goto a
	}
	g = int32(uint32(l0) >> 4)
	if uint32(l0) < uint32(b) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[90]))
	h = int32(uint32(l0) >> 5)
	i = s + h&134217472 + h&224
	H = *(*int64)(unsafe.Add(a, uint32(i)))
	I = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if H&(int64(1)<<(uint(base.I64_extend_i32_u(g))%64))&(I^-1) == 0 {
		goto e
	}
d:
	t = *(*int32)(unsafe.Add(a, _consts[89]))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(t+int32(uint32(l0)>>9)))) = uint8(u)
e:
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	j = v + g
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k == 72 {
		goto a
	}
	if k == 246 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[91]))
	c = int32(uint32(l0) >> 13)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+c))))
	switch x + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto a
	}
c:
	E = 72
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(E)
	goto a
g:
	if l0&8191 != 0 {
		goto a
	}
	goto c
f:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[92]))
	d = z + c*12
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if A&8 == y {
		l = c
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = B
h:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	D = base.I32_rem_u_s(l0-l<<13, C)
	if D == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, b, k, l, n, o, p, T, U, g, c, d, e, V, q, h int32
	var r, s, t, u, v, w, x, W, y, z, A, B, C, D, E, F int32
	var G, X, Y, H int32
	var i, I, J, K, L, N, f, O, P, Z, aa, j, Q, R, ab, ac int64
	_, _ = U, X
	S = 0
	b = *(*int32)(unsafe.Add(a, _consts[152]))
	if b == S {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[153]))
	l = b + -1
	i = base.I64_extend_i32_u(l0)<<8 | base.I64_extend_i32_u(l1&255) | int64(-9223372036854775807-1)
	I = 33
	J = (int64(uint64(i)>>(uint(I)%64)) ^ i) * -49064778989728563
	n = l & base.I32_wrap_i64(int64(uint64(J)>>(uint(I)%64))^J)
	K = *(*int64)(unsafe.Add(a, uint32(k+n<<3)))
	if K == 0 {
		goto a
	}
	L = K
	o = n
b:
	if L != i {
		goto c
	}
	return 0
a:
	T = *(*int32)(unsafe.Add(a, _consts[154]))
	if T<<1 < b {
		y = b
		goto d
	}
	U = 0
	g = *(*int32)(unsafe.Add(a, _consts[153]))
	c = *(*int32)(unsafe.Add(a, _consts[152]))
	if c != 0 {
		goto e
	}
	d = 1024
f:
	e = Fn1424(m, d, 8)
	a = m.M
	if e == 0 {
		goto g
	}
	V = 0
	*(*int32)(unsafe.Add(a, _consts[152])) = d
	*(*int32)(unsafe.Add(a, _consts[153])) = e
	if g == V {
		goto h
	}
	if c < 1 {
		goto i
	}
	q = d + -1
	h = 0
j:
	f = *(*int64)(unsafe.Add(a, uint32(g+h<<3)))
	if f == 0 {
		goto k
	}
	O = 33
	P = (int64(uint64(f)>>(uint(O)%64)) ^ f) * -49064778989728563
	r = q & base.I32_wrap_i64(int64(uint64(P)>>(uint(O)%64))^P)
	s = e + r<<3
	Z = *(*int64)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		w = s
		goto l
	}
	t = r
m:
	u = (t + 1) & q
	v = e + u<<3
	aa = *(*int64)(unsafe.Add(a, uint32(v)))
	if aa != 0 {
		t = u
		goto m
	}
	w = v
l:
	*(*int64)(unsafe.Add(a, uint32(w))) = f
k:
	x = h + 1
	if x != c {
		h = x
		goto j
	}
i:
	Fn1422(m, g)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, _consts[152]))
	y = W
d:
	z = *(*int32)(unsafe.Add(a, _consts[153]))
	A = y + -1
	j = base.I64_extend_i32_u(l0)<<8 | base.I64_extend_i32_u(l1&255) | int64(-9223372036854775807-1)
	Q = 33
	R = (int64(uint64(j)>>(uint(Q)%64)) ^ j) * -49064778989728563
	B = A & base.I32_wrap_i64(int64(uint64(R)>>(uint(Q)%64))^R)
	C = z + B<<3
	ab = *(*int64)(unsafe.Add(a, uint32(C)))
	if ab == 0 {
		G = C
		goto n
	}
	D = B
o:
	E = (D + 1) & A
	F = z + E<<3
	ac = *(*int64)(unsafe.Add(a, uint32(F)))
	if ac != 0 {
		D = E
		goto o
	}
	G = F
n:
	*(*int64)(unsafe.Add(a, uint32(G))) = j
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[154]))
	H = 1
	*(*int32)(unsafe.Add(a, _consts[154])) = Y + H
	return H
c:
	p = (o + 1) & l
	N = *(*int64)(unsafe.Add(a, uint32(k+p<<3)))
	if N != 0 {
		L = N
		o = p
		goto b
	}
	goto a
g:
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = c << 1
	goto f
}
func Fn3733(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var d, c, x, g, h, i, j, k, l, n, o, y, e, p, z, A int32
	var b int32
	var q float64
	var f, r, s, t, u, v, B, w, C, D int64
	d = 1
	if uint32(l1) < 3 {
		b = d
		goto a
	}
	if l1 != 4 {
		q = l0
		goto d
	}
	if base.F64_lt(l0, float64(2.251799813685248e+15)) != 0 {
		b = d
		goto a
	}
	q = base.F64_add(l0, float64(-2.251799813685248e+15))
d:
	c = base.I32_trunc_sat_f64_s(q)
	if c == 0 {
		b = d
		goto a
	}
	if c < 1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(x) <= uint32(c) {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[152]))
	if h == g {
		b = g
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[153]))
	k = h + -1
	f = base.I64_extend_i32_u(c)<<8 | base.I64_extend_i32_u(l1&255) | int64(-9223372036854775807-1)
	r = 33
	s = (int64(uint64(f)>>(uint(r)%64)) ^ f) * -49064778989728563
	l = k & base.I32_wrap_i64(int64(uint64(s)>>(uint(r)%64))^s)
	t = *(*int64)(unsafe.Add(a, uint32(j+l<<3)))
	if t == 0 {
		b = i
		goto a
	}
	n = l
	u = t
e:
	if u != f {
		goto f
	}
	return 1
a:
	return b
b:
	y = *(*int32)(unsafe.Add(a, _consts[90]))
	e = y + int32(uint32(c)>>5)&134217696
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	p = int32(uint32(c) >> 4)
	w = int64(1) << (uint(base.I64_extend_i32_u(p)) % 64)
	if B&w == 0 {
		b = 0
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[155]))
	if A == z {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(C&w == 0) == 0 {
		goto c
	}
	return 1
f:
	o = (n + 1) & k
	v = *(*int64)(unsafe.Add(a, uint32(j+o<<3)))
	if base.B2i32(v == 0) == 0 {
		n = o
		u = v
		goto e
	}
	b = i
	goto a
c:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	b = base.I32_wrap_i64(int64(uint64(D)>>(uint(base.I64_extend_i32_u(p&63))%64))) & 1
	goto a
}
func Fn3741(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	T = *(*int32)(unsafe.Add(a, _consts[78]))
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
	W = *(*int32)(unsafe.Add(a, _consts[156]))
	if W != 0 {
		goto l
	}
	Fn3709(m, j, s)
	a = m.M
b:
	if N == 0 {
		goto a
	}
	k = base.F64_convert_i32_u(N)
	x = 6
	ac = *(*int32)(unsafe.Add(a, _consts[156]))
	if ac != 0 {
		goto m
	}
	Fn3709(m, k, x)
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
	ai = *(*int32)(unsafe.Add(a, _consts[156]))
	if ai != 0 {
		goto o
	}
	Fn3709(m, f, b)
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
	X = *(*int32)(unsafe.Add(a, _consts[78]))
	if t < 1 {
		goto r
	}
	if !(uint32(t) < uint32(X)) {
	}
r:
	Y = 0
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	v = *(*int32)(unsafe.Add(a, _consts[119]))
	if v == 16 {
		c = u << 4
		Z = 0
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = Z
		aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = s
		an = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
		*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))) = j
		*(*int32)(unsafe.Add(a, _consts[120])) = (u + 1) & 15
		Fn3709(m, an, aa)
		a = m.M
		goto b
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = v + 1
	w = (u + v) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[157]))) = ab
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122]))) = s
	*(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[121]))) = j
	goto q
m:
	y = base.I32_trunc_sat_f64_s(k)
	if y != 0 {
		goto s
	}
t:
	goto a
s:
	ad = *(*int32)(unsafe.Add(a, _consts[78]))
	if y < 1 {
		goto u
	}
	if !(uint32(y) < uint32(ad)) {
	}
u:
	ae = 0
	z = *(*int32)(unsafe.Add(a, _consts[120]))
	A = *(*int32)(unsafe.Add(a, _consts[119]))
	if A == 16 {
		d = z << 4
		af = 0
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157]))) = af
		ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122]))) = x
		ao = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
		*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[121]))) = k
		*(*int32)(unsafe.Add(a, _consts[120])) = (z + 1) & 15
		Fn3709(m, ao, ag)
		a = m.M
		goto a
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = A + 1
	B = (z + A) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[157]))) = ah
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[122]))) = x
	*(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[121]))) = k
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
	P = *(*int32)(unsafe.Add(a, _consts[78]))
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
	C = *(*int32)(unsafe.Add(a, _consts[120]))
	D = *(*int32)(unsafe.Add(a, _consts[119]))
	if D != 16 {
		goto y
	}
	e = C << 4
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122]))) = b
	ap = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[121]))) = f
	*(*int32)(unsafe.Add(a, _consts[120])) = (C + 1) & 15
	Fn3709(m, ap, al)
	a = m.M
	goto d
c:
	goto d
y:
	am = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = D + 1
	E = (C + D) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[157]))) = am
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[122]))) = b
	*(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[121]))) = f
	goto c
}
func Fn3750(m *base.Module, l0 int32) {
	a := m.M
	var A, c, b, n, o, g, B, C, D, E, F, j, G, H, I, k int32
	var J, K, p, L, N, O, P, Q, R, e, S, T, q, d, U, r int32
	var V, W, X, s, Y, Z, t, u, l, aa, h, ab, ac, v, ad, w int32
	var x int32
	var ae, f, af, ag, y, ah, ai, i, aj, z int64
	_, _ = O, V
	if l0 < 1 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[90]))
	c = A
	b = l0
g:
	n = int32(uint32(b) >> 5)
	ae = *(*int64)(unsafe.Add(a, uint32(c+n&67108608+n&224)))
	o = int32(uint32(b) >> 4)
	f = int64(1) << (uint(base.I64_extend_i32_u(o)) % 64)
	if ae&f == 0 {
		goto d
	}
	g = c + int32(uint32(b)>>8)&8388604<<3
	af = *(*int64)(unsafe.Add(a, uint32(g)))
	if af&f == 0 {
		goto c
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[155]))
	if C == B {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if ag&f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = 1
h:
	y = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if y&f != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = y | f
c:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[78]))
	if E == D {
		e = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[91]))
	j = int32(uint32(b) >> 13)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+j))))
	switch G + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		e = c
	}
a:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(T+b)))
	if S < q {
		c = e
		b = q
		goto g
	}
d:
	if l0 < 1 {
		goto e
	}
	d = l0
k:
	U = *(*int32)(unsafe.Add(a, _consts[90]))
	r = int32(uint32(d) >> 5)
	ah = *(*int64)(unsafe.Add(a, uint32(U+r&67108608+r&224)))
	if int64(uint64(ah)>>(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&1 == 0 {
		goto e
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(W+d)+4))
	s = 195
	Fn3706(m, base.F64_convert_i32_u(X), s)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+d)+8))
	Fn3706(m, base.F64_convert_i32_u(Z), s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = t + d
	l = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if l < 1 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[90]))
	h = aa + int32(uint32(l)>>5)&67108832
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	i = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l)>>4))) % 64)
	if ai&i == 0 {
		goto b
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[155]))
	if ac == ab {
		goto l
	}
	aj = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if aj&i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = 1
l:
	z = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if z&i != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = z | i
b:
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if v == 0 {
		w = t
		goto m
	}
	Fn3706(m, base.F64_convert_i32_s(v), 72)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	w = ad
m:
	x = *(*int32)(unsafe.Add(a, uint32(w+d)))
	if 0 < x {
		d = x
		goto k
	}
e:
	return
f:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = 253
	*(*uint8)(unsafe.Add(a, uint32(P+o))) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, _consts[90]))
	e = R
	goto a
j:
	if b&8191 != 0 {
		e = c
		goto a
	}
	goto f
i:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[92]))
	k = I + j*12
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if J&8 == H {
		p = j
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	p = K
n:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	N = base.I32_rem_u_s(b-p<<13, L)
	if N == 0 {
		goto f
	}
	e = c
	goto a
}
func Fn3762(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, G, H, I, j, J, K, L, N, O, k, x, l, y, z, n int32
	var A, P, Q, R, o, B, C, b, e, p, S, q, T, U, r, s int32
	var c, V, W, X, t, Y, f, D, Z, u, v, d, aa, ab, ac, w int32
	var E int32
	var g int64
	var h, ad, i, ae float64
	_, _, _ = P, U, Z
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(l0)>>4)))))
	switch H + -245 {
	case 0, 1, 4:
		goto b
	default:
	case 5:
		goto f
	}
	Fn3751(m, l0)
	a = m.M
b:
	return
f:
	I = *(*int32)(unsafe.Add(a, _consts[91]))
	j = int32(uint32(l0) >> 13)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+j))))
	switch J + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		k = F
	}
d:
	x = k + l0
	if uint32(x) < uint32(l2) {
		goto i
	}
	l = l2
j:
	y = l1 - l0
	if uint32(l1) < uint32(y) {
		goto k
	}
	z = y
l:
	n = z&-8 + l0
	if uint32(l) <= uint32(n) {
		goto b
	}
	A = int32(uint32(l-n) >> 3)
	if A == 0 {
		goto b
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, _consts[78]))
	o = Q + n
	B = A
m:
	g = *(*int64)(unsafe.Add(a, uint32(o)))
	if uint64(g) < 18444492273895866368 {
		goto a
	}
	C = base.I32_wrap_i64(int64(uint64(g) >> 43))
	b = C & 255
	if uint32(b) < 3 {
		goto a
	}
	e = base.I32_wrap_i64(g)
	if b != 4 {
		goto n
	}
	if g&4398046511104 == 0 {
		goto a
	}
	h = base.F64_add(base.F64_convert_i32_u(e), float64(2.251799813685248e+15))
	p = 4
	S = *(*int32)(unsafe.Add(a, _consts[156]))
	if S != 0 {
		goto o
	}
	Fn3709(m, h, p)
	a = m.M
a:
	E = B + -1
	if E != 0 {
		o = o + 8
		B = E
		goto m
	}
	goto b
h:
	N = *(*int32)(unsafe.Add(a, _consts[92]))
	O = *(*int32)(unsafe.Add(a, uint32(N+j*12)+8))
	k = O << 13
	goto d
g:
	K = *(*int32)(unsafe.Add(a, _consts[92]))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K+j*12))))
	k = L
	goto d
i:
	l = x
	goto j
k:
	z = 0
	goto l
n:
	if e == 0 {
		goto a
	}
	if uint32(R) <= uint32(e) {
		goto p
	}
	if C&127 == 67 {
		goto a
	}
p:
	i = base.F64_convert_i32_u(e)
	Y = *(*int32)(unsafe.Add(a, _consts[156]))
	if Y != 0 {
		goto q
	}
	Fn3709(m, i, b)
	a = m.M
e:
	goto a
o:
	q = base.I32_trunc_sat_f64_s(h)
	if q == 0 {
	}
	T = *(*int32)(unsafe.Add(a, _consts[78]))
	if q < 1 {
		goto r
	}
	if !(uint32(q) < uint32(T)) {
	}
r:
	U = 0
	r = *(*int32)(unsafe.Add(a, _consts[120]))
	s = *(*int32)(unsafe.Add(a, _consts[119]))
	if s == 16 {
		c = r << 4
		V = 0
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = V
		W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = p
		ad = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
		*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))) = h
		*(*int32)(unsafe.Add(a, _consts[120])) = (r + 1) & 15
		Fn3709(m, ad, W)
		a = m.M
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = s + 1
	t = (r + s) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[157]))) = X
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[122]))) = p
	*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[121]))) = h
	goto a
q:
	f = base.I32_trunc_sat_f64_s(i)
	if f != 0 {
		goto s
	}
	if b != 4 {
		goto c
	}
s:
	D = *(*int32)(unsafe.Add(a, _consts[78]))
	if b&-129 != 67 {
		goto t
	}
	if uint32(f) < uint32(D) {
		goto c
	}
t:
	if f < 1 {
		goto u
	}
	if !(uint32(f) < uint32(D)) {
	}
u:
	Z = 0
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	v = *(*int32)(unsafe.Add(a, _consts[119]))
	if v != 16 {
		goto v
	}
	d = u << 4
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157]))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122]))) = b
	ae = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[121]))) = i
	*(*int32)(unsafe.Add(a, _consts[120])) = (u + 1) & 15
	Fn3709(m, ae, ab)
	a = m.M
	goto e
c:
	goto e
v:
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = v + 1
	w = (u + v) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[157]))) = ac
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122]))) = b
	*(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[121]))) = i
	goto c
}
func Fn3763(m *base.Module, l0 int32) {
	a := m.M
	var c, e, X, f, Y, Z, aa, k, z, ab, ac, A, ad, B, ae, b int32
	var l, af, C, D, ag, ah, ai, aj, n, ak, al, am, an, ao, o, E int32
	var p, F, G, q, H, ap, aq, ar, r, I, J, s, g, K, as, L int32
	var N, at, au, O, d, av, aw, P, ax, ay, az, aA, t, aB, aC, aD int32
	var aE, aF, u, Q, v, R, S, w, T, aG, aH, aI, x, U, V, y int32
	var h, W int32
	var aJ, aK, i, aL, aM, j int64
	_, _ = ap, aG
	c = l0 << 9
	e = c + 512
	X = *(*int32)(unsafe.Add(a, _consts[91]))
	f = int32(uint32(c) >> 13)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+f))))
	switch Y + -1 {
	case 0:
		goto i
	case 1:
		O = f
		goto f
	case 2:
		goto j
	default:
	}
c:
	return
f:
	d = O << 13
	av = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(d) < uint32(av) {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, _consts[90]))
	P = aw + int32(uint32(d)>>5)
	aL = *(*int64)(unsafe.Add(a, uint32(P)))
	aM = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if aL&(aM^-1)&1 == 0 {
		goto c
	}
k:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(d)>>4)))))
	switch az + -245 {
	case 0, 1, 4:
		goto d
	default:
	case 5:
		goto l
	}
	Fn3751(m, d)
	a = m.M
d:
	goto c
j:
	at = *(*int32)(unsafe.Add(a, _consts[92]))
	au = *(*int32)(unsafe.Add(a, uint32(at+f*12)+8))
	O = au
	goto f
i:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[92]))
	k = aa + f*12
	z = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if ab&8 == Z {
		A = f
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)+8))
	A = ac
m:
	ad = base.I32_rem_u_s(c-A<<13, z)
	B = c - ad
	if uint32(e) <= uint32(B) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[78]))
	b = B
	l = ae
n:
	if uint32(b) < uint32(l) {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, _consts[90]))
	C = int32(uint32(b) >> 5)
	D = af + C&134217472 + C&224
	aJ = *(*int64)(unsafe.Add(a, uint32(D)))
	aK = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if aJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(aK^-1) == 0 {
		L = l
		goto p
	}
o:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(b)>>4)))))
	switch ai + -245 {
	case 0, 1, 4:
		goto e
	default:
	case 5:
		goto q
	}
	Fn3751(m, b)
	a = m.M
e:
	as = *(*int32)(unsafe.Add(a, _consts[78]))
	L = as
p:
	N = b + z
	if uint32(N) < uint32(e) {
		b = N
		l = L
		goto n
	}
	goto c
q:
	aj = *(*int32)(unsafe.Add(a, _consts[91]))
	n = int32(uint32(b) >> 13)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+n))))
	switch ak + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		o = ag
	}
g:
	E = o + b
	if uint32(E) < uint32(e) {
		goto t
	}
	p = e
u:
	F = c - b
	if uint32(c) < uint32(F) {
		goto v
	}
	G = F
w:
	q = G&-8 + b
	if uint32(p) <= uint32(q) {
		goto e
	}
	H = int32(uint32(p-q) >> 3)
	if H == 0 {
		goto e
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*int32)(unsafe.Add(a, _consts[78]))
	r = aq + q
	I = H
x:
	i = *(*int64)(unsafe.Add(a, uint32(r)))
	if uint64(i) < 18444492273895866368 {
		goto a
	}
	J = base.I32_wrap_i64(int64(uint64(i) >> 43))
	s = J & 255
	if uint32(s) < 3 {
		goto a
	}
	g = base.I32_wrap_i64(i)
	if s != 4 {
		goto y
	}
	if i&4398046511104 == 0 {
		goto a
	}
	Fn3706(m, base.F64_add(base.F64_convert_i32_u(g), float64(2.251799813685248e+15)), 4)
	a = m.M
a:
	K = I + -1
	if K != 0 {
		r = r + 8
		I = K
		goto x
	}
	goto e
s:
	an = *(*int32)(unsafe.Add(a, _consts[92]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+n*12)+8))
	o = ao << 13
	goto g
r:
	al = *(*int32)(unsafe.Add(a, _consts[92]))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al+n*12))))
	o = am
	goto g
t:
	p = E
	goto u
v:
	G = 0
	goto w
y:
	if g == 0 {
		goto a
	}
	if uint32(ar) <= uint32(g) {
		goto z
	}
	if J&127 == 67 {
		goto a
	}
z:
	Fn3706(m, base.F64_convert_i32_u(g), s)
	a = m.M
	goto a
l:
	aA = *(*int32)(unsafe.Add(a, _consts[91]))
	t = int32(uint32(d) >> 13)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+t))))
	switch aB + -1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
		u = ax
	}
h:
	Q = u + d
	if uint32(Q) < uint32(e) {
		goto C
	}
	v = e
D:
	R = c - d
	if uint32(c) < uint32(R) {
		goto E
	}
	S = R
F:
	w = S&-8 + d
	if uint32(v) <= uint32(w) {
		goto d
	}
	T = int32(uint32(v-w) >> 3)
	if T == 0 {
		goto d
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*int32)(unsafe.Add(a, _consts[78]))
	x = aH + w
	U = T
G:
	j = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(j) < 18444492273895866368 {
		goto b
	}
	V = base.I32_wrap_i64(int64(uint64(j) >> 43))
	y = V & 255
	if uint32(y) < 3 {
		goto b
	}
	h = base.I32_wrap_i64(j)
	if y != 4 {
		goto H
	}
	if j&4398046511104 == 0 {
		goto b
	}
	Fn3706(m, base.F64_add(base.F64_convert_i32_u(h), float64(2.251799813685248e+15)), 4)
	a = m.M
b:
	W = U + -1
	if W != 0 {
		x = x + 8
		U = W
		goto G
	}
	goto d
B:
	aE = *(*int32)(unsafe.Add(a, _consts[92]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+t*12)+8))
	u = aF << 13
	goto h
A:
	aC = *(*int32)(unsafe.Add(a, _consts[92]))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC+t*12))))
	u = aD
	goto h
C:
	v = Q
	goto D
E:
	S = 0
	goto F
H:
	if h == 0 {
		goto b
	}
	if uint32(aI) <= uint32(h) {
		goto I
	}
	if V&127 == 67 {
		goto b
	}
I:
	Fn3706(m, base.F64_convert_i32_u(h), y)
	a = m.M
	goto b
}
func Fn3767(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b float64
	var g, h, i, j, k, c, l int64
	var s, n, o, d, t, u, v, e, w, f, p, q, x, r int32
	_ = s
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = g + -1
	if 3 < uint64(h) {
		goto a
	}
	switch base.I32_wrap_i64(h) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto d
	}
	i = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(i) {
		goto e
	}
	j = i
f:
	c = j
b:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	r = x + l0
	*(*int32)(unsafe.Add(a, uint32(r))) = l1 + 1
	if c == 0 {
		goto g
	}
	l = c
h:
	*(*int64)(unsafe.Add(a, uint32(r+l1<<3)+16)) = l
	return
a:
	c = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
d:
	if base.F64_ge(b, float64(0)) == 0 {
		goto i
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
i:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	q = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
j:
	c = base.I64_extend_i32_u(q) | -2212217395085312
	goto b
e:
	j = 9221120237041090560
	goto f
c:
	s = 0
	n = 4
	o = int32(*(*uint16)(unsafe.Add(a, _consts[4])))
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(t) <= uint32(d) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = d + o
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(d)>>4)))) = uint8(n)
	e = d
l:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + w
	k = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = base.F64_lt(b, float64(0))
	if uint64(k) < 4294967296 {
		goto m
	}
	p = 2
n:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	q = e
	goto j
k:
	v = Fn3696(m, o, n)
	a = m.M
	e = v
	goto l
m:
	p = 1
	goto n
g:
	l = -2243003720663040
	goto h
}
func Fn3768(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b float64
	var g, h, i, j, k, c, l int64
	var s, n, o, d, t, u, v, e, w, f, p, q, x, r int32
	_ = s
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = g + -1
	if 3 < uint64(h) {
		goto a
	}
	switch base.I32_wrap_i64(h) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto d
	}
	i = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(i) {
		goto e
	}
	j = i
f:
	c = j
b:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	r = x + l0
	*(*int32)(unsafe.Add(a, uint32(r))) = l1 + 1
	if c == 0 {
		goto g
	}
	l = c
h:
	*(*int64)(unsafe.Add(a, uint32(r+l1<<3)+16)) = l
	return
a:
	c = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
d:
	if base.F64_ge(b, float64(0)) == 0 {
		goto i
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
i:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	q = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
j:
	c = base.I64_extend_i32_u(q) | -2212217395085312
	goto b
e:
	j = 9221120237041090560
	goto f
c:
	s = 0
	n = 4
	o = int32(*(*uint16)(unsafe.Add(a, _consts[4])))
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(t) <= uint32(d) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = d + o
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(d)>>4)))) = uint8(n)
	e = d
l:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + w
	k = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = base.F64_lt(b, float64(0))
	if uint64(k) < 4294967296 {
		goto m
	}
	p = 2
n:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	q = e
	goto j
k:
	v = Fn3696(m, o, n)
	a = m.M
	e = v
	goto l
m:
	p = 1
	goto n
g:
	l = -2243003720663040
	goto h
}
func Fn3773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, A, al, c, e, am, an, ao, o, ap, B, p, g, aq, ar, C int32
	var as, at, au, av, D, E, q, h, aw, ax, ay, F, az, d, f, aA int32
	var aB, aC, r, aD, G, s, i, aE, aF, H, aG, aH, aI, aJ, b, I int32
	var J, j, K, L, aK, N, aL, O, t, P, aM, aN, Q, aO, R int32
	var aP, aQ, S, u, aR, aS, T, U, v, V, w, W, X, k, Y, Z int64
	var aa, aT, aU, aV, ab, x, aW, aX, ac, ad, y, ae, z, af, ag, l int64
	var ah, ai, aj, aY, ak int64
	_, _, _, _, _, _ = an, as, av, aB, aG, aJ
	n = l1 << 4
	if uint32(n) < 8192 {
		goto g
	}
	A = 37
	al = m.G0
	c = al - 32
	m.G0 = c
	e = n | 8
b:
	am = *(*int32)(unsafe.Add(a, _consts[78]))
	if am != 0 {
		goto h
	}
	Fn3698(m)
	a = m.M
	goto b
a:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(J+b))) = l0
	if l1 == I {
		R = J
		goto i
	}
	if l1 == 1 {
		P = I
		goto j
	}
	j = b + 32
	K = 0
k:
	L = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	N = aK + j
	*(*uint8)(unsafe.Add(a, uint32(N+-16))) = uint8(L)
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(N+-24))) = ak
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	O = aL + j
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(O+-8))) = ak
	t = K + 2
	if l1&-2 != t {
		j = j + 32
		K = t
		goto k
	}
	if l1&1 == 0 {
		goto l
	}
	P = t
j:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = aN + b + P<<4
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+16)) = uint8(aM)
l:
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	R = aO
i:
	*(*int32)(unsafe.Add(a, uint32(R+b)+4)) = l1
	return b
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>3))+uint32(_consts[158]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[4]))))
	q = D * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	if uint32(aw) <= uint32(h) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5]))) = h + E
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	ay = 37
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(h)>>4)))) = uint8(ay)
	b = h
	goto a
n:
	b = C
	goto a
o:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = at
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aT = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aT) >> 20)
	au = *(*int32)(unsafe.Add(a, _consts[81]))
	av = Fn3668(m, au, 33562026, c)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 32
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5]))) = g + B
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(g)>>4)))) = uint8(A)
	C = g
	goto c
h:
	an = 0
	aP = *(*int64)(unsafe.Add(a, _consts[82]))
	aQ = *(*int64)(unsafe.Add(a, _consts[83]))
	S = aP + aQ
	u = int64(*(*uint32)(unsafe.Add(a, _consts[84])))
	aR = *(*int64)(unsafe.Add(a, _consts[85]))
	if aR < 51 {
		w = u
		goto q
	}
	aS = *(*int64)(unsafe.Add(a, _consts[86]))
	T = aS << 1
	U = 134217728
	if T < U {
		goto r
	}
	v = U
s:
	if u < v {
		goto t
	}
	V = u
u:
	w = V
q:
	W = 134217728
	X = int64(*(*uint32)(unsafe.Add(a, _consts[79])))
	if uint64(X) < uint64(W) {
		goto v
	}
	k = 0
w:
	Y = 1048576
	if uint64(Y) < uint64(k) {
		goto x
	}
	Z = Y
y:
	if uint64(k) < uint64(w) {
		goto z
	}
	aa = w
A:
	if S < aa {
		goto B
	}
	*(*int64)(unsafe.Add(a, _consts[82])) = 0
	Fn3717(m, S)
	a = m.M
B:
	if uint32(e) < 8193 {
		goto C
	}
	ao = Fn3718(m, e, A)
	a = m.M
	C = ao
	goto c
r:
	v = T
	goto s
t:
	V = v
	goto u
v:
	k = int64(uint64(W-X) >> 2)
	goto w
x:
	Z = k
	goto y
z:
	aa = Z
	goto A
C:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[67]))))
	ap = Fn3716(m, o)
	a = m.M
	if ap == 0 {
		goto o
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[4]))))
	p = o * 12
	g = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	if uint32(aq) <= uint32(g) {
		e = B
		goto b
	}
	goto p
m:
	F = 37
	az = m.G0
	d = az - 32
	m.G0 = d
	f = E
d:
	aA = *(*int32)(unsafe.Add(a, _consts[78]))
	if aA != 0 {
		goto D
	}
	Fn3698(m)
	a = m.M
	goto d
E:
	b = H
	goto a
F:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aH
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	aY = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aY) >> 20)
	aI = *(*int32)(unsafe.Add(a, _consts[81]))
	aJ = Fn3668(m, aI, 33562026, d)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = d + 32
	goto E
f:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5]))) = i + G
	aF = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(i)>>4)))) = uint8(F)
	H = i
	goto e
D:
	aB = 0
	aU = *(*int64)(unsafe.Add(a, _consts[82]))
	aV = *(*int64)(unsafe.Add(a, _consts[83]))
	ab = aU + aV
	x = int64(*(*uint32)(unsafe.Add(a, _consts[84])))
	aW = *(*int64)(unsafe.Add(a, _consts[85]))
	if aW < 51 {
		z = x
		goto G
	}
	aX = *(*int64)(unsafe.Add(a, _consts[86]))
	ac = aX << 1
	ad = 134217728
	if ac < ad {
		goto H
	}
	y = ad
I:
	if x < y {
		goto J
	}
	ae = x
K:
	z = ae
G:
	af = 134217728
	ag = int64(*(*uint32)(unsafe.Add(a, _consts[79])))
	if uint64(ag) < uint64(af) {
		goto L
	}
	l = 0
M:
	ah = 1048576
	if uint64(ah) < uint64(l) {
		goto N
	}
	ai = ah
O:
	if uint64(l) < uint64(z) {
		goto P
	}
	aj = z
Q:
	if ab < aj {
		goto R
	}
	*(*int64)(unsafe.Add(a, _consts[82])) = 0
	Fn3717(m, ab)
	a = m.M
R:
	if uint32(f) < 8193 {
		goto S
	}
	aC = Fn3718(m, f, F)
	a = m.M
	H = aC
	goto e
H:
	y = ac
	goto I
J:
	ae = y
	goto K
L:
	l = int64(uint64(af-ag) >> 2)
	goto M
N:
	ai = l
	goto O
P:
	aj = ai
	goto Q
S:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[67]))))
	aD = Fn3716(m, r)
	a = m.M
	if aD == 0 {
		goto F
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[4]))))
	s = r * 12
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	if uint32(aE) <= uint32(i) {
		f = G
		goto d
	}
	goto f
	goto f
}
func Fn3787(m *base.Module, l0 int32, l1 int32) int32 {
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
	if c == S {
		goto d
	}
	return 0
a:
	return f
d:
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
	if Y == Z {
		goto k
	}
	return 0
j:
	if b == 0 {
		goto l
	}
	l = e
	n = d
	y = b
m:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	z = ae - af
	if z != 0 {
		C = z
		goto n
	}
	A = 1
	B = y + -1
	if B != 0 {
		l = l + A
		n = n + A
		y = B
		goto m
	}
l:
	C = 0
n:
	return base.B2i32(C == 0)
k:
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
g:
	if c != 0 {
		goto o
	}
	R = 1
p:
	f = R
	goto a
h:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	E = 4
	o = D + g + E
	p = D + h + E
	F = c
q:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ag != ah {
		goto r
	}
	G = 1
	H = F + -1
	if H == 0 {
		I = G
		goto b
	}
	o = o + G
	p = p + 2
	F = H
	goto q
b:
	J = I
	goto i
r:
	I = 0
	goto b
o:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = 4
	q = K + h + L
	r = K + g + L
	N = c
s:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ai != aj {
		goto t
	}
	O = 1
	P = N + -1
	if P == 0 {
		Q = O
		goto c
	}
	q = q + O
	r = r + 2
	N = P
	goto s
c:
	R = Q
	goto p
t:
	Q = 0
	goto c
}
func Fn3802(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn3801(m, b+16, b)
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
func Fn3813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, F, G, am, g, i, an, ao, ap, s, aq, k, t, d, ar, as int32
	var at, H, I, J, au, av, l, aw, ax, ay, az, K, n, u, e, aA int32
	var aB, aC, L, N, O, aD, aE, aF, h, j, aG, aH, aI, v, aJ, o int32
	var w, f, aK, aL, aM, P, Q, R, aN, aO, p, aP, aQ, aR, aS, c int32
	var aT, aU, aV, x, aW, aX, aY, y, aZ, a0, S, a1, a2, a3, a4, T int32
	var a5, a6, U, z, a7, a8, V, W, A, X, B, Y, Z, q, aa, ab int64
	var ac, a9, ba, bb, ad, C, bc, bd, ae, af, D, ag, E, ah, ai, r int64
	var aj, ak, al, be int64
	_, _, _, _, _, _ = ao, aw, az, aH, aP, aS
	b = l0
	F = l1 + l2<<3
	G = F + 168
	if uint32(G) < 8193 {
		goto h
	}
	am = m.G0
	g = am - 32
	m.G0 = g
	i = G
e:
	an = *(*int32)(unsafe.Add(a, _consts[78]))
	if an != 0 {
		goto i
	}
	Fn3698(m)
	a = m.M
	goto e
b:
	if c < 1 {
		goto a
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[78]))
	if aU == aT {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[91]))
	x = int32(uint32(c) >> 13)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+x))))
	switch aW + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
a:
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	T = a4 + c
	*(*int32)(unsafe.Add(a, uint32(T)+116)) = c
	return T
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+175)>>3))+uint32(_consts[67]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[4]))))
	u = K * 12
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	if uint32(aA) <= uint32(e) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5]))) = e + n
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	if b == 250 {
		goto m
	}
	L = aB
n:
	if uint32(b) < 196 {
		goto o
	}
	N = L
p:
	if b != 0 {
		goto q
	}
	O = -2
r:
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(e)>>4)))) = uint8(O)
	if b != 0 {
		c = e
		goto b
	}
	if n == 0 {
		c = e
		goto b
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aE+e, aD, n)
	c = e
	goto b
s:
	c = l
	goto b
t:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = ax
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	a9 = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a9) >> 20)
	ay = *(*int32)(unsafe.Add(a, _consts[81]))
	az = Fn3668(m, ay, 33562026, g)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5]))) = d + k
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	if b == 250 {
		goto v
	}
	H = as
w:
	if uint32(b) < 196 {
		goto x
	}
	I = H
y:
	if b != 0 {
		goto z
	}
	J = -2
A:
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(d)>>4)))) = uint8(J)
	if b != 0 {
		l = d
		goto c
	}
	if k == 0 {
		l = d
		goto c
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, av+d, au, k)
	l = d
	goto c
i:
	ao = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[82]))
	a6 = *(*int64)(unsafe.Add(a, _consts[83]))
	U = a5 + a6
	z = int64(*(*uint32)(unsafe.Add(a, _consts[84])))
	a7 = *(*int64)(unsafe.Add(a, _consts[85]))
	if a7 < 51 {
		B = z
		goto B
	}
	a8 = *(*int64)(unsafe.Add(a, _consts[86]))
	V = a8 << 1
	W = 134217728
	if V < W {
		goto C
	}
	A = W
D:
	if z < A {
		goto E
	}
	X = z
F:
	B = X
B:
	Y = 134217728
	Z = int64(*(*uint32)(unsafe.Add(a, _consts[79])))
	if uint64(Z) < uint64(Y) {
		goto G
	}
	q = 0
H:
	aa = 1048576
	if uint64(aa) < uint64(q) {
		goto I
	}
	ab = aa
J:
	if uint64(q) < uint64(B) {
		goto K
	}
	ac = B
L:
	if U < ac {
		goto M
	}
	*(*int64)(unsafe.Add(a, _consts[82])) = 0
	Fn3717(m, U)
	a = m.M
M:
	if uint32(i) < 8193 {
		goto N
	}
	ap = Fn3718(m, i, b)
	a = m.M
	l = ap
	goto c
C:
	A = V
	goto D
E:
	X = A
	goto F
G:
	q = int64(uint64(Y-Z) >> 2)
	goto H
I:
	ab = q
	goto J
K:
	ac = ab
	goto L
N:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[67]))))
	aq = Fn3716(m, s)
	a = m.M
	if aq == 0 {
		goto t
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[4]))))
	t = s * 12
	d = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	if uint32(ar) <= uint32(d) {
		i = k
		goto e
	}
	goto u
v:
	H = b
	goto w
x:
	I = b
	goto y
z:
	J = I
	goto A
l:
	aF = m.G0
	h = aF - 32
	m.G0 = h
	j = n
f:
	aG = *(*int32)(unsafe.Add(a, _consts[78]))
	if aG != 0 {
		goto O
	}
	Fn3698(m)
	a = m.M
	goto f
m:
	L = b
	goto n
o:
	N = b
	goto p
q:
	O = N
	goto r
P:
	c = p
	goto b
Q:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = aQ
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	be = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(be) >> 20)
	aR = *(*int32)(unsafe.Add(a, _consts[81]))
	aS = Fn3668(m, aR, 33562026, h)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 32
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5]))) = f + o
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[7]))
	if b == 250 {
		goto S
	}
	P = aL
T:
	if uint32(b) < 196 {
		goto U
	}
	Q = P
V:
	if b != 0 {
		goto W
	}
	R = -2
X:
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(f)>>4)))) = uint8(R)
	if b != 0 {
		p = f
		goto d
	}
	if o == 0 {
		p = f
		goto d
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aO+f, aN, o)
	p = f
	goto d
O:
	aH = 0
	ba = *(*int64)(unsafe.Add(a, _consts[82]))
	bb = *(*int64)(unsafe.Add(a, _consts[83]))
	ad = ba + bb
	C = int64(*(*uint32)(unsafe.Add(a, _consts[84])))
	bc = *(*int64)(unsafe.Add(a, _consts[85]))
	if bc < 51 {
		E = C
		goto Y
	}
	bd = *(*int64)(unsafe.Add(a, _consts[86]))
	ae = bd << 1
	af = 134217728
	if ae < af {
		goto Z
	}
	D = af
aa:
	if C < D {
		goto ab
	}
	ag = C
ac:
	E = ag
Y:
	ah = 134217728
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[79])))
	if uint64(ai) < uint64(ah) {
		goto ad
	}
	r = 0
ae:
	aj = 1048576
	if uint64(aj) < uint64(r) {
		goto af
	}
	ak = aj
ag:
	if uint64(r) < uint64(E) {
		goto ah
	}
	al = E
ai:
	if ad < al {
		goto aj
	}
	*(*int64)(unsafe.Add(a, _consts[82])) = 0
	Fn3717(m, ad)
	a = m.M
aj:
	if uint32(j) < 8193 {
		goto ak
	}
	aI = Fn3718(m, j, b)
	a = m.M
	p = aI
	goto d
Z:
	D = ae
	goto aa
ab:
	ag = D
	goto ac
ad:
	r = int64(uint64(ah-ai) >> 2)
	goto ae
af:
	ak = r
	goto ag
ah:
	al = ak
	goto ai
ak:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[67]))))
	aJ = Fn3716(m, v)
	a = m.M
	if aJ == 0 {
		goto Q
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[4]))))
	w = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	aK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	if uint32(aK) <= uint32(f) {
		j = o
		goto f
	}
	goto R
S:
	P = b
	goto T
U:
	Q = b
	goto V
W:
	R = Q
	goto X
g:
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(c)>>4)))) = uint8(b)
	goto a
k:
	if c&8191 != 0 {
		goto a
	}
	goto g
j:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[92]))
	y = aY + x*12
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if aZ&8 == aX {
		S = x
		goto al
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	S = a0
al:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	a2 = base.I32_rem_u_s(c-S<<13, a1)
	if a2 == 0 {
		goto g
	}
	goto a
	goto a
}
func Fn3823(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, A, B, c, h, C, D, E, F, G, i, j, H, I, J int32
	var k, l, K, L, N, n, o, O, P, Q, p, q, d, R, S, T int32
	var e, U, f, r, s, V, W, X int32
	var b float64
	var t, u, v, w, x, g int64
	_, _ = Q, V
	y = l2
	z = *(*int32)(unsafe.Add(a, _consts[159]))
	if uint32(l0) < uint32(z) {
		goto d
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[160]))
	c = l0<<1 + 1024
	h = 3
	C = Fn1423(m, B, c<<(uint(h)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[160])) = C
	D = *(*int32)(unsafe.Add(a, _consts[161]))
	E = Fn1423(m, D, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[161])) = E
	F = *(*int32)(unsafe.Add(a, _consts[162]))
	G = Fn1423(m, F, c<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[162])) = G
	i = *(*int32)(unsafe.Add(a, _consts[159]))
	j = (c - i) << (uint(h) % 32)
	if j == A {
		goto e
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[160]))
	base.MemoryFill(m, I+i<<3, H, j)
e:
	J = 0
	k = *(*int32)(unsafe.Add(a, _consts[159]))
	l = c - k
	if l == J {
		goto f
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[161]))
	base.MemoryFill(m, L+k, K, l)
f:
	N = 0
	n = *(*int32)(unsafe.Add(a, _consts[159]))
	o = (c - n) << 2
	if o == N {
		goto g
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[162]))
	base.MemoryFill(m, P+n<<2, O, o)
g:
	*(*int32)(unsafe.Add(a, _consts[159])) = c
d:
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	u = t + -1
	if 3 < uint64(u) {
		goto a
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto h
	}
	v = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(v) {
		goto i
	}
	w = v
j:
	g = w
b:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(W+l0<<3))) = g
	X = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*uint8)(unsafe.Add(a, uint32(X+l0))) = uint8(y)
	return
a:
	g = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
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
	s = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
l:
	g = base.I64_extend_i32_u(s) | -2212217395085312
	goto b
i:
	w = 9221120237041090560
	goto j
c:
	Q = 0
	p = 4
	q = int32(*(*uint16)(unsafe.Add(a, _consts[4])))
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(R) <= uint32(d) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = d + q
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(d)>>4)))) = uint8(p)
	e = d
n:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + U
	x = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f))) = base.F64_lt(b, float64(0))
	if uint64(x) < 4294967296 {
		goto o
	}
	r = 2
p:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	s = e
	goto l
m:
	T = Fn3696(m, q, p)
	a = m.M
	e = T
	goto n
o:
	r = 1
	goto p
}
func Fn3834(m *base.Module, l0 float64, l1 int32) float64 {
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
