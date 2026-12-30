package p53

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p52"
	"math"
	"unsafe"
)

func Fn86(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, c, p, q, r, s, t, u, e, v, f, g, w int32
	var x, y int32
	var z, A, h, B, C, D, E, F, d, G, H, I, J, K, L, N int64
	var O, P, Q, R, S, i int64
	var j, T, k float64
	l = m.G0
	b = l - 192
	m.G0 = b
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	Fn2612(m, b+176, b+112, 87824, 1464056)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	j = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = j
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	c = o + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2624)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	T = *(*float64)(unsafe.Add(a, uint32(c)+2616))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = T
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn768(m, b+128, l1, b+96, b+80, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = int64(*(*uint32)(unsafe.Add(a, uint32(b)+136)))
	k = *(*float64)(unsafe.Add(a, uint32(b)+128))
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn2612(m, b+160, b+48, 87904, 1464128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if r == 0 {
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	Fn1531(m, b+144, b+32, 87976, b+16, 1464200, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(k) != 0 {
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn243(m, b+128, l1, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 192
	return
a:
	return
e:
	Fn2501(m, 42, 67560)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = k
	if uint32(base.I32_wrap_i64(d)) < 3 {
		goto b
	}
	u = 0
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	if e == u {
		goto d
	}
	if uint32(l1) < uint32(e) {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	f = int32(uint32(l1) >> 5)
	g = v + f&134217472 + f&224
	R = *(*int64)(unsafe.Add(a, uint32(g)))
	S = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if R&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(S^-1) == 0 {
		goto d
	}
f:
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(w+int32(uint32(l1)>>9)))) = uint8(x)
d:
	goto b
	goto b
}
func Fn96(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, h, i, j, k, l, n, o, p, q, r, s, t, u, v int64
	var w, x, y, f int64
	var z, b, A, c, B, C, D, E, F, G, H int32
	var I, J, g, K float64
	d = 0
	z = m.G0
	b = z - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	c = A + l1
	I = *(*float64)(unsafe.Add(a, uint32(c)+360))
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = I
	if e != 1 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
c:
	J = *(*float64)(unsafe.Add(a, uint32(b)+144))
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(C)
	g = base.F64_add(J, float64(1))
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = g
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	K = *(*float64)(unsafe.Add(a, uint32(c)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = K
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn2612(m, b+128, b+80, 69792, 1395656)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1685(m, b+112, b+64, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F != 0 {
		goto d
	}
	Fn2501(m, 42, 67560)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	Fn989(m, b+144, b+96)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto c
	}
a:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn1531(m, b+112, b+16, 69792, b, 1395728, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 176
	return
}
func Fn104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, i, j, k, l, n, o, p, q, r, s, t, u, e int64
	var v, b, w, x, f, y, z, A, g, B, C int32
	var D, h, E float64
	c = 0
	v = m.G0
	b = v - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w != 7 {
		goto b
	}
	D = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(D) != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	f = x + l1
	h = *(*float64)(unsafe.Add(a, uint32(f)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = h
	d = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2384)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	i = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	Fn2612(m, b+112, b+32, 69792, 1423088)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn96(m, b+96, l1, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 176
	return
b:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	g = A + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2384)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	E = *(*float64)(unsafe.Add(a, uint32(g)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = E
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	Fn2612(m, b+144, b+80, 99568, 1423160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn96(m, b+128, l1, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto c
	}
a:
	return
}
func Fn169(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, k, o, p, E, q, r, l, d, F, G, H, I, e, J int32
	var K, f, s, t, u, L, v, N, w, x, n, g, O, P, Q, R int32
	var h, S, T, i, y, z, A, c, U, V, B, W, X, Y, Z int32
	var aa, ab, ac, ad, C, ae, af, ag, ah, j, ai, aj, ak, al, am, an int64
	var ao int64
	var ap, aq, ar float64
	D = m.G0
	b = D - 224
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	o = k + l1
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(o)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ap = *(*float64)(unsafe.Add(a, uint32(o)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ap
	p = b + 192
	E = 2
	q = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[7]))))
	l = q * 12
	d = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
	F = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if uint32(F) <= uint32(d) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8]))) = d + r
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = 7
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(d)>>4)))) = uint8(H)
	e = d
c:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(e)
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	f = K + e
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(E)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(J)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 65536
	s = e + 16
	t = 2147483647
	if uint32(s) < uint32(t) {
		goto d
	}
	u = t
e:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	Fn2612(m, b+176, b+112, 72968, 1209968)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+176))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+184))
	v = b + 176
	N = 2
	w = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[7]))))
	n = w * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	O = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	if uint32(O) <= uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8]))) = g + x
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = 7
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(g)>>4)))) = uint8(Q)
	h = g
g:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(h)
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	i = T + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	y = h + 16
	z = 2147483647
	if uint32(y) < uint32(z) {
		goto h
	}
	A = z
i:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	ar = *(*float64)(unsafe.Add(a, uint32(b)+176))
	c = k + base.I32_trunc_sat_f64_u(ar)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ad)
	U = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aq
	V = 2
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(V)
	B = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
	if B != 0 {
		goto j
	}
	W = Fn2581(m, 98280)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(W)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	ae = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn1456(m, b+144, b+96, 1063232, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
k:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	ai = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn2439(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.G0 = b + 224
	return
b:
	I = Fn2503(m, r, 7)
	a = m.M
	e = I
	goto c
d:
	u = s
	goto e
a:
	return
f:
	R = Fn2503(m, x, 7)
	a = m.M
	h = R
	goto g
h:
	A = y
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(B)
	goto k
}
func Fn207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, w, i, j, h, e, x, y, z, A, c, B, k, C, l int32
	var D, E, F, G, n, d, H, o, I, p, q, J, K, L, N, r int32
	var O, P, Q, R int32
	var S, T, f, s, U, g, V, W, t, X, Y, Z, aa, ab, u int64
	var ac, ad float64
	v = m.G0
	b = v - 192
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[7]))))
	h = i * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if uint32(x) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = e + j
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = 37
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(e)>>4)))) = uint8(z)
	c = e
d:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(B+c))) = l1
	k = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	l = C + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(D+c)+4)) = 1
	E = Fn2579(m, w+883, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + n
	H = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_convert_i32_u(E)
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	if o == G {
		goto b
	}
	if uint32(c) < uint32(o) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	p = int32(uint32(c) >> 5)
	q = I + p&134217472 + p&224
	S = *(*int64)(unsafe.Add(a, uint32(q)))
	T = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if S&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(T^-1) == 0 {
		goto b
	}
e:
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(c)>>9)))) = uint8(K)
b:
	ac = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ac
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	U = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn1693(m, b+160, b+80, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	r = n + N
	ad = *(*float64)(unsafe.Add(a, uint32(r)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ad
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	t = int64(*(*uint8)(unsafe.Add(a, uint32(r)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Fn1693(m, b+144, b+48, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if P != 0 {
		goto f
	}
	Fn2501(m, 42, 67560)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = Fn2503(m, j, 37)
	a = m.M
	c = A
	goto d
a:
	return
f:
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn1531(m, b+96, b+16, 66960, b, 1317032, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 192
	return
}
func Fn217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, w, i, j, h, e, x, y, z, A, c, B, k, C, l int32
	var D, E, F, G, n, d, H, o, I, p, q, J, K, L, N, r int32
	var O, P, Q, R int32
	var S, T, f, s, U, g, V, W, t, X, Y, Z, aa, ab, u int64
	var ac, ad float64
	v = m.G0
	b = v - 192
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[7]))))
	h = i * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if uint32(x) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = e + j
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = 37
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(e)>>4)))) = uint8(z)
	c = e
d:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(B+c))) = l1
	k = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	l = C + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(D+c)+4)) = 1
	E = Fn2579(m, w+126, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + n
	H = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_convert_i32_u(E)
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	if o == G {
		goto b
	}
	if uint32(c) < uint32(o) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	p = int32(uint32(c) >> 5)
	q = I + p&134217472 + p&224
	S = *(*int64)(unsafe.Add(a, uint32(q)))
	T = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if S&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(T^-1) == 0 {
		goto b
	}
e:
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(c)>>9)))) = uint8(K)
b:
	ac = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ac
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	U = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn1693(m, b+160, b+80, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	r = n + N
	ad = *(*float64)(unsafe.Add(a, uint32(r)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ad
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	t = int64(*(*uint8)(unsafe.Add(a, uint32(r)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Fn1693(m, b+144, b+48, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if P != 0 {
		goto f
	}
	Fn2501(m, 42, 67560)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = Fn2503(m, j, 37)
	a = m.M
	c = A
	goto d
a:
	return
f:
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn1531(m, b+96, b+16, 66960, b, 1102184, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 192
	return
}
func Fn225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, d, r, e, f, g int32
	var c, h, i, s, t, u, v, j, k, w, x, y, z, A, B, C int64
	var D, E, F, G, H int64
	var I, J float64
	l = m.G0
	b = l - 192
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	h = 4680462120012218368
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	Fn1090(m, b+176, b+96, b+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_eq(I, float64(0)) != 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	Fn2612(m, b+160, b+32, 83320, 1106936)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = b + 160
d:
	y = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	z = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto b
	}
	if f&2147483519 == 67 {
		goto b
	}
	J = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(J) != 0) != 0 {
		g = e
		goto f
	}
b:
	g = b
f:
	E = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
g:
	m.G0 = b + 192
	return
a:
	return
c:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	k = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	Fn1510(m, b+160, b+64, -199021106)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn2612(m, b+144, b+48, 83320, 1107008)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = b + 144
	goto d
e:
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto g
}
func Fn249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, c, t, g, h, u, v, w int32
	var i, x, y, j, k, l, e, z, A, B, C, D, n int64
	var o, E, d, p, f, q, F, G, H float64
	r = m.G0
	b = r - 176
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	c = s + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	o = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
	if i == 1 {
		d = o
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	Fn1001(m, b+144, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+144))
	d = E
b:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto c
	}
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
d:
	if h&6 == 0 {
		goto e
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = F
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	G = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = G
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	H = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = H
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn1689(m, b+96, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto g
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
h:
	m.G0 = b + 176
	return
a:
	return
c:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		g = 0
		goto i
	}
	p = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), p)), d)
	if base.F64_lt(f, float64(0)) != 0 {
		goto j
	}
	q = f
k:
	g = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
i:
	h = g
	goto d
j:
	q = base.F64_add(f, p)
	goto k
e:
	Fn247(m, b+144, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
g:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto h
}
func Fn253(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, e, n, o, p int32
	var c, q, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	var d, f, g, h float64
	i = m.G0
	b = i - 176
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	Fn2612(m, b+160, b+96, 73896, 1391552)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	k = Fn2593(m, b+80, 94008, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	d = base.F64_convert_i32_s(k)
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	f = float64(0)
	if base.F64_gt(d, f)|base.F64_lt(d, f) != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	Fn2612(m, b+144, b+64, 73896, 1391624)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	e = Fn2593(m, b+48, 94016, 2)
	a = m.M
	if e != 0 {
		goto c
	}
	h = base.F64_convert_i32_u(e)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
b:
	m.G0 = b + 176
	return
a:
	return
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn2612(m, b+128, b+32, 94816, 1391696)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	Fn2612(m, b+112, b+16, 99352, 1391768)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	p = Fn2593(m, b, 98264, 7)
	a = m.M
	if p != 0 {
		goto e
	}
	g = float64(1)
f:
	h = g
	goto d
e:
	g = float64(0)
	goto f
}
func Fn266(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, t, u, g, v, h, i, j, w, x, y, z, A, B, C, D int64
	var E, k int64
	var F, b, G, c, d, H, I, J, K, L, l, N, n, o, O, P int32
	var Q, R, p, S, q, r, T, U int32
	var e, s, V, W float64
	f = 0
	F = m.G0
	b = F - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	c = G + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1392)))
	e = *(*float64)(unsafe.Add(a, uint32(c)+1384))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(d) & 255
	if 1 < uint32((d+-1)&255) {
		goto f
	}
	s = float64(0)
	if base.F64_gt(e, s)|base.F64_lt(e, s) == 1 {
		goto b
	}
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 176
	return
b:
	V = *(*float64)(unsafe.Add(a, uint32(c)+1384))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = V
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1392)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	Fn2612(m, b+144, b+64, 95072, 1170008)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	W = *(*float64)(unsafe.Add(a, uint32(c)+1400))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = W
	h = 4681270810814447616
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1408)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn1689(m, b+96, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	K = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+1392)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(c)+1384)) = 0
	L = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	if l == L {
		goto d
	}
	if uint32(l1) < uint32(l) {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	n = int32(uint32(l1) >> 5)
	o = N + n&134217472 + n&224
	B = *(*int64)(unsafe.Add(a, uint32(o)))
	C = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if B&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(C^-1) == 0 {
		goto d
	}
g:
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(l1)>>9)))) = uint8(P)
d:
	Q = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+1424)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(c)+1416)) = 0
	R = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if p == R {
		goto e
	}
	if uint32(l1) < uint32(p) {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	q = int32(uint32(l1) >> 5)
	r = S + q&134217472 + q&224
	D = *(*int64)(unsafe.Add(a, uint32(r)))
	E = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if D&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(E^-1) == 0 {
		goto e
	}
h:
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(l1)>>9)))) = uint8(U)
e:
	goto a
f:
	if d&255 == 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	H = Fn2487(m, b+80)
	a = m.M
	if H == 0 {
		goto a
	}
	goto b
c:
	return
}
func Fn267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, s, t, e, u, v, f, w, x, g, y, h, i, j, z, A int64
	var B, C, D, E, F, G, H, k int64
	var I, b, J, K, L, c, N, l, O, n, o, P, Q, R, p, S int32
	var q, r, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad float64
	d = 0
	I = m.G0
	b = I - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	J = Fn2593(m, b+96, 89896, 7)
	a = m.M
	if J == 0 {
		goto e
	}
	Fn266(m, b+144, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	c = L + l1
	aa = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+1384)) = aa
	e = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+1392)) = uint8(e)
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto b
	}
	N = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	if l == N {
		goto b
	}
	if uint32(l1) < uint32(l) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	n = int32(uint32(l1) >> 5)
	o = O + n&134217472 + n&224
	u = *(*int64)(unsafe.Add(a, uint32(o)))
	v = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if u&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(v^-1) == 0 {
		goto b
	}
f:
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(l1)>>9)))) = uint8(Q)
b:
	ab = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(c)+1416)) = ab
	f = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+1424)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto c
	}
	R = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if p == R {
		goto c
	}
	if uint32(l1) < uint32(p) {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	q = int32(uint32(l1) >> 5)
	r = S + q&134217472 + q&224
	w = *(*int64)(unsafe.Add(a, uint32(r)))
	x = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if w&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(x^-1) == 0 {
		goto c
	}
g:
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(l1)>>9)))) = uint8(U)
c:
	ac = *(*float64)(unsafe.Add(a, uint32(c)+1384))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ac
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1392)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	Fn2612(m, b+160, b+80, 95192, 1170440)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(c)+1400))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ad
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1408)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	i = 4681270810814447616
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	Fn1689(m, b+128, b+64, b+48, b+32, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 192
	return
e:
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	X = Fn2593(m, b, 89784, 8)
	a = m.M
	if X == 0 {
		goto d
	}
	Fn266(m, b+144, l1)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto d
	}
a:
	return
h:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto i
}
func Fn284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, i, j, t, u, k, v, w, x, l, y, z, A, B, C, D int64
	var E, F, G, H, I int64
	var J, b, K, n, L, N, o, p, q, O, P, e, f, g, Q int32
	var R, c, r, h, s, S float64
	d = 0
	J = m.G0
	b = J - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	n = K + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	R = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = R
	if i == d {
		goto c
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	k = 4681489063872561152
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	Fn1139(m, b+160, b+96, b+80, 775144822)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if v == 1 {
		o = b + 160
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	Fn1001(m, b+112, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = b + 112
d:
	c = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(q | 2)
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	Fn1531(m, b+176, b+48, 98264, b+32, 1449800, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto g
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto b
	}
	if f&2147483519 == 67 {
		goto b
	}
	S = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(S) != 0) != 0 {
		g = e
		goto h
	}
b:
	g = b
h:
	F = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
i:
	m.G0 = b + 208
	return
c:
	Fn2501(m, 42, 67560)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		p = 0
		goto j
	}
	r = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), r)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto k
	}
	s = h
l:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
j:
	q = p
	goto f
k:
	s = base.F64_add(h, r)
	goto l
g:
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto i
}
func Fn294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, r, b, c, d, s, e, f, t, h, i, j, u, v, w, x int32
	var k, y, z, A, B, l, n, o, p, C, D, E, F, G, H, I int64
	var J, K, L, q int64
	var N, O float64
	g = 0
	k = 0
	r = m.G0
	b = r - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if y == 7 {
		goto c
	}
	d = g
d:
	if d == 0 {
		e = g
		goto e
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = s
e:
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[20])))
	if int32(uint32(f)>>16) != e {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + t
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	O = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = O
f:
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn2612(m, b+144, b+80, 67424, 1075400)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = 4679395043977461760
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn2439(m, b+128, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto g
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
h:
	m.G0 = b + 176
	return
c:
	d = base.I32_trunc_sat_f64_u(N)
	goto d
a:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	Fn1525(m, b+128, b+96, 67624, 1075328)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto f
	}
b:
	return
g:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto h
}
func Fn314(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, l, c, n, d, K, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, o, p, ab, ac, ad, q, ae, r, s, af int32
	var ag, t, u, v, h, f, ah, ai, aj, ak, e, al, w, g, x, y int32
	var am, z, an, A, B, ao, ap, aq, i, ar int32
	var C, D, E, F, G, as, at, H, au, av, aw, ax, I, ay, az, aA int64
	var aB, aC int64
	var j, aD, k, aE, aF, aG float64
	J = m.G0
	b = J - 144
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2480)))
	C = base.I64_extend_i32_u(n)
	D = C & 255
	j = *(*float64)(unsafe.Add(a, uint32(c)+2472))
	if C&127 != 67 {
		p = n
		E = D
		k = j
		goto f
	}
	d = base.I32_trunc_sat_f64_u(j)
	K = *(*int32)(unsafe.Add(a, _consts[21]))
	if K != d {
		goto g
	}
	L = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = L
g:
	N = *(*int32)(unsafe.Add(a, _consts[23]))
	if N != d {
		goto h
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = O
h:
	P = *(*int32)(unsafe.Add(a, _consts[25]))
	if P != d {
		goto i
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = Q
i:
	R = *(*int32)(unsafe.Add(a, _consts[27]))
	if R != d {
		goto j
	}
	S = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = S
j:
	T = *(*int32)(unsafe.Add(a, _consts[29]))
	if T != d {
		goto k
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = U
k:
	V = *(*int32)(unsafe.Add(a, _consts[31]))
	if V != d {
		goto l
	}
	W = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = W
l:
	X = *(*int32)(unsafe.Add(a, _consts[33]))
	if X != d {
		goto m
	}
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = Y
m:
	Z = *(*int32)(unsafe.Add(a, _consts[35]))
	if Z != d {
		goto n
	}
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = aa
n:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2480)))
	aD = *(*float64)(unsafe.Add(a, uint32(c)+2472))
	p = o
	E = base.I64_extend_i32_u(o) & 255
	k = aD
f:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = k
	if p&255 != 1 {
		goto o
	}
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2480)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+2472)) = base.F64_add(k, float64(1))
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2496)))
	if t != 7 {
		i = t
		goto b
	}
	aF = *(*float64)(unsafe.Add(a, uint32(c)+2488))
	if base.I32_trunc_sat_f64_u(aF) != 0 {
		i = 7
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[7]))))
	h = u * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if uint32(ah) <= uint32(f) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = f + v
	ai = *(*int32)(unsafe.Add(a, _consts[10]))
	aj = 72
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(f)>>4)))) = uint8(aj)
	e = f
q:
	al = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	g = w + e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	x = e + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	base.MemoryFill(m, w+x, int32(0), int32(32))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l+e))) = y
	*(*float64)(unsafe.Add(a, uint32(c)+2488)) = base.F64_convert_i32_u(e)
	am = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+2496)) = uint8(am)
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	if z == y {
		goto c
	}
	if uint32(l1) < uint32(z) {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	A = int32(uint32(l1) >> 5)
	B = an + A&134217472 + A&224
	aw = *(*int64)(unsafe.Add(a, uint32(B)))
	ax = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if aw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ax^-1) == 0 {
		goto c
	}
r:
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(l1)>>9)))) = uint8(ap)
c:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2496)))
	i = aq
b:
	aG = *(*float64)(unsafe.Add(a, uint32(c)+2488))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = aG
	I = base.I64_extend_i32_u(i) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	ay = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	Fn312(m, l0, l1, b+32, b+16, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	m.G0 = b + 144
	return
o:
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	as = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn1004(m, b+96, b+64, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+96))
	H = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(c)+2480)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(c)+2472)) = aE
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto a
	}
	ad = 0
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if q == ad {
		goto e
	}
	if uint32(l1) < uint32(q) {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	r = int32(uint32(l1) >> 5)
	s = ae + r&134217472 + r&224
	au = *(*int64)(unsafe.Add(a, uint32(s)))
	av = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if au&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(av^-1) == 0 {
		goto e
	}
s:
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(l1)>>9)))) = uint8(ag)
e:
	goto a
d:
	return
p:
	ak = Fn2503(m, v, 72)
	a = m.M
	e = ak
	goto q
}
func Fn336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, i, j, u, v, k, w, x, y, l, z, A, B, C, D, E int64
	var F, G, H, I, J int64
	var K, b, L, n, N, O, o, p, q, r, P, Q, e, f, g, R int32
	var S, c, s, h, t, T float64
	d = 0
	K = m.G0
	b = K - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	n = L + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	S = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = S
	if i == d {
		goto c
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	k = 4681489063872561152
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	Fn1139(m, b+160, b+96, b+80, 775144822)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if w == 1 {
		o = b + 160
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	Fn1001(m, b+112, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = b + 112
d:
	c = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	r = 1
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(q | r)
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	Fn1531(m, b+176, b+48, 98264, b+32, 1449656, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto g
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto b
	}
	if f&2147483519 == 67 {
		goto b
	}
	T = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(T) != 0) != 0 {
		g = e
		goto h
	}
b:
	g = b
h:
	G = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 208
	return
c:
	Fn2501(m, 42, 67560)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		p = 0
		goto j
	}
	s = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), s)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto k
	}
	t = h
l:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
j:
	q = p
	goto f
k:
	t = base.F64_add(h, s)
	goto l
g:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto i
}
func Fn345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, c, l, n, o, p, q, r, s int32
	var t, u, v float64
	var d, w, x, y, e, f, g, z, A, h, B, C, D, E, F, G int64
	var i int64
	j = m.G0
	b = j - 192
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = t
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	Fn2612(m, b+160, b+80, 68536, 1078784)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	n = Fn2593(m, b+64, 68600, 7)
	a = m.M
	if n == 0 {
		goto b
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = u
	if e == 0 {
		goto c
	}
	f = 4679447270779781120
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn1531(m, b+128, b+48, 68536, b+32, 1078856, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = v
	if h == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn1531(m, b+96, b+16, 4392, b, 1078928, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 192
	return
a:
	return
d:
	Fn2501(m, 42, 67560)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2501(m, 42, 67560)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto f
}
func Fn375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, f, g, s, t, h, u, v, w, i, x, y, z, A, B, j int64
	var C, b, D, k, E, F, l, n, o, p, G, H, I int32
	var J, c, q, e, r float64
	d = 0
	C = m.G0
	b = C - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	k = D + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	J = *(*float64)(unsafe.Add(a, uint32(k)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = J
	if f == d {
		goto b
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	h = 4681489063872561152
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	Fn1139(m, b+144, b+64, b+48, 775144822)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if u == 1 {
		l = b + 144
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn1001(m, b+80, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = b + 80
c:
	c = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
e:
	p = 1
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_s(o | p)
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn1531(m, b+112, b+16, 98264, b, 1305008, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
g:
	m.G0 = b + 176
	return
b:
	Fn2501(m, 42, 67560)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		n = 0
		goto h
	}
	q = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), q)), c)
	if base.F64_lt(e, float64(0)) != 0 {
		goto i
	}
	r = e
j:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
h:
	o = n
	goto e
i:
	r = base.F64_add(e, q)
	goto j
f:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto g
}
func Fn394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, c, l, n, o, p, q, r, s int32
	var t, u, v float64
	var d, w, x, y, e, f, g, z, A, h, B, C, D, E, F, G int64
	var i int64
	j = m.G0
	b = j - 192
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = t
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	Fn2612(m, b+160, b+80, 68536, 1079000)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	n = Fn2593(m, b+64, 68600, 7)
	a = m.M
	if n == 0 {
		goto b
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = u
	if e == 0 {
		goto c
	}
	f = 4679448370291408896
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn1531(m, b+128, b+48, 68536, b+32, 1079072, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = v
	if h == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn1531(m, b+96, b+16, 68584, b, 1079144, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 192
	return
a:
	return
d:
	Fn2501(m, 42, 67560)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2501(m, 42, 67560)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto f
}
func Fn422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, x, y, l, d, n, o, z, A, B, C, D, p, h, E, q int64
	var e, r, F, G, H, s int64
	var I, b, J, f, i, g, K, L, c, t, j, N, O, P, u, Q int32
	var R, S, T int32
	var U, V, W, v, w, X, Y float64
	k = 0
	I = m.G0
	b = I - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	f = J + l1
	U = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = U
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(i)
	if i != 33 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	g = b + 176
	K = 0
	L = m.G0
	c = L - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b+96)))
	j = t + base.I32_trunc_sat_f64_u(V)
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if N == K {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if O != 0 {
		goto e
	}
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
a:
	o = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	u = base.I32_wrap_i64(o)
	if u == 33 {
		goto f
	}
	if u != 6 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665034322607079424
b:
	m.G0 = c + 48
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	Q = Fn2593(m, b+80, 7560, 8)
	a = m.M
	w = base.F64_convert_i32_s(Q)
h:
	if base.F64_eq(w, float64(0)) != 0 {
		goto i
	}
	X = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = X
	p = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	Fn1693(m, b+160, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto j
	}
k:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto l
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
m:
	m.G0 = b + 224
	return
c:
	if i == 6 {
		goto n
	}
	v = float64(0)
o:
	w = v
	goto h
e:
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = *(*int64)(unsafe.Add(a, uint32(t+P)))
	if d == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		Fn2482(m, c+32, d)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665051914793123840
	goto b
f:
	A = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	B = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	W = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(W))
	goto b
n:
	v = float64(1)
	goto o
i:
	Y = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = Y
	q = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	Fn1682(m, b+160, b+64, b+48, b+32)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto k
	}
j:
	return
l:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto m
}
func Fn438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, c, o, p, g, q, h, r, s, d, e, f int32
	var t, i, u, v, j, w float64
	var k, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P int64
	l = m.G0
	b = l - 224
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = t
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	x = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	Fn2612(m, b+192, b+96, 70968, 1090304)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn1693(m, b+176, b+80, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = i
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(g) & 255
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if C == 1 {
		h = b + 176
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn1001(m, b+128, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = b + 128
c:
	u = *(*float64)(unsafe.Add(a, uint32(h)))
	if g&255 == 1 {
		j = i
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn1001(m, b+112, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+112))
	j = v
d:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_sub(u, j)
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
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
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto b
	}
	if e&2147483519 == 67 {
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(w) != 0) != 0 {
		f = d
		goto f
	}
b:
	f = b
f:
	L = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
g:
	m.G0 = b + 224
	return
a:
	return
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto g
}
func Fn446(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, u, v, w, x, y, z, A, B, C, D, j, E, F, G int64
	var H, b, k, l, h, d, I, J, K, L, c, N, n, e, o, O int32
	var p, q, P, r, Q, R, S, f, T, g, s, U, V, t int32
	i = 0
	H = m.G0
	b = H - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	k = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[7]))))
	h = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	I = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if uint32(I) <= uint32(d) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = d + l
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	K = 72
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(d)>>4)))) = uint8(K)
	c = d
c:
	N = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	e = n + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	o = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	base.MemoryFill(m, n+o, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	O = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	q = c + p
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	P = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	r = 31
d:
	Q = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if Q == 0 {
		goto e
	}
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	Fn2612(m, b+144, b+96, 68512, 1311416)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn1682(m, b+128, b+80, b+64, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	t = r + -1
	if t != 0 {
		r = t
		goto d
	}
	m.G0 = b + 160
	return
b:
	L = Fn2503(m, l, 72)
	a = m.M
	c = L
	goto c
e:
	f = Fn2481(m, P, 72)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = p + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	s = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn2575(m, f, s, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(f)
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l0)))
	G = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn1136(m, b+128, b+16, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto f
	}
a:
	return
}
func Fn469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, k, l, n, e, f, o, p, q, r, s, t, g, h, u, v int64
	var w, x, y, z, i int64
	var A, b, B, C, c, D, E, F, G, j, H, I int32
	var J, K, L, N float64
	d = 0
	A = m.G0
	b = A - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	Fn2612(m, b+128, b+112, 91944, 1153016)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if n&4294967167 != 67 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	c = C + l1
	J = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = J
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	K = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = K
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	o = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	r = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	Fn467(m, b+128, D, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
e:
	m.G0 = b + 176
	return
a:
	return
b:
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn2612(m, b+128, b+96, 92096, 1153448)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = L
	g = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	j = G + l1
	N = *(*float64)(unsafe.Add(a, uint32(j)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = N
	h = int64(*(*uint8)(unsafe.Add(a, uint32(j)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	Fn1682(m, b+128, b+80, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto e
}
func Fn473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, i, j, s, t, u, v, k, w, x, y, e, l, z, A, B int64
	var C, D int64
	var E, b, F, G, H, n, o, h, f, I, J, K, L, d, N, p int32
	var g, q, O, P int32
	var Q, r float64
	c = 0
	E = m.G0
	b = E - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if i == c {
		goto c
	}
	if i != 7 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(Q) != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
d:
	m.G0 = b + 208
	return
a:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn1683(m, b+192, b+112, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[7]))))
	h = n * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	I = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if uint32(I) <= uint32(f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = f + o
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	K = 72
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(f)>>4)))) = uint8(K)
	d = f
f:
	N = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	g = p + d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	q = d + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	base.MemoryFill(m, p+q, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(H+d))) = 0
	r = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = r
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	Fn1085(m, b+160, b+80, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	Fn2446(m, l0, b+48, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto d
	}
b:
	return
e:
	L = Fn2503(m, o, 72)
	a = m.M
	d = L
	goto f
}
func Fn482(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, i, w, x, j, k, y, z, A, B, l, C, D, E int64
	var F, G, H, I, n int64
	var J, b, o, p, e, d, K, L, N, O, c, P, q, Q, r, R int32
	var S, T, s, U, t, V, u, v, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag int32
	var ah float64
	f = 0
	J = m.G0
	b = J - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	o = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[7]))))
	e = o * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if uint32(K) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = d + p
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	N = 37
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(d)>>4)))) = uint8(N)
	c = d
d:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(P+c))) = 0
	q = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = Q + c + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(q)
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(R+c)+4)) = 1
	g = 4679347764977467392
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	Fn1437(m, b+176, b+112)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+176))
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	s = c + T
	i = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = ah
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto b
	}
	U = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if t == U {
		goto b
	}
	if uint32(c) < uint32(t) {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	u = int32(uint32(c) >> 5)
	v = V + u&134217472 + u&224
	w = *(*int64)(unsafe.Add(a, uint32(v)))
	x = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if w&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(x^-1) == 0 {
		goto b
	}
e:
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(c)>>9)))) = uint8(X)
b:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	k = 4679351063512350720
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	Fn1437(m, b+192, b+96)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z != 0 {
		goto f
	}
	Fn2501(m, 42, 67560)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = Fn2503(m, p, 37)
	a = m.M
	c = O
	goto d
a:
	return
f:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn1531(m, b+176, b+80, 69064, b+64, 1089224, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = Fn2579(m, ac+78, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(ad)
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn1531(m, b+128, b+48, 70712, b+32, 1089512, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn1531(m, b+128, b+16, 70776, b, 1089584, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 208
	return
}
func Fn496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, c, k, l, n, o, p, q int32
	var r, s float64
	var d, t, u, v, e, f, g, w, x, y, z, A, B, C, D, h int64
	i = m.G0
	b = i - 176
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	Fn2612(m, b+144, b+80, 68536, 1128464)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	l = Fn2593(m, b+64, 68600, 7)
	a = m.M
	if l == 0 {
		goto b
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	s = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = s
	if e == 0 {
		goto c
	}
	f = 4679448370291408896
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn1531(m, b+112, b+48, 68536, b+32, 1128536, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn1531(m, b+112, b+16, 68584, b, 1128608, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
e:
	m.G0 = b + 176
	return
a:
	return
c:
	Fn2501(m, 42, 67560)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto e
}
func Fn541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, l, w, x, y, z, A, n, B, C, D, c, E, F, G, H int64
	var I, J, K, L, o int64
	var N, b, i, d, O, P, p, Q, q, r, j, e, R, S, T, U int32
	var f, V, W, g, s, t, u, h, X, Y, v, Z, aa, ab, ac, ad int32
	var ae, af, ag float64
	k = 0
	N = m.G0
	b = N - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))))
	if O != 1 {
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	if base.F64_eq(ae, float64(0)) != 0 {
		goto c
	}
b:
	af = *(*float64)(unsafe.Add(a, uint32(d)+1624))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = af
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1632)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	Fn2612(m, b+160, b+96, 99488, 1359080)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	p = b + 144
	Q = 2
	q = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[7]))))
	j = q * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	if uint32(R) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = e + r
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	T = 7
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(e)>>4)))) = uint8(T)
	f = e
e:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(f)
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	g = W + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(Q)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	s = f + 16
	t = 2147483647
	if uint32(s) < uint32(t) {
		goto f
	}
	u = t
g:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	ag = *(*float64)(unsafe.Add(a, uint32(b)+160))
	h = i + base.I32_trunc_sat_f64_u(ag)
	X = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 0
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(Y)
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	if v != 0 {
		goto h
	}
	Z = Fn2581(m, 109128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(Z)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	Fn1456(m, b+144, b+80, 1070864, b+64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn1689(m, b+144, b+48, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto j
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
k:
	m.G0 = b + 208
	return
a:
	return
d:
	U = Fn2503(m, r, 7)
	a = m.M
	f = U
	goto e
f:
	u = s
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(v)
	goto i
j:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto k
}
func Fn558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, w, b, k, l, x, y, z, A, B, n, o, g, d, C, D int32
	var E, F, c, G, p, e, q, H, h, i, j int32
	var I, f, r, J, K, L, N, O, s, P, Q, R, S, T, U, V int64
	var W, X, Y int64
	var Z, t, u, aa float64
	v = 0
	w = m.G0
	b = w - 176
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = k + l1
	I = int64(*(*uint8)(unsafe.Add(a, uint32(l)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	Z = *(*float64)(unsafe.Add(a, uint32(l)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = Z
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	y = Fn2579(m, x+43, v)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(y)
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	Fn1689(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(s+-1) {
		goto e
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+128))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) != 1 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto d
	}
	if i&2147483519 == 67 {
		goto d
	}
	aa = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aa) != 0) != 0 {
		j = h
		goto g
	}
d:
	j = b
g:
	V = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
h:
	m.G0 = b + 176
	return
b:
	return
a:
	n = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[7]))))
	g = n * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	C = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	if uint32(C) <= uint32(d) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = d + o
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = 72
	*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(d)>>4)))) = uint8(E)
	c = d
j:
	G = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	e = p + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	q = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	base.MemoryFill(m, p+q, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(k+c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(c)
	goto c
e:
	if s == 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	B = Fn2487(m, b+32)
	a = m.M
	if B != 0 {
		goto c
	}
	goto a
i:
	F = Fn2503(m, o, 72)
	a = m.M
	c = F
	goto j
f:
	X = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto h
}
func Fn571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, j, k, d, l, n, o, p, q, r, s, t, u, v, w, x int64
	var y, z, A, B, C, D, E int64
	var F, b, G, H, I, J, K, L, e, f, g int32
	var h, i, N float64
	c = 0
	F = m.G0
	b = F - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	Fn2612(m, b+176, b+112, 82168, 1103840)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	l = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	if 1 < uint64(d+-1) {
		goto e
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+176))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto b
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto d
	}
	if f&2147483519 == 67 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(N) != 0) != 0 {
		g = e
		goto g
	}
d:
	g = b
g:
	B = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
h:
	m.G0 = b + 192
	return
a:
	return
b:
	p = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn2612(m, b+144, b+80, 32280, 1103912)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	Fn2612(m, b+128, b+64, 70968, 1103984)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn1693(m, b+160, b+48, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
e:
	if d == 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	H = Fn2487(m, b+96)
	a = m.M
	if H != 0 {
		goto c
	}
	goto b
f:
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto h
}
func Fn585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, f, g, r, s, h, t, u, v, i, w, x, y, z, A, j int64
	var B, b, C, k, D, E, l, n, o, F, G, H int32
	var I, c, p, e, q float64
	d = 0
	B = m.G0
	b = B - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	k = C + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	I = *(*float64)(unsafe.Add(a, uint32(k)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = I
	if f == d {
		goto b
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	h = 4681489063872561152
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	Fn1139(m, b+144, b+64, b+48, 775144822)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if t == 1 {
		l = b + 144
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	Fn1001(m, b+80, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = b + 80
c:
	c = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
e:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_s(o | 2)
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn1531(m, b+112, b+16, 98264, b, 1305152, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto f
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
g:
	m.G0 = b + 176
	return
b:
	Fn2501(m, 42, 67560)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		n = 0
		goto h
	}
	p = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), p)), c)
	if base.F64_lt(e, float64(0)) != 0 {
		goto i
	}
	q = e
j:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
h:
	o = n
	goto e
i:
	q = base.F64_add(e, p)
	goto j
f:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto g
}
func Fn600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, i, j, k, h, f, u, v, w, e, g, l, x, y int32
	var z, A int32
	var n, o, d, p, q, r, B, c, C, D, E, F int64
	s = m.G0
	b = s - 320
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	i = 72
	j = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[7]))))
	h = j * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if uint32(u) <= uint32(f) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = f + k
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(v+int32(uint32(f)>>4)))) = uint8(i)
	e = f
c:
	g = t + e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	l = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	n = 4647802776376573952
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	Fn2574(m, e, l, b+144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	p = 4647802776376573952
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(e)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	Fn599(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	C = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn984(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	Fn2499(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = Fn2503(m, k, i)
	a = m.M
	e = w
	goto c
a:
	return
}
func Fn661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, k, w, l, n, g, c, x, y, z, A, d, B, C int32
	var e, o, p, q, r, f, D, s, E, F, G, H, I, J, h, i int32
	var j, K int32
	var L, N, O, t, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad int64
	var ae, af, ag float64
	u = m.G0
	b = u - 176
	m.G0 = b
	Fn631(m, b+160, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	k = b + 128
	w = 2
	l = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[7]))))
	g = l * 12
	c = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	if uint32(x) <= uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = c + n
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = 7
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(c)>>4)))) = uint8(z)
	d = c
d:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(d)
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	e = C + d
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(B)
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
	ae = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = r + base.I32_trunc_sat_f64_u(ae)
	af = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = af
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(O)
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(D)
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	if s != 0 {
		goto g
	}
	E = Fn2581(m, 99888)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(E)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	Fn1456(m, b+96, b+80, 1063736, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if H == 0 {
		goto i
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn1531(m, b+144, b+48, 87936, b+32, 1262672, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto j
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto b
	}
	if i&2147483519 == 67 {
		goto b
	}
	ag = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ag) != 0) != 0 {
		j = h
		goto k
	}
b:
	j = b
k:
	aa = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
l:
	m.G0 = b + 176
	return
a:
	return
c:
	A = Fn2503(m, n, 7)
	a = m.M
	d = A
	goto d
e:
	q = o
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(s)
	goto h
i:
	Fn2501(m, 42, 67560)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto l
}
func Fn669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, i, q, r, j, d, H, I, J, K, c, L, s, N, t int32
	var O, k, P, Q, u, R, v, w, l, e, S, T, U, V, f, W int32
	var X, g, x, y, z, h, Y, A, Z, aa, ab, ac, B, ad, C, D int32
	var ae, af, ag, ah, ai, aj, ak, al, n, o, p, am int32
	var an, ao, ap, E, aq, ar, as, F, at, au, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK float64
	G = m.G0
	b = G - 176
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[7]))))
	j = q * 12
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	H = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	if uint32(H) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = d + r
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	J = 37
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(d)>>4)))) = uint8(J)
	c = d
e:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(L+c))) = l1
	s = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	t = N + c + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(s)
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(O+c)+4)) = 1
	k = i + c
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn631(m, b+160, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	u = b + 128
	R = 2
	v = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[7]))))
	l = v * 12
	e = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if uint32(S) <= uint32(e) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8]))) = e + w
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = 7
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(e)>>4)))) = uint8(U)
	f = e
g:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(f)
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	g = X + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(R)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(W)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	x = f + 16
	y = 2147483647
	if uint32(x) < uint32(y) {
		goto h
	}
	z = y
i:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z
	aH = *(*float64)(unsafe.Add(a, uint32(b)+128))
	h = i + base.I32_trunc_sat_f64_u(aH)
	aI = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = aI
	ap = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ap)
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(Y)
	A = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	if A != 0 {
		goto j
	}
	Z = Fn2581(m, 100656)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(Z)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	Fn1456(m, b+96, b+80, 1065536, b+64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
k:
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+128))
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = aJ
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto b
	}
	ac = 0
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if B == ac {
		goto b
	}
	if uint32(c) < uint32(B) {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	C = int32(uint32(c) >> 5)
	D = ad + C&134217472 + C&224
	at = *(*int64)(unsafe.Add(a, uint32(D)))
	au = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(au^-1) == 0 {
		goto b
	}
l:
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(c)>>9)))) = uint8(af)
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ag == 0 {
		goto m
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn1531(m, b+144, b+48, 87936, b+32, 1271888, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[12]))
	aj = Fn2579(m, ai+486, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(aj)
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto n
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	n = b + 16
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o < 6 {
		goto c
	}
	if o&2147483519 == 67 {
		goto c
	}
	aK = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aK) != 0) != 0 {
		p = n
		goto o
	}
c:
	p = b
o:
	aD = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
p:
	m.G0 = b + 176
	return
d:
	K = Fn2503(m, r, 37)
	a = m.M
	c = K
	goto e
a:
	return
f:
	V = Fn2503(m, w, 7)
	a = m.M
	f = V
	goto g
h:
	z = x
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(A)
	goto k
m:
	Fn2501(m, 42, 67560)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto p
}
func Fn671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, d, j, k, l, n, o, p, q, r, s, t, u, v, w, x int64
	var y, z, A, B, C, D, E, F, G int64
	var H, b, I, J, h, K, L, N, O, e, f, g int32
	var i, P float64
	c = 0
	H = m.G0
	b = H - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	Fn319(m, b+208, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	h = J + l1
	i = *(*float64)(unsafe.Add(a, uint32(h)+2840))
	d = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2848)))
	if d != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	Fn653(m, b+192, l1, b+64, b+48, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	P = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(P) != 0) != 0 {
		g = e
		goto f
	}
c:
	g = b
f:
	D = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
g:
	m.G0 = b + 224
	return
a:
	return
b:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	Fn2612(m, b+160, b+144, 87936, 1280744)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	Fn654(m, b+192, l1, b+128, b+112, b+96, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
e:
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto g
}
func Fn680(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, d, n, e, o, p, q, r, s, c int32
	var f, t, u, g, h, v, w, x, y, i, j, z, A, B, C int64
	var D, E, F float64
	k = m.G0
	a = k - 160
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = base.F64_convert_i32_u(l1)
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	d = l + l1
	f = int64(*(*uint8)(unsafe.Add(b, uint32(d)+672)))
	D = *(*float64)(unsafe.Add(b, uint32(d)+664))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	Fn2612(m, a+112, a+64, 72416, 1136384)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = a + 112
	u = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if u != 1 {
		c = e
		goto b
	}
	E = *(*float64)(unsafe.Add(b, uint32(a)+112))
	if base.F64_ne(E, float64(0)) != 0 {
		c = e
		goto b
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4679405489337925632
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	Fn1510(m, a+144, a+48, -199021106)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = w
	Fn2612(m, a+128, a+32, 89272, 1136456)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(a)+136))
	if q != 0 {
		goto c
	}
	F = *(*float64)(unsafe.Add(b, uint32(a)+128))
	if base.I32_trunc_sat_f64_u(F) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4629700416936869888
	c = a + 144
b:
	B = *(*int64)(unsafe.Add(b, uint32(c)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(b, uint32(c)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = C
	m.G0 = a + 160
	return
a:
	return
c:
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	Fn2612(m, a+80, a+16, 68448, 1136528)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = j
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn280(m, a+80, l1, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	c = a + 144
	goto b
}
func Fn709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, u, v, w, x, p, y, z, A, q int64
	var B, b, j, k, c, e, g, C, h, i, D, E, f, d, r, F int32
	var G, s, H, I int32
	var t, l, n, J float64
	o = 0
	B = m.G0
	b = B - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	j = 1
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	g = k + e
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[46]))))
	if C != j {
		f = j
		d = e
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	if base.F64_ne(t, float64(2))&base.F64_ne(t, float64(9)) != 0 {
		f = j
		d = e
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(c)+8))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	n = *(*float64)(unsafe.Add(a, uint32(g)+2392))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(h) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = l
	if i != 1 {
		goto b
	}
	f = base.B2i32(h&255 != 1) | base.F64_ne(n, l)
	d = e
a:
	if f != 0 {
		s = d
		goto c
	}
	r = k + d
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[46]))) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[47]))) = 4619567317775286272
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	s = G
c:
	J = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = J
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn699(m, b+80, s, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
f:
	m.G0 = b + 96
	return
b:
	if i&127 != 67 {
		goto g
	}
	if h&127 == 67 {
		u = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
		x = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
		D = Fn2594(m, b+32, b+16)
		a = m.M
		E = *(*int32)(unsafe.Add(a, uint32(c)))
		f = base.B2i32(D == 0)
		d = E
		goto a
	}
g:
	if i != h&255 {
		f = 1
		d = e
		goto a
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(n) != base.I32_trunc_sat_f64_u(l))
	d = e
	goto a
d:
	return
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto f
}
func Fn720(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, p, j, q, r, s, c, t, u, l, v, w, x, y, n int64
	var f, z, A, B, g int64
	var C, b, D, E, F, G, H int32
	var k, I, d, J, K, h, L, i float64
	e = 0
	C = m.G0
	b = C - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn2612(m, b+128, b+64, 87784, 1158344)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 7
	k = float64(0)
	q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if q != 1 {
		g = j
		i = k
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_ne(I, float64(13)) != 0 {
		g = j
		i = k
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Fn2612(m, b+80, b+48, 87936, 1158416)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	d = *(*float64)(unsafe.Add(a, uint32(b)+80))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = d
	if base.I32_wrap_i64(c) != 7 {
		f = c
		h = d
		goto c
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		f = c
		h = d
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn2612(m, b+112, b+32, 87824, 1158488)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
	if base.I32_wrap_i64(l) != 7 {
		goto d
	}
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(J) == 0 {
		f = c
		h = d
		goto c
	}
d:
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	Fn2612(m, b+96, b+16, 87936, 1158560)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	K = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = n & 4294967295
	h = K
c:
	if base.I32_wrap_i64(f) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		g = j
		i = k
		goto b
	}
e:
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn2612(m, b+80, b, 94056, 1158632)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	L = *(*float64)(unsafe.Add(a, uint32(b)+80))
	g = B
	i = L
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 144
	return
a:
	return
}
func Fn721(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, p, j, q, r, s, c, t, u, l, v, w, x, y, n int64
	var f, z, A, B, g int64
	var C, b, D, E, F, G, H int32
	var k, I, d, J, K, h, L, i float64
	e = 0
	C = m.G0
	b = C - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn2612(m, b+128, b+64, 87784, 1158704)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 7
	k = float64(0)
	q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if q != 1 {
		g = j
		i = k
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_ne(I, float64(31)) != 0 {
		g = j
		i = k
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Fn2612(m, b+80, b+48, 87936, 1158776)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	d = *(*float64)(unsafe.Add(a, uint32(b)+80))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = d
	if base.I32_wrap_i64(c) != 7 {
		f = c
		h = d
		goto c
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		f = c
		h = d
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn2612(m, b+112, b+32, 87824, 1158848)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
	if base.I32_wrap_i64(l) != 7 {
		goto d
	}
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(J) == 0 {
		f = c
		h = d
		goto c
	}
d:
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	Fn2612(m, b+96, b+16, 87936, 1158920)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	K = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = n & 4294967295
	h = K
c:
	if base.I32_wrap_i64(f) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		g = j
		i = k
		goto b
	}
e:
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn2612(m, b+80, b, 94056, 1158992)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	L = *(*float64)(unsafe.Add(a, uint32(b)+80))
	g = B
	i = L
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 144
	return
a:
	return
}
func Fn742(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, s, t, i, u, v, j, d, k, l, w, x, y, z, A, n int64
	var o, B, C, D, E, F, G int64
	var H, b, I, f, e, J, K, c, p, g, L, N, O, q, P, Q int32
	var R int32
	var S, T, U, r, V float64
	h = 0
	H = m.G0
	b = H - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn2612(m, b+128, b+80, 82624, 1174256)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+128))
	i = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(l1))) = S
	f = base.I32_wrap_i64(i)
	if f != 33 {
		goto e
	}
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	e = b + 112
	J = 0
	K = m.G0
	c = K - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*float64)(unsafe.Add(a, uint32(b+64)))
	g = p + base.I32_trunc_sat_f64_u(T)
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == J {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if N != 0 {
		goto g
	}
f:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
a:
	l = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	w = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	q = base.I32_wrap_i64(l)
	if q == 33 {
		goto h
	}
	if q != 6 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665034322607079424
c:
	m.G0 = c + 48
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	P = Fn2593(m, b+48, 7576, 6)
	a = m.M
	r = base.F64_convert_i32_s(P)
j:
	if base.F64_eq(r, float64(0)) != 0 {
		goto d
	}
	n = 4679814507663458304
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	Fn1090(m, b+128, b+32, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_eq(V, float64(0)) != 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	Fn2612(m, b+144, b, 73896, 1174328)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
k:
	m.G0 = b + 160
	return
b:
	return
e:
	r = base.F64_convert_i32_u(base.B2i32(2 < uint32(f&-5)) & base.B2i32(f&-129 != 67))
	goto j
g:
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(p+O)))
	if d == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		Fn2482(m, c+32, d)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665051914793123840
	goto c
h:
	x = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	U = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(U))
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto k
}
func Fn748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, c, d, e int32
	var w, x, y, z, f, A, B, C, D, g, E, F, G, H, I, J int64
	var h, i, K, L, N, O, P, Q, R, S, T, U int64
	var j, k, l, n, V float64
	o = m.G0
	b = o - 176
	m.G0 = b
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	p = Fn2593(m, b+96, 89480, 5)
	a = m.M
	if p == 0 {
		goto f
	}
	y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn725(m, b+160, b, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(f+-1) {
		goto g
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+160))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto d
	}
a:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
h:
	K = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto e
	}
	if d&2147483519 == 67 {
		goto e
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(V) != 0) != 0 {
		e = c
		goto j
	}
e:
	e = b
j:
	R = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
b:
	m.G0 = b + 176
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto k
	}
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto b
c:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn729(m, b+144, b, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(g+-1) {
		goto l
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+144))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) != 1 {
		goto a
	}
m:
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	goto h
g:
	if f == 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	r = Fn2487(m, b+64)
	a = m.M
	if r == 0 {
		goto a
	}
	goto d
l:
	if g == 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	t = Fn2487(m, b+32)
	a = m.M
	if t == 0 {
		goto a
	}
	goto m
k:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto b
i:
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto b
}
func Fn779(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l int32
	var n, o, c, p, q, r, s, t, u, v, w, x, y, z, A, B int64
	var d int64
	var e, C, D, E, f float64
	g = m.G0
	b = g - 96
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn2612(m, b+80, b+64, 4488, 1286936)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+80))
	c = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l1))) = e
	if base.I32_wrap_i64(c) != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(e) == 0 {
		goto c
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	Fn2612(m, b+80, b+48, 87784, 1287008)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if r != 1 {
		goto f
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_eq(C, float64(3)) != 0 {
		goto d
	}
f:
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn2612(m, b+80, b+32, 87784, 1287080)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if u != 1 {
		goto g
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_eq(D, float64(5)) != 0 {
		goto d
	}
g:
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	Fn2612(m, b+80, b+16, 87784, 1287152)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if x != 1 {
		goto e
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_ne(E, float64(27)) != 0 {
		goto e
	}
d:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
h:
	m.G0 = b + 96
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
e:
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn2612(m, b+80, b, 4488, 1287224)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+80))
	d = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l1))) = f
	if base.I32_wrap_i64(d) != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(f) != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, i, j, k, h, f, u, v, w, e, g, l, x, y int32
	var z, A int32
	var n, o, d, p, q, r, B, c, C, D, E, F int64
	s = m.G0
	b = s - 320
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	i = 72
	j = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[7]))))
	h = j * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if uint32(u) <= uint32(f) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = f + k
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(v+int32(uint32(f)>>4)))) = uint8(i)
	e = f
c:
	g = t + e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	l = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	n = 4644354707911868416
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	Fn2574(m, e, l, b+144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	p = 4644354707911868416
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(e)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	Fn776(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	C = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn984(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	Fn2499(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = Fn2503(m, k, i)
	a = m.M
	e = w
	goto c
a:
	return
}
func Fn806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, c, d, e, r, s, t, u, f, g, h int32
	var i, v, w, x, j, k, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L, N, O, P, Q, l, n, R, S, T, U int64
	var V, W, X float64
	o = m.G0
	b = o - 240
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	Fn2612(m, b+224, b+144, 87784, 1291184)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if x != 1 {
		goto c
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ne(V, float64(6)) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto f
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	c = b + 128
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(W) != 0) != 0 {
		e = c
		goto g
	}
d:
	e = b + 112
g:
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
b:
	m.G0 = b + 240
	return
a:
	return
c:
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	Fn783(m, b+176, b, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l4))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	Fn2612(m, b+208, b+80, 97304, 1291256)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn1682(m, b+176, b+64, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto h
	}
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto e
	}
	if g&2147483519 == 67 {
		goto e
	}
	X = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(X) != 0) != 0 {
		h = f
		goto i
	}
e:
	h = b
i:
	T = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, c, d, e, r, s, t, u, f, g, h int32
	var i, v, w, x, j, k, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L, N, O, P, Q, l, n, R, S, T, U int64
	var V, W, X float64
	o = m.G0
	b = o - 240
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	Fn2612(m, b+224, b+144, 87784, 1291688)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if x != 1 {
		goto c
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ne(V, float64(6)) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto f
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	c = b + 128
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(W) != 0) != 0 {
		e = c
		goto g
	}
d:
	e = b + 112
g:
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
b:
	m.G0 = b + 240
	return
a:
	return
c:
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	Fn783(m, b+176, b, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l4))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	Fn2612(m, b+208, b+80, 92096, 1291760)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn1682(m, b+176, b+64, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto h
	}
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto e
	}
	if g&2147483519 == 67 {
		goto e
	}
	X = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(X) != 0) != 0 {
		h = f
		goto i
	}
e:
	h = b
i:
	T = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, l, n, e, f, g, c, h, o, p, q, r, s, t, i, j int64
	var u, v, k int64
	var w, b, x, y, z, A, B, C, D int32
	var E float64
	d = 0
	w = m.G0
	b = w - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	Fn2612(m, b+224, b+128, 92112, 1196216)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if e == 0 {
		goto c
	}
	if e != 7 {
		goto b
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(E) != 0 {
		goto b
	}
c:
	f = 4678158093396213760
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	h = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	Fn1369(m, b+208, b+112, b+96, b+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	Fn1531(m, b+144, b+64, 92112, b+48, 1196288, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn2612(m, b+144, b+32, 92112, 1196360)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn1707(m, b+144, b+16, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 240
		return
	}
a:
	return
d:
	Fn2501(m, 42, 67560)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn832(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, e, k, l, n, o, p, c, q, r, s, t int64
	var u, b, v, w, x, y, z int32
	var d, h, A, f, i, j, B float64
	g = 0
	u = m.G0
	b = u - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = d
	if 1 < uint64(e+-1) {
		goto f
	}
	h = float64(0)
	if base.F64_gt(d, h)|base.F64_lt(d, h) == 1 {
		goto d
	}
	f = d
	c = e
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	if 1 < uint64(c+-1) {
		goto g
	}
	i = *(*float64)(unsafe.Add(a, uint32(l0)))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto b
	}
c:
	m.G0 = b + 80
	return
d:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	Fn2612(m, l0, b+32, 87784, 1152008)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	A = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = base.F64_convert_i32_u(base.B2i32(p == 1) & base.F64_eq(A, float64(7)))
	c = 2
	goto a
f:
	if e == 0 {
		f = d
		c = 0
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	v = Fn2487(m, b+48)
	a = m.M
	if v == 0 {
		f = d
		c = e
		goto a
	}
	goto d
e:
	return
b:
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn2612(m, b+64, b, 87856, 1152080)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+64))
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.B2i32(z != 7) | base.B2i32(base.I32_trunc_sat_f64_u(B) != 0))
	goto c
g:
	if c == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	x = Fn2487(m, b+16)
	a = m.M
	if x == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn889(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn895(m *base.Module, l0 float64, l1 float64) float64 {
	var n, i, j, q, a, b, o, g, k, y, c, r, z, s, A, B float64
	var p, h, l, C, d, t, D, u, E, F, G, e, v, H, w, I float64
	var J, f float64
	var x int32
	n = math.Float64frombits(uint64(0x7ff0000000000000))
	i = base.F64_abs(l0)
	if base.F64_eq(i, n) != 0 {
		f = n
		goto a
	}
	j = base.F64_abs(l1)
	if base.F64_eq(j, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		f = n
		goto a
	}
	q = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_ne(l0, l0) != 0 {
		f = q
		goto a
	}
	if base.F64_ne(l1, l1) != 0 {
		f = q
		goto a
	}
	x = base.F64_gt(j, i)
	if x != 0 {
		goto b
	}
	a = i
c:
	if x != 0 {
		goto d
	}
	b = j
e:
	if base.F64_eq(b, float64(0)) != 0 {
		f = a
		goto a
	}
	if base.F64_eq(base.F64_sub(a, b), a) != 0 {
		f = a
		goto a
	}
	if base.F64_gt(a, float64(9.480751908109176e+153)) == 0 {
		goto f
	}
	o = float64(4.6841138145405905e-170)
	g = base.F64_mul(a, o)
	k = base.F64_mul(b, o)
	y = Fn878(m, g, g, base.F64_mul(k, k))
	c = base.F64_sqrt(y)
	r = base.F64_mul(c, c)
	z = Fn878(m, c, c, base.F64_neg(r))
	s = base.F64_mul(g, g)
	A = Fn878(m, base.F64_neg(k), k, base.F64_sub(r, s))
	B = Fn878(m, g, g, base.F64_neg(s))
	return base.F64_div(base.F64_sub(c, base.F64_div(base.F64_sub(base.F64_add(z, A), B), base.F64_add(c, c))), o)
a:
	return f
b:
	a = j
	goto c
d:
	b = i
	goto e
f:
	if base.F64_lt(b, float64(1.4916681462400413e-154)) != 0 {
		p = float64(4.6841138145405905e-170)
		h = base.F64_div(a, p)
		l = base.F64_div(b, p)
		C = Fn878(m, h, h, base.F64_mul(l, l))
		d = base.F64_sqrt(C)
		t = base.F64_mul(d, d)
		D = Fn878(m, d, d, base.F64_neg(t))
		u = base.F64_mul(h, h)
		E = Fn878(m, base.F64_neg(l), l, base.F64_sub(t, u))
		F = Fn878(m, h, h, base.F64_neg(u))
		return base.F64_mul(base.F64_sub(d, base.F64_div(base.F64_sub(base.F64_add(D, E), F), base.F64_add(d, d))), p)
	}
	G = Fn878(m, a, a, base.F64_mul(b, b))
	e = base.F64_sqrt(G)
	v = base.F64_mul(e, e)
	H = Fn878(m, e, e, base.F64_neg(v))
	w = base.F64_mul(a, a)
	I = Fn878(m, base.F64_neg(b), b, base.F64_sub(v, w))
	J = Fn878(m, a, a, base.F64_neg(w))
	f = base.F64_sub(e, base.F64_div(base.F64_sub(base.F64_add(H, I), J), base.F64_add(e, e)))
	goto a
}
func Fn909(m *base.Module, l0 int32) {
	b := m.M
	var n, a, o, p, q, r int32
	var d, c, e, f, g, h, s, t, u, v, i, j, w, x, y, z int64
	var k, l, A, B, C, D int64
	n = m.G0
	a = n - 304
	m.G0 = a
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	f = 4678164690465980416
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	Fn1374(m, l0, a+176, a+160, a+144)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	h = 4679001418814717952
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = h
	s = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	u = *(*int64)(unsafe.Add(b, _consts[48]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = u
	v = *(*int64)(unsafe.Add(b, _consts[49]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = v
	Fn1142(m, a+224, a+128, a+112, a+96, 1512546099)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = 4679002518326345728
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	w = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j
	y = *(*int64)(unsafe.Add(b, _consts[50]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = y
	z = *(*int64)(unsafe.Add(b, _consts[51]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = z
	Fn1142(m, a+224, a+80, a+64, a+48, -1892672149)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	k = 4679003617837973504
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	A = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	C = *(*int64)(unsafe.Add(b, _consts[52]))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, _consts[53]))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn1142(m, a+224, a+32, a+16, a, -1535856657)
	b = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = a + 304
		return
	}
a:
	return
}
func Fn917(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, j, p, k, q int32
	var i, r, e, s, f float64
	var l, t, u, c, v, d, g, w, x, y, z, A, B, C, h int64
	n = m.G0
	b = n - 96
	m.G0 = b
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if l != 1 {
		goto e
	}
	if base.F64_eq(i, float64(0)) != 0 {
		goto c
	}
d:
	o = *(*int32)(unsafe.Add(a, _consts[54]))
	j = base.I32_trunc_sat_f64_u(i)
	if uint32(o) <= uint32(j) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[57]))
	c = *(*int64)(unsafe.Add(a, uint32(p+j<<3)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto f
	}
	f = base.F64_reinterpret_i64(c)
	h = 1
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
g:
	m.G0 = b + 96
	return
c:
	t = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto g
e:
	if base.I32_wrap_i64(l) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto d
	}
	goto c
a:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	w = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn1689(m, b+80, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+88))
	s = *(*float64)(unsafe.Add(a, uint32(b)+80))
	f = s
	h = C
	goto b
f:
	if c&4398046511104 == 0 {
		goto i
	}
	k = b + 80
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	v = *(*int64)(unsafe.Add(a, uint32(b)+88))
	r = *(*float64)(unsafe.Add(a, uint32(b)+80))
	e = r
	d = v
j:
	if d == 0 {
		goto a
	}
	if d != 7 {
		f = e
		h = d
		goto b
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		f = e
		h = d
		goto b
	}
	goto a
i:
	e = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	d = int64(uint64(c)>>43) & 255
	goto j
h:
	return
}
func Fn919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, d, u, v int32
	var w, x, y, z, A, B, C, D, e, c, E, F, G, f, H, I int64
	var g int64
	var J, h, i float64
	j = m.G0
	b = j - 176
	m.G0 = b
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn1121(m, b+160, b+96, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+160))
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn1486(m, b+144, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[62]))
	p = Fn2579(m, o+20, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(p)
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn1233(m, b+128, b+48, b+32, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(f+-1) {
		goto d
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+128))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto b
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 176
	return
a:
	return
b:
	t = *(*int32)(unsafe.Add(a, _consts[63]))
	d = t + base.I32_trunc_sat_f64_u(J)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	v = u & 254
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(v)
	goto c
d:
	if f == 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	s = Fn2487(m, b)
	a = m.M
	if s != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn924(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, e, f, q, r, s, t, u, v, g, w, x int32
	var h, i, c, d, y, z, A float64
	var j, k, B, C, D, E, F, G, H, I, l, J, K, L, n, o int64
	_, _ = t, u
	p = m.G0
	b = p - 160
	m.G0 = b
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, _consts[58]))
	i = *(*float64)(unsafe.Add(a, _consts[59]))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k != 1 {
		goto e
	}
	if j != 1 {
		goto a
	}
	if base.F64_eq(h, i) != 0 {
		goto b
	}
a:
	F = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	Fn1680(m, b+144, b+64, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+144))
	s = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if s != 0 {
		d = c
		goto d
	}
	if base.I32_trunc_sat_f64_u(c) != 0 {
		d = c
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
f:
	m.G0 = b + 160
	return
d:
	t = 8
	*(*float64)(unsafe.Add(a, _consts[66])) = d
	u = 0
	*(*int64)(unsafe.Add(a, _consts[67])) = 6
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	g = v + l1
	y = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = y
	l = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	J = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	Fn1121(m, b+128, b+32, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 6
	z = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, _consts[69])) = z
	A = *(*float64)(unsafe.Add(a, _consts[70]))
	m.Host.Op(m, base.I32_trunc_sat_f64_u(A), int32(2))
	a = m.M
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn916(m, l0, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	goto f
b:
	d = float64(0)
	goto d
e:
	e = base.I32_wrap_i64(j)
	f = base.I32_wrap_i64(k)
	if f&-129 != 67 {
		goto g
	}
	if e&-129 == 67 {
		goto h
	}
g:
	if f != e {
		goto a
	}
	if base.I32_trunc_sat_f64_u(h) != base.I32_trunc_sat_f64_u(i) {
		goto a
	}
	goto b
h:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	q = Fn2594(m, b+96, b+80)
	a = m.M
	if q != 0 {
		goto b
	}
	goto a
c:
	return
}
func Fn933(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, u, b, v, w, i, e, x, y, c, j, h, z, A, B, k int32
	var C, D, E int32
	var F, G, H, I, l, J, K, L, N, O, P, n, d, o, p, Q int64
	var R, S, T, U, q, f, V, W, X, Y, Z, g, aa, ab, ac, ad int64
	var ae, af, r, s float64
	_, _ = t, v
	t = 0
	u = m.G0
	b = u - 304
	m.G0 = b
	F = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	v = 8
	G = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	H = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = H
	I = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	Fn1121(m, b+256, b+160, b+144)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 33 {
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	e = b + 208
	x = 0
	y = m.G0
	c = y - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, uint32(b+128)))
	h = j + base.I32_trunc_sat_f64_u(ae)
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z == x {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if A != 0 {
		goto f
	}
e:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
a:
	p = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	k = base.I32_wrap_i64(p)
	if k == 33 {
		goto g
	}
	if k != 6 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665034322607079424
c:
	m.G0 = c + 48
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	C = Fn2593(m, b+112, 64280, 8)
	a = m.M
	s = base.F64_convert_i32_s(C)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = s
	q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	Z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn1689(m, b+224, b+96, b+80, b+64, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	aa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn1682(m, l0, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		m.G0 = b + 304
		return
	}
b:
	return
d:
	if i == 6 {
		goto j
	}
	r = float64(0)
k:
	s = r
	goto i
f:
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+B)))
	if d == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		Fn2482(m, c+32, d)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665051914793123840
	goto c
g:
	R = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	af = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(af))
	goto c
j:
	r = float64(1)
	goto k
}
func Fn955(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, f, d, i, e, j, k, l, n, o, p, q, r, s, t, u int64
	var v, g int64
	var w, a, x, y, z, A, B, C, D, E int32
	var h float64
	c = 0
	w = m.G0
	a = w - 240
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	x = *(*int32)(unsafe.Add(b, _consts[73]))
	if x != 0 {
		h = float64(57624)
		goto c
	}
	y = Fn1329(m)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = base.F64_convert_i32_u(y)
c:
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = h
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	i = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = i
	Fn1422(m, a+224, a+128, a+112)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(a)+232))
	if B != 32 {
		goto d
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	j = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	n = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	Fn1421(m, a+160, a+32, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = a + 240
	return
a:
	return
d:
	o = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = p
	Fn2612(m, a+208, a+96, 64192, 1052136)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	Fn1682(m, a+160, a+80, a+64, a+48)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn957(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, c, s, d, t, u int32
	var e, v, w, x, y, z, A, f, g, B, C, h, i, j int64
	var D, E, F float64
	_ = q
	k = m.G0
	b = k - 160
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l != 0 {
		goto b
	}
	D = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(D) != 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn1683(m, l0, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	m.G0 = b + 160
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn914(m, b+96, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, _consts[67])) = 6
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	c = r + base.I32_trunc_sat_f64_u(E)
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[74])) = s
	if o == 195 {
		goto d
	}
	d = 5
e:
	*(*int32)(unsafe.Add(a, _consts[68])) = d
	*(*float64)(unsafe.Add(a, _consts[69])) = base.F64_convert_i32_u(c + 4)
	f = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	Fn915(m, b+128, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, _consts[77]))
	m.Host.Op(m, base.I32_trunc_sat_f64_u(F), int32(3))
	a = m.M
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	Fn916(m, b+112, b+32)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		goto c
	}
a:
	return
d:
	d = 4
	goto e
}
func Fn973(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, q, r, e, f, g, h, s, t, u, v, w int32
	var i, x, y, z int32
	var c, j, k, d, A, B, C, D, E, F int64
	_, _, _ = s, v, x
	l = m.G0
	b = l - 608
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[78]))
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = p + 1
	*(*int32)(unsafe.Add(a, _consts[80])) = o
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[81]))
	if r == q {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = 1
	*(*int32)(unsafe.Add(a, _consts[83])) = l1
	*(*int32)(unsafe.Add(a, _consts[81])) = e
	f = b + 48
	g = 17068976
	h = 512
	base.MemoryCopy(m, f, g, h)
	Fn2511(m, e)
	a = m.M
	base.MemoryCopy(m, g, f, h)
	*(*int32)(unsafe.Add(a, _consts[82])) = e
a:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = t + 1
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_convert_i32_u(l1)
	j = base.I64_reinterpret_f64(base.F64_convert_i32_s(l0))
	if 18444492273895866367 < uint64(j) {
		goto c
	}
	k = j
d:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	A = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	Fn1718(m, b+560, b+32, b+16, b, 2, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[78]))
	i = w + -1
	*(*int32)(unsafe.Add(a, _consts[78])) = i
	if i != 0 {
		goto e
	}
	x = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	C = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn1007(m, b+592)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = 0
	E = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, _consts[67])) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, _consts[66])) = F
	*(*int32)(unsafe.Add(a, _consts[78])) = z
e:
	m.G0 = b + 608
	return
c:
	k = 9221120237041090560
	goto d
b:
	return
}
func Fn987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, g, h, c, i, s, j, k, t, u, l, e, n, d, v int32
	var w, x, y, z int32
	var A, f float64
	var B, C, o, D, E, F, G, H, I, J, p, K, L, N, O, P int64
	var Q, R, S, T, U, V, q int64
	_ = y
	r = m.G0
	b = r - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = g + base.I32_trunc_sat_f64_u(A)
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(c)
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	i = Fn1376(m, b+160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if j == 0 {
		goto c
	}
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(i)
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	k = Fn1377(m, b+144, b+128, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k == -1 {
		goto c
	}
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g+j+k<<2)))
	l = -1
	e = u + l
	f = base.F64_convert_i32_s(e)
	if l < e {
		d = e
		goto e
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto f
	}
	n = 0
g:
	d = n
e:
	if 2147483646 < uint32(d) {
		goto d
	}
	if base.F64_ne(f, base.F64_convert_i32_u(d)) != 0 {
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	Fn2578(m, c, d, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 240
	return
a:
	return
c:
	if c == 0 {
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	Fn2586(m, b+224, c, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	y = Fn1000(m, b+16, b, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	n = -1
	goto g
d:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn1126(m, b+224, b+96, b+80, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1002(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, u, v, c, k, h, w, x, y, z, A int64
	var B, b, l, n, i, f, C, D, E, F, d, G, o, g, p, q int32
	var j, H, I, J, K, r, L, N int32
	var O, s, t float64
	e = 0
	B = m.G0
	b = B - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	l = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[7]))))
	i = l * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	C = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	if uint32(C) <= uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8]))) = f + n
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = 72
	*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(f)>>4)))) = uint8(E)
	d = f
g:
	G = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	g = o + d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	p = d + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	base.MemoryFill(m, o+p, int32(0), int32(32))
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = q + base.I32_trunc_sat_f64_u(O)
h:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	Fn1088(m, b+64, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(I) < 3 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(J) <= 2 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = *(*int64)(unsafe.Add(a, uint32(q+K)+16))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
b:
	h = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	if 1 < uint64(h+-1) {
		goto j
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+48))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto c
	}
e:
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn2586(m, b+80, d, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	goto h
f:
	F = Fn2503(m, n, 72)
	a = m.M
	d = F
	goto g
d:
	return
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	goto b
i:
	if c&4398046511104 != 0 {
		r = b + 80
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 96
	return
j:
	if h == 0 {
		goto e
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	L = Fn2487(m, b+16)
	a = m.M
	if L == 0 {
		goto e
	}
	goto c
	goto c
}
func Fn1010(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, r, I, s, J, K, L, b, ak, d, i, al, am, an, t, ao int32
	var l, u, e, ap, aq, ar, as, at, v, au, av, aw, ax, N, n, w int32
	var f, ay, az, aA, aB, aC, aD, aE, g, j, aF, aG, aH, x, aI, o int32
	var y, h, aJ, aK, aL, aM, aN, z, aO, aP, aQ, aR, k, O, A, P int32
	var aS, aT int32
	var c, Q float64
	var aU, aV, R, B, aW, aX, S, T, C, U, D, V, W, p, X, Y int64
	var Z, aY, aZ, a0, aa, E, a1, a2, ab, ac, F, ad, G, ae, af, q int64
	var ag, ah, ai, a3, aj int64
	_, _, _, _, _, _, _ = am, au, ax, aG, aO, aR, aS
	H = 20
	r = l1 * H
	I = r + H
	s = *(*int32)(unsafe.Add(a, _consts[86]))
	if I <= s {
		goto d
	}
	if s != 0 {
		goto i
	}
	c = float64(8192)
j:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	L = base.I32_trunc_sat_f64_s(c)
k:
	b = L
l:
	if b < I {
		b = b << 1
		goto l
	}
	if 67108865 <= b {
		goto m
	}
	if uint32(b) < 8193 {
		goto n
	}
	ak = m.G0
	d = ak - 32
	m.G0 = d
	i = b
f:
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	if al != 0 {
		goto o
	}
	Fn2505(m)
	a = m.M
	goto f
m:
	Fn2501(m, 45, 30816)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	return
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto q
	}
	J = 2147483647
r:
	if base.F64_ne(c, c) != 0 {
		goto s
	}
	K = J
t:
	L = K
	goto k
i:
	c = base.F64_convert_i32_s(s)
	goto j
q:
	J = -2147483648
	goto r
s:
	K = 0
	goto t
a:
	O = 2147483647
	if uint32(k) < uint32(O) {
		goto u
	}
	A = O
v:
	Q = *(*float64)(unsafe.Add(a, _consts[87]))
	if base.F64_eq(Q, float64(0)) != 0 {
		goto g
	}
	if r == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, P+A, P+base.I32_trunc_sat_f64_u(Q), r)
g:
	*(*int64)(unsafe.Add(a, _consts[88])) = 195
	aS = 0
	*(*float64)(unsafe.Add(a, _consts[87])) = base.F64_convert_i32_u(A)
	*(*int32)(unsafe.Add(a, _consts[86])) = b
	goto d
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[89]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[7]))))
	w = N * 12
	f = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	if uint32(ay) <= uint32(f) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8]))) = f + n
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	aB = 254
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(f)>>4)))) = uint8(aB)
	if n == az {
		k = f
		goto a
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aD+f, aC, n)
	k = f
	goto a
x:
	k = v
	goto a
y:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = av
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	aY = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aY) >> 20)
	aw = *(*int32)(unsafe.Add(a, _consts[92]))
	ax = Fn2475(m, aw, 16784746, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8]))) = e + l
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	ar = -2
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(e)>>4)))) = uint8(ar)
	if l == 0 {
		v = e
		goto b
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, at+e, as, l)
	v = e
	goto b
o:
	am = 0
	aU = *(*int64)(unsafe.Add(a, _consts[93]))
	aV = *(*int64)(unsafe.Add(a, _consts[94]))
	R = aU + aV
	B = int64(*(*uint32)(unsafe.Add(a, _consts[95])))
	aW = *(*int64)(unsafe.Add(a, _consts[96]))
	if aW < 51 {
		D = B
		goto A
	}
	aX = *(*int64)(unsafe.Add(a, _consts[97]))
	S = aX << 1
	T = 134217728
	if S < T {
		goto B
	}
	C = T
C:
	if B < C {
		goto D
	}
	U = B
E:
	D = U
A:
	V = 134217728
	W = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	if uint64(W) < uint64(V) {
		goto F
	}
	p = 0
G:
	X = 1048576
	if uint64(X) < uint64(p) {
		goto H
	}
	Y = X
I:
	if uint64(p) < uint64(D) {
		goto J
	}
	Z = D
K:
	if R < Z {
		goto L
	}
	*(*int64)(unsafe.Add(a, _consts[93])) = 0
	Fn2524(m, R)
	a = m.M
L:
	if uint32(i) < 8193 {
		goto M
	}
	an = Fn2525(m, i, 0)
	a = m.M
	v = an
	goto b
B:
	C = S
	goto C
D:
	U = C
	goto E
F:
	p = int64(uint64(V-W) >> 2)
	goto G
H:
	Y = p
	goto I
J:
	Z = Y
	goto K
M:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[89]))))
	ao = Fn2523(m, t)
	a = m.M
	if ao == 0 {
		goto y
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[7]))))
	u = t * 12
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	if uint32(ap) <= uint32(e) {
		i = l
		goto f
	}
	goto z
w:
	aE = m.G0
	g = aE - 32
	m.G0 = g
	j = n
h:
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	if aF != 0 {
		goto N
	}
	Fn2505(m)
	a = m.M
	goto h
O:
	k = z
	goto a
P:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aP
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	a3 = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a3) >> 20)
	aQ = *(*int32)(unsafe.Add(a, _consts[92]))
	aR = Fn2475(m, aQ, 16784746, g)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8]))) = h + o
	aK = *(*int32)(unsafe.Add(a, _consts[10]))
	aL = -2
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(h)>>4)))) = uint8(aL)
	if o == 0 {
		z = h
		goto c
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aN+h, aM, o)
	z = h
	goto c
N:
	aG = 0
	aZ = *(*int64)(unsafe.Add(a, _consts[93]))
	a0 = *(*int64)(unsafe.Add(a, _consts[94]))
	aa = aZ + a0
	E = int64(*(*uint32)(unsafe.Add(a, _consts[95])))
	a1 = *(*int64)(unsafe.Add(a, _consts[96]))
	if a1 < 51 {
		G = E
		goto R
	}
	a2 = *(*int64)(unsafe.Add(a, _consts[97]))
	ab = a2 << 1
	ac = 134217728
	if ab < ac {
		goto S
	}
	F = ac
T:
	if E < F {
		goto U
	}
	ad = E
V:
	G = ad
R:
	ae = 134217728
	af = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	if uint64(af) < uint64(ae) {
		goto W
	}
	q = 0
X:
	ag = 1048576
	if uint64(ag) < uint64(q) {
		goto Y
	}
	ah = ag
Z:
	if uint64(q) < uint64(G) {
		goto aa
	}
	ai = G
ab:
	if aa < ai {
		goto ac
	}
	*(*int64)(unsafe.Add(a, _consts[93])) = 0
	Fn2524(m, aa)
	a = m.M
ac:
	if uint32(j) < 8193 {
		goto ad
	}
	aH = Fn2525(m, j, 0)
	a = m.M
	z = aH
	goto c
S:
	F = ab
	goto T
U:
	ad = F
	goto V
W:
	q = int64(uint64(ae-af) >> 2)
	goto X
Y:
	ah = q
	goto Z
aa:
	ai = ah
	goto ab
ad:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[89]))))
	aI = Fn2523(m, x)
	a = m.M
	if aI == 0 {
		goto P
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[7]))))
	y = x * 12
	h = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	if uint32(aJ) <= uint32(h) {
		j = o
		goto h
	}
	goto Q
u:
	A = k
	goto v
p:
	return
}
func Fn1018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, ar, as, n, I, J, t, K, L, N, b, at, d, i, au, av int32
	var aw, u, ax, o, v, e, ay, az, aA, aB, aC, w, aD, aE, aF, aG int32
	var O, p, x, f, aH, aI, aJ, aK, aL, aM, aN, g, j, aO, aP, aQ int32
	var y, aR, q, z, h, aS, aT, aU, aV, aW, A, aX, aY, aZ, a0, k int32
	var P, B, Q, R, a1, a2, a3, S, T, U, l int32
	var a4, c, V, W, X float64
	var a5, a6, Y, C, a7, a8, Z, aa, D, ab, E, ac, ad, r, ae, af int64
	var ag, a9, ba, bb, ah, F, bc, bd, ai, aj, G, ak, H, al, am, s int64
	var an, ao, ap, be int64
	_, _, _, _, _, _, _, _, _ = as, av, aD, aG, aP, aX, a0, a1, a2
	aq = l0
	ar = l1
	as = 0
	n = *(*int32)(unsafe.Add(a, _consts[98]))
	I = n + 1
	J = I * 24
	t = *(*int32)(unsafe.Add(a, _consts[99]))
	if t < J {
		goto h
	}
	a4 = *(*float64)(unsafe.Add(a, _consts[100]))
	X = a4
i:
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = I
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	S = n*24 + base.I32_trunc_sat_f64_u(X)
	T = 2147483647
	if uint32(S) < uint32(T) {
		goto j
	}
	U = T
k:
	l = a3 + U
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aq)
	return n
h:
	if t != 0 {
		goto l
	}
	c = float64(8192)
m:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto d
	}
	N = base.I32_trunc_sat_f64_s(c)
n:
	b = N
o:
	if b < J {
		b = b << 1
		goto o
	}
	if uint32(b) < 8193 {
		goto p
	}
	at = m.G0
	d = at - 32
	m.G0 = d
	i = b
e:
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	if au != 0 {
		goto q
	}
	Fn2505(m)
	a = m.M
	goto e
d:
	if base.F64_lt(c, float64(0)) != 0 {
		goto r
	}
	K = 2147483647
s:
	if base.F64_ne(c, c) != 0 {
		goto t
	}
	L = K
u:
	N = L
	goto n
l:
	c = base.F64_convert_i32_s(t)
	goto m
r:
	K = -2147483648
	goto s
t:
	L = 0
	goto u
a:
	P = 2147483647
	if uint32(k) < uint32(P) {
		goto v
	}
	B = P
w:
	V = base.F64_convert_i32_u(B)
	W = *(*float64)(unsafe.Add(a, _consts[100]))
	if base.F64_eq(W, float64(0)) != 0 {
		goto f
	}
	Q = n * 24
	if Q == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, R+B, R+base.I32_trunc_sat_f64_u(W), Q)
f:
	*(*int64)(unsafe.Add(a, _consts[101])) = 195
	a1 = 0
	*(*float64)(unsafe.Add(a, _consts[100])) = V
	*(*int32)(unsafe.Add(a, _consts[99])) = b
	X = V
	goto i
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[89]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[7]))))
	x = O * 12
	f = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	if uint32(aH) <= uint32(f) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8]))) = f + p
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	aK = 254
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(f)>>4)))) = uint8(aK)
	if p == aI {
		k = f
		goto a
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aM+f, aL, p)
	k = f
	goto a
y:
	k = w
	goto a
z:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aE
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	a9 = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(a9) >> 20)
	aF = *(*int32)(unsafe.Add(a, _consts[92]))
	aG = Fn2475(m, aF, 16784746, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8]))) = e + o
	az = *(*int32)(unsafe.Add(a, _consts[10]))
	aA = -2
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(e)>>4)))) = uint8(aA)
	if o == 0 {
		w = e
		goto b
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aC+e, aB, o)
	w = e
	goto b
q:
	av = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[93]))
	a6 = *(*int64)(unsafe.Add(a, _consts[94]))
	Y = a5 + a6
	C = int64(*(*uint32)(unsafe.Add(a, _consts[95])))
	a7 = *(*int64)(unsafe.Add(a, _consts[96]))
	if a7 < 51 {
		E = C
		goto B
	}
	a8 = *(*int64)(unsafe.Add(a, _consts[97]))
	Z = a8 << 1
	aa = 134217728
	if Z < aa {
		goto C
	}
	D = aa
D:
	if C < D {
		goto E
	}
	ab = C
F:
	E = ab
B:
	ac = 134217728
	ad = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	if uint64(ad) < uint64(ac) {
		goto G
	}
	r = 0
H:
	ae = 1048576
	if uint64(ae) < uint64(r) {
		goto I
	}
	af = ae
J:
	if uint64(r) < uint64(E) {
		goto K
	}
	ag = E
L:
	if Y < ag {
		goto M
	}
	*(*int64)(unsafe.Add(a, _consts[93])) = 0
	Fn2524(m, Y)
	a = m.M
M:
	if uint32(i) < 8193 {
		goto N
	}
	aw = Fn2525(m, i, 0)
	a = m.M
	w = aw
	goto b
C:
	D = Z
	goto D
E:
	ab = D
	goto F
G:
	r = int64(uint64(ac-ad) >> 2)
	goto H
I:
	af = r
	goto J
K:
	ag = af
	goto L
N:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[89]))))
	ax = Fn2523(m, u)
	a = m.M
	if ax == 0 {
		goto z
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[7]))))
	v = u * 12
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	if uint32(ay) <= uint32(e) {
		i = o
		goto e
	}
	goto A
x:
	aN = m.G0
	g = aN - 32
	m.G0 = g
	j = p
g:
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	if aO != 0 {
		goto O
	}
	Fn2505(m)
	a = m.M
	goto g
P:
	k = A
	goto a
Q:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aY
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	be = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(be) >> 20)
	aZ = *(*int32)(unsafe.Add(a, _consts[92]))
	a0 = Fn2475(m, aZ, 16784746, g)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8]))) = h + q
	aT = *(*int32)(unsafe.Add(a, _consts[10]))
	aU = -2
	*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(h)>>4)))) = uint8(aU)
	if q == 0 {
		A = h
		goto c
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aW+h, aV, q)
	A = h
	goto c
O:
	aP = 0
	ba = *(*int64)(unsafe.Add(a, _consts[93]))
	bb = *(*int64)(unsafe.Add(a, _consts[94]))
	ah = ba + bb
	F = int64(*(*uint32)(unsafe.Add(a, _consts[95])))
	bc = *(*int64)(unsafe.Add(a, _consts[96]))
	if bc < 51 {
		H = F
		goto S
	}
	bd = *(*int64)(unsafe.Add(a, _consts[97]))
	ai = bd << 1
	aj = 134217728
	if ai < aj {
		goto T
	}
	G = aj
U:
	if F < G {
		goto V
	}
	ak = F
W:
	H = ak
S:
	al = 134217728
	am = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	if uint64(am) < uint64(al) {
		goto X
	}
	s = 0
Y:
	an = 1048576
	if uint64(an) < uint64(s) {
		goto Z
	}
	ao = an
aa:
	if uint64(s) < uint64(H) {
		goto ab
	}
	ap = H
ac:
	if ah < ap {
		goto ad
	}
	*(*int64)(unsafe.Add(a, _consts[93])) = 0
	Fn2524(m, ah)
	a = m.M
ad:
	if uint32(j) < 8193 {
		goto ae
	}
	aQ = Fn2525(m, j, 0)
	a = m.M
	A = aQ
	goto c
T:
	G = ai
	goto U
V:
	ak = G
	goto W
X:
	s = int64(uint64(al-am) >> 2)
	goto Y
Z:
	ao = s
	goto aa
ab:
	ap = ao
	goto ac
ae:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[89]))))
	aR = Fn2523(m, y)
	a = m.M
	if aR == 0 {
		goto Q
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[7]))))
	z = y * 12
	h = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	aS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	if uint32(aS) <= uint32(h) {
		j = q
		goto g
	}
	goto R
v:
	B = k
	goto w
j:
	U = S
	goto k
}
func Fn1020(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, ak, G, r, H, I, J, b, al, d, i, am, an, ao, s, ap int32
	var l, t, e, aq, ar, as, at, au, u, av, aw, ax, ay, K, n, v int32
	var f, az, aA, aB, aC, aD, aE, aF, g, j, aG, aH, aI, w, aJ, o int32
	var x, h, aK, aL, aM, aN, aO, y, aP, aQ, aR, aS, k, L, z, aT int32
	var aU, N, O, aV int32
	var c, P float64
	var aW, aX, Q, A, aY, aZ, R, S, B, T, C, U, V, p, W, X int64
	var Y, a0, a1, a2, Z, D, a3, a4, aa, ab, E, ac, F, ad, ae, q int64
	var af, ag, ah, a5, ai int64
	_, _, _, _, _, _, _, _ = aj, an, av, ay, aH, aP, aS, aV
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[102]))
	G = (ak + l1) << 3
	r = *(*int32)(unsafe.Add(a, _consts[103]))
	if G <= r {
		goto d
	}
	if r != 0 {
		goto i
	}
	c = float64(4096)
j:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	J = base.I32_trunc_sat_f64_s(c)
k:
	b = J
l:
	if b < G {
		b = b << 1
		goto l
	}
	if uint32(b) < 8193 {
		goto m
	}
	al = m.G0
	d = al - 32
	m.G0 = d
	i = b
f:
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	if am != 0 {
		goto n
	}
	Fn2505(m)
	a = m.M
	goto f
d:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	return
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto o
	}
	H = 2147483647
p:
	if base.F64_ne(c, c) != 0 {
		goto q
	}
	I = H
r:
	J = I
	goto k
i:
	c = base.F64_convert_i32_s(r)
	goto j
o:
	H = -2147483648
	goto p
q:
	I = 0
	goto r
a:
	L = 2147483647
	if uint32(k) < uint32(L) {
		goto s
	}
	z = L
t:
	P = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(P, float64(0)) != 0 {
		goto g
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[102]))
	N = aU << 3
	if N == aT {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, O+z, O+base.I32_trunc_sat_f64_u(P), N)
g:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	aV = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(z)
	*(*int32)(unsafe.Add(a, _consts[103])) = b
	goto d
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[89]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[7]))))
	v = K * 12
	f = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	if uint32(az) <= uint32(f) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8]))) = f + n
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
	aC = 254
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(f)>>4)))) = uint8(aC)
	if n == aA {
		k = f
		goto a
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aE+f, aD, n)
	k = f
	goto a
v:
	k = u
	goto a
w:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aw
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	a0 = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(a0) >> 20)
	ax = *(*int32)(unsafe.Add(a, _consts[92]))
	ay = Fn2475(m, ax, 16784746, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8]))) = e + l
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	as = -2
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(e)>>4)))) = uint8(as)
	if l == 0 {
		u = e
		goto b
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, au+e, at, l)
	u = e
	goto b
n:
	an = 0
	aW = *(*int64)(unsafe.Add(a, _consts[93]))
	aX = *(*int64)(unsafe.Add(a, _consts[94]))
	Q = aW + aX
	A = int64(*(*uint32)(unsafe.Add(a, _consts[95])))
	aY = *(*int64)(unsafe.Add(a, _consts[96]))
	if aY < 51 {
		C = A
		goto y
	}
	aZ = *(*int64)(unsafe.Add(a, _consts[97]))
	R = aZ << 1
	S = 134217728
	if R < S {
		goto z
	}
	B = S
A:
	if A < B {
		goto B
	}
	T = A
C:
	C = T
y:
	U = 134217728
	V = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	if uint64(V) < uint64(U) {
		goto D
	}
	p = 0
E:
	W = 1048576
	if uint64(W) < uint64(p) {
		goto F
	}
	X = W
G:
	if uint64(p) < uint64(C) {
		goto H
	}
	Y = C
I:
	if Q < Y {
		goto J
	}
	*(*int64)(unsafe.Add(a, _consts[93])) = 0
	Fn2524(m, Q)
	a = m.M
J:
	if uint32(i) < 8193 {
		goto K
	}
	ao = Fn2525(m, i, 0)
	a = m.M
	u = ao
	goto b
z:
	B = R
	goto A
B:
	T = B
	goto C
D:
	p = int64(uint64(U-V) >> 2)
	goto E
F:
	X = p
	goto G
H:
	Y = X
	goto I
K:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[89]))))
	ap = Fn2523(m, s)
	a = m.M
	if ap == 0 {
		goto w
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[7]))))
	t = s * 12
	e = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8])))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
	if uint32(aq) <= uint32(e) {
		i = l
		goto f
	}
	goto x
u:
	aF = m.G0
	g = aF - 32
	m.G0 = g
	j = n
h:
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	if aG != 0 {
		goto L
	}
	Fn2505(m)
	a = m.M
	goto h
M:
	k = y
	goto a
N:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aQ
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	a5 = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a5) >> 20)
	aR = *(*int32)(unsafe.Add(a, _consts[92]))
	aS = Fn2475(m, aR, 16784746, g)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8]))) = h + o
	aL = *(*int32)(unsafe.Add(a, _consts[10]))
	aM = -2
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(h)>>4)))) = uint8(aM)
	if o == 0 {
		y = h
		goto c
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aO+h, aN, o)
	y = h
	goto c
L:
	aH = 0
	a1 = *(*int64)(unsafe.Add(a, _consts[93]))
	a2 = *(*int64)(unsafe.Add(a, _consts[94]))
	Z = a1 + a2
	D = int64(*(*uint32)(unsafe.Add(a, _consts[95])))
	a3 = *(*int64)(unsafe.Add(a, _consts[96]))
	if a3 < 51 {
		F = D
		goto P
	}
	a4 = *(*int64)(unsafe.Add(a, _consts[97]))
	aa = a4 << 1
	ab = 134217728
	if aa < ab {
		goto Q
	}
	E = ab
R:
	if D < E {
		goto S
	}
	ac = D
T:
	F = ac
P:
	ad = 134217728
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	if uint64(ae) < uint64(ad) {
		goto U
	}
	q = 0
V:
	af = 1048576
	if uint64(af) < uint64(q) {
		goto W
	}
	ag = af
X:
	if uint64(q) < uint64(F) {
		goto Y
	}
	ah = F
Z:
	if Z < ah {
		goto aa
	}
	*(*int64)(unsafe.Add(a, _consts[93])) = 0
	Fn2524(m, Z)
	a = m.M
aa:
	if uint32(j) < 8193 {
		goto ab
	}
	aI = Fn2525(m, j, 0)
	a = m.M
	y = aI
	goto c
Q:
	E = aa
	goto R
S:
	ac = E
	goto T
U:
	q = int64(uint64(ad-ae) >> 2)
	goto V
W:
	ag = q
	goto X
Y:
	ah = ag
	goto Z
ab:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[89]))))
	aJ = Fn2523(m, w)
	a = m.M
	if aJ == 0 {
		goto N
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[7]))))
	x = w * 12
	h = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	if uint32(aK) <= uint32(h) {
		j = o
		goto h
	}
	goto O
s:
	z = k
	goto t
}
func Fn1026(m *base.Module, l0 int32) {
	a := m.M
	var aw float64
	var k, s, t, u, Q, v, R, b, S, w, ax, c, h, ay, az, aA int32
	var x, aB, l, y, d, aC, aD, aE, aF, aG, z, aH, aI, aJ, aK, T int32
	var n, A, e, aL, aM, aN, aO, aP, f, i, aQ, aR, aS, B, aT, o int32
	var C, g, aU, aV, aW, aX, aY, D, aZ, a0, a1, a2, j, U, E, V int32
	var W, p, F, X, a3, G, H, Y, Z, aa, I, a4, a5, a6, ab, ac int32
	var a7 int32
	var a8, a9, ad, J, ba, bb, ae, af, K, ag, L, ah, ai, q, aj, ak int64
	var al, bc, bd, be, am, N, bf, bg, an, ao, O, ap, P, aq, ar, r int64
	var as, at, au, bh, av int64
	_, _, _, _, _, _, _, _ = az, aH, aK, aR, aZ, a2, a4, a7
	aw = *(*float64)(unsafe.Add(a, _consts[106]))
	if base.F64_ne(aw, float64(0)) != 0 {
		goto d
	}
	k = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = k
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = s + 10932
	u = k
	Q = k
	v = k
g:
	R = int32(*(*int8)(unsafe.Add(a, uint32(t+u))))
	b = int32(int64(R&127<<(uint(v)%32)) | int64(Q))
	S = u + 1
	if R < 0 {
		u = S
		Q = b
		v = v + 7
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = S
	w = b * 5
	if uint32(w) < 8193 {
		goto h
	}
	ax = m.G0
	c = ax - 32
	m.G0 = c
	h = w
e:
	ay = *(*int32)(unsafe.Add(a, _consts[3]))
	if ay != 0 {
		goto i
	}
	Fn2505(m)
	a = m.M
	goto e
d:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	return
a:
	U = 2147483647
	if uint32(j) < uint32(U) {
		goto j
	}
	E = U
k:
	if b < 1 {
		goto l
	}
	V = s + E
	W = 0
	p = W
	F = W
m:
	*(*int32)(unsafe.Add(a, uint32(V+p<<2))) = F
	X = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[107]))
	G = a3
	H = X
	Y = X
n:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(t+G))))
	aa = int32(int64(Z&127<<(uint(H)%32)) | int64(Y))
	I = G + 1
	if Z < 0 {
		G = I
		H = H + 7
		Y = aa
		goto n
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = I
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t+I))))
	*(*uint8)(unsafe.Add(a, uint32(V+b<<2+p))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, _consts[107]))
	ab = 1
	*(*int32)(unsafe.Add(a, _consts[107])) = a6 + ab
	ac = p + ab
	if ac != b {
		p = ac
		F = aa + F
		goto m
	}
l:
	*(*int64)(unsafe.Add(a, _consts[108])) = 195
	a7 = 0
	*(*float64)(unsafe.Add(a, _consts[106])) = base.F64_convert_i32_u(E)
	*(*int32)(unsafe.Add(a, _consts[109])) = b
	goto d
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[89]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[7]))))
	A = T * 12
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	aL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	if uint32(aL) <= uint32(e) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8]))) = e + n
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[10]))
	aO = 254
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(e)>>4)))) = uint8(aO)
	if n == aM {
		j = e
		goto a
	}
	base.MemoryFill(m, s+e, int32(0), n)
	j = e
	goto a
p:
	j = z
	goto a
q:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aI
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	bc = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bc) >> 20)
	aJ = *(*int32)(unsafe.Add(a, _consts[92]))
	aK = Fn2475(m, aJ, 16784746, c)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8]))) = d + l
	aD = *(*int32)(unsafe.Add(a, _consts[10]))
	aE = -2
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(d)>>4)))) = uint8(aE)
	if l == 0 {
		z = d
		goto b
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aG+d, aF, l)
	z = d
	goto b
i:
	az = 0
	a8 = *(*int64)(unsafe.Add(a, _consts[93]))
	a9 = *(*int64)(unsafe.Add(a, _consts[94]))
	ad = a8 + a9
	J = int64(*(*uint32)(unsafe.Add(a, _consts[95])))
	ba = *(*int64)(unsafe.Add(a, _consts[96]))
	if ba < 51 {
		L = J
		goto s
	}
	bb = *(*int64)(unsafe.Add(a, _consts[97]))
	ae = bb << 1
	af = 134217728
	if ae < af {
		goto t
	}
	K = af
u:
	if J < K {
		goto v
	}
	ag = J
w:
	L = ag
s:
	ah = 134217728
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	if uint64(ai) < uint64(ah) {
		goto x
	}
	q = 0
y:
	aj = 1048576
	if uint64(aj) < uint64(q) {
		goto z
	}
	ak = aj
A:
	if uint64(q) < uint64(L) {
		goto B
	}
	al = L
C:
	if ad < al {
		goto D
	}
	*(*int64)(unsafe.Add(a, _consts[93])) = 0
	Fn2524(m, ad)
	a = m.M
D:
	if uint32(h) < 8193 {
		goto E
	}
	aA = Fn2525(m, h, 0)
	a = m.M
	z = aA
	goto b
t:
	K = ae
	goto u
v:
	ag = K
	goto w
x:
	q = int64(uint64(ah-ai) >> 2)
	goto y
z:
	ak = q
	goto A
B:
	al = ak
	goto C
E:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[89]))))
	aB = Fn2523(m, x)
	a = m.M
	if aB == 0 {
		goto q
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[7]))))
	y = x * 12
	d = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	if uint32(aC) <= uint32(d) {
		h = l
		goto e
	}
	goto r
o:
	aP = m.G0
	f = aP - 32
	m.G0 = f
	i = n
f:
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	if aQ != 0 {
		goto F
	}
	Fn2505(m)
	a = m.M
	goto f
G:
	j = D
	goto a
H:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = a0
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	bh = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bh) >> 20)
	a1 = *(*int32)(unsafe.Add(a, _consts[92]))
	a2 = Fn2475(m, a1, 16784746, f)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = f + 32
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8]))) = g + o
	aV = *(*int32)(unsafe.Add(a, _consts[10]))
	aW = -2
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(g)>>4)))) = uint8(aW)
	if o == 0 {
		D = g
		goto c
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aY+g, aX, o)
	D = g
	goto c
F:
	aR = 0
	bd = *(*int64)(unsafe.Add(a, _consts[93]))
	be = *(*int64)(unsafe.Add(a, _consts[94]))
	am = bd + be
	N = int64(*(*uint32)(unsafe.Add(a, _consts[95])))
	bf = *(*int64)(unsafe.Add(a, _consts[96]))
	if bf < 51 {
		P = N
		goto J
	}
	bg = *(*int64)(unsafe.Add(a, _consts[97]))
	an = bg << 1
	ao = 134217728
	if an < ao {
		goto K
	}
	O = ao
L:
	if N < O {
		goto M
	}
	ap = N
N:
	P = ap
J:
	aq = 134217728
	ar = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	if uint64(ar) < uint64(aq) {
		goto O
	}
	r = 0
P:
	as = 1048576
	if uint64(as) < uint64(r) {
		goto Q
	}
	at = as
R:
	if uint64(r) < uint64(P) {
		goto S
	}
	au = P
T:
	if am < au {
		goto U
	}
	*(*int64)(unsafe.Add(a, _consts[93])) = 0
	Fn2524(m, am)
	a = m.M
U:
	if uint32(i) < 8193 {
		goto V
	}
	aS = Fn2525(m, i, 0)
	a = m.M
	D = aS
	goto c
K:
	O = an
	goto L
M:
	ap = O
	goto N
O:
	r = int64(uint64(aq-ar) >> 2)
	goto P
Q:
	at = r
	goto R
S:
	au = at
	goto T
V:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[89]))))
	aT = Fn2523(m, B)
	a = m.M
	if aT == 0 {
		goto H
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[7]))))
	C = B * 12
	g = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	aU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	if uint32(aU) <= uint32(g) {
		i = o
		goto f
	}
	goto I
j:
	E = j
	goto k
}
func Fn1030(m *base.Module, l0 int32) int32 {
	a := m.M
	var ab, c, w, x, y, z, ac, ad, ae, A, d, af, ag, ah, B, ai int32
	var C, n, b, h, D, E, aj, o, ak, F, al, G, H, I, J, K int32
	var L, N, O, am, P, p, q, Q, r, s, an, i, t, ao, ap, R int32
	var S, j, T, u, aq, v, ar, as, e, U, V int32
	var k, W, X, at int64
	var f, au, Y, Z, av, aa, l, g float64
	_, _, _ = ak, al, an
	ab = m.G0
	c = ab - 64
	m.G0 = c
	if l0 != 0 {
		goto d
	}
	w = 17000392
e:
	k = *(*int64)(unsafe.Add(a, uint32(w)))
	if l0 != 0 {
		goto f
	}
	x = 17000384
g:
	f = *(*float64)(unsafe.Add(a, uint32(x)))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = f
	W = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	X = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = W
	at = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = at
	y = Fn2607(m, c+16, c)
	a = m.M
	if y != 2 {
		A = y
		goto h
	}
	if base.I32_wrap_i64(k) == 2 {
		g = f
		goto a
	}
	if k&4294967167 != 67 {
		g = f
		goto a
	}
	z = base.I32_trunc_sat_f64_u(f)
	if z == 0 {
		goto i
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+z)))
	A = base.B2i32(ae == ac)
h:
	if A == 0 {
		g = f
		goto a
	}
i:
	if l0 != 0 {
		goto j
	}
	d = 3
k:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	B = Fn2481(m, ah, af)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto l
	}
	C = 2147483647
	if uint32(B) < uint32(C) {
		goto m
	}
	n = C
n:
	b = 0
	h = ag + n
o:
	if 127 < uint32(b) {
		goto p
	}
	if l0 != 0 {
		goto q
	}
	if uint32(b+-65) < 26 {
		goto r
	}
	D = b
s:
	V = D
t:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(V)
u:
	b = b + 1
	h = h + 2
	goto o
d:
	w = 17000376
	goto e
f:
	x = 17000368
	goto g
a:
	m.G0 = c + 64
	return base.I32_trunc_sat_f64_u(g)
j:
	d = 2
	goto k
l:
	return 0
m:
	n = B
	goto n
p:
	aj = m.G0
	o = aj - 16
	m.G0 = o
	Fn1027(m, o, d)
	a = m.M
	ak = base.B2i32(d == 2)
	if d == 2 {
		goto v
	}
	F = 17000080
w:
	al = base.B2i32(d == 1)
	if d == 1 {
		goto x
	}
	G = F
y:
	if d != 0 {
		goto z
	}
	H = 17000032
A:
	au = *(*float64)(unsafe.Add(a, uint32(H)))
	I = base.I32_trunc_sat_f64_u(au)
	if d == 2 {
		goto B
	}
	J = 17000928
C:
	if d == 1 {
		goto D
	}
	K = J
E:
	if d != 0 {
		goto F
	}
	L = 17000916
G:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = N + -1
	if O < 1 {
		goto H
	}
	am = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	p = am
	q = O
I:
	Q = 1
	r = int32(uint32(q+p+Q) >> (uint(Q) % 32))
	s = *(*int32)(unsafe.Add(a, uint32(P+I+r<<4)))
	an = base.B2i32(b < s)
	if b < s {
		goto J
	}
	i = r
K:
	if b < s {
		goto L
	}
	t = q
M:
	if i < t {
		p = i
		q = t
		goto I
	}
	R = i << 4
	S = P
N:
	j = S + I + R
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if b < T {
		e = b
		goto b
	}
	u = b - T
	Y = base.F64_convert_i32_s(u)
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = base.F64_convert_i32_s(v)
	if u < 1 {
		goto c
	}
	if v < 1 {
		goto c
	}
	ar = base.I32_rem_u_s(u, v)
	aa = base.F64_convert_i32_u(ar)
O:
	if base.F64_ne(aa, float64(0)) != 0 {
		e = b
		goto b
	}
	if base.F64_ge(base.F64_div(Y, Z), base.F64_convert_i32_s(aq)) != 0 {
		e = b
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e = as + b
b:
	m.G0 = o + 16
	if 1114111 < e {
		goto P
	}
	U = e
Q:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(U)
	if b != 1535 {
		goto u
	}
	l = base.F64_convert_i32_u(n)
	if l0 == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, _consts[111])) = 195
	*(*float64)(unsafe.Add(a, _consts[112])) = l
	g = l
	goto a
q:
	if uint32(b+-97) < 26 {
		goto S
	}
	E = b
T:
	V = E
	goto t
r:
	D = b + 32
	goto s
S:
	E = b + -32
	goto T
v:
	F = 17000064
	goto w
x:
	G = 17000048
	goto y
z:
	H = G
	goto A
H:
	if N == 0 {
		e = b
		goto b
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	R = ao
	S = ap
	goto N
B:
	J = 17000924
	goto C
D:
	K = 17000920
	goto E
F:
	L = K
	goto G
J:
	i = p
	goto K
L:
	t = r + -1
	goto M
c:
	av = Fn2648(m, Y, Z)
	a = m.M
	aa = av
	goto O
P:
	U = 0
	goto Q
R:
	*(*int64)(unsafe.Add(a, _consts[113])) = 195
	*(*float64)(unsafe.Add(a, _consts[114])) = l
	g = l
	goto a
}
func Fn1032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, T, i, U, V, l, n, c, j, d, W, o, p, X, q int32
	var r, Y, Z, aa, ab, ac, s, t, ad, u, v, ae, af, ag, w, x int32
	var y, e, k, f, ah, z, A, ai, B, C, aj, ak, al, am, an, D int32
	var E, ao, F, G, ap, aq, ar, H, I, as, J, at int32
	var au, av, aw float64
	var ax, ay, az, aA, aB, aC, K, aD, aE, aF, aG, aH, aI, L, g, N int64
	var O, h, P, Q, R int64
	S = m.G0
	b = S - 96
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = T + base.I32_trunc_sat_f64_u(au)
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+34)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	switch V {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	h = *(*int64)(unsafe.Add(a, uint32(i)))
	if 18444492273895866367 < uint64(h) {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn1218(m, b+64, l3, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto f
	}
g:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 96
	return
j:
	g = *(*int64)(unsafe.Add(a, uint32(i)))
	if 18444492273895866367 < uint64(g) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
h:
	N = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	Fn1218(m, b+64, l2, b+48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto f
	}
	goto g
i:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	l = b + 80
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(b+32)))
	c = base.I32_trunc_sat_f64_u(av)
	j = n + c
	d = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if d != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l2
c:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l2
	if c == 0 {
		goto a
	}
	ac = 0
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if s == ac {
		goto a
	}
	t = int32(uint32(c) >> 4)
	if uint32(c) < uint32(s) {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	u = int32(uint32(c) >> 5)
	v = ad + u&134217472 + u&224
	aB = *(*int64)(unsafe.Add(a, uint32(v)))
	aC = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if aB&(int64(1)<<(uint(base.I64_extend_i32_u(t))%64))&(aC^-1) == 0 {
		goto o
	}
n:
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(c)>>9)))) = uint8(af)
o:
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(ag+t))))
	if w == 32 {
		goto a
	}
	if w == 246 {
		goto a
	}
	Fn2526(m, c, 32)
	a = m.M
a:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l))) = K
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	x = b + 80
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, uint32(b+16)))
	e = base.I32_trunc_sat_f64_u(aw)
	k = y + e
	f = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if f != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = l3
d:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = l3
	if e == 0 {
		goto b
	}
	an = 0
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if D == an {
		goto b
	}
	E = int32(uint32(e) >> 4)
	if uint32(e) < uint32(D) {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	F = int32(uint32(e) >> 5)
	G = ao + F&134217472 + F&224
	aH = *(*int64)(unsafe.Add(a, uint32(G)))
	aI = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if aH&(int64(1)<<(uint(base.I64_extend_i32_u(E))%64))&(aI^-1) == 0 {
		goto r
	}
q:
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(e)>>9)))) = uint8(aq)
r:
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ar+E))))
	if H == 32 {
		goto b
	}
	if H == 246 {
		goto b
	}
	Fn2526(m, e, 32)
	a = m.M
b:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(x))) = L
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(n+d)+24)) = l2
	W = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	if o == W {
		goto c
	}
	p = int32(uint32(d) >> 4)
	if uint32(d) < uint32(o) {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	q = int32(uint32(d) >> 5)
	r = X + q&134217472 + q&224
	az = *(*int64)(unsafe.Add(a, uint32(r)))
	aA = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if az&(int64(1)<<(uint(base.I64_extend_i32_u(p))%64))&(aA^-1) == 0 {
		goto t
	}
s:
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(d)>>9)))) = uint8(Z)
t:
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+p))))
	switch ab + -246 {
	case 0, 2:
		goto c
	default:
	}
	Fn2526(m, d, 248)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(y+f)+24)) = l3
	ah = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	if z == ah {
		goto d
	}
	A = int32(uint32(f) >> 4)
	if uint32(f) < uint32(z) {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	B = int32(uint32(f) >> 5)
	C = ai + B&134217472 + B&224
	aF = *(*int64)(unsafe.Add(a, uint32(C)))
	aG = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if aF&(int64(1)<<(uint(base.I64_extend_i32_u(A))%64))&(aG^-1) == 0 {
		goto v
	}
u:
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(f)>>9)))) = uint8(ak)
v:
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+A))))
	switch am + -246 {
	case 0, 2:
		goto d
	default:
	}
	Fn2526(m, f, 248)
	a = m.M
	goto d
l:
	if g&4398046511104 != 0 {
		I = b + 64
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto h
f:
	return
k:
	if h&4398046511104 != 0 {
		J = b + 64
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
}
func Fn1038(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, c, j, b, d, C, k, l, D, E, F, n, o, G, p, q int32
	var H, I, J, r, K, L, f, N, O, P, g, Q, R, s, S, T int32
	var U, h, t, u, V int32
	var W, e float64
	var v, w, x, y, X, i, z, Y, Z, aa, ab, A int64
	B = m.G0
	c = B - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(W)
	d = j + b
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if C != 0 {
		goto c
	}
	k = d + 8
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = v + -1
	if 3 < uint64(w) {
		goto b
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto g
	}
	x = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(x) {
		goto h
	}
	y = x
i:
	i = y
d:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = z
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = z
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	if b == 0 {
		goto a
	}
	F = 0
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if n == F {
		goto a
	}
	o = int32(uint32(b) >> 4)
	if uint32(b) < uint32(n) {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	p = int32(uint32(b) >> 5)
	q = G + p&134217472 + p&224
	Y = *(*int64)(unsafe.Add(a, uint32(q)))
	Z = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if Y&(int64(1)<<(uint(base.I64_extend_i32_u(o))%64))&(Z^-1) == 0 {
		goto k
	}
j:
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(H+int32(uint32(b)>>9)))) = uint8(I)
k:
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(J+o))))
	if r == 32 {
		goto a
	}
	if r == 246 {
		goto a
	}
	K = 32
	L = *(*int32)(unsafe.Add(a, _consts[115]))
	f = int32(uint32(b) >> 13)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+f))))
	switch N + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
a:
	if l == 0 {
		goto c
	}
	h = l
n:
	t = j + h
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 0
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ab
	Fn1218(m, c+16, h, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	if u != 0 {
		h = u
		goto n
	}
c:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = c + 32
	return
b:
	i = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto d
g:
	if base.F64_ge(e, float64(0)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
o:
	X = Fn2603(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	i = X
	goto d
h:
	y = 9221120237041090560
	goto i
e:
	return
f:
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(b)>>4)))) = uint8(K)
	goto a
m:
	if b&8191 != 0 {
		goto a
	}
	goto f
l:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[116]))
	g = P + f*12
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if Q&8 == O {
		s = f
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	s = R
p:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	T = base.I32_rem_u_s(b-s<<13, S)
	if T == 0 {
		goto f
	}
	goto a
	goto a
}
func Fn1039(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, j, c, d, B, k, C, D, E, l, n, F, o, p, G int32
	var H, I, q, J, K, f, L, N, O, g, P, Q, r, R, S, T int32
	var U, V, h, s, t, W int32
	var X, e, Y float64
	var u, v, w, x, Z, i, y, aa, ab, ac, ad, ae, af, z int64
	A = m.G0
	b = A - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(X)
	d = j + c
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if B != 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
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
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto h
	}
	x = w
i:
	i = x
e:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = y
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	if c == 0 {
		goto a
	}
	E = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	if l == E {
		goto a
	}
	n = int32(uint32(c) >> 4)
	if uint32(c) < uint32(l) {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	o = int32(uint32(c) >> 5)
	p = F + o&134217472 + o&224
	aa = *(*int64)(unsafe.Add(a, uint32(p)))
	ab = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if aa&(int64(1)<<(uint(base.I64_extend_i32_u(n))%64))&(ab^-1) == 0 {
		goto k
	}
j:
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(c)>>9)))) = uint8(H)
k:
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(I+n))))
	if q == 32 {
		goto a
	}
	if q == 246 {
		goto a
	}
	J = 32
	K = *(*int32)(unsafe.Add(a, _consts[115]))
	f = int32(uint32(c) >> 13)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+f))))
	switch L + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
a:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+34)))
	if U != 0 {
		goto n
	}
	Y = *(*float64)(unsafe.Add(a, _consts[117]))
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	Fn2586(m, b+32, base.I32_trunc_sat_f64_u(Y), b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
n:
	if k == 0 {
		goto d
	}
	h = k
o:
	s = j + h
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 0
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn1218(m, b+32, h, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t != 0 {
		h = t
		goto o
	}
d:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 48
	return
b:
	i = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto e
g:
	if base.F64_ge(e, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	Z = Fn2603(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	i = Z
	goto e
h:
	x = 9221120237041090560
	goto i
c:
	return
f:
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(c)>>4)))) = uint8(J)
	goto a
m:
	if c&8191 != 0 {
		goto a
	}
	goto f
l:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[116]))
	g = O + f*12
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if P&8 == N {
		r = f
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	r = Q
q:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	S = base.I32_rem_u_s(c-r<<13, R)
	if S == 0 {
		goto f
	}
	goto a
	goto a
}
func Fn1040(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, s int32
	var d, t, u, v, w, f, x, y, z, A, B, C int64
	var e, D, E, g, h, i, F, G, j, H, I, c, k, l float64
	n = m.G0
	b = n - 112
	m.G0 = b
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(d) != 1 {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	if d != 1 {
		goto d
	}
	g = e
	h = e
e:
	i = base.F64_sub(h, g)
	if base.F64_eq(i, i) != 0 {
		goto f
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
a:
	m.G0 = b + 112
	return
f:
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f != 1 {
		goto g
	}
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = F
h:
	if base.F64_gt(base.F64_abs(j), float64(8.64e+15)) == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
d:
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	Fn1001(m, b+96, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	D = *(*float64)(unsafe.Add(a, uint32(b)+96))
	Fn1001(m, b+80, b+32)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		E = *(*float64)(unsafe.Add(a, uint32(b)+80))
		g = E
		h = D
		goto e
	}
b:
	return
g:
	if base.I32_wrap_i64(f) != 1 {
		goto j
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
k:
	G = *(*float64)(unsafe.Add(a, uint32(b)+96))
	j = G
	goto h
j:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	Fn989(m, b+96, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto k
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r != 1 {
		goto l
	}
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = H
m:
	k = float64(0)
	if base.F64_gt(c, k)|base.F64_lt(c, k) != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn989(m, b+96, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = I
	goto m
n:
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*float64)(unsafe.Add(a, uint32(l0))) = c
		goto a
	}
	l = base.F64_trunc(c)
	if base.F64_ne(l, float64(0)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	goto a
}
func Fn1074(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, u, k, J, b, K, L, N, c, v, O, l, w, P, d, e int32
	var x, n, f, Q, R, ax, g, i, ay, az, aA, y, aB, S, z, o int32
	var aC, aD, T, aE, aF, aG, aH, U, V, A, p, aI, aJ, aK, W, aL int32
	var h, j, aM, aN, aO, B, aP, X, C, q, aQ, aR, Y, aS, aT, aU int32
	var aV, r, Z, aa, ab, ac, ad int32
	var aW float64
	var aX, aY, ae, D, aZ, a0, af, ag, E, ah, F, ai, aj, s, ak, al int64
	var am, a1, a2, a3, an, G, a4, a5, ao, ap, H, aq, I, ar, as, t int64
	var at, au, av, a6 int64
	_, _, _, _, _, _ = az, aE, aH, aN, aS, aV
	aw = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = base.I32_trunc_sat_f64_u(aW)
	J = u + k
	b = *(*int32)(unsafe.Add(a, uint32(J)))
	if b < 1 {
		d = b
		e = aw
		goto a
	}
	K = 2147483647
	if uint32(k) < uint32(K) {
		goto k
	}
	L = K
l:
	N = L + u
	c = 0
m:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(N+4+c))))
	if uint32(v+-9) < 5 {
		goto b
	}
	if v == 32 {
		goto b
	}
	if v == 160 {
		goto b
	}
	if c < b {
		goto n
	}
	d = b
	e = c
a:
	if e != 0 {
		x = d
		n = e
		goto d
	}
	if d == b {
		ad = k
		goto e
	}
	x = d
	n = e
d:
	f = x - n
	Q = f + 6
	if uint32(Q) < 8193 {
		goto o
	}
	R = 195
	ax = m.G0
	g = ax - 32
	m.G0 = g
	i = Q
f:
	ay = *(*int32)(unsafe.Add(a, _consts[3]))
	if ay != 0 {
		goto p
	}
	Fn2505(m)
	a = m.M
	goto f
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ad)
	return
k:
	L = k
	goto l
n:
	l = b
q:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(N+3+l))))
	if uint32(w+-9) < 5 {
		goto g
	}
	if w == 160 {
		goto g
	}
	if w != 32 {
		d = l
		e = c
		goto a
	}
g:
	P = l + -1
	if c < P {
		l = P
		goto q
	}
	d = c
	e = c
	goto a
r:
	x = b
	n = b
	goto d
b:
	O = c + 1
	if b != O {
		c = O
		goto m
	}
	goto r
c:
	Z = u + r
	if f == 0 {
		goto s
	}
	aa = 4
	base.MemoryCopy(m, Z+aa, J+n+aa, f)
s:
	ab = 0
	if ab < f {
		goto t
	}
	ac = ab
u:
	*(*int32)(unsafe.Add(a, uint32(Z))) = ac
	ad = r
	goto e
o:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[89]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[7]))))
	A = U * 12
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	aI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	if uint32(aI) <= uint32(p) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8]))) = p + V
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	aK = 195
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(p)>>4)))) = uint8(aK)
	r = p
	goto c
w:
	r = T
	goto c
x:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aF
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	a1 = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a1) >> 20)
	aG = *(*int32)(unsafe.Add(a, _consts[92]))
	aH = Fn2475(m, aG, 16784746, g)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = g + 32
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8]))) = o + S
	aD = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(o)>>4)))) = uint8(R)
	T = o
	goto h
p:
	az = 0
	aX = *(*int64)(unsafe.Add(a, _consts[93]))
	aY = *(*int64)(unsafe.Add(a, _consts[94]))
	ae = aX + aY
	D = int64(*(*uint32)(unsafe.Add(a, _consts[95])))
	aZ = *(*int64)(unsafe.Add(a, _consts[96]))
	if aZ < 51 {
		F = D
		goto z
	}
	a0 = *(*int64)(unsafe.Add(a, _consts[97]))
	af = a0 << 1
	ag = 134217728
	if af < ag {
		goto A
	}
	E = ag
B:
	if D < E {
		goto C
	}
	ah = D
D:
	F = ah
z:
	ai = 134217728
	aj = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	if uint64(aj) < uint64(ai) {
		goto E
	}
	s = 0
F:
	ak = 1048576
	if uint64(ak) < uint64(s) {
		goto G
	}
	al = ak
H:
	if uint64(s) < uint64(F) {
		goto I
	}
	am = F
J:
	if ae < am {
		goto K
	}
	*(*int64)(unsafe.Add(a, _consts[93])) = 0
	Fn2524(m, ae)
	a = m.M
K:
	if uint32(i) < 8193 {
		goto L
	}
	aA = Fn2525(m, i, R)
	a = m.M
	T = aA
	goto h
A:
	E = af
	goto B
C:
	ah = E
	goto D
E:
	s = int64(uint64(ai-aj) >> 2)
	goto F
G:
	al = s
	goto H
I:
	am = al
	goto J
L:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[89]))))
	aB = Fn2523(m, y)
	a = m.M
	if aB == 0 {
		goto x
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[7]))))
	z = y * 12
	o = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	aC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	if uint32(aC) <= uint32(o) {
		i = S
		goto f
	}
	goto y
v:
	W = 195
	aL = m.G0
	h = aL - 32
	m.G0 = h
	j = V
i:
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	if aM != 0 {
		goto M
	}
	Fn2505(m)
	a = m.M
	goto i
N:
	r = Y
	goto c
O:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = aT
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	a6 = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(a6) >> 20)
	aU = *(*int32)(unsafe.Add(a, _consts[92]))
	aV = Fn2475(m, aU, 16784746, h)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = h + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8]))) = q + X
	aR = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(q)>>4)))) = uint8(W)
	Y = q
	goto j
M:
	aN = 0
	a2 = *(*int64)(unsafe.Add(a, _consts[93]))
	a3 = *(*int64)(unsafe.Add(a, _consts[94]))
	an = a2 + a3
	G = int64(*(*uint32)(unsafe.Add(a, _consts[95])))
	a4 = *(*int64)(unsafe.Add(a, _consts[96]))
	if a4 < 51 {
		I = G
		goto Q
	}
	a5 = *(*int64)(unsafe.Add(a, _consts[97]))
	ao = a5 << 1
	ap = 134217728
	if ao < ap {
		goto R
	}
	H = ap
S:
	if G < H {
		goto T
	}
	aq = G
U:
	I = aq
Q:
	ar = 134217728
	as = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	if uint64(as) < uint64(ar) {
		goto V
	}
	t = 0
W:
	at = 1048576
	if uint64(at) < uint64(t) {
		goto X
	}
	au = at
Y:
	if uint64(t) < uint64(I) {
		goto Z
	}
	av = I
aa:
	if an < av {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[93])) = 0
	Fn2524(m, an)
	a = m.M
ab:
	if uint32(j) < 8193 {
		goto ac
	}
	aO = Fn2525(m, j, W)
	a = m.M
	Y = aO
	goto j
R:
	H = ao
	goto S
T:
	aq = H
	goto U
V:
	t = int64(uint64(ar-as) >> 2)
	goto W
X:
	au = t
	goto Y
Z:
	av = au
	goto aa
ac:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[89]))))
	aP = Fn2523(m, B)
	a = m.M
	if aP == 0 {
		goto O
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[7]))))
	C = B * 12
	q = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	if uint32(aQ) <= uint32(q) {
		j = X
		goto i
	}
	goto P
t:
	ac = f
	goto u
}
func Fn1086(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, g, n, r, s, E, t, h, F, i, j, u, e, v, w int32
	var f, o, G, p, q, H, x, y, I, J, K, L, N, z, O, A int32
	var P int32
	var d, Q, k, R, l, c, S, T, B float64
	var U, V, W, C, X, Y, Z, aa, ab, ac, ad, ae int64
	D = m.G0
	b = D - 80
	m.G0 = b
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(Q)
	r = *(*int32)(unsafe.Add(a, uint32(g+n)))
	if r != -1 {
		y = r
		goto h
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	s = b + 48
	k = float64(0)
	E = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(s)))
	h = t + base.I32_trunc_sat_f64_u(R)
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(t+(F-i)+-4)))
	if j < E {
		c = k
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if -1 < u {
		q = u
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(s)+8))
	e = base.I32_wrap_i64(W)
	if 83 <= e {
		goto i
	}
	f = 1
b:
	o = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < o {
		goto j
	}
	if j < i {
		c = k
		goto a
	}
	l = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(f)))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto d
	}
	p = base.I32_trunc_sat_f64_s(l)
k:
	if p < 0 {
		c = k
		goto a
	}
	q = p
c:
	c = base.F64_convert_i32_u(q)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	x = base.I32_trunc_sat_f64_s(c)
l:
	y = x
h:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C != 1 {
		goto m
	}
	S = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = S
n:
	if (base.F64_lt(d, float64(0))|base.F64_ge(d, base.F64_convert_i32_s(y))^-1)&base.F64_eq(base.F64_trunc(B), d) != 0 {
		goto o
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn1121(m, l0, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
g:
	m.G0 = b + 80
	return
i:
	if !(85 <= uint32(e)) {
		f = 2
		goto b
	}
	if !(87 <= uint32(e)) {
		f = 4
		goto b
	}
	if e == 90 {
		goto p
	}
	v = 8
q:
	if e == 89 {
		goto r
	}
	w = v
s:
	f = w
	goto b
p:
	v = 4
	goto q
r:
	w = 2
	goto s
d:
	G = Fn2490(m, l)
	a = m.M
	p = G
	goto k
j:
	if o*f+i <= j {
		q = o
		goto c
	}
	c = k
	goto a
e:
	H = Fn2490(m, c)
	a = m.M
	x = H
	goto l
m:
	if base.I32_wrap_i64(C) != 1 {
		goto t
	}
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
u:
	T = *(*float64)(unsafe.Add(a, uint32(b)+64))
	B = T
	goto n
t:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	Fn989(m, b+64, b+32)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto u
	}
f:
	return
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 195 {
		L = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(d, base.F64_convert_i32_u(n))))+4)))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(L<<3 + 376)
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	z = Fn2481(m, N, 67)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	A = g + z
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(z)
	P = int32(*(*uint16)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(d, d), base.F64_convert_i32_u(n))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(P)
	goto g
}
func Fn1093(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, u, p, v, w, N, x, h, O, i, j, y, e, z, A int32
	var f, q, P, r, s, Q, B, t, C, g, R, S, T, D, E, U int32
	var F, G, V int32
	var W, k, X, l, c, H, Y, n, o float64
	var Z, aa, ab, I, J, ac, ad, ae, af, d, K, ag, ah int64
	L = m.G0
	b = L - 128
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = u + base.I32_trunc_sat_f64_u(W)
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if v != -1 {
		t = v
		goto j
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	w = b + 64
	k = float64(0)
	N = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*float64)(unsafe.Add(a, uint32(w)))
	h = x + base.I32_trunc_sat_f64_u(X)
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(x+(O-i)+-4)))
	if j < N {
		c = k
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if -1 < y {
		s = y
		goto e
	}
	ab = *(*int64)(unsafe.Add(a, uint32(w)+8))
	e = base.I32_wrap_i64(ab)
	if 83 <= e {
		goto k
	}
	f = 1
c:
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < q {
		goto l
	}
	if j < i {
		c = k
		goto a
	}
	l = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(f)))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto f
	}
	r = base.I32_trunc_sat_f64_s(l)
m:
	if r < 0 {
		c = k
		goto a
	}
	s = r
e:
	c = base.F64_convert_i32_u(s)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	B = base.I32_trunc_sat_f64_s(c)
n:
	t = B
j:
	H = float64(0)
	if t < 1 {
		o = H
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C|128 != 195 {
		goto o
	}
	g = 0
p:
	if C != 195 {
		goto q
	}
	I = 1
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if R <= g {
		n = math.Float64frombits(uint64(0x7ff8000000000000))
		d = I
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p+4+g))))
	n = base.F64_convert_i32_u(S)
	d = I
h:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	ag = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	D = Fn2607(m, b+16, b)
	a = m.M
	if D != 2 {
		F = D
		goto i
	}
	if base.I32_wrap_i64(d) == 2 {
		goto b
	}
	if l2 != 0 {
		goto b
	}
	if d&4294967167 != 67 {
		goto b
	}
	E = base.I32_trunc_sat_f64_u(n)
	if E != 0 {
		goto r
	}
	o = float64(1)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 128
	return
k:
	if !(85 <= uint32(e)) {
		f = 2
		goto c
	}
	if !(87 <= uint32(e)) {
		f = 4
		goto c
	}
	if e == 90 {
		goto s
	}
	z = 8
t:
	if e == 89 {
		goto u
	}
	A = z
v:
	f = A
	goto c
s:
	z = 4
	goto t
u:
	A = 2
	goto v
f:
	P = Fn2490(m, l)
	a = m.M
	r = P
	goto m
l:
	if q*f+i <= j {
		s = q
		goto e
	}
	c = k
	goto a
g:
	Q = Fn2490(m, c)
	a = m.M
	B = Q
	goto n
o:
	Fn2501(m, 42, 31920)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	o = H
	goto d
q:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(g)
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	Fn1063(m, b+112, b+48, b+32)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		af = *(*int64)(unsafe.Add(a, uint32(b)+120))
		Y = *(*float64)(unsafe.Add(a, uint32(b)+112))
		n = Y
		d = af
		goto h
	}
w:
	return
b:
	G = g + 1
	if t != G {
		g = G
		goto p
	}
	goto x
i:
	if F == 0 {
		goto b
	}
	o = float64(1)
	goto d
r:
	U = *(*int32)(unsafe.Add(a, uint32(u+E)))
	F = base.B2i32(U == 0)
	goto i
}
func Fn1096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, aC, A, d, e, S, T, aD, U, V, B, n, aE, aF, aG int32
	var aH, f, W, X, C, D, o, p, q, aI, Y, aJ, Z, aK, aL, E int32
	var F, aa, G, H, ab, aM, ac, I, r, J, ad, aN, ae, s, aO, t int32
	var u, af, j, ag, ah, k, K, aP, L, N, aQ, ai, aj, l, ak, al int32
	var v, aR, am, an, O, ao, ap, P, aq, ar, as, Q, R, w, aS, aT int32
	var at, au, av, aw, ax, ay, x int32
	var aU, aV, aW, y, aX, z, b, az, g, aA, h, i float64
	var aY, aZ, a0 int64
	aB = m.G0
	c = aB - 16
	m.G0 = c
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC != 195 {
		goto l
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(aU)
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+A)))
	S = e << 1
	T = S + 6
	if uint32(T) < 8193 {
		goto m
	}
	aD = Fn2503(m, T, 67)
	a = m.M
	f = aD
d:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto e
	}
	W = e & 3
	if uint32(e) < 4 {
		F = 0
		goto n
	}
	X = 0
	C = f
	D = A
o:
	o = d + C
	p = 4
	q = d + D
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(q+p))))
	*(*uint16)(unsafe.Add(a, uint32(o+p))) = uint16(aI)
	Y = 6
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	*(*uint16)(unsafe.Add(a, uint32(o+Y))) = uint16(aJ)
	Z = 8
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q+Y))))
	*(*uint16)(unsafe.Add(a, uint32(o+Z))) = uint16(aK)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(q+7))))
	*(*uint16)(unsafe.Add(a, uint32(o+10))) = uint16(aL)
	E = X + p
	if e&-4 != E {
		X = E
		C = C + Z
		D = D + p
		goto o
	}
	if W == 0 {
		goto e
	}
	F = E
n:
	aa = 4
	G = F + A + d + aa
	H = f + F<<1 + d + aa
	ab = W
p:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(aM)
	ac = ab + -1
	if ac != 0 {
		G = G + 1
		H = H + 2
		ab = ac
		goto p
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(f)
l:
	aV = *(*float64)(unsafe.Add(a, uint32(l0)))
	I = base.I32_trunc_sat_f64_u(aV)
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = base.I32_trunc_sat_f64_u(aW)
	ad = *(*int32)(unsafe.Add(a, uint32(r+J)))
	if ad != -1 {
		aj = ad
		goto q
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	y = float64(0)
	aN = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(c)))
	s = ae + base.I32_trunc_sat_f64_u(aX)
	aO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(ae+(aO-t)+-4)))
	if u < aN {
		b = y
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if -1 < af {
		N = af
		goto f
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	j = base.I32_wrap_i64(a0)
	if 83 <= j {
		goto r
	}
	k = 1
b:
	K = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < K {
		goto s
	}
	if u < t {
		b = y
		goto a
	}
	z = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(k)))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto g
	}
	L = base.I32_trunc_sat_f64_s(z)
t:
	if L < 0 {
		b = y
		goto a
	}
	N = L
f:
	b = base.F64_convert_i32_u(N)
a:
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto h
	}
	ai = base.I32_trunc_sat_f64_s(b)
u:
	aj = ai
q:
	if uint32(I) < 2147483647 {
		goto v
	}
	l = 2147483647
w:
	az = base.F64_convert_i32_s(aj)
	g = base.F64_add(az, az)
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto i
	}
	v = base.I32_trunc_sat_f64_s(g)
x:
	aR = *(*int32)(unsafe.Add(a, uint32(r+I)))
	aA = base.F64_convert_i32_s(aR)
	h = base.F64_sub(base.F64_add(base.F64_add(aA, aA), base.F64_convert_i32_u(l)), base.F64_convert_i32_s(v))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto j
	}
	O = base.I32_trunc_sat_f64_s(h)
y:
	ao = -1
	ap = l2 << 1
	P = l + ap
	if O < P {
		x = ao
		goto c
	}
	aq = 2147483647
	if uint32(J) < uint32(aq) {
		goto z
	}
	ar = aq
A:
	as = 4
	Q = l + ap + r + as
	R = P
B:
	if v < 1 {
		au = P
		goto C
	}
	w = 0
D:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(Q+w))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(ar+r+as+w))))
	if aS != aT {
		goto E
	}
	at = w + 2
	if at < v {
		w = at
		goto D
	}
	au = R
C:
	i = base.F64_mul(base.F64_convert_i32_s(au-l), float64(0.5))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto k
	}
	x = base.I32_trunc_sat_f64_s(i)
c:
	m.G0 = c + 16
	return x
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+13)>>3))+uint32(_consts[89]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[7]))))
	B = U * 12
	n = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8])))
	aE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9])))
	if !(uint32(aE) <= uint32(n)) {
		*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8]))) = n + V
		aF = *(*int32)(unsafe.Add(a, _consts[10]))
		aG = 67
		*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(n)>>4)))) = uint8(aG)
		f = n
		goto d
	}
	aH = Fn2503(m, V, 67)
	a = m.M
	f = aH
	goto d
r:
	if !(85 <= uint32(j)) {
		k = 2
		goto b
	}
	if !(87 <= uint32(j)) {
		k = 4
		goto b
	}
	if j == 90 {
		goto F
	}
	ag = 8
G:
	if j == 89 {
		goto H
	}
	ah = ag
I:
	k = ah
	goto b
F:
	ag = 4
	goto G
H:
	ah = 2
	goto I
g:
	aP = Fn2490(m, z)
	a = m.M
	L = aP
	goto t
s:
	if K*k+t <= u {
		N = K
		goto f
	}
	b = y
	goto a
h:
	aQ = Fn2490(m, b)
	a = m.M
	ai = aQ
	goto u
v:
	l = I
	goto w
i:
	if base.F64_lt(g, float64(0)) != 0 {
		goto J
	}
	ak = 2147483647
K:
	if base.F64_ne(g, g) != 0 {
		goto L
	}
	al = ak
M:
	v = al
	goto x
J:
	ak = -2147483648
	goto K
L:
	al = 0
	goto M
j:
	if base.F64_lt(h, float64(0)) != 0 {
		goto N
	}
	am = 2147483647
O:
	if base.F64_ne(h, h) != 0 {
		goto P
	}
	an = am
Q:
	O = an
	goto y
N:
	am = -2147483648
	goto O
P:
	an = 0
	goto Q
z:
	ar = J
	goto A
R:
	x = ao
	goto c
E:
	ax = 2
	ay = R + ax
	if ay <= O {
		Q = Q + ax
		R = ay
		goto B
	}
	goto R
k:
	if base.F64_lt(i, float64(0)) != 0 {
		goto S
	}
	av = 2147483647
T:
	if base.F64_ne(i, i) != 0 {
		goto U
	}
	aw = av
V:
	x = aw
	goto c
S:
	av = -2147483648
	goto T
U:
	aw = 0
	goto V
}
func Fn1116(m *base.Module, l0 int32, l1 int32) {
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
func Fn1117(m *base.Module, l0 int32, l1 int32) {
	e := m.M
	var c, a, f, g, h, i, d, b float64
	c = *(*float64)(unsafe.Add(e, uint32(l1)))
	a = base.F64_add(base.F64_floor(base.F64_div(c, float64(3.1556952e+10))), float64(1970))
	f = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(a, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(a, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(a, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(a, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(f, c) == 0 {
		goto c
	}
	b = base.F64_add(a, float64(-1))
a:
	*(*int64)(unsafe.Add(e, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(e, uint32(l0))) = base.F64_sub(base.F64_floor(base.F64_div(c, float64(8.64e+07))), base.F64_add(base.F64_floor(base.F64_div(base.F64_add(b, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(b, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(b, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(b, float64(-1901)), float64(100))))))
	return
c:
	g = float64(366)
	h = float64(400)
	if base.F64_eq(base.F64_sub(a, base.F64_mul(base.F64_floor(base.F64_div(a, h)), h)), float64(0)) != 0 {
		d = g
		goto b
	}
	i = float64(100)
	if base.F64_eq(base.F64_sub(a, base.F64_mul(base.F64_floor(base.F64_div(a, i)), i)), float64(0)) != 0 {
		goto d
	}
	if base.F64_eq(base.F64_add(a, base.F64_mul(base.F64_floor(base.F64_mul(a, float64(0.25))), float64(-4))), float64(0)) != 0 {
		d = g
		goto b
	}
d:
	d = float64(365)
b:
	if base.F64_le(base.F64_add(base.F64_mul(d, float64(8.64e+07)), f), c) == 0 {
		b = a
		goto a
	}
	b = base.F64_add(a, float64(1))
	goto a
}
func Fn1134(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, c, E, d, F, G, h, o, H, p, f, I, J, q, K, r int32
	var L, i, s, j, t, u, v, N, w, x, g, k, O, l, P, Q int32
	var R, S, T, y, z, b int32
	var A, U, n, B, C float64
	var e int64
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, _consts[119]))
	if E != 0 {
		C = float64(0)
		goto d
	}
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 72 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(A))+12))
	b = G
a:
	if b != 0 {
		goto f
	}
	B = float64(1)
g:
	C = B
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = c + 16
	return
e:
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[120]))
	if o == h {
		b = h
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d)>>3)&28)+uint32(_consts[121])))
	if int32(uint32(H)>>(uint(d)%32))&1 == 0 {
		b = h
		goto a
	}
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(f+o)))
	if I == p {
		b = p
		goto a
	}
	J = 0
	q = *(*int32)(unsafe.Add(a, _consts[122]))
	if q != 0 {
		r = q
		goto h
	}
	Fn1222(m, c)
	a = m.M
	K = *(*int32)(unsafe.Add(a, _consts[122]))
	r = K
h:
	L = *(*int32)(unsafe.Add(a, _consts[123]))
	i = base.I32_trunc_sat_f64_u(A)
	s = 2147483647
	if uint32(i) < uint32(s) {
		goto i
	}
	j = s
j:
	t = (int32(uint32(j)>>16) ^ j) * 2146121005
	u = (L + -1) & (int32(uint32(t)>>15) ^ d ^ t)
	v = *(*int32)(unsafe.Add(a, uint32(f+r+u<<2)))
	if v == 0 {
		b = J
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[120]))
	w = v
	x = u
	g = N
k:
	k = f + g + w<<4
	e = *(*int64)(unsafe.Add(a, uint32(k+-8)))
	if 18444492273895866367 < uint64(e) {
		goto l
	}
	n = base.F64_reinterpret_i64(e)
	l = g
b:
	if base.I32_trunc_sat_f64_u(n) != i {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k+4))))
	if d != P {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	b = Q
	goto a
i:
	j = i
	goto j
m:
	b = R
	goto a
l:
	if e&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		O = *(*int32)(unsafe.Add(a, _consts[120]))
		U = *(*float64)(unsafe.Add(a, uint32(c)))
		n = U
		l = O
		goto b
	}
	n = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	l = g
	goto b
c:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[122]))
	T = *(*int32)(unsafe.Add(a, _consts[123]))
	y = (T + -1) & (x + 1)
	z = *(*int32)(unsafe.Add(a, uint32(f+S+y<<2)))
	if z != 0 {
		w = z
		x = y
		g = l
		goto k
	}
	goto m
f:
	B = float64(0)
	goto g
}
func Fn1161(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, i, j, d, k, B, l, C, D, E, n, o, F, G, p int32
	var e, f, c, q, H, I, r, J, s, K, t, u, v, L, N, w int32
	var x, g, y, z, O, h, P, Q, R, S, T int32
	var U float64
	var V, W, X, Y, Z, aa, ab, ac, ad int64
	_, _, _, _, _ = E, G, H, Q, S
	A = m.G0
	b = A - 96
	m.G0 = b
	i = -1
	j = 0
g:
	if i == 1 {
		v = j
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		goto d
	}
	if d < 6 {
		goto d
	}
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = 0
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(U) == k) == k {
		goto h
	}
d:
	Fn2501(m, 42, 37920)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 96
	return
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = T + -1
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = R + -1
	goto b
a:
	N = int32(m.ExcTag)
	ad = int64(m.ExcVals[0])
	m.ExcPending = 0
	if N == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
c:
	if v != 0 {
		goto k
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	Fn1133(m, b+80, b+24, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
h:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l < 6 {
		goto n
	}
	if l&-129 != 67 {
		goto o
	}
n:
	Fn2501(m, 42, 37952)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
o:
	if d != 33 {
		goto p
	}
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Fn1150(m, l0, b+56, b+40)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
p:
	E = 0
	n = *(*int32)(unsafe.Add(a, _consts[124]))
	o = n + 1
	*(*int32)(unsafe.Add(a, _consts[124])) = o
	F = *(*int32)(unsafe.Add(a, _consts[125]))
	if n < F {
		s = o
		goto e
	}
	G = 0
	p = *(*int32)(unsafe.Add(a, _consts[124]))
	e = *(*int32)(unsafe.Add(a, _consts[125]))
	if p <= e {
		q = e
		goto q
	}
	f = e
r:
	if f != 0 {
		goto s
	}
	c = 8
t:
	if c < p {
		f = c
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = c
	q = c
q:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[126]))
	r = Fn906(m, I, q*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[126])) = r
	if r != 0 {
		goto u
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = *(*int32)(unsafe.Add(a, _consts[126]))
	t = K + s*164 + -164
	u = b + 76
	if u == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	v = 0
	goto c
u:
	J = *(*int32)(unsafe.Add(a, _consts[124]))
	s = J
	goto e
s:
	c = f << 1
	goto t
v:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	w = int32(ad)
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	y = b + 76
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if z == 0 {
		goto f
	}
	if y == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O == y {
		goto w
	}
	h = 0
x:
	if h != 0 {
		goto y
	}
	Fn20(m, g, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	i = h
	j = x
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	h = z
	goto x
}
func Fn1165(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, h, f, d, s, t, u, i, v, w, x, j, y, z int32
	var A, B, k, l float64
	var e, C, g, n, c, o, p, q int64
	r = m.G0
	b = r - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 33 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = f + base.I32_trunc_sat_f64_u(A)
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(s) < 2 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(t) < 2 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int64)(unsafe.Add(a, uint32(f+u)+8))
	if e == 0 {
		goto a
	}
	if uint64(e) <= 18444492273895866367 {
		goto c
	}
	if e&4398046511104 == 0 {
		goto f
	}
	i = b + 32
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	C = *(*int64)(unsafe.Add(a, uint32(b)+40))
	B = *(*float64)(unsafe.Add(a, uint32(b)+32))
	g = C
	k = B
g:
	if g == 0 {
		goto a
	}
	if g != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w != 0 {
		goto i
	}
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
b:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn1165(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
j:
	m.G0 = b + 48
	return
a:
	Fn2501(m, 42, 7248)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if h == 72 {
		goto k
	}
	l = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	goto j
f:
	g = int64(uint64(e)>>43) & 255
	k = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto g
i:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int64)(unsafe.Add(a, uint32(f+x)))
	if c == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		j = b + 32
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
d:
	return
k:
	l = float64(1)
	goto l
}
func Fn1166(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, q, b, g, d, h, e, f, r, s, t, i, u, v, j int32
	var w, x, c, k, l, n, y, o, z, A, B, C, D, E, F, G int64
	var H int64
	var I float64
	p = 0
	q = m.G0
	b = q - 112
	m.G0 = b
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = g + base.I32_trunc_sat_f64_u(I)
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h < 1 {
		goto d
	}
	e = p
	f = g
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(r) <= uint32(e) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(s) <= uint32(e) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int64)(unsafe.Add(a, uint32(f+t)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
b:
	l = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	if o&4294967167 == 67 {
		goto g
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	Fn982(m, b+80, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
g:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if B&4294967167 == 67 {
		goto h
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn982(m, b+96, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
h:
	E = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn1167(m, l0, b+16, b)
	a = m.M
	j = e + 1
	if h != j {
		e = j
		f = f + 8
		goto e
	}
d:
	m.G0 = b + 112
	return
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	goto b
f:
	if c&4398046511104 != 0 {
		i = b + 96
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	return
}
func Fn1179(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, Y, i, j, s, b, k, t, Z, u, d, v, w, x, y, z int32
	var A, B, aa, C, D, l, E, F, G, H, I, n, ab, e, f, J int32
	var g, c, K, o, p, L, N, O, ac, P, Q, R, S, T, U, V int32
	var W, h, X, q int32
	var ad, ae float64
	_, _ = Y, ab
	r = l1 + l0
	if l1 < 2 {
		goto d
	}
	Y = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*float64)(unsafe.Add(a, _consts[104]))
	j = base.I32_trunc_sat_f64_u(ad)
	s = i + j
	b = l0 + 1
e:
	k = b << 3
	t = s + k
	Z = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if b <= l0 {
		l = k
		goto a
	}
	d = k
	v = b + -1
f:
	w = s + d
	x = *(*int32)(unsafe.Add(a, uint32(w+-8)))
	if x <= u {
		l = d
		goto a
	}
	y = j + d
	z = 2147483647
	if uint32(y) < uint32(z) {
		goto g
	}
	A = z
h:
	B = i + A
	aa = *(*int32)(unsafe.Add(a, uint32(w+-4)))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(B))) = x
	C = d + -8
	D = v + -1
	if l0 <= D {
		d = C
		v = D
		goto f
	}
	l = C
a:
	E = l + j
	F = 2147483647
	if uint32(E) < uint32(F) {
		goto i
	}
	G = F
j:
	H = i + G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(H))) = u
	I = b + 1
	if I < b {
		goto k
	}
	n = I
l:
	if n < r {
		b = n
		goto e
	}
d:
	if l1 < 1 {
		q = l0
		goto m
	}
	ab = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, _consts[104]))
	f = base.I32_trunc_sat_f64_u(ae)
	J = e + f
	g = e + (f + l0<<3)
	c = l0
	K = l0
n:
	o = c << 3
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if c <= l0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(J+o+-4)))
	if N+1 < L {
		goto b
	}
	if p <= N {
		h = c
		goto c
	}
	O = o + -8
	ac = *(*int32)(unsafe.Add(a, uint32(J+O)))
	P = O + f
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto o
	}
	R = Q
p:
	S = e + R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(S))) = ac
	h = c
c:
	X = K + 1
	if X < r {
		g = g + 8
		c = h
		K = X
		goto n
	}
	q = h
m:
	*(*int32)(unsafe.Add(a, _consts[102])) = q
	return q - l0
g:
	A = y
	goto h
i:
	G = E
	goto j
k:
	n = 2147483647
	goto l
b:
	T = o + f
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto q
	}
	V = U
r:
	W = e + V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(W))) = L
	h = c + 1
	goto c
o:
	R = P
	goto p
q:
	V = T
	goto r
}
func Fn1190(m *base.Module, l0 int32) int32 {
	a := m.M
	var a3, r, c, s, a4, U, a5, a6, a7, V, W, D, E, a8, t, d int32
	var u, a9, X, ba, bb, bc, Y, Z, F, G, aa, v, ab, bd, ac, H int32
	var ad, be, ae, af, I, ag, ah, ai, bf, bg, aj, ak, al, j, b, w int32
	var am, an, ao, ap, J, aq, bh, x, e, y, bi, ar, bj, bk, bl, as int32
	var at, K, L, au, z, av, bm, aw, N, ax, bn, ay, az, O, aA, aB int32
	var aC, bo, bp, aD, aE, aF, k, f, aG, aH, P, aI, aJ, aK, bq, br int32
	var A, g, B, bs, aL, bt, bu, bv, aM, aN, Q, R, aO, C, aP, bw int32
	var aQ, S, aR, bx, aS, aT, T, aU, aV, aW, by, bz, aX, aY, aZ, l int32
	var h, a0, a1, a2, n int32
	var bA, bB, bC, bD, bE, o, bF, bG, i, bH, bI, bJ, p, bK, bL, bM float64
	var bN, bO, q, bP float64
	_, _, _, _ = a3, a8, bh, br
	a3 = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = *(*float64)(unsafe.Add(a, _consts[100]))
	c = r + l0*24 + base.I32_trunc_sat_f64_u(bA)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch s + -1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		n = 1
		goto d
	default:
	}
	if s&251 != 0 {
		goto r
	}
	return 0
d:
	return n
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 != 0 {
		goto s
	}
	return 65535
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 65535 < a4 {
		goto t
	}
	U = 1
u:
	return U
t:
	U = 2
	goto u
s:
	bB = *(*float64)(unsafe.Add(a, _consts[104]))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(r+base.I32_trunc_sat_f64_u(bB)+a6<<3)))
	if 65535 < a7 {
		goto v
	}
	V = 1
w:
	return V
v:
	V = 2
	goto w
r:
	if s&253 == 5 {
		return 0
	}
	switch s + -6 {
	case 0, 3:
		goto x
	default:
		n = 0
		goto d
	case 2:
		goto y
	case 4:
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aK == aJ {
		n = aJ
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = *(*float64)(unsafe.Add(a, _consts[100]))
	g = A + bq*24 + base.I32_trunc_sat_f64_u(bM)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch B + -1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		l = 1
		goto e
	default:
	}
	if B&251 != 0 {
		goto B
	}
	h = 0
a:
	a0 = h * aK
	a1 = 65535
	if a0 < a1 {
		goto C
	}
	a2 = a1
D:
	n = a2
	goto d
x:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap == -1 {
		n = 0
		goto d
	}
	J = ap
	aq = 0
E:
	bh = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*float64)(unsafe.Add(a, _consts[100]))
	e = x + J*24 + base.I32_trunc_sat_f64_u(bH)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch y + -1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		k = 1
		goto f
	default:
	}
	if y&251 != 0 {
		goto H
	}
	f = 0
b:
	aG = f + aq
	aH = 65535
	if aG < aH {
		goto I
	}
	P = aH
J:
	bL = *(*float64)(unsafe.Add(a, _consts[100]))
	aI = *(*int32)(unsafe.Add(a, uint32(r+J*24+base.I32_trunc_sat_f64_u(bL))+16))
	if aI != -1 {
		J = aI
		aq = P
		goto E
	}
	n = P
	goto d
y:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W == -1 {
		goto h
	}
	D = W
	E = 65535
K:
	a8 = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = *(*float64)(unsafe.Add(a, _consts[100]))
	d = t + D*24 + base.I32_trunc_sat_f64_u(bC)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch u + -1 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		j = 1
		goto g
	default:
	}
	if u&251 != 0 {
		goto N
	}
	b = 0
c:
	if b < E {
		goto O
	}
	w = E
P:
	bG = *(*float64)(unsafe.Add(a, _consts[100]))
	am = *(*int32)(unsafe.Add(a, uint32(r+D*24+base.I32_trunc_sat_f64_u(bG))+16))
	if am != -1 {
		D = am
		E = w
		goto K
	}
	if w == 65535 {
		goto h
	}
	i = base.F64_convert_i32_s(w)
Q:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto i
	}
	return base.I32_trunc_sat_f64_s(i)
h:
	i = float64(0)
	goto Q
g:
	b = j
	goto c
M:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ba != 0 {
		goto R
	}
	b = 65535
	goto c
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 65535 < a9 {
		goto S
	}
	X = 1
T:
	b = X
	goto c
S:
	X = 2
	goto T
R:
	bD = *(*float64)(unsafe.Add(a, _consts[104]))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(t+base.I32_trunc_sat_f64_u(bD)+bb<<3)))
	if 65535 < bc {
		goto U
	}
	Y = 1
V:
	b = Y
	goto c
U:
	Y = 2
	goto V
N:
	if u&253 == 5 {
		b = 0
		goto c
	}
	switch u + -6 {
	case 0, 3:
		goto W
	default:
		j = 0
		goto g
	case 2:
		goto X
	case 4:
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ai == ah {
		j = ah
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = Fn1190(m, bf)
	a = m.M
	aj = bg * ai
	ak = 65535
	if aj < ak {
		goto Y
	}
	al = ak
Z:
	j = al
	goto g
W:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ac == -1 {
		j = 0
		goto g
	}
	H = ac
	ad = 0
aa:
	be = Fn1190(m, H)
	a = m.M
	ae = be + ad
	af = 65535
	if ae < af {
		goto ab
	}
	I = af
ac:
	bF = *(*float64)(unsafe.Add(a, _consts[100]))
	ag = *(*int32)(unsafe.Add(a, uint32(t+H*24+base.I32_trunc_sat_f64_u(bF))+16))
	if ag != -1 {
		H = ag
		ad = I
		goto aa
	}
	j = I
	goto g
X:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z == -1 {
		goto j
	}
	F = Z
	G = 65535
ad:
	aa = Fn1190(m, F)
	a = m.M
	if aa < G {
		goto ae
	}
	v = G
af:
	bE = *(*float64)(unsafe.Add(a, _consts[100]))
	ab = *(*int32)(unsafe.Add(a, uint32(t+F*24+base.I32_trunc_sat_f64_u(bE))+16))
	if ab != -1 {
		F = ab
		G = v
		goto ad
	}
	if v == 65535 {
		goto j
	}
	o = base.F64_convert_i32_s(v)
ag:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto k
	}
	b = base.I32_trunc_sat_f64_s(o)
	goto c
j:
	o = float64(0)
	goto ag
ae:
	v = aa
	goto af
k:
	bd = Fn2490(m, o)
	a = m.M
	b = bd
	goto c
ab:
	I = ae
	goto ac
Y:
	al = aj
	goto Z
O:
	w = b
	goto P
i:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ah
	}
	an = 2147483647
ai:
	if base.F64_ne(i, i) != 0 {
		goto aj
	}
	ao = an
ak:
	return ao
ah:
	an = -2147483648
	goto ai
aj:
	ao = 0
	goto ak
f:
	f = k
	goto b
G:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bj != 0 {
		goto al
	}
	f = 65535
	goto b
F:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 65535 < bi {
		goto am
	}
	ar = 1
an:
	f = ar
	goto b
am:
	ar = 2
	goto an
al:
	bI = *(*float64)(unsafe.Add(a, _consts[104]))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(x+base.I32_trunc_sat_f64_u(bI)+bk<<3)))
	if 65535 < bl {
		goto ao
	}
	as = 1
ap:
	f = as
	goto b
ao:
	as = 2
	goto ap
H:
	if y&253 == 5 {
		f = 0
		goto b
	}
	switch y + -6 {
	case 0, 3:
		goto aq
	default:
		k = 0
		goto f
	case 2:
		goto ar
	case 4:
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aC == aB {
		k = aB
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = Fn1190(m, bo)
	a = m.M
	aD = bp * aC
	aE = 65535
	if aD < aE {
		goto as
	}
	aF = aE
at:
	k = aF
	goto f
aq:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aw == -1 {
		k = 0
		goto f
	}
	N = aw
	ax = 0
au:
	bn = Fn1190(m, N)
	a = m.M
	ay = bn + ax
	az = 65535
	if ay < az {
		goto av
	}
	O = az
aw:
	bK = *(*float64)(unsafe.Add(a, _consts[100]))
	aA = *(*int32)(unsafe.Add(a, uint32(x+N*24+base.I32_trunc_sat_f64_u(bK))+16))
	if aA != -1 {
		N = aA
		ax = O
		goto au
	}
	k = O
	goto f
ar:
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if at == -1 {
		goto l
	}
	K = at
	L = 65535
ax:
	au = Fn1190(m, K)
	a = m.M
	if au < L {
		goto ay
	}
	z = L
az:
	bJ = *(*float64)(unsafe.Add(a, _consts[100]))
	av = *(*int32)(unsafe.Add(a, uint32(x+K*24+base.I32_trunc_sat_f64_u(bJ))+16))
	if av != -1 {
		K = av
		L = z
		goto ax
	}
	if z == 65535 {
		goto l
	}
	p = base.F64_convert_i32_s(z)
aA:
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto m
	}
	f = base.I32_trunc_sat_f64_s(p)
	goto b
l:
	p = float64(0)
	goto aA
ay:
	z = au
	goto az
m:
	bm = Fn2490(m, p)
	a = m.M
	f = bm
	goto b
av:
	O = ay
	goto aw
as:
	aF = aD
	goto at
I:
	P = aG
	goto J
e:
	h = l
	goto a
A:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bt != 0 {
		goto aB
	}
	h = 65535
	goto a
z:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 65535 < bs {
		goto aC
	}
	aL = 1
aD:
	h = aL
	goto a
aC:
	aL = 2
	goto aD
aB:
	bN = *(*float64)(unsafe.Add(a, _consts[104]))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(bN)+bu<<3)))
	if 65535 < bv {
		goto aE
	}
	aM = 1
aF:
	h = aM
	goto a
aE:
	aM = 2
	goto aF
B:
	if B&253 == 5 {
		h = 0
		goto a
	}
	switch B + -6 {
	case 0, 3:
		goto aG
	default:
		l = 0
		goto e
	case 2:
		goto aH
	case 4:
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aW == aV {
		l = aV
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bz = Fn1190(m, by)
	a = m.M
	aX = bz * aW
	aY = 65535
	if aX < aY {
		goto aI
	}
	aZ = aY
aJ:
	l = aZ
	goto e
aG:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aQ == -1 {
		l = 0
		goto e
	}
	S = aQ
	aR = 0
aK:
	bx = Fn1190(m, S)
	a = m.M
	aS = bx + aR
	aT = 65535
	if aS < aT {
		goto aL
	}
	T = aT
aM:
	bP = *(*float64)(unsafe.Add(a, _consts[100]))
	aU = *(*int32)(unsafe.Add(a, uint32(A+S*24+base.I32_trunc_sat_f64_u(bP))+16))
	if aU != -1 {
		S = aU
		aR = T
		goto aK
	}
	l = T
	goto e
aH:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aN == -1 {
		goto n
	}
	Q = aN
	R = 65535
aN:
	aO = Fn1190(m, Q)
	a = m.M
	if aO < R {
		goto aO
	}
	C = R
aP:
	bO = *(*float64)(unsafe.Add(a, _consts[100]))
	aP = *(*int32)(unsafe.Add(a, uint32(A+Q*24+base.I32_trunc_sat_f64_u(bO))+16))
	if aP != -1 {
		Q = aP
		R = C
		goto aN
	}
	if C == 65535 {
		goto n
	}
	q = base.F64_convert_i32_s(C)
aQ:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto o
	}
	h = base.I32_trunc_sat_f64_s(q)
	goto a
n:
	q = float64(0)
	goto aQ
aO:
	C = aO
	goto aP
o:
	bw = Fn2490(m, q)
	a = m.M
	h = bw
	goto a
aL:
	T = aS
	goto aM
aI:
	aZ = aX
	goto aJ
C:
	a2 = a0
	goto D
}
func Fn1217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, f, C, k, b, D, E, c, F, l, G, n, o, H, p int32
	var q, I, J, K, L, N, O, g, P, Q, R, h, S, T, r, U int32
	var V, W int32
	var d, e float64
	var s, t, u, v, X, i, w, x, y, z, Y, j, Z, aa, ab int64
	A = l2
	B = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	f = Fn2481(m, B, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	k = 2147483647
	if uint32(f) < uint32(k) {
		goto h
	}
	b = k
i:
	d = *(*float64)(unsafe.Add(a, uint32(l0)))
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	t = s + -1
	if 3 < uint64(t) {
		goto c
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto j
	}
	u = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(u) {
		goto k
	}
	v = u
l:
	i = v
e:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	c = E + b
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto d
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto m
	}
	y = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(y) {
		goto n
	}
	z = y
o:
	j = z
f:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	Z = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Z
	if f == l {
		goto a
	}
	G = 0
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if n == G {
		goto a
	}
	o = int32(uint32(b) >> 4)
	if uint32(b) < uint32(n) {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	p = int32(uint32(b) >> 5)
	q = H + p&67108608 + p&224
	aa = *(*int64)(unsafe.Add(a, uint32(q)))
	ab = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if aa&(int64(1)<<(uint(base.I64_extend_i32_u(o))%64))&(ab^-1) == 0 {
		goto q
	}
p:
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(b)>>9)))) = uint8(J)
q:
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+o))))
	switch L + -246 {
	case 0, 2:
		goto a
	default:
	}
	N = 248
	O = *(*int32)(unsafe.Add(a, _consts[115]))
	g = int32(uint32(b) >> 13)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+g))))
	switch P + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
a:
	return b
b:
	return 0
h:
	b = f
	goto i
c:
	i = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
j:
	if base.F64_ge(d, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
t:
	X = Fn2603(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	i = X
	goto e
k:
	v = 9221120237041090560
	goto l
d:
	j = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
m:
	if base.F64_ge(e, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
u:
	Y = Fn2603(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	j = Y
	goto f
n:
	z = 9221120237041090560
	goto o
g:
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(b)>>4)))) = uint8(N)
	goto a
s:
	if b&8191 != 0 {
		goto a
	}
	goto g
r:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[116]))
	h = R + g*12
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if S&8 == Q {
		r = g
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = T
v:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	V = base.I32_rem_u_s(b-r<<13, U)
	if V == 0 {
		goto g
	}
	goto a
	goto a
}
func Fn1222(m *base.Module, l0 int32) {
	a := m.M
	var ap, aq, L, h, b, ar, as, i, j, at, c, k, au, av, aw, u int32
	var ax, p, v, d, ay, az, aA, aB, aC, w, aD, aE, aF, aG, N, q int32
	var x, e, aH, aI, aJ, aK, aL, f, l, aM, aN, aO, y, aP, r, z int32
	var g, aQ, aR, aS, aT, aU, A, aV, aW, aX, aY, n, aZ, a0, a1, O int32
	var B, a2, P, Q, R, C, S, a3, a4, a5, a6, T, U, V, a7, D int32
	var a8, a9, W, E, ba, bb, X, Y, F, Z, G, aa, ab, s, ac, ad int64
	var ae, bc, bd, be, af, H, bf, bg, ag, ah, I, ai, J, aj, ak, t int64
	var al, am, an, bh, o, ao int64
	var bi, K float64
	_, _, _, _, _, _, _, _, _ = ap, av, aD, aG, aN, aV, aY, a0, a4
	ap = 0
	aq = m.G0
	L = 16
	h = aq - L
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*int32)(unsafe.Add(a, _consts[120]))
	as = *(*int32)(unsafe.Add(a, uint32(b+ar)))
	i = L
g:
	if i*3 < as<<3+8 {
		i = i << 1
		goto g
	}
	j = i << 2
	if uint32(j) < 8193 {
		goto h
	}
	at = m.G0
	c = at - 32
	m.G0 = c
	k = j
d:
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	if au != 0 {
		goto i
	}
	Fn2505(m)
	a = m.M
	goto d
a:
	aZ = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = n
	if j == aZ {
		goto j
	}
	base.MemoryFill(m, b+n, int32(0), j)
j:
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = i
	a1 = *(*int32)(unsafe.Add(a, _consts[120]))
	O = *(*int32)(unsafe.Add(a, uint32(b+a1)))
	if O < 1 {
		goto k
	}
	B = 0
l:
	a2 = *(*int32)(unsafe.Add(a, _consts[120]))
	P = b + a2 + B<<4 + 8
	o = *(*int64)(unsafe.Add(a, uint32(P)))
	if 18444492273895866367 < uint64(o) {
		goto m
	}
	K = base.F64_reinterpret_i64(o)
e:
	Q = base.I32_trunc_sat_f64_u(K)
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto n
	}
	C = R
o:
	S = (int32(uint32(C)>>16) ^ C) * 2146121005
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[122]))
	a6 = *(*int32)(unsafe.Add(a, _consts[123]))
	T = int32(uint32(S)>>15) ^ a3 ^ S
p:
	U = T & (a6 + -1)
	V = b + a5 + U<<2
	a7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if a7 != 0 {
		T = U + 1
		goto p
	}
	D = B + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = D
	if D != O {
		B = D
		goto l
	}
k:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	m.G0 = h + 16
	return
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>3))+uint32(_consts[89]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[7]))))
	x = N * 12
	e = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	if uint32(aH) <= uint32(e) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8]))) = e + q
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	aK = 254
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(e)>>4)))) = uint8(aK)
	if q == aI {
		n = e
		goto a
	}
	base.MemoryFill(m, b+e, int32(0), q)
	n = e
	goto a
r:
	n = w
	goto a
s:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aE
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	bc = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bc) >> 20)
	aF = *(*int32)(unsafe.Add(a, _consts[92]))
	aG = Fn2475(m, aF, 16784746, c)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8]))) = d + p
	az = *(*int32)(unsafe.Add(a, _consts[10]))
	aA = -2
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(d)>>4)))) = uint8(aA)
	if p == 0 {
		w = d
		goto b
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aC+d, aB, p)
	w = d
	goto b
i:
	av = 0
	a8 = *(*int64)(unsafe.Add(a, _consts[93]))
	a9 = *(*int64)(unsafe.Add(a, _consts[94]))
	W = a8 + a9
	E = int64(*(*uint32)(unsafe.Add(a, _consts[95])))
	ba = *(*int64)(unsafe.Add(a, _consts[96]))
	if ba < 51 {
		G = E
		goto u
	}
	bb = *(*int64)(unsafe.Add(a, _consts[97]))
	X = bb << 1
	Y = 134217728
	if X < Y {
		goto v
	}
	F = Y
w:
	if E < F {
		goto x
	}
	Z = E
y:
	G = Z
u:
	aa = 134217728
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	if uint64(ab) < uint64(aa) {
		goto z
	}
	s = 0
A:
	ac = 1048576
	if uint64(ac) < uint64(s) {
		goto B
	}
	ad = ac
C:
	if uint64(s) < uint64(G) {
		goto D
	}
	ae = G
E:
	if W < ae {
		goto F
	}
	*(*int64)(unsafe.Add(a, _consts[93])) = 0
	Fn2524(m, W)
	a = m.M
F:
	if uint32(k) < 8193 {
		goto G
	}
	aw = Fn2525(m, k, 0)
	a = m.M
	w = aw
	goto b
v:
	F = X
	goto w
x:
	Z = F
	goto y
z:
	s = int64(uint64(aa-ab) >> 2)
	goto A
B:
	ad = s
	goto C
D:
	ae = ad
	goto E
G:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[89]))))
	ax = Fn2523(m, u)
	a = m.M
	if ax == 0 {
		goto s
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[7]))))
	v = u * 12
	d = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	if uint32(ay) <= uint32(d) {
		k = p
		goto d
	}
	goto t
q:
	aL = m.G0
	f = aL - 32
	m.G0 = f
	l = q
f:
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	if aM != 0 {
		goto H
	}
	Fn2505(m)
	a = m.M
	goto f
I:
	n = A
	goto a
J:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aW
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	bh = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bh) >> 20)
	aX = *(*int32)(unsafe.Add(a, _consts[92]))
	aY = Fn2475(m, aX, 16784746, f)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = f + 32
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8]))) = g + r
	aR = *(*int32)(unsafe.Add(a, _consts[10]))
	aS = -2
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(g)>>4)))) = uint8(aS)
	if r == 0 {
		A = g
		goto c
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aU+g, aT, r)
	A = g
	goto c
H:
	aN = 0
	bd = *(*int64)(unsafe.Add(a, _consts[93]))
	be = *(*int64)(unsafe.Add(a, _consts[94]))
	af = bd + be
	H = int64(*(*uint32)(unsafe.Add(a, _consts[95])))
	bf = *(*int64)(unsafe.Add(a, _consts[96]))
	if bf < 51 {
		J = H
		goto L
	}
	bg = *(*int64)(unsafe.Add(a, _consts[97]))
	ag = bg << 1
	ah = 134217728
	if ag < ah {
		goto M
	}
	I = ah
N:
	if H < I {
		goto O
	}
	ai = H
P:
	J = ai
L:
	aj = 134217728
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	if uint64(ak) < uint64(aj) {
		goto Q
	}
	t = 0
R:
	al = 1048576
	if uint64(al) < uint64(t) {
		goto S
	}
	am = al
T:
	if uint64(t) < uint64(J) {
		goto U
	}
	an = J
V:
	if af < an {
		goto W
	}
	*(*int64)(unsafe.Add(a, _consts[93])) = 0
	Fn2524(m, af)
	a = m.M
W:
	if uint32(l) < 8193 {
		goto X
	}
	aO = Fn2525(m, l, 0)
	a = m.M
	A = aO
	goto c
M:
	I = ag
	goto N
O:
	ai = I
	goto P
Q:
	t = int64(uint64(aj-ak) >> 2)
	goto R
S:
	am = t
	goto T
U:
	an = am
	goto V
X:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[89]))))
	aP = Fn2523(m, y)
	a = m.M
	if aP == 0 {
		goto J
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[7]))))
	z = y * 12
	g = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	if uint32(aQ) <= uint32(g) {
		l = r
		goto f
	}
	goto K
m:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		bi = *(*float64)(unsafe.Add(a, uint32(h)))
		K = bi
		goto e
	}
	K = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto e
n:
	C = Q
	goto o
}
func Fn1270(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, j, k, l, n, f, o, p, q, r, s, t, g, u, v, w int64
	var x, y, z int64
	var A, b, c, B, C, D, d, E, F, G int32
	var H, I, h, i float64
	e = 0
	A = m.G0
	b = A - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c&-129 == 67 {
		goto b
	}
	if c < 6 {
		goto b
	}
	H = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(H) == 0) != 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	l = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	Fn1121(m, b+144, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if f == 0 {
		goto c
	}
	if f != 7 {
		goto e
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	Fn1682(m, b+128, b+80, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(g+-1) {
		goto f
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+128))
	i = float64(0)
	d = base.F64_gt(h, i) | base.F64_lt(h, i)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
g:
	m.G0 = b + 160
	return
h:
	Fn2501(m, 42, 5584)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 5536)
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
c:
	if c != 6 {
		goto h
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn1247(m, l0, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
f:
	if base.B2i32(g == 0) != 0 {
		d = 0
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	D = Fn2487(m, b+32)
	a = m.M
	d = D
	goto d
}
func Fn1278(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, i, j, v, e, w, c, k, x, l, f, y, z, A int32
	var B, C, D, E, F int32
	var n, o, G, H, g, I, J, K, L, h, N, O, P, p, d, q int64
	var r, s, Q, R int64
	var S, T, U, V, W float64
	t = m.G0
	b = t - 128
	m.G0 = b
	n = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn1139(m, b+112, b+64, b+48, -1793307432)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+112))
	i = base.I32_trunc_sat_f64_u(S)
	g = int64(*(*uint32)(unsafe.Add(a, uint32(b)+120)))
	if g != 0 {
		goto d
	}
	if i != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4678152595838074880
e:
	m.G0 = b + 128
	return
a:
	return
h:
	Fn2501(m, 42, 31576)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2501(m, 42, 31536)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = base.I32_wrap_i64(g)
	if j&-129 == 67 {
		goto c
	}
	if j < 6 {
		goto c
	}
	if base.B2i32(g == 7)&base.B2i32(i == 0) != 0 {
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	Fn1121(m, b+80, b+32, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	N = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	if h == 0 {
		goto i
	}
	if h != 7 {
		goto f
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.I32_trunc_sat_f64_u(T) != 0 {
		goto f
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4678152595838074880
	goto e
f:
	O = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	e = b + 80
	w = m.G0
	c = w - 48
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 6 {
		goto j
	}
	if k != 33 {
		goto k
	}
	x = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(b)))
	f = l + base.I32_trunc_sat_f64_u(U)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y == x {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if z != 0 {
		goto m
	}
l:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
b:
	r = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	Fn1221(m, e, c)
	a = m.M
g:
	m.G0 = c + 48
	W = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_eq(W, float64(0)) != 0 {
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto e
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(V))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[132]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(D)>>4) & 1)
	goto g
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto g
m:
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+A)))
	if d == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn2482(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
}
func Fn1286(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, g, j, k, l, n, o, p, c, h, i, q, r, s, t int64
	var u, b, v, w, x, y, d, z, A, B int32
	e = 0
	u = m.G0
	b = u - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	f = 4674314200745508864
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	Fn1121(m, b+192, b+112, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if w == 6 {
		goto b
	}
	Fn2501(m, 42, 38128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	y = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133]))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[134]))) = 4506417125916672
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	Fn2575(m, 1049216, y, b+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	Fn2575(m, 1049216, 1, b+64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134]))) = 2
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	h = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn2446(m, l0, b+48, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.G0 = b + 208
	return
}
func Fn1322(m *base.Module) int32 {
	b := m.M
	var j, a, k, l, n, o, p, q int32
	var d, e, f, g, h, c, r, s, t, u, i, v, w, x, y, z int64
	j = m.G0
	a = j - 240
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	k = *(*int32)(unsafe.Add(b, _consts[135]))
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[135])) = 1
	e = 4678149297303191552
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	Fn1129(m, a+224, a+112)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	h = 4678239457256669184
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
	t = *(*int64)(unsafe.Add(b, _consts[130]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, _consts[131]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	Fn1519(m, a+160, a+96, a+80, a+64, a+48, 3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	o = Fn1323(m)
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
	Fn1516(m, a+160, a+32, a+16, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = a + 240
	return 57600
a:
	return 0
}
func Fn1338(m *base.Module) int32 {
	b := m.M
	var j, a, k, l, n, o, p, q int32
	var d, e, f, g, h, c, r, s, t, u, i, v, w, x, y, z int64
	j = m.G0
	a = j - 240
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	k = *(*int32)(unsafe.Add(b, _consts[136]))
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[136])) = 1
	e = 4678158093396213760
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	Fn1129(m, a+224, a+112)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	h = 4678889268628684800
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
	t = *(*int64)(unsafe.Add(b, _consts[130]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, _consts[131]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	Fn1519(m, a+160, a+96, a+80, a+64, a+48, 3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	o = Fn1339(m)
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
	Fn1516(m, a+160, a+32, a+16, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = a + 240
	return 57664
a:
	return 0
}
func Fn1355(m *base.Module) int32 {
	a := m.M
	var s, b, e, t, u, c, v, d, f, g, h, w, x, y, z, A int32
	var B, i int32
	var j, k, l, n, o, C, p, D, E, F, q, r, G, H, I, J int64
	s = m.G0
	b = s - 224
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[137]))
	if e != 0 {
		i = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	c = Fn2481(m, u, 7)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = t + c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 281474976907264
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, _consts[137])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	j = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	k = 4678324119652007936
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	Fn1312(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn1321(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(x)
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn1148(m, b+160, b+64, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = 4676269132419694592
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn1312(m, b+160, b+32, b+16, b, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[137]))
	i = B
b:
	m.G0 = b + 224
	return i
a:
	return 0
c:
	h = f
	goto d
}
func Fn1357(m *base.Module) int32 {
	a := m.M
	var s, b, e, t, u, c, v, d, f, g, h, w, x, y, z, A int32
	var B, i int32
	var j, k, l, n, o, C, p, D, E, F, q, r, G, H, I, J int64
	s = m.G0
	b = s - 224
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[140]))
	if e != 0 {
		i = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	c = Fn2481(m, u, 7)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = t + c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 281474976907264
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, _consts[140])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	j = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	k = 4678336214279913472
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	Fn1312(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn1321(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(x)
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn1148(m, b+160, b+64, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = 4676272430954577920
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn1312(m, b+160, b+32, b+16, b, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[140]))
	i = B
b:
	m.G0 = b + 224
	return i
a:
	return 0
c:
	h = f
	goto d
}
func Fn1358(m *base.Module) int32 {
	a := m.M
	var s, b, e, t, u, c, v, d, f, g, h, w, x, y, z, A int32
	var B, i int32
	var j, k, l, n, o, C, p, D, E, F, q, r, G, H, I, J int64
	s = m.G0
	b = s - 224
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[141]))
	if e != 0 {
		i = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	c = Fn2481(m, u, 7)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = t + c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 281474976907264
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, _consts[141])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	j = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	k = 4678338413303169024
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	Fn1312(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn1321(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(x)
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn1148(m, b+160, b+64, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = 4676274629977833472
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn1312(m, b+160, b+32, b+16, b, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[141]))
	i = B
b:
	m.G0 = b + 224
	return i
a:
	return 0
c:
	h = f
	goto d
}
func Fn1359(m *base.Module) int32 {
	a := m.M
	var s, b, e, t, u, c, v, d, f, g, h, w, x, y, z, A int32
	var B, i int32
	var j, k, l, n, o, C, p, D, E, F, q, r, G, H, I, J int64
	s = m.G0
	b = s - 224
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[142]))
	if e != 0 {
		i = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	c = Fn2481(m, u, 7)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = t + c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 281474976907264
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, _consts[142])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	j = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	k = 4678340612326424576
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	Fn1312(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn1321(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(x)
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn1148(m, b+160, b+64, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = 4676276829001089024
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn1312(m, b+160, b+32, b+16, b, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[142]))
	i = B
b:
	m.G0 = b + 224
	return i
a:
	return 0
c:
	h = f
	goto d
}
func Fn1378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, B, i, j, C, D, c, E, k, F, l, n, G, o, H int32
	var p, d, I, e, J, f, K, L, N, q, g, r, O, P, h, s int32
	var Q, R, S int32
	var t, u, T, v, U, V, w, x, W, X, Y, Z, aa, ab int64
	var ac, y, z, ad, ae float64
	_, _ = H, K
	A = m.G0
	b = A - 128
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i = base.I32_wrap_i64(t)
	if i&-129 == 67 {
		goto c
	}
	if i < 5 {
		goto c
	}
	u = t & 4294967295
	ac = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = base.I32_trunc_sat_f64_u(ac)
	if base.B2i32(u == 7)&base.B2i32(j == 0) != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	c = Fn2481(m, D, 28)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	k = C + c
	F = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(k))) = u<<43 | base.I64_extend_i32_u(j) | -2251799813685248
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = l + c
	G = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = *(*int32)(unsafe.Add(a, _consts[79]))
	if G == o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	H = 0
	p = *(*int32)(unsafe.Add(a, _consts[144]))
	d = *(*int32)(unsafe.Add(a, _consts[80]))
	I = *(*int32)(unsafe.Add(a, _consts[145]))
	if d != I {
		q = l
		g = d
		r = p
		goto g
	}
	if d != 0 {
		goto h
	}
	e = 64
i:
	*(*int32)(unsafe.Add(a, _consts[145])) = e
	J = 0
	f = Fn906(m, p, e<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[144])) = f
	if f == J {
		goto j
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[80]))
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	q = N
	g = L
	r = f
g:
	*(*int32)(unsafe.Add(a, _consts[80])) = g + 1
	T = *(*int64)(unsafe.Add(a, uint32(q+c)))
	*(*int64)(unsafe.Add(a, uint32(r+g<<3))) = T
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 28
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(v+-1) {
		goto k
	}
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto d
	}
a:
	m.G0 = b + 128
	return
c:
	Fn2501(m, 42, 39040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 39000)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
j:
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = d << 1
	goto i
d:
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ad) == 57720 {
		goto a
	}
	w = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn1139(m, b+112, b+48, b+32, 132808088)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if h&-129 == 67 {
		goto a
	}
	if h < 6 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+112))
	s = 0
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ae) != s) == s {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn1148(m, b+80, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
k:
	if v == 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	O = Fn2487(m, b+64)
	a = m.M
	if O == 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1418(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, g, h, i, c, n, o, p, q int32
	var r, s, d, j, k, e float64
	var t, u, v, w, f, x, y, z, A, B, C, D, E, F int64
	l = m.G0
	b = l - 80
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = g & -129
	if h == 67 {
		goto a
	}
	if g < 6 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != i) == i {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(s) == 0) != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn1164(m, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+64))
	f = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if base.I32_wrap_i64(f) != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(d) == 0 {
		goto f
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	if 1 < uint64(f+-1) {
		goto g
	}
	j = float64(0)
	e = base.F64_convert_i32_s(base.F64_gt(d, j) | base.F64_lt(d, j))
c:
	if base.F64_ne(e, float64(0)) != 0 {
		goto h
	}
a:
	if h != 67 {
		goto i
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
d:
	m.G0 = b + 80
	return
h:
	Fn2501(m, 42, 5408)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
f:
	if c == 9 {
		goto j
	}
	k = float64(0)
k:
	e = k
	goto c
g:
	if base.B2i32(f == 0) != 0 {
		e = base.F64_convert_i32_s(int32(0))
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	o = Fn2487(m, b+16)
	a = m.M
	e = base.F64_convert_i32_s(o)
	goto c
j:
	k = float64(1)
	goto k
i:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if B&4294967167 == 67 {
		C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
		D = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = D
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	Fn982(m, l0, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1439(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, c, e, f, p, g, h, q, r, i, s, j, t, u int32
	var v, w, d float64
	var x, y, k, z, A, B, C, D, l, E, F, G, H, I int64
	n = m.G0
	b = n - 160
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
	m.G0 = b + 160
	return
d:
	Fn2501(m, 42, 36992)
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
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 12
	f = base.I32_trunc_sat_f64_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(f)
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+f)+8))
	if h == p {
		goto g
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	q = Fn1376(m, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(q)
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	i = Fn1377(m, b+80, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i != -1 {
		goto h
	}
g:
	d = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto f
h:
	j = *(*int32)(unsafe.Add(a, uint32(g+h+i<<2)))
	if j != 0 {
		goto i
	}
	d = float64(0)
	goto c
a:
	return
i:
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(j + -1)
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn1394(m, b+128, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = float64(1)
	goto c
}
func Fn1442(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, d, n, e, f, o, p, g, q, h, r, s int32
	var t, c float64
	var u, v, i, w, x, y, z, A, j, B, C, D, E, F int64
	k = m.G0
	b = k - 160
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 30 {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 11
	d = base.I32_trunc_sat_f64_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(d)
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+d)+8))
	if f == n {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	o = Fn1376(m, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(o)
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	g = Fn1377(m, b+80, b+64, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != -1 {
		goto e
	}
d:
	c = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 160
	return
c:
	Fn2501(m, 42, 42832)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(e+f+g<<2)))
	if h != 0 {
		goto f
	}
	c = float64(0)
	goto b
a:
	return
f:
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(h + -1)
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	Fn1394(m, b+128, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = float64(1)
	goto b
}
func Fn1458(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, i, j, h, d, z, A, B, C, c, D, k, e, l, E int32
	var F, G, H, I, J, K, L, N, n, O, P, Q, R int32
	var o, S, T, p, q, r, s, t, u, f, g, v, U, w, V, x int64
	var W int64
	var X float64
	y = m.G0
	b = y - 272
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	i = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[7]))))
	h = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if uint32(z) <= uint32(d) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = d + j
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = 72
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(B)
	c = d
c:
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	e = k + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8
	l = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	base.MemoryFill(m, k+l, int32(0), int32(64))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	Fn2578(m, c, 0, b+128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	Fn2578(m, c, 1, b+112)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	Fn2578(m, c, 2, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn2578(m, c, 3, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	Fn2578(m, c, 4, b+64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	Fn2578(m, c, 5, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(l2)
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	U = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn2578(m, c, 6, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(L+-11) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = N + base.I32_trunc_sat_f64_u(X)
	O = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(O)
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	V = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	Fn2578(m, c, 1, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(Q)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	Fn2578(m, c, 7, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 272
	return
b:
	C = Fn2503(m, j, 72)
	a = m.M
	c = C
	goto c
a:
	return
}
func Fn1463(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ao, c, j, s, g, G, H, ap, d, h, aq, ar, as, t, at, I int32
	var u, k, au, av, J, aw, ax, ay, az, K, L, v, l, aA, aB, aC int32
	var N, aD, e, i, aE, aF, aG, w, aH, O, x, n, aI, aJ, P, aK int32
	var aL, aM, aN, f, Q, y, R, S, o, z, b, aO, aP, p, T, U int32
	var V int32
	var aQ float64
	var aR, aS, W, A, aT, aU, X, Y, B, Z, C, aa, ab, q, ac, ad int64
	var ae, aV, aW, aX, af, D, aY, aZ, ag, ah, E, ai, F, aj, ak, r int64
	var al, am, an, a0, a1, a2, a3, a4 int64
	_, _, _, _, _, _ = ar, aw, az, aF, aK, aN
	ao = m.G0
	c = ao - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(aQ)
	g = *(*int32)(unsafe.Add(a, uint32(j+s)))
	G = g + 6
	if uint32(G) < 8193 {
		goto h
	}
	H = 195
	ap = m.G0
	d = ap - 32
	m.G0 = d
	h = G
c:
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	if aq != 0 {
		goto i
	}
	Fn2505(m)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(j+f))) = g
	if g < 1 {
		goto j
	}
	Q = 2147483647
	if uint32(s) < uint32(Q) {
		goto k
	}
	y = Q
l:
	R = 2147483647
	if uint32(f) < uint32(R) {
		goto m
	}
	S = R
n:
	o = S
	z = y
o:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(j+4+z))))
	if uint32(b) < 97 {
		p = b
		goto b
	}
	if uint32(b) <= 122 {
		goto p
	}
	if uint32(b) < 224 {
		goto q
	}
	switch b + -247 {
	case 0:
		p = b
		goto b
	default:
	case 8:
		goto r
	}
p:
	p = b + -32
b:
	*(*uint8)(unsafe.Add(a, uint32(j+o)+4)) = uint8(p)
	T = o + 1
	if T < o {
		goto s
	}
	U = T
t:
	V = z + 1
	if V < y+g {
		o = U
		z = V
		goto o
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
d:
	m.G0 = c + 32
	return
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+13)>>3))+uint32(_consts[89]))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[7]))))
	v = K * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	aA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	if uint32(aA) <= uint32(l) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8]))) = l + L
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
	aC = 195
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(l)>>4)))) = uint8(aC)
	f = l
	goto a
v:
	f = J
	goto a
w:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ax
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	aV = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aV) >> 20)
	ay = *(*int32)(unsafe.Add(a, _consts[92]))
	az = Fn2475(m, ay, 16784746, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = d + 32
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8]))) = k + I
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(k)>>4)))) = uint8(H)
	J = k
	goto e
i:
	ar = 0
	aR = *(*int64)(unsafe.Add(a, _consts[93]))
	aS = *(*int64)(unsafe.Add(a, _consts[94]))
	W = aR + aS
	A = int64(*(*uint32)(unsafe.Add(a, _consts[95])))
	aT = *(*int64)(unsafe.Add(a, _consts[96]))
	if aT < 51 {
		C = A
		goto y
	}
	aU = *(*int64)(unsafe.Add(a, _consts[97]))
	X = aU << 1
	Y = 134217728
	if X < Y {
		goto z
	}
	B = Y
A:
	if A < B {
		goto B
	}
	Z = A
C:
	C = Z
y:
	aa = 134217728
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	if uint64(ab) < uint64(aa) {
		goto D
	}
	q = 0
E:
	ac = 1048576
	if uint64(ac) < uint64(q) {
		goto F
	}
	ad = ac
G:
	if uint64(q) < uint64(C) {
		goto H
	}
	ae = C
I:
	if W < ae {
		goto J
	}
	*(*int64)(unsafe.Add(a, _consts[93])) = 0
	Fn2524(m, W)
	a = m.M
J:
	if uint32(h) < 8193 {
		goto K
	}
	as = Fn2525(m, h, H)
	a = m.M
	J = as
	goto e
z:
	B = X
	goto A
B:
	Z = B
	goto C
D:
	q = int64(uint64(aa-ab) >> 2)
	goto E
F:
	ad = q
	goto G
H:
	ae = ad
	goto I
K:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[89]))))
	at = Fn2523(m, t)
	a = m.M
	if at == 0 {
		goto w
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[7]))))
	u = t * 12
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	au = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	if uint32(au) <= uint32(k) {
		h = I
		goto c
	}
	goto x
u:
	N = 195
	aD = m.G0
	e = aD - 32
	m.G0 = e
	i = L
f:
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	if aE != 0 {
		goto L
	}
	Fn2505(m)
	a = m.M
	goto f
M:
	f = P
	goto a
N:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aL
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	a0 = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a0) >> 20)
	aM = *(*int32)(unsafe.Add(a, _consts[92]))
	aN = Fn2475(m, aM, 16784746, e)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = e + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8]))) = n + O
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(n)>>4)))) = uint8(N)
	P = n
	goto g
L:
	aF = 0
	aW = *(*int64)(unsafe.Add(a, _consts[93]))
	aX = *(*int64)(unsafe.Add(a, _consts[94]))
	af = aW + aX
	D = int64(*(*uint32)(unsafe.Add(a, _consts[95])))
	aY = *(*int64)(unsafe.Add(a, _consts[96]))
	if aY < 51 {
		F = D
		goto P
	}
	aZ = *(*int64)(unsafe.Add(a, _consts[97]))
	ag = aZ << 1
	ah = 134217728
	if ag < ah {
		goto Q
	}
	E = ah
R:
	if D < E {
		goto S
	}
	ai = D
T:
	F = ai
P:
	aj = 134217728
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	if uint64(ak) < uint64(aj) {
		goto U
	}
	r = 0
V:
	al = 1048576
	if uint64(al) < uint64(r) {
		goto W
	}
	am = al
X:
	if uint64(r) < uint64(F) {
		goto Y
	}
	an = F
Z:
	if af < an {
		goto aa
	}
	*(*int64)(unsafe.Add(a, _consts[93])) = 0
	Fn2524(m, af)
	a = m.M
aa:
	if uint32(i) < 8193 {
		goto ab
	}
	aG = Fn2525(m, i, N)
	a = m.M
	P = aG
	goto g
Q:
	E = ag
	goto R
S:
	ai = E
	goto T
U:
	r = int64(uint64(aj-ak) >> 2)
	goto V
W:
	am = r
	goto X
Y:
	an = am
	goto Z
ab:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[89]))))
	aH = Fn2523(m, w)
	a = m.M
	if aH == 0 {
		goto N
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[7]))))
	x = w * 12
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	if uint32(aI) <= uint32(n) {
		i = O
		goto f
	}
	goto O
k:
	y = s
	goto l
m:
	S = f
	goto n
q:
	if b == 223 {
		goto ac
	}
	if b != 181 {
		p = b
		goto b
	}
ac:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a4
	Fn1095(m, l0, c+16, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto ad
	}
	goto d
r:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = a2
	Fn1095(m, l0, c, 1)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		goto d
	}
ad:
	return
s:
	U = 2147483647
	goto t
}
func Fn1465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, j, k, g, e, E, F, G, H, d, I, l, f, n, J int32
	var K, L, N, o, p, q, O int32
	var P, Q, R, S, r, s, h, t, T int64
	var i, u, v, w, x, y, z, c, A, B, C float64
	D = m.G0
	b = D - 96
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[7]))))
	g = j * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	if uint32(E) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = e + k
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = 72
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(e)>>4)))) = uint8(G)
	d = e
e:
	I = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	f = l + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 6
	n = d + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	base.MemoryFill(m, l+n, int32(0), int32(48))
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	Fn2578(m, d, 0, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	Fn2578(m, d, 1, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn2578(m, d, 2, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch N + -53 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
		c = float64(0)
	}
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto c
	}
	q = base.I32_trunc_sat_f64_s(c)
i:
	A = base.F64_convert_i32_s(l3)
	if q&1 != 0 {
		goto j
	}
	B = A
k:
	if l3 != 1 {
		goto l
	}
	C = B
m:
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = C
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	T = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn2578(m, d, 3, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 96
	return
d:
	H = Fn2503(m, k, 72)
	a = m.M
	d = H
	goto e
a:
	return
f:
	if base.I32_trunc_sat_f64_u(i) == 58872 {
		goto n
	}
	y = float64(0)
o:
	if h == 6 {
		goto p
	}
	z = float64(0)
q:
	c = z
	goto b
h:
	if base.I32_trunc_sat_f64_u(i) == 58976 {
		goto r
	}
	w = float64(0)
s:
	if h == 6 {
		goto t
	}
	x = float64(0)
u:
	c = x
	goto b
g:
	if base.I32_trunc_sat_f64_u(i) == 58960 {
		goto v
	}
	u = float64(0)
w:
	if h == 6 {
		goto x
	}
	v = float64(0)
y:
	c = v
	goto b
v:
	u = float64(1)
	goto w
x:
	v = u
	goto y
r:
	w = float64(1)
	goto s
t:
	x = w
	goto u
n:
	y = float64(1)
	goto o
p:
	z = y
	goto q
c:
	if base.F64_lt(c, float64(0)) != 0 {
		goto z
	}
	o = 2147483647
A:
	if base.F64_ne(c, c) != 0 {
		goto B
	}
	p = o
C:
	q = p
	goto i
z:
	o = -2147483648
	goto A
B:
	p = 0
	goto C
j:
	B = float64(4)
	goto k
l:
	C = A
	goto m
}
func Fn1468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, i, j, z, k, l, A, B, n, e, f, c, o, C, D int32
	var p, E, q, F, r, s, t, G, H, I, J, K, L, N, O, u int32
	var v, g, w, x, P, h, Q int32
	var d, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	_, _, _, _, _ = z, B, C, H, J
	y = m.G0
	b = y - 160
	m.G0 = b
	i = -1
	j = 0
e:
	if i == 1 {
		t = j
		goto b
	}
	z = 0
	k = *(*int32)(unsafe.Add(a, _consts[124]))
	l = k + 1
	*(*int32)(unsafe.Add(a, _consts[124])) = l
	A = *(*int32)(unsafe.Add(a, _consts[125]))
	if k < A {
		q = l
		goto c
	}
	B = 0
	n = *(*int32)(unsafe.Add(a, _consts[124]))
	e = *(*int32)(unsafe.Add(a, _consts[125]))
	if n <= e {
		o = e
		goto f
	}
	f = e
g:
	if f != 0 {
		goto h
	}
	c = 8
i:
	if c < n {
		f = c
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = c
	o = c
f:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[126]))
	p = Fn906(m, D, o*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[126])) = p
	if p != 0 {
		goto j
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto k
a:
	O = int32(m.ExcTag)
	ad = int64(m.ExcVals[0])
	m.ExcPending = 0
	if O == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return
b:
	if t != 0 {
		goto o
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	Fn1689(m, l0, b+56, b+40, b+24, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = I + -1
	m.G0 = b + 160
	return
c:
	F = *(*int32)(unsafe.Add(a, _consts[126]))
	r = F + q*164 + -164
	s = b + 108
	if s == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	t = 0
	goto b
j:
	E = *(*int32)(unsafe.Add(a, _consts[124]))
	q = E
	goto c
h:
	c = f << 1
	goto i
p:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = K + -1
	X = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn1469(m, b+112, b+88)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	Fn2499(m, b+72)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto l
m:
	u = int32(ad)
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	w = b + 108
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if x == 0 {
		goto d
	}
	if w == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P == w {
		goto q
	}
	h = 0
r:
	if h != 0 {
		goto s
	}
	Fn20(m, g, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i = h
	j = v
	goto e
d:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h = x
	goto r
}
func Fn1507(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, c, b, B, C, l, D, E, e, F, n, G, o, H, g, p int32
	var h, q, r, s, I, t, u, f, i, J, j, K, L, N, O, v int32
	var w, x, y int32
	var P, Q, d int64
	var z, R, k float64
	_ = L
	A = m.G0
	c = A - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != 7 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
b:
	m.G0 = c + 16
	return
d:
	if !(5 < b) {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto b
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	if b != 72 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	x = B + base.I32_trunc_sat_f64_u(z) + 12
f:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(y)
		goto b
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
e:
	C = 0
	l = *(*int32)(unsafe.Add(a, _consts[120]))
	if l == C {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b)>>3)&28)+uint32(_consts[121])))
	if int32(uint32(D)>>(uint(b)%32))&1 == 0 {
		goto a
	}
	E = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(e+l)))
	if F == E {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[122]))
	if n != 0 {
		o = n
		goto g
	}
	Fn1222(m, c)
	a = m.M
	G = *(*int32)(unsafe.Add(a, _consts[122]))
	o = G
g:
	H = *(*int32)(unsafe.Add(a, _consts[123]))
	g = base.I32_trunc_sat_f64_u(z)
	p = 2147483647
	if uint32(g) < uint32(p) {
		goto h
	}
	h = p
i:
	q = (int32(uint32(h)>>16) ^ h) * 2146121005
	r = (H + -1) & (int32(uint32(q)>>15) ^ b ^ q)
	s = *(*int32)(unsafe.Add(a, uint32(e+o+r<<2)))
	if s == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[120]))
	t = s
	u = r
	f = I
j:
	i = e + f + t<<4
	d = *(*int64)(unsafe.Add(a, uint32(i+-8)))
	if 18444492273895866367 < uint64(d) {
		goto k
	}
	k = base.F64_reinterpret_i64(d)
	j = f
c:
	if base.I32_trunc_sat_f64_u(k) != g {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if b == K {
		x = i
		goto f
	}
l:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[122]))
	O = *(*int32)(unsafe.Add(a, _consts[123]))
	v = (O + -1) & (u + 1)
	w = *(*int32)(unsafe.Add(a, uint32(e+N+v<<2)))
	if w != 0 {
		t = w
		u = v
		f = j
		goto j
	}
	goto a
h:
	h = g
	goto i
k:
	if d&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		J = *(*int32)(unsafe.Add(a, _consts[120]))
		R = *(*float64)(unsafe.Add(a, uint32(c)))
		k = R
		j = J
		goto c
	}
	k = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	j = f
	goto c
}
func Fn1517(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, t, u, e, f, g, v, w, h, i, x, y, j, k, z, A int64
	var l, n int64
	var B, b, o, p, q, c, C, D, E, F, G, H int32
	var I, r, s float64
	d = 0
	B = m.G0
	b = B - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = base.I32_trunc_sat_f64_u(I)
	q = *(*int32)(unsafe.Add(a, uint32(o+p)))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	c = Fn1083(m, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if c == -1 {
		goto d
	}
	if c < q {
		goto e
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
a:
	m.G0 = b + 192
	return
d:
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(j) != 195 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	G = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(s))))
	if G != 6 {
		goto c
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	l = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	H = Fn2594(m, b+16, b)
	a = m.M
	if H == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(q)
	goto a
b:
	return
e:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(p)
	r = base.F64_convert_i32_s(c)
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D != 195 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn1086(m, l0, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
f:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	h = 67
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	Fn1086(m, l0, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto a
}
func Fn1535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bf, d, S, bg, w, x, T, e, y, U, bh, V, i, W, X, Y int32
	var Z, aa, ab, ac, bi, ad, ae, z, af, ag, ah, ai, aj, A, bj, o int32
	var p, ak, q, f, al, B, C, am, an, ao, bk, ap, aq, ar, as, at int32
	var au, av, aw, r, ax, D, ay, az, bl, s, aA, bm, t, E, F, aB int32
	var aC, aD, bn, bo, aE, G, bp, aF, b, bq, aG, u, H, g, br, bs int32
	var bt, bu, bv, bw, bx, j, aH, I, by, bz, aI, aJ, bA, bB, bC, aK int32
	var aL, aM, aN, aO, bD, bE, aP, J, aQ, K, aR, aS, bF, bG, aT, L int32
	var bH, aU, c, bI, aV, v, N, h, bJ, bK, bL, bM, bN, bO, bP, k int32
	var aW, O, bQ, bR, aX, aY, bS, bT, bU, aZ, a0, a1, a2, a3, bV, bW int32
	var a4, a5, a6, P, a7, a8, a9 int32
	var bX, bY, bZ, Q, l, ba, bb, R, n, bc, b0 float64
	var bd, be int64
	_, _, _, _, _, _, _, _, _, _ = bg, bj, bn, bA, bB, bD, bF, bS, bT, bV
	bf = m.G0
	d = bf - 16
	m.G0 = d
	S = l1 + l0
	if l1 < 2 {
		goto k
	}
	bg = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = *(*float64)(unsafe.Add(a, _consts[104]))
	x = base.I32_trunc_sat_f64_u(bX)
	T = w + x
	e = l0 + 1
l:
	y = e << 3
	U = T + y
	bh = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if e <= l0 {
		z = y
		goto c
	}
	i = y
	W = e + -1
m:
	X = T + i
	Y = *(*int32)(unsafe.Add(a, uint32(X+-8)))
	if Y <= V {
		z = i
		goto c
	}
	Z = x + i
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto n
	}
	ab = aa
o:
	ac = w + ab
	bi = *(*int32)(unsafe.Add(a, uint32(X+-4)))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	ad = i + -8
	ae = W + -1
	if l0 <= ae {
		i = ad
		W = ae
		goto m
	}
	z = ad
c:
	af = z + x
	ag = 2147483647
	if uint32(af) < uint32(ag) {
		goto p
	}
	ah = ag
q:
	ai = w + ah
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(ai))) = V
	aj = e + 1
	if aj < e {
		goto r
	}
	A = aj
s:
	if A < S {
		e = A
		goto l
	}
k:
	if l1 < 1 {
		D = l0
		goto t
	}
	bj = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*float64)(unsafe.Add(a, _consts[104]))
	p = base.I32_trunc_sat_f64_u(bY)
	ak = o + p
	q = o + (p + l0<<3)
	f = l0
	al = l0
u:
	B = f << 3
	C = *(*int32)(unsafe.Add(a, uint32(q+4)))
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if f <= l0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(ak+B+-4)))
	if an+1 < am {
		goto d
	}
	if C <= an {
		r = f
		goto e
	}
	ao = B + -8
	bk = *(*int32)(unsafe.Add(a, uint32(ak+ao)))
	ap = ao + p
	aq = 2147483647
	if uint32(ap) < uint32(aq) {
		goto v
	}
	ar = aq
w:
	as = o + ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(as))) = bk
	r = f
e:
	ax = al + 1
	if ax < S {
		q = q + 8
		f = r
		al = ax
		goto u
	}
	D = r
t:
	*(*int32)(unsafe.Add(a, _consts[102])) = D
	ay = D - l0
	az = ay + l0
	bl = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*int32)(unsafe.Add(a, _consts[102]))
	if ay < 1 {
		aS = bl
		goto f
	}
	bm = 0
	bZ = *(*float64)(unsafe.Add(a, _consts[104]))
	t = s + l0<<3
	E = bm
	F = l0 + 1
	Q = bZ
	aB = aA
x:
	aC = base.I32_trunc_sat_f64_u(Q)
	aD = *(*int32)(unsafe.Add(a, uint32(t+aC)))
	if aD <= E {
		R = Q
		J = aB
		aQ = aC
		goto y
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[102]))
	aE = (bo + 1) << 3
	G = *(*int32)(unsafe.Add(a, _consts[103]))
	if aE <= G {
		goto z
	}
	if G != 0 {
		goto A
	}
	l = float64(4096)
B:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto g
	}
	aF = base.I32_trunc_sat_f64_s(l)
C:
	b = aF
D:
	if b < aE {
		b = b << 1
		goto D
	}
	if uint32(b) < 8193 {
		goto E
	}
	bq = Fn2503(m, b, 0)
	a = m.M
	j = bq
a:
	aH = 2147483647
	if uint32(j) < uint32(aH) {
		goto F
	}
	I = aH
G:
	ba = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(ba, float64(0)) != 0 {
		goto h
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[102]))
	aI = bz << 3
	if aI == by {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aJ+I, aJ+base.I32_trunc_sat_f64_u(ba), aI)
h:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	bA = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(I)
	*(*int32)(unsafe.Add(a, _consts[103])) = b
z:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(d))) = bd
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[102]))
	bb = *(*float64)(unsafe.Add(a, _consts[104]))
	aK = base.I32_trunc_sat_f64_u(bb)
	aL = bC<<3 + aK
	aM = 2147483647
	if uint32(aL) < uint32(aM) {
		goto H
	}
	aN = aM
I:
	aO = s + aN
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = E
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[102]))
	aP = bE + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = aP
	R = bb
	J = aP
	aQ = aK
y:
	K = *(*int32)(unsafe.Add(a, uint32(t+aQ+4)))
	aR = K + 1
	if 1114110 < K {
		goto J
	}
	if F < az {
		t = t + 8
		E = aR
		F = F + 1
		Q = R
		aB = J
		goto x
	}
J:
	if K < 1114111 {
		aS = aR
		goto f
	}
	a5 = base.I32_trunc_sat_f64_u(R)
	a6 = J
K:
	P = a6 - aA
	a7 = P << 3
	if a7 == 0 {
		goto L
	}
	a8 = s + a5
	a9 = 3
	base.MemoryCopy(m, a8+l0<<(uint(a9)%32), a8+az<<(uint(a9)%32), a7)
L:
	*(*int32)(unsafe.Add(a, _consts[102])) = P + l0
	m.G0 = d + 16
	return P
n:
	ab = Z
	goto o
p:
	ah = af
	goto q
r:
	A = 2147483647
	goto s
d:
	at = B + p
	au = 2147483647
	if uint32(at) < uint32(au) {
		goto M
	}
	av = au
N:
	aw = o + av
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(aw))) = am
	r = f + 1
	goto e
v:
	ar = ap
	goto w
M:
	av = at
	goto N
f:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[102]))
	aT = (bG + 1) << 3
	L = *(*int32)(unsafe.Add(a, _consts[103]))
	if aT <= L {
		goto O
	}
	if L != 0 {
		goto P
	}
	n = float64(4096)
Q:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto i
	}
	aU = base.I32_trunc_sat_f64_s(n)
R:
	c = aU
S:
	if c < aT {
		c = c << 1
		goto S
	}
	if uint32(c) < 8193 {
		goto T
	}
	bI = Fn2503(m, c, 0)
	a = m.M
	k = bI
b:
	aW = 2147483647
	if uint32(k) < uint32(aW) {
		goto U
	}
	O = aW
V:
	bc = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(bc, float64(0)) != 0 {
		goto j
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[102]))
	aX = bR << 3
	if aX == bQ {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aY+O, aY+base.I32_trunc_sat_f64_u(bc), aX)
j:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	bS = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(O)
	*(*int32)(unsafe.Add(a, _consts[103])) = c
O:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(d))) = be
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[102]))
	b0 = *(*float64)(unsafe.Add(a, _consts[104]))
	aZ = base.I32_trunc_sat_f64_u(b0)
	a0 = bU<<3 + aZ
	a1 = 2147483647
	if uint32(a0) < uint32(a1) {
		goto W
	}
	a2 = a1
X:
	a3 = s + a2
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(a3))) = aS
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[102]))
	a4 = bW + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = a4
	a5 = aZ
	a6 = a4
	goto K
g:
	bp = Fn2490(m, l)
	a = m.M
	aF = bp
	goto C
A:
	l = base.F64_convert_i32_s(G)
	goto B
E:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[89]))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[7]))))
	H = aG * 12
	g = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[8])))
	br = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9])))
	if uint32(br) <= uint32(g) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[8]))) = g + u
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[10]))
	bu = 254
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(g)>>4)))) = uint8(bu)
	if u == bs {
		j = g
		goto a
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bw+g, bv, u)
	j = g
	goto a
Y:
	bx = Fn2503(m, u, 0)
	a = m.M
	j = bx
	goto a
F:
	I = j
	goto G
H:
	aN = aL
	goto I
i:
	bH = Fn2490(m, n)
	a = m.M
	aU = bH
	goto R
P:
	n = base.F64_convert_i32_s(L)
	goto Q
T:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+7)>>3))+uint32(_consts[89]))))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[7]))))
	N = aV * 12
	h = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[8])))
	bJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[9])))
	if uint32(bJ) <= uint32(h) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[8]))) = h + v
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[10]))
	bM = 254
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(h)>>4)))) = uint8(bM)
	if v == bK {
		k = h
		goto b
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bO+h, bN, v)
	k = h
	goto b
Z:
	bP = Fn2503(m, v, 0)
	a = m.M
	k = bP
	goto b
U:
	O = k
	goto V
W:
	a2 = a0
	goto X
}
func Fn1536(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, c, t, f, u, d, g, v, w, h, i, j, k int32
	var x, y, z int32
	var l, n, A, B, e, C, D, E, F, G, o, H, I, J, K, L int64
	var N, O, P int64
	var Q, p, R float64
	q = m.G0
	b = q - 192
	m.G0 = b
	l = 4674180060326920192
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	Fn1164(m, b+176, b+128, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if base.I32_wrap_i64(e) != 6 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn1682(m, b+144, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+144))
	o = *(*int64)(unsafe.Add(a, uint32(b)+152))
	c = base.I32_wrap_i64(o)
	if c != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto f
	}
e:
	if c&-129 == 67 {
		goto b
	}
	if c <= 5 {
		goto b
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
c:
	m.G0 = b + 192
	return
a:
	return
g:
	Fn2501(m, 42, 30992)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 30920)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 9 {
		goto g
	}
	f = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = u + base.I32_trunc_sat_f64_u(R)
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if v == f {
		goto h
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn1193(m, l0, b+96, b+80, 0, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
h:
	if g&33 == 0 {
		k = f
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = 0
	if i < h {
		goto j
	}
	j = i
k:
	k = j
i:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Fn1014(m, l0, b+64, b+48, 0, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
j:
	j = h
	goto k
}
func Fn1537(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, u, v, f, w, x, y, z, A, B, l, C, D, n int64
	var d, o, p, q, E, F int64
	var G, b, H, g, r, I, e, J, c, s, K, t, h, L, N, O int32
	var P, Q, R, S, T int32
	var U, V, W, X, Y, Z float64
	i = 0
	G = m.G0
	b = G - 160
	m.G0 = b
	j = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	Fn1164(m, b+144, b+80, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+144))
	g = base.I32_trunc_sat_f64_u(U)
	f = int64(*(*uint32)(unsafe.Add(a, uint32(b)+152)))
	if f != 0 {
		goto e
	}
	if g != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4678156993884585984
c:
	m.G0 = b + 160
	return
a:
	return
i:
	Fn2501(m, 42, 56736)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2501(m, 42, 56688)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = base.I32_wrap_i64(f)
	if r&-129 == 67 {
		goto d
	}
	if r < 6 {
		goto d
	}
	if base.B2i32(f == 7)&base.B2i32(g == 0) != 0 {
		goto d
	}
	if f != 6 {
		goto f
	}
	if g != 57656 {
		goto f
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn1507(m, b+96, b+48)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.I32_trunc_sat_f64_u(V) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4678156993884585984
		goto c
	}
f:
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	Fn1121(m, b+128, b+32, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if l == 0 {
		goto j
	}
	if l != 7 {
		goto g
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.I32_trunc_sat_f64_u(W) != 0 {
		goto g
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4678156993884585984
	goto c
g:
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	e = b + 96
	J = m.G0
	c = J - 48
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 6 {
		goto k
	}
	if s != 33 {
		goto l
	}
	K = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*float64)(unsafe.Add(a, uint32(b)))
	h = t + base.I32_trunc_sat_f64_u(X)
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if L == K {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if N != 0 {
		goto n
	}
m:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
b:
	p = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	Fn1221(m, e, c)
	a = m.M
h:
	m.G0 = c + 48
	Z = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_eq(Z, float64(0)) != 0 {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+base.I32_trunc_sat_f64_u(Y))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[132]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(R)>>4) & 1)
	goto h
l:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto h
n:
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = *(*int64)(unsafe.Add(a, uint32(t+O)))
	if d == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn2482(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
}
func Fn1598(m *base.Module, l0 int32) int32 {
	a := m.M
	var al, b, am, s, t, an, C, D, E, F, G, o, H, u, p, h int32
	var ao, ap, I, aq, ar, as, J, v, at, K, c, au, L, q, w, e int32
	var av, aw, ax, ay, az, aA, aB, i, N, x, aC, aD, O, P, aE, aF int32
	var aG, Q, R, S, T, aH, aI, U, j, f, V, aJ, aK, W, y, aL int32
	var X, d, aM, Y, r, z, g, aN, aO, aP, aQ, aR, aS, aT, k, Z int32
	var A, aU, aV, aa, ab, aW, aX, aY, aZ, ac, ad, ae, af, a0, a1, ag int32
	var B int32
	var a2, a3, l, ah, a4, n, ai, a5 float64
	var aj, ak int64
	_, _, _, _, _, _, _, _, _, _ = am, an, ar, aE, aF, aH, aJ, aW, aX, a0
	al = m.G0
	b = al - 16
	m.G0 = b
	a2 = *(*float64)(unsafe.Add(a, _consts[106]))
	if base.F64_ne(a2, float64(0)) != 0 {
		goto i
	}
	Fn1026(m, b)
	a = m.M
i:
	am = 0
	s = *(*int32)(unsafe.Add(a, _consts[102]))
	t = *(*int32)(unsafe.Add(a, _consts[109]))
	if t < 1 {
		B = s
		goto d
	}
	an = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, _consts[106]))
	D = base.I32_trunc_sat_f64_u(a3)
	E = 2147483647
	if uint32(D) < uint32(E) {
		goto j
	}
	F = E
k:
	G = C + F
	o = s
	H = t
	u = G + t<<2
	p = G
	h = -1
l:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if int32(uint32(l0)>>(uint(ao)%32))&1 == 0 {
		goto m
	}
	if h == -1 {
		goto n
	}
	j = o
	f = h
a:
	V = H + -1
	if V != 0 {
		o = j
		H = V
		u = u + 1
		p = p + 4
		h = f
		goto l
	}
	if f == -1 {
		B = j
		goto d
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[102]))
	W = (aK + 1) << 3
	y = *(*int32)(unsafe.Add(a, _consts[103]))
	if W <= y {
		goto o
	}
	if y != 0 {
		goto p
	}
	n = float64(4096)
q:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto e
	}
	X = base.I32_trunc_sat_f64_s(n)
r:
	d = X
s:
	if d < W {
		d = d << 1
		goto s
	}
	if uint32(d) < 8193 {
		goto t
	}
	aM = Fn2503(m, d, 0)
	a = m.M
	k = aM
b:
	Z = 2147483647
	if uint32(k) < uint32(Z) {
		goto u
	}
	A = Z
v:
	ai = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(ai, float64(0)) != 0 {
		goto f
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[102]))
	aa = aV << 3
	if aa == aU {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ab+A, ab+base.I32_trunc_sat_f64_u(ai), aa)
f:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	aW = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(A)
	*(*int32)(unsafe.Add(a, _consts[103])) = d
o:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*int32)(unsafe.Add(a, _consts[102]))
	a5 = *(*float64)(unsafe.Add(a, _consts[104]))
	ac = aZ<<3 + base.I32_trunc_sat_f64_u(a5)
	ad = 2147483647
	if uint32(ac) < uint32(ad) {
		goto w
	}
	ae = ad
x:
	af = aY + ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(af))) = f
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[102]))
	ag = a1 + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = ag
	B = ag
d:
	m.G0 = b + 16
	return B - s
j:
	F = D
	goto k
m:
	I = -1
	if h == I {
		j = o
		f = I
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[102]))
	J = (as + 1) << 3
	v = *(*int32)(unsafe.Add(a, _consts[103]))
	if J <= v {
		goto y
	}
	if v != 0 {
		goto z
	}
	l = float64(4096)
A:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto g
	}
	K = base.I32_trunc_sat_f64_s(l)
B:
	c = K
C:
	if c < J {
		c = c << 1
		goto C
	}
	if uint32(c) < 8193 {
		goto D
	}
	au = Fn2503(m, c, 0)
	a = m.M
	i = au
c:
	N = 2147483647
	if uint32(i) < uint32(N) {
		goto E
	}
	x = N
F:
	ah = *(*float64)(unsafe.Add(a, _consts[104]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto h
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[102]))
	O = aD << 3
	if O == aC {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, P+x, P+base.I32_trunc_sat_f64_u(ah), O)
h:
	*(*int64)(unsafe.Add(a, _consts[105])) = 195
	aE = 0
	*(*float64)(unsafe.Add(a, _consts[104])) = base.F64_convert_i32_u(x)
	*(*int32)(unsafe.Add(a, _consts[103])) = c
y:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[102]))
	a4 = *(*float64)(unsafe.Add(a, _consts[104]))
	Q = aG<<3 + base.I32_trunc_sat_f64_u(a4)
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto G
	}
	S = R
H:
	T = C + S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[102]))
	U = aI + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = U
	j = U
	f = -1
	goto a
n:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	j = o
	f = ap
	goto a
g:
	at = Fn2490(m, l)
	a = m.M
	K = at
	goto B
z:
	l = base.F64_convert_i32_s(v)
	goto A
D:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+7)>>3))+uint32(_consts[89]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[7]))))
	w = L * 12
	e = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	av = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	if uint32(av) <= uint32(e) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8]))) = e + q
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[10]))
	ay = 254
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(e)>>4)))) = uint8(ay)
	if q == aw {
		i = e
		goto c
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aA+e, az, q)
	i = e
	goto c
I:
	aB = Fn2503(m, q, 0)
	a = m.M
	i = aB
	goto c
E:
	x = i
	goto F
G:
	S = Q
	goto H
e:
	aL = Fn2490(m, n)
	a = m.M
	X = aL
	goto r
p:
	n = base.F64_convert_i32_s(y)
	goto q
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[89]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[7]))))
	z = Y * 12
	g = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	aN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	if uint32(aN) <= uint32(g) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8]))) = g + r
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[10]))
	aQ = 254
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(g)>>4)))) = uint8(aQ)
	if r == aO {
		k = g
		goto b
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aS+g, aR, r)
	k = g
	goto b
J:
	aT = Fn2503(m, r, 0)
	a = m.M
	k = aT
	goto b
u:
	A = k
	goto v
w:
	ae = ac
	goto x
}
func Fn1602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	f = u + l1
	g = t
	v = t
c:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[107]))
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
	*(*int32)(unsafe.Add(a, _consts[107])) = k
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
	*(*int32)(unsafe.Add(a, _consts[107])) = p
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
	*(*int32)(unsafe.Add(a, _consts[107])) = K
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
func Fn1688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, t, u, v int32
	var c, d float64
	var h, i, j, k, w, f, l, n, o, p, x, g, e, y, z, A int64
	var B int64
	q = m.G0
	b = q - 80
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r != 33 {
		goto f
	}
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i = h + -1
	if 3 < uint64(i) {
		goto b
	}
	switch base.I32_wrap_i64(i) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto g
	}
	j = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(j) {
		goto h
	}
	k = j
i:
	f = k
d:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	n = l + -1
	if 3 < uint64(n) {
		goto c
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto j
	}
	o = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(o) {
		goto k
	}
	p = o
l:
	g = p
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn1718(m, l0, b+32, b+16, b, 2, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.G0 = b + 80
	return
f:
	Fn2501(m, 42, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
g:
	if base.F64_ge(c, float64(0)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
m:
	w = Fn2603(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = w
	goto d
h:
	k = 9221120237041090560
	goto i
a:
	return
c:
	g = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
j:
	if base.F64_ge(d, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
n:
	x = Fn2603(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = x
	goto e
k:
	p = 9221120237041090560
	goto l
}
func Fn1697(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, e, f, n, o, p, d, q, r int32
	var g, s, t, u, v, w, x, y, z, c, A, B, C, D, E, F int64
	var G float64
	_ = r
	h = m.G0
	b = h - 224
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn2612(m, b+160, b+128, 119776, 1483208)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if j == 6 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn1681(m, b+144, b+112, b+96, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 224
	return
a:
	return
d:
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(d))) = 16784570
	q = *(*int32)(unsafe.Add(a, _consts[92]))
	r = Fn2475(m, q, 16784588, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*float64)(unsafe.Add(a, uint32(b)+160))
	e = base.I32_trunc_sat_f64_u(G)
	f = *(*int32)(unsafe.Add(a, uint32(l+e)))
	if 1843 <= uint32(f) {
		goto d
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	n = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[152])))
	m.T0[n].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+144, base.I64_extend_i32_u(e)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, g, d, c, w, e, f, x, h, i, j, k, y int32
	var l, z, n, o, A, B, C, D, E int32
	var p, F, G, H, q, I, J, K, L, N, O, P, Q int64
	var r, s, R, S float64
	t = m.G0
	b = t - 64
	m.G0 = b
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(p+-1) {
		goto f
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto b
	}
c:
	Fn2501(m, 42, 119616)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto g
	}
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H == 7 {
		goto h
	}
	c = g
i:
	if c == 0 {
		e = g
		goto j
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = w
j:
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+e<<2&28)+uint32(_consts[153])))
	if int32(uint32(f)>>16) != e {
		goto e
	}
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	h = d + x
	i = f & 65535
	j = 3
	k = i << (uint(j) % 32)
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h+k+f&65528)+8)) = S
	*(*uint8)(unsafe.Add(a, uint32(h+i+k&524224))) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < uint32(j) {
		goto a
	}
	y = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	if l == y {
		goto a
	}
	if uint32(c) < uint32(l) {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	n = int32(uint32(c) >> 5)
	o = z + n&134217472 + n&224
	I = *(*int64)(unsafe.Add(a, uint32(o)))
	J = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if I&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(J^-1) == 0 {
		goto a
	}
k:
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(c)>>9)))) = uint8(B)
a:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 64
	return
f:
	if p == 0 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	u = Fn2487(m, b+32)
	a = m.M
	if u == 0 {
		goto c
	}
	goto b
g:
	Fn2501(m, 42, 119576)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c = base.I32_trunc_sat_f64_u(R)
	goto i
e:
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn1531(m, b+48, b+16, 119568, b, 1481264, 1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto a
	}
d:
	return
}
func Fn1715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, g, d, c, w, e, f, x, h, i, j, k, y int32
	var l, z, n, o, A, B, C, D, E int32
	var p, F, G, H, q, I, J, K, L, N, O, P, Q int64
	var r, s, R, S float64
	t = m.G0
	b = t - 64
	m.G0 = b
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(p+-1) {
		goto f
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto b
	}
c:
	Fn2501(m, 42, 119672)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto g
	}
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H == 7 {
		goto h
	}
	c = g
i:
	if c == 0 {
		e = g
		goto j
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = w
j:
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+e<<2&28)+uint32(_consts[154])))
	if int32(uint32(f)>>16) != e {
		goto e
	}
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	h = d + x
	i = f & 65535
	j = 3
	k = i << (uint(j) % 32)
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h+k+f&65528)+8)) = S
	*(*uint8)(unsafe.Add(a, uint32(h+i+k&524224))) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < uint32(j) {
		goto a
	}
	y = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	if l == y {
		goto a
	}
	if uint32(c) < uint32(l) {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	n = int32(uint32(c) >> 5)
	o = z + n&134217472 + n&224
	I = *(*int64)(unsafe.Add(a, uint32(o)))
	J = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if I&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(J^-1) == 0 {
		goto a
	}
k:
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(c)>>9)))) = uint8(B)
a:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 64
	return
f:
	if p == 0 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	u = Fn2487(m, b+32)
	a = m.M
	if u == 0 {
		goto c
	}
	goto b
g:
	Fn2501(m, 42, 119576)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c = base.I32_trunc_sat_f64_u(R)
	goto i
e:
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn1531(m, b+48, b+16, 119664, b, 1481336, 1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto a
	}
d:
	return
}
func Fn2391(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	a = d - 272
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	f = *(*int32)(unsafe.Add(b, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	h = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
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
	Fn470(m, l0, f, a+160, a+144, a+128, a+112, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 272
	return
}
func Fn2448(m *base.Module) {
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
	base.MemoryCopy(m, g+16, int32(16826384), int32(16368))
	base.MemoryCopy(m, g+147456, int32(16973824), int32(7656))
	p = int32(*(*int16)(unsafe.Add(a, _consts[155])))
	if p != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[156])) = 28
	d = -1
a:
	if d < 16385 {
		goto m
	}
	base.MemoryCopy(m, g+16384, int32(16842752), int32(131072))
e:
	Fn1716(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto n
	}
	m.G0 = b + 4128
	return
m:
	ad = 16784299
	aK = int32(*(*int8)(unsafe.Add(a, _consts[157])))
	aL = Fn886(m, 16784506, aK, 4)
	a = m.M
	if aL != 0 {
		goto o
	}
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[156])) = 28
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
	G = Fn886(m, i, 10, ah)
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
	aV = Fn1667(m, b+32, 16784345, b)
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
	if 16826368 < uint32(aW) {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 16826368 < uint32(aX) {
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
	Q = Fn886(m, l, 10, aq)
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
	a3 = Fn1672(m, c)
	a = m.M
q:
	base.MemoryCopy(m, g+16384, int32(16842752), int32(131072))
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
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[158]))))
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
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[158]))))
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
	aN = Fn1630(m, ad)
	a = m.M
	E = Fn1638(m, 16784261, aN)
	a = m.M
	if E < ae {
		F = ae
		goto k
	}
	af = Fn1652(m, E, ad)
	a = m.M
	if af != 0 {
		F = af
		goto k
	}
	aO = Fn908(m, E)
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
	aj = Fn1656(m, c)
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
	as = Fn1656(m, c)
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
	ba = Fn1672(m, c)
	a = m.M
	bb = m.G0
	Z = bb - 16
	m.G0 = Z
	bc = *(*int32)(unsafe.Add(a, _consts[159]))
	aF = Fn1634(m, b+32, Z+12, 16998876, bc)
	a = m.M
	aG = -1
	if aF != aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[156])) = 44
	aa = aG
ad:
	m.G0 = Z + 16
	base.MemoryCopy(m, g+16384, int32(16842752), int32(131072))
	if aa < 0 {
		goto e
	}
	bf = Fn908(m, aa)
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
	bd = *(*int32)(unsafe.Add(a, _consts[160]))
	be = Fn1636(m, aF, bd, 67108864)
	a = m.M
	aa = be
	goto ad
n:
	return
}
func Fn2469(m *base.Module, l0 int64, l1 int32) int32 {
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
				B = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[161]))))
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
func Fn2484(m *base.Module, l0 int32) {
	a := m.M
	var N, b, s, O, P, Q, h, t, k, R, d, u, c, v, f, w int32
	var e, l, i, g, S, x, T, U, V, n, o, p, y, q, W, z int32
	var A, j, r, B, C, X, D, E, F, Y, G, Z, H, I, J, K int32
	var aa, ab int32
	var L int64
	_, _, _ = N, O, aa
	if l0 == 0 {
		goto c
	}
	N = 0
	b = *(*int32)(unsafe.Add(a, _consts[162]))
	s = *(*int32)(unsafe.Add(a, _consts[163]))
	if b == s {
		goto d
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[165]))
	Q = *(*int32)(unsafe.Add(a, _consts[164]))
	H = b
	I = s
	J = P
	K = Q
e:
	*(*int32)(unsafe.Add(a, uint32(K+(I+-1)&(H+J)<<2))) = l0
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = ab + 1
c:
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if b != 0 {
		goto g
	}
	h = 64
h:
	t = h << 2
	k = Fn904(m, t+16, 4)
	a = m.M
	if k == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(t)<<5 | 4
	d = k + 16
j:
	if d == 0 {
		goto f
	}
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[164]))
	if b == u {
		goto a
	}
	v = b & 3
	f = b + -1
	w = *(*int32)(unsafe.Add(a, _consts[165]))
	if uint32(b) < 4 {
		o = u
		goto k
	}
	e = d
	l = 0
l:
	i = w + l
	g = 2
	S = *(*int32)(unsafe.Add(a, uint32(c+i&f<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	x = 4
	T = *(*int32)(unsafe.Add(a, uint32(c+(i+1)&f<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, uint32(e+x))) = T
	U = *(*int32)(unsafe.Add(a, uint32(c+(i+g)&f<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = U
	V = *(*int32)(unsafe.Add(a, uint32(c+(i+3)&f<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = V
	n = l + x
	if b&-4 != n {
		e = e + 16
		l = n
		goto l
	}
	if v == 0 {
		goto a
	}
	o = n
k:
	p = o + w
	y = v
	q = d + o<<2
m:
	W = *(*int32)(unsafe.Add(a, uint32(c+p&f<<2)))
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	z = y + -1
	if z != 0 {
		p = p + 1
		y = z
		q = q + 4
		goto m
	}
a:
	if c == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(c+-8)))
	A = int32(1) << (uint(base.I32_wrap_i64(L)) % 32)
	j = c - A
	r = int32(int64(base.I32_wrap_i64(int64(uint64(L)>>5))) + int64(A))
	if 32768 < uint32(r+4) {
		goto n
	}
	B = 32 - base.I32_clz(r+3)
	C = B & 65535 << 2
	X = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(B)&65535)%64))+-4))) = X
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[166]))) = j
o:
	G = 0
	*(*int32)(unsafe.Add(a, _consts[163])) = h
	*(*int32)(unsafe.Add(a, _consts[164])) = d
	*(*int32)(unsafe.Add(a, _consts[165])) = G
	Z = *(*int32)(unsafe.Add(a, _consts[162]))
	H = Z
	I = h
	J = G
	K = d
	goto e
g:
	h = b << 1
	goto h
i:
	R = 0
	*(*int32)(unsafe.Add(a, _consts[156])) = 48
	d = R
	goto j
b:
	goto o
n:
	D = 16
	E = 32 - base.I32_clz(int32(uint32(r+65543)>>(uint(D)%32))+-1)
	F = E & 65535 << 2
	Y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(E)&65535)%64))<<(uint(D)%32)+-4))) = Y
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[167]))) = j
	goto b
}
func Fn2499(m *base.Module, l0 int32) {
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
	*(*int64)(unsafe.Add(a, _consts[151])) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, _consts[150])) = X
	Fn2500(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[124]))
	if 1 <= k {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if y != 0 {
		goto b
	}
	z = 1
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(z)
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn982(m, b+32, b+16)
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
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(C+d)))
	c = *(*int32)(unsafe.Add(a, _consts[92]))
	D = Fn2454(m, 16784560, 9, 1, c)
	a = m.M
	if n == B {
		goto h
	}
	o = n
	e = d + 4
i:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2473(m)
	a = m.M
	Fn1654(m)
	a = m.M
	Fn1631(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	t = R + d
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4
	T = *(*int32)(unsafe.Add(a, _consts[92]))
	U = m.G0
	u = 16
	j = U - u
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	V = Fn2460(m, T, 16784573, b)
	a = m.M
	m.G0 = j + u
	Fn2473(m)
	a = m.M
	Fn1654(m)
	a = m.M
	Fn1631(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn20(m, O+k*164+-164, 1)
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
	L = *(*int32)(unsafe.Add(a, _consts[92]))
	N = Fn2454(m, 16784614, 19, s, L)
	a = m.M
	Fn2473(m)
	a = m.M
	Fn1654(m)
	a = m.M
	Fn1631(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f = p
	goto k
c:
	H = Fn2471(m, c, q)
	a = m.M
	goto l
d:
	K = Fn2471(m, c, h)
	a = m.M
	goto m
}
func Fn2503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, b, d, af, ag, g, z, ah, ai, l, A, B, aj, C, e, D int32
	var ak, al, am, an, E, ao, ap, aq, ar, as, f, at, au, av, n, F int32
	var G, o, h, H, I, aw, J, ax, ay, p, az, i, q, c, aA, aB int32
	var aC, K, L, N, aD, aE, j, r, aF, aG, aH, aI, s, aJ int32
	var aK, aL, t, u, aM, aN, O, P, v, Q, w, R, S, k, T, U int64
	var V, aO, aP, W, x, X, Y, y, Z, aa, ab, aQ, aR, ac, ad, aS int64
	var aT int64
	_, _, _, _, _, _, _, _, _, _, _ = ah, aj, al, an, ap, aq, ar, at, aw, aF, aJ
	ae = m.G0
	b = ae - 32
	m.G0 = b
	d = l0
c:
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	if af != 0 {
		goto g
	}
	ag = m.G0
	g = ag - 16
	m.G0 = g
	z = base.MemoryGrow(m, int32(2048))
	a = m.M
	if z == -1 {
		goto h
	}
	ah = 0
	*(*int64)(unsafe.Add(a, _consts[169])) = 134217728
	*(*int32)(unsafe.Add(a, _consts[0])) = z << 16
	ai = *(*int32)(unsafe.Add(a, _consts[170]))
	l = (ai + 8191) & -8192
	*(*int32)(unsafe.Add(a, _consts[3])) = l
	*(*int32)(unsafe.Add(a, _consts[90])) = l
	A = l + 65536
	if 134217729 <= uint32(A) {
		goto i
	}
	B = base.MemoryGrow(m, int32(300))
	a = m.M
	if B == -1 {
		goto j
	}
	aj = 0
	C = 16
	e = B << (uint(C) % 32)
	*(*int32)(unsafe.Add(a, _consts[10])) = e
	*(*int32)(unsafe.Add(a, _consts[4])) = e + 8388608
	*(*int32)(unsafe.Add(a, _consts[5])) = e + 12582912
	*(*int32)(unsafe.Add(a, _consts[115])) = e + 12845056
	*(*int32)(unsafe.Add(a, _consts[116])) = e + 13369344
	m.G0 = g + C
	goto c
k:
	r = 16
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b+r))) = aG
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aT = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aT) >> 20)
	aH = *(*int32)(unsafe.Add(a, _consts[92]))
	aI = m.G0
	s = aI - r
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
	aJ = Fn2460(m, aH, 16784746, b)
	a = m.M
	m.G0 = s + r
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return j
l:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8]))) = c + i
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	if l1 == 250 {
		goto m
	}
	K = aB
n:
	if uint32(l1) < 196 {
		goto o
	}
	L = K
p:
	if l1 != 0 {
		goto q
	}
	N = -2
r:
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(c)>>4)))) = uint8(N)
	if l1 != 0 {
		j = c
		goto a
	}
	if i == 0 {
		j = c
		goto a
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aE+c, aD, i)
	j = c
	goto a
g:
	aq = 0
	aK = *(*int64)(unsafe.Add(a, _consts[93]))
	aL = *(*int64)(unsafe.Add(a, _consts[94]))
	t = aK + aL
	u = int64(*(*uint32)(unsafe.Add(a, _consts[95])))
	aM = *(*int64)(unsafe.Add(a, _consts[96]))
	if aM < 51 {
		w = u
		goto s
	}
	aN = *(*int64)(unsafe.Add(a, _consts[97]))
	O = aN << 1
	P = 134217728
	if O < P {
		goto t
	}
	v = P
u:
	if u < v {
		goto v
	}
	Q = u
w:
	w = Q
s:
	R = 134217728
	S = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	if uint64(S) < uint64(R) {
		goto x
	}
	k = 0
y:
	T = 1048576
	if uint64(T) < uint64(k) {
		goto z
	}
	U = T
A:
	if uint64(k) < uint64(w) {
		goto B
	}
	V = w
C:
	if t < V {
		goto D
	}
	ar = 0
	*(*int64)(unsafe.Add(a, _consts[93])) = 0
	as = m.G0
	f = as - 16
	m.G0 = f
	at = Fn1055(m, 16981484, f)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[171])) = 1
	aO = *(*int64)(unsafe.Add(a, _consts[172]))
	aP = *(*int64)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = base.I32_div_s(au, int32(1000000))
	W = aP*1000 + base.I64_extend_i32_s(av)
	*(*int64)(unsafe.Add(a, _consts[172])) = W
	x = *(*int64)(unsafe.Add(a, _consts[97]))
	X = x << 3
	Y = 1048576
	if uint64(Y) < uint64(X) {
		goto E
	}
	y = Y
F:
	Z = 8388608
	if uint64(y) < uint64(Z) {
		goto G
	}
	aa = Z
H:
	if 8388607 < uint64(x) {
		goto I
	}
	n = base.I32_wrap_i64(aa)
J:
	ab = W - aO
	if 49 < ab {
		goto K
	}
	F = *(*int32)(unsafe.Add(a, _consts[95]))
	G = F << 1
	if uint32(n) < uint32(G) {
		h = F
		goto d
	}
	I = G
L:
	*(*int32)(unsafe.Add(a, _consts[95])) = I
b:
	aw = 0
	aQ = *(*int64)(unsafe.Add(a, _consts[96]))
	J = base.B2i32(8388607 < uint64(x)) & base.B2i32(aQ < 51)
	Fn2511(m, J)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, _consts[173]))
	ac = 1
	if ac < t {
		goto M
	}
	ad = ac
N:
	aS = base.I64_div_s(aR*100, ad)
	*(*int64)(unsafe.Add(a, _consts[96])) = aS
	if J != 1 {
		goto e
	}
	ax = Fn2508(m, 0)
	a = m.M
	if ax == 0 {
		goto e
	}
	Fn2511(m, 0)
	a = m.M
e:
	m.G0 = f + 16
D:
	if uint32(d) < 8193 {
		goto O
	}
	ay = Fn2525(m, d, l1)
	a = m.M
	j = ay
	goto a
j:
	E = 1
	ao = *(*int32)(unsafe.Add(a, _consts[92]))
	ap = Fn2454(m, 16784634, 39, E, ao)
	a = m.M
	Fn2474(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(A&-1048576) + 1048576
	am = *(*int32)(unsafe.Add(a, _consts[92]))
	an = Fn2475(m, am, 16784708, g)
	a = m.M
	Fn2474(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	D = 1
	ak = *(*int32)(unsafe.Add(a, _consts[92]))
	al = Fn2454(m, 16784674, 33, D, ak)
	a = m.M
	Fn2474(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	v = O
	goto u
v:
	Q = v
	goto w
x:
	k = int64(uint64(R-S) >> 2)
	goto y
z:
	U = k
	goto A
B:
	V = U
	goto C
E:
	y = X
	goto F
G:
	aa = y
	goto H
I:
	n = 33554432
	goto J
f:
	I = int32(uint32(H) >> 1)
	goto L
P:
	if uint32(o) < 1048577 {
		goto b
	}
	H = o
	goto f
d:
	if uint32(h) <= uint32(n) {
		goto b
	}
	if 1048576 < uint32(h) {
		H = h
		goto f
	}
	goto b
K:
	o = *(*int32)(unsafe.Add(a, _consts[95]))
	if 1000 < uint64(ab) {
		goto P
	}
	h = o
	goto d
M:
	ad = t
	goto N
O:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[89]))))
	az = Fn2523(m, p)
	a = m.M
	if az == 0 {
		goto k
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[7]))))
	q = p * 12
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	if uint32(aA) <= uint32(c) {
		d = i
		goto c
	}
	goto l
m:
	K = l1
	goto n
o:
	L = l1
	goto p
q:
	N = L
	goto r
}
func Fn2508(m *base.Module, l0 int64) int32 {
	a := m.M
	var N, n, O, P, Q, R, d int32
	var S, o, c, p, l, q, r, T, s, t, u, v, w, x, y, z int64
	var A, b, U, e, B, V, f, C, W, g, D, X, h, E, Y, i int64
	var F, Z, j, G, aa, k, H, ab, I, ac, J, K, L int64
	_, _, _ = N, O, P
	N = 0
	n = 1
	S = *(*int64)(unsafe.Add(a, _consts[174]))
	o = S + l0
	c = *(*int64)(unsafe.Add(a, _consts[97]))
	p = 134217728
	if uint64(p) < uint64(c) {
		l = c
	} else {
		l = p
	}
	q = 268435456
	if uint64(l) < uint64(q) {
		r = l
	} else {
		r = q
	}
	if r < o {
		d = n
	} else {
		O = 0
		T = *(*int64)(unsafe.Add(a, _consts[175]))
		s = *(*int64)(unsafe.Add(a, _consts[176]))
		t = *(*int64)(unsafe.Add(a, _consts[177]))
		u = *(*int64)(unsafe.Add(a, _consts[178]))
		v = *(*int64)(unsafe.Add(a, _consts[179]))
		w = *(*int64)(unsafe.Add(a, _consts[180]))
		x = *(*int64)(unsafe.Add(a, _consts[181]))
		y = *(*int64)(unsafe.Add(a, _consts[182]))
		z = *(*int64)(unsafe.Add(a, _consts[183]))
		if uint64(z) < uint64(c) {
			A = z
		} else {
			A = c
		}
		P = 0
		b = *(*int64)(unsafe.Add(a, _consts[184]))
		U = *(*int64)(unsafe.Add(a, _consts[185]))
		if b-U < 8 {
			e = A
		} else {
			e = c
		}
		if uint64(y) < uint64(e) {
			B = y
		} else {
			B = e
		}
		V = *(*int64)(unsafe.Add(a, _consts[186]))
		if b-V < 8 {
			f = B
		} else {
			f = e
		}
		if uint64(x) < uint64(f) {
			C = x
		} else {
			C = f
		}
		W = *(*int64)(unsafe.Add(a, _consts[187]))
		if b-W < 8 {
			g = C
		} else {
			g = f
		}
		if uint64(w) < uint64(g) {
			D = w
		} else {
			D = g
		}
		X = *(*int64)(unsafe.Add(a, _consts[188]))
		if b-X < 8 {
			h = D
		} else {
			h = g
		}
		if uint64(v) < uint64(h) {
			E = v
		} else {
			E = h
		}
		Y = *(*int64)(unsafe.Add(a, _consts[189]))
		if b-Y < 8 {
			i = E
		} else {
			i = h
		}
		if uint64(u) < uint64(i) {
			F = u
		} else {
			F = i
		}
		Z = *(*int64)(unsafe.Add(a, _consts[190]))
		if b-Z < 8 {
			j = F
		} else {
			j = i
		}
		if uint64(t) < uint64(j) {
			G = t
		} else {
			G = j
		}
		aa = *(*int64)(unsafe.Add(a, _consts[191]))
		if b-aa < 8 {
			k = G
		} else {
			k = j
		}
		if uint64(s) < uint64(k) {
			H = s
		} else {
			H = k
		}
		ab = *(*int64)(unsafe.Add(a, _consts[192]))
		if b-ab < 8 {
			I = H
		} else {
			I = k
		}
		ac = *(*int64)(unsafe.Add(a, _consts[96]))
		J = I << (uint(base.I64_extend_i32_u(base.B2i32(25 < ac))) % 64)
		K = 268435456
		if uint64(J) < uint64(K) {
			L = J
		} else {
			L = K
		}
		if L < T {
			d = n
		} else {
			Q = 0
			R = *(*int32)(unsafe.Add(a, _consts[90]))
			if uint32(R) < 1073741825 {
				d = Q
			} else {
				d = base.B2i32(67108864 < o)
			}
		}
	}
	return d
}
func Fn2518(m *base.Module) {
	a := m.M
	var x, b, y, z, A, f, B, g, C, h, D, E, i, F, G, H int32
	var I, j, k, J, l, K, L, N, e, n, O, o, p, q, r, s int32
	var P, Q, t, u, R, S, T, v int32
	var U, d, w float64
	var c, V, W int64
	_, _, _ = B, I, K
	x = m.G0
	b = x - 32
	m.G0 = b
	y = Fn2561(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[120]))
	A = Fn2554(m, z)
	a = m.M
	if y|A == 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[193]))
	if f < 1 {
		goto e
	}
	B = 0
	g = f + -1
	*(*int32)(unsafe.Add(a, _consts[193])) = g
	C = *(*int32)(unsafe.Add(a, _consts[194]))
	h = C + g<<3
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn2515(m, D, E)
	a = m.M
	goto a
b:
	Fn2562(m)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[199]))
	if l < 1 {
		goto f
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[200]))
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	e = L
	n = l
g:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	o = N + O
	c = *(*int64)(unsafe.Add(a, uint32(o)))
	if 18444492273895866367 < uint64(c) {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
c:
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	d = *(*float64)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 4 {
		w = d
		goto i
	}
	if base.F64_lt(d, float64(2.251799813685248e+15)) != 0 {
		goto d
	}
	w = base.F64_add(d, float64(-2.251799813685248e+15))
i:
	r = 1
	s = base.I32_trunc_sat_f64_s(w)
	if s < r {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(s) < uint32(P) {
		t = r
		goto j
	}
d:
	Q = Fn2540(m, d, q)
	a = m.M
	t = Q
j:
	if t != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = -2251799813685248
k:
	u = n + -1
	if u != 0 {
		e = e + 4
		n = u
		goto g
	}
f:
	Fn2565(m)
	a = m.M
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[120]))
	T = Fn2555(m, S)
	a = m.M
	if T == R {
		goto l
	}
	v = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = v
	*(*int32)(unsafe.Add(a, _consts[122])) = v
l:
	m.G0 = b + 32
	return
e:
	i = *(*int32)(unsafe.Add(a, _consts[195]))
	if i != 0 {
		goto m
	}
	F = Fn2561(m)
	a = m.M
	G = *(*int32)(unsafe.Add(a, _consts[120]))
	H = Fn2554(m, G)
	a = m.M
	if F|H == 0 {
		goto b
	}
	goto a
m:
	I = 0
	*(*int32)(unsafe.Add(a, _consts[195])) = i + -1
	j = *(*int32)(unsafe.Add(a, _consts[196]))
	*(*int32)(unsafe.Add(a, _consts[196])) = (j + 1) & 15
	k = j << 4
	U = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[197])))
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[198])))
	Fn2516(m, U, J)
	a = m.M
	goto a
h:
	if c&4398046511104 != 0 {
		p = b + 16
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
}
func Fn2520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, y, d, z, k, b, g, l, e, f, A, B, C, D, h, n int32
	var i, o, E, F, p, j, G, c, q, H, I, r, J, K, s int32
	var t, u, L, v, N, O, P, w, Q int64
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	d = y + l0<<8&134217472
	t = *(*int64)(unsafe.Add(a, uint32(d)+16))
	u = t & 1
	z = *(*int32)(unsafe.Add(a, _consts[116]))
	k = z + l0*12
	b = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l1 == x {
		goto c
	}
	if base.I32_wrap_i64(u) == 0 {
		L = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l3))) = L + base.I64_extend_i32_u(b)<<13
		return
	}
c:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = t & -2
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if base.I32_wrap_i64(v)&1 != 0 {
		goto d
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(g)
	N = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = N & -2
	if b == g {
		goto a
	}
	l = b & 3
	if uint32(b) < 4 {
		n = g
		goto e
	}
	e = 0
f:
	f = 0
	A = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*uint8)(unsafe.Add(a, uint32(A+l0+e))) = uint8(f)
	B = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*uint8)(unsafe.Add(a, uint32(B+l0+e+1))) = uint8(f)
	C = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*uint8)(unsafe.Add(a, uint32(C+l0+e+2))) = uint8(f)
	D = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*uint8)(unsafe.Add(a, uint32(D+l0+e+3))) = uint8(f)
	h = e + 4
	if b&-4 != h {
		e = h
		goto f
	}
	if l == 0 {
		goto g
	}
	n = h
e:
	i = n + l0
	o = l
h:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*uint8)(unsafe.Add(a, uint32(F+i))) = uint8(E)
	p = o + -1
	if p != 0 {
		i = i + 1
		o = p
		goto h
	}
g:
	if 15 <= uint32(b+-2) {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))))
	if 7 < uint32(j) {
		goto b
	}
	G = j + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b<<5+j<<2)+uint32(_consts[202]))) = l0
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = v & -2
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	w = base.I64_extend_i32_u(b) << 13
	*(*int64)(unsafe.Add(a, uint32(l3))) = P + w
	if u == 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Q + w
	goto a
b:
	c = l0
	q = b
i:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*uint8)(unsafe.Add(a, uint32(I+c))) = uint8(H)
	r = int32(uint32(c)>>3) & 536870904
	O = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[203]))) = int64(1)<<(uint(base.I64_extend_i32_u(c))%64) | O
	J = *(*int32)(unsafe.Add(a, _consts[204]))
	*(*int32)(unsafe.Add(a, _consts[204])) = J + 1
	K = *(*int32)(unsafe.Add(a, _consts[205]))
	if uint32(K) <= uint32(c) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[205])) = c
j:
	s = q + -1
	if s != 0 {
		c = c + 1
		q = s
		goto i
	}
	goto a
	goto a
}
func Fn2533(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, q, r, I, i, J, K, L, N, O, s, P, t, u, Q, e int32
	var R, S, v, w, d, T, U, x, j, V, k, W, X, Y, Z, aa int32
	var l, y, c, z, f, b, ab, A, ac, ad, n, ae, af, ag, ah, ai int32
	var B, C, g int32
	var aj, h, ak, D, al, o, am, E, F, G, p int64
	_ = ab
	if !(1 <= l0) {
		return 0
	}
	H = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = int32(uint32(l0) >> 5)
	aj = *(*int64)(unsafe.Add(a, uint32(q+r&67108608+r&224)))
	if int64(uint64(aj)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, _consts[115]))
	i = int32(uint32(l0) >> 13)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+i))))
	switch J + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		s = H
	}
j:
	h = base.I64_extend_i32_u(s)
c:
	u = 0
	if h < 16 {
		g = u
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Q + l0
	R = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if R != 0 {
		goto k
	}
	S = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = v + l0
	d = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if d < 1 {
		c = S
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	x = int32(uint32(d) >> 5)
	ak = *(*int64)(unsafe.Add(a, uint32(U+x&67108608+x&224)))
	if int64(uint64(ak)>>(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&1 == 0 {
		c = T
		goto a
	}
	j = 0
	V = *(*int32)(unsafe.Add(a, _consts[115]))
	k = int32(uint32(d) >> 13)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+k))))
	switch W + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		c = j
	}
a:
	return c
b:
	return g
g:
	P = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(t) <= uint32(l0) {
		g = P
		goto b
	}
	h = base.I64_extend_i32_u(t) - base.I64_extend_i32_u(l0)
	goto c
i:
	N = *(*int32)(unsafe.Add(a, _consts[116]))
	O = *(*int32)(unsafe.Add(a, uint32(N+i*12)+8))
	s = O << 13
	goto j
h:
	K = *(*int32)(unsafe.Add(a, _consts[116]))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K+i*12))))
	h = base.I64_extend_i32_u(L)
	goto c
k:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if uint32(f) < uint32(z) {
		g = u
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b != 0 {
		goto n
	}
	return base.B2i32(z == 0)
d:
	if uint32(l) < 80 {
		c = j
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(v+d)+19)))
	if y&224 != 160 {
		c = j
		goto a
	}
	D = base.I64_extend_i32_u(y & 31)
	al = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	c = base.B2i32(uint64(al) <= uint64(int64(1)<<(uint(D)%64))) & base.B2i32(uint64(int64(20)<<(uint(D)%64)) <= uint64(base.I64_extend_i32_u(l)))
	goto a
m:
	Z = *(*int32)(unsafe.Add(a, _consts[116]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+k*12)+8))
	l = aa << 13
	goto d
l:
	X = *(*int32)(unsafe.Add(a, _consts[116]))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X+k*12))))
	l = Y
	goto d
n:
	if uint32(f) < 9 {
		goto o
	}
	o = base.I64_extend_i32_u(f) * 9
p:
	if b != l0+16 {
		goto q
	}
	return base.B2i32(uint64(o+16) <= uint64(h))
o:
	o = base.I64_extend_i32_u(f<<3+8) & 65528
	goto p
q:
	ab = base.B2i32(b < 1)
	if b < 1 {
		goto e
	}
	A = int32(uint32(b) >> 5)
	am = *(*int64)(unsafe.Add(a, uint32(q+A&67108608+A&224)))
	if int64(uint64(am)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto e
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[115]))
	n = int32(uint32(b) >> 13)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+n))))
	switch ae + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		B = ac
	}
t:
	p = base.I64_extend_i32_u(B)
f:
	g = base.B2i32(o <= p)
	goto b
e:
	E = -1
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(C) <= uint32(b) {
		goto u
	}
	F = base.I64_extend_i32_u(C) - base.I64_extend_i32_s(b)
v:
	if b < 1 {
		goto w
	}
	G = F
x:
	p = G
	goto f
s:
	ah = *(*int32)(unsafe.Add(a, _consts[116]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+n*12)+8))
	B = ai << 13
	goto t
r:
	af = *(*int32)(unsafe.Add(a, _consts[116]))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af+n*12))))
	p = base.I64_extend_i32_u(ag)
	goto f
u:
	F = E
	goto v
w:
	G = E
	goto x
}
func Fn2534(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, h, i, y, d, z, A, B, C, D, j, E, k, F, e, l int32
	var n, o, b, G, p, H, I, f, J, K, L, N, O, q, r, s int32
	var P, c, t, Q, u, v, w, g int64
	_ = G
	if !(1 <= l0) {
		return 0
	}
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	i = int32(uint32(l0) >> 5)
	P = *(*int64)(unsafe.Add(a, uint32(h+i&67108608+i&224)))
	if int64(uint64(P)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[115]))
	d = int32(uint32(l0) >> 13)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+d))))
	switch z + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		j = x
	}
h:
	c = base.I64_extend_i32_u(j)
a:
	if 16 <= c {
		goto i
	}
	return 0
b:
	return s
e:
	E = 0
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(k) <= uint32(l0) {
		s = E
		goto b
	}
	c = base.I64_extend_i32_u(k) - base.I64_extend_i32_u(l0)
	goto a
g:
	C = *(*int32)(unsafe.Add(a, _consts[116]))
	D = *(*int32)(unsafe.Add(a, uint32(C+d*12)+8))
	j = D << 13
	goto h
f:
	A = *(*int32)(unsafe.Add(a, _consts[116]))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A+d*12))))
	c = base.I64_extend_i32_u(B)
	goto a
i:
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	e = F + l0
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(l) < uint32(n) {
		goto j
	}
	o = n
k:
	t = base.I64_extend_i32_u(o) << 3
	b = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b != l0+16 {
		goto l
	}
	return base.B2i32(uint64(t+16) <= uint64(c))
j:
	o = l
	goto k
l:
	G = base.B2i32(b < 1)
	if b < 1 {
		goto c
	}
	p = int32(uint32(b) >> 5)
	Q = *(*int64)(unsafe.Add(a, uint32(h+p&67108608+p&224)))
	if int64(uint64(Q)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto c
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[115]))
	f = int32(uint32(b) >> 13)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+f))))
	switch J + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		q = H
	}
o:
	g = base.I64_extend_i32_u(q)
d:
	s = base.B2i32(t <= g)
	goto b
c:
	u = -1
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(r) <= uint32(b) {
		goto p
	}
	v = base.I64_extend_i32_u(r) - base.I64_extend_i32_s(b)
q:
	if b < 1 {
		goto r
	}
	w = v
s:
	g = w
	goto d
n:
	N = *(*int32)(unsafe.Add(a, _consts[116]))
	O = *(*int32)(unsafe.Add(a, uint32(N+f*12)+8))
	q = O << 13
	goto o
m:
	K = *(*int32)(unsafe.Add(a, _consts[116]))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K+f*12))))
	g = base.I64_extend_i32_u(L)
	goto d
p:
	v = u
	goto q
r:
	w = u
	goto s
}
func Fn2547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, l, n, o, T, U, V, W, X, p, q, r, Y, Z, aa, ab int32
	var s, t, ac, h, ad, ae, af, ag, ah, u, ai, v, aj, i, w, x int32
	var y, c, ak, z, al, am, j, an, ao, ap, aq, ar, A, B, C, d int32
	var e, as, D, E, F, at, au, f, av, G, H, I, aw, ax, b int32
	var ay, J, az, aA, K, aB, aC, g, L, aD, N, O, P, k, aE, Q int64
	var aF, aG, R, aH int64
	_ = ak
	switch l1 + -5 {
	case 0, 1, 4, 6, 7, 10, 23, 24, 25, 26, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		goto i
	case 2:
		goto j
	default:
		b = 0
	case 27:
		goto k
	case 67:
		goto l
	}
a:
	return b
i:
	f = 1
	if l0 < f {
		b = f
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	G = int32(uint32(l0) >> 5)
	H = av + G&67108608 + G&224
	aG = *(*int64)(unsafe.Add(a, uint32(H)))
	I = int32(uint32(l0) >> 4)
	R = int64(1) << (uint(base.I64_extend_i32_u(I)) % 64)
	if aG&R == 0 {
		b = f
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if aH&R == 0 {
		b = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[10]))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+I))))
	b = base.B2i32(ax != l1&255)
	goto a
k:
	e = 1
	if l0 < e {
		b = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[4]))
	D = int32(uint32(l0) >> 5)
	E = as + D&67108608 + D&224
	aE = *(*int64)(unsafe.Add(a, uint32(E)))
	F = int32(uint32(l0) >> 4)
	Q = int64(1) << (uint(base.I64_extend_i32_u(F)) % 64)
	if aE&Q == 0 {
		b = e
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if aF&Q == 0 {
		b = e
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+F))))
	return base.B2i32(au != 32)
l:
	if l0 < 1 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	p = int32(uint32(l0) >> 5)
	q = X + p&67108608 + p&224
	aA = *(*int64)(unsafe.Add(a, uint32(q)))
	r = int32(uint32(l0) >> 4)
	K = int64(1) << (uint(base.I64_extend_i32_u(r)) % 64)
	if aA&K == 0 {
		goto b
	}
	aB = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if aB&K == 0 {
		goto b
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+r))))
	if aa == 72 {
		b = Y
		goto a
	}
b:
	if 1 <= l0 {
		goto m
	}
	d = 0
c:
	return d
j:
	if l0 < 1 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	l = int32(uint32(l0) >> 5)
	n = S + l&67108608 + l&224
	ay = *(*int64)(unsafe.Add(a, uint32(n)))
	o = int32(uint32(l0) >> 4)
	J = int64(1) << (uint(base.I64_extend_i32_u(o)) % 64)
	if ay&J == 0 {
		goto d
	}
	az = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if az&J == 0 {
		goto d
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+o))))
	if V == 7 {
		b = T
		goto a
	}
d:
	W = Fn2533(m, l0)
	a = m.M
	return W
m:
	ab = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = int32(uint32(l0) >> 5)
	aC = *(*int64)(unsafe.Add(a, uint32(s+t&67108608+t&224)))
	if int64(uint64(aC)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, _consts[115]))
	h = int32(uint32(l0) >> 13)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+h))))
	switch ad + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		u = ab
	}
q:
	g = base.I64_extend_i32_u(u)
e:
	if 16 <= g {
		goto r
	}
	d = 0
	goto c
f:
	d = C
	goto c
n:
	ai = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(v) <= uint32(l0) {
		C = ai
		goto f
	}
	g = base.I64_extend_i32_u(v) - base.I64_extend_i32_u(l0)
	goto e
p:
	ag = *(*int32)(unsafe.Add(a, _consts[116]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+h*12)+8))
	u = ah << 13
	goto q
o:
	ae = *(*int32)(unsafe.Add(a, _consts[116]))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae+h*12))))
	g = base.I64_extend_i32_u(af)
	goto e
r:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	i = aj + l0
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(w) < uint32(x) {
		goto s
	}
	y = x
t:
	L = base.I64_extend_i32_u(y) << 3
	c = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if c != l0+16 {
		goto u
	}
	d = base.B2i32(uint64(L+16) <= uint64(g))
	goto c
s:
	y = w
	goto t
u:
	ak = base.B2i32(c < 1)
	if c < 1 {
		goto g
	}
	z = int32(uint32(c) >> 5)
	aD = *(*int64)(unsafe.Add(a, uint32(s+z&67108608+z&224)))
	if int64(uint64(aD)>>(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&1 == 0 {
		goto g
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[115]))
	j = int32(uint32(c) >> 13)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+j))))
	switch an + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		A = al
	}
x:
	k = base.I64_extend_i32_u(A)
h:
	C = base.B2i32(L <= k)
	goto f
g:
	N = -1
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(B) <= uint32(c) {
		goto y
	}
	O = base.I64_extend_i32_u(B) - base.I64_extend_i32_s(c)
z:
	if c < 1 {
		goto A
	}
	P = O
B:
	k = P
	goto h
w:
	aq = *(*int32)(unsafe.Add(a, _consts[116]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+j*12)+8))
	A = ar << 13
	goto x
v:
	ao = *(*int32)(unsafe.Add(a, _consts[116]))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao+j*12))))
	k = base.I64_extend_i32_u(ap)
	goto h
y:
	O = N
	goto z
A:
	P = N
	goto B
}
func Fn2555(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, e, p, ab, B, ac, ad, ae, f, C, q, r, h, i, s, D int32
	var l, E, af, j, t, g, ag, F, G, H, I, J, K, L, N, ah int32
	var u, O, ai, aj, b, v, P, w, ak, al, x, Q, n, am, y int32
	var an, c, ao, R, z, S, T, U, V, W, ap, X, aq, ar int64
	var Y, as, d, o, A, k, Z float64
	aa = m.G0
	e = aa - 16
	m.G0 = e
	p = 1
	if l0 < p {
		y = p
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	B = int32(uint32(l0) >> 5)
	an = *(*int64)(unsafe.Add(a, uint32(ab+B&67108608+B&224)))
	if int64(uint64(an)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		y = p
		goto b
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[206]))
	ae = *(*int32)(unsafe.Add(a, _consts[207]))
	if ae != 0 {
		goto h
	}
	f = ac
i:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	q = C + l0
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(r) <= uint32(f) {
		n = f
		goto j
	}
	h = l0 + f<<4 + C + 16
	i = f
	s = f
k:
	c = *(*int64)(unsafe.Add(a, uint32(h+-8)))
	if 18444492273895866367 < uint64(c) {
		goto l
	}
	Y = base.F64_reinterpret_i64(c)
	l = 1
	o = Y
	A = Y
c:
	E = base.I32_trunc_sat_f64_s(A)
	if E < 1 {
		j = l
		k = o
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(E) < uint32(af) {
		goto m
	}
	j = l
	k = o
d:
	t = 1
	if uint32(j) < 3 {
		b = t
		goto a
	}
	if j != 4 {
		Z = k
		goto n
	}
	if base.F64_lt(k, float64(2.251799813685248e+15)) != 0 {
		b = t
		goto a
	}
	Z = base.F64_add(k, float64(-2.251799813685248e+15))
n:
	g = base.I32_trunc_sat_f64_s(Z)
	if g == 0 {
		b = t
		goto a
	}
	if g < 1 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ag) <= uint32(g) {
		goto e
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[208]))
	if G == F {
		b = F
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[209]))
	J = G + -1
	z = base.I64_extend_i32_u(g)<<8 | base.I64_extend_i32_u(j&255) | int64(-9223372036854775807-1)
	S = 33
	T = (int64(uint64(z)>>(uint(S)%64)) ^ z) * -49064778989728563
	K = J & base.I32_wrap_i64(int64(uint64(T)>>(uint(S)%64))^T)
	U = *(*int64)(unsafe.Add(a, uint32(I+K<<3)))
	if U == 0 {
		b = H
		goto a
	}
	L = K
	V = U
o:
	if V != z {
		goto p
	}
	v = 1
f:
	if v == 0 {
		x = i
		goto q
	}
m:
	if s == i {
		goto r
	}
	P = 4
	w = q + 8 + i<<(uint(P)%32)
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(w))) = c
	al = *(*int32)(unsafe.Add(a, uint32(h+P)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = al
r:
	x = i + 1
q:
	Q = s + 1
	if r != Q {
		h = h + 16
		i = x
		s = Q
		goto k
	}
	n = x
j:
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	am = *(*int32)(unsafe.Add(a, _consts[207]))
	if am != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[206])) = n
s:
	y = base.B2i32(n != r)
b:
	m.G0 = e + 16
	return y
h:
	f = ad
	goto i
l:
	if c&4398046511104 == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	ao = *(*int64)(unsafe.Add(a, uint32(e)+8))
	as = *(*float64)(unsafe.Add(a, uint32(e)))
	d = as
	R = ao
u:
	D = base.I32_wrap_i64(R)
	if D == 4 {
		goto v
	}
	l = D
	o = d
	A = d
	goto c
t:
	d = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	R = int64(uint64(c)>>43) & 255
	goto u
v:
	if base.F64_lt(d, float64(2.251799813685248e+15)) != 0 {
		j = 4
		k = d
		goto d
	}
	l = 4
	o = d
	A = base.F64_add(d, float64(-2.251799813685248e+15))
	goto c
a:
	v = b
	goto f
e:
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	u = ah + int32(uint32(g)>>5)&134217696
	ap = *(*int64)(unsafe.Add(a, uint32(u)))
	O = int32(uint32(g) >> 4)
	X = int64(1) << (uint(base.I64_extend_i32_u(O)) % 64)
	if ap&X == 0 {
		b = 0
		goto a
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[207]))
	if aj == ai {
		goto g
	}
	aq = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(aq&X == 0) == 0 {
		goto g
	}
	v = 1
	goto f
p:
	N = (L + 1) & J
	W = *(*int64)(unsafe.Add(a, uint32(I+N<<3)))
	if base.B2i32(W == 0) == 0 {
		L = N
		V = W
		goto o
	}
	b = H
	goto a
g:
	ar = *(*int64)(unsafe.Add(a, uint32(u)+8))
	b = base.I32_wrap_i64(int64(uint64(ar)>>(uint(base.I64_extend_i32_u(O&63))%64))) & 1
	goto a
}
func Fn2578(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, L, N, O, P, d, c, o, Q, p, f, q, r, s, g int32
	var t, R, h, S, u, v, T, U, w, V, x, y, W, X, Y, z int32
	var A, Z, i, aa, ab, ac, j, ad, ae, B, af, ag, ah, ai, C, aj int32
	var D, E, ak, al int32
	var b float64
	var k, F, G, H, I, e, J, am, K, an, ao, ap, aq, ar int64
	_ = O
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = l + l0
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	N = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(l1) < uint32(N) {
		d = l
		goto h
	}
	O = Fn2577(m, l0, l1+1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	d = P
h:
	if uint32(l1) < uint32(L) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d+l0))) = l1 + 1
i:
	c = *(*int32)(unsafe.Add(a, uint32(d+l0)+4))
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	F = k + -1
	if 3 < uint64(F) {
		goto c
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto j
	}
	G = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(G) {
		goto k
	}
	H = G
l:
	g = d
	e = H
e:
	t = l1 << 3
	if e == 0 {
		goto m
	}
	J = e
n:
	*(*int64)(unsafe.Add(a, uint32(g+c+t))) = J
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto b
	}
	if c == l0+16 {
		goto o
	}
	R = 0
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	if h == R {
		goto a
	}
	if c&15 != 0 {
		goto d
	}
	if uint32(c) < uint32(h) {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	u = int32(uint32(c) >> 5)
	v = S + u&134217472 + u&224
	am = *(*int64)(unsafe.Add(a, uint32(v)))
	K = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(c)>>4))) % 64)
	if am&K == 0 {
		goto d
	}
	an = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if an&K != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(c+t)>>9)))) = uint8(U)
p:
	return
c:
	g = d
	e = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto e
j:
	if base.F64_ge(b, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto c
	}
q:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	r = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
	s = d
r:
	g = s
	e = base.I64_extend_i32_u(r) | -2212217395085312
	goto e
k:
	H = 9221120237041090560
	goto l
f:
	o = Fn2481(m, 0, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	f = o + p
	I = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f))) = base.F64_lt(b, float64(0))
	if uint64(I) < 4294967296 {
		goto t
	}
	q = 2
u:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	r = o
	s = p
	goto r
s:
	return
t:
	q = 1
	goto u
m:
	J = -2243003720663040
	goto n
b:
	return
o:
	ai = 0
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if C == ai {
		goto b
	}
	if uint32(l0) < uint32(C) {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	D = int32(uint32(l0) >> 5)
	E = aj + D&134217472 + D&224
	aq = *(*int64)(unsafe.Add(a, uint32(E)))
	ar = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if aq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&(ar^-1) == 0 {
		goto b
	}
v:
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(l0)>>9)))) = uint8(al)
	goto b
a:
	goto p
d:
	if l0 == 0 {
		goto a
	}
	w = int32(uint32(l0) >> 4)
	if uint32(l0) < uint32(h) {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	x = int32(uint32(l0) >> 5)
	y = V + x&134217472 + x&224
	ao = *(*int64)(unsafe.Add(a, uint32(y)))
	ap = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if ao&(int64(1)<<(uint(base.I64_extend_i32_u(w))%64))&(ap^-1) == 0 {
		goto x
	}
w:
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(l0)>>9)))) = uint8(X)
x:
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = Y + w
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if A == 72 {
		goto a
	}
	if A == 246 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[115]))
	i = int32(uint32(l0) >> 13)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+i))))
	switch aa + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		goto a
	}
g:
	ah = 72
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ah)
	goto a
z:
	if l0&8191 != 0 {
		goto a
	}
	goto g
y:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[116]))
	j = ac + i*12
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if ad&8 == ab {
		B = i
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	B = ae
A:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	ag = base.I32_rem_u_s(l0-B<<13, af)
	if ag == 0 {
		goto g
	}
	goto a
	goto a
}
func Fn2586(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, f, d, K, L, N, c, l, O, P, g, n, o, p, q, r int32
	var Q, h, R, s, t, S, T, u, U, v, w, V, W, X, x, y int32
	var Y, i, Z, aa, ab, j, ac, ad, z, ae, af, ag, ah, A, ai, B int32
	var C, aj, ak int32
	var b float64
	var k, D, E, F, G, e, H, al, I, am, an, ao, ap, aq int64
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	f = J + l1
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(K) <= uint32(d) {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = L
i:
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	D = k + -1
	if 3 < uint64(D) {
		goto c
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto j
	}
	E = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(E) {
		goto k
	}
	F = E
l:
	e = F
e:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	q = d + 1
	*(*int32)(unsafe.Add(a, uint32(p+l1))) = q
	r = d << 3
	if e == 0 {
		goto m
	}
	H = e
n:
	*(*int64)(unsafe.Add(a, uint32(p+c+r))) = H
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto b
	}
	if c == l1+16 {
		goto o
	}
	Q = 0
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	if h == Q {
		goto a
	}
	if c&15 != 0 {
		goto d
	}
	if uint32(c) < uint32(h) {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	s = int32(uint32(c) >> 5)
	t = R + s&134217472 + s&224
	al = *(*int64)(unsafe.Add(a, uint32(t)))
	I = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(c)>>4))) % 64)
	if al&I == 0 {
		goto d
	}
	am = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if am&I != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(c+r)>>9)))) = uint8(T)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(q)
	return
h:
	N = Fn2577(m, l1, d+1)
	a = m.M
	c = N
	goto i
c:
	e = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto e
j:
	if base.F64_ge(b, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto c
	}
p:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	o = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
q:
	e = base.I64_extend_i32_u(o) | -2212217395085312
	goto e
k:
	F = 9221120237041090560
	goto l
f:
	l = Fn2481(m, 0, 4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	g = l + P
	G = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g))) = base.F64_lt(b, float64(0))
	if uint64(G) < 4294967296 {
		goto s
	}
	n = 2
t:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	o = l
	goto q
r:
	return
s:
	n = 1
	goto t
m:
	H = -2243003720663040
	goto n
o:
	ah = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if A == ah {
		goto b
	}
	if uint32(l1) < uint32(A) {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	B = int32(uint32(l1) >> 5)
	C = ai + B&134217472 + B&224
	ap = *(*int64)(unsafe.Add(a, uint32(C)))
	aq = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if ap&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aq^-1) == 0 {
		goto b
	}
u:
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(l1)>>9)))) = uint8(ak)
	goto b
a:
	goto b
d:
	if l1 == 0 {
		goto a
	}
	u = int32(uint32(l1) >> 4)
	if uint32(l1) < uint32(h) {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	v = int32(uint32(l1) >> 5)
	w = U + v&134217472 + v&224
	an = *(*int64)(unsafe.Add(a, uint32(w)))
	ao = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if an&(int64(1)<<(uint(base.I64_extend_i32_u(u))%64))&(ao^-1) == 0 {
		goto w
	}
v:
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(l1)>>9)))) = uint8(W)
w:
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	x = X + u
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if y == 72 {
		goto a
	}
	if y == 246 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[115]))
	i = int32(uint32(l1) >> 13)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+i))))
	switch Z + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		goto a
	}
g:
	ag = 72
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ag)
	goto a
y:
	if l1&8191 != 0 {
		goto a
	}
	goto g
x:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[116]))
	j = ab + i*12
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if ac&8 == aa {
		z = i
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = ad
z:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	af = base.I32_rem_u_s(l1-z<<13, ae)
	if af == 0 {
		goto g
	}
	goto a
	goto a
}
func Fn2599(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var ai, g, B, aj, ak, al, o, am, an, C, ao, ap, D, E, aq, ar int32
	var as, p, at, d, F, G, au, b, e, av, aw, ax, q, ay, H, r int32
	var h, az, aA, I, aB, aC, aD, aE, J, K, s, i, aF, aG, aH, L int32
	var aI, c, f, aJ, aK, aL, t, aM, N, u, j, aN, aO, O, aP, aQ int32
	var aR, aS, k, aT, aU, P int32
	var aV, aW, aX, Q, v, aY, aZ, R, S, w, T, x, U, V, l, W int64
	var X, Y, a0, a1, a2, Z, y, a3, a4, aa, ab, z, ac, A, ad, ae int64
	var n, af, ag, ah, a5 int64
	_, _, _, _, _, _, _, _ = ak, ar, aw, aB, aE, aK, aP, aS
	ai = m.G0
	g = ai - 32
	m.G0 = g
	if base.F64_eq(l1, l1) != 0 {
		goto i
	}
	B = Fn2481(m, 0, 195)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(B)
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	o = B + al
	*(*int32)(unsafe.Add(a, uint32(o))) = 3
	am = int32(*(*uint16)(unsafe.Add(a, _consts[210])))
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(am)
	an = int32(*(*uint8)(unsafe.Add(a, _consts[211])))
	*(*uint8)(unsafe.Add(a, uint32(o)+6)) = uint8(an)
a:
	m.G0 = g + 32
	return
i:
	if base.F64_ne(l1, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto j
	}
	C = Fn2481(m, 0, 195)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(C)
		ap = *(*int32)(unsafe.Add(a, _consts[0]))
		D = C + ap
		*(*int64)(unsafe.Add(a, uint32(D)+4)) = 8751735898823355977
		*(*int32)(unsafe.Add(a, uint32(D))) = 8
		goto a
	}
c:
	return
j:
	if base.F64_ne(l1, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto k
	}
	E = Fn2481(m, 0, 195)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(E)
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	p = E + as
	*(*int32)(unsafe.Add(a, uint32(p))) = 9
	aV = *(*int64)(unsafe.Add(a, _consts[212]))
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = aV
	at = int32(*(*uint8)(unsafe.Add(a, _consts[213])))
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(at)
	goto a
k:
	d = Fn2598(m, g, l1)
	a = m.M
	F = d + 4
	if uint32(F) < 8193 {
		goto l
	}
	G = 195
	au = m.G0
	b = au - 32
	m.G0 = b
	e = F
d:
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	if av != 0 {
		goto m
	}
	Fn2505(m)
	a = m.M
	goto d
b:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	P = aU + k
	*(*int32)(unsafe.Add(a, uint32(P))) = d
	if d == aT {
		goto n
	}
	base.MemoryCopy(m, P+4, g, d)
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	goto a
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+11)>>3))+uint32(_consts[89]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[7]))))
	s = J * 12
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	if uint32(aF) <= uint32(i) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8]))) = i + K
	aG = *(*int32)(unsafe.Add(a, _consts[10]))
	aH = 195
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(i)>>4)))) = uint8(aH)
	k = i
	goto b
p:
	k = I
	goto b
q:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aC
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	a0 = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(a0) >> 20)
	aD = *(*int32)(unsafe.Add(a, _consts[92]))
	aE = Fn2475(m, aD, 16784746, b)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 32
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))) = h + H
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(h)>>4)))) = uint8(G)
	I = h
	goto e
m:
	aw = 0
	aW = *(*int64)(unsafe.Add(a, _consts[93]))
	aX = *(*int64)(unsafe.Add(a, _consts[94]))
	Q = aW + aX
	v = int64(*(*uint32)(unsafe.Add(a, _consts[95])))
	aY = *(*int64)(unsafe.Add(a, _consts[96]))
	if aY < 51 {
		x = v
		goto s
	}
	aZ = *(*int64)(unsafe.Add(a, _consts[97]))
	R = aZ << 1
	S = 134217728
	if R < S {
		goto t
	}
	w = S
u:
	if v < w {
		goto v
	}
	T = v
w:
	x = T
s:
	U = 134217728
	V = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	if uint64(V) < uint64(U) {
		goto x
	}
	l = 0
y:
	W = 1048576
	if uint64(W) < uint64(l) {
		goto z
	}
	X = W
A:
	if uint64(l) < uint64(x) {
		goto B
	}
	Y = x
C:
	if Q < Y {
		goto D
	}
	*(*int64)(unsafe.Add(a, _consts[93])) = 0
	Fn2524(m, Q)
	a = m.M
D:
	if uint32(e) < 8193 {
		goto E
	}
	ax = Fn2525(m, e, G)
	a = m.M
	I = ax
	goto e
t:
	w = R
	goto u
v:
	T = w
	goto w
x:
	l = int64(uint64(U-V) >> 2)
	goto y
z:
	X = l
	goto A
B:
	Y = X
	goto C
E:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[89]))))
	ay = Fn2523(m, q)
	a = m.M
	if ay == 0 {
		goto q
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[7]))))
	r = q * 12
	h = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	az = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	if uint32(az) <= uint32(h) {
		e = H
		goto d
	}
	goto r
o:
	L = 195
	aI = m.G0
	c = aI - 32
	m.G0 = c
	f = K
f:
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	if aJ != 0 {
		goto F
	}
	Fn2505(m)
	a = m.M
	goto f
G:
	k = O
	goto b
H:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aQ
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	a5 = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(a5) >> 20)
	aR = *(*int32)(unsafe.Add(a, _consts[92]))
	aS = Fn2475(m, aR, 16784746, c)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = c + 32
	goto G
h:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8]))) = j + N
	aO = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(j)>>4)))) = uint8(L)
	O = j
	goto g
F:
	aK = 0
	a1 = *(*int64)(unsafe.Add(a, _consts[93]))
	a2 = *(*int64)(unsafe.Add(a, _consts[94]))
	Z = a1 + a2
	y = int64(*(*uint32)(unsafe.Add(a, _consts[95])))
	a3 = *(*int64)(unsafe.Add(a, _consts[96]))
	if a3 < 51 {
		A = y
		goto I
	}
	a4 = *(*int64)(unsafe.Add(a, _consts[97]))
	aa = a4 << 1
	ab = 134217728
	if aa < ab {
		goto J
	}
	z = ab
K:
	if y < z {
		goto L
	}
	ac = y
M:
	A = ac
I:
	ad = 134217728
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	if uint64(ae) < uint64(ad) {
		goto N
	}
	n = 0
O:
	af = 1048576
	if uint64(af) < uint64(n) {
		goto P
	}
	ag = af
Q:
	if uint64(n) < uint64(A) {
		goto R
	}
	ah = A
S:
	if Z < ah {
		goto T
	}
	*(*int64)(unsafe.Add(a, _consts[93])) = 0
	Fn2524(m, Z)
	a = m.M
T:
	if uint32(f) < 8193 {
		goto U
	}
	aL = Fn2525(m, f, L)
	a = m.M
	O = aL
	goto g
J:
	z = aa
	goto K
L:
	ac = z
	goto M
N:
	n = int64(uint64(ad-ae) >> 2)
	goto O
P:
	ag = n
	goto Q
R:
	ah = ag
	goto S
U:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[89]))))
	aM = Fn2523(m, t)
	a = m.M
	if aM == 0 {
		goto H
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[7]))))
	u = t * 12
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	if uint32(aN) <= uint32(j) {
		f = N
		goto f
	}
	goto h
	goto h
}
func Fn2617(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aI, c, aJ, aK, b, aL, aM, H, d, aN, aO, I, aP, J, K, aQ int32
	var L, N, aR, aS, aT, O, aU, aV, q, aW, aX, aY, r, aZ, a0, P int32
	var a1, a2, a3, a4, e, Q, a5, a6, a7, n, j, R, h, S, k, T int32
	var i, s, o, l, a8, U, a9, ba, bb, t, u, v, V, w, bc, W int32
	var X, bd, Y, Z, aa, ab, be, bf, x, bg, ac, ad, ae, f, bh, af int32
	var ag, bi, ah, ai, bj, bk, bl, aj, bm, bn, y, bo, bp, bq, z, br int32
	var bs, ak, bt, bu, bv, bw, bx, by, al, am, bz, an, ao, bA, bB, bC int32
	var ap, aq, bD, A, bE, bF, bG, B, bH, bI, ar, bJ, bK, bL, C, bM int32
	var as, at, au, g, bN, av, aw, bO, ax, ay, bP, bQ, bR, az, bS, bT int32
	var D, bU, bV, bW, E, bX, bY, aA, bZ, b0, b1, b2, b3, b4, aB, aC int32
	var b5, aD, aE, b6, b7, b8, aF, aG, b9, F, ca, cb, cc, G, cd, ce int32
	var aH, cf, cg, ch, ci, p, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC int64
	var cD float64
	_, _, _, _ = a4, a5, be, ck
	aI = m.G0
	c = aI - 48
	m.G0 = c
	cl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if cl != 32 {
		goto n
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	cD = *(*float64)(unsafe.Add(a, uint32(l0)))
	b = base.I32_trunc_sat_f64_u(cD)
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(aK+b)+34)) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aM+b)+32)))
	if H == aJ {
		goto o
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cn
	d = Fn2615(m, l1, c+32, base.B2i32(H == 2))
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto f
	}
	aO = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	co = *(*int64)(unsafe.Add(a, uint32(I+b)))
	*(*int64)(unsafe.Add(a, uint32(d+I)+16)) = co
	if d == aO {
		goto c
	}
	aP = 0
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	if J == aP {
		goto c
	}
	K = int32(uint32(d) >> 4)
	if uint32(d) < uint32(J) {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
	L = int32(uint32(d) >> 5)
	N = aQ + L&134217472 + L&224
	cp = *(*int64)(unsafe.Add(a, uint32(N)))
	cq = *(*int64)(unsafe.Add(a, uint32(N)+16))
	if cp&(int64(1)<<(uint(base.I64_extend_i32_u(K))%64))&(cq^-1) == 0 {
		goto q
	}
p:
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(d)>>9)))) = uint8(aS)
q:
	aT = *(*int32)(unsafe.Add(a, _consts[10]))
	O = aT + K
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	switch aU + -246 {
	case 0, 2:
		goto c
	default:
	}
	aV = *(*int32)(unsafe.Add(a, _consts[115]))
	q = int32(uint32(d) >> 13)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+q))))
	switch aW + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
c:
	if d == 0 {
		goto g
	}
	a4 = 0
	e = *(*int32)(unsafe.Add(a, _consts[162]))
	Q = *(*int32)(unsafe.Add(a, _consts[163]))
	if e == Q {
		goto t
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[165]))
	a7 = *(*int32)(unsafe.Add(a, _consts[164]))
	Y = e
	Z = Q
	aa = a6
	ab = a7
u:
	*(*int32)(unsafe.Add(a, uint32(ab+(Z+-1)&(Y+aa)<<2))) = d
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = bf + 1
g:
	m.G0 = c + 48
	return
n:
	ci = m.G0
	p = ci - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16784392
	*(*int32)(unsafe.Add(a, uint32(p))) = 16784570
	cj = *(*int32)(unsafe.Add(a, _consts[92]))
	ck = Fn2475(m, cj, 16784588, p)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cs
	x = Fn2615(m, l1, c+16, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = ac + b
	ae = 12
	f = *(*int32)(unsafe.Add(a, uint32(ad+ae)))
	if f != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = x
d:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bx+b+ae))) = x
	if b == bw {
		goto b
	}
	by = 0
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	if al == by {
		goto b
	}
	am = int32(uint32(b) >> 4)
	if uint32(b) < uint32(al) {
		goto w
	}
	bz = *(*int32)(unsafe.Add(a, _consts[4]))
	an = int32(uint32(b) >> 5)
	ao = bz + an&134217472 + an&224
	cv = *(*int64)(unsafe.Add(a, uint32(ao)))
	cw = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	if cv&(int64(1)<<(uint(base.I64_extend_i32_u(am))%64))&(cw^-1) == 0 {
		goto x
	}
w:
	bA = *(*int32)(unsafe.Add(a, _consts[5]))
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(bA+int32(uint32(b)>>9)))) = uint8(bB)
x:
	bC = *(*int32)(unsafe.Add(a, _consts[10]))
	ap = bC + am
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if aq == 32 {
		goto b
	}
	if aq == 246 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, _consts[115]))
	A = int32(uint32(b) >> 13)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+A))))
	switch bE + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
b:
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cy
	C = Fn2615(m, l1, c, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	at = as + b
	au = 20
	g = *(*int32)(unsafe.Add(a, uint32(at+au)))
	if g != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(at+16))) = C
e:
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b3+b+au))) = C
	if b == b2 {
		goto a
	}
	b4 = 0
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	if aB == b4 {
		goto a
	}
	aC = int32(uint32(b) >> 4)
	if uint32(b) < uint32(aB) {
		goto B
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[4]))
	aD = int32(uint32(b) >> 5)
	aE = b5 + aD&134217472 + aD&224
	cB = *(*int64)(unsafe.Add(a, uint32(aE)))
	cC = *(*int64)(unsafe.Add(a, uint32(aE)+16))
	if cB&(int64(1)<<(uint(base.I64_extend_i32_u(aC))%64))&(cC^-1) == 0 {
		goto C
	}
B:
	b6 = *(*int32)(unsafe.Add(a, _consts[5]))
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(b6+int32(uint32(b)>>9)))) = uint8(b7)
C:
	b8 = *(*int32)(unsafe.Add(a, _consts[10]))
	aF = b8 + aC
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if aG == 32 {
		goto a
	}
	if aG == 246 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[115]))
	F = int32(uint32(b) >> 13)
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9+F))))
	switch ca + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
a:
	goto g
f:
	return
h:
	a3 = 248
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(a3)
	goto c
s:
	if d&8191 != 0 {
		goto c
	}
	goto h
r:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[116]))
	r = aY + q*12
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if aZ&8 == aX {
		P = q
		goto F
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	P = a0
F:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	a2 = base.I32_rem_u_s(d-P<<13, a1)
	if a2 == 0 {
		goto h
	}
	goto c
G:
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if e != 0 {
		goto H
	}
	n = 64
I:
	j = Fn903(m, n<<2)
	a = m.M
	if j == 0 {
		goto G
	}
	R = 0
	h = *(*int32)(unsafe.Add(a, _consts[164]))
	if e == R {
		goto i
	}
	S = e & 3
	k = e + -1
	T = *(*int32)(unsafe.Add(a, _consts[165]))
	if uint32(e) < 4 {
		u = R
		goto J
	}
	i = j
	s = 0
K:
	o = T + s
	l = 2
	a8 = *(*int32)(unsafe.Add(a, uint32(h+o&k<<(uint(l)%32))))
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	U = 4
	a9 = *(*int32)(unsafe.Add(a, uint32(h+(o+1)&k<<(uint(l)%32))))
	*(*int32)(unsafe.Add(a, uint32(i+U))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h+(o+l)&k<<(uint(l)%32))))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(h+(o+3)&k<<(uint(l)%32))))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bb
	t = s + U
	if e&-4 != t {
		i = i + 16
		s = t
		goto K
	}
	if S == 0 {
		goto i
	}
	u = t
J:
	v = u + T
	V = S
	w = j + u<<2
L:
	bc = *(*int32)(unsafe.Add(a, uint32(h+v&k<<2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bc
	W = V + -1
	if W != 0 {
		v = v + 1
		V = W
		w = w + 4
		goto L
	}
i:
	Fn905(m, h)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, _consts[163])) = n
	*(*int32)(unsafe.Add(a, _consts[164])) = j
	*(*int32)(unsafe.Add(a, _consts[165])) = X
	bd = *(*int32)(unsafe.Add(a, _consts[162]))
	Y = bd
	Z = n
	aa = X
	ab = j
	goto u
H:
	n = e << 1
	goto I
v:
	*(*int32)(unsafe.Add(a, uint32(ac+f)+24)) = x
	bh = 0
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	if af == bh {
		goto d
	}
	ag = int32(uint32(f) >> 4)
	if uint32(f) < uint32(af) {
		goto M
	}
	bi = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = int32(uint32(f) >> 5)
	ai = bi + ah&134217472 + ah&224
	ct = *(*int64)(unsafe.Add(a, uint32(ai)))
	cu = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if ct&(int64(1)<<(uint(base.I64_extend_i32_u(ag))%64))&(cu^-1) == 0 {
		goto N
	}
M:
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(bj+int32(uint32(f)>>9)))) = uint8(bk)
N:
	bl = *(*int32)(unsafe.Add(a, _consts[10]))
	aj = bl + ag
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	switch bm + -246 {
	case 0, 2:
		goto d
	default:
	}
	bn = *(*int32)(unsafe.Add(a, _consts[115]))
	y = int32(uint32(f) >> 13)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn+y))))
	switch bo + -1 {
	case 0:
		goto O
	case 1:
		goto P
	default:
		goto d
	}
j:
	bv = 248
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bv)
	goto d
P:
	if f&8191 != 0 {
		goto d
	}
	goto j
O:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[116]))
	z = bq + y*12
	br = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if br&8 == bp {
		ak = y
		goto Q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ak = bs
Q:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	bu = base.I32_rem_u_s(f-ak<<13, bt)
	if bu == 0 {
		goto j
	}
	goto d
k:
	bL = 32
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bL)
	goto b
z:
	if b&8191 != 0 {
		goto b
	}
	goto k
y:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[116]))
	B = bG + A*12
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if bH&8 == bF {
		ar = A
		goto R
	}
	bI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ar = bI
R:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	bK = base.I32_rem_u_s(b-ar<<13, bJ)
	if bK == 0 {
		goto k
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(as+g)+24)) = C
	bN = 0
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	if av == bN {
		goto e
	}
	aw = int32(uint32(g) >> 4)
	if uint32(g) < uint32(av) {
		goto S
	}
	bO = *(*int32)(unsafe.Add(a, _consts[4]))
	ax = int32(uint32(g) >> 5)
	ay = bO + ax&134217472 + ax&224
	cz = *(*int64)(unsafe.Add(a, uint32(ay)))
	cA = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	if cz&(int64(1)<<(uint(base.I64_extend_i32_u(aw))%64))&(cA^-1) == 0 {
		goto T
	}
S:
	bP = *(*int32)(unsafe.Add(a, _consts[5]))
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(bP+int32(uint32(g)>>9)))) = uint8(bQ)
T:
	bR = *(*int32)(unsafe.Add(a, _consts[10]))
	az = bR + aw
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	switch bS + -246 {
	case 0, 2:
		goto e
	default:
	}
	bT = *(*int32)(unsafe.Add(a, _consts[115]))
	D = int32(uint32(g) >> 13)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+D))))
	switch bU + -1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
		goto e
	}
l:
	b1 = 248
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(b1)
	goto e
V:
	if g&8191 != 0 {
		goto e
	}
	goto l
U:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[116]))
	E = bW + D*12
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if bX&8 == bV {
		aA = D
		goto W
	}
	bY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aA = bY
W:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	b0 = base.I32_rem_u_s(g-aA<<13, bZ)
	if b0 == 0 {
		goto l
	}
	goto e
m:
	ch = 32
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(ch)
	goto a
E:
	if b&8191 != 0 {
		goto a
	}
	goto m
D:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[116]))
	G = cc + F*12
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if cd&8 == cb {
		aH = F
		goto X
	}
	ce = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aH = ce
X:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	cg = base.I32_rem_u_s(b-aH<<13, cf)
	if cg == 0 {
		goto m
	}
	goto a
	goto a
}
func Fn2622(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, i, b, j, c, k, d, e, l, n, o, p int32
	var q, r, s, t, u, v int64
	_ = o
	f = 0
	g = m.G0
	m.G0 = g - 16
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, _consts[214])) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = h
	q = *(*int64)(unsafe.Add(a, _consts[215]))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = q
	r = *(*int64)(unsafe.Add(a, _consts[216]))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = r
	i = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if b == f {
		goto a
	}
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	if c == j {
		goto a
	}
	if uint32(b) < uint32(c) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	d = int32(uint32(b) >> 5)
	e = k + d&134217472 + d&224
	s = *(*int64)(unsafe.Add(a, uint32(e)))
	t = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if s&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(t^-1) == 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l+int32(uint32(b)>>9)))) = uint8(n)
a:
	o = 0
	u = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, _consts[216])) = u
	v = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, _consts[215])) = v
	p = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[217])) = p
	Fn2504(m, 16784422)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2643(m *base.Module, l0 float64) float64 {
	var a, e, f, g, h int64
	var p, q, i, r int32
	var j, d, b, k, l, s, t, u, v, n, o, c, w float64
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
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(r&1048575+1072079006)<<32|h), float64(-1))
	k = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	l = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b, k)) & -4294967296)
	s = float64(1.4426950407214463)
	t = base.F64_mul(l, s)
	u = base.F64_convert_i32_s(int32(uint32(r)>>20) + i)
	v = base.F64_add(t, u)
	n = base.F64_div(b, base.F64_add(b, float64(2)))
	o = base.F64_mul(n, n)
	c = base.F64_mul(o, o)
	w = base.F64_add(base.F64_sub(base.F64_sub(b, l), k), base.F64_mul(n, base.F64_add(k, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(o, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))))
	return base.F64_add(v, base.F64_add(base.F64_add(t, base.F64_sub(u, v)), base.F64_add(base.F64_mul(w, s), base.F64_mul(base.F64_add(w, l), float64(1.6751713164886512e-10)))))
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
func Fn2644(m *base.Module, l0 float64) float64 {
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
func Fn2648(m *base.Module, l0 float64, l1 float64) float64 {
	var b, i, a, v, w, x, y, z, A, B, C, D, E, F, j, k int64
	var l, n, G, H, o, p, c, q, I, r, J int64
	var K, d, s, L, M, N, e, O, P, Q, R, t, f, g, S, T int32
	var u, U, V, h int32
	var W, X float64
	b = base.I64_reinterpret_f64(l1)
	i = b << 1
	if i == 0 {
		goto a
	}
	if base.F64_ne(l1, l1) != 0 {
		goto a
	}
	a = base.I64_reinterpret_f64(l0)
	K = 2047
	d = base.I32_wrap_i64(int64(uint64(a)>>52)) & K
	if d != K {
		goto f
	}
a:
	W = base.F64_mul(l0, l1)
	return base.F64_div(W, W)
f:
	v = a << 1
	if uint64(i) < uint64(v) {
		goto g
	}
	if v == i {
		goto h
	}
	X = l0
i:
	return X
g:
	s = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if d != 0 {
		goto j
	}
	L = 0
	w = a << 12
	if w < 0 {
		e = L
		goto k
	}
	x = w
	M = L
l:
	N = M + -1
	y = x << 1
	if -1 < y {
		x = y
		M = N
		goto l
	}
	e = N
k:
	z = a << (uint(base.I64_extend_i32_u(1-e)) % 64)
	if s != 0 {
		B = z
		O = e
		goto b
	}
	C = z
	P = e
m:
	D = b << 12
	if 0 <= D {
		goto n
	}
	t = 0
o:
	j = b << (uint(base.I64_extend_i32_u(1-t)) % 64)
	k = C
	f = P
	g = t
p:
	if f <= g {
		o = k
		u = f
		goto c
	}
	l = k
	S = f
q:
	n = l - j
	if n <= -1 {
		G = l
		goto d
	}
	if n != 0 {
		G = n
		goto d
	}
	return base.F64_mul(l0, float64(0))
h:
	X = base.F64_mul(l0, float64(0))
	goto i
b:
	j = b&4503599627370495 | 4503599627370496
	k = B
	f = O
	g = s
	goto p
j:
	A = a&4503599627370495 | 4503599627370496
	if s == 0 {
		C = A
		P = d
		goto m
	}
	B = A
	O = d
	goto b
n:
	E = D
	Q = 0
r:
	R = Q + -1
	F = E << 1
	if -1 < F {
		E = F
		Q = R
		goto r
	}
	t = R
	goto o
c:
	p = o - j
	if p <= -1 {
		c = o
		goto e
	}
	if p != 0 {
		c = p
		goto e
	}
	return base.F64_mul(l0, float64(0))
s:
	o = H
	u = g
	goto c
d:
	H = G << 1
	T = S + -1
	if g < T {
		l = H
		S = T
		goto q
	}
	goto s
e:
	if 4503599627370495 < uint64(c) {
		r = c
		h = u
		goto t
	}
	q = c
	U = u
u:
	V = U + -1
	I = q << 1
	if uint64(q) < 2251799813685248 {
		q = I
		U = V
		goto u
	}
	r = I
	h = V
t:
	if h <= 0 {
		goto v
	}
	J = r + -4503599627370496 | base.I64_extend_i32_u(h)<<52
w:
	return base.F64_reinterpret_i64(J | a&int64(-9223372036854775807-1))
v:
	J = int64(uint64(r) >> (uint(base.I64_extend_i32_u(1-h)) % 64))
	goto w
}
func Fn2654(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	b := m.M
	var d, c, a int32
	var e, f int64
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	Fn2655(m, a, l1, l2, l3, l4^int64(-9223372036854775807-1))
	b = m.M
	e = *(*int64)(unsafe.Add(b, uint32(a)+8))
	f = *(*int64)(unsafe.Add(b, uint32(a)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
	m.G0 = a + c
	return
}
func Fn2664(m *base.Module, l0 int64, l1 int64) float64 {
	d := m.M
	var y, a, o, p, e, q, g int32
	var c, i, r, s, t, f, u, j, k, v, l, n, w, z, h, A int64
	var B, x, b int64
	y = m.G0
	a = y - 32
	m.G0 = a
	c = l1 & 9223372036854775807
	if uint64(c+-4899634919602388992) <= uint64(c+-4323737117252386816) {
		t = 9223090561878065152
		if c == t {
			o = base.B2i32(l0 != 0)
		} else {
			o = base.B2i32(uint64(t) < uint64(c))
		}
		if o != 0 {
			b = (int64(uint64(l0)>>60)|c<<4)&2251799813685247 | 9221120237041090560
		} else {
			if uint64(c) <= 4899634919602388991 {
				p = base.I32_wrap_i64(int64(uint64(c) >> 48))
				e = 15361 - p
				if uint32(e) <= 112 {
					q = a + 16
					f = l1&281474976710655 | 281474976710656
					g = (p + -1) & 127
					if g <= 63 {
						if g == 0 {
							j = l0
							k = f
						} else {
							u = base.I64_extend_i32_u(g)
							j = l0 << (uint(u) % 64)
							k = int64(uint64(l0)>>(uint(base.I64_extend_i32_u(0-g))%64)) | f<<(uint(u)%64)
						}
					} else {
						j = 0
						k = l0 << (uint(base.I64_extend_i32_u(g)) % 64)
					}
					*(*int64)(unsafe.Add(d, uint32(q))) = j
					*(*int64)(unsafe.Add(d, uint32(q)+8)) = k
					if e <= 63 {
						if e == 0 {
							l = l0
							n = f
						} else {
							v = base.I64_extend_i32_u(e)
							l = f<<(uint(base.I64_extend_i32_u(0-e))%64) | int64(uint64(l0)>>(uint(v)%64))
							n = int64(uint64(f) >> (uint(v) % 64))
						}
					} else {
						l = int64(uint64(f) >> (uint(base.I64_extend_i32_u(e)) % 64))
						n = 0
					}
					*(*int64)(unsafe.Add(d, uint32(a))) = l
					*(*int64)(unsafe.Add(d, uint32(a)+8)) = n
					w = *(*int64)(unsafe.Add(d, uint32(a)))
					z = *(*int64)(unsafe.Add(d, uint32(a)+8))
					h = int64(uint64(w)>>60) | z<<4
					A = *(*int64)(unsafe.Add(d, uint32(a)+16))
					B = *(*int64)(unsafe.Add(d, uint32(a)+24))
					x = w&1152921504606846975 | base.I64_extend_i32_u(base.B2i32(A|B != 0))
					if uint64(x) < 576460752303423489 {
						if x != 576460752303423488 {
							b = h
						} else {
							b = h&1 + h
						}
					} else {
						b = h + 1
					}
				} else {
					b = 0
				}
			} else {
				b = 9218868437227405312
			}
		}
	} else {
		i = int64(uint64(l0)>>60) | c<<4
		r = l0 & 1152921504606846975
		if uint64(r) <= 576460752303423488 {
			s = i + 4611686018427387904
			if r != 576460752303423488 {
				b = s
			} else {
				b = s + i&1
			}
		} else {
			b = i + 4611686018427387905
		}
	}
	m.G0 = a + 32
	return base.F64_reinterpret_i64(b | l1&int64(-9223372036854775807-1))
}
func Fn2665(m *base.Module, l0 int64, l1 int64) float32 {
	d := m.M
	var E, a, i, q, r, s, t, e, u, g, h, v, b int32
	var c, j, w, x, f, y, k, l, z, n, o, A, F, G, H, B int64
	var C, p, D int64
	E = m.G0
	a = E - 32
	m.G0 = a
	c = l1 & 9223372036854775807
	if uint64(c+-4647433340469641216) <= uint64(c+-4575938696385134592) {
		x = 9223090561878065152
		if c == x {
			s = base.B2i32(l0 != 0)
		} else {
			s = base.B2i32(uint64(x) < uint64(c))
		}
		if s != 0 {
			b = base.I32_wrap_i64(int64(uint64(c)>>25))&4194303 | 2143289344
		} else {
			if uint64(c) <= 4647433340469641215 {
				t = base.I32_wrap_i64(int64(uint64(c) >> 48))
				e = 16257 - t
				if uint32(e) <= 112 {
					u = a + 16
					f = l1&281474976710655 | 281474976710656
					g = (t + -1) & 127
					if g <= 63 {
						if g == 0 {
							k = l0
							l = f
						} else {
							y = base.I64_extend_i32_u(g)
							k = l0 << (uint(y) % 64)
							l = int64(uint64(l0)>>(uint(base.I64_extend_i32_u(0-g))%64)) | f<<(uint(y)%64)
						}
					} else {
						k = 0
						l = l0 << (uint(base.I64_extend_i32_u(g)) % 64)
					}
					*(*int64)(unsafe.Add(d, uint32(u))) = k
					*(*int64)(unsafe.Add(d, uint32(u)+8)) = l
					if e <= 63 {
						if e == 0 {
							n = l0
							o = f
						} else {
							z = base.I64_extend_i32_u(e)
							n = f<<(uint(base.I64_extend_i32_u(0-e))%64) | int64(uint64(l0)>>(uint(z)%64))
							o = int64(uint64(f) >> (uint(z) % 64))
						}
					} else {
						n = int64(uint64(f) >> (uint(base.I64_extend_i32_u(e)) % 64))
						o = 0
					}
					*(*int64)(unsafe.Add(d, uint32(a))) = n
					*(*int64)(unsafe.Add(d, uint32(a)+8)) = o
					A = *(*int64)(unsafe.Add(d, uint32(a)+8))
					h = base.I32_wrap_i64(int64(uint64(A) >> 25))
					F = *(*int64)(unsafe.Add(d, uint32(a)))
					G = *(*int64)(unsafe.Add(d, uint32(a)+16))
					H = *(*int64)(unsafe.Add(d, uint32(a)+24))
					B = 0
					C = F | base.I64_extend_i32_u(base.B2i32(G|H != B))
					p = A & 33554431
					D = 16777216
					if p == D {
						v = base.B2i32(C == B)
					} else {
						v = base.B2i32(uint64(p) < uint64(D))
					}
					if v != 0 {
						if C|(p^16777216) != 0 {
							b = h
						} else {
							b = h&1 + h
						}
					} else {
						b = h + 1
					}
				} else {
					b = 0
				}
			} else {
				b = 2139095040
			}
		}
	} else {
		i = base.I32_wrap_i64(int64(uint64(c) >> 25))
		j = c & 33554431
		w = 16777216
		if j == w {
			q = base.B2i32(l0 != 0)
		} else {
			q = base.B2i32(uint64(w) < uint64(j))
		}
		if q == 0 {
			r = i + 1073741824
			if l0|(j^16777216) != 0 {
				b = r
			} else {
				b = r + i&1
			}
		} else {
			b = i + 1073741825
		}
	}
	m.G0 = a + 32
	return base.F32_reinterpret_i32(b | base.I32_wrap_i64(int64(uint64(l1)>>32))&-2147483648)
}
