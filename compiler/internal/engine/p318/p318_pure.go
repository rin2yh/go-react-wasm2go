package p318

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p317"
	"math"
	"unsafe"
)

func Fn55(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 758968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2506056, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn99(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 758896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2505840, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, b, n, o, p, q, d, e, r, f, s, t int32
	var u, v, g, w, x, h, c, y, z, A, B, C, D, E, F, G int64
	var i int64
	var j, k, H float64
	l = m.G0
	b = l - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(n-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn10157(m, b+144, b+96, 130528, 2729760)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(g+-1) {
		goto d
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+144))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
e:
	d = 16
	e = 8
f:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	f = r + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f+d))))
	H = *(*float64)(unsafe.Add(a, uint32(f+e)))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = H
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9933(m, b+112, b+64, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto g
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
h:
	m.G0 = b + 2208
	return
a:
	return
b:
	d = 32
	e = 24
	goto f
d:
	if g == 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	q = Fn10003(m, b+80)
	a = m.M
	if q != 0 {
		goto e
	}
	goto b
g:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto h
}
func Fn174(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[8])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4687788715743903744
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3862608)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 758944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2505984, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn418(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[12])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3870096)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn457(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, h, d, c, e, v, f, g, w, i, j, k, x int32
	var y int32
	var l, z, A, B, n, o, p, q, C, D, E, F int64
	var r, G, H, I float64
	s = m.G0
	b = s - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(t-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	r = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	if l == 7 {
		goto e
	}
	e = h
f:
	if e == 0 {
		f = h
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = v
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[13])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + w
	j = g & 65535
	k = j << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	G = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = G
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	H = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = I
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	E = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2192
		return
	}
b:
	return
e:
	e = base.I32_trunc_sat_f64_u(r)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn9162(m, b+96, b+64, 279880, 3280488)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn530(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[14])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4647925921678884864
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3882984)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn568(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, h, c, d, e, w, f, g, x, i, j, k, y int32
	var z int32
	var l, A, B, C, n, o, p, q, r, D, E, F int64
	var s, G, H float64
	t = m.G0
	b = t - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(u-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	s = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = s
	if l == 7 {
		goto e
	}
	e = h
f:
	if e == 0 {
		f = h
		goto g
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = w
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[15])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	i = c + x
	j = g & 65535
	k = j << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	G = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = G
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	H = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = H
	p = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 2192
		return
	}
b:
	return
e:
	e = base.I32_trunc_sat_f64_u(s)
	goto f
c:
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn9162(m, b+96, b+64, 305992, 3514704)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 758824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2505624, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 758848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2505696, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn712(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[22])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4681376913686528000
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3846840)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var h, a, i, j, k, e, l, n, o, p, q int32
	var r, s float64
	var f, t, u, v, w, x, g, y, c, d, z, A, B, C, D, E int64
	h = m.G0
	a = h - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[4]))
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
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	e = k + l1
	r = *(*float64)(unsafe.Add(b, uint32(e)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = r
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	Fn10157(m, a+160, a+112, 721928, 5650440)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = v
	Fn10157(m, a+144, a+96, 721248, 5650512)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = x
	Fn10157(m, a+128, a+80, 721928, 5650584)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(b, uint32(a)+128))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = s
	g = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	Fn10157(m, a+128, a+64, 455464, 5650656)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	d = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = E
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2240
		return
	}
a:
	return
}
func Fn779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 758872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2505768, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn804(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[26])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4683253230279327744
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3916968)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 758800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2505552, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, c, q, r int32
	var d, e, f, g, h, i, j, s, t, u, v, w, x, y, z, A int64
	var k int64
	var B, C, D, E, F float64
	l = m.G0
	b = l - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(n-(b+224)) < 131073 {
		goto a
	}
	Fn8678(m, b+224)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	c = p + l2
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = B
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	C = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = C
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	D = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = D
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	E = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*float64)(unsafe.Add(a, uint32(c)+72))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = F
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	j = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	s = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn851(m, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
d:
	m.G0 = b + 2272
	return
b:
	return
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto d
}
func Fn853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, c, q, r int32
	var d, e, f, g, h, i, j, s, t, u, v, w, x, y, z, A int64
	var k int64
	var B, C, D, E, F float64
	l = m.G0
	b = l - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(n-(b+224)) < 131073 {
		goto a
	}
	Fn8678(m, b+224)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	c = p + l2
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = B
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	C = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = C
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	D = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = D
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	E = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*float64)(unsafe.Add(a, uint32(c)+72))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = F
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	j = 4683240585895608320
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	s = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn851(m, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
d:
	m.G0 = b + 2272
	return
b:
	return
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto d
}
func Fn867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 758776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2505480, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 759280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2506992, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn1010(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[36])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4683253230279327744
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3952968)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn1052(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, h, c, d, u, e, f, v, i, j, k, w, x int32
	var y, g int32
	var z, A, l, n float64
	var B, C, D, E, o, p, F, G, q, H, I int64
	r = m.G0
	b = r - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(s-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if B == 7 {
		goto e
	}
	d = h
f:
	if d == 0 {
		e = h
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = u
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[37])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + v
	j = f & 65535
	k = j << 3
	C = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	A = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = A
h:
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn9881(m, b+64, b+32, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if 1 < uint64(q+-1) {
		goto i
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+64))
	n = float64(0)
	g = base.F64_gt(l, n) | base.F64_lt(l, n) ^ 1
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	m.G0 = b + 2160
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(z)
	goto f
c:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn9162(m, b+80, b+48, 267952, 3334776)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
i:
	if base.B2i32(q == 0) != 0 {
		g = 1
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	y = Fn10003(m, b)
	a = m.M
	g = base.B2i32(y == 0)
	goto d
}
func Fn1119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 758728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2505336, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn1131(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, q, e, r, f, d, s, t, c int32
	var u, v, g, w, h, i, x, y, z, A, B, C, D, E int64
	var F, j, k float64
	l = m.G0
	a = l - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(n-(a+144)) < 131073 {
		goto c
	}
	Fn8678(m, a+144)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	Fn10157(m, a+128, a+80, 598376, 5164872)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	e = q + l1
	F = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = F
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	w = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	j = *(*float64)(unsafe.Add(b, uint32(a)+128))
	h = *(*int64)(unsafe.Add(b, uint32(a)+136))
	Fn10157(m, a+96, a+64, 111736, 5164944)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+104))
	k = *(*float64)(unsafe.Add(b, uint32(a)+96))
	if h != 1 {
		goto d
	}
	c = base.B2i32(i != 1) | base.F64_ne(j, k)
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = a + 2192
	return
b:
	return
d:
	f = base.I32_wrap_i64(i)
	d = base.I32_wrap_i64(h)
	if d&-129 != 67 {
		goto e
	}
	if f&-129 == 67 {
		x = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
		y = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
		z = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a))) = z
		A = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
		s = Fn10130(m, a+16, a)
		b = m.M
		c = base.B2i32(s == 0)
		goto a
	}
e:
	if d != f {
		c = 1
		goto a
	}
	if d == 4 {
		B = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
		C = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
		D = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
		E = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = E
		t = Fn10146(m, a+48, a+32)
		b = m.M
		c = base.B2i32(t != 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(j) != base.I32_trunc_sat_f64_u(k))
	goto a
}
func Fn1168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n int32
	var o, p float64
	var d, q, f, r, s, t, e, u, v, w, x, y, z, A, B, C int64
	var D, E, F int64
	g = m.G0
	b = g - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(h-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn9870(m, b+192, b+128, b+112, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn9876(m, b+176, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2288
	return
a:
	return
c:
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto d
}
func Fn1185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o int32
	var p, q float64
	var e, r, f, s, d, t, u, v, w, x, y, z, A, B, C, D int64
	var E, F, G int64
	g = m.G0
	b = g - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(h-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = p
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	r = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Fn10157(m, b+208, b+128, 6328, 2923584)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = q
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn10157(m, b+176, b+112, 6328, 2923656)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn9933(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2288
	return
a:
	return
c:
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto d
}
func Fn1340(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[45])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3870240)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn1428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q int32
	var r, s, t, u, c, v, w, x, y, z, A, B, C, d, e, D int64
	var E, F, G, H, I, f int64
	var g, h float64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(j-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	Fn9878(m, b+176, b+128, b+112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(c+-1) {
		goto e
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+176))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) == 1 {
		goto d
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto f
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
g:
	m.G0 = b + 2240
	return
a:
	return
d:
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	Fn9873(m, b+160, b+80, b+64, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	e = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn9873(m, b+160, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	if c == 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	n = Fn10003(m, b+96)
	a = m.M
	if n == 0 {
		goto b
	}
	goto d
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto g
}
func Fn1664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, g, c, d, s, e, f, t, h, i, j, u, v int32
	var w, x float64
	var y, z, A, B, k, l, n, o, C, D, E, F, G, H int64
	p = m.G0
	b = p - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(q-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[46])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + t
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	x = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = x
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	o = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2192
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(w)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	Fn9162(m, b+112, b+80, 470640, 4249392)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1682(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, c, d, p, f, q, r, e, s, t, g, h, u int32
	var v, w int32
	var x, y, z, A float64
	var i, B, C, j, D, k, E, F, G, H, I, J, K, L, N int64
	l = m.G0
	b = l - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(n-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	f = c + p
	x = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = x
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	Fn10157(m, b+176, b+96, 123736, 4624440)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = c + r
	y = *(*float64)(unsafe.Add(a, uint32(e)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = y
	C = int64(*(*uint8)(unsafe.Add(a, uint32(e)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	z = *(*float64)(unsafe.Add(a, uint32(e)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = z
	j = int64(*(*uint8)(unsafe.Add(a, uint32(e)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	Fn10157(m, b+128, b+80, 111736, 4624512)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(d)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	g = Fn10114(m, l1, 1)
	a = m.M
	h = c + g
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = A
	u = *(*int32)(unsafe.Add(a, _consts[47]))
	v = Fn10113(m, u+7468, g)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(v)
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2256
		return
	}
a:
	return
}
func Fn1742(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, g, c, h, d, v, e, f, w, i, j, k, x int32
	var y int32
	var l, z, A, B, n, o, p, q, C, D, E, F int64
	var r, G float64
	s = m.G0
	b = s - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(t-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	r = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	if l == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = v
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[48])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + w
	j = f & 65535
	k = j << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	G = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = G
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	p = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2192
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(r)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn9162(m, b+96, b+64, 245336, 3614640)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1778(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, q, e, r, f, d, s, t, c int32
	var u, v, g, w, h, i, x, y, z, A, B, C, D, E int64
	var F, j, k float64
	l = m.G0
	a = l - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(n-(a+144)) < 131073 {
		goto c
	}
	Fn8678(m, a+144)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	Fn10157(m, a+128, a+80, 433968, 5040672)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	e = q + l1
	F = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = F
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	w = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	j = *(*float64)(unsafe.Add(b, uint32(a)+128))
	h = *(*int64)(unsafe.Add(b, uint32(a)+136))
	Fn10157(m, a+96, a+64, 666864, 5040744)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+104))
	k = *(*float64)(unsafe.Add(b, uint32(a)+96))
	if h != 1 {
		goto d
	}
	c = base.B2i32(i == 1) & base.F64_eq(j, k)
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = a + 2192
	return
b:
	return
d:
	f = base.I32_wrap_i64(i)
	d = base.I32_wrap_i64(h)
	if d&-129 != 67 {
		goto e
	}
	if f&-129 == 67 {
		x = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
		y = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
		z = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a))) = z
		A = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
		s = Fn10130(m, a+16, a)
		b = m.M
		c = s
		goto a
	}
e:
	if d != f {
		c = 0
		goto a
	}
	if d == 4 {
		B = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
		C = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
		D = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
		E = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = E
		t = Fn10146(m, a+48, a+32)
		b = m.M
		c = base.B2i32(t == 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(j) == base.I32_trunc_sat_f64_u(k))
	goto a
}
func Fn1913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, u, g, d, c, v, e, f, w, h, i, j int32
	var k, x, y, z int32
	var l, A, B, C, n, D, E, F, G, H, I int64
	var o, p, J, K float64
	q = m.G0
	b = q - 2112
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(r-(b+48)) < 131073 {
		goto c
	}
	Fn8678(m, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(l+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 720792)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto h
	}
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C == 7 {
		goto i
	}
	c = g
j:
	if c == 0 {
		e = g
		goto k
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = v
k:
	if e == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+e<<2&28)+uint32(_consts[49])))
	if int32(uint32(f)>>16) != e {
		goto f
	}
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	h = d + w
	i = f & 65535
	j = 3
	k = i << (uint(j) % 32)
	K = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h+k+f&65528)+8)) = K
	*(*uint8)(unsafe.Add(a, uint32(h+i+k&524224))) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < uint32(j) {
		goto b
	}
	Fn10056(m, c)
	a = m.M
b:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2112
	return
g:
	if l == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	t = Fn10003(m, b+32)
	a = m.M
	if t == 0 {
		goto e
	}
	goto d
h:
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = base.I32_trunc_sat_f64_u(J)
	goto j
f:
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9166(m, b+2096, b+16, 149184, b, 5471520, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2081(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[50])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4682413203395706880
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3813000)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn2126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, l, c, n, o, p int32
	var q, r float64
	var d, f, g, s, h, t, e, u, v, w, x, y, z, A, B, C int64
	var D int64
	i = m.G0
	a = i - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[4]))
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
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	c = l + l1
	q = *(*float64)(unsafe.Add(b, uint32(c)+232))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = q
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	f = 4683902491895529472
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	s = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = s
	r = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = r
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+240)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h
	t = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	Fn9870(m, a+192, a+112, a+96, a+80)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	u = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	Fn9870(m, a+176, a+64, a+48, a+32)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if p == 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2288
	return
a:
	return
c:
	C = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(l0))) = D
	goto d
}
func Fn2127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, q, e, r, f, d, s, t, c int32
	var u, v, g, w, h, i, x, y, z, A, B, C, D, E int64
	var F, j, k float64
	l = m.G0
	a = l - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(n-(a+144)) < 131073 {
		goto c
	}
	Fn8678(m, a+144)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	Fn10157(m, a+128, a+80, 214592, 4141248)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	e = q + l1
	F = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = F
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	w = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	j = *(*float64)(unsafe.Add(b, uint32(a)+128))
	h = *(*int64)(unsafe.Add(b, uint32(a)+136))
	Fn10157(m, a+96, a+64, 214592, 4141320)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+104))
	k = *(*float64)(unsafe.Add(b, uint32(a)+96))
	if h != 1 {
		goto d
	}
	c = base.B2i32(i == 1) & base.F64_eq(j, k)
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = a + 2192
	return
b:
	return
d:
	f = base.I32_wrap_i64(i)
	d = base.I32_wrap_i64(h)
	if d&-129 != 67 {
		goto e
	}
	if f&-129 == 67 {
		x = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
		y = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
		z = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a))) = z
		A = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
		s = Fn10130(m, a+16, a)
		b = m.M
		c = s
		goto a
	}
e:
	if d != f {
		c = 0
		goto a
	}
	if d == 4 {
		B = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
		C = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
		D = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
		E = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = E
		t = Fn10146(m, a+48, a+32)
		b = m.M
		c = base.B2i32(t == 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(j) == base.I32_trunc_sat_f64_u(k))
	goto a
}
func Fn2137(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n int32
	var c, o, p, q, r, s, t, u, v, d, w, x, y, z, A, B int64
	var C, D, E, F int64
	e = m.G0
	b = e - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[4]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 10 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	Fn9078(m, b+176, b+64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	Fn8889(m, b+144, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2240
	return
a:
	return
c:
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	Fn10157(m, b+160, b+112, 46656, 6252072)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	Fn9881(m, b+176, b+96, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn2206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, b, n, o, p, q, d, e, r, f, s, t int32
	var u, v, g, w, x, h, c, y, z, A, B, C, D, E, F, G int64
	var i int64
	var j, k, H float64
	l = m.G0
	b = l - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(n-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn10157(m, b+144, b+96, 130528, 2716080)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(g+-1) {
		goto d
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+144))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
e:
	d = 16
	e = 8
f:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	f = r + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f+d))))
	H = *(*float64)(unsafe.Add(a, uint32(f+e)))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = H
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9933(m, b+112, b+64, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto g
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
h:
	m.G0 = b + 2208
	return
a:
	return
b:
	d = 32
	e = 24
	goto f
d:
	if g == 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	q = Fn10003(m, b+80)
	a = m.M
	if q != 0 {
		goto e
	}
	goto b
g:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto h
}
func Fn2221(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[51])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4648066659167240192
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3939936)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn2248(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, e, q, r, f, d, s, t, c int32
	var u, g, h float64
	var i, j, v, w, x, k, y, z, A, B, C, D, E, F int64
	l = m.G0
	b = l - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(n-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	e = p + l1
	u = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = u
	i = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn10157(m, b+112, b+80, 183536, 5052408)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	Fn10157(m, b+96, b+64, 111736, 5052480)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+104))
	h = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if j != 1 {
		goto d
	}
	c = base.B2i32(k == 1) & base.F64_eq(g, h)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = b + 2192
	return
b:
	return
d:
	f = base.I32_wrap_i64(k)
	d = base.I32_wrap_i64(j)
	if d&-129 != 67 {
		goto e
	}
	if f&-129 == 67 {
		y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
		z = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b))) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
		s = Fn10130(m, b+16, b)
		a = m.M
		c = s
		goto a
	}
e:
	if d != f {
		c = 0
		goto a
	}
	if d == 4 {
		C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
		D = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
		t = Fn10146(m, b+48, b+32)
		a = m.M
		c = base.B2i32(t == 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(g) == base.I32_trunc_sat_f64_u(h))
	goto a
}
func Fn2252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, b, n, o, p, q, d, e, r, f, s, t int32
	var u, v, g, w, x, h, c, y, z, A, B, C, D, E, F, G int64
	var i int64
	var j, k, H float64
	l = m.G0
	b = l - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(n-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn10157(m, b+144, b+96, 130528, 2726448)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(g+-1) {
		goto d
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+144))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
e:
	d = 16
	e = 8
f:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	f = r + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f+d))))
	H = *(*float64)(unsafe.Add(a, uint32(f+e)))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = H
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9933(m, b+112, b+64, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto g
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
h:
	m.G0 = b + 2208
	return
a:
	return
b:
	d = 32
	e = 24
	goto f
d:
	if g == 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	q = Fn10003(m, b+80)
	a = m.M
	if q != 0 {
		goto e
	}
	goto b
g:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto h
}
func Fn2338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 758704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2505264, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn2347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, u, g, d, c, v, e, f, w, h, i, j int32
	var k, x, y, z int32
	var l, A, B, C, n, D, E, F, G, H, I int64
	var o, p, J, K float64
	q = m.G0
	b = q - 2112
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(r-(b+48)) < 131073 {
		goto c
	}
	Fn8678(m, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(l+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 881976)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto h
	}
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C == 7 {
		goto i
	}
	c = g
j:
	if c == 0 {
		e = g
		goto k
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = v
k:
	if e == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+e<<2&28)+uint32(_consts[55])))
	if int32(uint32(f)>>16) != e {
		goto f
	}
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	h = d + w
	i = f & 65535
	j = 3
	k = i << (uint(j) % 32)
	K = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h+k+f&65528)+8)) = K
	*(*uint8)(unsafe.Add(a, uint32(h+i+k&524224))) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < uint32(j) {
		goto b
	}
	Fn10056(m, c)
	a = m.M
b:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2112
	return
g:
	if l == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	t = Fn10003(m, b+32)
	a = m.M
	if t == 0 {
		goto e
	}
	goto d
h:
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = base.I32_trunc_sat_f64_u(J)
	goto j
f:
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9166(m, b+2096, b+16, 873328, b, 5941248, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, e, f, n, c, o, g, p, q, r int32
	var s, t, u float64
	var h, d, v, w, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	s = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn9881(m, b+144, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn9120(m, b+144, 2)
	a = m.M
	u = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	if g != 0 {
		goto c
	}
	p = Fn10115(m, 758680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn9394(m, b+96, b+48, 2505192, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn2456(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[59])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4689017694865850368
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3869448)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn2485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o, p int32
	var q, r float64
	var d, e, f, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, g int64
	h = m.G0
	b = h - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(i-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = q
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))))
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	s = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn9876(m, b+208, b+128, b+112, b+96, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	Fn10157(m, b+192, b+64, 183536, 6163944)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn10157(m, b+176, b+48, 111736, 6164016)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn9901(m, b+144, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2304
		return
	}
a:
	return
}
func Fn2655(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[62])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4648066659167240192
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3908616)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn2856(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[63])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4681375814174900224
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3874056)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn2929(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var n, a, o, p, e, q, g, r, s, h, t int32
	var c, u, v, w, x, y, f, i, z, A, d, j, k, B, C, l int64
	var D, E, F, G int64
	var H float64
	n = m.G0
	a = n - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(o-(a+160)) < 131073 {
		goto c
	}
	Fn8678(m, a+160)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	e = base.I32_wrap_i64(u)
	if uint32(e+-80) < 12 {
		d = c
		goto b
	}
	if e == 72 {
		d = 0
		goto b
	}
	if e == 195 {
		d = 0
		goto b
	}
	v = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = w
	Fn9115(m, a+144, a+80)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	Fn10116(m, a+64)
	b = m.M
	H = *(*float64)(unsafe.Add(b, uint32(a)+144))
	g = base.I32_trunc_sat_f64_u(H)
	f = *(*int64)(unsafe.Add(b, uint32(a)+152))
	i = f & 4294967295
	if i != 0 {
		goto d
	}
	if g == 0 {
		d = f
		goto b
	}
d:
	z = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	Fn9207(m, a+128, a+48)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = base.B2i32(i == 0) | base.B2i32(g != 0)
	l = f
e:
	D = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(l0))) = E
	if l != 0 {
		goto f
	}
	if h == 0 {
		goto g
	}
f:
	Fn10117(m)
	b = m.M
	F = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = G
	Fn9116(m, a+96, a)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
g:
	m.G0 = a + 2208
	return
a:
	return
b:
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = k
	B = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = j
	Fn9878(m, a+128, a+32, a+16)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	l = d
	goto e
}
func Fn2938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, d, l, n, o int32
	var c, e, f, p, q, r, s, g, h, t, u, v, w, x, y, z int64
	var A, B, C int64
	var D float64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(j-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 6 {
		goto b
	}
	D = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(D) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	f = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	Fn9293(m, b+176, b+96, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	h = 4664559333583880192
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn9233(m, b+160, b+64, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9873(m, b+112, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
		C = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = C
		m.G0 = b + 2240
		return
	}
a:
	return
b:
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	goto d
}
func Fn3110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, c, d, o, p, q, r, s int32
	var t, u float64
	var e, v, w, f, g, h, i, x, y, z, A, B, C, D, E, F int64
	j = m.G0
	b = j - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(k-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 2)
	a = m.M
	d = n + c
	t = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = t
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	Fn9551(m, b+128, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = u
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto d
	}
	Fn10056(m, c)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, _consts[47]))
	q = Fn10113(m, p+400, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(q)
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	h = 4683630362767654912
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn9183(m, b+96, b+64, b+48, b+32, 1988045810)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2192
	return
a:
	return
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn3210(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var j, a, k, l, n, o, p, q int32
	var c, d, r, s, e, f, t, u, v, w, x, y, z, g, h, i int64
	var A float64
	j = m.G0
	a = j - 2240
	m.G0 = a
	if 33030144 <= uint32(a+192) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(k-(a+192)) < 131073 {
		goto b
	}
	Fn8678(m, a+192)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto e
	}
	A = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto c
	}
e:
	r = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = s
	Fn10157(m, a+176, a+48, 229128, 2956632)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 1
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	f = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	Fn9904(m, a+160, a+32, a+16)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+168))
	if v&4294967167 != 67 {
		goto f
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = x
d:
	g = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4687113615604449280
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4687074857819570176
	Fn10143(m, l0, 3, a+64)
	b = m.M
	m.G0 = a + 2240
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	Fn9072(m, a+112, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[64])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4683253230279327744
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3883344)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn3224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, l, c, n, o, p int32
	var q, r float64
	var d, f, g, s, h, t, e, u, v, w, x, y, z, A, B, C int64
	var D int64
	i = m.G0
	a = i - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[4]))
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
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	c = l + l1
	q = *(*float64)(unsafe.Add(b, uint32(c)+232))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = q
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	f = 4676862868698693632
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	s = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = s
	r = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = r
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+240)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h
	t = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	Fn9870(m, a+192, a+112, a+96, a+80)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	u = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	Fn9870(m, a+176, a+64, a+48, a+32)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if p == 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2288
	return
a:
	return
c:
	C = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(l0))) = D
	goto d
}
func Fn3318(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, g, c, d, s, e, f, t, h, i, j, u, v int32
	var w, x int32
	var k, y, z, A, B, C, l, n, D, E, F, G, H, I, o int64
	var J, K float64
	p = m.G0
	b = p - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(q-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = s
f:
	z = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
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
	A = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	K = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = K
g:
	l = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn9881(m, b+96, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if z != 0 {
		goto h
	}
	Fn10017(m, 42, 96824)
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
	d = base.I32_trunc_sat_f64_u(J)
	goto e
c:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn9162(m, b+80, b+64, 278344, 3206616)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
h:
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9166(m, b+80, b+16, 153424, b, 3206688, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2176
	return
}
func Fn3326(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[66])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4683856037529255936
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3917976)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn3367(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, q, e, r, f, d, s, t, c int32
	var u, v, g, w, h, i, x, y, z, A, B, C, D, E int64
	var F, j, k float64
	l = m.G0
	a = l - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(n-(a+144)) < 131073 {
		goto c
	}
	Fn8678(m, a+144)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	Fn10157(m, a+128, a+80, 214592, 4143912)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	e = q + l1
	F = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = F
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	w = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	j = *(*float64)(unsafe.Add(b, uint32(a)+128))
	h = *(*int64)(unsafe.Add(b, uint32(a)+136))
	Fn10157(m, a+96, a+64, 214592, 4143984)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+104))
	k = *(*float64)(unsafe.Add(b, uint32(a)+96))
	if h != 1 {
		goto d
	}
	c = base.B2i32(i == 1) & base.F64_eq(j, k)
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = a + 2192
	return
b:
	return
d:
	f = base.I32_wrap_i64(i)
	d = base.I32_wrap_i64(h)
	if d&-129 != 67 {
		goto e
	}
	if f&-129 == 67 {
		x = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
		y = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
		z = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a))) = z
		A = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
		s = Fn10130(m, a+16, a)
		b = m.M
		c = s
		goto a
	}
e:
	if d != f {
		c = 0
		goto a
	}
	if d == 4 {
		B = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
		C = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
		D = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
		E = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = E
		t = Fn10146(m, a+48, a+32)
		b = m.M
		c = base.B2i32(t == 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(j) == base.I32_trunc_sat_f64_u(k))
	goto a
}
func Fn3727(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, q, e, r, f, d, s, t, c int32
	var u, v, g, w, h, i, x, y, z, A, B, C, D, E int64
	var F, j, k float64
	l = m.G0
	a = l - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(n-(a+144)) < 131073 {
		goto c
	}
	Fn8678(m, a+144)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	Fn10157(m, a+128, a+80, 3152, 4022664)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	e = q + l1
	F = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = F
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	w = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	j = *(*float64)(unsafe.Add(b, uint32(a)+128))
	h = *(*int64)(unsafe.Add(b, uint32(a)+136))
	Fn10157(m, a+96, a+64, 3152, 4022736)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+104))
	k = *(*float64)(unsafe.Add(b, uint32(a)+96))
	if h != 1 {
		goto d
	}
	c = base.B2i32(i == 1) & base.F64_eq(j, k)
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = a + 2192
	return
b:
	return
d:
	f = base.I32_wrap_i64(i)
	d = base.I32_wrap_i64(h)
	if d&-129 != 67 {
		goto e
	}
	if f&-129 == 67 {
		x = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
		y = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
		z = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a))) = z
		A = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
		s = Fn10130(m, a+16, a)
		b = m.M
		c = s
		goto a
	}
e:
	if d != f {
		c = 0
		goto a
	}
	if d == 4 {
		B = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
		C = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
		D = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
		E = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = E
		t = Fn10146(m, a+48, a+32)
		b = m.M
		c = base.B2i32(t == 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(j) == base.I32_trunc_sat_f64_u(k))
	goto a
}
func Fn4162(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, q, e, r, f, d, s, t, c int32
	var u, v, g, w, h, i, x, y, z, A, B, C, D, E int64
	var F, j, k float64
	l = m.G0
	a = l - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(n-(a+144)) < 131073 {
		goto c
	}
	Fn8678(m, a+144)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	Fn10157(m, a+128, a+80, 598376, 5143344)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	e = q + l1
	F = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = F
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	w = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	j = *(*float64)(unsafe.Add(b, uint32(a)+128))
	h = *(*int64)(unsafe.Add(b, uint32(a)+136))
	Fn10157(m, a+96, a+64, 142488, 5143416)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+104))
	k = *(*float64)(unsafe.Add(b, uint32(a)+96))
	if h != 1 {
		goto d
	}
	c = base.B2i32(i == 1) & base.F64_eq(j, k)
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = a + 2192
	return
b:
	return
d:
	f = base.I32_wrap_i64(i)
	d = base.I32_wrap_i64(h)
	if d&-129 != 67 {
		goto e
	}
	if f&-129 == 67 {
		x = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
		y = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
		z = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a))) = z
		A = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
		s = Fn10130(m, a+16, a)
		b = m.M
		c = s
		goto a
	}
e:
	if d != f {
		c = 0
		goto a
	}
	if d == 4 {
		B = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
		C = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
		D = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
		E = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = E
		t = Fn10146(m, a+48, a+32)
		b = m.M
		c = base.B2i32(t == 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(j) == base.I32_trunc_sat_f64_u(k))
	goto a
}
func Fn4187(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[67])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3940440)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn4259(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, f, e, q, r, s, g, c, t, h, u, v int32
	var i, j, d, k, w, l, x, y, z int64
	var A, B, C, D float64
	n = m.G0
	b = n - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(o-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	A = *(*float64)(unsafe.Add(a, uint32(e)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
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
	B = *(*float64)(unsafe.Add(a, uint32(b)+144))
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	C = *(*float64)(unsafe.Add(a, uint32(e)+24))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	g = 4
	Fn9120(m, l0, g)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = f + base.I32_trunc_sat_f64_u(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(w)
	t = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = B
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = A
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	if h != 0 {
		goto c
	}
	u = Fn10115(m, 664688)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(u)
	x = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9394(m, b+144, b+16, 2421528, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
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
func Fn4260(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, q, e, r, f, d, s, t, c int32
	var u, v, g, w, h, i, x, y, z, A, B, C, D, E int64
	var F, j, k float64
	l = m.G0
	a = l - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(n-(a+144)) < 131073 {
		goto c
	}
	Fn8678(m, a+144)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	Fn10157(m, a+128, a+80, 433968, 5031384)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	e = q + l1
	F = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = F
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	w = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	j = *(*float64)(unsafe.Add(b, uint32(a)+128))
	h = *(*int64)(unsafe.Add(b, uint32(a)+136))
	Fn10157(m, a+96, a+64, 666864, 5031456)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+104))
	k = *(*float64)(unsafe.Add(b, uint32(a)+96))
	if h != 1 {
		goto d
	}
	c = base.B2i32(i == 1) & base.F64_eq(j, k)
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = a + 2192
	return
b:
	return
d:
	f = base.I32_wrap_i64(i)
	d = base.I32_wrap_i64(h)
	if d&-129 != 67 {
		goto e
	}
	if f&-129 == 67 {
		x = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
		y = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
		z = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a))) = z
		A = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
		s = Fn10130(m, a+16, a)
		b = m.M
		c = s
		goto a
	}
e:
	if d != f {
		c = 0
		goto a
	}
	if d == 4 {
		B = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
		C = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
		D = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
		E = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = E
		t = Fn10146(m, a+48, a+32)
		b = m.M
		c = base.B2i32(t == 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(j) == base.I32_trunc_sat_f64_u(k))
	goto a
}
func Fn4278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, l, c, n, o, p int32
	var q, r float64
	var d, f, g, s, h, t, e, u, v, w, x, y, z, A, B, C int64
	var D int64
	i = m.G0
	a = i - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[4]))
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
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	c = l + l1
	q = *(*float64)(unsafe.Add(b, uint32(c)+232))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = q
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	f = 4676845276512649216
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	s = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = s
	r = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = r
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+240)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h
	t = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	Fn9870(m, a+192, a+112, a+96, a+80)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	u = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	Fn9870(m, a+176, a+64, a+48, a+32)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if p == 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2288
	return
a:
	return
c:
	C = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(l0))) = D
	goto d
}
func Fn4331(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[69])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3948432)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn4375(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[70])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4682412653639892992
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3948720)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn4601(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, q, e, r, f, d, s, t, c int32
	var u, v, g, w, h, i, x, y, z, A, B, C, D, E int64
	var F, j, k float64
	l = m.G0
	a = l - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(n-(a+144)) < 131073 {
		goto c
	}
	Fn8678(m, a+144)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	Fn10157(m, a+128, a+80, 317016, 4110936)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	e = q + l1
	F = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = F
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	w = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	j = *(*float64)(unsafe.Add(b, uint32(a)+128))
	h = *(*int64)(unsafe.Add(b, uint32(a)+136))
	Fn10157(m, a+96, a+64, 214592, 4111008)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+104))
	k = *(*float64)(unsafe.Add(b, uint32(a)+96))
	if h != 1 {
		goto d
	}
	c = base.B2i32(i == 1) & base.F64_eq(j, k)
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = a + 2192
	return
b:
	return
d:
	f = base.I32_wrap_i64(i)
	d = base.I32_wrap_i64(h)
	if d&-129 != 67 {
		goto e
	}
	if f&-129 == 67 {
		x = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
		y = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
		z = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a))) = z
		A = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
		s = Fn10130(m, a+16, a)
		b = m.M
		c = s
		goto a
	}
e:
	if d != f {
		c = 0
		goto a
	}
	if d == 4 {
		B = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
		C = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
		D = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
		E = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = E
		t = Fn10146(m, a+48, a+32)
		b = m.M
		c = base.B2i32(t == 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(j) == base.I32_trunc_sat_f64_u(k))
	goto a
}
func Fn4732(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[71])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4683249381988630528
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3805296)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn4792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var k, a, l, n, o, p, q int32
	var d, r, s, t, u, v, e, f, g, h, c, i, j, w, x, y int64
	var z int64
	k = m.G0
	a = k - 2304
	m.G0 = a
	if 33030144 <= uint32(a+256) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(l-(a+256)) < 131073 {
		goto b
	}
	Fn8678(m, a+256)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	r = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if r&4294967167 != 67 {
		goto d
	}
	s = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = t
c:
	e = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = 4692882065920622592
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4692882203359576064
	Fn10143(m, a+224, 3, a+160)
	b = m.M
	h = 6
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = h
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	i = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	j = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	w = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	Fn9118(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	Fn10015(m, a)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	u = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = v
	Fn9072(m, a+208, a+80)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4828(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p, q, d, r int32
	var c, s, t, e, f, u, v, g, w, x, y, z, A, B int64
	var C, D float64
	h = m.G0
	a = h - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[4]))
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
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if k != 72 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 1
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	C = *(*float64)(unsafe.Add(b, uint32(l1)))
	n = *(*int32)(unsafe.Add(b, uint32(l+base.I32_trunc_sat_f64_u(C))))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = base.F64_convert_i32_u(n)
	d = a + 144
c:
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = 1
	D = *(*float64)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_add(D, float64(-1))
e:
	y = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn9878(m, l0, a+16, a)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 2208
		return
	}
a:
	return
d:
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	Fn9872(m, a+144, a+80)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+152))
	if base.I32_wrap_i64(e) != 4 {
		goto f
	}
	f = 1
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	u = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	g = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	Fn9070(m, a+128, 1, a+48, a+32)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto e
f:
	if e == 1 {
		d = a + 144
		goto c
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = x
	Fn9067(m, a+96, a+64)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = a + 96
	goto c
}
func Fn4847(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, d, j, k, q, r, e, l, n, o, s, t, u, v, w int64
	var x, b, y, g, z, c, A, h, B, p, C, D, E, f, F, G int32
	var H, I, J, K, L float64
	_ = G
	i = 0
	x = m.G0
	b = x - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	y = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if y != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	c = g + z
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	h = g + A
	H = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = H
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	p = g + B
	I = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = I
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	j = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	k = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[74]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	r = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	Fn9870(m, b+208, b+112, b+96, b+80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	J = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*float64)(unsafe.Add(a, uint32(c)+40))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	L = *(*float64)(unsafe.Add(a, uint32(c)+24))
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	s = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = b + 256
	return
b:
	E = m.G0
	f = E - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(f))) = 33554836
	F = *(*int32)(unsafe.Add(a, _consts[72]))
	G = Fn9991(m, F, 33554854, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn5062(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, k, c, l, d, y, e, g, z, n, o, p, A int32
	var B int32
	var q, r, C, D, E, s, t, F, G, f, h int64
	var u, H, i, j float64
	v = m.G0
	b = v - 2144
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(w-(b+80)) < 131073 {
		goto b
	}
	Fn8678(m, b+80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	l = c + l1
	u = *(*float64)(unsafe.Add(a, uint32(l)+24))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(l)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = u
	if r == 7 {
		goto f
	}
	d = k
g:
	if d == 0 {
		e = k
		goto h
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = y
h:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[75])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	n = c + z
	o = g & 65535
	p = o << 3
	C = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	H = *(*float64)(unsafe.Add(a, uint32(n+p+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = H
d:
	s = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9900(m, b+2128, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if f == 0 {
		goto i
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	if f != 7 {
		j = i
		h = f
		goto e
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		j = i
		h = f
		goto e
	}
i:
	j = float64(589576)
	h = 195
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2144
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(u)
	goto g
c:
	D = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn9162(m, b+48, b+32, 97256, 6142920)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5172(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, h, d, c, e, v, f, g, w, i, j, k, x int32
	var y int32
	var l, z, A, B, n, o, p, q, C, D, E, F int64
	var r, G, H, I float64
	s = m.G0
	b = s - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(t-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	r = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	if l == 7 {
		goto e
	}
	e = h
f:
	if e == 0 {
		f = h
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = v
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[76])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + w
	j = g & 65535
	k = j << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	G = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = G
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	H = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = I
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	E = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2192
		return
	}
b:
	return
e:
	e = base.I32_trunc_sat_f64_u(r)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn9162(m, b+96, b+64, 279880, 3280632)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn5233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v int32
	var k, w, x, y, z, l, n, A, B, C, D, E, F, G, H int64
	var I, J float64
	o = m.G0
	b = o - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(p-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[77])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	J = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = J
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	Fn10157(m, b+112, b+64, 480432, 4443792)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2192
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(I)
	goto f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	Fn9162(m, b+96, b+80, 182856, 4443720)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5779(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, k, e, l, n, o int32
	var c, p, q, r, s, t, u, v, w, x, d, y, z, A, B, C int64
	var D, E, F int64
	var G float64
	f = m.G0
	b = f - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[4]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	Fn10157(m, b+192, b+112, 97528, 5280504)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	j = Fn10129(m, b+96, 104352, 7)
	a = m.M
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	e = k + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[78]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	G = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = G
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	Fn10157(m, b+160, b+80, 128032, 5280576)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	Fn10157(m, b+144, b+64, 3152, 5280648)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	m.G0 = b + 2256
	return
a:
	return
c:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto d
}
func Fn5815(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, d, p, q, r int32
	var c, s, t, u, v, e, w, x, y, z, A, B, C, D, E, F int64
	var G int64
	var f, g, H float64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(i-(b+176)) < 131073 {
		goto c
	}
	Fn8678(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn10157(m, b+160, b+96, 183536, 5044776)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn5798(m, l0, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(e+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) != 1 {
		goto b
	}
d:
	m.G0 = b + 2224
	return
a:
	return
b:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	d = o + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	H = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = H
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	Fn10157(m, b+128, b+48, 183536, 5044848)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn10157(m, b+112, b+32, 111736, 5044920)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9886(m, l0, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
e:
	if e == 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	n = Fn10003(m, b+64)
	a = m.M
	if n != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn5816(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, d, p, q, r int32
	var c, s, t, u, v, e, w, x, y, z, A, B, C, D, E, F int64
	var G int64
	var f, g, H float64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(i-(b+176)) < 131073 {
		goto c
	}
	Fn8678(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn10157(m, b+160, b+96, 183536, 5063208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn5798(m, l0, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(e+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) != 1 {
		goto b
	}
d:
	m.G0 = b + 2224
	return
a:
	return
b:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	d = o + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	H = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = H
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	Fn10157(m, b+128, b+48, 183536, 5063280)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn10157(m, b+112, b+32, 111736, 5063352)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9886(m, l0, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
e:
	if e == 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	n = Fn10003(m, b+64)
	a = m.M
	if n != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn5860(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int64
	var d, e, f, g, c float64
	h = m.G0
	b = h - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(i-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
b:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	d = float64(48168)
	k = Fn10129(m, b+112, 48168, 5)
	a = m.M
	if k != 0 {
		c = d
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	l = Fn10129(m, b+96, 48168, 5)
	a = m.M
	if l != 0 {
		c = d
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	e = float64(639528)
	n = Fn10129(m, b+80, 639528, 9)
	a = m.M
	if n != 0 {
		c = e
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	o = Fn10129(m, b+64, 639528, 9)
	a = m.M
	if o != 0 {
		c = e
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	f = float64(639544)
	p = Fn10129(m, b+48, 639544, 13)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	q = Fn10129(m, b+32, 639544, 13)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	r = Fn10129(m, b+16, 593960, 6)
	a = m.M
	if r != 0 {
		c = float64(593960)
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	s = Fn10129(m, b, 593960, 6)
	a = m.M
	if s != 0 {
		goto d
	}
	g = float64(639568)
e:
	c = g
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2176
	return
c:
	return
d:
	g = float64(593960)
	goto e
}
func Fn5975(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, r, s, t, u, v int32
	var w, x float64
	var d, y, z, A, e, B, f, g, C, D, E, F, h int64
	i = m.G0
	b = i - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(j-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	w = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = w
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	Fn10157(m, b+128, b+80, 97528, 4491312)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	o = Fn10129(m, b+64, 249552, 3)
	a = m.M
	if o != 0 {
		goto d
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = x
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	Fn10157(m, b+96, b+32, 3152, 4491384)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	q = Fn10129(m, b+16, 45632, 1)
	a = m.M
	if q != 0 {
		goto e
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	r = Fn10129(m, b, 125264, 1)
	a = m.M
	if r == 0 {
		goto c
	}
	Fn5937(m, b+96, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2208
	return
a:
	return
e:
	v = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+656)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = 4693150003160416256
	Fn10056(m, l1)
	a = m.M
	goto c
d:
	Fn5938(m, b+112, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn10015(m, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5976(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, r, s, t, u, v int32
	var w, x float64
	var d, y, z, A, e, B, f, g, C, D, E, F, h int64
	i = m.G0
	b = i - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(j-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	w = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = w
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	Fn10157(m, b+128, b+80, 97528, 4491456)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	o = Fn10129(m, b+64, 249552, 3)
	a = m.M
	if o != 0 {
		goto d
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = x
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	Fn10157(m, b+96, b+32, 3152, 4491528)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	q = Fn10129(m, b+16, 45632, 1)
	a = m.M
	if q != 0 {
		goto e
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	r = Fn10129(m, b, 25632, 1)
	a = m.M
	if r == 0 {
		goto c
	}
	Fn5937(m, b+96, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2208
	return
a:
	return
e:
	v = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+656)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = 4693150827794137088
	Fn10056(m, l1)
	a = m.M
	goto c
d:
	Fn5938(m, b+112, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn10015(m, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5997(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[80])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4683856037529255936
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3845760)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn6011(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, g, c, d, t, e, f, u, h, i, j, v int32
	var w int32
	var x, y, z, A, B, C, k, l, n, o, D, E, F, G int64
	var H, I float64
	p = m.G0
	b = p - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(q-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	Fn9907(m, b+128, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[81])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	I = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = I
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	o = 4681666635000446976
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2192
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(H)
	goto f
c:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn9162(m, b+112, b+64, 245008, 3412032)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6047(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, d, p, q, r int32
	var c, f, s, t, u, g, v, w, e, h, x, y, z, A, B int64
	var C, i, j, D float64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(l-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	d = o + l1
	C = *(*float64)(unsafe.Add(a, uint32(d)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn9870(m, b+144, b+96, b+80, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(g+-1) {
		goto e
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+144))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto b
	}
d:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2240
	return
a:
	return
b:
	D = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = D
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
e:
	if g == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	q = Fn10003(m, b+48)
	a = m.M
	if q == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn6061(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, j, d, k, l, n, o int32
	var p, q, r, s, t, c, u, v, w, x, y, z, A, B, C, D int64
	var E, F, G float64
	_, _ = i, l
	e = m.G0
	b = e - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(f-(b+272)) < 131073 {
		goto a
	}
	Fn8678(m, b+272)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	Fn10157(m, b+256, b+128, 570640, 5882424)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	E = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = E
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	F = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = F
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	G = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = G
	k = *(*int32)(unsafe.Add(a, _consts[47]))
	l = Fn10113(m, k+7589, l1)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	w = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn6060(m, l0, b+112, n, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2320
		return
	}
b:
	return
}
func Fn6062(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, j, d, k, l, n, o int32
	var p, q, r, s, t, c, u, v, w, x, y, z, A, B, C, D int64
	var E, F, G float64
	_, _ = i, l
	e = m.G0
	b = e - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(f-(b+272)) < 131073 {
		goto a
	}
	Fn8678(m, b+272)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	Fn10157(m, b+256, b+128, 97528, 5885952)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	E = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = E
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	F = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = F
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	G = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = G
	k = *(*int32)(unsafe.Add(a, _consts[47]))
	l = Fn10113(m, k+7589, l1)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	w = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn6060(m, l0, b+112, n, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 2320
		return
	}
b:
	return
}
func Fn6082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e, a, f, g, h, i, j, k, l int32
	var n, o, p, q, c, d, r, s, t, u, v, w, x, y, z, A int64
	var B, C, D, E int64
	e = m.G0
	a = e - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(f-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = n
	o = *(*int64)(unsafe.Add(b, _consts[83]))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = o
	Fn10157(m, a+208, a+128, 436496, 4448328)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = q
	Fn10157(m, a+192, a+112, 248384, 4448400)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	d = 4692700783940993024
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	r = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	w = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	Fn9876(m, a+176, a+96, a+80, a+64, a+48)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y
	Fn9896(m, a+160, a+32)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if l == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = B
	C = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2272
	return
a:
	return
c:
	D = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(l0))) = E
	goto d
}
func Fn6168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, u, g, d, c, v, e, f, w, h, i, j int32
	var k, x, y, z int32
	var l, A, B, C, n, D, E, F, G, H, I int64
	var o, p, J, K float64
	q = m.G0
	b = q - 2112
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(r-(b+48)) < 131073 {
		goto c
	}
	Fn8678(m, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(l+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 487568)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto h
	}
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C == 7 {
		goto i
	}
	c = g
j:
	if c == 0 {
		e = g
		goto k
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = v
k:
	if e == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+e<<2&28)+uint32(_consts[84])))
	if int32(uint32(f)>>16) != e {
		goto f
	}
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	h = d + w
	i = f & 65535
	j = 3
	k = i << (uint(j) % 32)
	K = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h+k+f&65528)+8)) = K
	*(*uint8)(unsafe.Add(a, uint32(h+i+k&524224))) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < uint32(j) {
		goto b
	}
	Fn10056(m, c)
	a = m.M
b:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2112
	return
g:
	if l == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	t = Fn10003(m, b+32)
	a = m.M
	if t == 0 {
		goto e
	}
	goto d
h:
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = base.I32_trunc_sat_f64_u(J)
	goto j
f:
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9166(m, b+2096, b+16, 487296, b, 4347528, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6204(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, g, c, h, d, v, e, f, w, i, j, k, x int32
	var y int32
	var l, z, A, B, n, o, p, q, C, D, E, F int64
	var r, G float64
	s = m.G0
	b = s - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(t-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	r = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	if l == 7 {
		goto e
	}
	d = g
f:
	if d == 0 {
		e = g
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = v
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[85])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + w
	j = f & 65535
	k = j << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	G = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = G
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	p = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2192
		return
	}
b:
	return
e:
	d = base.I32_trunc_sat_f64_u(r)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn9162(m, b+96, b+64, 245336, 3189840)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn6628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, g, c, d, u, e, f, v, h, i, j, w, x int32
	var y, z, A int32
	var k, B, C, D, E, l, n, o, p, F, G, q int64
	var H, I float64
	r = m.G0
	b = r - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(s-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if B == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = u
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[86])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + v
	i = f & 65535
	j = i << 3
	C = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	I = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = I
g:
	l = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn10157(m, b+96, b+32, 263112, 3370416)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y != 0 {
		goto h
	}
	Fn10017(m, 42, 96824)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(H)
	goto e
c:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn9162(m, b+80, b+48, 245536, 3370344)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
h:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn9166(m, b+80, b+16, 263160, b, 3370488, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2176
	return
}
func Fn6879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, l, f, n, o, p int32
	var c, q, d, g, r, s, t, e, u, v, w, x, y, z, A, B int64
	var C, D int64
	var E, F float64
	h = m.G0
	b = h - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[4]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if k != 0 {
		goto c
	}
	Fn9120(m, b+192, 2)
	a = m.M
	E = *(*float64)(unsafe.Add(a, uint32(b)+192))
	q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(l5))) = E
c:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	f = l + l1
	F = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = F
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	r = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn9870(m, b+176, b+112, b+96, b+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn9870(m, b+160, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2256
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto e
}
func Fn6902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, a, j, k, l, c, n, o, p int32
	var q, r float64
	var d, f, g, s, h, t, e, u, v, w, x, y, z, A, B, C int64
	var D int64
	i = m.G0
	a = i - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[4]))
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
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	c = l + l1
	q = *(*float64)(unsafe.Add(b, uint32(c)+232))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = q
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	f = 4676843077489393664
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	s = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = s
	r = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = r
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+240)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h
	t = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	Fn9870(m, a+192, a+112, a+96, a+80)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	u = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	Fn9870(m, a+176, a+64, a+48, a+32)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if p == 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	B = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2288
	return
a:
	return
c:
	C = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(l0))) = D
	goto d
}
func Fn7076(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, q, e, r, f, d, s, t, c int32
	var u, v, g, w, h, i, x, y, z, A, B, C, D, E int64
	var F, j, k float64
	l = m.G0
	a = l - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(n-(a+144)) < 131073 {
		goto c
	}
	Fn8678(m, a+144)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	Fn10157(m, a+128, a+80, 142488, 5015040)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	e = q + l1
	F = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = F
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	w = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	j = *(*float64)(unsafe.Add(b, uint32(a)+128))
	h = *(*int64)(unsafe.Add(b, uint32(a)+136))
	Fn10157(m, a+96, a+64, 111736, 5015112)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+104))
	k = *(*float64)(unsafe.Add(b, uint32(a)+96))
	if h != 1 {
		goto d
	}
	c = base.B2i32(i != 1) | base.F64_ne(j, k)
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = a + 2192
	return
b:
	return
d:
	f = base.I32_wrap_i64(i)
	d = base.I32_wrap_i64(h)
	if d&-129 != 67 {
		goto e
	}
	if f&-129 == 67 {
		x = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
		y = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
		z = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a))) = z
		A = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
		s = Fn10130(m, a+16, a)
		b = m.M
		c = base.B2i32(s == 0)
		goto a
	}
e:
	if d != f {
		c = 1
		goto a
	}
	if d == 4 {
		B = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
		C = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
		D = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
		E = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = E
		t = Fn10146(m, a+48, a+32)
		b = m.M
		c = base.B2i32(t != 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(j) != base.I32_trunc_sat_f64_u(k))
	goto a
}
func Fn7149(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, g, c, d, s, e, f, t, h, i, j, u, v int32
	var w, x int32
	var k, y, z, A, B, C, l, n, D, E, F, G, o int64
	var H, I float64
	p = m.G0
	b = p - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(q-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = s
f:
	z = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[89])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + t
	i = f & 65535
	j = i << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	I = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = I
g:
	l = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn10157(m, b+80, b+32, 262944, 3280776)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if z != 0 {
		goto h
	}
	Fn10017(m, 42, 96824)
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
	d = base.I32_trunc_sat_f64_u(H)
	goto e
c:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn9162(m, b+64, b+48, 245536, 3280704)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
h:
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9166(m, b+64, b+16, 268768, b, 3280848, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2160
	return
}
func Fn7174(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[90])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4648066659167240192
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3869952)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn7288(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, e, d, f, q, r, g, c, s, h, t, u int32
	var v, w, x, y, z, i, A, B, C, j, D, E, F int64
	var G, k, H float64
	l = m.G0
	b = l - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[4]))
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
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	Fn10157(m, b+144, b+80, 139696, 6065088)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+144))
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	e = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10106(m, e, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn10157(m, b+144, b+64, 592328, 6065160)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	k = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = k
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn9212(m, b+112, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 2
	Fn9120(m, l0, g)
	a = m.M
	H = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(H)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(x)
	s = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = G
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	if h != 0 {
		goto c
	}
	t = Fn10115(m, 889208)
	a = m.M
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(t)
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn9394(m, b+112, b+16, 2603328, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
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
func Fn7329(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, q, e, r, f, d, s, t, c int32
	var u, v, g, w, h, i, x, y, z, A, B, C, D, E int64
	var F, j, k float64
	l = m.G0
	a = l - 2192
	m.G0 = a
	if 33030144 <= uint32(a+144) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(n-(a+144)) < 131073 {
		goto c
	}
	Fn8678(m, a+144)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	Fn10157(m, a+128, a+80, 3152, 4383096)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	e = q + l1
	F = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = F
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	w = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	j = *(*float64)(unsafe.Add(b, uint32(a)+128))
	h = *(*int64)(unsafe.Add(b, uint32(a)+136))
	Fn10157(m, a+96, a+64, 3152, 4383168)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+104))
	k = *(*float64)(unsafe.Add(b, uint32(a)+96))
	if h != 1 {
		goto d
	}
	c = base.B2i32(i == 1) & base.F64_eq(j, k)
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = a + 2192
	return
b:
	return
d:
	f = base.I32_wrap_i64(i)
	d = base.I32_wrap_i64(h)
	if d&-129 != 67 {
		goto e
	}
	if f&-129 == 67 {
		x = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
		y = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
		z = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a))) = z
		A = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
		s = Fn10130(m, a+16, a)
		b = m.M
		c = s
		goto a
	}
e:
	if d != f {
		c = 0
		goto a
	}
	if d == 4 {
		B = *(*int64)(unsafe.Add(b, uint32(a)+136))
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
		C = *(*int64)(unsafe.Add(b, uint32(a)+128))
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
		D = *(*int64)(unsafe.Add(b, uint32(a)+96))
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
		E = *(*int64)(unsafe.Add(b, uint32(a)+104))
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = E
		t = Fn10146(m, a+48, a+32)
		b = m.M
		c = base.B2i32(t == 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(j) == base.I32_trunc_sat_f64_u(k))
	goto a
}
func Fn7332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, u, g, d, c, v, e, f, w, h, i, j int32
	var k, x, y, z int32
	var l, A, B, C, n, D, E, F, G, H, I int64
	var o, p, J, K float64
	q = m.G0
	b = q - 2112
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(r-(b+48)) < 131073 {
		goto c
	}
	Fn8678(m, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(l+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 720736)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto h
	}
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C == 7 {
		goto i
	}
	c = g
j:
	if c == 0 {
		e = g
		goto k
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = v
k:
	if e == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+e<<2&28)+uint32(_consts[92])))
	if int32(uint32(f)>>16) != e {
		goto f
	}
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	h = d + w
	i = f & 65535
	j = 3
	k = i << (uint(j) % 32)
	K = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h+k+f&65528)+8)) = K
	*(*uint8)(unsafe.Add(a, uint32(h+i+k&524224))) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < uint32(j) {
		goto b
	}
	Fn10056(m, c)
	a = m.M
b:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2112
	return
g:
	if l == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	t = Fn10003(m, b+32)
	a = m.M
	if t == 0 {
		goto e
	}
	goto d
h:
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = base.I32_trunc_sat_f64_u(J)
	goto j
f:
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9166(m, b+2096, b+16, 149184, b, 5466192, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, b, n, o, p, q, d, e, r, f, s, t int32
	var u, v, g, w, x, h, c, y, z, A, B, C, D, E, F, G int64
	var i int64
	var j, k, H float64
	l = m.G0
	b = l - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(n-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn10157(m, b+144, b+96, 130528, 2730984)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(g+-1) {
		goto d
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+144))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
e:
	d = 16
	e = 8
f:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	f = r + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f+d))))
	H = *(*float64)(unsafe.Add(a, uint32(f+e)))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = H
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9933(m, b+112, b+64, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto g
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
h:
	m.G0 = b + 2208
	return
a:
	return
b:
	d = 32
	e = 24
	goto f
d:
	if g == 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	q = Fn10003(m, b+80)
	a = m.M
	if q != 0 {
		goto e
	}
	goto b
g:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto h
}
func Fn7739(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[93])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4689017419987943424
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3883200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn7783(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[94])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3918696)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn7865(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, n, c, e, o, f, p int32
	var g, q, r, s, t, u, v, w, x, y, z, h, i, d, A, B int64
	var C, D float64
	j = m.G0
	a = j - 2224
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(k-(a+160)) < 131073 {
		goto b
	}
	Fn8678(m, a+160)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = g
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	c = n + l1
	C = *(*float64)(unsafe.Add(b, uint32(c)+8))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = C
	if e&127 != 67 {
		goto d
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = r
e:
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = v
	D = *(*float64)(unsafe.Add(b, uint32(c)+24))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = D
	if f&127 != 67 {
		goto f
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = x
c:
	h = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = 0
	A = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4672772685443366912
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4672774884466622464
	Fn10143(m, l0, 5, a+32)
	b = m.M
	m.G0 = a + 2224
	return
a:
	return
d:
	s = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	Fn9072(m, a+112, a+16)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	y = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	Fn9072(m, a+112, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[95])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4688387949581041664
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3939792)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn7891(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, d, j, k, q, r, e, l, n, o, s, t, u, v, w int64
	var x, b, y, g, z, c, A, h, B, p, C, D, E, f, F, G int32
	var H, I, J, K, L float64
	_ = G
	i = 0
	x = m.G0
	b = x - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	y = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if y != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	c = g + z
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	h = g + A
	H = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = H
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	p = g + B
	I = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = I
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	j = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	k = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[97]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	r = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	Fn9870(m, b+208, b+112, b+96, b+80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	J = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*float64)(unsafe.Add(a, uint32(c)+40))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	L = *(*float64)(unsafe.Add(a, uint32(c)+24))
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	s = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = b + 256
	return
b:
	E = m.G0
	f = E - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(f))) = 33554836
	F = *(*int32)(unsafe.Add(a, _consts[72]))
	G = Fn9991(m, F, 33554854, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn7901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, l, c, n, o int32
	var e, p, d, f, g, q, r, s, t, u, v, w, x, y, z, A int64
	var B, C, D int64
	var E, F, G float64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(i-(b+192)) < 131073 {
		goto a
	}
	Fn8678(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if k != 0 {
		goto c
	}
	Fn9120(m, b+176, 2)
	a = m.M
	E = *(*float64)(unsafe.Add(a, uint32(b)+176))
	p = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l6))) = E
c:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	F = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = F
	G = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = G
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn9924(m, b+144, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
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
e:
	m.G0 = b + 2240
	return
b:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto e
}
func Fn8026(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, h, d, c, e, v, f, g, w, i, j, k, x int32
	var y int32
	var l, z, A, B, n, o, p, q, C, D, E, F int64
	var r, G, H, I float64
	s = m.G0
	b = s - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(t-(b+144)) < 131073 {
		goto a
	}
	Fn8678(m, b+144)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	r = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	if l == 7 {
		goto e
	}
	e = h
f:
	if e == 0 {
		f = h
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = v
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[100])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + w
	j = g & 65535
	k = j << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	G = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = G
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	H = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = I
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	E = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2192
		return
	}
b:
	return
e:
	e = base.I32_trunc_sat_f64_u(r)
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn9162(m, b+96, b+64, 309544, 3596352)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn8030(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[101])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3873912)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn8088(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[102])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4682412653639892992
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3813144)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn8142(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, c, d, q, r, s, t, u int32
	var e, f, g, h, v, w, x, y, i, j, z, A, B, C int64
	var D, E float64
	k = m.G0
	b = k - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(l-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, o, 1)
	a = m.M
	d = p + c
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = D
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, _consts[47]))
	r = Fn10113(m, q+5036, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(r)
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	h = 4693254800362438656
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	Fn8774(m, b+128, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_eq(E, float64(0)) != 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	Fn10157(m, b+144, b+48, 582960, 4499376)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	j = 4693254800362438656
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn9183(m, b+128, b+32, b+16, b, 733570655)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn8143(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, c, d, q, r, s, t, u int32
	var e, f, g, h, v, w, x, y, i, j, z, A, B, C int64
	var D, E float64
	k = m.G0
	b = k - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(l-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, o, 1)
	a = m.M
	d = p + c
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = D
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, _consts[47]))
	r = Fn10113(m, q+5038, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(r)
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	h = 4693254800362438656
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	Fn8774(m, b+128, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_eq(E, float64(0)) != 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	Fn10157(m, b+144, b+48, 582960, 4499232)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	j = 4693254800362438656
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn9183(m, b+128, b+32, b+16, b, 733570655)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	m.G0 = b + 2208
	return
a:
	return
}
func Fn8224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, b, n, o, p, q, d, e, r, f, s, t int32
	var u, v, g, w, x, h, c, y, z, A, B, C, D, E, F, G int64
	var i int64
	var j, k, H float64
	l = m.G0
	b = l - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(n-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn10157(m, b+144, b+96, 130528, 2716584)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(g+-1) {
		goto d
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+144))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
e:
	d = 16
	e = 8
f:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	f = r + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f+d))))
	H = *(*float64)(unsafe.Add(a, uint32(f+e)))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = H
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9933(m, b+112, b+64, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto g
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
h:
	m.G0 = b + 2208
	return
a:
	return
b:
	d = 32
	e = 24
	goto f
d:
	if g == 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	q = Fn10003(m, b+80)
	a = m.M
	if q != 0 {
		goto e
	}
	goto b
g:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto h
}
func Fn8330(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[103])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3846984)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn8370(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[104])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4682412653639892992
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3874560)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn8419(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[105])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4688387674703134720
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3930648)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn8458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, b, n, o, p, q, d, e, r, f, s, t int32
	var u, v, g, w, x, h, c, y, z, A, B, C, D, E, F, G int64
	var i int64
	var j, k, H float64
	l = m.G0
	b = l - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(n-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn10157(m, b+144, b+96, 130528, 2715144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(g+-1) {
		goto d
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+144))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
e:
	d = 16
	e = 8
f:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	f = r + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f+d))))
	H = *(*float64)(unsafe.Add(a, uint32(f+e)))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = H
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9933(m, b+112, b+64, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto g
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
h:
	m.G0 = b + 2208
	return
a:
	return
b:
	d = 32
	e = 24
	goto f
d:
	if g == 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	q = Fn10003(m, b+80)
	a = m.M
	if q != 0 {
		goto e
	}
	goto b
g:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto h
}
func Fn8521(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, g, c, d, t, e, f, u, h, i, j, v, w int32
	var x int32
	var y, z float64
	var A, B, C, D, k, l, n, o, E, F, G, H, p int64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[106])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + u
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	z = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = 4681375814174900224
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn9870(m, b+80, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2160
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(y)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn9162(m, b+80, b+48, 444072, 3948576)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn8579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, e, f, r, s, d, t int32
	var g, u, v, h, w, x, y, z, A, B, C, D int64
	var E, i, j, c, k, l, n float64
	o = m.G0
	b = o - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(p-(b+96)) < 131073 {
		goto a
	}
	Fn8678(m, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e = base.I32_wrap_i64(g)
	f = base.B2i32(2 < uint32(e&-5)) & base.B2i32(e&-129 != 67)
	if f != 0 {
		goto d
	}
	c = base.F64_convert_i32_u(f)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = c
	k = float64(0)
	if base.F64_gt(c, k)|base.F64_lt(c, k) != 1 {
		goto f
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	Fn8719(m, b+64, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if 1 < uint64(h+-1) {
		goto g
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+64))
	n = float64(0)
	d = base.F64_gt(l, n) | base.F64_lt(l, n) ^ 1
c:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto h
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2144
	return
b:
	return
d:
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(E) != 0 {
		goto j
	}
	i = float64(0)
k:
	if g&4294967295 == 7 {
		goto l
	}
	j = float64(1)
m:
	c = j
	goto e
j:
	i = float64(1)
	goto k
l:
	j = i
	goto m
g:
	if base.B2i32(h == 0) != 0 {
		d = 1
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	s = Fn10003(m, b+32)
	a = m.M
	d = base.B2i32(s == 0)
	goto c
h:
	C = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto i
}
func Fn8657(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, c, d, t, l, n, b, u, e, v, o, h, w, x, y, z int32
	var i, f, W, g, X, A, B, Y, C, Z, D, E, aa, F, ab, G int32
	var H, ac, I, ad, p, J, j, K, L, ae, N, af, O int32
	var k, P, Q, R, q, r, ag, s, S, T, U int64
	V = m.G0
	c = V - 16
	m.G0 = c
	d = l1 - l0
	if uint32(d) <= 7 {
		goto a
	}
	t = 1
	l = int32(uint32(d)>>(uint(t)%32))&2147483646 + l0
	n = l + -1
	if uint32(l+t) < uint32(n) {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = 1
	P = 0
	Q = base.I64_extend_i32_u(d)
	e = (64 - base.I32_wrap_i64(base.I64_clz(Q+-1))) & 65535
	if e <= 63 {
		goto c
	}
	q = 0
	r = k << (uint(base.I64_extend_i32_u(e)) % 64)
b:
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	if b == 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(c)))
	v = b & 3
	o = n
	s = Q
	h = u + b*n
d:
	w = 0
	S = s<<13 ^ s
	T = int64(uint64(S)>>7) ^ S
	U = T<<17 ^ T
	x = base.I32_wrap_i64(U & (ag + 4294967295))
	if uint32(x) < uint32(d) {
		goto e
	}
	y = d
f:
	z = u + (l0+x-y)*b
	if uint32(b) < 4 {
		J = w
		goto g
	}
	i = 0
h:
	f = h + i
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = z + i
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(W)
	A = 1
	B = f + A
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = g + A
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(Y)
	D = 2
	E = f + D
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	F = g + D
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aa)
	G = 3
	H = f + G
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = g + G
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ac)
	p = i + 4
	if b&-4 != p {
		i = p
		goto h
	}
	if v == 0 {
		goto i
	}
	J = p
g:
	j = J
	K = v
j:
	L = h + j
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = z + j
	af = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ae)
	O = K + -1
	if O != 0 {
		j = j + 1
		K = O
		goto j
	}
i:
	if base.B2i32(uint32(l) < uint32(o)) == 0 {
		o = o + 1
		s = U
		h = h + b
		goto d
	}
a:
	m.G0 = c + 16
	return
c:
	if e == 0 {
		q = k
		r = P
		goto b
	}
	R = base.I64_extend_i32_u(e)
	q = k << (uint(R) % 64)
	r = int64(uint64(k)>>(uint(base.I64_extend_i32_u(0-e))%64)) | P<<(uint(R)%64)
	goto b
e:
	y = w
	goto f
}
func Fn8853(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, b, l, n, o, p, H, I, J, q, d, K, L, N, r, s int32
	var j, c, g, t, u, O, k, P, v, Q, w, x, y, z, A, R int32
	var B, C, D int32
	var h, E, F, S int64
	var e, T, i, f float64
	_, _ = P, Q
	G = m.G0
	b = G - 64
	m.G0 = b
	if l0 != 0 {
		goto b
	}
	l = 35129976
c:
	h = *(*int64)(unsafe.Add(a, uint32(l)))
	if l0 != 0 {
		goto d
	}
	n = 35129968
e:
	e = *(*float64)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = e
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	S = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	o = Fn10151(m, b+16, b)
	a = m.M
	if o != 2 {
		q = o
		goto f
	}
	if base.I32_wrap_i64(h) == 2 {
		f = e
		goto a
	}
	if h&4294967167 != 67 {
		f = e
		goto a
	}
	p = base.I32_trunc_sat_f64_u(e)
	if p == 0 {
		goto g
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(I+p)))
	q = base.B2i32(J == H)
f:
	if q == 0 {
		f = e
		goto a
	}
g:
	if l0 != 0 {
		goto h
	}
	d = 3
i:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	r = Fn10049(m, N, K)
	a = m.M
	s = 2147483647
	if uint32(r) < uint32(s) {
		goto j
	}
	j = s
k:
	c = 0
	g = L + j
l:
	if 127 < uint32(c) {
		goto m
	}
	if l0 != 0 {
		goto n
	}
	if uint32(c+-65) < 26 {
		goto o
	}
	t = c
p:
	D = t
q:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(D)
r:
	c = c + 1
	g = g + 2
	goto l
b:
	l = 35129960
	goto c
d:
	n = 35129952
	goto e
a:
	m.G0 = b + 64
	return base.I32_trunc_sat_f64_u(f)
h:
	d = 2
	goto i
j:
	j = r
	goto k
m:
	O = m.G0
	k = O - 16
	m.G0 = k
	Fn8850(m, k, d)
	a = m.M
	P = base.B2i32(d == 2)
	if d == 2 {
		goto s
	}
	v = 35130032
t:
	Q = base.B2i32(d == 1)
	if d == 1 {
		goto u
	}
	w = v
v:
	if d != 0 {
		goto w
	}
	x = 35129984
x:
	T = *(*float64)(unsafe.Add(a, uint32(x)))
	if d == 2 {
		goto y
	}
	y = 35132244
z:
	if d == 1 {
		goto A
	}
	z = y
B:
	if d != 0 {
		goto C
	}
	A = 35132232
D:
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	B = Fn9483(m, base.I32_trunc_sat_f64_u(T), R, c)
	a = m.M
	m.G0 = k + 16
	if 1114111 < B {
		goto E
	}
	C = B
F:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(C)
	if c != 1535 {
		goto r
	}
	i = base.F64_convert_i32_u(j)
	if l0 == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, _consts[108])) = 195
	*(*float64)(unsafe.Add(a, _consts[109])) = i
	f = i
	goto a
n:
	if uint32(c+-97) < 26 {
		goto H
	}
	u = c
I:
	D = u
	goto q
o:
	t = c + 32
	goto p
H:
	u = c + -32
	goto I
s:
	v = 35130016
	goto t
u:
	w = 35130000
	goto v
w:
	x = w
	goto x
y:
	y = 35132240
	goto z
A:
	z = 35132236
	goto B
C:
	A = z
	goto D
E:
	C = 0
	goto F
G:
	*(*int64)(unsafe.Add(a, _consts[110])) = 195
	*(*float64)(unsafe.Add(a, _consts[111])) = i
	f = i
	goto a
}
func Fn9006(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, i, j, D, k, l, E, F, n, d, e, c, o, G, H int32
	var p, I, q, J, r, s, t, K, L, N, O, P, Q, u, v, f int32
	var w, x, R, g, S int32
	var y, z, A, T, U, h, V, W, X, Y, B, Z int64
	var aa float64
	_, _, _, _ = D, F, G, N
	C = m.G0
	b = C - 128
	m.G0 = b
	i = -1
	j = 0
f:
	if i == 1 {
		t = j
		goto c
	}
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[112]))
	l = k + 1
	*(*int32)(unsafe.Add(a, _consts[112])) = l
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	E = *(*int32)(unsafe.Add(a, _consts[113]))
	if k < E {
		q = l
		goto d
	}
	F = 0
	n = *(*int32)(unsafe.Add(a, _consts[112]))
	d = *(*int32)(unsafe.Add(a, _consts[113]))
	if n <= d {
		o = d
		goto g
	}
	e = d
h:
	if e != 0 {
		goto i
	}
	c = 8
j:
	if c < n {
		e = c
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = c
	o = c
g:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[114]))
	p = Fn8674(m, H, o*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[114])) = p
	if p != 0 {
		goto k
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto l
a:
	Q = int32(m.ExcTag)
	Z = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Q == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
c:
	if t != 0 {
		goto b
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = 4663002425118949376
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9303(m, b+112, b+56, b+40, 1607383141)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if h == 0 {
		goto b
	}
	if h != 7 {
		goto p
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.I32_trunc_sat_f64_u(aa) == 0 {
		goto b
	}
p:
	if base.I32_wrap_i64(h) != 6 {
		goto q
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Fn9881(m, b+80, b+24, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = O + -1
	m.G0 = b + 128
	return
d:
	J = *(*int32)(unsafe.Add(a, _consts[114]))
	r = J + q*164 + -164
	s = b + 76
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	t = 0
	goto c
k:
	I = *(*int32)(unsafe.Add(a, _consts[112]))
	q = I
	goto d
i:
	c = e << 1
	goto j
r:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 49760)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto m
n:
	u = int32(Z)
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	w = b + 76
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if x == 0 {
		goto e
	}
	if w == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if R == w {
		goto s
	}
	g = 0
t:
	if g != 0 {
		goto u
	}
	Fn66(m, f, v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	i = g
	j = v
	goto f
e:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	g = x
	goto t
}
func Fn9028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var s, b, t, u, v, w, x, j, y, z, k, A, B, f, c, g int32
	var C, D, l, E, F, n, d, h, G, o, H, I, p, J, K, q int32
	var e, i, L, r int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an float64
	s = m.G0
	b = s - 192
	m.G0 = b
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn9152(m, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l3))) = W
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u != 0 {
		goto b
	}
	al = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(al) == 0 {
		r = l0
		goto c
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if v != 0 {
		goto d
	}
	am = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(am) == 0 {
		j = l0
		goto e
	}
d:
	X = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	w = Fn9029(m, l0, l6, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = w
e:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	y = Fn9215(m, j, b+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 58
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn9027(m, y, 1)
	a = m.M
	c = B + f
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C == A {
		goto f
	}
	*(*uint16)(unsafe.Add(a, uint32(c+g<<1)+12)) = uint16(k)
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	D = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if D != 0 {
		goto h
	}
	an = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(an) == 0 {
		o = f
		goto i
	}
h:
	l = 32
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	n = Fn9027(m, f, 1)
	a = m.M
	d = F + n
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G == E {
		goto j
	}
	*(*uint16)(unsafe.Add(a, uint32(d+h<<1)+12)) = uint16(l)
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
	o = n
i:
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	H = Fn9154(m, o, b+64, b+48, b+32, l6, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 44
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Fn9027(m, H, 1)
	a = m.M
	e = K + q
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if L == J {
		goto l
	}
	*(*uint16)(unsafe.Add(a, uint32(e+i<<1)+12)) = uint16(p)
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
	r = q
c:
	m.G0 = b + 192
	return r
a:
	return 0
f:
	*(*uint8)(unsafe.Add(a, uint32(c+g)+12)) = uint8(k)
	goto g
j:
	*(*uint8)(unsafe.Add(a, uint32(d+h)+12)) = uint8(l)
	goto k
l:
	*(*uint8)(unsafe.Add(a, uint32(e+i)+12)) = uint8(p)
	goto m
}
func Fn9040(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a5, b, J, a6, s, t, K, c, u, L, a7, N, e, O, P, Q int32
	var R, S, T, U, a8, V, W, v, X, Y, Z, aa, ab, w, a9, l int32
	var n, ac, o, d, ad, x, y, ae, af, ag, ba, ah, ai, aj, ak, al int32
	var am, an, ao, p, ap, z, aq, ar, bb, q, as, bc, r, A, B, at int32
	var au, av, bd, be, f, bf, aw, C, bg, ax, g, bh, bi, ay, az, bj int32
	var bk, bl, aA, aB, aC, aD, aE, bm, bn, aF, D, aG, E, aH, aI, bo int32
	var bp, h, bq, aJ, F, br, aK, i, bs, bt, aL, aM, bu, bv, bw, aN int32
	var aO, aP, aQ, aR, bx, by, aS, aT, aU, G, aV, aW, aX int32
	var bz, bA, bB, H, j, aY, aZ, a0, I, k, a1, a2, bC float64
	var bD, a3, bE, a4 int64
	_, _, _, _, _, _, _, _, _, _ = a6, a9, bd, bj, bk, bm, bo, bu, bv, bx
	a5 = m.G0
	b = a5 - 16
	m.G0 = b
	J = l1 + l0
	if l1 < 2 {
		goto i
	}
	a6 = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, _consts[115]))
	t = base.I32_trunc_sat_f64_u(bz)
	K = s + t
	c = l0 + 1
j:
	u = c << 3
	L = K + u
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if c <= l0 {
		v = u
		goto a
	}
	e = u
	O = c + -1
k:
	P = K + e
	Q = *(*int32)(unsafe.Add(a, uint32(P+-8)))
	if Q <= N {
		v = e
		goto a
	}
	R = t + e
	S = 2147483647
	if uint32(R) < uint32(S) {
		goto l
	}
	T = S
m:
	U = s + T
	a8 = *(*int32)(unsafe.Add(a, uint32(P+-4)))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(U))) = Q
	V = e + -8
	W = O + -1
	if l0 <= W {
		e = V
		O = W
		goto k
	}
	v = V
a:
	X = v + t
	Y = 2147483647
	if uint32(X) < uint32(Y) {
		goto n
	}
	Z = Y
o:
	aa = s + Z
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(aa))) = N
	ab = c + 1
	if ab < c {
		goto p
	}
	w = ab
q:
	if w < J {
		c = w
		goto j
	}
i:
	if l1 < 1 {
		z = l0
		goto r
	}
	a9 = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = *(*float64)(unsafe.Add(a, _consts[115]))
	n = base.I32_trunc_sat_f64_u(bA)
	ac = l + n
	o = l + (n + l0<<3)
	d = l0
	ad = l0
s:
	x = d << 3
	y = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if d <= l0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(ac+x+-4)))
	if af+1 < ae {
		goto b
	}
	if y <= af {
		p = d
		goto c
	}
	ag = x + -8
	ba = *(*int32)(unsafe.Add(a, uint32(ac+ag)))
	ah = ag + n
	ai = 2147483647
	if uint32(ah) < uint32(ai) {
		goto t
	}
	aj = ai
u:
	ak = l + aj
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(ak))) = ba
	p = d
c:
	ap = ad + 1
	if ap < J {
		o = o + 8
		d = p
		ad = ap
		goto s
	}
	z = p
r:
	*(*int32)(unsafe.Add(a, _consts[116])) = z
	aq = z - l0
	ar = aq + l0
	bb = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, _consts[116]))
	if aq < 1 {
		aI = bb
		goto d
	}
	bc = 0
	bB = *(*float64)(unsafe.Add(a, _consts[115]))
	r = q + l0<<3
	A = bc
	B = l0 + 1
	H = bB
	at = as
v:
	au = base.I32_trunc_sat_f64_u(H)
	av = *(*int32)(unsafe.Add(a, uint32(r+au)))
	if av <= A {
		I = H
		D = at
		aG = au
		goto w
	}
	bd = 0
	be = m.G0
	f = be - 16
	m.G0 = f
	bf = *(*int32)(unsafe.Add(a, _consts[116]))
	aw = (bf + 1) << 3
	C = *(*int32)(unsafe.Add(a, _consts[117]))
	if aw <= C {
		goto x
	}
	if C != 0 {
		goto y
	}
	j = float64(4096)
z:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto e
	}
	ax = base.I32_trunc_sat_f64_s(j)
A:
	g = ax
B:
	if g < aw {
		g = g << 1
		goto B
	}
	Fn8829(m, f, g)
	a = m.M
	bD = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aY = *(*float64)(unsafe.Add(a, uint32(f)))
	aZ = *(*float64)(unsafe.Add(a, _consts[115]))
	if base.F64_eq(aZ, float64(0)) != 0 {
		goto f
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[116]))
	ay = bi << 3
	if ay == bh {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, az+base.I32_trunc_sat_f64_u(aY), az+base.I32_trunc_sat_f64_u(aZ), ay)
f:
	*(*int64)(unsafe.Add(a, _consts[118])) = bD
	bj = 0
	*(*float64)(unsafe.Add(a, _consts[115])) = aY
	*(*int32)(unsafe.Add(a, _consts[117])) = g
x:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	m.G0 = f + 16
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[116]))
	a0 = *(*float64)(unsafe.Add(a, _consts[115]))
	aA = base.I32_trunc_sat_f64_u(a0)
	aB = bl<<3 + aA
	aC = 2147483647
	if uint32(aB) < uint32(aC) {
		goto C
	}
	aD = aC
D:
	aE = q + aD
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = av + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = A
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[116]))
	aF = bn + 1
	*(*int32)(unsafe.Add(a, _consts[116])) = aF
	I = a0
	D = aF
	aG = aA
w:
	E = *(*int32)(unsafe.Add(a, uint32(r+aG+4)))
	aH = E + 1
	if 1114110 < E {
		goto E
	}
	if B < ar {
		r = r + 8
		A = aH
		B = B + 1
		H = I
		at = D
		goto v
	}
E:
	if E < 1114111 {
		aI = aH
		goto d
	}
	aT = base.I32_trunc_sat_f64_u(I)
	aU = D
F:
	G = aU - as
	aV = G << 3
	if aV == 0 {
		goto G
	}
	aW = q + aT
	aX = 3
	base.MemoryCopy(m, aW+l0<<(uint(aX)%32), aW+ar<<(uint(aX)%32), aV)
G:
	*(*int32)(unsafe.Add(a, _consts[116])) = G + l0
	m.G0 = b + 16
	return G
l:
	T = R
	goto m
n:
	Z = X
	goto o
p:
	w = 2147483647
	goto q
b:
	al = x + n
	am = 2147483647
	if uint32(al) < uint32(am) {
		goto H
	}
	an = am
I:
	ao = l + an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(ao))) = ae
	p = d + 1
	goto c
t:
	aj = ah
	goto u
H:
	an = al
	goto I
d:
	bo = 0
	bp = m.G0
	h = bp - 16
	m.G0 = h
	bq = *(*int32)(unsafe.Add(a, _consts[116]))
	aJ = (bq + 1) << 3
	F = *(*int32)(unsafe.Add(a, _consts[117]))
	if aJ <= F {
		goto J
	}
	if F != 0 {
		goto K
	}
	k = float64(4096)
L:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto g
	}
	aK = base.I32_trunc_sat_f64_s(k)
M:
	i = aK
N:
	if i < aJ {
		i = i << 1
		goto N
	}
	Fn8829(m, h, i)
	a = m.M
	bE = *(*int64)(unsafe.Add(a, uint32(h)+8))
	a1 = *(*float64)(unsafe.Add(a, uint32(h)))
	a2 = *(*float64)(unsafe.Add(a, _consts[115]))
	if base.F64_eq(a2, float64(0)) != 0 {
		goto h
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[116]))
	aL = bt << 3
	if aL == bs {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aM+base.I32_trunc_sat_f64_u(a1), aM+base.I32_trunc_sat_f64_u(a2), aL)
h:
	*(*int64)(unsafe.Add(a, _consts[118])) = bE
	bu = 0
	*(*float64)(unsafe.Add(a, _consts[115])) = a1
	*(*int32)(unsafe.Add(a, _consts[117])) = i
J:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	m.G0 = h + 16
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[116]))
	bC = *(*float64)(unsafe.Add(a, _consts[115]))
	aN = base.I32_trunc_sat_f64_u(bC)
	aO = bw<<3 + aN
	aP = 2147483647
	if uint32(aO) < uint32(aP) {
		goto O
	}
	aQ = aP
P:
	aR = q + aQ
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(aR))) = aI
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[116]))
	aS = by + 1
	*(*int32)(unsafe.Add(a, _consts[116])) = aS
	aT = aN
	aU = aS
	goto F
e:
	bg = Fn10005(m, j)
	a = m.M
	ax = bg
	goto A
y:
	j = base.F64_convert_i32_s(C)
	goto z
C:
	aD = aB
	goto D
g:
	br = Fn10005(m, k)
	a = m.M
	aK = br
	goto M
K:
	k = base.F64_convert_i32_s(F)
	goto L
O:
	aQ = aO
	goto P
}
func Fn9230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, f, v, w, x, j, k, c, l, n, y, o, p, g, d int32
	var z, A, B, C, e, q, r, h, i, s, D, t, E, F, G, H int32
	var I, J, K, L int32
	var N, O, P float64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj int64
	u = m.G0
	b = u - 96
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 7 {
		goto f
	}
	if f == 67 {
		goto b
	}
	if f != 0 {
		goto c
	}
	Fn10017(m, 42, 6264)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 6264)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
h:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if X&4294967167 != 67 {
		goto i
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
d:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ad
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(P))))
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	I = Fn9197(m, b+32, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	K = Fn8935(m, b+16, b, I)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(K)
	m.G0 = b + 96
	return
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q&4294967167 != 67 {
		goto j
	}
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
k:
	V = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = W
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x != 195 {
		goto b
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = j + base.I32_trunc_sat_f64_u(O)
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	l = c << 1
	n = l + 6
	if uint32(n) < 8193 {
		goto l
	}
	y = Fn10019(m, n, 67)
	a = m.M
	e = y
e:
	q = j + e
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	if c == 0 {
		goto m
	}
	r = 4
	h = q + r
	i = k + r
	s = c
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(D)
	t = s + -1
	if t != 0 {
		h = h + 2
		i = i + 1
		s = t
		goto n
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(e)
	goto b
f:
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto g
	}
	goto c
a:
	return
j:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	Fn9072(m, b+80, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto k
l:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+13)>>3))+uint32(_consts[119]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[120]))))
	g = o * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	if !(uint32(z) <= uint32(d)) {
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121]))) = d + p
		A = *(*int32)(unsafe.Add(a, _consts[123]))
		B = 67
		*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(B)
		e = d
		goto e
	}
	C = Fn10019(m, p, 67)
	a = m.M
	e = C
	goto e
i:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	Fn9072(m, b+80, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9323(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, q, g, d float64
	var r, b, f, s, h, t, u, v, w int32
	var i, j, k, x, y, c, l, n, z, o, p, A int64
	e = float64(0)
	r = m.G0
	b = r - 144
	m.G0 = b
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f = base.I32_wrap_i64(i)
	if f == 0 {
		d = e
		goto a
	}
	if f&-129 == 67 {
		goto b
	}
	if f < 6 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(i&4294967295 == 7)&base.B2i32(base.I32_trunc_sat_f64_u(q) == 0) != 0 {
		goto b
	}
	j = 4678077829047386112
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	Fn9303(m, b+128, b+80, b+64, 1419551032)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+136))
	h = base.I32_wrap_i64(c)
	if h == 0 {
		d = e
		goto a
	}
	if h&-129 != 67 {
		goto d
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	l = 4678080028070641664
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	t = Fn10130(m, b+48, b+32)
	a = m.M
	if t != 0 {
		d = e
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	o = 4678082227093897216
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	u = Fn10130(m, b+16, b)
	a = m.M
	if u == 0 {
		goto d
	}
	d = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 144
	return
d:
	Fn10017(m, 42, 57128)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn10017(m, 42, 57048)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn9460(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, c, j, q, g, y, z, R, d, h, S, T, U, r, V, A int32
	var s, k, W, X, B, Y, Z, aa, ab, C, D, t, l, ac, ad, ae int32
	var E, af, e, i, ag, ah, ai, u, aj, F, v, n, ak, al, G, am int32
	var an, ao, ap, f, H, w, I, J, o, x, b, p, K, L, N int32
	var aq float64
	var ar, as, O, at, au, av, aw, P, ax, ay, az, aA, aB, aC int64
	_, _, _, _, _, _ = T, Y, ab, ah, am, ap
	Q = m.G0
	c = Q - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = base.I32_trunc_sat_f64_u(aq)
	g = *(*int32)(unsafe.Add(a, uint32(j+q)))
	y = g + 6
	if uint32(y) < 8193 {
		goto j
	}
	z = 195
	R = m.G0
	d = R - 32
	m.G0 = d
	h = y
c:
	S = *(*int32)(unsafe.Add(a, _consts[124]))
	if S != 0 {
		goto k
	}
	Fn10023(m)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(j+f))) = g
	if g < 1 {
		goto d
	}
	H = 2147483647
	if uint32(q) < uint32(H) {
		goto l
	}
	w = H
m:
	I = 2147483647
	if uint32(f) < uint32(I) {
		goto n
	}
	J = I
o:
	o = J
	x = w
p:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(j+4+x))))
	if uint32(b) < 97 {
		p = b
		goto a
	}
	if uint32(b) <= 122 {
		goto e
	}
	if uint32(b) < 224 {
		goto q
	}
	if b == 247 {
		p = b
		goto a
	}
	if b != 255 {
		goto e
	}
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aA
	Fn9461(m, l0, c, 1)
	a = m.M
f:
	m.G0 = c + 32
	return
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+13)>>3))+uint32(_consts[119]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[120]))))
	t = C * 12
	l = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[121])))
	ac = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[122])))
	if uint32(ac) <= uint32(l) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[121]))) = l + D
	ad = *(*int32)(unsafe.Add(a, _consts[123]))
	ae = 195
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(l)>>4)))) = uint8(ae)
	f = l
	goto b
s:
	f = B
	goto b
t:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	au = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(au) >> 20)
	aa = *(*int32)(unsafe.Add(a, _consts[72]))
	ab = Fn9991(m, aa, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = d + 32
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121]))) = k + A
	X = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(k)>>4)))) = uint8(z)
	B = k
	goto g
k:
	T = 0
	ar = *(*int64)(unsafe.Add(a, _consts[127]))
	as = *(*int64)(unsafe.Add(a, _consts[128]))
	O = ar + as
	at = Fn10050(m)
	a = m.M
	if O < at {
		goto v
	}
	*(*int64)(unsafe.Add(a, _consts[127])) = 0
	Fn10051(m, O)
	a = m.M
v:
	if !(uint32(h) < 8193) {
		U = Fn10052(m, h, z)
		a = m.M
		B = U
		goto g
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[119]))))
	V = Fn10048(m, r)
	a = m.M
	if V == 0 {
		goto t
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[120]))))
	s = r * 12
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
	W = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[122])))
	if uint32(W) <= uint32(k) {
		h = A
		goto c
	}
	goto u
r:
	E = 195
	af = m.G0
	e = af - 32
	m.G0 = e
	i = D
h:
	ag = *(*int32)(unsafe.Add(a, _consts[124]))
	if ag != 0 {
		goto w
	}
	Fn10023(m)
	a = m.M
	goto h
x:
	f = G
	goto b
y:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = an
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	ay = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(ay) >> 20)
	ao = *(*int32)(unsafe.Add(a, _consts[72]))
	ap = Fn9991(m, ao, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = e + 32
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121]))) = n + F
	al = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(n)>>4)))) = uint8(E)
	G = n
	goto i
w:
	ah = 0
	av = *(*int64)(unsafe.Add(a, _consts[127]))
	aw = *(*int64)(unsafe.Add(a, _consts[128]))
	P = av + aw
	ax = Fn10050(m)
	a = m.M
	if P < ax {
		goto A
	}
	*(*int64)(unsafe.Add(a, _consts[127])) = 0
	Fn10051(m, P)
	a = m.M
A:
	if !(uint32(i) < 8193) {
		ai = Fn10052(m, i, E)
		a = m.M
		G = ai
		goto i
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[119]))))
	aj = Fn10048(m, u)
	a = m.M
	if aj == 0 {
		goto y
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[120]))))
	v = u * 12
	n = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121])))
	ak = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[122])))
	if uint32(ak) <= uint32(n) {
		i = F
		goto h
	}
	goto z
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	goto f
l:
	w = q
	goto m
n:
	J = f
	goto o
a:
	*(*uint8)(unsafe.Add(a, uint32(j+o)+4)) = uint8(p)
	K = o + 1
	if K < o {
		goto B
	}
	L = K
C:
	N = x + 1
	if N < w+g {
		o = L
		x = N
		goto p
	}
	goto d
e:
	p = b + -32
	goto a
q:
	if b == 223 {
		goto D
	}
	if b != 181 {
		p = b
		goto a
	}
D:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
	Fn9461(m, l0, c+16, 1)
	a = m.M
	goto f
B:
	L = 2147483647
	goto C
}
func Fn9549(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var D, W, X, Y, Z, aa, E, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an int64
	var ao, b, ap, F, aq, ar, t, as, at, f, G, u, j, H, I, k int32
	var v, J, w, au, av, l, aw, c, g, n, h, ax, x, ay, K, L int32
	var o, p, i, q, y, z, N, O, r, P, az, A int32
	var aA, aB, aC, d, B, Q, R, e, S, T, C, aD, s, U, V float64
	_ = ay
	D = 0
	ao = m.G0
	b = ao - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if W&4294967167 != 67 {
		goto i
	}
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
j:
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	ab = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	F = base.I32_wrap_i64(E)
	if F == 195 {
		goto k
	}
	if F != 67 {
		goto l
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	Fn9547(m, b+80, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
m:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if au != 1 {
		goto n
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = aB
o:
	B = float64(0)
	if base.F64_gt(d, B)|base.F64_lt(d, B) != 1 {
		e = B
		goto b
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto p
	}
	e = d
b:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	S = base.F64_sub(e, e)
	if base.F64_ne(S, S) != 0 {
		goto q
	}
	T = e
r:
	l = base.I32_trunc_sat_f64_s(T)
	aw = m.G0
	c = aw - 272
	m.G0 = c
	am = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	g = Fn10139(m, c, c+16, 256)
	a = m.M
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = g + (base.B2i32(n == 43) | base.B2i32(n == 45))
	if l&-17 != 0 {
		o = l
		p = h
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ax != 48 {
		o = l
		p = h
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	ay = base.B2i32(x&223 == 88)
	if x&223 == 88 {
		goto s
	}
	K = l
t:
	if x&223 == 88 {
		goto u
	}
	L = 0
v:
	o = K
	p = h + L
c:
	if o != 0 {
		goto w
	}
	i = 10
x:
	if 34 < uint32(i+-2) {
		V = math.Float64frombits(uint64(0x7ff8000000000000))
		goto d
	}
	q = 0
	C = float64(0)
y:
	y = p + q
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	N = (z + -48) & 255
	if uint32(N) <= 9 {
		r = N
		goto e
	}
	O = z | 32
	if 25 < uint32((O+-97)&255) {
		r = 36
		goto e
	}
	r = O&255 + -87
e:
	if uint32(i) <= uint32(r) {
		goto z
	}
	q = q + 1
	C = base.F64_add(base.F64_mul(C, base.F64_convert_i32_u(i)), base.F64_convert_i32_u(r))
	goto y
i:
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	Fn9072(m, b+112, b+64)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto j
	}
a:
	return float64(0)
k:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	t = b + 48
	as = 0
	at = m.G0
	f = at - 16
	m.G0 = f
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*float64)(unsafe.Add(a, uint32(t)))
	u = base.I32_trunc_sat_f64_u(aA)
	j = *(*int32)(unsafe.Add(a, uint32(G+u)))
	if j < 1 {
		w = as
		goto f
	}
	H = 2147483647
	if uint32(u) < uint32(H) {
		goto A
	}
	I = H
B:
	k = 0
C:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(I+G+4+k))))
	if uint32(v+-9) < 5 {
		goto g
	}
	if v == 160 {
		goto g
	}
	if v != 32 {
		w = k
		goto f
	}
g:
	J = k + 1
	if j != J {
		k = J
		goto C
	}
	w = j
f:
	ag = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	Fn9529(m, b+80, f, w, j)
	a = m.M
	m.G0 = f + 16
	goto m
l:
	Fn10017(m, 42, 7376)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	I = u
	goto B
n:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	Fn9062(m, b+112, b+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = aC
	goto o
p:
	Q = float64(0)
	R = base.F64_trunc(d)
	if base.F64_eq(R, Q) != 0 {
		e = Q
		goto b
	}
	e = R
	goto b
q:
	T = float64(0)
	goto r
D:
	m.G0 = b + 128
	return V
s:
	K = 16
	goto t
u:
	L = 2
	goto v
d:
	if g == c+16 {
		goto E
	}
	Fn8673(m, g)
	a = m.M
E:
	m.G0 = c + 272
	goto D
w:
	i = o
	goto x
z:
	if q != 0 {
		goto F
	}
	A = n
	s = math.Float64frombits(uint64(0x7ff8000000000000))
h:
	if A&255 == 45 {
		goto G
	}
	U = s
H:
	V = U
	goto d
F:
	if i != 10 {
		A = n
		s = C
		goto h
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(P)
	aD = Fn9992(m, p, P)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(z)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	A = az
	s = aD
	goto h
G:
	U = base.F64_neg(s)
	goto H
}
func Fn9557(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, r, A, B, c, s, t, u, C, D, E, F int64
	var G, b, H, g, v, h, e, i, d, j, l, n, o, w, x, I int32
	var J, p, f, q, K, L, N, y, O, z, P int32
	var Q, R float64
	k = 0
	G = m.G0
	b = G - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r == k {
		goto d
	}
	if r != 7 {
		goto f
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(Q) == 0 {
		goto d
	}
f:
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Fn9551(m, b+96, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(b)+96))
	h = v + base.I32_trunc_sat_f64_u(R)
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	i = Fn10106(m, g, e)
	a = m.M
	if g < e {
		goto g
	}
	d = g
h:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	l = j + i
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(n) <= uint32(d) {
		p = j
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(o) <= uint32(d) {
		p = j
		goto e
	}
	if uint32(n) < uint32(o) {
		goto i
	}
	w = o
j:
	x = (w - d) << 3
	if x == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	base.MemoryFill(m, j+I+d<<3, int32(0), x)
k:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	p = J
e:
	*(*int32)(unsafe.Add(a, uint32(p+i))) = d
	if e < 1 {
		goto l
	}
	f = g
	q = v
m:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(K) <= uint32(f) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(L) <= uint32(f) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = *(*int64)(unsafe.Add(a, uint32(q+N)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
c:
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	Fn9290(m, b+80, b+32, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	Fn10112(m, i, f, b)
	a = m.M
	z = f + 1
	if e != z {
		f = z
		q = q + 8
		goto m
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(i)
	m.G0 = b + 112
	return
d:
	Fn10017(m, 42, 58648)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	d = e
	goto h
i:
	w = n
	goto j
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	goto c
n:
	if c&4398046511104 != 0 {
		y = b + 64
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
}
func Fn9634(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var f int64
	var d, a, g, h, i, j, e, b, k, l float64
	f = 0
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(c, uint32(l0))) = f
	d = *(*float64)(unsafe.Add(c, uint32(l1)))
	a = base.F64_add(base.F64_floor(base.F64_div(d, float64(3.1556952e+10))), float64(1970))
	g = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(a, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(a, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(a, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(a, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(g, d) == 0 {
		goto d
	}
	b = base.F64_add(a, float64(-1))
a:
	k = float64(400)
	if base.F64_eq(base.F64_sub(b, base.F64_mul(base.F64_floor(base.F64_div(b, k)), k)), float64(0)) != 0 {
		goto e
	}
	l = float64(100)
	if base.F64_eq(base.F64_sub(b, base.F64_mul(base.F64_floor(base.F64_div(b, l)), l)), float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(base.F64_add(b, base.F64_mul(base.F64_floor(base.F64_mul(b, float64(0.25))), float64(-4))), float64(0)) != 0 {
		goto b
	}
e:
	*(*int64)(unsafe.Add(c, uint32(l0))) = 4607182418800017408
b:
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = 1
	return
d:
	h = float64(366)
	i = float64(400)
	if base.F64_eq(base.F64_sub(a, base.F64_mul(base.F64_floor(base.F64_div(a, i)), i)), float64(0)) != 0 {
		e = h
		goto c
	}
	j = float64(100)
	if base.F64_eq(base.F64_sub(a, base.F64_mul(base.F64_floor(base.F64_div(a, j)), j)), float64(0)) != 0 {
		goto f
	}
	if base.F64_eq(base.F64_add(a, base.F64_mul(base.F64_floor(base.F64_mul(a, float64(0.25))), float64(-4))), float64(0)) != 0 {
		e = h
		goto c
	}
f:
	e = float64(365)
c:
	if base.F64_le(base.F64_add(base.F64_mul(e, float64(8.64e+07)), g), d) == 0 {
		b = a
		goto a
	}
	b = base.F64_add(a, float64(1))
	goto a
}
func Fn9693(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n int32
	var c, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D, E, F, G, H int64
	var I, J float64
	d = m.G0
	b = d - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(e-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	o = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	p = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	Fn9881(m, b+208, b+128, b+112)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	Fn10157(m, b+192, b+96, 1110408, 6337968)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn9878(m, b+224, b+80, b+64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if j != 0 {
		goto d
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto c
	}
d:
	w = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn9878(m, b+160, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if l != 0 {
		goto e
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(J) == 0 {
		goto c
	}
e:
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9878(m, b+144, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l2))) = F
c:
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2288
	return
a:
	return
}
func Fn9964(m *base.Module) {
	a := m.M
	var aJ, b, g, p, ac, d, ad, aK, aL, aM, ae, aN, E, af, aO, F int32
	var c, q, h, r, i, ag, ah, G, H, e, aP, s, t, I, aQ, aR int32
	var ai, u, aj, ak, aS, al, J, K, L, am, j, aT, N, an, O, aU int32
	var P, aV, ao, aW, aX, v, k, w, l, ap, aq, Q, R, f, aY, x int32
	var y, S, aZ, a0, ar, z, as, at, a1, au, T, U, V, av, n, a2 int32
	var W, aw, a3, ax, A, a4, ay, X, B, az, a5, aA, C, aB, a6, D int32
	var a7, Y, a8, aC, aD, aE, a9, ba, bb, Z, bc, aF, aG, bd, be, aa int32
	var bf, bg, aH, aI int32
	var ab, o int64
	_, _, _, _ = aO, a3, ba, bf
	aJ = m.G0
	b = aJ - 4128
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, g+16, int32(33718288), int32(16368))
	base.MemoryCopy(m, g+1392640, int32(35110912), int32(440))
	p = int32(*(*int16)(unsafe.Add(a, _consts[131])))
	if p != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = 28
	d = -1
a:
	if d < 16385 {
		goto m
	}
	base.MemoryCopy(m, g+16384, int32(33734656), int32(1376256))
e:
	Fn9953(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto n
	}
	m.G0 = b + 4128
	return
m:
	ad = 33554560
	aK = int32(*(*int8)(unsafe.Add(a, _consts[133])))
	aL = Fn8654(m, 33554772, aK, 4)
	a = m.M
	if aL != 0 {
		goto o
	}
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[132])) = 28
	c = aM
p:
	if c == 0 {
		goto q
	}
	q = b + 32
	h = 4095
	r = q
r:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == ag {
		ai = h
		u = r
		goto i
	}
	ah = ag - i
	G = Fn8654(m, i, 10, ah)
	a = m.M
	if G != 0 {
		goto s
	}
	H = ah
t:
	if uint32(H) < uint32(h) {
		goto u
	}
	e = h
v:
	if e == 0 {
		goto w
	}
	base.MemoryCopy(m, r, i, e)
w:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = aP + e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	t = r + e
	if G != 0 {
		j = t
		goto b
	}
	I = h - e
	if I == 0 {
		j = t
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == aQ {
		ai = I
		u = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	al = I
	J = t
	K = aR
x:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	L = J + 1
	if K&255 == 10 {
		j = L
		goto b
	}
	am = al + -1
	if am != 0 {
		h = am
		r = L
		goto r
	}
	j = L
b:
	if q != 0 {
		goto y
	}
	an = 0
z:
	if an == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	O = 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + O
	aU = m.G0
	P = aU - O
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b
	aV = Fn9856(m, b+32, 33554606, b)
	a = m.M
	m.G0 = P + O
	if aV < 3 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ao == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 33718272 < uint32(aW) {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 33718272 < uint32(aX) {
		goto C
	}
f:
	v = b + 32
	k = 4095
	w = v
D:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == ap {
		ar = k
		z = w
		goto j
	}
	aq = ap - l
	Q = Fn8654(m, l, 10, aq)
	a = m.M
	if Q != 0 {
		goto E
	}
	R = aq
F:
	if uint32(R) < uint32(k) {
		goto G
	}
	f = k
H:
	if f == 0 {
		goto I
	}
	base.MemoryCopy(m, w, l, f)
I:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = aY + f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	y = w + f
	if Q != 0 {
		n = y
		goto c
	}
	S = k - f
	if S == 0 {
		n = y
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == aZ {
		ar = S
		z = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	au = S
	T = y
	U = a0
J:
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(U)
	V = T + 1
	if U&255 == 10 {
		n = V
		goto c
	}
	av = au + -1
	if av != 0 {
		k = av
		w = V
		goto D
	}
	n = V
c:
	if v != 0 {
		goto K
	}
	aw = 0
L:
	if aw != 0 {
		goto B
	}
A:
	a3 = Fn9861(m, c)
	a = m.M
q:
	base.MemoryCopy(m, g+16384, int32(33734656), int32(1376256))
	goto e
l:
	if -2 < p {
		goto M
	}
	switch p&255 + -1 {
	case 0:
		ac = 200809
		goto N
	case 1:
		goto O
	default:
	case 3:
		goto P
	case 5, 6:
		goto Q
	case 9:
		goto R
	case 10:
		goto S
	}
M:
	ac = p
N:
	d = ac
	goto a
R:
	d = 0
	goto a
Q:
	d = 1
	goto a
S:
	d = 2147483647
	goto a
P:
	d = 65536
	goto a
O:
	d = 131072
	goto a
C:
	ax = b + 32 + ao
	A = 0
T:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+A))))
	if a4 != 0 {
		A = A + 1
		goto T
	}
	ay = A + 1
	if ay == 0 {
		goto U
	}
	base.MemoryCopy(m, b+32, ax, ay)
U:
	X = b + 32
	B = 0
V:
	az = B + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(X+B))))
	if a5 != 0 {
		B = az
		goto V
	}
	aH = 0
	aA = B + aH
	C = aH
W:
	aB = C + 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[134]))))
	if a6 != 0 {
		C = aB
		goto W
	}
	ab = 0
	if az == 1 {
		o = ab
		goto d
	}
	if aB == 1 {
		o = ab
		goto d
	}
	aI = 0
	D = aI
X:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(X+D))))
	Y = 0
Y:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[134]))))
	if a7&255 == a8 {
		goto Z
	}
	aC = Y + 1
	if C+aI == aC {
		goto aa
	}
	Y = aC
	goto Y
o:
	ae = 0
	aN = Fn9819(m, ad)
	a = m.M
	E = Fn9827(m, 33554522, aN)
	a = m.M
	if E < ae {
		F = ae
		goto k
	}
	af = Fn9841(m, E, ad)
	a = m.M
	if af != 0 {
		F = af
		goto k
	}
	aO = Fn8676(m, E)
	a = m.M
	F = 0
k:
	c = F
	goto p
g:
	an = N
	goto z
y:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aT)
	N = q
	goto g
i:
	aj = Fn9845(m, c)
	a = m.M
	if -1 < aj {
		al = ai
		J = u
		K = aj
		goto x
	}
	ak = 0
	if u == q {
		N = ak
		goto g
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aS&16 == 0 {
		N = ak
		goto g
	}
	j = u
	goto b
s:
	H = G - i + 1
	goto t
u:
	e = H
	goto v
h:
	aw = W
	goto L
K:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(a2)
	W = v
	goto h
j:
	as = Fn9845(m, c)
	a = m.M
	if -1 < as {
		au = ar
		T = z
		U = as
		goto J
	}
	at = 0
	if z == v {
		W = at
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a1&16 == 0 {
		W = at
		goto h
	}
	n = z
	goto c
E:
	R = Q - l + 1
	goto F
G:
	f = R
	goto H
ab:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(X+aE))) = uint8(a9)
	ba = Fn9861(m, c)
	a = m.M
	bb = m.G0
	Z = bb - 16
	m.G0 = Z
	bc = *(*int32)(unsafe.Add(a, _consts[135]))
	aF = Fn9823(m, b+32, Z+12, 35128688, bc)
	a = m.M
	aG = -1
	if aF != aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = 44
	aa = aG
ad:
	m.G0 = Z + 16
	base.MemoryCopy(m, g+16384, int32(33734656), int32(1376256))
	if aa < 0 {
		goto e
	}
	bf = Fn8676(m, aa)
	a = m.M
	goto e
d:
	if o&4294967296 == 0 {
		goto ae
	}
	aE = base.I32_wrap_i64(o)
af:
	goto ab
ag:
	o = ab
	goto d
aa:
	aD = D + 1
	if aA != aD {
		D = aD
		goto X
	}
	goto ag
Z:
	o = base.I64_extend_i32_u(D) | 4294967296
	goto d
ae:
	aE = aA
	goto af
ac:
	bd = *(*int32)(unsafe.Add(a, _consts[136]))
	be = Fn9825(m, aF, bd, 67108864)
	a = m.M
	aa = be
	goto ad
n:
	return
}
func Fn9985(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var s, t, c, u, T, d, i, v, U, e, j, w, V, f, x, b int32
	var k, y, z, A, l, B, g, C, W, n, D, E, F, G, h, X int32
	var H, I, Y, J, o int32
	var K, L, N, p, O, q, P, Q, r, R, S int64
	s = -1
	if uint64(l0+-67908586878892801) < 18310926899920143615 {
		o = s
	} else {
		K = l0 + -951868800
		L = 86400
		N = base.I64_div_s(K, L)
		p = K - N*L
		O = 63
		q = p>>(uint(O)%64) + N
		P = 146097
		Q = base.I64_div_s(q, P)
		r = q - Q*P
		t = base.I32_wrap_i64(r)
		if r < 0 {
			c = t + 146097
		} else {
			c = t
		}
		u = 36524
		T = base.I32_div_u_s(c, u)
		if uint32(c+-146096) < uint32(u) {
			d = 3
		} else {
			d = T
		}
		i = d*-36524 + c
		v = 1461
		U = base.I32_div_s(i, v)
		if uint32(i+-36525) < uint32(v) {
			e = 24
		} else {
			e = U
		}
		j = e*-1461 + i
		w = 365
		V = base.I32_div_s(j, w)
		if uint32(j+-1460) < uint32(w) {
			f = 3
		} else {
			f = V
		}
		x = 31
		R = base.I64_rem_s(q+3, int64(7))
		b = f*-365 + j
		if b < x {
			g = 0
			C = b
		} else {
			k = 0
			y = x
			z = b
			for {
				A = k + 1
				l = z - y
				B = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[137]))))
				if B <= l {
					k = A
					y = B
					z = l
					continue
				}
				break
				break
			}
			g = A
			C = l
		}
		W = base.B2i32(9 < uint32(g))
		S = (r>>(uint(O)%64)+Q)*400 + base.I64_extend_i32_s(e<<2+d*100+f) + base.I64_extend_i32_u(W)
		if uint64(S+-2147483548) < 18446744069414584320 {
			o = s
		} else {
			n = 0
			if b < 306 {
				D = b + base.B2i32(f == n)&(base.B2i32(d == n)|base.B2i32(e != n)) + 59
			} else {
				D = b + -306
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+28)) = D
			E = base.I32_wrap_i64(R)
			if R < 0 {
				F = E + 7
			} else {
				F = E
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = F
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = C + 1
			G = base.I32_wrap_i64(p)
			if p < 0 {
				h = G + 86400
			} else {
				h = G
			}
			X = base.I32_div_u_s(h, int32(3600))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(S) + 100
			H = 60
			I = base.I32_div_u_s(h, H)
			Y = base.I32_rem_u_s(I, H)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Y
			if 9 < uint32(g) {
				J = -10
			} else {
				J = 2
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = J + g
			*(*int32)(unsafe.Add(a, uint32(l1))) = h - I*60
			o = 0
		}
	}
	return o
}
func Fn10029(m *base.Module) {
	a := m.M
	var b, e, f, g, l, d, c, n, o, h, p, q, i, j, k int32
	var r int64
	b = 2
	for {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))))
		if e == 0 {
		} else {
			f = e
			for {
				g = f + -1
				*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = uint8(g)
				l = *(*int32)(unsafe.Add(a, uint32(b<<5+35198352+g&255<<2)))
				d = 0
				for {
					c = l + d
					n = 0
					o = *(*int32)(unsafe.Add(a, _consts[139]))
					*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(n)
					h = int32(uint32(c)>>3) & 536870904
					r = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
					*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[140]))) = r | int64(1)<<(uint(base.I64_extend_i32_u(c))%64)
					p = *(*int32)(unsafe.Add(a, _consts[141]))
					*(*int32)(unsafe.Add(a, _consts[141])) = p + 1
					q = *(*int32)(unsafe.Add(a, _consts[142]))
					if uint32(q) <= uint32(c) {
					} else {
						*(*int32)(unsafe.Add(a, _consts[142])) = c
					}
					i = d + 1
					if b != i {
						d = i
						continue
					}
					break
					break
				}
				j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))))
				if j != 0 {
					f = j
					continue
				}
				break
				break
			}
		}
		k = b + 1
		if k != 17 {
			b = k
			continue
		}
		break
		break
	}
	return
}
func Fn10086(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, c, n, O, A, P, Q, R, d, B, o, p, g, h, q, C int32
	var D, r, E, S, i, s, e, T, U, V, t, F, W, X, j, u int32
	var G, v, Y, Z, w, H, l, aa, x int32
	var ab, b, ac, I, ad, J, ae, af int64
	var ag, f, y, z, K, k, L float64
	N = m.G0
	c = N - 16
	m.G0 = c
	n = 1
	if l0 < n {
		x = n
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[143]))
	A = int32(uint32(l0) >> 5)
	ab = *(*int64)(unsafe.Add(a, uint32(O+A&67108608+A&224)))
	if int64(uint64(ab)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		x = n
		goto b
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[144]))
	R = *(*int32)(unsafe.Add(a, _consts[145]))
	if R != 0 {
		goto f
	}
	d = P
g:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	o = B + l0
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(p) <= uint32(d) {
		l = d
		goto h
	}
	g = l0 + d<<4 + B + 16
	h = d
	q = d
i:
	b = *(*int64)(unsafe.Add(a, uint32(g+-8)))
	if 18444492273895866367 < uint64(b) {
		goto j
	}
	y = base.F64_reinterpret_i64(b)
	D = 1
k:
	z = y
	r = D
	K = y
l:
	E = base.I32_trunc_sat_f64_s(K)
	if E < 1 {
		k = z
		i = r
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[124]))
	if uint32(E) < uint32(S) {
		goto m
	}
	k = z
	i = r
c:
	s = 1
	if uint32(i) < 3 {
		j = s
		goto a
	}
	if i != 4 {
		L = k
		goto n
	}
	if base.F64_lt(k, float64(2.251799813685248e+15)) != 0 {
		j = s
		goto a
	}
	L = base.F64_add(k, float64(-2.251799813685248e+15))
n:
	e = base.I32_trunc_sat_f64_s(L)
	if e == 0 {
		j = s
		goto a
	}
	if e < 1 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[124]))
	if uint32(T) <= uint32(e) {
		goto d
	}
	U = Fn10063(m, e, i)
	a = m.M
	u = U
e:
	if u == 0 {
		w = h
		goto o
	}
m:
	if q == h {
		goto p
	}
	G = 4
	v = o + 8 + h<<(uint(G)%32)
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(v))) = b
	Z = *(*int32)(unsafe.Add(a, uint32(g+G)))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Z
p:
	w = h + 1
o:
	H = q + 1
	if p != H {
		g = g + 16
		h = w
		q = H
		goto i
	}
	l = w
h:
	*(*int32)(unsafe.Add(a, uint32(o))) = l
	aa = *(*int32)(unsafe.Add(a, _consts[145]))
	if aa != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = l
q:
	x = base.B2i32(l != p)
b:
	m.G0 = c + 16
	return x
f:
	d = Q
	goto g
r:
	if base.F64_lt(f, float64(2.251799813685248e+15)) != 0 {
		k = f
		i = 4
		goto c
	}
	z = f
	r = 4
	K = base.F64_add(f, float64(-2.251799813685248e+15))
	goto l
j:
	if b&4398046511104 == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(b)), float64(2.251799813685248e+15))
	ac = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ag = *(*float64)(unsafe.Add(a, uint32(c)))
	f = ag
	I = ac
t:
	C = base.I32_wrap_i64(I)
	if C == 4 {
		goto r
	}
	y = f
	D = C
	goto k
s:
	f = base.F64_convert_i32_u(base.I32_wrap_i64(b))
	I = int64(uint64(b)>>43) & 255
	goto t
a:
	u = j
	goto e
d:
	V = *(*int32)(unsafe.Add(a, _consts[143]))
	t = V + int32(uint32(e)>>5)&134217696
	ad = *(*int64)(unsafe.Add(a, uint32(t)))
	F = int32(uint32(e) >> 4)
	J = int64(1) << (uint(base.I64_extend_i32_u(F)) % 64)
	if ad&J == 0 {
		j = 0
		goto a
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[145]))
	if X == W {
		goto u
	}
	ae = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if base.B2i32(ae&J == 0) != 0 {
		u = 1
		goto e
	}
u:
	af = *(*int64)(unsafe.Add(a, uint32(t)+8))
	j = base.I32_wrap_i64(int64(uint64(af)>>(uint(base.I64_extend_i32_u(F&63))%64))) & 1
	goto a
}
func Fn10925(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	a = d - 304
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	f = *(*int32)(unsafe.Add(b, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	h = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	Fn557(m, l0, f, a+176, a+160, a+144, a+128, a+112, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 304
	return
}
func Fn12920(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	a = d - 304
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	f = *(*int32)(unsafe.Add(b, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	h = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	Fn6736(m, l0, f, a+176, a+160, a+144, a+128, a+112, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 304
	return
}
func Fn17958(m *base.Module, l0 float64) float64 {
	var a, e, f, g, h int64
	var p, q, i, r int32
	var j, d, s, t, b, k, l, u, v, w, n, o, c, x float64
	a = base.I64_reinterpret_f64(l0)
	if 4503599627370496 <= a {
		goto c
	}
	p = base.F64_eq(l0, float64(0))
	if p != 0 {
		goto d
	}
	j = math.Float64frombits(uint64(0x7ff8000000000000))
e:
	if p != 0 {
		d = j
		goto a
	}
	if a < 0 {
		d = j
		goto a
	}
	g = int64(uint64(base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))) >> 32)
	i = -1077
	h = a & 4294967295
b:
	r = base.I32_wrap_i64(g) + 614242
	s = base.F64_convert_i32_s(int32(uint32(r)>>20) + i)
	t = base.F64_mul(s, float64(0.30102999566361177))
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(r&1048575+1072079006)<<32|h), float64(-1))
	k = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	l = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b, k)) & -4294967296)
	u = float64(0.4342944818781689)
	v = base.F64_mul(l, u)
	w = base.F64_add(t, v)
	n = base.F64_div(b, base.F64_add(b, float64(2)))
	o = base.F64_mul(n, n)
	c = base.F64_mul(o, o)
	x = base.F64_add(base.F64_sub(base.F64_sub(b, l), k), base.F64_mul(n, base.F64_add(k, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(o, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))))
	return base.F64_add(w, base.F64_add(base.F64_add(v, base.F64_sub(t, w)), base.F64_add(base.F64_mul(x, u), base.F64_add(base.F64_mul(s, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(x, l), float64(2.5082946711645275e-11))))))
a:
	return d
c:
	if 9218868437227405311 < uint64(a) {
		d = l0
		goto a
	}
	e = a & 4294967295
	q = -1023
	f = int64(uint64(a) >> 32)
	if f != 1072693248 {
		g = f
		i = q
		h = e
		goto b
	}
	if e != 0 {
		g = f
		i = q
		h = e
		goto b
	}
	d = float64(0)
	goto a
d:
	j = math.Float64frombits(uint64(0xfff0000000000000))
	goto e
}
