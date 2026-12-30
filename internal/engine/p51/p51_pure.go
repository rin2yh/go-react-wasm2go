package p51

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p50"
	"math"
	"unsafe"
)

func Fn49(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, j, k, l, h, e, B, C, D, E, c, F, n int32
	var G, o, H, i, I, p, J, q, r, K, L, N, O, P, Q, R int32
	var S, f, T, U, s, V, t, W, X int32
	var d, u, Y, Z, aa, ab, v, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, w, g, ap, aq, ar, as, at, x int64
	var au, av, aw, ax, ay, az float64
	y = m.G0
	b = y - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(z-(b+240)) < 131073 {
		goto c
	}
	Fn936(m, b+240)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[2]))))
	h = k * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	if uint32(B) <= uint32(e) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))) = e + l
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = 37
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(e)>>4)))) = uint8(D)
	c = e
f:
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(F+c))) = l1
	n = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	o = G + c + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(n)
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(H+c)+4)) = 1
	i = j + c
	au = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = au
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto b
	}
	I = 0
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if p == I {
		goto b
	}
	if uint32(c) < uint32(p) {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	q = int32(uint32(c) >> 5)
	r = J + q&134217472 + q&224
	Y = *(*int64)(unsafe.Add(a, uint32(r)))
	Z = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if Y&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Z^-1) == 0 {
		goto b
	}
g:
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(c)>>9)))) = uint8(L)
b:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	Fn2647(m, b+2288, b+128, 99456, 1244096)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	v = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = av
	if base.I32_wrap_i64(v) != 1 {
		goto h
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
i:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	aw = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_add(aw, float64(-1))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto j
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	Fn1564(m, b+208, b+96, 99456, b+80, 1244168, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	Fn2647(m, b+2288, b+64, 99456, 1244240)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if am != 1 {
		goto d
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	if base.F64_ne(ax, float64(0)) != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	f = j + S
	an = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2192)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an
	ay = *(*float64)(unsafe.Add(a, uint32(f)+2184))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ay
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2208)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	az = *(*float64)(unsafe.Add(a, uint32(f)+2200))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = az
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	s = Fn2516(m, T, 6)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	t = s + V
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 323
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(s)
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	at = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	Fn1722(m, b+2288, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2304
	return
a:
	return
e:
	E = Fn2538(m, l, 37)
	a = m.M
	c = E
	goto f
h:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	Fn1022(m, b+160, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto i
j:
	Fn2536(m, 42, 67584)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn82(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, g, v, w, h, x, y, z, A, B int32
	var c, C, D, E, F, i, G, H, I, J, K, L, j, f, N, O int64
	var P, Q, R, S, T int64
	var U, e, k, l, d, n, V, o, p, q, r float64
	s = m.G0
	b = s - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(t-(b+176)) < 131073 {
		goto c
	}
	Fn936(m, b+176)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	g = Fn2628(m, b+112, 97416, 3)
	a = m.M
	if g != 0 {
		goto f
	}
	e = base.F64_convert_i32_u(g)
g:
	k = float64(0)
	if base.F64_gt(e, k)|base.F64_lt(e, k) != 1 {
		d = e
		goto d
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	Fn2647(m, b+160, b+80, 88272, 1377440)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	h = 0
	x = Fn2628(m, b+64, h, h)
	a = m.M
	if x != 0 {
		goto h
	}
	l = float64(1)
i:
	d = l
d:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = d
	n = float64(0)
	if base.F64_gt(d, n)|base.F64_lt(d, n) != 1 {
		goto j
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn2647(m, l0, b+48, 88192, 1377512)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(j == 0) == 0 {
		goto k
	}
	o = float64(1)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
j:
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	if 1 < uint64(f+-1) {
		goto m
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+160))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto e
	}
b:
	m.G0 = b + 2224
	return
a:
	return
f:
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn2647(m, b+128, b+96, 88272, 1377368)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if base.B2i32(i == 0) != 0 {
		d = float64(0)
		goto d
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+128))
	e = base.F64_convert_i32_u(base.B2i32(i != 7) | base.B2i32(base.I32_trunc_sat_f64_u(U) != 0))
	goto g
h:
	l = float64(0)
	goto i
k:
	V = *(*float64)(unsafe.Add(a, uint32(l0)))
	o = base.F64_convert_i32_u(base.B2i32(j == 7) & base.B2i32(base.I32_trunc_sat_f64_u(V) == 0))
	goto l
e:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	Fn2647(m, b+144, b+16, 98288, 1377584)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	B = Fn2628(m, b, 69944, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if B != 0 {
		goto n
	}
	r = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(l0))) = r
	goto b
m:
	if f == 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	z = Fn2522(m, b+32)
	a = m.M
	if z == 0 {
		goto b
	}
	goto e
n:
	r = float64(0)
	goto o
}
func Fn103(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, c, u, v, w, x, y, z, A, B, C int32
	var d, e, f, D, E, F, G, g, h, H, I, J, K, L, N, i int64
	var j, k, l, O, P, n, Q, R, S, T, o int64
	var p, U, V, W, X, Y, Z float64
	q = m.G0
	b = q - 2336
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(r-(b+256)) < 131073 {
		goto b
	}
	Fn936(m, b+256)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	c = t + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+360))
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = p
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f
	if e != f {
		goto f
	}
	if base.F64_lt(p, float64(0)) == 0 {
		goto c
	}
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2336
	return
a:
	return
g:
	Fn2536(m, 42, 67584)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = *(*float64)(unsafe.Add(a, uint32(c)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = U
	V = *(*float64)(unsafe.Add(a, uint32(c)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = V
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = g
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	H = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	Fn1716(m, b+224, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto g
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	Fn1564(m, b+2320, b+80, 69816, b+64, 1138544, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(c)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = W
	X = *(*float64)(unsafe.Add(a, uint32(c)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = X
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Fn1718(m, b+2320, b+48, b+32, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)+360))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = Y
	if n != 1 {
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
e:
	Z = *(*float64)(unsafe.Add(a, uint32(b)+160))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = base.F64_add(Z, float64(-1))
	goto d
f:
	D = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	u = Fn2641(m, b+144, b+128)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 1 {
		goto d
	}
	goto c
h:
	S = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn1022(m, b+160, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn110(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, f, u, v, w, x, y, z int32
	var c, A, B, g, C, D, E, F, G, H, I, d, J, K, L, N int64
	var O, P, h, Q, R, S, T, i int64
	var j, U, k, l, n, o, e float64
	p = m.G0
	b = p - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(q-(b+272)) < 131073 {
		goto d
	}
	Fn936(m, b+272)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn2647(m, b+256, b+144, 88080, 1402064)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l2))) = j
	if base.I32_wrap_i64(g) != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto e
	}
g:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	f = t + l1
f:
	C = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1456)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	U = *(*float64)(unsafe.Add(a, uint32(f)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = U
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	Fn2647(m, b+240, b+128, 67624, 1402136)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn2647(m, b+224, b+112, 69552, 1402208)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	Fn2647(m, b+208, b+96, 88488, 1402280)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn1722(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(h+-1) {
		goto h
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+192))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto b
	}
	e = float64(1)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2320
	return
a:
	return
e:
	e = float64(0)
	goto c
b:
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn2647(m, b+160, b, 4208, 1402352)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(l2))) = o
	if base.I32_wrap_i64(i) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		goto f
	}
	goto e
h:
	n = float64(1)
	if h == 0 {
		e = n
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	y = Fn2522(m, b+16)
	a = m.M
	if y == 0 {
		e = n
		goto c
	}
	goto b
	goto b
}
func Fn131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, b, l, n, o, p, f, q, r, g, s, t, u, v int32
	var c, w, d, h, i, x, y, z, A, B, C, D, E, F, G, e int64
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, V, j int64
	var W, X, Y float64
	k = m.G0
	b = k - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(l-(b+352)) < 131073 {
		goto b
	}
	Fn936(m, b+352)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	w = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o != 7 {
		goto c
	}
	W = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(W) != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	f = p + l1
	X = *(*float64)(unsafe.Add(a, uint32(f)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = X
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	h = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3408)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	x = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn2475(m, b+336, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	if w != 0 {
		goto e
	}
	Fn2536(m, 42, 67584)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	g = r + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	Y = *(*float64)(unsafe.Add(a, uint32(g)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = Y
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	Fn2647(m, b+304, b+224, 87864, 1404224)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	H = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	L = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	Fn2475(m, b+336, b+208, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
e:
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn1564(m, b+240, b+16, 87864, b, 1404296, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2400
	return
}
func Fn172(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, x, y, h, z, A, B, C, i, D, j, k int32
	var g, d, E, F, G, H, e, I, J, f, l, n, o, K, L int32
	var c, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, p, q, ad, ae, af, ag, ah, ai, aj, ak, r int64
	var al, s float64
	t = m.G0
	b = t - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(u-(b+288)) < 131073 {
		goto b
	}
	Fn936(m, b+288)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	Fn170(m, b+272, l1, b+144)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	Fn2647(m, b+256, b+128, 4208, 1301552)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if y == 7 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 0
c:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn2647(m, b+240, b+80, 4208, 1301768)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	Fn2647(m, b+160, b+64, 88840, 1301840)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	i = b + 192
	D = 2
	j = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[2]))))
	g = j * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	if uint32(E) <= uint32(d) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3]))) = d + k
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = 7
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(d)>>4)))) = uint8(G)
	e = d
f:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(e)
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	f = J + e
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(I)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 65536
	l = e + 16
	n = 2147483647
	if uint32(l) < uint32(n) {
		goto g
	}
	o = n
h:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	Fn746(m, b+176, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn747(m, b+160, l1, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
		*(*int64)(unsafe.Add(a, uint32(l0))) = r
		m.G0 = b + 2336
		return
	}
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 2
	al = *(*float64)(unsafe.Add(a, uint32(b)+256))
	h = base.I32_trunc_sat_f64_u(al)
	if h != 0 {
		goto i
	}
	s = float64(1)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = s
	if h != 0 {
		goto c
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	Fn2647(m, b+224, b+112, 87848, 1301624)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn2647(m, b+208, b+96, 87960, 1301696)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	goto c
i:
	s = float64(0)
	goto j
e:
	H = Fn2538(m, k, 7)
	a = m.M
	e = H
	goto f
g:
	o = l
	goto h
}
func Fn177(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, i, e, x, y, c, j, g, z, A, B, k int32
	var C, D, E, F, G, H, I, h int32
	var f, J, K, L, N, l, d, n, o, O, P, Q, R, S, T, U int64
	var V, W, X, Y, Z, aa, p, ab, ac, ad, ae, af, ag, ah, ai, q int64
	var aj, ak, al, am, an, ao int64
	var ap, aq, r, s, ar, as, at, au float64
	t = m.G0
	b = t - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(u-(b+240)) < 131073 {
		goto d
	}
	Fn936(m, b+240)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	Fn2647(m, b+224, b+144, 98416, 1215584)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if i != 33 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	e = b + 176
	x = 0
	y = m.G0
	c = y - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*float64)(unsafe.Add(a, uint32(b+128)))
	g = j + base.I32_trunc_sat_f64_u(ap)
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z == x {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if A != 0 {
		goto h
	}
g:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
b:
	o = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	O = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O
	k = base.I32_wrap_i64(o)
	if k == 33 {
		goto i
	}
	if k != 6 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
e:
	m.G0 = c + 48
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	C = Fn2628(m, b+112, 7648, 8)
	a = m.M
	s = base.F64_convert_i32_s(C)
k:
	if base.F64_eq(s, float64(0)) != 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn2647(m, b+192, b+96, 98416, 1215656)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn1726(m, b+208, b+80, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	Fn2647(m, b+160, b+48, 72696, 1215728)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	ab = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	if p != 1 {
		goto l
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_eq(ar, float64(9)) != 0 {
		goto m
	}
l:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	Fn2647(m, b+160, b+32, 72696, 1215800)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if ae != 1 {
		goto c
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_ne(as, float64(11)) != 0 {
		goto c
	}
m:
	af = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
n:
	m.G0 = b + 2288
	return
a:
	return
f:
	if i == 6 {
		goto o
	}
	r = float64(0)
p:
	s = r
	goto k
h:
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+B)))
	if d == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn2517(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto e
i:
	P = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	aq = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aq))
	goto e
o:
	r = float64(1)
	goto p
c:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	Fn2647(m, b+160, b+16, 72696, 1215872)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	aj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	if q != 1 {
		goto q
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_eq(at, float64(9)) != 0 {
		h = l1
		goto r
	}
q:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn2647(m, b+160, b, 94840, 1215944)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	h = b + 192
r:
	ao = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	au = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = au
	goto n
}
func Fn224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, d, o, p, q, r, s, t, u int32
	var c, e, v, w, f, x, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, g int64
	var ac, h, i float64
	j = m.G0
	b = j - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(k-(b+320)) < 131073 {
		goto b
	}
	Fn936(m, b+320)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	d = n + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	ac = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ac
	if e != 6 {
		goto f
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	Fn1540(m, b+256, b+144)
	a = m.M
	f = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(f+-1) {
		goto g
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+256))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto c
	}
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn1598(m, b+240, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto h
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
i:
	m.G0 = b + 2368
	return
a:
	return
f:
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	Fn2647(m, b+272, b+224, 7544, 1467080)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	Fn1722(m, b+240, b+208, b+192, b+176, b+160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn2647(m, b+288, b+112, 7544, 1079504)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	Fn1722(m, b+240, b+96, b+80, b+64, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
g:
	if f == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	o = Fn2522(m, b+128)
	a = m.M
	if o == 0 {
		goto d
	}
	goto c
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto i
}
func Fn242(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, A, c, B, j, C, k, l, D, E, h, F int32
	var G, f, H, I, J, K, L, n, N, o, p, O, P int32
	var g, Q, R, q, S, T, U, V, r, W, d, s, t, X, u, Y int64
	var Z int64
	var aa, i, v, ab, e, ac, ad float64
	_ = H
	w = m.G0
	b = w - 2160
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(x-(b+96)) < 131073 {
		goto g
	}
	Fn936(m, b+96)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	Fn2647(m, b+2144, b+48, 4488, 1374056)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	c = A + l1
	q = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*uint8)(unsafe.Add(a, uint32(c)+2016)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+2008)) = aa
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto b
	}
	B = 0
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	if j == B {
		goto b
	}
	if uint32(l1) < uint32(j) {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	k = int32(uint32(l1) >> 5)
	l = C + k&134217472 + k&224
	S = *(*int64)(unsafe.Add(a, uint32(l)))
	T = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if S&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(T^-1) == 0 {
		goto b
	}
j:
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(l1)>>9)))) = uint8(E)
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	i = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto k
	}
	v = float64(0)
	if base.F64_gt(i, v)|base.F64_lt(i, v) == 1 {
		goto h
	}
e:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2160
	return
d:
	return
f:
	ac = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = ac
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	X = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Fn2647(m, b+2144, b, 4488, 1374200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*uint8)(unsafe.Add(a, uint32(c)+2016)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+2008)) = ad
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto b
	}
	L = 0
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	if n == L {
		goto i
	}
	if uint32(l1) < uint32(n) {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	o = int32(uint32(l1) >> 5)
	p = N + o&134217472 + o&224
	Y = *(*int64)(unsafe.Add(a, uint32(p)))
	Z = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if Y&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(Z^-1) == 0 {
		goto i
	}
l:
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(l1)>>9)))) = uint8(P)
i:
	goto b
h:
	ab = *(*float64)(unsafe.Add(a, uint32(c)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = ab
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2016)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	W = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	Fn2647(m, b+2144, b+16, 87808, 1374128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	d = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if d != 1 {
		goto m
	}
	if base.F64_eq(e, float64(5)) != 0 {
		goto a
	}
	if base.F64_eq(e, float64(31)) != 0 {
		goto a
	}
	if base.F64_eq(e, float64(13)) != 0 {
		goto a
	}
	if base.F64_eq(e, float64(27)) != 0 {
		goto c
	}
	if base.F64_eq(e, float64(3)) != 0 {
		goto c
	}
	goto f
k:
	if h&255 == 0 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	F = Fn2522(m, b+32)
	a = m.M
	if F == 0 {
		goto e
	}
	goto h
a:
	J = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2032)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(c)+2024)) = 0
	goto e
c:
	I = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2032)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(c)+2024)) = 4607182418800017408
	goto e
m:
	f = base.I32_trunc_sat_f64_u(e)
	H = base.B2i32(base.I32_wrap_i64(d) != 1)
	if base.I32_wrap_i64(d) != 1 {
		goto n
	}
	if f == 5 {
		goto a
	}
n:
	if base.I32_wrap_i64(d) != 1 {
		goto o
	}
	if f == 31 {
		goto a
	}
o:
	if base.I32_wrap_i64(d) != 1 {
		goto p
	}
	if f == 13 {
		goto a
	}
p:
	if base.I32_wrap_i64(d) != 1 {
		goto q
	}
	if f == 27 {
		goto c
	}
q:
	if base.I32_wrap_i64(d) != 1 {
		goto f
	}
	if f != 3 {
		goto f
	}
	goto c
	goto c
}
func Fn247(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, I, c, e, J, K, L, N, O, P, Q, R, S int32
	var T, g, U, h, i, V, W, X, Y, j, Z, k, l, aa, ab, ac int32
	var ad, n, ae, o, p, af, ag, q, ah, ai, aj, r, ak, s, t, al int32
	var am int32
	var f, u, v, w, x float64
	var an, ao, ap, aq, y, ar, as, z, A, B, at, au, av, aw, C, D int64
	var ax, ay, az, aA, aB, aC, d, aD, aE, E int64
	F = m.G0
	b = F - 2192
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(G-(b+128)) < 131073 {
		goto d
	}
	Fn936(m, b+128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	c = I + l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2880)))
	f = *(*float64)(unsafe.Add(a, uint32(c)+2872))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = base.I64_extend_i32_u(e) & 255
	if 1 < uint32((e+-1)&255) {
		goto j
	}
	u = float64(0)
	if base.F64_gt(f, u)|base.F64_lt(f, u) == 1 {
		goto e
	}
b:
	R = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2736)) = uint8(R)
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2728)) = D
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2720)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(c)+2712)) = D
	T = 0
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	if g == T {
		goto f
	}
	if uint32(l1) < uint32(g) {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	h = int32(uint32(l1) >> 5)
	i = U + h&134217472 + h&224
	ax = *(*int64)(unsafe.Add(a, uint32(i)))
	ay = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if ax&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ay^-1) == 0 {
		goto f
	}
k:
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(l1)>>9)))) = uint8(W)
f:
	X = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2848)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(c)+2840)) = 0
	Y = 0
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	if j == Y {
		goto g
	}
	if uint32(l1) < uint32(j) {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
	k = int32(uint32(l1) >> 5)
	l = Z + k&134217472 + k&224
	az = *(*int64)(unsafe.Add(a, uint32(l)))
	aA = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if az&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aA^-1) == 0 {
		goto g
	}
l:
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(l1)>>9)))) = uint8(ab)
g:
	ac = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2864)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(c)+2856)) = 0
	ad = 0
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	if n == ad {
		goto h
	}
	if uint32(l1) < uint32(n) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	o = int32(uint32(l1) >> 5)
	p = ae + o&134217472 + o&224
	aB = *(*int64)(unsafe.Add(a, uint32(p)))
	aC = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if aB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aC^-1) == 0 {
		goto h
	}
m:
	af = *(*int32)(unsafe.Add(a, _consts[7]))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(l1)>>9)))) = uint8(ag)
h:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2960)) = uint8(q)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2952)) = d
	ah = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2816)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(c)+2808)) = d
	ai = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2912)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(c)+2904)) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+2896)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(c)+2888)) = d
	aj = 0
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	if r == aj {
		goto i
	}
	if uint32(l1) < uint32(r) {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	s = int32(uint32(l1) >> 5)
	t = ak + s&134217472 + s&224
	aD = *(*int64)(unsafe.Add(a, uint32(t)))
	aE = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if aD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aE^-1) == 0 {
		goto i
	}
n:
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(l1)>>9)))) = uint8(am)
i:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2192
	return
a:
	return
e:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	Fn2647(m, b+2176, b+64, 87960, 1138040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	y = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(l2))) = v
	if base.I32_wrap_i64(y) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto o
	}
c:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	Fn2647(m, b+112, b+48, 88840, 1138112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = z
	w = *(*float64)(unsafe.Add(a, uint32(b)+112))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = w
	switch base.I32_wrap_i64(z) {
	case 0:
		goto p
	default:
	case 7:
		goto q
	}
r:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	at = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	Fn1564(m, b+112, b+32, 68624, b+16, 1138184, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
s:
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn2647(m, b+112, b, 4208, 1138256)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+112))
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l2))) = x
	if base.I32_wrap_i64(C) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(x) != 0 {
		goto c
	}
o:
	Q = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2880)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(c)+2872)) = 0
	goto b
j:
	if e&255 == 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	J = Fn2522(m, b+80)
	a = m.M
	if J == 0 {
		goto b
	}
	goto e
q:
	if base.I32_trunc_sat_f64_u(w) == 0 {
		goto s
	}
	goto r
p:
	Fn2536(m, 42, 67584)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn262(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, F, G, d, e, h, H, I, i int32
	var J, K, j, L, k, l, N, O int32
	var n, o, P, Q, f, R, S, T, U, p, q, r, V, W, X, Y int64
	var Z, aa int64
	var ab, s, t, u, g, v, w, x, c float64
	y = m.G0
	b = y - 2224
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(z-(b+160)) < 131073 {
		goto e
	}
	Fn936(m, b+160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
e:
	n = 4679407138605367296
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	Fn1543(m, b+144, b+96, -199021106)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn2647(m, b+128, b+80, 89296, 1142288)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(f+-1) {
		goto h
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+128))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto f
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(l1)
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	i = I + l1
	J = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[12]))) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[13]))) = 0
	x = float64(0)
i:
	K = 0
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	if j == K {
		goto g
	}
	if uint32(l1) < uint32(j) {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	k = int32(uint32(l1) >> 5)
	l = L + k&134217472 + k&224
	Z = *(*int64)(unsafe.Add(a, uint32(l)))
	aa = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if Z&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aa^-1) == 0 {
		goto g
	}
j:
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(l1)>>9)))) = uint8(O)
g:
	c = x
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2224
	return
b:
	return
f:
	T = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn2647(m, b+2208, b+48, 68472, 1142360)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	F = Fn2628(m, b+32, 89840, 8)
	a = m.M
	if F == 0 {
		goto d
	}
	u = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	d = G + l1
	g = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = g
	v = *(*float64)(unsafe.Add(a, uint32(b)+128))
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if r != 1 {
		goto k
	}
	if e != 1 {
		goto a
	}
	if base.F64_ne(v, g) != 0 {
		goto a
	}
	c = float64(0)
	goto c
h:
	if f == 0 {
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	D = Fn2522(m, b+64)
	a = m.M
	if D == 0 {
		goto d
	}
	goto f
a:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = ab
	w = float64(1)
	if uint32(base.I32_wrap_i64(f)) <= 2 {
		c = w
		goto c
	}
	x = w
	goto i
k:
	h = base.I32_wrap_i64(r)
	if h&-129 != 67 {
		goto l
	}
	if e&127 == 67 {
		goto m
	}
l:
	if h != e {
		goto a
	}
	if base.I32_trunc_sat_f64_u(v) != base.I32_trunc_sat_f64_u(g) {
		goto a
	}
	c = float64(0)
	goto c
m:
	V = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	H = Fn2629(m, b+16, b)
	a = m.M
	if H == 0 {
		goto a
	}
	c = float64(0)
	goto c
}
func Fn268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ab, b, ac, ad, f, v, w, n, g, ae, af, ag, ah, c, ai, x int32
	var aj, y, ak, o, al, z, am, A, B, an, ao, ap, aq, C, ar, D int32
	var E, as, F, G, p, h, at, au, av, aw, i, ax, ay, j, H, I int32
	var J, k, az, K, aA, aB, d, aC, e, q, L, r, aD, aE, aF, s int32
	var t, u, aG, aH, N, O, aI, aJ, aK, aL, P, aM, aN int32
	var l, Q, aO, aP, R, aQ, aR, S, T, aS, U, aT, aU, aV, V, W int64
	var aW, aX, aY, aZ, X, a0, a1, Y, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba int64
	var bb, bc, bd, Z, aa, be float64
	ab = m.G0
	b = ab - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(ac-(b+256)) < 131073 {
		goto d
	}
	Fn936(m, b+256)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[2]))))
	n = v * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	if uint32(ae) <= uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3]))) = g + w
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = 37
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(g)>>4)))) = uint8(ag)
	c = g
g:
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ai+c))) = l1
	x = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	y = aj + c + x
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(x)
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ak+c)+4)) = 1
	o = f + c
	bb = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = bb
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(Q)
	if uint32(base.I32_wrap_i64(Q)) < 3 {
		goto b
	}
	al = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	if z == al {
		goto b
	}
	if uint32(c) < uint32(z) {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	A = int32(uint32(c) >> 5)
	B = am + A&134217472 + A&224
	aO = *(*int64)(unsafe.Add(a, uint32(B)))
	aP = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if aO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aP^-1) == 0 {
		goto b
	}
h:
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(c)>>9)))) = uint8(ao)
b:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	C = Fn2516(m, ap, 6)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	D = C + ar
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(D))) = aq + 890
	R = 6
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(C)
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	bc = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	E = b + 224
	as = 2
	F = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[2]))))
	p = F * 12
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	at = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	if uint32(at) <= uint32(h) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3]))) = h + G
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	av = 7
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(h)>>4)))) = uint8(av)
	i = h
j:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_convert_i32_u(i)
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	j = ay + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(as)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ax)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	H = i + 16
	I = 2147483647
	if uint32(H) < uint32(I) {
		goto k
	}
	J = I
l:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J
	bd = *(*float64)(unsafe.Add(a, uint32(b)+224))
	k = f + base.I32_trunc_sat_f64_u(bd)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(aR)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = bc
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(az)
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	if K != 0 {
		goto m
	}
	aA = 0
	aB = m.G0
	d = aB - 32
	m.G0 = d
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[15])))
	q = Fn2607(m, e, e)
	a = m.M
	L = e << 3
	if L == aA {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*int32)(unsafe.Add(a, uint32(r+q)+4))
	base.MemoryCopy(m, r+aD, r+106880, L)
n:
	if e < 1 {
		goto o
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	s = 106880
	t = aE
	u = aF
p:
	S = *(*int64)(unsafe.Add(a, uint32(u+s)))
	if S&-8796093022208 != -1618481116086272 {
		N = u
		goto q
	}
	aG = Fn2616(m, base.I32_wrap_i64(S))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aG)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = T
	aS = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aS
	Fn2613(m, q, t, d)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	N = aH
q:
	O = t + 1
	if e != O {
		s = s + 8
		t = O
		u = N
		goto p
	}
o:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(q)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	aT = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	Fn1489(m, b+176, b+144, 1069496, b+128)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
r:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	W = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	aW = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	aY = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	Fn1173(m, b+176, b+112, b+96, b+80)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(X+-1) {
		goto s
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l3)))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto c
	}
e:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
t:
	m.G0 = b + 2304
	return
a:
	return
f:
	ah = Fn2538(m, w, 37)
	a = m.M
	c = ah
	goto g
i:
	aw = Fn2538(m, G, 7)
	a = m.M
	i = aw
	goto j
k:
	J = H
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(K)
	goto r
c:
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	P = f + aL
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(P)+256)))
	be = *(*float64)(unsafe.Add(a, uint32(P)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	Fn2647(m, b+208, b+48, 70056, 1318616)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	Fn1715(m, l0, b+32, b+16, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto t
s:
	if X == 0 {
		goto e
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	aK = Fn2522(m, b+64)
	a = m.M
	if aK == 0 {
		goto e
	}
	goto c
	goto c
}
func Fn293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, o, p, q, c, r, s, t, u, i, v, w, x, y, f int32
	var g, h int32
	var j, d, k, z, A, B, C, D, E, F, G, e, H, I, J, K int64
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, l, af float64
	n = m.G0
	b = n - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(o-(b+352)) < 131073 {
		goto b
	}
	Fn936(m, b+352)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(l1)
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	c = q + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	ac = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	ad = *(*float64)(unsafe.Add(a, uint32(c)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ad
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2416)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	A = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	Fn1715(m, b+336, b+208, b+192, b+176)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	Fn2647(m, b+320, b+160, 73920, 1282112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Fn1713(m, b+272, b+144, b+128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if u == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 0
c:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto d
	}
	if g&2147483519 == 67 {
		goto d
	}
	af = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(af) != 0) != 0 {
		h = f
		goto g
	}
d:
	h = b
g:
	Y = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
h:
	m.G0 = b + 2400
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	ae = *(*float64)(unsafe.Add(a, uint32(b)+272))
	i = base.I32_trunc_sat_f64_u(ae)
	if i != 0 {
		goto i
	}
	l = float64(1)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = l
	if i != 0 {
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	Fn1726(m, b+240, b+112, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn2647(m, b+304, b+80, 73920, 1282184)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	Fn1720(m, b+240, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
i:
	l = float64(0)
	goto j
f:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto h
}
func Fn310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var s, b, t, u, v, w, f, x, g, y, z, A, B int32
	var c, C, h, D, E, F, G, d, H, I, i, e, J, j, K, k int64
	var L, N, O, P, Q, R, S, T, U, V, W, l int64
	var n, o, p, q, r, X, Y float64
	s = m.G0
	b = s - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(t-(b+208)) < 131073 {
		goto b
	}
	Fn936(m, b+208)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if C&4294967167 != 67 {
		goto e
	}
	h = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(h+-1) {
		goto f
	}
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
g:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	g = x + l1
	X = *(*float64)(unsafe.Add(a, uint32(g)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = X
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	Fn2647(m, b+144, b+80, 72432, 1095704)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Y
	k = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	Fn2647(m, b+160, b+64, 72304, 1095776)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn1722(m, b+144, b+48, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto h
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
i:
	m.G0 = b + 2256
	return
a:
	return
c:
	F = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	Fn2647(m, b+144, b+112, 72848, 1095632)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+144))
	d = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l5))) = p
	if d&4294967167 == 67 {
		goto j
	}
	e = 0
	r = float64(0)
k:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l5))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	goto g
f:
	if h == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	v = Fn2522(m, b+128)
	a = m.M
	if v == 0 {
		goto d
	}
	goto c
j:
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	f = Fn2628(m, b+96, 72864, 15)
	a = m.M
	if f != 0 {
		goto l
	}
	q = float64(0)
m:
	if f != 0 {
		goto n
	}
	i = 195
o:
	e = i
	r = q
	goto k
l:
	q = p
	goto m
n:
	i = d
	goto o
h:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto i
}
func Fn312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var G, b, H, I, h, i, J, K, j, k, l, L, N, d, O, P int32
	var n, Q, o, p, R, S, T, e, f, g int32
	var q, r, s, U, V, W, X, t, u, v, Y, Z, aa, ab, w, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al int64
	var x, y, am, z, A, B, C, D, an, ao, E, F, c, ap float64
	G = m.G0
	b = G - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(H-(b+112)) < 131073 {
		goto d
	}
	Fn936(m, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto j
	}
d:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	x = *(*float64)(unsafe.Add(a, uint32(l4)))
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l6)))
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if s != 1 {
		goto k
	}
	if r != 1 {
		goto b
	}
	if base.F64_ne(x, y) != 0 {
		goto b
	}
e:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	j = K + l1
	am = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(j)+88)) = am
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+96)) = uint8(t)
	z = float64(0)
	if 3 <= uint32(base.I32_wrap_i64(t)) {
		F = z
		goto f
	}
	c = z
a:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = c
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto l
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto g
	}
	if f&2147483519 == 67 {
		goto g
	}
	ap = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ap) != 0) != 0 {
		g = e
		goto m
	}
g:
	g = b
m:
	ai = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
n:
	m.G0 = b + 2160
	return
j:
	return
f:
	P = 0
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	if n == P {
		goto h
	}
	if uint32(l1) < uint32(n) {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	o = int32(uint32(l1) >> 5)
	p = Q + o&134217472 + o&224
	ac = *(*int64)(unsafe.Add(a, uint32(p)))
	ad = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if ac&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ad^-1) == 0 {
		goto h
	}
o:
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(l1)>>9)))) = uint8(S)
h:
	c = F
	goto a
b:
	A = *(*float64)(unsafe.Add(a, uint32(l4)))
	u = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	B = *(*float64)(unsafe.Add(a, uint32(l5)))
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if v != 1 {
		goto p
	}
	C = float64(0)
	if u != 1 {
		c = C
		goto a
	}
	if base.F64_eq(A, B) != 0 {
		goto c
	}
	c = C
	goto a
k:
	h = base.I32_wrap_i64(r)
	i = base.I32_wrap_i64(s)
	if i&-129 != 67 {
		goto q
	}
	if h&-129 == 67 {
		goto r
	}
q:
	if i != h {
		goto b
	}
	if base.I32_trunc_sat_f64_u(x) == base.I32_trunc_sat_f64_u(y) {
		goto e
	}
	goto b
r:
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	J = Fn2629(m, b+80, b+64)
	a = m.M
	if J == 0 {
		goto b
	}
	goto e
c:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	d = N + l1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	if O != 7 {
		goto i
	}
	an = *(*float64)(unsafe.Add(a, uint32(d)+88))
	if base.I32_trunc_sat_f64_u(an) != 0 {
		goto i
	}
	c = float64(1)
	goto a
p:
	k = base.I32_wrap_i64(u)
	l = base.I32_wrap_i64(v)
	if l&-129 != 67 {
		goto s
	}
	if k&-129 == 67 {
		goto t
	}
s:
	D = float64(0)
	if l != k {
		c = D
		goto a
	}
	if base.I32_trunc_sat_f64_u(A) != base.I32_trunc_sat_f64_u(B) {
		c = D
		goto a
	}
	goto c
t:
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	L = Fn2629(m, b+48, b+32)
	a = m.M
	if L != 0 {
		goto c
	}
	c = float64(0)
	goto a
i:
	ao = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = ao
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(w)
	E = float64(1)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		c = E
		goto a
	}
	F = E
	goto f
l:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto n
}
func Fn315(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, ah, ai, f, x, y, q, h, aj, ak, al, am, c, an, z int32
	var ao, A, ap, i, aq, B, ar, C, D, as, at, au, E, av, j, F int32
	var aw, G, ax, ay, H, az, I, aA, J, aB, K, L, N, aC, O, aD int32
	var P, aE, Q, aF, R, S, r, k, aG, aH, aI, aJ, l, aK, aL, n int32
	var T, U, V, d, aM, aN, aO, W, aP, aQ, e, aR, g, s, X, t int32
	var aS, aT, aU, u, v, w, aV, aW, Y, Z, aX, aY int32
	var o, aa, aZ, a0, a1, ab, ac, a2, a3, ad, ae, a4, af, a5, a6, a7 int64
	var p, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh float64
	ag = m.G0
	b = ag - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(ah-(b+240)) < 131073 {
		goto c
	}
	Fn936(m, b+240)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[2]))))
	q = x * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3])))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	if uint32(aj) <= uint32(h) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3]))) = h + y
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	al = 37
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(h)>>4)))) = uint8(al)
	c = h
e:
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(an+c))) = l1
	z = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	A = ao + c + z
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(z)
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ap+c)+4)) = 1
	i = f + c
	be = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = be
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aa)
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto b
	}
	aq = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	if B == aq {
		goto b
	}
	if uint32(c) < uint32(B) {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	C = int32(uint32(c) >> 5)
	D = ar + C&134217472 + C&224
	aZ = *(*int64)(unsafe.Add(a, uint32(D)))
	a0 = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if aZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(a0^-1) == 0 {
		goto b
	}
f:
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(c)>>9)))) = uint8(at)
b:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	E = f + au
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(E)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	bf = *(*float64)(unsafe.Add(a, uint32(E)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = bf
	av = 0
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	F = Fn2516(m, av, 6)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	G = F + aw
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(G))) = j + 230
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(F)
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	Fn1172(m, b+208, b+112, b+96, 132808088)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 0
	H = Fn2516(m, ay, 6)
	a = m.M
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	I = H + az
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(I))) = j + 231
	aA = 0
	J = Fn2516(m, aA, 6)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	K = J + aB
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(K))) = j + 232
	L = 0
	N = Fn2516(m, L, 6)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	O = N + aC
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O))) = j + 233
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	P = f + aD
	bg = *(*float64)(unsafe.Add(a, uint32(P)+1096))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1104)))
	Q = b + 192
	aF = 4
	R = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[2]))))
	r = R * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	if uint32(aG) <= uint32(k) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3]))) = k + S
	aH = *(*int32)(unsafe.Add(a, _consts[5]))
	aI = 7
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(k)>>4)))) = uint8(aI)
	l = k
h:
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_convert_i32_u(l)
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	n = aL + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(aF)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aK)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	T = l + 16
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto i
	}
	V = U
j:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = V
	bh = *(*float64)(unsafe.Add(a, uint32(b)+192))
	d = f + base.I32_trunc_sat_f64_u(bh)
	aM = 1542
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(aM)
	aN = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(H)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(N)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = bg
	aO = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aO)
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	if W != 0 {
		goto k
	}
	aP = 0
	aQ = m.G0
	e = aQ - 32
	m.G0 = e
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[18])))
	s = Fn2607(m, g, g)
	a = m.M
	X = g << 3
	if X == aP {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*int32)(unsafe.Add(a, uint32(t+s)+4))
	base.MemoryCopy(m, t+aS, t+82608, X)
l:
	if g < 1 {
		goto m
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	u = 82608
	v = aT
	w = aU
n:
	ad = *(*int64)(unsafe.Add(a, uint32(w+u)))
	if ad&-8796093022208 != -1618481116086272 {
		Y = w
		goto o
	}
	aV = Fn2616(m, base.I32_wrap_i64(ad))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(aV)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ae
	a4 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = a4
	Fn2613(m, s, v, e)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = aW
o:
	Z = v + 1
	if g != Z {
		u = u + 8
		v = Z
		w = Y
		goto n
	}
m:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(s)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	Fn1489(m, b+144, b+80, 1056104, b+64)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
p:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	ba = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	Fn1722(m, b+144, b+48, b+32, b+16, b)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		m.G0 = b + 2288
		return
	}
a:
	return
d:
	am = Fn2538(m, y, 37)
	a = m.M
	c = am
	goto e
g:
	aJ = Fn2538(m, S, 7)
	a = m.M
	l = aJ
	goto h
i:
	V = T
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(W)
	goto p
}
func Fn339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var I, b, J, K, L, N, r, O, P, Q, i, j, k, R, S, T int32
	var s, t, l, e, U, V, W, X, d, u, Y, f, v, Z, w, aa int32
	var n, x, y, ab, ac, z, ad, ae, af, o, p, q, ag int32
	var g, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, az, aA, aB, aC, A, B, C, D, E, h, F, aD, aE int64
	var G, H, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, c, aR float64
	I = m.G0
	b = I - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(J-(b+304)) < 131073 {
		goto d
	}
	Fn936(m, b+304)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	Fn326(m, b+288, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(l1)
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	r = N + l1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2848)))
	if O != 7 {
		goto i
	}
	aP = *(*float64)(unsafe.Add(a, uint32(r)+2840))
	if base.I32_trunc_sat_f64_u(aP) == 0 {
		goto j
	}
i:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	Fn331(m, b+224, l1, b+208, b+192, b+176, b+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto k
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	i = b + 144
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto e
	}
	if j&2147483519 == 67 {
		goto e
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aQ) != 0) != 0 {
		k = i
		goto l
	}
e:
	k = b + 128
l:
	at = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
b:
	m.G0 = b + 2352
	return
a:
	return
m:
	Fn2536(m, 42, 67584)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if R == 0 {
		goto m
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	Fn1564(m, b+272, b+112, 88808, b+96, 1281176, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 2
	s = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[2]))))
	l = s * 12
	e = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	if uint32(U) <= uint32(e) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3]))) = e + t
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	W = 72
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(e)>>4)))) = uint8(W)
	d = e
o:
	u = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Y + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	v = b + 80
	c = *(*float64)(unsafe.Add(a, uint32(v)))
	A = *(*int64)(unsafe.Add(a, uint32(v)+8))
	B = A + -1
	if 3 < uint64(B) {
		goto c
	}
	switch base.I32_wrap_i64(B) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto p
	}
	C = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(C) {
		goto q
	}
	D = C
r:
	h = D
f:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	z = ac + d
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	if h == 0 {
		goto s
	}
	F = h
t:
	*(*int64)(unsafe.Add(a, uint32(z+ab)+16)) = F
	aD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	Fn2647(m, b+240, b+64, 88840, 1281248)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn2647(m, b+256, b+48, 89176, 1281320)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	Fn2613(m, d, 1, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(d)
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto u
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	o = b + 16
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto g
	}
	if p&2147483519 == 67 {
		goto g
	}
	aR = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aR) != 0) != 0 {
		q = o
		goto v
	}
g:
	q = b
v:
	aL = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto b
k:
	av = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto b
n:
	X = Fn2538(m, t, 72)
	a = m.M
	d = X
	goto o
c:
	h = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto f
p:
	if base.F64_ge(c, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	y = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
x:
	h = base.I64_extend_i32_u(y) | -2212217395085312
	goto f
q:
	D = 9221120237041090560
	goto r
h:
	Z = 0
	w = Fn2516(m, Z, 4)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	n = w + aa
	E = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(n))) = base.F64_lt(c, float64(0))
	if uint64(E) < 4294967296 {
		goto y
	}
	x = 2
z:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	y = w
	goto x
y:
	x = 1
	goto z
s:
	F = -2243003720663040
	goto t
u:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	goto b
}
func Fn341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, n, o, S, p, q, T, U, V, r int32
	var s, t, u, W, v, w int32
	var x, X, Y, y, Z, aa, ab, ac, z, g, ad, ae, af, ag, ah, ai int64
	var aj, A, ak, d, B, h, C, f, D, i, E, c, j, F, G, H float64
	var k, I, al, e, J, l, K float64
	L = m.G0
	b = L - 2176
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(N-(b+112)) < 131073 {
		goto c
	}
	Fn936(m, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P != 7 {
		goto d
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aj) != 0 {
		goto d
	}
	c = float64(0)
f:
	z = 1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(l2))) = c
	j = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = j
	if uint64(z) < uint64(g+-1) {
		goto g
	}
	F = float64(0)
	if base.F64_gt(j, F)|base.F64_lt(j, F) == 1 {
		goto e
	}
b:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 2176
	return
a:
	return
d:
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn2647(m, b+2160, b+64, 88048, 1410344)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	A = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = A
	if y == 1 {
		d = A
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn1034(m, b+2160, b+48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	d = ak
h:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
j:
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn1034(m, b+80, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
l:
	c = base.F64_convert_i32_s(o & (q ^ -1))
	goto f
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto m
	}
	B = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), B)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto n
	}
	C = h
o:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
m:
	o = n
	goto j
n:
	C = base.F64_add(h, B)
	goto o
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		p = 0
		goto p
	}
	D = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), D)), f)
	if base.F64_lt(i, float64(0)) != 0 {
		goto q
	}
	E = i
r:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
p:
	q = p
	goto l
q:
	E = base.F64_add(i, D)
	goto r
e:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	r = V + l1
	G = *(*float64)(unsafe.Add(a, uint32(r)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = G
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(s) & 255
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == U {
		goto s
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
t:
	if s&255 == 1 {
		e = G
		goto u
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	Fn1034(m, b+2160, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	e = al
u:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
w:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_s(w | u)
	goto b
g:
	if g == 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	T = Fn2522(m, b+16)
	a = m.M
	if T == 0 {
		goto b
	}
	goto e
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		t = 0
		goto x
	}
	H = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), H)), c)
	if base.F64_lt(k, float64(0)) != 0 {
		goto y
	}
	I = k
z:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
x:
	u = t
	goto t
y:
	I = base.F64_add(k, H)
	goto z
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		v = 0
		goto A
	}
	J = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), J)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto B
	}
	K = l
C:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
A:
	w = v
	goto w
B:
	K = base.F64_add(l, J)
	goto C
}
func Fn363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Y, b, Z, aa, v, w, x, l, g, ab, ac, ad, ae, c, af, h int32
	var y, z, ag, A, ah, B, n, ai, aj, C, ak, e, al, D, am, E int32
	var F, an, ao, ap, G, aq, H, I, ar, as, at, o, p, q, J, K int32
	var r, i, au, av, aw, ax, f, ay, L, j, N, O, az, P, Q, aA int32
	var R, aB, aC, aD, S, aE, aF, aG, s, t, u int32
	var T, U, V, aH, aI, W, aJ, aK, X, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, d, k, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, a8 int64
	var a9, ba, bb, bc, bd float64
	Y = m.G0
	b = Y - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(Z-(b+320)) < 131073 {
		goto d
	}
	Fn936(m, b+320)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
d:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[2]))))
	l = w * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	if uint32(ab) <= uint32(g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3]))) = g + x
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = 37
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(g)>>4)))) = uint8(ad)
	c = g
j:
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(af+c))) = l1
	h = c + 32
	y = 0
k:
	z = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	A = ag + h
	*(*uint8)(unsafe.Add(a, uint32(A+-16))) = uint8(z)
	U = 0
	*(*int64)(unsafe.Add(a, uint32(A+-24))) = U
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	B = ah + h
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(B+-8))) = U
	n = y + 2
	if 2 != n {
		h = h + 32
		y = n
		goto k
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	C = aj + c + n<<4
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(ai)
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ak+c)+4)) = 3
	e = v + c
	a9 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = a9
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(V)
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto a
	}
	al = 0
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	if D == al {
		goto a
	}
	if uint32(c) < uint32(D) {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	E = int32(uint32(c) >> 5)
	F = am + E&134217472 + E&224
	aH = *(*int64)(unsafe.Add(a, uint32(F)))
	aI = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if aH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aI^-1) == 0 {
		goto a
	}
l:
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(c)>>9)))) = uint8(ao)
a:
	ba = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ba
	W = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(W)
	if uint32(base.I32_wrap_i64(W)) < 3 {
		goto b
	}
	ap = 0
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	if G == ap {
		goto b
	}
	if uint32(c) < uint32(G) {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	H = int32(uint32(c) >> 5)
	I = aq + H&134217472 + H&224
	aJ = *(*int64)(unsafe.Add(a, uint32(I)))
	aK = *(*int64)(unsafe.Add(a, uint32(I)+16))
	if aJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aK^-1) == 0 {
		goto b
	}
m:
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(c)>>9)))) = uint8(as)
b:
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if X == 0 {
		goto n
	}
	if X != 7 {
		goto f
	}
	bb = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bb) != 0 {
		goto f
	}
n:
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == 0 {
		goto o
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	o = b + 16
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto g
	}
	if p&2147483519 == 67 {
		goto g
	}
	bc = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bc) != 0) != 0 {
		q = o
		goto p
	}
g:
	q = b
p:
	aP = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
c:
	m.G0 = b + 2368
	return
e:
	return
i:
	ae = Fn2538(m, x, 37)
	a = m.M
	c = ae
	goto j
f:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[2]))))
	r = J * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	au = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	if uint32(au) <= uint32(i) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3]))) = i + K
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = 72
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(i)>>4)))) = uint8(aw)
	f = i
r:
	ay = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	j = L + f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	N = f + 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	base.MemoryFill(m, L+N, int32(0), int32(32))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(v+f))) = O
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(f)
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = Fn2516(m, O, 6)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	R = Q + aA
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(R))) = P + 31
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(Q)
	aB = 0
	aC = Fn2516(m, aB, 6)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	S = aC + aD
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(S))) = P + 28
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	aT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	Fn362(m, b+192, b+176, aE, b+160, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aG == 0 {
		goto s
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	s = b + 48
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t < 6 {
		goto h
	}
	if t&2147483519 == 67 {
		goto h
	}
	bd = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bd) != 0) != 0 {
		u = s
		goto t
	}
h:
	u = b + 32
t:
	a5 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	goto c
o:
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto c
q:
	ax = Fn2538(m, K, 72)
	a = m.M
	f = ax
	goto r
s:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto c
}
func Fn384(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, i, e, z, A, B, C, D, E, F, j, k int32
	var l, G, H int32
	var n, f, I, J, K, L, N, o, p, O, P, Q, R, S, q, T int64
	var U, V, W, X int64
	var d, r, Y, g, s, c, t, h, u float64
	v = m.G0
	b = v - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(w-(b+192)) < 131073 {
		goto c
	}
	Fn936(m, b+192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	i = y + l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	d = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = d
	f = base.I64_extend_i32_u(e) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f
	if 1 < uint32((e+-1)&255) {
		goto f
	}
	r = float64(0)
	if base.F64_gt(d, r)|base.F64_lt(d, r) == 1 {
		goto d
	}
	g = d
g:
	s = float64(0)
	if base.F64_gt(g, s)|base.F64_lt(g, s) == 1 {
		goto e
	}
b:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 2256
	return
a:
	return
h:
	Fn2536(m, 42, 67584)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto h
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn1172(m, b+176, b+64, b+48, -1554927784)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if Q == 1 {
		j = b + 176
		goto i
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	Fn1034(m, b+128, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = b + 128
i:
	c = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
k:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(l | 134217730)
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn1564(m, b+2240, b+16, 32888, b, 1123064, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
l:
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	N = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	C = Fn2522(m, b+96)
	a = m.M
	if C == 0 {
		goto b
	}
	goto e
d:
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	Fn2647(m, b+2240, b+80, 87848, 1122992)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	g = base.F64_convert_i32_u(base.B2i32(B == 7) & base.B2i32(base.I32_trunc_sat_f64_u(Y) == 0))
	goto g
f:
	if e&255 == 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	z = Fn2522(m, b+112)
	a = m.M
	if z == 0 {
		goto l
	}
	goto d
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		k = 0
		goto m
	}
	t = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), t)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto n
	}
	u = h
o:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
m:
	l = k
	goto k
n:
	u = base.F64_add(h, t)
	goto o
}
func Fn385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, G, i, l, H, I, J, K, L, n, o, p, j, e int32
	var N, O, P, d, f, q, Q, r, R, k, s, t, S, T, u, U int32
	var V, W, X int32
	var g, v, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, w, x, y int64
	var z, A, h, B, C, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, av, D int64
	var aw, ax, c float64
	E = m.G0
	b = E - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(F-(b+288)) < 131073 {
		goto c
	}
	Fn936(m, b+288)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	l = i + l1
	aw = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aw
	v = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Fn2647(m, b+256, b+176, 94760, 1266920)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if I != 72 {
		goto g
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+256))
	J = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(ax))+12))
	if J == 0 {
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn2647(m, b+240, b+96, 68536, 1266992)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	Fn1715(m, b+208, b+80, b+64, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto i
	}
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
j:
	m.G0 = b + 2336
	return
a:
	return
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	Fn2647(m, b+224, b+160, 68536, 1476152)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn1715(m, b+208, b+144, b+128, b+112)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
h:
	n = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	o = 72
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[2]))))
	j = n * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	if uint32(N) <= uint32(e) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3]))) = e + p
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(e)>>4)))) = uint8(o)
	d = e
l:
	f = i + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	q = b + 32
	c = *(*float64)(unsafe.Add(a, uint32(q)))
	w = *(*int64)(unsafe.Add(a, uint32(q)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	y = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(y) {
		goto n
	}
	z = y
o:
	h = z
e:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	u = T + d
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	if h == 0 {
		goto p
	}
	B = h
q:
	*(*int64)(unsafe.Add(a, uint32(u+S)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(d)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	Fn1169(m, b+208, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
k:
	P = Fn2538(m, p, o)
	a = m.M
	d = P
	goto l
b:
	h = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
m:
	if base.F64_ge(c, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	t = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
s:
	h = base.I64_extend_i32_u(t) | -2212217395085312
	goto e
n:
	z = 9221120237041090560
	goto o
f:
	Q = 0
	r = Fn2516(m, Q, 4)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	k = r + R
	A = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(A) < 4294967296 {
		goto t
	}
	s = 2
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	t = r
	goto s
t:
	s = 1
	goto u
p:
	B = -2243003720663040
	goto q
i:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto j
}
func Fn418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, A, d, B, l, n, o, p, q, r, C, D, E int32
	var F, G, H, I, J int32
	var K, h, L, N, f, g, O, P, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, ab, s int64
	var ac, i, ad, c, t, j, u, e, v, k, w, ae float64
	x = m.G0
	b = x - 4288
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(y-(b+144)) < 131073 {
		goto b
	}
	Fn936(m, b+144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if K != 1 {
		goto c
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(ac, float64(0)) != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	d = A + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+656)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = h
	i = *(*float64)(unsafe.Add(a, uint32(d)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = i
	if h == 1 {
		c = i
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	Fn1034(m, b+2224, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	c = ad
e:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
g:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+656)) = uint8(o)
	p = n << (uint(o) % 32)
	e = base.F64_convert_i32_s(p)
	*(*float64)(unsafe.Add(a, uint32(d)+648)) = e
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		r = p
		goto h
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		q = 0
		goto i
	}
	v = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), v)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto j
	}
	w = k
k:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
i:
	r = q
h:
	if r&62914560 != 0 {
		goto l
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+656)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(d)+648)) = 4706261610602168320
l:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l3))) = i
c:
	if 33030144 <= uint32(b+2240) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(D-(b+2240)) < 131073 {
		goto d
	}
	Fn936(m, b+2240)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = f
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	Fn381(m, b+2192, l1, b+112, b+96, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn733(m, b+2192, l1, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(l2))) = V
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H != 7 {
		goto m
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ae) == 0 {
		goto n
	}
m:
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn729(m, b+2240, b+32, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn752(m, b+2240, l1, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
n:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 4288
	return
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		l = 0
		goto o
	}
	t = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), t)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto p
	}
	u = j
q:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
o:
	n = l
	goto g
p:
	u = base.F64_add(j, t)
	goto q
j:
	w = base.F64_add(k, v)
	goto k
}
func Fn479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, h, i, v, w, x, y, d, z int32
	var e, f, g int32
	var c, A, B, C, D, E, F, j, k, G, H, I, J, K, L, N int64
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, l, n, ae float64
	o = m.G0
	b = o - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(p-(b+240)) < 131073 {
		goto c
	}
	Fn936(m, b+240)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn2647(m, b+224, b+144, 82720, 1106000)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if s != 0 {
		goto d
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(ad) != 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn2647(m, b+208, b+112, 82744, 1106072)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn2647(m, b+192, b+96, 82760, 1106144)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+208))
	j = *(*int64)(unsafe.Add(a, uint32(b)+200))
	n = *(*float64)(unsafe.Add(a, uint32(b)+192))
	k = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if k != 1 {
		goto g
	}
	if j != 1 {
		goto b
	}
	if base.F64_ne(l, n) != 0 {
		goto b
	}
e:
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn2647(m, b+160, b+48, 82776, 1106216)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	d = b + 176
i:
	T = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	U = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto j
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto f
	}
	if f&2147483519 == 67 {
		goto f
	}
	ae = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ae) != 0) != 0 {
		g = e
		goto k
	}
f:
	g = b
k:
	Z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
l:
	m.G0 = b + 2288
	return
a:
	return
b:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn2647(m, b+160, b+32, 82744, 1106288)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
d:
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	Fn2647(m, b+208, b+128, 82720, 1106360)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = b + 208
	goto i
g:
	h = base.I32_wrap_i64(j)
	i = base.I32_wrap_i64(k)
	if i&-129 != 67 {
		goto m
	}
	if h&-129 == 67 {
		goto n
	}
m:
	if i != h {
		goto b
	}
	if base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(n) {
		goto e
	}
	goto b
n:
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	v = Fn2629(m, b+80, b+64)
	a = m.M
	if v == 0 {
		goto b
	}
	goto e
j:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto l
}
func Fn530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, y, c, z, A, B, C, D, E, F, d, G, e int32
	var f, H, I, J, g, K, h, i, L, N int32
	var O, j, P, Q, R, S, k, l, T, U, V, W, X, n, Y, Z int64
	var aa, ab, o, p, ac, ad, ae, af, q, ag, ah, r, ai, aj, s int64
	var ak, al, t, am, an, ao, u, ap, aq, ar float64
	v = m.G0
	b = v - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(w-(b+192)) < 131073 {
		goto d
	}
	Fn936(m, b+192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	c = y + l1
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1824)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	ak = *(*float64)(unsafe.Add(a, uint32(c)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*float64)(unsafe.Add(a, uint32(c)+1800))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1808)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = al
	if j != 1 {
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
g:
	t = *(*float64)(unsafe.Add(a, uint32(b)+160))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1808)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+1800)) = base.F64_add(t, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = t
	am = *(*float64)(unsafe.Add(a, uint32(c)+1832))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = am
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1840)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	Fn1718(m, b+2240, b+96, b+80, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1824)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	an = *(*float64)(unsafe.Add(a, uint32(c)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*float64)(unsafe.Add(a, uint32(c)+1800))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1808)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = ao
	if n != 1 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
e:
	u = *(*float64)(unsafe.Add(a, uint32(b)+128))
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1808)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+1800)) = base.F64_add(u, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = u
	ap = *(*float64)(unsafe.Add(a, uint32(c)+1848))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ap
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1856)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	ac = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	Fn1718(m, b+2240, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+1848)) = aq
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+1856)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto b
	}
	F = 0
	d = *(*int32)(unsafe.Add(a, _consts[6]))
	if d == F {
		goto b
	}
	if uint32(l1) < uint32(d) {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	e = int32(uint32(l1) >> 5)
	f = G + e&134217472 + e&224
	ag = *(*int64)(unsafe.Add(a, uint32(f)))
	ah = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if ag&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ah^-1) == 0 {
		goto b
	}
i:
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(H+int32(uint32(l1)>>9)))) = uint8(I)
b:
	ar = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+1832)) = ar
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+1840)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto c
	}
	J = 0
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	if g == J {
		goto c
	}
	if uint32(l1) < uint32(g) {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	h = int32(uint32(l1) >> 5)
	i = K + h&134217472 + h&224
	ai = *(*int64)(unsafe.Add(a, uint32(i)))
	aj = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if ai&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aj^-1) == 0 {
		goto c
	}
j:
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(l1)>>9)))) = uint8(N)
c:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2256
	return
a:
	return
f:
	R = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	Fn1022(m, b+160, b+112)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	Fn1022(m, b+128, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, y, c, d, e, z, A, B, C, D, E, f int32
	var g, h int32
	var j, k, l, F, G, H, I, J, K, i, L, N, O, P, Q, n int64
	var R, S, T, o, U, p, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag int64
	var ah, ai, q, r, aj, ak, s, t, al float64
	u = m.G0
	b = u - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(v-(b+192)) < 131073 {
		goto e
	}
	Fn936(m, b+192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x != 7 {
		goto b
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto k
	}
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	c = b + 128
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto f
	}
	if d&2147483519 == 67 {
		goto f
	}
	ai = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ai) != 0) != 0 {
		e = c
		goto l
	}
f:
	e = b + 112
l:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
d:
	m.G0 = b + 2240
	return
a:
	return
b:
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn2647(m, b+176, b+96, 4488, 1168928)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = i
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l3))) = L
	if 1 < uint64(i+-1) {
		goto m
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto g
	}
c:
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(p+-1) {
		goto n
	}
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E == 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto j
	}
	if g&2147483519 == 67 {
		goto j
	}
	al = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(al) != 0) != 0 {
		h = f
		goto q
	}
j:
	h = b
q:
	ad = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
g:
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn2647(m, b+144, b+64, 87808, 1168784)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	if n != 1 {
		goto r
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_eq(aj, float64(5)) != 0 {
		goto c
	}
r:
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn2647(m, b+144, b+48, 87808, 1168856)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	if o != 1 {
		goto b
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_ne(ak, float64(27)) != 0 {
		goto b
	}
	goto c
m:
	if i == 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	A = Fn2522(m, b+80)
	a = m.M
	if A == 0 {
		goto c
	}
	goto g
h:
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	goto o
n:
	if p == 0 {
		goto i
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	D = Fn2522(m, b+32)
	a = m.M
	if D == 0 {
		goto i
	}
	goto h
p:
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto d
}
func Fn571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, g, q, r, s, t, u, v, w, d, e, f int32
	var c, h, x, y, i, z, A, B, C, D, E, F, G, H, I, J int64
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, af int64
	var ag, j, k, ah float64
	l = m.G0
	b = l - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(n-(b+320)) < 131073 {
		goto b
	}
	Fn936(m, b+320)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	g = p + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	ag = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ag
	if h != 6 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	Fn1540(m, b+224, b+144)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(i+-1) {
		goto g
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+224))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto c
	}
d:
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn1726(m, b+272, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
h:
	W = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
i:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto j
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto e
	}
	if e&2147483519 == 67 {
		goto e
	}
	ah = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ah) != 0) != 0 {
		f = d
		goto k
	}
e:
	f = b
k:
	ac = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
l:
	m.G0 = b + 2368
	return
a:
	return
f:
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	Fn2647(m, b+240, b+208, 67064, 1471760)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	Fn1715(m, b+288, b+192, b+176, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto i
c:
	B = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	Fn2647(m, b+256, b+112, 67064, 1201544)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn1715(m, b+272, b+96, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
g:
	if i == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	q = Fn2522(m, b+128)
	a = m.M
	if q == 0 {
		goto d
	}
	goto c
j:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto l
}
func Fn653(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, P, Q, u, R, S, T, v, U, w, x, k, f, V int32
	var W, X, Y, g, Z, aa, h, y, z, A, B, d, ab, C, ac, ad int32
	var c, ae, e, l, D, n, af, ag, ah, o, p, q, ai, aj, E, F int32
	var ak, al, am, an int32
	var i, ao, ap, aq, ar, as, at, r, G, H, au, I, av, aw, ax, ay int64
	var az, aA, aB, aC, aD int64
	var aE, s, aF, J, j, K, aG, t, L, aH float64
	N = m.G0
	b = N - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(O-(b+160)) < 131073 {
		goto b
	}
	Fn936(m, b+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q == 7 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
d:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	Fn2647(m, b+128, b+96, 87808, 1410560)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+128))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	J = base.F64_convert_i32_u(base.B2i32(aq == 1) & base.F64_eq(aF, float64(22)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = J
	j = J
e:
	K = float64(0)
	if base.F64_gt(j, K)|base.F64_lt(j, K) != 0 {
		t = j
		goto f
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	Fn2647(m, b+128, b+80, 87880, 1410632)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+128))
	t = base.F64_convert_i32_u(base.B2i32(T != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aG) != 0))
f:
	L = float64(0)
	if base.F64_gt(t, L)|base.F64_lt(t, L) != 0 {
		goto g
	}
	at = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	v = b + 144
	U = 4
	w = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[2]))))
	k = w * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	if uint32(V) <= uint32(f) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3]))) = f + x
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = 7
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(f)>>4)))) = uint8(X)
	g = f
i:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(g)
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	h = aa + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(U)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	y = g + 16
	z = 2147483647
	if uint32(y) < uint32(z) {
		goto j
	}
	A = z
k:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*float64)(unsafe.Add(a, uint32(b)+144))
	d = B + base.I32_trunc_sat_f64_u(aH)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 117901057
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = r
	ab = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ab)
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[21])))
	if C != 0 {
		goto l
	}
	ac = 0
	ad = m.G0
	c = ad - 32
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[22])))
	l = Fn2607(m, e, e)
	a = m.M
	D = e << 3
	if D == ac {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(n+l)+4))
	base.MemoryCopy(m, n+af, n+110112, D)
m:
	if e < 1 {
		goto n
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	o = 110112
	p = ag
	q = ah
o:
	G = *(*int64)(unsafe.Add(a, uint32(q+o)))
	if G&-8796093022208 != -1618481116086272 {
		E = q
		goto p
	}
	ai = Fn2616(m, base.I32_wrap_i64(G))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(ai)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
	au = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = au
	Fn2613(m, l, p, c)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aj
p:
	F = p + 1
	if e != F {
		o = o + 8
		p = F
		q = E
		goto o
	}
n:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(l)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	av = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	Fn1489(m, b+128, b+64, 1071944, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
q:
	if at == 0 {
		goto r
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	Fn1564(m, b+128, b+32, 87880, b+16, 1410704, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
g:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	Fn2647(m, l0, b, 87832, 1410776)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		m.G0 = b + 2208
		return
	}
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = base.I32_trunc_sat_f64_u(aE)
	if u != 0 {
		goto s
	}
	s = float64(0)
t:
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	if u == 0 {
		j = s
		goto e
	}
	goto d
s:
	s = float64(1)
	goto t
r:
	Fn2536(m, 42, 67584)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = Fn2538(m, x, 7)
	a = m.M
	g = Y
	goto i
j:
	A = y
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(C)
	goto q
}
func Fn660(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, P, Q, g, n, o, j, h, R, S, T, U, c, V, p int32
	var W, q, X, e, k, Y, r, Z, s, t, aa, ab, u, v, i, w int32
	var ac, ad, f, x, ae, y, af, z, A, ag, ah, ai, B, aj, ak, C int32
	var al, am, an, D, ao, E, ap int32
	var d, F, aq, ar, G, as, at, au, av, aw, ax, H, ay, I, az, J int64
	var aA, aB, aC, aD, aE, aF, aG, K int64
	var L, l, N, aH, aI float64
	O = m.G0
	b = O - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(P-(b+208)) < 131073 {
		goto f
	}
	Fn936(m, b+208)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[2]))))
	j = n * 12
	h = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	if uint32(R) <= uint32(h) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3]))) = h + o
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	T = 37
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(h)>>4)))) = uint8(T)
	c = h
i:
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(V+c))) = l1
	p = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	q = W + c + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(p)
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(X+c)+4)) = 1
	e = g + c
	L = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = L
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(F)
	k = base.I32_wrap_i64(F)
	if uint32(k) < 3 {
		goto c
	}
	Y = 0
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	if r == Y {
		goto c
	}
	if uint32(c) < uint32(r) {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
	s = int32(uint32(c) >> 5)
	t = Z + s&134217472 + s&224
	aq = *(*int64)(unsafe.Add(a, uint32(t)))
	ar = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if aq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ar^-1) == 0 {
		goto c
	}
j:
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(c)>>9)))) = uint8(ab)
c:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = g + u
	l = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[23])))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = l
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
	if i != 1 {
		goto k
	}
	if G != 1 {
		goto a
	}
	if base.F64_ne(l, N) != 0 {
		goto a
	}
d:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	m.G0 = b + 2272
	return
b:
	return
h:
	U = Fn2538(m, o, 37)
	a = m.M
	c = U
	goto i
g:
	x = g + f
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[24]))) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[23]))) = L
	if uint32(k) < 3 {
		goto e
	}
	ae = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	if y == ae {
		goto e
	}
	if uint32(f) < uint32(y) {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	z = int32(uint32(f) >> 5)
	A = af + z&134217472 + z&224
	aw = *(*int64)(unsafe.Add(a, uint32(A)))
	ax = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if aw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(ax^-1) == 0 {
		goto e
	}
l:
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(f)>>9)))) = uint8(ah)
e:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	B = g + ai
	aH = *(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aH
	H = int64(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	ay = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	Fn2647(m, b+176, b+80, 71736, 1188368)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	C = g + ak
	aI = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aI
	I = int64(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	az = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	Fn2647(m, b+144, b+64, 71328, 1188440)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[10]))
	D = Fn2516(m, am, 6)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	E = D + ao
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E))) = an + 864
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(D)
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	aA = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	Fn1722(m, b+2256, b+48, b+32, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto d
a:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	f = ad
	goto g
k:
	w = base.I32_wrap_i64(G)
	if i&127 != 67 {
		goto m
	}
	if w&-129 == 67 {
		goto n
	}
m:
	if i != w {
		f = u
		goto g
	}
	if base.I32_trunc_sat_f64_u(l) != base.I32_trunc_sat_f64_u(N) {
		goto a
	}
	goto d
n:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	ac = Fn2629(m, b+112, b+96)
	a = m.M
	if ac != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn682(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, b, V, W, v, X, w, x, l, i, Y, Z, aa, ab, j, ac int32
	var ad, k, y, z, A, n, d, ae, af, B, ag, ah, e, ai, g, o int32
	var C, p, aj, ak, al, q, r, s, am, an, D, E, ao, c, t, F int32
	var ap, G, aq, H, I, ar, as, at, au, av, J, aw, K, L, ax, ay int32
	var az, aA int32
	var f, h, N, O, aB, P, aC, aD, aE, aF, aG, Q, R, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, S, aR, aS, aT int64
	var aU, T, u, aV, aW, aX, aY float64
	U = m.G0
	b = U - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(V-(b+192)) < 131073 {
		goto d
	}
	Fn936(m, b+192)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	v = b + 160
	X = 5
	w = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[2]))))
	l = w * 12
	i = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	if uint32(Y) <= uint32(i) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3]))) = i + x
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = 7
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(i)>>4)))) = uint8(aa)
	j = i
f:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(j)
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	k = ad + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	y = j + 16
	z = 2147483647
	if uint32(y) < uint32(z) {
		goto g
	}
	A = z
h:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = A
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*float64)(unsafe.Add(a, uint32(b)+160))
	d = n + base.I32_trunc_sat_f64_u(aU)
	ae = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(d)+17)) = 117901063
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = h
	af = 5
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(af)
	B = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	if B != 0 {
		goto i
	}
	ag = 0
	ah = m.G0
	e = ah - 32
	m.G0 = e
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[29])))
	o = Fn2607(m, g, g)
	a = m.M
	C = g << 3
	if C == ag {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, uint32(p+o)+4))
	base.MemoryCopy(m, p+aj, p+88872, C)
j:
	if g < 1 {
		goto k
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	q = 88872
	r = ak
	s = al
l:
	N = *(*int64)(unsafe.Add(a, uint32(s+q)))
	if N&-8796093022208 != -1618481116086272 {
		D = s
		goto m
	}
	am = Fn2616(m, base.I32_wrap_i64(N))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(am)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = O
	aB = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = aB
	Fn2613(m, o, r, e)
	a = m.M
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	D = an
m:
	E = r + 1
	if g != E {
		q = q + 8
		r = E
		s = D
		goto l
	}
k:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(o)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	aC = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn1489(m, b+96, b+80, 1058696, b+64)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
n:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	aG = *(*int64)(unsafe.Add(a, uint32(b)+160))
	T = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	c = n + l1
	u = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
	Q = base.I64_extend_i32_u(t)
	if t != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(u) == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = u
q:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn1564(m, b+96, b+48, 4208, b+32, 1134872, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+96))
	S = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(c)+2864)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+2856)) = aX
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto b
	}
	av = 0
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	if J == av {
		goto b
	}
	if uint32(l1) < uint32(J) {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	K = int32(uint32(l1) >> 5)
	L = aw + K&134217472 + K&224
	aR = *(*int64)(unsafe.Add(a, uint32(L)))
	aS = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if aR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aS^-1) == 0 {
		goto b
	}
r:
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(l1)>>9)))) = uint8(ay)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = T
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aY = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	*(*float64)(unsafe.Add(a, uint32(l0))) = aY
	m.G0 = b + 2240
	return
a:
	return
e:
	ab = Fn2538(m, x, 7)
	a = m.M
	j = ab
	goto f
g:
	A = y
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto n
s:
	Fn2536(m, 42, 67584)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2536(m, 42, 67584)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = u
	if t == 0 {
		goto s
	}
	goto q
p:
	aV = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(c)+2856)) = aV
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*uint8)(unsafe.Add(a, uint32(c)+2864)) = uint8(R)
	aW = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = aW
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_extend_i32_u(F) & 255
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto c
	}
	ap = 0
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	if G == ap {
		goto c
	}
	if uint32(l1) < uint32(G) {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	H = int32(uint32(l1) >> 5)
	I = aq + H&134217472 + H&224
	aH = *(*int64)(unsafe.Add(a, uint32(I)))
	aI = *(*int64)(unsafe.Add(a, uint32(I)+16))
	if aH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aI^-1) == 0 {
		goto c
	}
u:
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(l1)>>9)))) = uint8(as)
c:
	if F&255 == 0 {
		goto t
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn1564(m, b+96, b+16, 87960, b, 1134800, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, d, p, q, r, s, t, u, v, w, x, y, z int32
	var c, A, B, e, C, D, E, F, G, H, I, J, K, L, N, O int64
	var f, g, P, Q, R, S, T, U, h, i int64
	var j, V, W, k, X float64
	l = m.G0
	b = l - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(n-(b+208)) < 131073 {
		goto e
	}
	Fn936(m, b+208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	d = 0
	p = Fn2628(m, b+144, d, d)
	a = m.M
	if p != 0 {
		goto h
	}
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
f:
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	Fn2647(m, b+160, b+128, 72696, 1455632)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if E != 1 {
		goto i
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(V, float64(3)) != 0 {
		goto j
	}
i:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn2647(m, b+192, b+112, 72696, 1455704)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if H != 1 {
		goto c
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_ne(W, float64(1)) != 0 {
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	Fn2647(m, b+176, b+96, 94312, 1455776)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	t = Fn2628(m, b+80, 109832, 5)
	a = m.M
	if t == 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	Fn2647(m, b+160, b+64, 68472, 1455848)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	v = Fn2628(m, b+48, 92752, 6)
	a = m.M
	if v != 0 {
		goto g
	}
c:
	if 1 < uint64(e+-1) {
		goto k
	}
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
g:
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	Fn2647(m, b+160, b+16, 97032, 1455920)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn690(m, l2, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z != 7 {
		goto f
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(X) != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 2256
	return
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
j:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto d
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
k:
	if e == 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	w = Fn2522(m, b+32)
	a = m.M
	if w != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, u, v, w, x int32
	var c, d, y, z, A, B, C, D, E, F, G, H, I, J, e, f int64
	var K, L, N, O, P, Q, g, h int64
	var i, R, S, j, T float64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(l-(b+192)) < 131073 {
		goto d
	}
	Fn936(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l3)))
e:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn2647(m, b+144, b+128, 72696, 1408544)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if A != 1 {
		goto h
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.F64_eq(R, float64(8)) != 0 {
		goto i
	}
h:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	Fn2647(m, b+176, b+112, 72696, 1408616)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if D != 1 {
		goto c
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_ne(S, float64(1)) != 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn2647(m, b+160, b+96, 94312, 1408688)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	r = Fn2628(m, b+80, 109832, 5)
	a = m.M
	if r == 0 {
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	Fn2647(m, b+144, b+64, 68472, 1408760)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	t = Fn2628(m, b+48, 92752, 6)
	a = m.M
	if t != 0 {
		goto f
	}
c:
	if 1 < uint64(d+-1) {
		goto j
	}
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) != 1 {
		goto b
	}
f:
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn2647(m, b+144, b+16, 97032, 1408832)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn690(m, l2, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x != 7 {
		goto e
	}
	T = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(T) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = b + 2240
	return
a:
	return
i:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto g
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto g
j:
	if d == 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	u = Fn2522(m, b+32)
	a = m.M
	if u != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn735(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, ag, ah, h, i, r, x, y, s, j, ai, aj, ak, al, e int32
	var am, z, k, A, an, B, ao, t, C, D, ap, aq, E, ar, as, F int32
	var at, G, H, au, av, aw, ax, ay, I, J, K, u, l, az, aA, aB int32
	var g, n, L, aC, N, aD, v, O, P, aE, aF, Q, aG, aH, aI int32
	var f, R, w, aJ, S, T, U, V, o, W, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, X, Y, Z, aa, ab, p, ac, ad, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, ae int64
	var q, c, d float64
	af = m.G0
	b = af - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(ag-(b+272)) < 131073 {
		goto e
	}
	Fn936(m, b+272)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = h + l1
	q = *(*float64)(unsafe.Add(a, uint32(i)+2088))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2096)))
	R = base.I64_extend_i32_u(r)
	if r != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(q) == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = q
m:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	Fn2647(m, b+224, b+64, 68536, 1475864)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	Fn1715(m, b+208, b+48, b+32, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	m.G0 = b + 2320
	return
a:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = q
	if r != 72 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(q))+12))
	if aw == 0 {
		goto n
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	Fn2647(m, b+240, b+176, 68536, 1266200)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	Fn1715(m, b+208, b+160, b+144, b+128)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
l:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[2]))))
	s = x * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	if uint32(ai) <= uint32(j) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3]))) = j + y
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = 72
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(j)>>4)))) = uint8(ak)
	e = j
p:
	am = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	k = z + e
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	A = e + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	base.MemoryFill(m, z+A, int32(0), int32(32))
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	c = *(*float64)(unsafe.Add(a, uint32(b)))
	S = w + -1
	if 3 < uint64(S) {
		goto c
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto q
	}
	T = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(T) {
		goto r
	}
	U = T
s:
	o = U
f:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aq + e
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	if o == 0 {
		goto t
	}
	W = o
u:
	*(*int64)(unsafe.Add(a, uint32(E+ap)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(h+e))) = 1
	*(*float64)(unsafe.Add(a, uint32(i)+2088)) = base.F64_convert_i32_u(e)
	ar = 72
	*(*uint8)(unsafe.Add(a, uint32(i)+2096)) = uint8(ar)
	as = 0
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	if F == as {
		goto g
	}
	if uint32(l1) < uint32(F) {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	G = int32(uint32(l1) >> 5)
	H = at + G&134217472 + G&224
	aK = *(*int64)(unsafe.Add(a, uint32(H)))
	aL = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if aK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aL^-1) == 0 {
		goto g
	}
v:
	au = *(*int32)(unsafe.Add(a, _consts[7]))
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(l1)>>9)))) = uint8(av)
g:
	goto b
o:
	al = Fn2538(m, y, 72)
	a = m.M
	e = al
	goto p
c:
	o = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto f
q:
	if base.F64_ge(c, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	D = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
x:
	o = base.I64_extend_i32_u(D) | -2212217395085312
	goto f
r:
	U = 9221120237041090560
	goto s
h:
	an = 0
	B = Fn2516(m, an, 4)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	t = B + ao
	V = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(c, float64(0))
	if uint64(V) < 4294967296 {
		goto y
	}
	C = 2
z:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = C
	D = B
	goto x
y:
	C = 1
	goto z
t:
	W = -2243003720663040
	goto u
n:
	I = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	J = 72
	K = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[2]))))
	u = I * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	az = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	if uint32(az) <= uint32(l) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3]))) = l + K
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(l)>>4)))) = uint8(J)
	g = l
B:
	n = h + g
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	L = b + 112
	d = *(*float64)(unsafe.Add(a, uint32(L)))
	X = *(*int64)(unsafe.Add(a, uint32(L)+8))
	Y = X + -1
	if 3 < uint64(Y) {
		goto d
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto C
	}
	Z = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(Z) {
		goto D
	}
	aa = Z
E:
	p = aa
i:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = aF + g
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	if p == 0 {
		goto F
	}
	ac = p
G:
	*(*int64)(unsafe.Add(a, uint32(Q+aE)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(g)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	aW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	Fn1169(m, b+208, b+96, b+80)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
A:
	aB = Fn2538(m, K, J)
	a = m.M
	g = aB
	goto B
d:
	p = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto i
C:
	if base.F64_ge(d, float64(0)) == 0 {
		goto H
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
H:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	P = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
I:
	p = base.I64_extend_i32_u(P) | -2212217395085312
	goto i
D:
	aa = 9221120237041090560
	goto E
j:
	aC = 0
	N = Fn2516(m, aC, 4)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	v = N + aD
	ab = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(v))) = base.F64_lt(d, float64(0))
	if uint64(ab) < 4294967296 {
		goto J
	}
	O = 2
K:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = O
	P = N
	goto I
J:
	O = 1
	goto K
F:
	ac = -2243003720663040
	goto G
}
func Fn748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, c, d, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B int32
	var e, f, C, D, g, h, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, Y, i int64
	var j float64
	k = m.G0
	b = k - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(l-(b+224)) < 131073 {
		goto b
	}
	Fn936(m, b+224)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(l1)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	c = o + l1
	d = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2880)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+2816)) = uint8(d)
	f = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+2872)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+2808)) = f
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	Fn2647(m, b+160, b+144, 68624, 1136672)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	j = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = j
	h = g & 4294967295
	if h != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn1564(m, b+208, b+48, 4208, b+32, 1136744, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn1564(m, b+160, b+16, 68624, b, 1137032, 1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l0))) = i
		m.G0 = b + 2272
		return
	}
a:
	return
f:
	Fn2536(m, 42, 67584)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2536(m, 42, 67584)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2536(m, 42, 67584)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2536(m, 42, 67584)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	Fn2647(m, b+176, b+128, 4208, 1136816)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if t == 0 {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn1564(m, b+160, b+112, 4208, b+96, 1136888, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn1564(m, b+160, b+80, 4208, b+64, 1136960, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n, c, o, p, q, r, s, t int32
	var u int32
	var v, w, x, y, z, A, B, C, D, d, E, F, G, H, I, J int64
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, e int64
	var ad, ae, af float64
	f = m.G0
	b = f - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(g-(b+288)) < 131073 {
		goto c
	}
	Fn936(m, b+288)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	Fn2647(m, b+272, b+224, 101680, 1281392)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+272))
	x = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(l4))) = ad
	Fn746(m, b+272, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	Fn740(m, b+256, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if l == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	Fn1564(m, b+240, b+192, 91416, b+176, 1281464, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l6)))
	c = base.I32_trunc_sat_f64_u(ae)
	d = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if d != 0 {
		goto f
	}
	if c != 0 {
		goto b
	}
d:
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	Fn741(m, l5, l1, b+128, b+112, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if q != 7 {
		goto g
	}
	af = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(af) == 0 {
		goto h
	}
g:
	P = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn749(m, b+240, l1, b+80, b+64, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn742(m, b+240, l1, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
h:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto i
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
j:
	m.G0 = b + 2336
	return
a:
	return
e:
	Fn2536(m, 42, 67584)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	Fn1564(m, b+240, b+160, 71048, b+144, 1281536, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
f:
	if d != 7 {
		goto b
	}
	if c == 0 {
		goto d
	}
	goto b
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto j
}
func Fn758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, c, q, r, s, t, u, v int32
	var w int32
	var x, y, z, A, B, d, e, C, D, f, E, F, G, H, I, J int64
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, g int64
	var ad, ae, af float64
	h = m.G0
	b = h - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(i-(b+304)) < 131073 {
		goto c
	}
	Fn936(m, b+304)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	Fn2647(m, b+288, b+224, 101680, 1281896)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+288))
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(l4))) = ad
	Fn746(m, b+288, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	Fn740(m, b+272, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if o == 0 {
		goto e
	}
	d = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	Fn1564(m, b+256, b+192, 87808, b+176, 1281968, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l5)))
	c = base.I32_trunc_sat_f64_u(ae)
	f = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if f != 0 {
		goto f
	}
	if c != 0 {
		goto b
	}
d:
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	Fn741(m, l5, l1, b+128, b+112, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if s != 7 {
		goto g
	}
	af = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(af) == 0 {
		goto h
	}
g:
	P = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn749(m, b+256, l1, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn742(m, b+256, l1, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
j:
	m.G0 = b + 2352
	return
a:
	return
e:
	Fn2536(m, 42, 67584)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	Fn1564(m, b+256, b+160, 71048, b+144, 1282040, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
f:
	if f != 7 {
		goto b
	}
	if c == 0 {
		goto d
	}
	goto b
i:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto j
}
func Fn777(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, J, K, L, n, o, p, k, g, N, O, P, f int32
	var h, q, Q, r, R, l, s, t, S, T, u, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, v, w, x, y, z, A, B, i, C int64
	var e, D, E, F, ae, af, ag, c, ah, ai, aj, ak int64
	var j, d float64
	G = m.G0
	b = G - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(H-(b+352)) < 131073 {
		goto c
	}
	Fn936(m, b+352)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Fn2647(m, l0, b+176, 87808, 1168136)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if Z != 1 {
		goto d
	}
	j = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ne(j, float64(5))&base.F64_ne(j, float64(26))&base.F64_ne(j, float64(27))&base.F64_ne(j, float64(6)) != 0 {
		goto d
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	Fn2647(m, b+336, b+160, 87880, 1168208)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
		ad = *(*int64)(unsafe.Add(a, uint32(b)+336))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ad
		m.G0 = b + 2400
		return
	}
a:
	return
d:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	n = 72
	o = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[2]))))
	k = o * 12
	g = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	if uint32(N) <= uint32(g) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3]))) = g + p
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(g)>>4)))) = uint8(n)
	f = g
h:
	h = L + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	v = 4629841154425225216
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	q = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(q)))
	x = *(*int64)(unsafe.Add(a, uint32(q)+8))
	y = x + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto i
	}
	z = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(z) {
		goto j
	}
	A = z
k:
	i = A
e:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	u = T + f
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	if i == 0 {
		goto l
	}
	C = i
m:
	*(*int64)(unsafe.Add(a, uint32(u+S)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	D = 4629841154425225216
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(f)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	ae = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	Fn830(m, b+336, b+128, b+112, b+96, b+80)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Fn1017(m, b+240, b+64, b+48, b+32, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	Fn2534(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	P = Fn2538(m, p, n)
	a = m.M
	f = P
	goto h
b:
	i = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
i:
	if base.F64_ge(d, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
n:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	t = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
o:
	i = base.I64_extend_i32_u(t) | -2212217395085312
	goto e
j:
	A = 9221120237041090560
	goto k
f:
	Q = 0
	r = Fn2516(m, Q, 4)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	l = r + R
	B = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l))) = base.F64_lt(d, float64(0))
	if uint64(B) < 4294967296 {
		goto p
	}
	s = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	t = r
	goto o
p:
	s = 1
	goto q
l:
	C = -2243003720663040
	goto m
}
func Fn799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, x, y, i, c, z, A, j, k, h, e, B, C int32
	var D, E, d, F, l, f, n, G, H, I, J int32
	var K, L, N, O, o, P, p, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, ac, g, q, ad, ae, af, ag, ah, r int64
	var ai, s, t, aj, ak float64
	u = m.G0
	b = u - 2336
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(v-(b+272)) < 131073 {
		goto c
	}
	Fn936(m, b+272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	Fn2647(m, b+256, b+176, 85488, 1170080)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	y = Fn2628(m, b+160, 4392, 5)
	a = m.M
	if y == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	ai = *(*float64)(unsafe.Add(a, uint32(c)+1416))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ai
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1424)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Fn798(m, b+2320, b, b+144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(p+-1) {
		goto e
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto d
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto f
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
g:
	m.G0 = b + 2336
	return
a:
	return
d:
	j = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[2]))))
	h = j * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	if uint32(B) <= uint32(e) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))) = e + k
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = 72
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(e)>>4)))) = uint8(D)
	d = e
i:
	F = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	f = l + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	n = d + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	base.MemoryFill(m, l+n, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(i+d))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(d)
	aj = *(*float64)(unsafe.Add(a, uint32(c)+1416))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aj
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1424)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn788(m, b+224, b+112)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn525(m, b+208, l1, b+96, b+80, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(c)+1432))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ak
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1440)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	Fn394(m, b+208, l1, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
e:
	if p == 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	A = Fn2522(m, b+128)
	a = m.M
	if A == 0 {
		goto b
	}
	goto d
h:
	E = Fn2538(m, k, 72)
	a = m.M
	d = E
	goto i
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto g
}
func Fn848(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, L, s, N, O, P, Q, R, S, T, t, U, u, v int32
	var k, h, V, W, X, Y, i, Z, aa, j, w, x, y, z, f, ab int32
	var A, ac, ad, d, ae, g, l, B, n, af, ag, ah, o, p, q, ai int32
	var aj, C, D, ak, e int32
	var c, r, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, E, ax int64
	var ay, az, F, aA, G, H, aB, I, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM float64
	J = m.G0
	b = J - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(K-(b+224)) < 131073 {
		goto c
	}
	Fn936(m, b+224)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r == c {
		e = l1
		goto b
	}
	if base.I32_wrap_i64(r) == 2 {
		e = l1
		goto b
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = 0
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aH) != s) == s {
		e = l1
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	Fn2647(m, l0, b+128, 91856, 1152440)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O != 2 {
		goto d
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(aI) == 1 {
		goto e
	}
d:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	Fn2647(m, b+208, b+112, 87560, 1152512)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	Fn2647(m, b+192, b+96, 91864, 1152584)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	Fn1303(m, b+160, b+80, b+64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(aJ, float64(0)) != 0 {
		e = l1
		goto b
	}
e:
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	Fn2647(m, b+160, b+48, 91880, 1152656)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	ax = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	aK = *(*float64)(unsafe.Add(a, uint32(b)+208))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	Fn2647(m, b+160, b+32, 82096, 1152728)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	aA = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	aL = *(*float64)(unsafe.Add(a, uint32(b)+192))
	t = b + 176
	U = 2
	u = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[2]))))
	k = u * 12
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	if uint32(V) <= uint32(h) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3]))) = h + v
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = 7
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(h)>>4)))) = uint8(X)
	i = h
g:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(i)
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	j = aa + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(U)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	w = i + 16
	x = 2147483647
	if uint32(w) < uint32(x) {
		goto h
	}
	y = x
i:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+176))
	f = z + base.I32_trunc_sat_f64_u(aM)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = aL
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = aK
	ab = 2
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ab)
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	if A != 0 {
		goto j
	}
	ac = 0
	ad = m.G0
	d = ad - 32
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[33])))
	l = Fn2607(m, g, g)
	a = m.M
	B = g << 3
	if B == ac {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(n+l)+4))
	base.MemoryCopy(m, n+af, n+91912, B)
k:
	if g < 1 {
		goto l
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	o = 91912
	p = ag
	q = ah
m:
	G = *(*int64)(unsafe.Add(a, uint32(q+o)))
	if G&-8796093022208 != -1618481116086272 {
		C = q
		goto n
	}
	ai = Fn2616(m, base.I32_wrap_i64(G))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(ai)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = H
	aB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aB
	Fn2613(m, l, p, d)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	C = aj
n:
	D = p + 1
	if g != D {
		o = o + 8
		p = D
		q = C
		goto m
	}
l:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(l)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	aC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	Fn1489(m, b+160, b+16, 1060352, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = b + 176
b:
	aF = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	m.G0 = b + 2272
	return
a:
	return
f:
	Y = Fn2538(m, v, 7)
	a = m.M
	i = Y
	goto g
h:
	y = w
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(A)
	e = b + 176
	goto b
}
func Fn849(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y int32
	var c, f, i, z, A, d, j, B, C, D, k, E, F, e, l, G int64
	var H, I int64
	var J, n, o, g, p, q, h float64
	r = m.G0
	b = r - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(s-(b+192)) < 131073 {
		goto d
	}
	Fn936(m, b+192)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f == c {
		goto h
	}
	if f != 7 {
		goto e
	}
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(J) != 0 {
		goto e
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4681829362721357824
i:
	m.G0 = b + 2240
	return
a:
	return
e:
	if base.I32_wrap_i64(f) != 2 {
		goto j
	}
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(i+-1) {
		goto k
	}
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto b
	}
	g = float64(103232)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = g
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	j = 4681829912477171712
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn1201(m, b+176, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
l:
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto i
j:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn2647(m, b+160, b+96, 91880, 1284776)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(k+-1) {
		goto m
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+160))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto c
	}
	h = float64(103232)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = h
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	l = 4681829912477171712
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	Fn1201(m, b+176, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto l
b:
	g = float64(2752)
	goto f
k:
	if i == 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	u = Fn2522(m, b+32)
	a = m.M
	if u == 0 {
		goto b
	}
	g = float64(103232)
	goto f
c:
	h = float64(2752)
	goto g
m:
	if k == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	x = Fn2522(m, b+80)
	a = m.M
	if x == 0 {
		goto c
	}
	h = float64(103232)
	goto g
}
func Fn854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, h, d, e, x, f, g, y, i, j, k, z, A int32
	var l, B, C, D, E, n, F, G int32
	var o, H, I, J, K, p, q, L, c, r, s, N, O, P, Q, R int64
	var S, T, U, V, W, t int64
	var X, Y, Z float64
	u = m.G0
	b = u - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(v-(b+336)) < 131073 {
		goto b
	}
	Fn936(m, b+336)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*float64)(unsafe.Add(a, uint32(l3)))
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if H == 7 {
		goto d
	}
	e = h
e:
	if e == 0 {
		f = h
		goto f
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = x
f:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[34])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + y
	j = g & 65535
	k = j << 3
	I = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	Y = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = Y
g:
	p = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	Fn2647(m, b+304, b+144, 87864, 1288808)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = d + l1
	L = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	Z = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = Z
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = Fn2516(m, B, 6)
	a = m.M
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	n = D + E
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 136
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	s = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn832(m, b+176, b+128, l1, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto h
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
i:
	m.G0 = b + 2384
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(X)
	goto e
c:
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	Fn1558(m, b+288, b+160, 98568, 1288736)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto i
}
func Fn883(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, h, i, B, C, D, E, F, j, k, G, H, l, d, e int32
	var c, n, I, J, o, K, p, L, q, r, s, N, O, P, Q, R int32
	var S, T, U, t, u, f, v, w, V, g, W int32
	var x, X, Y, y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, au, z int64
	var av float64
	_, _, _, _, _ = F, H, I, O, Q
	A = m.G0
	b = A - 2304
	m.G0 = b
	h = -1
	i = 0
g:
	if h == 1 {
		s = i
		goto c
	}
	if 33030144 <= uint32(b+256) {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(B-(b+256)) < 131073 {
		goto d
	}
	Fn936(m, b+256)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Fn2647(m, b+224, b+120, 87984, 1233080)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	if base.I32_wrap_i64(y) != 7 {
		goto h
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.I32_trunc_sat_f64_u(av) == 0 {
		goto b
	}
h:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	Fn2647(m, b+176, b+104, 87880, 1233152)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	j = *(*int32)(unsafe.Add(a, _consts[37]))
	k = j + 1
	*(*int32)(unsafe.Add(a, _consts[37])) = k
	ac = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	G = *(*int32)(unsafe.Add(a, _consts[38]))
	if j < G {
		p = k
		goto e
	}
	H = 0
	l = *(*int32)(unsafe.Add(a, _consts[37]))
	d = *(*int32)(unsafe.Add(a, _consts[38]))
	if l <= d {
		n = d
		goto i
	}
	e = d
j:
	if e != 0 {
		goto k
	}
	c = 8
l:
	if c < l {
		e = c
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = c
	n = c
i:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[39]))
	o = Fn932(m, J, n*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[39])) = o
	if o != 0 {
		goto m
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2304
	return
b:
	goto n
a:
	U = int32(m.ExcTag)
	au = int64(m.ExcVals[0])
	m.ExcPending = 0
	if U == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if s != 0 {
		goto q
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	Fn881(m, b+160, b, b+24, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = P + -1
	goto b
e:
	L = *(*int32)(unsafe.Add(a, _consts[39]))
	q = L + p*164 + -164
	r = b + 140
	if r == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	s = 0
	goto c
m:
	K = *(*int32)(unsafe.Add(a, _consts[37]))
	p = K
	goto e
k:
	c = e << 1
	goto l
r:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = R + -1
	ai = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	Fn2647(m, b+192, b+88, 4488, 1233440)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	Fn763(m, b+144, l1, b+72, b+56, b+40)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
o:
	t = int32(au)
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	v = b + 140
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w == 0 {
		goto f
	}
	if v == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if V == v {
		goto s
	}
	g = 0
t:
	if g != 0 {
		goto u
	}
	Fn21(m, f, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h = g
	i = u
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	g = w
	goto t
}
func Fn885(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, q, r, s, t, u, v, w, x, y, z int32
	var c, A, B, C, D, E, F, d, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, e, T, U, V, W, f, g, h int64
	var X, i, j, k, l float64
	n = m.G0
	a = n - 2288
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, _consts[9]))
	if uint32(o-(a+224)) < 131073 {
		goto d
	}
	Fn936(m, a+224)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = B
	Fn2647(m, a+192, a+144, 4488, 1242296)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = D
g:
	r = *(*int32)(unsafe.Add(b, uint32(a)+216))
	if r != 7 {
		goto h
	}
	X = *(*float64)(unsafe.Add(b, uint32(a)+208))
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto e
	}
h:
	E = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = F
	Fn886(m, a+192, a+128)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if 1 < uint64(d+-1) {
		goto i
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+192))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto f
	}
c:
	R = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = S
	Fn887(m, a+2272, a+32)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	if 1 < uint64(e+-1) {
		goto j
	}
	k = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto b
	}
e:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(b, uint32(l0))) = h
	m.G0 = a + 2288
	return
a:
	return
f:
	I = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = J
	Fn2647(m, a+176, a+96, 87880, 1242368)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = L
	Fn2647(m, a+160, a+80, 87880, 1242440)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Q
	Fn872(m, a+2272, l1, a+64, a+48)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
i:
	if d == 0 {
		goto c
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = H
	t = Fn2522(m, a+112)
	b = m.M
	if t == 0 {
		goto c
	}
	goto f
b:
	V = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = W
	Fn2647(m, a+2272, a, 4488, 1242512)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	goto g
j:
	if e == 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = U
	y = Fn2522(m, a+16)
	b = m.M
	if y != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn888(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, q, r, s, t, u, v, w, x, y, z int32
	var c, A, B, C, D, E, F, d, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, e, T, U, V, W, f, g, h int64
	var X, i, j, k, l float64
	n = m.G0
	a = n - 2288
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, _consts[9]))
	if uint32(o-(a+224)) < 131073 {
		goto d
	}
	Fn936(m, a+224)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = B
	Fn2647(m, a+192, a+144, 4488, 1151936)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = D
g:
	r = *(*int32)(unsafe.Add(b, uint32(a)+216))
	if r != 7 {
		goto h
	}
	X = *(*float64)(unsafe.Add(b, uint32(a)+208))
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto e
	}
h:
	E = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = F
	Fn886(m, a+192, a+128)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if 1 < uint64(d+-1) {
		goto i
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+192))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto f
	}
c:
	R = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = S
	Fn887(m, a+2272, a+32)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	if 1 < uint64(e+-1) {
		goto j
	}
	k = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto b
	}
e:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(b, uint32(l0))) = h
	m.G0 = a + 2288
	return
a:
	return
f:
	I = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = J
	Fn2647(m, a+176, a+96, 87880, 1153664)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = L
	Fn2647(m, a+160, a+80, 87880, 1153736)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Q
	Fn873(m, a+2272, l1, a+64, a+48)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
i:
	if d == 0 {
		goto c
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = H
	t = Fn2522(m, a+112)
	b = m.M
	if t == 0 {
		goto c
	}
	goto f
b:
	V = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = W
	Fn2647(m, a+2272, a, 4488, 1154024)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	goto g
j:
	if e == 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = U
	y = Fn2522(m, a+16)
	b = m.M
	if y != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn950(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, K, L, N, O, k, e, l, P, Q, c, n, i int32
	var R, S, T, o, U, V, W, j int32
	var p, X, q, r, s, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, t int64
	var d, u, v, ai, aj, ak, al, am, an, ao, w, ap, aq int64
	var x, f, y, ar, z, A, g, B, as, at, C, h, D, E, F, G float64
	H = m.G0
	b = H - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(I-(b+192)) < 131073 {
		goto c
	}
	Fn936(m, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	q = X & 4294967167
	if q == 67 {
		goto f
	}
	if q == 67 {
		goto g
	}
	x = float64(0)
h:
	f = x
i:
	y = float64(0)
	if base.F64_gt(f, y)|base.F64_lt(f, y) != 1 {
		g = f
		goto j
	}
	ac = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	Fn1154(m, l0, b+80, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(ar) != 1 {
		goto k
	}
	z = float64(0)
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O == 2 {
		goto m
	}
	A = float64(1)
n:
	g = A
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	B = float64(0)
	if base.F64_gt(g, B)|base.F64_lt(g, B) != 1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 33 {
		goto p
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	e = b + 144
	l = 48
	P = 0
	Q = m.G0
	c = Q - l
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*float64)(unsafe.Add(a, uint32(b+l)))
	i = n + base.I32_trunc_sat_f64_u(as)
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R == P {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if S != 0 {
		goto r
	}
q:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
b:
	v = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	ai = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ai
	o = base.I32_wrap_i64(v)
	if o == 33 {
		goto s
	}
	if o != 6 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
d:
	m.G0 = c + 48
	al = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	U = Fn2628(m, b+32, 64280, 8)
	a = m.M
	h = base.F64_convert_i32_s(U)
u:
	D = float64(0)
	if base.F64_gt(h, D)|base.F64_lt(h, D) != 0 {
		G = h
		goto v
	}
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	Fn947(m, b+2240, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(w+-1) {
		goto w
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	F = float64(0)
	j = base.F64_gt(E, F) | base.F64_lt(E, F) ^ 1
e:
	G = base.F64_convert_i32_u(j)
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = G
o:
	m.G0 = b + 2256
	return
a:
	return
f:
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	Fn1716(m, b+176, b+128, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	L = Fn2628(m, b+96, 64088, 1)
	a = m.M
	f = base.F64_convert_i32_s(L)
	goto i
g:
	x = float64(1)
	goto h
k:
	z = float64(1)
	goto l
m:
	A = z
	goto n
p:
	if k == 6 {
		goto x
	}
	C = float64(0)
y:
	h = C
	goto u
r:
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int64)(unsafe.Add(a, uint32(n+T)))
	if d == 0 {
		u = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn2517(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto d
s:
	aj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	at = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(at))
	goto d
x:
	C = float64(1)
	goto y
w:
	if base.B2i32(w == 0) != 0 {
		j = 1
		goto e
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	W = Fn2522(m, b)
	a = m.M
	j = base.B2i32(W == 0)
	goto e
}
func Fn951(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p, q, r, s, t, u int32
	var c, d, v, w, x, e, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, ac int64
	var f, g float64
	h = m.G0
	a = h - 2400
	m.G0 = a
	if 33030144 <= uint32(a+352) {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, _consts[9]))
	if uint32(i-(a+352)) < 131073 {
		goto c
	}
	Fn936(m, a+352)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	k = Fn1361(m)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = base.F64_convert_i32_u(k)
	d = 7
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	v = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = v
	Fn2647(m, a+320, a+240, 64328, 1049760)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+328))
	if o != 6 {
		goto e
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	Fn1540(m, a+256, a+144)
	b = m.M
	e = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if 1 < uint64(e+-1) {
		goto f
	}
	f = *(*float64)(unsafe.Add(b, uint32(a)+256))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto b
	}
d:
	V = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aa
	Fn1715(m, a+304, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
g:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ac
h:
	m.G0 = a + 2400
	return
a:
	return
e:
	K = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = L
	Fn2647(m, a+272, a+224, 64160, 1052064)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = U
	Fn1722(m, l0, a+208, a+192, a+176, a+160)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
b:
	A = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	Fn2647(m, a+288, a+112, 64160, 1050840)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = J
	Fn1722(m, a+304, a+96, a+80, a+64, a+48)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
f:
	if e == 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	p = Fn2522(m, a+128)
	b = m.M
	if p == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn953(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, e, f, s, t, u, v, w, x, y, z, A, g int32
	var B, C, D, E, F, G int32
	var h, i, c, d, H, I, J float64
	var j, k, K, L, N, O, P, Q, R, S, l, T, U, V, n, o int64
	_, _, _ = v, y, z
	p = m.G0
	b = p - 4240
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(q-(b+144)) < 131073 {
		goto e
	}
	Fn936(m, b+144)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, _consts[44]))
	i = *(*float64)(unsafe.Add(a, _consts[45]))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k != 1 {
		goto i
	}
	if j != 1 {
		goto b
	}
	if base.F64_eq(h, i) != 0 {
		goto c
	}
b:
	P = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn1713(m, b+2192, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	u = *(*int32)(unsafe.Add(a, uint32(b)+2200))
	if u != 0 {
		d = c
		goto d
	}
	if base.I32_trunc_sat_f64_u(c) != 0 {
		d = c
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
j:
	m.G0 = b + 4240
	return
a:
	return
d:
	v = base.B2i32(33030144 <= uint32(b+2192))
	if 33030144 <= uint32(b+2192) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(w-(b+2192)) < 131073 {
		goto f
	}
	Fn936(m, b+2192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	y = 8
	*(*float64)(unsafe.Add(a, _consts[48])) = d
	z = 0
	*(*int64)(unsafe.Add(a, _consts[49])) = 6
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	g = A + l1
	H = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = H
	l = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	T = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn1154(m, b+2192, b+32, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	if 33030144 <= uint32(b+2192) {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(C-(b+2192)) < 131073 {
		goto g
	}
	Fn936(m, b+2192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	*(*float64)(unsafe.Add(a, _consts[52])) = I
	*(*int64)(unsafe.Add(a, _consts[53])) = 6
	J = *(*float64)(unsafe.Add(a, _consts[54]))
	if 33030144 <= uint32(b+2192) {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(E-(b+2192)) < 131073 {
		goto h
	}
	Fn936(m, b+2192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
h:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(J), int32(2))
	a = m.M
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn944(m, l0, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
c:
	d = float64(0)
	goto d
i:
	e = base.I32_wrap_i64(j)
	f = base.I32_wrap_i64(k)
	if f&-129 != 67 {
		goto k
	}
	if e&-129 == 67 {
		goto l
	}
k:
	if f != e {
		goto b
	}
	if base.I32_trunc_sat_f64_u(h) != base.I32_trunc_sat_f64_u(i) {
		goto b
	}
	goto c
l:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	s = Fn2629(m, b+96, b+80)
	a = m.M
	if s != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, v, w, x, y, z, c int32
	var A, d, B, C, D int32
	var e, f, E, F, G, H, I, J, K, L, g, N, O, P, Q, R int64
	var S, T, U, V, W, h, i int64
	var j, k, X, Y, Z float64
	_ = u
	l = m.G0
	b = l - 4288
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(n-(b+192)) < 131073 {
		goto b
	}
	Fn936(m, b+192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	f = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if f != 5 {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn1123(m, l0, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	m.G0 = b + 4288
	return
a:
	return
i:
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	Fn950(m, b+2240, b+144, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(g+-1) {
		goto j
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto d
	}
e:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn1154(m, b+176, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+176))
	u = base.B2i32(33030144 <= uint32(b+2240))
	if 33030144 <= uint32(b+2240) {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(v-(b+2240)) < 131073 {
		goto f
	}
	Fn936(m, b+2240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	*(*float64)(unsafe.Add(a, _consts[48])) = X
	*(*int64)(unsafe.Add(a, _consts[49])) = 6
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	if 33030144 <= uint32(b+2240) {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(x-(b+2240)) < 131073 {
		goto g
	}
	Fn936(m, b+2240)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = z + base.I32_trunc_sat_f64_u(Y)
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[55])) = A
	if f == 195 {
		goto k
	}
	d = 5
l:
	*(*int32)(unsafe.Add(a, _consts[53])) = d
	*(*float64)(unsafe.Add(a, _consts[52])) = base.F64_convert_i32_u(c + 4)
	Z = *(*float64)(unsafe.Add(a, _consts[56]))
	if 33030144 <= uint32(b+2240) {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(B-(b+2240)) < 131073 {
		goto h
	}
	Fn936(m, b+2240)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(Z), int32(2))
	a = m.M
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	Fn944(m, l0, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
d:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn951(m, l0, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
j:
	if g == 0 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	r = Fn2522(m, b+112)
	a = m.M
	if r == 0 {
		goto e
	}
	goto d
k:
	d = 4
	goto l
}
func Fn973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, O, P, Q, R, s, S, t, u, j, f, T, U int32
	var V, W, g, X, Y, h, v, w, x, y, c, Z, aa, ab, z, ac int32
	var ad, d, ae, e, k, A, l, af, ag, ah, n, o, p, ai, aj, B int32
	var C, ak, al, am int32
	var i, an, ao, ap, aq, D, ar, as, at, au, av, aw, ax, q, ay, az int64
	var aA, r, E, F, aB, G, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, H int64
	var I, J, aN, aO, aP float64
	K = m.G0
	b = K - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(L-(b+256)) < 131073 {
		goto c
	}
	Fn936(m, b+256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	Fn1174(m, b+240, b+144, b+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(D+-1) {
		goto f
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+240))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto d
	}
b:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	if q == 0 {
		goto g
	}
	if q != 7 {
		goto e
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(aN) != 0 {
		goto e
	}
g:
	aO = *(*float64)(unsafe.Add(a, uint32(l3)))
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	s = b + 192
	S = 4
	t = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[2]))))
	j = t * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	if uint32(T) <= uint32(f) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3]))) = f + u
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	V = 7
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(f)>>4)))) = uint8(V)
	g = f
i:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(g)
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Y + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(S)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	v = g + 16
	w = 2147483647
	if uint32(v) < uint32(w) {
		goto j
	}
	x = w
k:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+192))
	c = y + base.I32_trunc_sat_f64_u(aP)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aA)
	Z = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(Z)
	aa = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(aa)
	r = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aO
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = r
	ab = 4
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ab)
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[57])))
	if z != 0 {
		goto l
	}
	ac = 0
	ad = m.G0
	d = ad - 32
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[58])))
	k = Fn2607(m, e, e)
	a = m.M
	A = e << 3
	if A == ac {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(l+k)+4))
	base.MemoryCopy(m, l+af, l+64944, A)
m:
	if e < 1 {
		goto n
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	n = 64944
	o = ag
	p = ah
o:
	E = *(*int64)(unsafe.Add(a, uint32(p+n)))
	if E&-8796093022208 != -1618481116086272 {
		B = p
		goto p
	}
	ai = Fn2616(m, base.I32_wrap_i64(E))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(ai)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
	aB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aB
	Fn2613(m, k, o, d)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aj
p:
	C = o + 1
	if e != C {
		n = n + 8
		o = C
		p = B
		goto o
	}
n:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(k)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	aC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn1489(m, b+160, b+64, 1050408, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
q:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aG
e:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn1173(m, b+160, b+32, b+16, b)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		H = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
		*(*int64)(unsafe.Add(a, uint32(l0))) = H
		m.G0 = b + 2304
		return
	}
a:
	return
r:
	Fn2536(m, 42, 64120)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Q == 0 {
		goto r
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Fn1564(m, b+224, b+96, 4392, b+80, 1051128, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
f:
	if D == 0 {
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	P = Fn2522(m, b+112)
	a = m.M
	if P == 0 {
		goto b
	}
	goto d
h:
	W = Fn2538(m, u, 7)
	a = m.M
	g = W
	goto i
j:
	x = v
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
	goto q
}
func Fn1033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, f, e, l, g, n, P, h, o, Q, R, S, p, T, q int32
	var r, s, t, u, v, w, U, x, y, z, A, B, V, C, D, E int32
	var F, i int32
	var W, c, G, j, H, d float64
	var X, Y, I, J, Z, aa, ab, ac, K, ad, ae, af, k, ag, L, ah int64
	var ai, N int64
	O = m.G0
	b = O - 224
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = f + base.I32_trunc_sat_f64_u(W)
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(f+l)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Fn2621(m, b+208, l, b+128)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n != 0 {
		goto d
	}
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn1443(m, b+208, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = g
b:
	m.G0 = b + 224
	return i
d:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = h * 3
	if g<<2+4 <= o {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Q == 0 {
		goto f
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	Fn1617(m, b+208, b+64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(f+S)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(h << (uint(base.B2i32(o < p<<3)) % 32))
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn1443(m, b+192, b+48, b+32)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		i = p + -1
		goto b
	}
a:
	return 0
e:
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(l2)
	ag = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	q = h + -1
	c = *(*float64)(unsafe.Add(a, uint32(b+208)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
h:
	t = f + n
	u = s & q
	v = 2
	w = t + u<<(uint(v)%32)
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(U+1) < uint32(v) {
		C = w
		goto i
	}
	x = u
j:
	y = 1
	z = (x + y) & q
	A = 2
	B = t + z<<(uint(A)%32)
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(A) <= uint32(V+y) {
		x = z
		goto j
	}
	C = B
i:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	Fn2639(m, b+208, b+96, b+80)
	a = m.M
	d = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto c
	}
	F = base.I32_trunc_sat_f64_s(d)
k:
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	i = g
	goto b
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		r = 0
		goto l
	}
	G = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), G)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto m
	}
	H = j
n:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
l:
	s = r
	goto h
m:
	H = base.F64_add(j, G)
	goto n
c:
	if base.F64_lt(d, float64(0)) != 0 {
		goto o
	}
	D = 2147483647
p:
	if base.F64_ne(d, d) != 0 {
		goto q
	}
	E = D
r:
	F = E
	goto k
o:
	D = -2147483648
	goto p
q:
	E = 0
	goto r
}
func Fn1060(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bc, b, h, ag, ah, bd, be, bf, ai, bg, aj, ak, al, z, A, B int32
	var am, C, an, i, ao, D, bh, c, j, bi, bj, bk, E, bl, o, F int32
	var d, bm, bn, bo, bp, bq, G, br, bs, bt, bu, ap, p, H, e, bv int32
	var bw, bx, by, bz, f, k, bA, bB, bC, I, bD, q, J, g, bE, bF int32
	var bG, bH, bI, K, bJ, bK, bL, bM, l, aq, ar, L, as, at, N, O int32
	var au, av, aw, P, Q, R, ax, ay, S, az, aA, aB, T, U, V, aC int32
	var aD, W, aE, X, aF, Y, aG, Z, aH, aI, aJ, aK, r, bN, aL, bO int32
	var aM, s, t, aN, aO, u int32
	var v, aP, aQ, bP, bQ, bR, aR, aa, bS, bT, aS, aT, ab, aU, ac, aV int64
	var aW, w, aX, aY, aZ, bU, bV, bW, a0, ad, bX, bY, a1, a2, ae, a3 int64
	var af, a4, a5, x, a6, a7, a8, bZ, a9, ba int64
	var bb, n, y float64
	_, _, _, _, _, _ = bj, br, bu, bB, bJ, bM
	bc = m.G0
	b = bc - 64
	m.G0 = b
	if l1 != 0 {
		goto j
	}
	h = 33777336
c:
	v = *(*int64)(unsafe.Add(a, uint32(h)+8))
	bb = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	bP = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	ag = Fn2642(m, b+16, b)
	a = m.M
	if ag != 2 {
		ai = ag
		goto k
	}
	if base.I32_wrap_i64(v) == 2 {
		goto a
	}
	if v&4294967167 != 67 {
		goto a
	}
	ah = base.I32_trunc_sat_f64_u(bb)
	if ah == 0 {
		goto l
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*int32)(unsafe.Add(a, uint32(be+ah)))
	ai = base.B2i32(bf == bd)
k:
	if ai == 0 {
		goto a
	}
l:
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = bg
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 == 2 {
		goto m
	}
	ak = 28012
n:
	if l1 == 1 {
		goto o
	}
	al = ak
p:
	if l1 != 0 {
		goto q
	}
	z = 25620
r:
	A = 0
	B = A
	am = A
	C = A
s:
	an = int32(*(*int8)(unsafe.Add(a, uint32(aj+z+B))))
	i = int32(int64(an&127<<(uint(C)%32)) | int64(am))
	ao = B + 1
	if an < 0 {
		B = ao
		am = i
		C = C + 7
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = ao
	D = i << 4
	if uint32(D) < 8193 {
		goto t
	}
	bh = m.G0
	c = bh - 32
	m.G0 = c
	j = D
g:
	bi = *(*int32)(unsafe.Add(a, _consts[6]))
	if bi != 0 {
		goto u
	}
	Fn2540(m)
	a = m.M
	goto g
j:
	switch l1 + -1 {
	case 0:
		h = 33777352
		goto c
	case 1:
		goto v
	default:
	}
	h = 33777384
	goto c
v:
	h = 33777368
	goto c
a:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	m.G0 = b + 64
	return
m:
	ak = 27108
	goto n
o:
	al = 26428
	goto p
q:
	z = al
	goto r
b:
	aq = b + 48
	ar = 2147483647
	if uint32(l) < uint32(ar) {
		goto w
	}
	L = ar
x:
	if i < 1 {
		goto y
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	N = at + z
	O = as
	au = as
z:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[59]))
	P = av
	Q = aw
	R = N + 2 + aw
	ax = av
A:
	ay = 1
	S = Q + ay
	az = int32(*(*int8)(unsafe.Add(a, uint32(N+Q))))
	aA = int32(int64(az&127<<(uint(P)%32)) | int64(ax))
	if az < 0 {
		P = P + 7
		Q = S
		R = R + ay
		ax = aA
		goto A
	}
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = S
	T = S
	U = aB
	V = R
	aC = aB
B:
	aD = 1
	W = T + aD
	aE = int32(*(*int8)(unsafe.Add(a, uint32(N+T))))
	X = int32(int64(aE&127<<(uint(U)%32)) | int64(aC))
	if aE < 0 {
		T = W
		U = U + 7
		V = V + aD
		aC = X
		goto B
	}
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = W
	Y = V
	aG = W
	Z = aF
	aH = aF
C:
	aI = 1
	aJ = aG + aI
	aK = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	r = int32(int64(aK&127<<(uint(Z)%32)) | int64(aH))
	if aK < 0 {
		Y = Y + aI
		aG = aJ
		Z = Z + 7
		aH = r
		goto C
	}
	bN = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = aJ
	if r&1 == bN {
		goto D
	}
	aL = 1
	n = base.F64_neg(base.F64_convert_i32_s((r + aL) >> (uint(aL) % 32)))
E:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto h
	}
	aM = base.I32_trunc_sat_f64_s(n)
F:
	s = at + L + O<<4
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aM
	t = 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = X&t + t
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = X >> (uint(t) % 32)
	aN = aA + au
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	aO = O + t
	if aO != i {
		O = aO
		au = aN
		goto z
	}
y:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(aq))) = a9
	y = base.F64_convert_i32_u(L)
	if l1 != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	*(*float64)(unsafe.Add(a, _consts[61])) = y
	u = 33778220
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	goto a
t:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>3))+uint32(_consts[62]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[2]))))
	H = ap * 12
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3])))
	bv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	if uint32(bv) <= uint32(e) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3]))) = e + p
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	by = 254
	*(*uint8)(unsafe.Add(a, uint32(bx+int32(uint32(e)>>4)))) = uint8(by)
	if p == bw {
		l = e
		goto b
	}
	base.MemoryFill(m, aj+e, int32(0), p)
	l = e
	goto b
I:
	l = G
	goto b
J:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bs
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	bU = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bU) >> 20)
	bt = *(*int32)(unsafe.Add(a, _consts[65]))
	bu = Fn2510(m, bt, 33561962, c)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3]))) = d + o
	bn = *(*int32)(unsafe.Add(a, _consts[5]))
	bo = -2
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(d)>>4)))) = uint8(bo)
	if o == 0 {
		G = d
		goto e
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bq+d, bp, o)
	G = d
	goto e
u:
	bj = 0
	bQ = *(*int64)(unsafe.Add(a, _consts[66]))
	bR = *(*int64)(unsafe.Add(a, _consts[67]))
	aR = bQ + bR
	aa = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	bS = *(*int64)(unsafe.Add(a, _consts[69]))
	if bS < 51 {
		ac = aa
		goto L
	}
	bT = *(*int64)(unsafe.Add(a, _consts[70]))
	aS = bT << 1
	aT = 134217728
	if aS < aT {
		goto M
	}
	ab = aT
N:
	if aa < ab {
		goto O
	}
	aU = aa
P:
	ac = aU
L:
	aV = 134217728
	aW = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(aW) < uint64(aV) {
		goto Q
	}
	w = 0
R:
	aX = 1048576
	if uint64(aX) < uint64(w) {
		goto S
	}
	aY = aX
T:
	if uint64(w) < uint64(ac) {
		goto U
	}
	aZ = ac
V:
	if aR < aZ {
		goto W
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn2559(m, aR)
	a = m.M
W:
	if uint32(j) < 8193 {
		goto X
	}
	bk = Fn2560(m, j, 0)
	a = m.M
	G = bk
	goto e
M:
	ab = aS
	goto N
O:
	aU = ab
	goto P
Q:
	w = int64(uint64(aV-aW) >> 2)
	goto R
S:
	aY = w
	goto T
U:
	aZ = aY
	goto V
X:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[62]))))
	bl = Fn2558(m, E)
	a = m.M
	if bl == 0 {
		goto J
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[2]))))
	F = E * 12
	d = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	if uint32(bm) <= uint32(d) {
		j = o
		goto g
	}
	goto K
H:
	bz = m.G0
	f = bz - 32
	m.G0 = f
	k = p
i:
	bA = *(*int32)(unsafe.Add(a, _consts[6]))
	if bA != 0 {
		goto Y
	}
	Fn2540(m)
	a = m.M
	goto i
Z:
	l = K
	goto b
aa:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bK
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	bZ = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bZ) >> 20)
	bL = *(*int32)(unsafe.Add(a, _consts[65]))
	bM = Fn2510(m, bL, 33561962, f)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = f + 32
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3]))) = g + q
	bF = *(*int32)(unsafe.Add(a, _consts[5]))
	bG = -2
	*(*uint8)(unsafe.Add(a, uint32(bF+int32(uint32(g)>>4)))) = uint8(bG)
	if q == 0 {
		K = g
		goto f
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bI+g, bH, q)
	K = g
	goto f
Y:
	bB = 0
	bV = *(*int64)(unsafe.Add(a, _consts[66]))
	bW = *(*int64)(unsafe.Add(a, _consts[67]))
	a0 = bV + bW
	ad = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	bX = *(*int64)(unsafe.Add(a, _consts[69]))
	if bX < 51 {
		af = ad
		goto ac
	}
	bY = *(*int64)(unsafe.Add(a, _consts[70]))
	a1 = bY << 1
	a2 = 134217728
	if a1 < a2 {
		goto ad
	}
	ae = a2
ae:
	if ad < ae {
		goto af
	}
	a3 = ad
ag:
	af = a3
ac:
	a4 = 134217728
	a5 = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(a5) < uint64(a4) {
		goto ah
	}
	x = 0
ai:
	a6 = 1048576
	if uint64(a6) < uint64(x) {
		goto aj
	}
	a7 = a6
ak:
	if uint64(x) < uint64(af) {
		goto al
	}
	a8 = af
am:
	if a0 < a8 {
		goto an
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn2559(m, a0)
	a = m.M
an:
	if uint32(k) < 8193 {
		goto ao
	}
	bC = Fn2560(m, k, 0)
	a = m.M
	K = bC
	goto f
ad:
	ae = a1
	goto ae
af:
	a3 = ae
	goto ag
ah:
	x = int64(uint64(a4-a5) >> 2)
	goto ai
aj:
	a7 = x
	goto ak
al:
	a8 = a7
	goto am
ao:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[62]))))
	bD = Fn2558(m, I)
	a = m.M
	if bD == 0 {
		goto aa
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[2]))))
	J = I * 12
	g = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3])))
	bE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	if uint32(bE) <= uint32(g) {
		k = q
		goto i
	}
	goto ab
w:
	L = l
	goto x
D:
	n = base.F64_convert_i32_s(r >> 1)
	goto E
h:
	bO = Fn2525(m, n)
	a = m.M
	aM = bO
	goto F
G:
	switch l1 + -1 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 195
	*(*float64)(unsafe.Add(a, _consts[72])) = y
	u = 33778232
	goto d
aq:
	*(*int64)(unsafe.Add(a, _consts[73])) = 195
	*(*float64)(unsafe.Add(a, _consts[74])) = y
	u = 33778228
	goto d
ap:
	*(*int64)(unsafe.Add(a, _consts[75])) = 195
	*(*float64)(unsafe.Add(a, _consts[76])) = y
	u = 33778224
	goto d
}
func Fn1090(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bd, b, p, V, h, be, e, W, bf, y, X, Y, z, Z, aa, bg int32
	var bh, bi, f, ab, c, ac, ad, ae, A, q, bj, bk, bl, i, g, af int32
	var B, C, ag, D, ah, ai, aj, r, E, bm, ak, al, am, an, ao, F int32
	var ap, bn, aq, G, H, ar, I, as, at, au, s, J, bo, av, aw, ax int32
	var ay, az, aA, aB, d, bp, k, K, aC, bq, aD, aE, aF, aG, aH, t int32
	var aI, u, br, aJ, aK, bs, bt, bu, bv, L, aL, l, aM, N, aN, j int32
	var bw, O, aO, bx, aP, aQ, P, v, by, bz, bA, bB, w, bC, bD, aR int32
	var aS, Q, R, aT, S, aU, aV, aW, x, T, bE, aX, aY, aZ, a0, a1 int32
	var a2, a3 int32
	var bF, bG, a4, n, bH, bI, bJ, a5, a6, bK, a7, bL int64
	var a8, a9, o, ba, bM, U, bN, bb, bO, bP, bQ, bR, bc float64
	_ = bf
	bd = m.G0
	b = bd - 128
	m.G0 = b
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	p = b + 80
	V = 32
	h = b + V
	be = m.G0
	e = be - V
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+8)))
	if a4 == 1 {
		goto f
	}
	a8 = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(p))) = a8
	if a4 != 1 {
		goto h
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(h)))
	n = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	bH = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bJ
	W = Fn2642(m, e+16, e)
	a = m.M
	if W != 2 {
		f = W
		goto a
	}
	bf = base.B2i32(base.I32_wrap_i64(n) == 2)
	if base.I32_wrap_i64(n) == 2 {
		goto i
	}
	o = a9
j:
	if base.I32_wrap_i64(n) == 2 {
		goto k
	}
	a5 = n
l:
	y = base.I32_wrap_i64(a5)
	X = y & -129
	if X != 67 {
		goto b
	}
	if y != 1 {
		goto b
	}
	if base.F64_eq(o, float64(0)) != 0 {
		goto m
	}
	f = 0
a:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	if f != 0 {
		goto n
	}
	ba = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(p))) = ba
h:
	m.G0 = e + 32
	bM = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_ne(bM, float64(0)) != 0 {
		bc = float64(30432)
		goto p
	}
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = 1
	bN = Fn2531(m, U, ab)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	ad = 195
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<(uint(ab)%32))+uint32(_consts[2]))))
	A = ac * 12
	q = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	bj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	if uint32(bj) <= uint32(q) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3]))) = q + ae
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(q)>>4)))) = uint8(ad)
	i = q
r:
	g = c + i
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	bb = base.F64_add(U, bN)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = bb
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	bK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	Fn1070(m, b+80, b+16)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	bO = *(*float64)(unsafe.Add(a, uint32(b)+80))
	B = base.I32_trunc_sat_f64_u(bO)
	C = *(*int32)(unsafe.Add(a, uint32(c+B)))
	if C < 1 {
		goto s
	}
	ag = 2147483647
	if uint32(B) < uint32(ag) {
		goto t
	}
	D = ag
u:
	ah = af + i
	ai = 2147483647
	if uint32(ah) < uint32(ai) {
		goto v
	}
	aj = ai
w:
	r = aj
	E = D
x:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+E))))
	*(*uint8)(unsafe.Add(a, uint32(c+r)+4)) = uint8(bm)
	ak = r + 1
	if ak < r {
		goto y
	}
	al = ak
z:
	am = E + 1
	if am < C+D {
		r = al
		E = am
		goto x
	}
s:
	an = C + af
	ao = 0
	if ao < an {
		goto A
	}
	F = ao
B:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F + ap
	bn = 32
	*(*uint8)(unsafe.Add(a, uint32(g+F)+4)) = uint8(bn)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = bb
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	bL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	Fn1095(m, b+80, b)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+80))
	G = base.I32_trunc_sat_f64_u(bP)
	H = *(*int32)(unsafe.Add(a, uint32(c+G)))
	if H < ap {
		goto C
	}
	ar = 2147483647
	if uint32(G) < uint32(ar) {
		goto D
	}
	I = ar
E:
	as = aq + i
	at = 2147483647
	if uint32(as) < uint32(at) {
		goto F
	}
	au = at
G:
	s = au
	J = I
H:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+J))))
	*(*uint8)(unsafe.Add(a, uint32(c+s)+4)) = uint8(bo)
	av = s + 1
	if av < s {
		goto I
	}
	aw = av
J:
	ax = J + 1
	if ax < H+I {
		s = aw
		J = ax
		goto H
	}
C:
	ay = H + aq
	az = 0
	if az < ay {
		goto K
	}
	aA = az
L:
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	aB = b + 64
	d = b + 80
	bp = m.G0
	k = bp - 32
	m.G0 = k
	bQ = Fn2530(m, U, k)
	a = m.M
	K = base.I32_trunc_sat_f64_s(base.F64_div(bQ, float64(60000)))
	if K < 0 {
		goto M
	}
	aC = 43
N:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aC)
	bq = 10272
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(bq)
	aD = K >> 31
	aE = K ^ aD - aD
	aF = 60
	aG = base.I32_div_u_s(aE, aF)
	aH = base.I32_rem_u_s(aG, int32(100))
	t = 10
	aI = base.I32_div_u_s(aH, t)
	u = 48
	br = aI | u
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(br)
	aJ = aE - aG*aF
	aK = base.I32_div_u_s(aJ&255, t)
	bs = aK | u
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bs)
	bt = aH - aI*t | u
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bt)
	bu = aJ - aK*t | u
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bu)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bv != 0 {
		goto O
	}
	L = 33561763
P:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aL != 0 {
		goto Q
	}
	j = 7
c:
	bw = 41
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(bw)
	m.G0 = k + 32
	O = j + 1
	aO = j + 5
	if uint32(aO) < 8193 {
		goto R
	}
	bx = Fn2538(m, aO, 195)
	a = m.M
	w = bx
d:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = bD + w
	*(*int32)(unsafe.Add(a, uint32(aR))) = O
	if O == bC {
		goto S
	}
	base.MemoryCopy(m, aR+4, d, O)
S:
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_convert_i32_u(w)
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	bR = *(*float64)(unsafe.Add(a, uint32(b)+64))
	Q = base.I32_trunc_sat_f64_u(bR)
	R = *(*int32)(unsafe.Add(a, uint32(c+Q)))
	if R < 1 {
		goto T
	}
	aT = 2147483647
	if uint32(Q) < uint32(aT) {
		goto U
	}
	S = aT
V:
	aU = aS + i
	aV = 2147483647
	if uint32(aU) < uint32(aV) {
		goto W
	}
	aW = aV
X:
	x = aW
	T = S
Y:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+T))))
	*(*uint8)(unsafe.Add(a, uint32(c+x)+4)) = uint8(bE)
	aX = x + 1
	if aX < x {
		goto Z
	}
	aY = aX
aa:
	aZ = T + 1
	if aZ < R+S {
		x = aY
		T = aZ
		goto Y
	}
T:
	a0 = R + aS
	a1 = 0
	if a1 < a0 {
		goto ab
	}
	a2 = a1
ac:
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	bc = base.F64_convert_i32_u(i)
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = bc
	m.G0 = b + 128
	return
f:
	a8 = float64(1)
	goto g
i:
	o = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a9))
	goto j
e:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+aa)))
	f = base.B2i32(bi == bg)
	goto a
b:
	z = 0
	if y != 1 {
		f = z
		goto a
	}
	if X != 67 {
		f = z
		goto a
	}
	if base.F64_ne(o, float64(0)) != 0 {
		f = z
		goto a
	}
	Z = base.I32_trunc_sat_f64_u(o)
	if Z != 0 {
		aa = Z
		goto e
	}
	f = 1
	goto a
k:
	a5 = 1
	goto l
m:
	Y = base.I32_trunc_sat_f64_u(o)
	if Y != 0 {
		aa = Y
		goto e
	}
	f = 1
	goto a
n:
	ba = float64(0)
	goto o
q:
	bl = Fn2538(m, ae, ad)
	a = m.M
	i = bl
	goto r
t:
	D = B
	goto u
v:
	aj = ah
	goto w
y:
	al = 2147483647
	goto z
A:
	F = an
	goto B
D:
	I = G
	goto E
F:
	au = as
	goto G
I:
	aw = 2147483647
	goto J
K:
	aA = ay
	goto L
M:
	aC = 45
	goto N
Q:
	l = 7
	aM = aL
ad:
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(aM)
	N = l + 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(L+l+-6))))
	if aN == 0 {
		j = N
		goto c
	}
	if uint32(l) < 45 {
		l = N
		aM = aN
		goto ad
	}
	j = N
	goto c
O:
	L = k
	goto P
R:
	a3 = 12
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+a3)>>3))+uint32(_consts[62]))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[2]))))
	P = aP * a3
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	by = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	if !(uint32(by) <= uint32(v)) {
		*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3]))) = v + aQ
		bz = *(*int32)(unsafe.Add(a, _consts[5]))
		bA = 195
		*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(v)>>4)))) = uint8(bA)
		w = v
		goto d
	}
	bB = Fn2538(m, aQ, 195)
	a = m.M
	w = bB
	goto d
U:
	S = Q
	goto V
W:
	aW = aU
	goto X
Z:
	aY = 2147483647
	goto aa
ab:
	a2 = a0
	goto ac
}
func Fn1091(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, b, aP, O, P, f, Q, R, aQ, g, k, aR, aS, aT, w, aU int32
	var S, x, p, aV, aW, T, aX, aY, aZ, a0, U, V, y, q, a1, a2 int32
	var a3, W, a4, h, l, a5, a6, a7, z, a8, X, A, r, a9, ba, Y int32
	var bb, bc, bd, be, s, Z, aa, ab, B, ac, bf, ad, ae, C, af, ag int32
	var ah, ai, bg, t, i, bh, c, aj, bi, D, ak, al, E, am, an, bj int32
	var bk, bl, d, bm int32
	var bn, bo, bp, bq, br, ao, bs, bt, bu, ap, F, bv, bw, aq, ar, G int64
	var as, H, at, au, u, av, aw, ax, bx, by, bz, ay, I, bA, bB, az int64
	var aA, J, aB, K, aC, aD, v, aE, aF, aG, bC, aH, bD, bE, bF, bG int64
	var bH, L, bI, aI, n, bJ, bK, bL, aJ, bM, bN int64
	var bO, N, j, e, aK, aL, aM, o, aN, bP float64
	_, _, _, _, _, _, _ = aS, aX, a0, a6, bb, be, bi
	aO = m.G0
	b = aO - 176
	m.G0 = b
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bn&4294967167 != 67 {
		goto n
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
o:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	bs = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	if base.I32_wrap_i64(ao) != 67 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 67
	bO = *(*float64)(unsafe.Add(a, uint32(b)+160))
	O = base.I32_trunc_sat_f64_u(bO)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(O)
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(P+O)))
	Q = f + 4
	if uint32(Q) < 8193 {
		goto p
	}
	R = 195
	aQ = m.G0
	g = aQ - 32
	m.G0 = g
	k = Q
e:
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	if aR != 0 {
		goto q
	}
	Fn2540(m)
	a = m.M
	goto e
n:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	Fn1015(m, b+144, b+80)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		goto o
	}
b:
	return
d:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	Fn1097(m, b+96, b+32)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = aK
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	bI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	t = b + 96
	i = b + 16
	bh = m.G0
	c = bh - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(i)+8)))
	if aI == L {
		goto r
	}
	aL = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(t))) = aL
	if aI != 1 {
		goto t
	}
	aM = *(*float64)(unsafe.Add(a, uint32(i)))
	n = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	bJ = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bL
	aj = Fn2642(m, c+16, c)
	a = m.M
	if aj != 2 {
		d = aj
		goto a
	}
	bi = base.B2i32(base.I32_wrap_i64(n) == 2)
	if base.I32_wrap_i64(n) == 2 {
		goto u
	}
	o = aM
v:
	if base.I32_wrap_i64(n) == 2 {
		goto w
	}
	aJ = n
x:
	D = base.I32_wrap_i64(aJ)
	ak = D & -129
	if ak != 67 {
		goto f
	}
	if D != 1 {
		goto f
	}
	if base.F64_eq(o, float64(0)) != 0 {
		goto y
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	if d != 0 {
		goto z
	}
	aN = float64(1)
A:
	*(*float64)(unsafe.Add(a, uint32(t))) = aN
t:
	m.G0 = c + 32
	bP = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_ne(bP, float64(0)) != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = aK
g:
	m.G0 = b + 176
	return
c:
	Z = P + s
	aa = 0
	if aa < f {
		goto C
	}
	ab = aa
D:
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab
	if f < 1 {
		goto E
	}
	B = Z + 4
	ac = f
	N = float64(0)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = N
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	bD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	bF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	Fn1096(m, b+128, b+64, b+48)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto h
	}
	C = base.I32_trunc_sat_f64_s(j)
G:
	if 255 < C {
		goto H
	}
	e = base.F64_convert_i32_s(C)
I:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto i
	}
	ah = base.I32_trunc_sat_f64_s(e)
J:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ah)
	ai = ac + -1
	if ai != 0 {
		B = B + 1
		ac = ai
		N = base.F64_add(N, float64(1))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
E:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(s)
	goto d
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+11)>>3))+uint32(_consts[62]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[2]))))
	y = U * 12
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	if uint32(a1) <= uint32(q) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3]))) = q + V
	a2 = *(*int32)(unsafe.Add(a, _consts[5]))
	a3 = 195
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(q)>>4)))) = uint8(a3)
	s = q
	goto c
L:
	s = T
	goto c
M:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aY
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	bx = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bx) >> 20)
	aZ = *(*int32)(unsafe.Add(a, _consts[65]))
	a0 = Fn2510(m, aZ, 33561962, g)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = g + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3]))) = p + S
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(p)>>4)))) = uint8(R)
	T = p
	goto j
q:
	aS = 0
	bt = *(*int64)(unsafe.Add(a, _consts[66]))
	bu = *(*int64)(unsafe.Add(a, _consts[67]))
	ap = bt + bu
	F = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	bv = *(*int64)(unsafe.Add(a, _consts[69]))
	if bv < 51 {
		H = F
		goto O
	}
	bw = *(*int64)(unsafe.Add(a, _consts[70]))
	aq = bw << 1
	ar = 134217728
	if aq < ar {
		goto P
	}
	G = ar
Q:
	if F < G {
		goto R
	}
	as = F
S:
	H = as
O:
	at = 134217728
	au = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(au) < uint64(at) {
		goto T
	}
	u = 0
U:
	av = 1048576
	if uint64(av) < uint64(u) {
		goto V
	}
	aw = av
W:
	if uint64(u) < uint64(H) {
		goto X
	}
	ax = H
Y:
	if ap < ax {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn2559(m, ap)
	a = m.M
Z:
	if uint32(k) < 8193 {
		goto aa
	}
	aT = Fn2560(m, k, R)
	a = m.M
	T = aT
	goto j
P:
	G = aq
	goto Q
R:
	as = G
	goto S
T:
	u = int64(uint64(at-au) >> 2)
	goto U
V:
	aw = u
	goto W
X:
	ax = aw
	goto Y
aa:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[62]))))
	aU = Fn2558(m, w)
	a = m.M
	if aU == 0 {
		goto M
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[2]))))
	x = w * 12
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if uint32(aV) <= uint32(p) {
		k = S
		goto e
	}
	goto N
K:
	W = 195
	a4 = m.G0
	h = a4 - 32
	m.G0 = h
	l = V
k:
	a5 = *(*int32)(unsafe.Add(a, _consts[6]))
	if a5 != 0 {
		goto ab
	}
	Fn2540(m)
	a = m.M
	goto k
ac:
	s = Y
	goto c
ad:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bc
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	bC = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bC) >> 20)
	bd = *(*int32)(unsafe.Add(a, _consts[65]))
	be = Fn2510(m, bd, 33561962, h)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = h + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3]))) = r + X
	ba = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(r)>>4)))) = uint8(W)
	Y = r
	goto l
ab:
	a6 = 0
	by = *(*int64)(unsafe.Add(a, _consts[66]))
	bz = *(*int64)(unsafe.Add(a, _consts[67]))
	ay = by + bz
	I = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	bA = *(*int64)(unsafe.Add(a, _consts[69]))
	if bA < 51 {
		K = I
		goto af
	}
	bB = *(*int64)(unsafe.Add(a, _consts[70]))
	az = bB << 1
	aA = 134217728
	if az < aA {
		goto ag
	}
	J = aA
ah:
	if I < J {
		goto ai
	}
	aB = I
aj:
	K = aB
af:
	aC = 134217728
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(aD) < uint64(aC) {
		goto ak
	}
	v = 0
al:
	aE = 1048576
	if uint64(aE) < uint64(v) {
		goto am
	}
	aF = aE
an:
	if uint64(v) < uint64(K) {
		goto ao
	}
	aG = K
ap:
	if ay < aG {
		goto aq
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn2559(m, ay)
	a = m.M
aq:
	if uint32(l) < 8193 {
		goto ar
	}
	a7 = Fn2560(m, l, W)
	a = m.M
	Y = a7
	goto l
ag:
	J = az
	goto ah
ai:
	aB = J
	goto aj
ak:
	v = int64(uint64(aC-aD) >> 2)
	goto al
am:
	aF = v
	goto an
ao:
	aG = aF
	goto ap
ar:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[62]))))
	a8 = Fn2558(m, z)
	a = m.M
	if a8 == 0 {
		goto ad
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[2]))))
	A = z * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	if uint32(a9) <= uint32(r) {
		l = X
		goto k
	}
	goto ae
C:
	ab = f
	goto D
h:
	if base.F64_lt(j, float64(0)) != 0 {
		goto as
	}
	ad = 2147483647
at:
	if base.F64_ne(j, j) != 0 {
		goto au
	}
	ae = ad
av:
	C = ae
	goto G
as:
	ad = -2147483648
	goto at
au:
	ae = 0
	goto av
i:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aw
	}
	af = 2147483647
ax:
	if base.F64_ne(e, e) != 0 {
		goto ay
	}
	ag = af
az:
	ah = ag
	goto J
H:
	e = float64(32)
	goto I
aw:
	af = -2147483648
	goto ax
ay:
	ag = 0
	goto az
r:
	aL = float64(1)
	goto s
u:
	o = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aM))
	goto v
m:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+an)))
	d = base.B2i32(bl == bj)
	goto a
f:
	E = 0
	if D != 1 {
		d = E
		goto a
	}
	if ak != 67 {
		d = E
		goto a
	}
	if base.F64_ne(o, float64(0)) != 0 {
		d = E
		goto a
	}
	am = base.I32_trunc_sat_f64_u(o)
	if am != 0 {
		an = am
		goto m
	}
	d = 1
	goto a
w:
	aJ = 1
	goto x
y:
	al = base.I32_trunc_sat_f64_u(o)
	if al != 0 {
		an = al
		goto m
	}
	d = 1
	goto a
z:
	aN = float64(0)
	goto A
B:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	Fn1098(m, l0, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn1125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	K = Fn2525(m, n)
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
	L = Fn2525(m, b)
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
func Fn1143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, ad, aW, aX, aY, aZ, F, f, g, ae, af, a0, ag, ah, G int32
	var p, a1, a2, a3, a4, h, ai, aj, H, I, q, r, s, a5, ak, a6 int32
	var al, a7, a8, J, K, am, L, N, an, a9, ao, ba, bb, O, t, ap int32
	var P, bc, bd, aq, ar, e, be, Q, i, j, as, at, bf, au, av, R int32
	var u, bg, bh, bi, bj, k, aw, ax, S, T, v, w, x, bk, ay, bl int32
	var az, bm, bn, U, V, aA, W, X, aB, bo, aC, Y, aD, bp, aE, y int32
	var bq, z, A, aF, n, aG, aH, o, Z, br, aa, ab, bs, aI, ac, aJ int32
	var aK, aL, aM, aN, aO, aP, B, bt, bu, aQ int32
	var bv, bw, bx, by, bz, l, aR, aS, c, bA, bB, C, bC, D, d, aT float64
	var E float64
	var bD, bE, bF, bG, bH, bI, bJ, aU, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS int64
	aV = m.G0
	b = aV - 80
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch ad {
	case 0:
		goto p
	case 1, 2, 3, 4, 5, 6:
		goto f
	case 7:
		goto q
	default:
	}
	if ad == 67 {
		goto g
	}
f:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bD&4294967167 != 67 {
		goto r
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
s:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bJ
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ != 195 {
		goto g
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = base.I32_trunc_sat_f64_u(bw)
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(f+F)))
	ae = g << 1
	af = ae + 6
	if uint32(af) < 8193 {
		goto t
	}
	a0 = Fn2538(m, af, 67)
	a = m.M
	h = a0
h:
	*(*int32)(unsafe.Add(a, uint32(f+h))) = g
	if g == 0 {
		goto i
	}
	ai = g & 3
	if uint32(g) < 4 {
		K = 0
		goto u
	}
	aj = 0
	H = h
	I = F
v:
	q = f + H
	r = 4
	s = f + I
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s+r))))
	*(*uint16)(unsafe.Add(a, uint32(q+r))) = uint16(a5)
	ak = 6
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(s+5))))
	*(*uint16)(unsafe.Add(a, uint32(q+ak))) = uint16(a6)
	al = 8
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s+ak))))
	*(*uint16)(unsafe.Add(a, uint32(q+al))) = uint16(a7)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s+7))))
	*(*uint16)(unsafe.Add(a, uint32(q+10))) = uint16(a8)
	J = aj + r
	if g&-4 != J {
		aj = J
		H = H + al
		I = I + r
		goto v
	}
	if ai == 0 {
		goto i
	}
	K = J
u:
	am = 4
	L = K + F + f + am
	N = h + K<<1 + f + am
	an = ai
w:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(a9)
	ao = an + -1
	if ao != 0 {
		L = L + 1
		N = N + 2
		an = ao
		goto w
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(h)
g:
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba != 0 {
		goto x
	}
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(l3))) = aU
x:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	Fn1451(m, b+64, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bN
	O = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = base.I32_trunc_sat_f64_u(bx)
	P = *(*int32)(unsafe.Add(a, uint32(t+ap)))
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc != 1 {
		goto y
	}
	by = *(*float64)(unsafe.Add(a, uint32(l3)))
	l = by
z:
	aR = float64(0)
	if base.F64_gt(l, aR)|base.F64_lt(l, aR) != 1 {
		e = O
		goto b
	}
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = l
		goto A
	}
	aS = base.F64_trunc(l)
	if base.F64_eq(aS, float64(0)) != 0 {
		e = O
		goto b
	}
	c = aS
A:
	if base.F64_le(c, float64(0)) != 0 {
		e = O
		goto b
	}
	if base.F64_ge(c, base.F64_convert_i32_s(P)) != 0 {
		e = P
		goto b
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto j
	}
	e = base.I32_trunc_sat_f64_s(c)
b:
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if be != 195 {
		goto B
	}
	bA = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = base.I32_trunc_sat_f64_u(bA)
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(i+Q)))
	as = j << 1
	at = as + 6
	if uint32(at) < 8193 {
		goto C
	}
	bf = Fn2538(m, at, 67)
	a = m.M
	k = bf
k:
	*(*int32)(unsafe.Add(a, uint32(i+k))) = j
	if j == 0 {
		goto l
	}
	aw = j & 3
	if uint32(j) < 4 {
		V = 0
		goto D
	}
	ax = 0
	S = k
	T = Q
E:
	v = i + S
	w = 4
	x = i + T
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(x+w))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(bk)
	ay = 6
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(x+5))))
	*(*uint16)(unsafe.Add(a, uint32(v+ay))) = uint16(bl)
	az = 8
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(x+ay))))
	*(*uint16)(unsafe.Add(a, uint32(v+az))) = uint16(bm)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(x+7))))
	*(*uint16)(unsafe.Add(a, uint32(v+10))) = uint16(bn)
	U = ax + w
	if j&-4 != U {
		ax = U
		S = S + az
		T = T + w
		goto E
	}
	if aw == 0 {
		goto l
	}
	V = U
D:
	aA = 4
	W = V + Q + i + aA
	X = k + V<<1 + i + aA
	aB = aw
F:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(bo)
	aC = aB + -1
	if aC != 0 {
		W = W + 1
		X = X + 2
		aB = aC
		goto F
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(k)
B:
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = base.I32_trunc_sat_f64_u(bB)
	aD = *(*int32)(unsafe.Add(a, uint32(t+Y)))
	if aD != -1 {
		ac = aD
		goto G
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	C = float64(0)
	bp = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = *(*float64)(unsafe.Add(a, uint32(b)))
	y = aE + base.I32_trunc_sat_f64_u(bC)
	bq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	A = *(*int32)(unsafe.Add(a, uint32(aE+(bq-z)+-4)))
	if A < bp {
		d = C
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if -1 < aF {
		ab = aF
		goto m
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	n = base.I32_wrap_i64(bS)
	if 83 <= n {
		goto H
	}
	o = 1
d:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if -1 < Z {
		goto I
	}
	if A < z {
		d = C
		goto c
	}
	D = base.F64_floor(base.F64_div(base.F64_convert_i32_s(A-z), base.F64_convert_i32_u(o)))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aa = base.I32_trunc_sat_f64_s(D)
J:
	if aa < 0 {
		d = C
		goto c
	}
	ab = aa
m:
	d = base.F64_convert_i32_u(ab)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aI = base.I32_trunc_sat_f64_s(d)
K:
	ac = aI
G:
	aT = float64(0)
	if P-e < ac {
		E = aT
		goto e
	}
	aJ = 1
	aK = ac << (uint(aJ) % 32)
	if aJ <= aK {
		goto L
	}
	E = float64(1)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 80
	return
q:
	bv = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bv) != 0 {
		goto f
	}
	Fn2536(m, 42, 5344)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2536(m, 42, 5344)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
r:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	Fn1015(m, b+64, b+48)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto s
t:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae+13)>>3))+uint32(_consts[62]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[2]))))
	G = ag * 12
	p = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	if !(uint32(a1) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3]))) = p + ah
		a2 = *(*int32)(unsafe.Add(a, _consts[5]))
		a3 = 67
		*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(p)>>4)))) = uint8(a3)
		h = p
		goto h
	}
	a4 = Fn2538(m, ah, 67)
	a = m.M
	h = a4
	goto h
y:
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	Fn1022(m, b+64, b+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+64))
	l = bz
	goto z
j:
	if base.F64_lt(c, float64(0)) != 0 {
		goto M
	}
	aq = 2147483647
N:
	if base.F64_ne(c, c) != 0 {
		goto O
	}
	ar = aq
P:
	e = ar
	goto b
M:
	aq = -2147483648
	goto N
O:
	ar = 0
	goto P
C:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+13)>>3))+uint32(_consts[62]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[2]))))
	R = au * 12
	u = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
	bg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	if !(uint32(bg) <= uint32(u)) {
		*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3]))) = u + av
		bh = *(*int32)(unsafe.Add(a, _consts[5]))
		bi = 67
		*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(u)>>4)))) = uint8(bi)
		k = u
		goto k
	}
	bj = Fn2538(m, av, 67)
	a = m.M
	k = bj
	goto k
H:
	if !(85 <= uint32(n)) {
		o = 2
		goto d
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto d
	}
	if n == 90 {
		goto Q
	}
	aG = 8
R:
	if n == 89 {
		goto S
	}
	aH = aG
T:
	o = aH
	goto d
Q:
	aG = 4
	goto R
S:
	aH = 2
	goto T
n:
	br = Fn2525(m, D)
	a = m.M
	aa = br
	goto J
I:
	if Z*o+z <= A {
		ab = Z
		goto m
	}
	d = C
	goto c
o:
	bs = Fn2525(m, d)
	a = m.M
	aI = bs
	goto K
L:
	aL = e<<1 + ap
	aM = 2147483647
	if uint32(aL) < uint32(aM) {
		goto U
	}
	aN = aM
V:
	aO = 2147483647
	if uint32(Y) < uint32(aO) {
		goto W
	}
	aP = aO
X:
	B = 0
Y:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(aN+t+4+B))))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(aP+t+4+B))))
	if bt != bu {
		E = aT
		goto e
	}
	aQ = B + 2
	if aQ < aK {
		B = aQ
		goto Y
	}
	E = float64(1)
	goto e
U:
	aN = aL
	goto V
W:
	aP = Y
	goto X
}
func Fn1155(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, d, G, H, q, h, r, I, i, j, s, t, g, n, u int32
	var v, o, w, x, y, p, J, K int32
	var L, N, k, e, c, z, O, f, A, B, l float64
	var C, D, P, Q, E, R, S int64
	F = m.G0
	b = F - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 72 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(L))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(H)
a:
	m.G0 = b + 96
	return
i:
	if 11 < uint32(d+-80) {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = q + base.I32_trunc_sat_f64_u(N)
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != -1 {
		p = r
		goto d
	}
	k = float64(0)
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(q+(I-i)+-4)))
	if j < 0 {
		c = k
		goto b
	}
	if 83 <= uint32(d) {
		goto k
	}
	g = 1
c:
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < n {
		goto l
	}
	if j < i {
		c = k
		goto b
	}
	e = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(g)))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto e
	}
	o = base.I32_trunc_sat_f64_s(e)
m:
	if o < 0 {
		c = k
		goto b
	}
	w = o
n:
	c = base.F64_convert_i32_u(w)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto f
	}
	p = base.I32_trunc_sat_f64_s(c)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(p)
	goto a
j:
	C = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	Fn1154(m, b+80, b+32, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+80))
	E = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = z
	if base.I32_wrap_i64(E) == 1 {
		f = z
		goto o
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn1022(m, b+80, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+80))
	f = O
o:
	A = float64(0)
	if base.F64_gt(f, A)|base.F64_lt(f, A) != 1 {
		goto h
	}
	if base.F64_eq(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		l = f
		goto p
	}
	B = base.F64_trunc(f)
	if base.F64_eq(B, float64(0)) != 0 {
		goto h
	}
	l = B
p:
	if base.F64_le(l, float64(0)) == 0 {
		goto q
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
k:
	if !(85 <= uint32(d)) {
		g = 2
		goto c
	}
	if !(87 <= uint32(d)) {
		g = 4
		goto c
	}
	if d == 90 {
		goto r
	}
	s = 8
s:
	if d == 89 {
		goto t
	}
	t = s
u:
	g = t
	goto c
r:
	s = 4
	goto s
t:
	t = 2
	goto u
e:
	if base.F64_lt(e, float64(0)) != 0 {
		goto v
	}
	u = 2147483647
w:
	if base.F64_ne(e, e) != 0 {
		goto x
	}
	v = u
y:
	o = v
	goto m
l:
	if n*g+i <= j {
		w = n
		goto n
	}
	c = k
	goto b
v:
	u = -2147483648
	goto w
x:
	v = 0
	goto y
f:
	if base.F64_lt(c, float64(0)) != 0 {
		goto z
	}
	x = 2147483647
A:
	if base.F64_ne(c, c) != 0 {
		goto B
	}
	y = x
C:
	p = y
	goto d
z:
	x = -2147483648
	goto A
B:
	y = 0
	goto C
g:
	return
q:
	if base.F64_gt(l, float64(9.007199254740991e+15)) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4845873199050653695
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	goto a
}
func Fn1190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, af, ag, z, A, ah, ai, B, aj, ak, al, am, an, ao int64
	var ap, b, C, d, c, D, aq, ar, i, E, F, G, H, p, q, I int32
	var as, J, at, au, K, L, N, r, av, O, aw, ax, s, P, ay, Q int32
	var az, aA, R, aB, aC, j, S, t, u, T, U, aD, V, aE, aF, W int32
	var X, Y, aG, aH, aI, aJ, Z, aa, ab, f, ac, k, v, w, x, ad int32
	var ae, aK, aL, y int32
	var l, aM, g, h, n, e, aN float64
	o = 0
	ap = m.G0
	b = ap - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	Fn1540(m, b+112, b+64)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if z == o {
		e = l
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+112))
	C = base.I32_trunc_sat_f64_u(aM)
	if z != 7 {
		goto g
	}
	if C == 0 {
		e = l
		goto a
	}
g:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + C
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if D != 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	i = aq
i:
	E = i + -1
	if E < 0 {
		n = l
		R = D
		goto j
	}
	F = 12
	G = c + F
	H = i
	g = l
	p = i*F + d + -4
	q = E
k:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if I != 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	J = d + as + q*20
	L = J
	N = J + 18
m:
	r = H + -1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	av = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_s(av)
	if A == 5 {
		h = g
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	O = Fn1116(m, b+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	if base.F64_le(g, base.F64_convert_i32_s(O)) == 0 {
		h = g
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[78]))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if s != 0 {
		goto n
	}
	P = G
o:
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if s != 0 {
		goto p
	}
	Q = 20
q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d+ay+Q*r+16))))
	if az&2 != 0 {
		h = g
		goto b
	}
	h = base.F64_convert_i32_s(O + 1)
b:
	if 0 < r {
		H = r
		g = h
		p = p + -12
		q = q + -1
		goto k
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	n = h
	R = aA
j:
	if R&65535 != 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	j = aB
s:
	S = j + -1
	if S < 0 {
		e = n
		goto a
	}
	t = j*12 + d + -4
	u = S
	T = j
t:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if U != 0 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = d + aD + u*20
	X = V
	Y = V + 18
v:
	B = int64(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	aG = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_s(aG)
	if B == 5 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	aH = Fn1116(m, b+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	if base.F64_le(n, base.F64_convert_i32_s(aH)) == 0 {
		goto d
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn1168(m, b+80, b+16, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
d:
	Z = -1
	aa = T + Z
	if 0 < aa {
		t = t + -12
		u = u + Z
		T = aa
		goto t
	}
	e = n
a:
	aN = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(e, float64(-1)) == 0 {
		goto e
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto e
	}
	f = base.I32_trunc_sat_f64_u(e)
w:
	ac = base.I32_trunc_sat_f64_u(aN)
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	v = k + ac
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(w) <= uint32(f) {
		y = k
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(x) <= uint32(f) {
		y = k
		goto f
	}
	if uint32(w) < uint32(x) {
		goto x
	}
	ad = x
y:
	ae = (ad - f) << 3
	if ae == 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	base.MemoryFill(m, k+aK+f<<3, int32(0), ae)
z:
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	y = aL
f:
	*(*int32)(unsafe.Add(a, uint32(y+ac))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 128
	return
h:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	i = ar
	goto i
l:
	at = *(*int32)(unsafe.Add(a, _consts[78]))
	au = *(*int32)(unsafe.Add(a, uint32(d+at+I*24)+8))
	K = p + au
	L = K
	N = K + 9
	goto m
c:
	return
n:
	P = d + ax + s*24 + 8
	goto o
p:
	Q = 12
	goto q
r:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	j = aC
	goto s
u:
	aE = *(*int32)(unsafe.Add(a, _consts[78]))
	aF = *(*int32)(unsafe.Add(a, uint32(d+aE+U*24)+8))
	W = t + aF
	X = W
	Y = W + 9
	goto v
e:
	if base.F64_gt(e, float64(0)) != 0 {
		goto A
	}
	ab = 0
B:
	f = ab
	goto w
A:
	ab = -1
	goto B
x:
	ad = w
	goto y
}
func Fn1236(m *base.Module) int32 {
	a := m.M
	var F, G, b, c, h, H, o, I, J, p, K, q, i, f, r, L int32
	var N, s, O, P, Q, R, j, S, T, U, V, W, X, k, Y, g int32
	var t, Z, aa, ab, ac, ad, ae, d, af, ag, l, ah, ai, aj, ak, al int32
	var am, n, e, an, ao, ap, u, aq int32
	var v, w, x, y, ar, as, at, au, av, aw, ax, ay, az float64
	var z, A, B, C, D, E int64
	_, _, _, _, _, _, _, _, _, _, _ = F, H, J, S, V, Y, Z, ac, ah, ak, an
	F = 0
	G = m.G0
	b = G - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[79]))
	h = *(*int32)(unsafe.Add(a, _consts[80]))
	if h <= c {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, _consts[81]))
	if base.F64_eq(v, float64(0)) != 0 {
		goto e
	}
	H = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*float64)(unsafe.Add(a, _consts[82]))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(w)+c<<1)+4)))
	q = o
	y = w
	i = I
f:
	switch i + -33 {
	case 0, 2, 3, 4, 5, 9, 10, 11, 13, 25, 26, 27, 28, 29, 30, 31, 61, 63, 93:
		goto g
	default:
	case 7, 8, 12, 14, 58, 60, 90, 91, 92:
		goto h
	case 59:
		goto i
	}
c:
	Y = 0
	g = *(*int32)(unsafe.Add(a, _consts[79]))
	t = *(*int32)(unsafe.Add(a, _consts[80]))
	if t <= g {
		d = -1
		goto d
	}
	au = *(*float64)(unsafe.Add(a, _consts[81]))
	if base.F64_eq(au, float64(0)) != 0 {
		goto j
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, _consts[82]))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa+base.I32_trunc_sat_f64_u(av)+g<<1)+4)))
	d = ab
d:
	*(*int32)(unsafe.Add(a, _consts[83])) = 1
	if d&-1024 != 55296 {
		e = d
		goto a
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[84]))
	if ag&144 == af {
		e = d
		goto a
	}
	l = g + 1
	if t <= l {
		e = d
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, _consts[81]))
	if base.F64_eq(ax, float64(0)) != 0 {
		goto k
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*float64)(unsafe.Add(a, _consts[82]))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai+base.I32_trunc_sat_f64_u(ay)+l<<1)+4)))
	n = aj
l:
	if n&64512 != 56320 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 2
	e = d<<10 + n + -56613888
a:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[83]))
	ap = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = ao + ap
	u = e
m:
	m.G0 = b + 96
	return u
n:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = 4677990967628791808
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn1207(m, k, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*float64)(unsafe.Add(a, _consts[82]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(x)+c)+4)))
	q = p
	y = x
	i = K
	goto f
g:
	j = c + 1
	if h <= j {
		goto c
	}
	ar = *(*float64)(unsafe.Add(a, _consts[81]))
	if base.F64_eq(ar, float64(0)) != 0 {
		goto o
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*float64)(unsafe.Add(a, _consts[82]))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T+base.I32_trunc_sat_f64_u(as)+j<<1)+4)))
	k = U
p:
	if k == i {
		goto n
	}
	goto c
h:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = 4677985470070652928
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	Fn1207(m, c, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f = c + 1
	*(*int32)(unsafe.Add(a, _consts[79])) = f
	if h <= f {
		goto q
	}
	r = q + base.I32_trunc_sat_f64_u(y)
	if base.F64_eq(v, float64(0)) != 0 {
		goto r
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(r+f<<1)+4)))
	s = L
s:
	switch s&65535 + -68 {
	case 0, 12, 15, 19, 32, 44, 45, 47, 51:
		goto t
	default:
	}
q:
	*(*int32)(unsafe.Add(a, _consts[79])) = c
	P = Fn1235(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	u = P
	goto m
r:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r+f)+4)))
	s = N
	goto s
t:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = 4677978873000886272
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn1207(m, c, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
o:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*float64)(unsafe.Add(a, _consts[82]))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+base.I32_trunc_sat_f64_u(at)+j)+4)))
	k = X
	goto p
j:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, _consts[82]))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+base.I32_trunc_sat_f64_u(aw)+g)+4)))
	d = ae
	goto d
k:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*float64)(unsafe.Add(a, _consts[82]))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+base.I32_trunc_sat_f64_u(az)+l)+4)))
	n = am
	goto l
}
func Fn1246(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, g, h, l, n, o, p, q, r, s, t, u, i, j, v, w int64
	var k, x, y, z, A, B, C, D, d, e, E, F, G, H, I, J int64
	var K, L int64
	var N, a, f, O, P, Q, R, S int32
	var T float64
	c = 0
	N = m.G0
	a = N - 336
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if f&-129 == 67 {
		goto b
	}
	if f < 6 {
		goto b
	}
	T = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(T) == 0) != 0 {
		goto b
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g
	h = 4674750706861735936
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = h
	l = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	Fn1197(m, a+304, a+176, a+160)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+312))
	if o&4294967167 != 67 {
		goto d
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = q
e:
	t = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = u
	i = 4674752905884991488
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = j
	v = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	Fn1197(m, a+240, a+128, a+112)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = k
	x = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = x
	if k&4294967167 != 67 {
		goto f
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = z
c:
	C = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = D
	d = 4674755104908247040
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	E = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = F
	Fn1200(m, a+304, a+80, a+64)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	G = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = H
	Fn1200(m, a+272, a+48, a+32)
	b = m.M
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	Fn1200(m, l0, a+16, a)
	b = m.M
	m.G0 = a + 336
	return
b:
	Fn2536(m, 42, 32816)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	r = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = s
	Fn1015(m, a+240, a+144)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
f:
	A = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = B
	Fn1015(m, a+240, a+96)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1268(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, o, p, q, r, s, h, i, t, u, v, d, w, x int64
	var j, y, z, k, A, B, C, D, l, n, E, F int64
	var G, b, g, H, I, J, K, L, N, O, P, Q, R, S, T, U int32
	var V int32
	var W, X, Y float64
	e = 0
	G = m.G0
	b = G - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f == e {
		goto d
	}
	if f != 7 {
		goto f
	}
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(W) == 0 {
		goto d
	}
f:
	g = base.I32_wrap_i64(f)
	if uint32(g+-1) < 2 {
		goto e
	}
	if g == 195 {
		goto e
	}
	if g != 67 {
		goto g
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	Fn1398(m, b+240, b+176, b+160, b+144)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	s = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	h = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	if base.I32_wrap_i64(h) != 72 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*float64)(unsafe.Add(a, uint32(b)+272))
	J = *(*int32)(unsafe.Add(a, uint32(I+base.I32_trunc_sat_f64_u(X))+12))
	if J != 0 {
		goto c
	}
	Fn1445(m, b+224, 72)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn1361(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(L)
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	O = Fn2642(m, b+128, b+112)
	a = m.M
	switch O {
	case 0, 2:
		goto c
	default:
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn1102(m, l0, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = b + 320
	return
d:
	Fn2536(m, 42, 5200)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	goto h
a:
	return
c:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	k = 4674804582931496960
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	Fn1154(m, b+256, b+96, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if R != 6 {
		goto i
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn1726(m, b+304, b+48, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto b
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if T != 0 {
		goto j
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(Y) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4674575884512919552
		goto b
	}
j:
	E = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	Fn1202(m, l0, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1349(m *base.Module) int32 {
	a := m.M
	var D, b, g, E, h, i, j, e, d, F, G, H, c, f, k, l int32
	var n, I, J, K, L, N, O, P, Q, R, o int32
	var p, q, r, s, t, S, u, v, w, x, T, U, y, z, A, V int64
	var W, X, Y, Z, B, C, aa, ab, ac, ad int64
	D = m.G0
	b = D - 400
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[85]))
	if g != 0 {
		o = g
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[2]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	if uint32(F) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3]))) = d + j
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = E + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474976907264
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[85])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	p = 4657548847445180416
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	q = 4678189979233419264
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	Fn1345(m, b+384, b+192, b+176, b+160, 10)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = 4657584031817269248
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	w = 4678191078745047040
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn1345(m, b+384, b+144, b+128, b+112, 10)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4625196817309499392
	K = *(*int32)(unsafe.Add(a, _consts[86]))
	if K != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = 1
	y = 4678143799745052672
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn1162(m, b+384, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 4644477853214179328
	N = Fn1349(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(N)
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	V = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn1549(m, b+320, b+80, b+64, b+48, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	C = 4678143799745052672
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn1345(m, b+384, b+32, b+16, b, 10)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[85]))
	o = R
b:
	m.G0 = b + 400
	return o
c:
	H = Fn2538(m, j, i)
	a = m.M
	c = H
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1351(m *base.Module) int32 {
	a := m.M
	var C, b, g, D, h, i, j, e, d, E, F, G, c, f, k, l int32
	var n, H, I, J, K, L, N, O, P, o int32
	var p, q, r, s, t, Q, u, v, w, x, R, S, y, z, T, U int64
	var V, W, A, B, X, Y, Z, aa int64
	_ = L
	C = m.G0
	b = C - 336
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[87]))
	if g != 0 {
		o = g
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[2]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	if uint32(E) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3]))) = d + j
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = D + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474979856384
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[87])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(c)
	p = 4657548847445180416
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	q = 4678214168489230336
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	Fn1345(m, b+272, b+176, b+160, b+144, 10)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = 4657584031817269248
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	w = 4678215268000858112
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	Fn1345(m, b+272, b+128, b+112, b+96, 10)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	y = 4678213068977602560
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn1345(m, b+272, b+80, b+64, b+48, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4625196817309499392
	K = *(*int32)(unsafe.Add(a, _consts[91]))
	if K != 0 {
		goto g
	}
	L = Fn1350(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	B = 4678144899256680448
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn1345(m, b+272, b+32, b+16, b, 10)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[87]))
	o = P
b:
	m.G0 = b + 336
	return o
c:
	G = Fn2538(m, j, i)
	a = m.M
	c = G
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, e, c, D, k, l, E, n, o, F, G, H, p, I int32
	var J, f, K, L, N, g, O, P, q, Q, R, S, T, h, r, U int32
	var V, s, W, X, d, t, Y, Z, u, v, aa, w, x, ab, ac, ad int32
	var y, ae, af, i, ag, ah, ai, j, aj, ak, z, al, am, an, ao, ap int32
	var aq, ar, as float64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, A, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL int64
	B = m.G0
	b = B - 128
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 31 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e&-129 == 67 {
		goto d
	}
	if e < 5 {
		goto d
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aq) == 0) != 0 {
		goto d
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(ar)
	if c == 0 {
		goto b
	}
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	if k == D {
		goto b
	}
	l = int32(uint32(c) >> 4)
	if uint32(c) < uint32(k) {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	n = int32(uint32(c) >> 5)
	o = E + n&134217472 + n&224
	at = *(*int64)(unsafe.Add(a, uint32(o)))
	au = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(l))%64))&(au^-1) == 0 {
		goto j
	}
i:
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(c)>>9)))) = uint8(G)
j:
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(H+l))))
	if p == 31 {
		goto b
	}
	if p == 246 {
		goto b
	}
	I = 31
	J = *(*int32)(unsafe.Add(a, _consts[92]))
	f = int32(uint32(c) >> 13)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+f))))
	switch K + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
b:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	Fn1020(m, b+112, b+96, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(as))+8))
	if r != 0 {
		goto m
	}
	d = -1
e:
	t = h + c
	Y = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if Y <= d {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = d
n:
	if c == 0 {
		goto a
	}
	Z = 0
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	if u == Z {
		goto a
	}
	v = int32(uint32(c) >> 4)
	if uint32(c) < uint32(u) {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	w = int32(uint32(c) >> 5)
	x = aa + w&134217472 + w&224
	aI = *(*int64)(unsafe.Add(a, uint32(x)))
	aJ = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if aI&(int64(1)<<(uint(base.I64_extend_i32_u(v))%64))&(aJ^-1) == 0 {
		goto p
	}
o:
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(c)>>9)))) = uint8(ac)
p:
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ad+v))))
	if y == 31 {
		goto a
	}
	if y == 246 {
		goto a
	}
	ae = 31
	af = *(*int32)(unsafe.Add(a, _consts[92]))
	i = int32(uint32(c) >> 13)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+i))))
	switch ag + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
a:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	m.G0 = b + 128
	return
d:
	Fn2536(m, 42, 3768)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2536(m, 42, 3712)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(c)>>4)))) = uint8(I)
	goto b
l:
	if c&8191 != 0 {
		goto b
	}
	goto f
k:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[93]))
	g = N + f*12
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if O&8 == L {
		q = f
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = P
s:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	R = base.I32_rem_u_s(c-q<<13, Q)
	if R == 0 {
		goto f
	}
	goto b
c:
	return
m:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	U = Fn1409(m, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(U)
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	s = Fn1410(m, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if s == -1 {
		d = -1
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(h+r+s<<2)))
	d = X + -1
	goto e
g:
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(c)>>4)))) = uint8(ae)
	goto a
r:
	if c&8191 != 0 {
		goto a
	}
	goto g
q:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[93]))
	j = ai + i*12
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if aj&8 == ah {
		z = i
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = ak
t:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	am = base.I32_rem_u_s(c-z<<13, al)
	if am == 0 {
		goto g
	}
	goto a
	goto a
}
func Fn1413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, f, c, E, l, n, F, o, p, G, H, I, q, J int32
	var K, g, L, N, O, h, P, Q, r, R, S, T, U, i, s, V int32
	var W, t, X, Y, d, u, Z, aa, v, w, ab, x, y, ac, ad, ae int32
	var z, af, ag, j, ah, ai, aj, k, ak, al, A, am, an, ao, ap, aq int32
	var ar, as, at float64
	var au, av, e, aw, ax, ay, az, aA, aB, B, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK int64
	C = m.G0
	b = C - 144
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D != 30 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f&-129 == 67 {
		goto d
	}
	if f < 5 {
		goto d
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ar) == 0) != 0 {
		goto d
	}
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(as)
	if c == 0 {
		goto b
	}
	E = 0
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	if l == E {
		goto b
	}
	n = int32(uint32(c) >> 4)
	if uint32(c) < uint32(l) {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	o = int32(uint32(c) >> 5)
	p = F + o&134217472 + o&224
	au = *(*int64)(unsafe.Add(a, uint32(p)))
	av = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if au&(int64(1)<<(uint(base.I64_extend_i32_u(n))%64))&(av^-1) == 0 {
		goto j
	}
i:
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(c)>>9)))) = uint8(H)
j:
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(I+n))))
	if q == 30 {
		goto b
	}
	if q == 246 {
		goto b
	}
	J = 30
	K = *(*int32)(unsafe.Add(a, _consts[92]))
	g = int32(uint32(c) >> 13)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+g))))
	switch L + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	Fn1020(m, b+128, b+96, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(at))+8))
	if s != 0 {
		goto m
	}
	d = -1
e:
	u = i + c
	Z = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if Z <= d {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = d
n:
	if c == 0 {
		goto a
	}
	aa = 0
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	if v == aa {
		goto a
	}
	w = int32(uint32(c) >> 4)
	if uint32(c) < uint32(v) {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	x = int32(uint32(c) >> 5)
	y = ab + x&134217472 + x&224
	aH = *(*int64)(unsafe.Add(a, uint32(y)))
	aI = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if aH&(int64(1)<<(uint(base.I64_extend_i32_u(w))%64))&(aI^-1) == 0 {
		goto p
	}
o:
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(c)>>9)))) = uint8(ad)
p:
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(ae+w))))
	if z == 30 {
		goto a
	}
	if z == 246 {
		goto a
	}
	af = 30
	ag = *(*int32)(unsafe.Add(a, _consts[92]))
	j = int32(uint32(c) >> 13)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+j))))
	switch ah + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
a:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 144
	return
d:
	Fn2536(m, 42, 38784)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2536(m, 42, 38728)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(c)>>4)))) = uint8(J)
	goto b
l:
	if c&8191 != 0 {
		goto b
	}
	goto f
k:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[93]))
	h = O + g*12
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if P&8 == N {
		r = g
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = Q
s:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	S = base.I32_rem_u_s(c-r<<13, R)
	if S == 0 {
		goto f
	}
	goto b
c:
	return
m:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	V = Fn1409(m, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(V)
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	t = Fn1410(m, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if t == -1 {
		d = -1
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i+s+t<<2)))
	d = Y + -1
	goto e
g:
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(c)>>4)))) = uint8(af)
	goto a
r:
	if c&8191 != 0 {
		goto a
	}
	goto g
q:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[93]))
	k = aj + j*12
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if ak&8 == ai {
		A = j
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+8))
	A = al
t:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	an = base.I32_rem_u_s(c-A<<13, am)
	if an == 0 {
		goto g
	}
	goto a
	goto a
}
func Fn1427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, c, d, H, l, n, I, J, K, L, N, O, o, p, q int32
	var r, s, P, Q, t, u, v, w, R, e, x, y, S, z, h, i int32
	var j, A, k int32
	var T, U, f, V, g, W float64
	var X, Y, B, Z, aa, ab, ac, ad, C, ae, af, ag, ah, D, E, ai int64
	var aj, ak, al, F int64
	G = m.G0
	b = G - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = c + base.I32_trunc_sat_f64_u(T)
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	l = c + H
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	J = Fn1409(m, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(J)
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	L = Fn1410(m, b+96, b+80, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+I+L<<2))) = -1
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if C == 1 {
		o = l3
		goto f
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	Fn1034(m, b+144, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = b + 144
f:
	U = *(*float64)(unsafe.Add(a, uint32(o)))
	f = base.F64_add(base.F64_mul(U, float64(8)), base.F64_convert_i32_s(n))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto c
	}
	r = base.I32_trunc_sat_f64_s(f)
g:
	*(*int64)(unsafe.Add(a, uint32(c+r))) = -1
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+s)+4))
	if C == 1 {
		t = l3
		goto i
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn1034(m, b+144, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = b + 144
i:
	V = *(*float64)(unsafe.Add(a, uint32(t)))
	g = base.F64_add(base.F64_mul(V, float64(8)), base.F64_convert_i32_s(P))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto d
	}
	w = base.I32_trunc_sat_f64_s(g)
j:
	*(*int64)(unsafe.Add(a, uint32(c+w))) = -2251799813685248
h:
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = R + 1
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(e)
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	W = *(*float64)(unsafe.Add(a, uint32(l3)))
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	ak = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	x = Fn2642(m, b+16, b)
	a = m.M
	if x != 2 {
		z = x
		goto k
	}
	if E == 2 {
		goto b
	}
	if E&4294967167 != 67 {
		goto b
	}
	if e != 0 {
		goto b
	}
	y = base.I32_trunc_sat_f64_u(W)
	if y == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+y)))
	z = base.B2i32(S == 0)
k:
	if z == 0 {
		goto b
	}
l:
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if h <= e {
		k = e
		goto e
	}
	i = e
	j = c + (n + e<<3)
m:
	al = *(*int64)(unsafe.Add(a, uint32(j)))
	if al != -1 {
		k = i
		goto e
	}
	A = i + 1
	if h != A {
		i = A
		j = j + 8
		goto m
	}
	k = h
e:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
b:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 160
	return
a:
	return
c:
	if base.F64_lt(f, float64(0)) != 0 {
		goto n
	}
	p = 2147483647
o:
	if base.F64_ne(f, f) != 0 {
		goto p
	}
	q = p
q:
	r = q
	goto g
n:
	p = -2147483648
	goto o
p:
	q = 0
	goto q
d:
	if base.F64_lt(g, float64(0)) != 0 {
		goto r
	}
	u = 2147483647
s:
	if base.F64_ne(g, g) != 0 {
		goto t
	}
	v = u
u:
	w = v
	goto j
r:
	u = -2147483648
	goto s
t:
	v = 0
	goto u
}
func Fn1486(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, az, aA, D, E, F, G, H, j, I, J, aB, aC, aD, aE, aF int64
	var K, L, N, O, P, k, Q, R, aG, aH, aI, aJ, aK, S, T, U int64
	var V, W, l, X, Y, aL, aM, aN, n, Z, aa, aO, aP, aQ, aR int64
	var aS, b, o, f, v, ab, ac, ad, w, p, aT, aU, aV, g, q, ae int32
	var aW, af, aX, x, ag, ah, aY, aZ, ai, a0, a1, aj, ak, al, y, r int32
	var a2, a3, a4, h, s, am, a5, an, a6, z, ao, ap, a7, a8, aq, a9 int32
	var ar, as, at, A, t, ba, bb, bc, i, u, au, bd, av, be, B, aw int32
	var ax, bf, bg, ay, bh, bi int32
	var bj, c, d, e, bk, bl float64
	C = 0
	aS = m.G0
	b = aS - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	f = o + l1
	bj = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bj
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = base.I64_extend_i32_u(v)
	switch v + -67 {
	case 0:
		goto l
	case 1, 2, 3, 4:
		goto m
	case 5:
		goto n
	default:
	}
	if v == 195 {
		goto o
	}
m:
	Fn2536(m, 42, 33544)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bk = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = bk
	bl = *(*float64)(unsafe.Add(a, uint32(f)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = bl
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	aO = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn2481(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.G0 = b + 336
	return
o:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	as = 72
	at = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[2]))))
	A = ar * 12
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	ba = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	if uint32(ba) <= uint32(t) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3]))) = t + at
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bb+int32(uint32(t)>>4)))) = uint8(as)
	i = t
q:
	u = o + i
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	au = b + 192
	e = *(*float64)(unsafe.Add(a, uint32(au)))
	S = *(*int64)(unsafe.Add(a, uint32(au)+8))
	T = S + -1
	if 3 < uint64(T) {
		goto c
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	U = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(U) {
		goto s
	}
	V = U
t:
	l = V
f:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = bg + i
	*(*int32)(unsafe.Add(a, uint32(ay))) = 1
	if l == 0 {
		goto u
	}
	X = l
v:
	*(*int64)(unsafe.Add(a, uint32(ay+bf)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(i)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	aL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	Fn1199(m, b+304, b+176, b+160)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
l:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	ak = 72
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[2]))))
	y = aj * 12
	r = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	if uint32(a2) <= uint32(r) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3]))) = r + al
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(r)>>4)))) = uint8(ak)
	h = r
x:
	s = o + h
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	am = b + 96
	d = *(*float64)(unsafe.Add(a, uint32(am)))
	K = *(*int64)(unsafe.Add(a, uint32(am)+8))
	L = K + -1
	if 3 < uint64(L) {
		goto d
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto y
	}
	N = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(N) {
		goto z
	}
	O = N
A:
	k = O
g:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = a8 + h
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	if k == 0 {
		goto B
	}
	Q = k
C:
	*(*int64)(unsafe.Add(a, uint32(aq+a7)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(h)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	aG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn1136(m, b+304, b+80, b+64)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
n:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	ac = 72
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[2]))))
	w = ab * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	if uint32(aT) <= uint32(p) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3]))) = p + ad
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(p)>>4)))) = uint8(ac)
	g = p
E:
	q = o + g
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	ae = b + 144
	c = *(*float64)(unsafe.Add(a, uint32(ae)))
	D = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	E = D + -1
	if 3 < uint64(E) {
		goto e
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto F
	}
	F = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(F) {
		goto G
	}
	G = F
H:
	j = G
h:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = aZ + g
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	if j == 0 {
		goto I
	}
	I = j
J:
	*(*int64)(unsafe.Add(a, uint32(ai+aY)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(g)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	Fn1153(m, b+304, b+128, b+112)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
D:
	aV = Fn2538(m, ad, ac)
	a = m.M
	g = aV
	goto E
e:
	j = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto h
F:
	if base.F64_ge(c, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto e
	}
K:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	ah = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
L:
	j = base.I64_extend_i32_u(ah) | -2212217395085312
	goto h
G:
	G = 9221120237041090560
	goto H
i:
	aW = 0
	af = Fn2516(m, aW, 4)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	x = af + aX
	H = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(c, float64(0))
	if uint64(H) < 4294967296 {
		goto M
	}
	ag = 2
N:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ag
	ah = af
	goto L
M:
	ag = 1
	goto N
I:
	I = -2243003720663040
	goto J
a:
	return
w:
	a4 = Fn2538(m, al, ak)
	a = m.M
	h = a4
	goto x
d:
	k = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
y:
	if base.F64_ge(d, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
O:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	ap = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
P:
	k = base.I64_extend_i32_u(ap) | -2212217395085312
	goto g
z:
	O = 9221120237041090560
	goto A
j:
	a5 = 0
	an = Fn2516(m, a5, 4)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	z = an + a6
	P = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(d, float64(0))
	if uint64(P) < 4294967296 {
		goto Q
	}
	ao = 2
R:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ao
	ap = an
	goto P
Q:
	ao = 1
	goto R
B:
	Q = -2243003720663040
	goto C
p:
	bc = Fn2538(m, at, as)
	a = m.M
	i = bc
	goto q
c:
	l = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
r:
	if base.F64_ge(e, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
S:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	ax = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
T:
	l = base.I64_extend_i32_u(ax) | -2212217395085312
	goto f
s:
	V = 9221120237041090560
	goto t
k:
	bd = 0
	av = Fn2516(m, bd, 4)
	a = m.M
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	B = av + be
	W = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(e, float64(0))
	if uint64(W) < 4294967296 {
		goto U
	}
	aw = 2
V:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aw
	ax = av
	goto T
U:
	aw = 1
	goto V
u:
	X = -2243003720663040
	goto v
}
func Fn1497(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, k, P, l, Q, r, n, h, s, t, R, c, g, S, T int32
	var u, v, w, o, i, U, V, W, X, d, Y, x, j, y, Z, aa int32
	var ab, ac int32
	var ad, ae, p, z, A, B, C, D, E, f, F, af float64
	var G, H, I, ag, ah, ai, aj, ak, al, J, am, an, ao, ap, K, q int64
	var L, aq, N, e, ar, as, at, au, av, aw, ax, ay, az, aA int64
	O = m.G0
	b = O - 288
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k&-129 == 67 {
		goto b
	}
	if k < 6 {
		goto b
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0) != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P != 6 {
		goto f
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	if l&-129 == 67 {
		goto c
	}
	if l < 6 {
		goto c
	}
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ae) == 0) != 0 {
		goto c
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	I = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	Fn1172(m, b+272, b+160, b+144, 1083501751)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	r = b + 240
	n = b + 128
	h = b + 112
	s = 1
	t = 0
	J = 0
	R = m.G0
	c = R - 96
	m.G0 = c
	g = Fn2607(m, t, 6)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = an
	Fn2613(m, g, t, c+48)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ap
	Fn2613(m, g, s, c+32)
	a = m.M
	K = 2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	Fn2613(m, g, 2, c+16)
	a = m.M
	q = int64(*(*uint32)(unsafe.Add(a, uint32(h)+8)))
	p = *(*float64)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	switch S + -53 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
		f = float64(0)
	}
d:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto e
	}
	u = base.I32_trunc_sat_f64_s(f)
j:
	if u&1 != 0 {
		goto k
	}
	F = base.F64_convert_i32_s(s)
l:
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = F
	L = 1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	aq = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	Fn2613(m, g, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(g)
	m.G0 = c + 96
	af = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4678328517698519040
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(af))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	v = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[2]))))
	o = v * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	if uint32(U) <= uint32(i) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3]))) = i + w
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	W = 72
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>4)))) = uint8(W)
	d = i
n:
	Y = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	j = x + d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 7
	y = d + 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	base.MemoryFill(m, x+y, int32(0), int32(56))
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	Fn2613(m, d, 0, b+96)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	Fn2613(m, d, 1, b+80)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	Fn2613(m, d, 2, b+64)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	Fn2613(m, d, 3, b+48)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn2613(m, d, 4, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	Fn2613(m, d, 5, b+16)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn2613(m, d, 6, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 51
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 288
	return
c:
	Fn2536(m, 42, 41048)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	Fn1499(m, b+272, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2536(m, 42, 41000)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2536(m, 42, 40960)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	if base.I32_trunc_sat_f64_u(p) == 58872 {
		goto o
	}
	D = float64(0)
p:
	if q == 6 {
		goto q
	}
	E = float64(0)
r:
	f = E
	goto d
i:
	if base.I32_trunc_sat_f64_u(p) == 58976 {
		goto s
	}
	B = float64(0)
t:
	if q == 6 {
		goto u
	}
	C = float64(0)
v:
	f = C
	goto d
h:
	if base.I32_trunc_sat_f64_u(p) == 58960 {
		goto w
	}
	z = float64(0)
x:
	if q == 6 {
		goto y
	}
	A = float64(0)
z:
	f = A
	goto d
w:
	z = float64(1)
	goto x
y:
	A = z
	goto z
s:
	B = float64(1)
	goto t
u:
	C = B
	goto v
o:
	D = float64(1)
	goto p
q:
	E = D
	goto r
e:
	T = Fn2525(m, f)
	a = m.M
	u = T
	goto j
k:
	F = float64(4)
	goto l
m:
	X = Fn2538(m, w, 72)
	a = m.M
	d = X
	goto n
}
func Fn1503(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, k, P, l, Q, r, n, h, s, t, R, c, g, S, T int32
	var u, v, w, o, i, U, V, W, X, d, Y, x, j, y, Z, aa int32
	var ab, ac int32
	var ad, ae, p, z, A, B, C, D, E, f, F, af float64
	var G, H, I, ag, ah, ai, aj, ak, al, J, am, an, ao, ap, K, q int64
	var L, aq, N, e, ar, as, at, au, av, aw, ax, ay, az, aA int64
	O = m.G0
	b = O - 288
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k&-129 == 67 {
		goto b
	}
	if k < 6 {
		goto b
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0) != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P != 6 {
		goto f
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	if l&-129 == 67 {
		goto c
	}
	if l < 6 {
		goto c
	}
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ae) == 0) != 0 {
		goto c
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	I = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	Fn1172(m, b+272, b+160, b+144, 1083501751)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	r = b + 240
	n = b + 128
	h = b + 112
	s = 1
	t = 0
	J = 0
	R = m.G0
	c = R - 96
	m.G0 = c
	g = Fn2607(m, t, 6)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = an
	Fn2613(m, g, t, c+48)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ap
	Fn2613(m, g, s, c+32)
	a = m.M
	K = 2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	Fn2613(m, g, 2, c+16)
	a = m.M
	q = int64(*(*uint32)(unsafe.Add(a, uint32(h)+8)))
	p = *(*float64)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	switch S + -53 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
		f = float64(0)
	}
d:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto e
	}
	u = base.I32_trunc_sat_f64_s(f)
j:
	if u&1 != 0 {
		goto k
	}
	F = base.F64_convert_i32_s(s)
l:
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = F
	L = 1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	aq = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	Fn2613(m, g, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(g)
	m.G0 = c + 96
	af = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4678329617210146816
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(af))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	v = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[2]))))
	o = v * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	if uint32(U) <= uint32(i) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3]))) = i + w
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	W = 72
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>4)))) = uint8(W)
	d = i
n:
	Y = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	j = x + d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 7
	y = d + 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	base.MemoryFill(m, x+y, int32(0), int32(56))
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	Fn2613(m, d, 0, b+96)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	Fn2613(m, d, 1, b+80)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	Fn2613(m, d, 2, b+64)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	Fn2613(m, d, 3, b+48)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn2613(m, d, 4, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	Fn2613(m, d, 5, b+16)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn2613(m, d, 6, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 51
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 288
	return
c:
	Fn2536(m, 42, 41048)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	Fn1499(m, b+272, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2536(m, 42, 41000)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2536(m, 42, 40960)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	if base.I32_trunc_sat_f64_u(p) == 58872 {
		goto o
	}
	D = float64(0)
p:
	if q == 6 {
		goto q
	}
	E = float64(0)
r:
	f = E
	goto d
i:
	if base.I32_trunc_sat_f64_u(p) == 58976 {
		goto s
	}
	B = float64(0)
t:
	if q == 6 {
		goto u
	}
	C = float64(0)
v:
	f = C
	goto d
h:
	if base.I32_trunc_sat_f64_u(p) == 58960 {
		goto w
	}
	z = float64(0)
x:
	if q == 6 {
		goto y
	}
	A = float64(0)
z:
	f = A
	goto d
w:
	z = float64(1)
	goto x
y:
	A = z
	goto z
s:
	B = float64(1)
	goto t
u:
	C = B
	goto v
o:
	D = float64(1)
	goto p
q:
	E = D
	goto r
e:
	T = Fn2525(m, f)
	a = m.M
	u = T
	goto j
k:
	F = float64(4)
	goto l
m:
	X = Fn2538(m, w, 72)
	a = m.M
	d = X
	goto n
}
func Fn1564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aQ, b, aR, aS, aT, d, c, e, n, J, s, K, L, N, O, aU int32
	var P, Q, aV, R, S, aW, aX, aY, T, aZ, a0, t, a1, a2, a3, u int32
	var a4, a5, U, a6, a7, a8, a9, v, w, ba, bb, V, bc, h, bd, W int32
	var X, be, Y, Z, aa, bf, bg, bh, bi, ab, bj, ac, ad, bk, bl, bm int32
	var ae, af, bn, x, bo, bp, bq, y, br, bs, ag, bt, bu, f, ah, ai int32
	var i, aj, ak, al, z, am, g, A, an, ao, ap, aq, ar, B, j, C int32
	var as, at, au, av, D, o, k, aw, ax, ay, E, F, az, aA, aB, aC int32
	var aD, G, p, aE, aF, bv, aG, q, H, bw, aH, I, aI, aJ, l, aK int32
	var aL, r, aM, aN, bx int32
	var by, bz, bA, bB float64
	var aO, bC, bD, bE, bF, aP, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, bR int64
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aR == 7 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	f = aS
c:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_s(l2)
	ah = *(*int32)(unsafe.Add(a, uint32(f+l4)+64))
	if ah != 0 {
		aN = ah
		goto j
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	ai = b + 48
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = i + l4
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+64))
	if ak != 0 {
		aM = ak
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if al == 5 {
		r = 0
		goto e
	}
	bB = *(*float64)(unsafe.Add(a, uint32(ai)))
	z = base.I32_trunc_sat_f64_u(bB)
	am = 2147483647
	if uint32(z) < uint32(am) {
		goto l
	}
	g = am
m:
	A = *(*int32)(unsafe.Add(a, uint32(i+z)))
	if al != 67 {
		goto n
	}
	an = 1
	ao = A << (uint(an) % 32)
	if an <= ao {
		goto o
	}
	l = 374761393
d:
	aK = (int32(uint32(l)>>15) ^ l) * -2048144777
	aL = (int32(uint32(aK)>>13) ^ aK) * -1028477379
	r = int32(uint32(aL)>>16) ^ aL
e:
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = r
	aM = r
k:
	aN = aM
j:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	bP = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bR
	Fn1195(m, l0, b+32, b+16, b, aN, l4, l5)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto p
	}
f:
	m.G0 = b + 80
	return
i:
	aT = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(by)
	if c == aT {
		f = d
		goto c
	}
	e = d + c
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if n == 0 {
		f = d
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d+l4+n<<2&28)))
	if int32(uint32(s)>>16) != n {
		goto q
	}
	K = d + J
	L = s & 65535
	N = 3
	O = L << (uint(N) % 32)
	bz = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(K+O+s&65528+8))) = bz
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(K+L+O&524224))) = uint8(aO)
	if uint32(base.I32_wrap_i64(aO)) < uint32(N) {
		goto b
	}
	aU = 0
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	if P == aU {
		goto b
	}
	Q = int32(uint32(c) >> 4)
	if uint32(c) < uint32(P) {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
	R = int32(uint32(c) >> 5)
	S = aV + R&134217472 + R&224
	bC = *(*int64)(unsafe.Add(a, uint32(S)))
	bD = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if bC&(int64(1)<<(uint(base.I64_extend_i32_u(Q))%64))&(bD^-1) == 0 {
		goto s
	}
r:
	aW = *(*int32)(unsafe.Add(a, _consts[7]))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(c)>>9)))) = uint8(aX)
s:
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aY+Q))))
	if T == 7 {
		goto b
	}
	if T == 246 {
		goto b
	}
	aZ = 7
	a0 = *(*int32)(unsafe.Add(a, _consts[92]))
	t = int32(uint32(c) >> 13)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+t))))
	switch a1 + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
b:
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto f
q:
	a9 = *(*int32)(unsafe.Add(a, _consts[95]))
	v = l4 + 20
v:
	w = d + v
	ba = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if ba != n {
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(w+20)))
	if bb == a9 {
		goto x
	}
w:
	V = v + 12
	if l4+44 <= V {
		f = d
		goto c
	}
	v = V
	goto v
g:
	a8 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(c)>>4)))) = uint8(aZ)
	goto b
u:
	if c&8191 != 0 {
		goto b
	}
	goto g
t:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[93]))
	u = a3 + t*12
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if a4&8 == a2 {
		U = t
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	U = a5
y:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	a7 = base.I32_rem_u_s(c-U<<13, a6)
	if a7 == 0 {
		goto g
	}
	goto b
x:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bc != 0 {
		f = d
		goto c
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if uint32(bd&65535) <= uint32(h) {
		f = d
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = 0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d+W)+4)))
	if base.B2i32(W == X)|int32(uint32(be&16)>>4) == X {
		f = d
		goto c
	}
	Y = d + J
	Z = 3
	aa = h << (uint(Z) % 32)
	bA = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(Y+aa+h&65528+8))) = bA
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(Y+h+aa&524224))) = uint8(aP)
	bf = h + 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(bg)
	if uint32(base.I32_wrap_i64(aP)) < uint32(Z) {
		goto a
	}
	bh = 7
	if c == 0 {
		goto a
	}
	bi = 0
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	if ab == bi {
		goto a
	}
	if uint32(c) < uint32(ab) {
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = int32(uint32(c) >> 5)
	ad = bj + ac&134217472 + ac&224
	bG = *(*int64)(unsafe.Add(a, uint32(ad)))
	bH = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if bG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bH^-1) == 0 {
		goto A
	}
z:
	bk = *(*int32)(unsafe.Add(a, _consts[7]))
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(c)>>9)))) = uint8(bl)
A:
	bm = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = bm + int32(uint32(c)>>4)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af == 7 {
		goto a
	}
	if af == 246 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[92]))
	x = int32(uint32(c) >> 13)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn+x))))
	switch bo + -1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
a:
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	goto f
h:
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bh)
	goto a
C:
	if c&8191 != 0 {
		goto a
	}
	goto h
B:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[93]))
	y = bq + x*12
	br = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if br&8 == bp {
		ag = x
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ag = bs
D:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	bu = base.I32_rem_u_s(c-ag<<13, bt)
	if bu == 0 {
		goto h
	}
	goto a
l:
	g = z
	goto m
n:
	G = g + A
	if A < 4 {
		q = g
		H = 374761393
		goto E
	}
	p = g
	aE = 374761393
F:
	aF = p + 4
	bv = *(*int32)(unsafe.Add(a, uint32(i+4+p)))
	aG = base.I32_rotl(bv*-1028477379+aE, int32(17)) * 668265263
	if p+8 <= G {
		p = aF
		aE = aG
		goto F
	}
	q = aF
	H = aG
E:
	if G == q {
		I = H
		goto G
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i+q)+4))
	aH = -1
	I = base.I32_rotl(bw&int32(int64(aH<<(uint((G-q)<<3)%32))^int64(aH))*-1028477379+H, int32(17)) * 668265263
G:
	aI = (int32(uint32(I)>>15) ^ I) * -2048144777
	aJ = (int32(uint32(aI)>>13) ^ aI) * -1028477379
	r = int32(uint32(aJ)>>16) ^ aJ
	goto e
o:
	ap = g + ao
	aq = 0
	ar = aq
	B = aq
	j = g + 2
	C = 374761393
H:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(i+j+2))))
	at = int32(int64(as&255<<(uint(B)%32)) | int64(ar))
	au = B + 8
	if au != 32 {
		D = at
		o = au
		k = C
		goto I
	}
	av = 0
	D = av
	o = av
	k = base.I32_rotl(at*-1028477379+C, int32(17)) * 668265263
I:
	aw = int32(uint32(as) >> 8)
	if aw == 0 {
		E = D
		F = o
		goto J
	}
	ax = int32(int64(aw<<(uint(o)%32)) | int64(D))
	ay = o + 8
	if ay == 32 {
		goto K
	}
	E = ax
	F = ay
J:
	if ap <= j {
		goto L
	}
	aB = E
	aC = F
	aD = k
M:
	ar = aB
	B = aC
	j = j + 2
	C = aD
	goto H
L:
	if F == 0 {
		l = k
		goto d
	}
	l = base.I32_rotl(E*-1028477379+k, int32(17)) * 668265263
	goto d
K:
	az = base.I32_rotl(ax*-1028477379+k, int32(17)) * 668265263
	aA = 0
	if j < ap {
		aB = aA
		aC = aA
		aD = az
		goto M
	}
	l = az
	goto d
p:
	return
}
func Fn1573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ai, bw, bx, aj, F, by, bz, ak, al, G, am, H, an, ao, s, ap int64
	var aq, ar, bA, bB, bC, as, I, bD, bE, at, au, J, av, K, aw, ax int64
	var t, ay, az, aA, bF, bG, bH, aB, L, bI, bJ, aC, aD, N, aE, O int64
	var aF, aG, u, aH, aI, aJ, bK, bL, bM, aK, P, bN, bO, aL, aM, Q int64
	var aN, R, aO, aP, v, aQ, aR, aS, bP int64
	var S, T, c, bQ, aT, d, aU, e float64
	var aV, aW, b, U, aX, aY, aZ, a0, f, a1, a2, g, bR, w, V, bS int32
	var a3, x, a4, a5, bT, h, n, bU, bV, bW, W, bX, a6, X, y, bY int32
	var bZ, a7, b0, b1, b2, b3, a8, a9, b4, i, o, b5, b6, b7, Y, b8 int32
	var ba, Z, z, b9, ca, bb, cb, cc, cd, ce, bc, bd, aa, A, cf, cg int32
	var ch, be, ci, j, p, cj, ck, cl, ab, cm, bf, ac, B, cn, co, bg int32
	var cp, cq, cr, cs, k, ad, bh, bi, C, ae, ct, bj, bk, bl, bm, bn int32
	var bo, bp, af, D, cu, cv, cw, bq, cx, l, q, cy, cz, cA, ag, cB int32
	var br, ah, E, cC, cD, bs, cE, cF, cG, cH, r, bt, bu, bv int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bR, bV, b0, b3, b6, cb, ce, ck, cp, cs, cz, cE, cH
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	T = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = base.F64_sub(S, T)
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto c
	}
	b = base.I32_trunc_sat_f64_s(c)
p:
	bQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = base.I32_trunc_sat_f64_u(bQ)
	aX = 2147483647
	if uint32(U) < uint32(aX) {
		goto q
	}
	aY = aX
r:
	aT = base.F64_convert_i32_u(aY)
	d = base.F64_add(base.F64_add(S, S), aT)
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto d
	}
	f = base.I32_trunc_sat_f64_s(d)
s:
	aU = base.F64_add(T, T)
	e = base.F64_add(aU, aT)
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto e
	}
	g = base.I32_trunc_sat_f64_s(e)
t:
	bR = base.B2i32(f <= g)
	if f <= g {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	V = g
u:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(w+4+V))))
	if 255 < uint32(bS) {
		goto v
	}
	a3 = V + 2
	if f <= a3 {
		goto f
	}
	V = a3
	goto u
c:
	if base.F64_lt(c, float64(0)) != 0 {
		goto w
	}
	aV = 2147483647
x:
	if base.F64_ne(c, c) != 0 {
		goto y
	}
	aW = aV
z:
	b = aW
	goto p
w:
	aV = -2147483648
	goto x
y:
	aW = 0
	goto z
d:
	if base.F64_lt(d, float64(0)) != 0 {
		goto A
	}
	aZ = 2147483647
B:
	if base.F64_ne(d, d) != 0 {
		goto C
	}
	a0 = aZ
D:
	f = a0
	goto s
q:
	aY = U
	goto r
A:
	aZ = -2147483648
	goto B
C:
	a0 = 0
	goto D
e:
	if base.F64_lt(e, float64(0)) != 0 {
		goto E
	}
	a1 = 2147483647
F:
	if base.F64_ne(e, e) != 0 {
		goto G
	}
	a2 = a1
H:
	g = a2
	goto t
E:
	a1 = -2147483648
	goto F
G:
	a2 = 0
	goto H
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(r)
	if b < 1 {
		goto g
	}
	if x == 0 {
		goto g
	}
	bt = 4
	base.MemoryCopy(m, w+r+bt, w+base.I32_trunc_sat_f64_u(base.F64_add(aU, base.F64_convert_i32_u(U+bt))), x)
g:
	bu = 0
	if bu < b {
		goto I
	}
	bv = bu
J:
	*(*int32)(unsafe.Add(a, uint32(w+r))) = bv
	return
K:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[62]))))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bo<<1)+uint32(_consts[2]))))
	af = bo * 12
	D = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	cu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4])))
	if uint32(cu) <= uint32(D) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3]))) = D + bp
	cv = *(*int32)(unsafe.Add(a, _consts[5]))
	cw = 67
	*(*uint8)(unsafe.Add(a, uint32(cv+int32(uint32(D)>>4)))) = uint8(cw)
	r = D
	goto a
f:
	a8 = b + 6
	if uint32(a8) < 8193 {
		goto M
	}
	a9 = 195
	b4 = m.G0
	i = b4 - 32
	m.G0 = i
	o = a8
h:
	b5 = *(*int32)(unsafe.Add(a, _consts[6]))
	if b5 != 0 {
		goto N
	}
	Fn2540(m)
	a = m.M
	goto h
v:
	x = b << 1
	a4 = x + 6
	if uint32(a4) < 8193 {
		goto K
	}
	a5 = 67
	bT = m.G0
	h = bT - 32
	m.G0 = h
	n = a4
i:
	bU = *(*int32)(unsafe.Add(a, _consts[6]))
	if bU != 0 {
		goto O
	}
	Fn2540(m)
	a = m.M
	goto i
P:
	r = a7
	goto a
Q:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = b1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	bA = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bA) >> 20)
	b2 = *(*int32)(unsafe.Add(a, _consts[65]))
	b3 = Fn2510(m, b2, 33561962, h)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = h + 32
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3]))) = y + a6
	bZ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(y)>>4)))) = uint8(a5)
	a7 = y
	goto j
O:
	bV = 0
	bw = *(*int64)(unsafe.Add(a, _consts[66]))
	bx = *(*int64)(unsafe.Add(a, _consts[67]))
	aj = bw + bx
	F = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	by = *(*int64)(unsafe.Add(a, _consts[69]))
	if by < 51 {
		H = F
		goto S
	}
	bz = *(*int64)(unsafe.Add(a, _consts[70]))
	ak = bz << 1
	al = 134217728
	if ak < al {
		goto T
	}
	G = al
U:
	if F < G {
		goto V
	}
	am = F
W:
	H = am
S:
	an = 134217728
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(ao) < uint64(an) {
		goto X
	}
	s = 0
Y:
	ap = 1048576
	if uint64(ap) < uint64(s) {
		goto Z
	}
	aq = ap
aa:
	if uint64(s) < uint64(H) {
		goto ab
	}
	ar = H
ac:
	if aj < ar {
		goto ad
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn2559(m, aj)
	a = m.M
ad:
	if uint32(n) < 8193 {
		goto ae
	}
	bW = Fn2560(m, n, a5)
	a = m.M
	a7 = bW
	goto j
T:
	G = ak
	goto U
V:
	am = G
	goto W
X:
	s = int64(uint64(an-ao) >> 2)
	goto Y
Z:
	aq = s
	goto aa
ab:
	ar = aq
	goto ac
ae:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[62]))))
	bX = Fn2558(m, W)
	a = m.M
	if bX == 0 {
		goto Q
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[2]))))
	X = W * 12
	y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	bY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	if uint32(bY) <= uint32(y) {
		n = a6
		goto i
	}
	goto R
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	if f <= g {
		goto af
	}
	bh = 2147483647
	if uint32(k) < uint32(bh) {
		goto ag
	}
	bi = bh
ah:
	C = bi
	ae = g
ai:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ad+4+ae))))
	*(*uint8)(unsafe.Add(a, uint32(ad+C)+4)) = uint8(ct)
	bj = C + 1
	if bj < C {
		goto aj
	}
	bk = bj
ak:
	bl = ae + 2
	if bl < f {
		C = bk
		ae = bl
		goto ai
	}
af:
	bm = 0
	if bm < b {
		goto al
	}
	bn = bm
am:
	*(*int32)(unsafe.Add(a, uint32(ad+k))) = bn
	return
M:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+13)>>3))+uint32(_consts[62]))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[2]))))
	aa = bc * 12
	A = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	if uint32(cf) <= uint32(A) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3]))) = A + bd
	cg = *(*int32)(unsafe.Add(a, _consts[5]))
	ch = 195
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(A)>>4)))) = uint8(ch)
	k = A
	goto b
ao:
	k = bb
	goto b
ap:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cc
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	bF = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(bF) >> 20)
	cd = *(*int32)(unsafe.Add(a, _consts[65]))
	ce = Fn2510(m, cd, 33561962, i)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = i + 32
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3]))) = z + ba
	ca = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(ca+int32(uint32(z)>>4)))) = uint8(a9)
	bb = z
	goto k
N:
	b6 = 0
	bB = *(*int64)(unsafe.Add(a, _consts[66]))
	bC = *(*int64)(unsafe.Add(a, _consts[67]))
	as = bB + bC
	I = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	bD = *(*int64)(unsafe.Add(a, _consts[69]))
	if bD < 51 {
		K = I
		goto ar
	}
	bE = *(*int64)(unsafe.Add(a, _consts[70]))
	at = bE << 1
	au = 134217728
	if at < au {
		goto as
	}
	J = au
at:
	if I < J {
		goto au
	}
	av = I
av:
	K = av
ar:
	aw = 134217728
	ax = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(ax) < uint64(aw) {
		goto aw
	}
	t = 0
ax:
	ay = 1048576
	if uint64(ay) < uint64(t) {
		goto ay
	}
	az = ay
az:
	if uint64(t) < uint64(K) {
		goto aA
	}
	aA = K
aB:
	if as < aA {
		goto aC
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn2559(m, as)
	a = m.M
aC:
	if uint32(o) < 8193 {
		goto aD
	}
	b7 = Fn2560(m, o, a9)
	a = m.M
	bb = b7
	goto k
as:
	J = at
	goto at
au:
	av = J
	goto av
aw:
	t = int64(uint64(aw-ax) >> 2)
	goto ax
ay:
	az = t
	goto az
aA:
	aA = az
	goto aB
aD:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[62]))))
	b8 = Fn2558(m, Y)
	a = m.M
	if b8 == 0 {
		goto ap
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[2]))))
	Z = Y * 12
	z = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3])))
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
	if uint32(b9) <= uint32(z) {
		o = ba
		goto h
	}
	goto aq
an:
	be = 195
	ci = m.G0
	j = ci - 32
	m.G0 = j
	p = bd
l:
	cj = *(*int32)(unsafe.Add(a, _consts[6]))
	if cj != 0 {
		goto aE
	}
	Fn2540(m)
	a = m.M
	goto l
aF:
	k = bg
	goto b
aG:
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cq
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	bK = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(bK) >> 20)
	cr = *(*int32)(unsafe.Add(a, _consts[65]))
	cs = Fn2510(m, cr, 33561962, j)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = j + 32
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3]))) = B + bf
	co = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(co+int32(uint32(B)>>4)))) = uint8(be)
	bg = B
	goto m
aE:
	ck = 0
	bG = *(*int64)(unsafe.Add(a, _consts[66]))
	bH = *(*int64)(unsafe.Add(a, _consts[67]))
	aB = bG + bH
	L = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	bI = *(*int64)(unsafe.Add(a, _consts[69]))
	if bI < 51 {
		O = L
		goto aI
	}
	bJ = *(*int64)(unsafe.Add(a, _consts[70]))
	aC = bJ << 1
	aD = 134217728
	if aC < aD {
		goto aJ
	}
	N = aD
aK:
	if L < N {
		goto aL
	}
	aE = L
aM:
	O = aE
aI:
	aF = 134217728
	aG = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(aG) < uint64(aF) {
		goto aN
	}
	u = 0
aO:
	aH = 1048576
	if uint64(aH) < uint64(u) {
		goto aP
	}
	aI = aH
aQ:
	if uint64(u) < uint64(O) {
		goto aR
	}
	aJ = O
aS:
	if aB < aJ {
		goto aT
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn2559(m, aB)
	a = m.M
aT:
	if uint32(p) < 8193 {
		goto aU
	}
	cl = Fn2560(m, p, be)
	a = m.M
	bg = cl
	goto m
aJ:
	N = aC
	goto aK
aL:
	aE = N
	goto aM
aN:
	u = int64(uint64(aF-aG) >> 2)
	goto aO
aP:
	aI = u
	goto aQ
aR:
	aJ = aI
	goto aS
aU:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[62]))))
	cm = Fn2558(m, ab)
	a = m.M
	if cm == 0 {
		goto aG
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[2]))))
	ac = ab * 12
	B = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
	cn = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
	if uint32(cn) <= uint32(B) {
		p = bf
		goto l
	}
	goto aH
ag:
	bi = k
	goto ah
aj:
	bk = 2147483647
	goto ak
al:
	bn = b
	goto am
L:
	bq = 67
	cx = m.G0
	l = cx - 32
	m.G0 = l
	q = bp
n:
	cy = *(*int32)(unsafe.Add(a, _consts[6]))
	if cy != 0 {
		goto aV
	}
	Fn2540(m)
	a = m.M
	goto n
aW:
	r = bs
	goto a
aX:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = cF
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	bP = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(bP) >> 20)
	cG = *(*int32)(unsafe.Add(a, _consts[65]))
	cH = Fn2510(m, cG, 33561962, l)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = l + 32
	goto aW
aY:
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3]))) = E + br
	cD = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(E)>>4)))) = uint8(bq)
	bs = E
	goto o
aV:
	cz = 0
	bL = *(*int64)(unsafe.Add(a, _consts[66]))
	bM = *(*int64)(unsafe.Add(a, _consts[67]))
	aK = bL + bM
	P = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	bN = *(*int64)(unsafe.Add(a, _consts[69]))
	if bN < 51 {
		R = P
		goto aZ
	}
	bO = *(*int64)(unsafe.Add(a, _consts[70]))
	aL = bO << 1
	aM = 134217728
	if aL < aM {
		goto a0
	}
	Q = aM
a1:
	if P < Q {
		goto a2
	}
	aN = P
a3:
	R = aN
aZ:
	aO = 134217728
	aP = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(aP) < uint64(aO) {
		goto a4
	}
	v = 0
a5:
	aQ = 1048576
	if uint64(aQ) < uint64(v) {
		goto a6
	}
	aR = aQ
a7:
	if uint64(v) < uint64(R) {
		goto a8
	}
	aS = R
a9:
	if aK < aS {
		goto ba
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn2559(m, aK)
	a = m.M
ba:
	if uint32(q) < 8193 {
		goto bb
	}
	cA = Fn2560(m, q, bq)
	a = m.M
	bs = cA
	goto o
a0:
	Q = aL
	goto a1
a2:
	aN = Q
	goto a3
a4:
	v = int64(uint64(aO-aP) >> 2)
	goto a5
a6:
	aR = v
	goto a7
a8:
	aS = aR
	goto a9
bb:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[62]))))
	cB = Fn2558(m, ag)
	a = m.M
	if cB == 0 {
		goto aX
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[2]))))
	ah = ag * 12
	E = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	cC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4])))
	if uint32(cC) <= uint32(E) {
		q = br
		goto n
	}
	goto aY
I:
	bv = b
	goto J
}
func Fn1580(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, c, u, f, v, w, x, y, g, z, d, h, A, B, i int32
	var j, k, l, C, D, E, F int32
	var e, n, G, H, I, J, K, L, N, O, P, Q, o, R, S, p int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var q, af, ag, ah, ai, r, s float64
	t = m.G0
	b = t - 240
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.I32_wrap_i64(e)
	if c&-129 == 67 {
		goto c
	}
	if c < 6 {
		goto c
	}
	n = e & 4294967295
	q = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(q) == 0) != 0 {
		goto c
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if G&4294967167 == 67 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H&4294967167 != 67 {
		goto f
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l2))) = O
e:
	if c != 9 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	if n != 9 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	Fn1540(m, b+224, b+128)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = base.I32_trunc_sat_f64_u(af)
	if f == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v+f))))
	if w != 0 {
		goto a
	}
h:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	p = 4674204249582731264
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	Fn1197(m, b+208, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if y != 6 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(ag) != 62872 {
		goto a
	}
	g = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = z + base.I32_trunc_sat_f64_u(ah)
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if A == g {
		goto i
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn1226(m, l0, b+48, b+32, 1, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
d:
	m.G0 = b + 240
	return
c:
	Fn2536(m, 42, 30784)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	Fn1015(m, b+224, b+144)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto g
	}
b:
	return
a:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	Fn1569(m, b+160, b+80, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	ai = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(ai) != 0 {
		goto j
	}
	r = float64(0)
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if E == 7 {
		goto l
	}
	s = float64(1)
m:
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	goto d
i:
	if h&33 == 0 {
		l = g
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = 0
	if j < i {
		goto o
	}
	k = j
p:
	l = k
n:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn1047(m, l0, b+16, b, 1, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto d
o:
	k = i
	goto p
j:
	r = float64(1)
	goto k
l:
	s = r
	goto m
}
func Fn1623(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, i, j, n, k, l, e, K, L, N, r, O, P, Q, s int32
	var t, R, S, u, v, w, x, y, T, z, A int32
	var U, V, B, C, o, p, D, q, f float64
	var W, c, E, X, Y, d, F, g, G, Z, h, H, I int64
	_, _ = R, S
	J = m.G0
	b = J - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = i + base.I32_trunc_sat_f64_u(U)
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = i + base.I32_trunc_sat_f64_u(V)
	W = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	if base.I64_extend_i32_s(n) != W {
		goto f
	}
	if n < 1 {
		goto k
	}
	l = i
	e = 0
l:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(K) <= uint32(e) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(L) <= uint32(e) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = *(*int64)(unsafe.Add(a, uint32(l+N)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
c:
	X = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(O) <= uint32(e) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(P) <= uint32(e) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+Q)))
	if d == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(d) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
e:
	g = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	Z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	h = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	B = *(*float64)(unsafe.Add(a, uint32(b)+64))
	C = *(*float64)(unsafe.Add(a, uint32(b)+48))
	t = Fn2642(m, b+16, b)
	a = m.M
	if t != 2 {
		z = t
		goto g
	}
	R = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto o
	}
	o = C
p:
	S = base.B2i32(base.I32_wrap_i64(h) == 2)
	if base.I32_wrap_i64(h) == 2 {
		goto q
	}
	p = B
r:
	if base.I32_wrap_i64(g) == 2 {
		goto s
	}
	H = g
t:
	u = base.I32_wrap_i64(H)
	if base.I32_wrap_i64(h) == 2 {
		goto u
	}
	I = h
v:
	v = base.I32_wrap_i64(I)
	if v&-129 != 67 {
		goto h
	}
	if u != 1 {
		goto h
	}
	D = float64(0)
	if base.F64_ne(o, D) != 0 {
		f = D
		goto a
	}
	w = base.I32_trunc_sat_f64_u(p)
	if w != 0 {
		y = w
		goto i
	}
j:
	A = e + 1
	if n != A {
		l = l + 8
		e = A
		goto l
	}
k:
	f = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 80
	return
f:
	f = float64(0)
	goto a
b:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	goto c
m:
	if c&4398046511104 != 0 {
		r = b + 32
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
d:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	goto e
n:
	if d&4398046511104 != 0 {
		s = b + 32
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto e
g:
	if z == 0 {
		goto f
	}
	goto j
o:
	o = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto p
q:
	p = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(B))
	goto r
s:
	H = 1
	goto t
i:
	T = *(*int32)(unsafe.Add(a, uint32(i+y)))
	z = base.B2i32(T == 0)
	goto g
h:
	q = float64(0)
	if v != 1 {
		f = q
		goto a
	}
	if u&-129 != 67 {
		f = q
		goto a
	}
	if base.F64_ne(p, float64(0)) != 0 {
		f = q
		goto a
	}
	x = base.I32_trunc_sat_f64_u(o)
	if x == 0 {
		goto j
	}
	y = x
	goto i
u:
	I = 1
	goto v
}
func Fn1716(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, j, k, c, l, n, f, w, x, y, o, z int32
	var A, B, C, D int32
	var p, d, E, g, q, F, G, H, I, J, K, L, N, O, P, Q int64
	var R, S, T, U, V, W, X, h int64
	var e, Y, Z, r, aa, i float64
	s = m.G0
	b = s - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(t-(b+176)) < 131073 {
		goto d
	}
	Fn936(m, b+176)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 1 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch j + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto j
	case 5:
		goto k
	default:
	}
	if j == 195 {
		goto e
	}
j:
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn1154(m, b+160, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	X = *(*int64)(unsafe.Add(a, uint32(b)+168))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = aa
	h = X
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2224
	return
a:
	return
e:
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	Fn1119(m, b+160, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn1154(m, b+160, b+128, b+112)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
k:
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(e, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto g
	}
	c = base.I32_trunc_sat_f64_u(e)
l:
	if 2147483646 < uint32(c) {
		goto h
	}
	if base.F64_ne(e, base.F64_convert_i32_u(c)) != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(Y)
	f = l + n
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(w) <= uint32(c) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(x) <= uint32(c) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+y+c<<3)))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto m
	}
	i = base.F64_reinterpret_i64(d)
	h = 1
	goto f
g:
	if base.F64_gt(e, float64(0)) != 0 {
		goto n
	}
	k = 0
o:
	c = k
	goto l
n:
	k = -1
	goto o
h:
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn1154(m, b+160, b+64, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(n)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	Fn1616(m, b+160, b+32, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
m:
	if d&4398046511104 == 0 {
		goto p
	}
	o = b + 160
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = Z
	g = E
q:
	if base.I32_wrap_i64(g) != 0 {
		i = r
		h = g
		goto f
	}
	goto c
p:
	r = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	g = int64(uint64(d)>>43) & 255
	goto q
}
func Fn1717(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, h, o, p, q, r, s, t, i, j, u, v, w int32
	var d, x, y int32
	var e, f, z, A, B, C, g, D, E, F, G, H, I, J, K, L int64
	var N, O, P, c, Q, R, S, T, U, V int64
	var W float64
	_ = y
	k = m.G0
	b = k - 2400
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(l-(b+304)) < 131073 {
		goto b
	}
	Fn936(m, b+304)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 195 {
		goto e
	}
	if h != 67 {
		goto f
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn1143(m, l0, b+176, b+160, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	m.G0 = b + 2400
	return
a:
	return
g:
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561786
	x = *(*int32)(unsafe.Add(a, _consts[65]))
	y = Fn2510(m, x, 33561804, d)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn2647(m, b+288, b+128, 119760, 1482488)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if r == 6 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn1714(m, b+240, b+112, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto c
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn1106(m, l0, b+224, b+208, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
h:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(b)+288))
	i = base.I32_trunc_sat_f64_u(W)
	j = *(*int32)(unsafe.Add(a, uint32(t+i)))
	if 1845 <= uint32(j) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	u = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[96])))
	m.T0[u].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+240, base.I64_extend_i32_u(i)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, f, l, n, o, p, q, r, g, h, s, t, u int32
	var d, v, w int32
	var e, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, c, U, V, W, X, Y, Z, aa, ab int64
	var ac float64
	_ = w
	i = m.G0
	b = i - 2368
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(j-(b+288)) < 131073 {
		goto b
	}
	Fn936(m, b+288)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 195 {
		goto e
	}
	if f != 67 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn1657(m, l0, b+192, b+176, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.G0 = b + 2368
	return
a:
	return
g:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561786
	v = *(*int32)(unsafe.Add(a, _consts[65]))
	w = Fn2510(m, v, 33561804, d)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	Fn2647(m, b+272, b+144, 119776, 1482992)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if p == 6 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn1721(m, b+256, b+128, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto c
e:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn1494(m, l0, b+240, b+224, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = base.I32_trunc_sat_f64_u(ac)
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if 1845 <= uint32(h) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[96])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+256, base.I64_extend_i32_u(g)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1738(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, h, o, p, q, r, s, t, i, j, u, v, w int32
	var d, x, y int32
	var e, f, z, A, B, C, g, D, E, F, G, H, I, J, K, L int64
	var N, O, P, c, Q, R, S, T, U, V int64
	var W float64
	_ = y
	k = m.G0
	b = k - 2400
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(l-(b+304)) < 131073 {
		goto b
	}
	Fn936(m, b+304)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 195 {
		goto e
	}
	if h != 67 {
		goto f
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn1068(m, l0, b+176, b+160, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	m.G0 = b + 2400
	return
a:
	return
g:
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561786
	x = *(*int32)(unsafe.Add(a, _consts[65]))
	y = Fn2510(m, x, 33561804, d)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn2647(m, b+288, b+128, 119904, 1483856)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if r == 6 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn1714(m, b+240, b+112, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto c
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn1027(m, l0, b+224, b+208, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
h:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(b)+288))
	i = base.I32_trunc_sat_f64_u(W)
	j = *(*int32)(unsafe.Add(a, uint32(t+i)))
	if 1845 <= uint32(j) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	u = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[96])))
	m.T0[u].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+240, base.I64_extend_i32_u(i)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1743(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, h, o, p, q, r, s, t, i, j, u, v, w int32
	var d, x, y int32
	var e, f, z, A, B, C, g, D, E, F, G, H, I, J, K, L int64
	var N, O, P, c, Q, R, S, T, U, V int64
	var W float64
	_ = y
	k = m.G0
	b = k - 2400
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(l-(b+304)) < 131073 {
		goto b
	}
	Fn936(m, b+304)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 195 {
		goto e
	}
	if h != 67 {
		goto f
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn1137(m, l0, b+176, b+160, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	m.G0 = b + 2400
	return
a:
	return
g:
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561786
	x = *(*int32)(unsafe.Add(a, _consts[65]))
	y = Fn2510(m, x, 33561804, d)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn2647(m, b+288, b+128, 119952, 1484216)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if r == 6 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn1714(m, b+240, b+112, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto c
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn1103(m, l0, b+224, b+208, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
h:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(b)+288))
	i = base.I32_trunc_sat_f64_u(W)
	j = *(*int32)(unsafe.Add(a, uint32(t+i)))
	if 1845 <= uint32(j) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	u = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[96])))
	m.T0[u].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+240, base.I64_extend_i32_u(i)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1750(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Y, b, Z, q, aa, h, r, s, ab, t, ac, i, u, v, ad, w int32
	var ae, j, x, y, af, z, ag, k, A, B, ah int32
	var c, d, e, f float64
	var C, D, E, F, G, l, H, I, J, K, L, n, N, O, P, Q int64
	var R, o, S, T, U, V, W, p, X, g, ai, aj, ak int64
	Y = m.G0
	b = Y - 112
	m.G0 = b
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	D = C + -1
	if 3 < uint64(D) {
		goto a
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto m
	}
	E = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(E) {
		goto n
	}
	F = E
o:
	l = F
e:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	I = H + -1
	if 3 < uint64(I) {
		goto b
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto p
	}
	J = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(J) {
		goto q
	}
	K = J
r:
	n = K
f:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	e = *(*float64)(unsafe.Add(a, uint32(l5)))
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	O = N + -1
	if 3 < uint64(O) {
		goto c
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto s
	}
	P = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(P) {
		goto t
	}
	Q = P
u:
	o = Q
g:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	f = *(*float64)(unsafe.Add(a, uint32(l6)))
	S = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	T = S + -1
	if 3 < uint64(T) {
		goto d
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto v
	}
	U = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(U) {
		goto w
	}
	V = U
x:
	p = V
h:
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(l1))
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	ai = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	Fn1751(m, l0, b+32, b+16, b, base.I32_wrap_i64(int64(uint64(l1)>>32)), b+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto y
	}
	m.G0 = b + 112
	return
a:
	l = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
m:
	if base.F64_ge(c, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
z:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
A:
	l = base.I64_extend_i32_u(s) | -2212217395085312
	goto e
n:
	F = 9221120237041090560
	goto o
i:
	Z = 0
	q = Fn2516(m, Z, 4)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	h = q + aa
	G = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(c, float64(0))
	if uint64(G) < 4294967296 {
		goto B
	}
	r = 2
C:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	s = q
	goto A
B:
	r = 1
	goto C
b:
	n = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
p:
	if base.F64_ge(d, float64(0)) == 0 {
		goto D
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
D:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	v = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
E:
	n = base.I64_extend_i32_u(v) | -2212217395085312
	goto f
q:
	K = 9221120237041090560
	goto r
j:
	ab = 0
	t = Fn2516(m, ab, 4)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	i = t + ac
	L = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(d, float64(0))
	if uint64(L) < 4294967296 {
		goto F
	}
	u = 2
G:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	v = t
	goto E
F:
	u = 1
	goto G
c:
	o = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto g
s:
	if base.F64_ge(e, float64(0)) == 0 {
		goto H
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
H:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	y = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
I:
	o = base.I64_extend_i32_u(y) | -2212217395085312
	goto g
t:
	Q = 9221120237041090560
	goto u
k:
	ad = 0
	w = Fn2516(m, ad, 4)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	j = w + ae
	R = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(e, float64(0))
	if uint64(R) < 4294967296 {
		goto J
	}
	x = 2
K:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	y = w
	goto I
J:
	x = 1
	goto K
d:
	p = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto h
v:
	if base.F64_ge(f, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
L:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	B = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
M:
	p = base.I64_extend_i32_u(B) | -2212217395085312
	goto h
w:
	V = 9221120237041090560
	goto x
l:
	af = 0
	z = Fn2516(m, af, 4)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	k = z + ag
	W = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(f, float64(0))
	if uint64(W) < 4294967296 {
		goto N
	}
	A = 2
O:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	B = z
	goto M
N:
	A = 1
	goto O
y:
	return
}
func Fn2473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var X, b, Y, Z, q, aa, h, r, s, ab, t, ac, i, u, v, ad int32
	var w, ae, j, x, y, af, z, ag, k, A, B, ah, ai int32
	var c, d, e, f float64
	var C, D, E, F, G, l, H, I, J, K, L, n, N, O, P, Q int64
	var R, o, S, T, U, V, W, p, g, aj, ak, al, am int64
	X = m.G0
	b = X - 96
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y != 33 {
		goto n
	}
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	D = C + -1
	if 3 < uint64(D) {
		goto a
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto o
	}
	E = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(E) {
		goto p
	}
	F = E
q:
	l = F
e:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	I = H + -1
	if 3 < uint64(I) {
		goto b
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	J = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(J) {
		goto s
	}
	K = J
t:
	n = K
f:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	e = *(*float64)(unsafe.Add(a, uint32(l5)))
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	O = N + -1
	if 3 < uint64(O) {
		goto c
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	P = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(P) {
		goto v
	}
	Q = P
w:
	o = Q
g:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	f = *(*float64)(unsafe.Add(a, uint32(l6)))
	S = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	T = S + -1
	if 3 < uint64(T) {
		goto d
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	U = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(U) {
		goto y
	}
	V = U
z:
	p = V
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn1751(m, l0, b+32, b+16, b, 4, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto i
	}
	m.G0 = b + 96
	return
n:
	Fn2536(m, 42, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto A
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
A:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
B:
	l = base.I64_extend_i32_u(s) | -2212217395085312
	goto e
p:
	F = 9221120237041090560
	goto q
j:
	Z = 0
	q = Fn2516(m, Z, 4)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	h = q + aa
	G = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(c, float64(0))
	if uint64(G) < 4294967296 {
		goto C
	}
	r = 2
D:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	s = q
	goto B
C:
	r = 1
	goto D
b:
	n = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
r:
	if base.F64_ge(d, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
E:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	v = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
F:
	n = base.I64_extend_i32_u(v) | -2212217395085312
	goto f
s:
	K = 9221120237041090560
	goto t
k:
	ab = 0
	t = Fn2516(m, ab, 4)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	i = t + ac
	L = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(d, float64(0))
	if uint64(L) < 4294967296 {
		goto G
	}
	u = 2
H:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	v = t
	goto F
G:
	u = 1
	goto H
c:
	o = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto g
u:
	if base.F64_ge(e, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
I:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	y = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
J:
	o = base.I64_extend_i32_u(y) | -2212217395085312
	goto g
v:
	Q = 9221120237041090560
	goto w
l:
	ad = 0
	w = Fn2516(m, ad, 4)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	j = w + ae
	R = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(e, float64(0))
	if uint64(R) < 4294967296 {
		goto K
	}
	x = 2
L:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	y = w
	goto J
K:
	x = 1
	goto L
d:
	p = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto h
x:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	B = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
N:
	p = base.I64_extend_i32_u(B) | -2212217395085312
	goto h
y:
	V = 9221120237041090560
	goto z
m:
	af = 0
	z = Fn2516(m, af, 4)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	k = z + ag
	W = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(f, float64(0))
	if uint64(W) < 4294967296 {
		goto O
	}
	A = 2
P:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	B = z
	goto N
O:
	A = 1
	goto P
i:
	return
}
func Fn2554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, o, b, g, c, p, q, r, X, s, e, t, u, v, h, w int32
	var Y, x, y, z, A, B, C, D, E, Z, j, F, G, f, i, aa int32
	var ab, ac, ad, k, H, I, l, ae, af, J, n, ag, d, K, ah, ai int32
	var L, aj, ak, N, al, am, O, P, an, ao int32
	var Q, ap, R, S, aq, T, U, V, ar, as int64
	W = 0
	o = *(*int32)(unsafe.Add(a, _consts[93]))
	b = o + l0*12
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[97]))))
	p = c << 3
	q = 1
	if uint32(q) < uint32(p) {
		goto d
	}
	r = q
e:
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = int64(*(*uint16)(unsafe.Add(a, uint32(b))))
	s = W
	e = X + l0<<8
	t = r
f:
	ap = *(*int64)(unsafe.Add(a, uint32(e)))
	u = e + 16
	R = *(*int64)(unsafe.Add(a, uint32(u)))
	v = e + 8
	S = *(*int64)(unsafe.Add(a, uint32(v)))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_popcnt(R&S)*Q + aq
	T = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = T
	if l1 != 0 {
		goto g
	}
	U = T
h:
	V = ap & (S | U)
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	h = s + base.I32_wrap_i64(base.I64_popcnt(V))
	w = t + -1
	if w != 0 {
		s = h
		e = e + 32
		t = w
		goto f
	}
	if h != 0 {
		goto i
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Y&4 == 0 {
		goto b
	}
	x = g << 2
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[98])))
	if y == 0 {
		goto b
	}
	z = y + -1
	if z != l0 {
		goto j
	}
	E = x + 33845520
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
b:
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(j)
	F = 3
	G = c & F
	if uint32((c+-1)&255) < uint32(F) {
		H = j
		goto l
	}
	f = 0
m:
	i = 0
	aa = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*uint8)(unsafe.Add(a, uint32(aa+l0+f))) = uint8(i)
	ab = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*uint8)(unsafe.Add(a, uint32(ab+l0+f+1))) = uint8(i)
	ac = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*uint8)(unsafe.Add(a, uint32(ac+l0+f+2))) = uint8(i)
	ad = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*uint8)(unsafe.Add(a, uint32(ad+l0+f+3))) = uint8(i)
	k = f + 4
	if c&252 != k {
		f = k
		goto m
	}
	if G == 0 {
		goto n
	}
	H = k
l:
	I = G
	l = H + l0
o:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*uint8)(unsafe.Add(a, uint32(af+l))) = uint8(ae)
	J = I + -1
	if J != 0 {
		I = J
		l = l + 1
		goto o
	}
n:
	if 15 <= uint32((c+-2)&255) {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))))
	if 7 < uint32(n) {
		goto c
	}
	ag = n + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(c<<5+n<<2)+uint32(_consts[100]))) = l0
	return
d:
	r = p
	goto e
g:
	U = R ^ -1
	goto h
a:
	return
i:
	al = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(al)
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = as + base.I64_extend_i32_u(h)*Q
	am = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[101]))))
	if uint32(am) <= uint32(h) {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if O&4 != 0 {
		goto a
	}
	P = g << 2
	an = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	ao = O | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[98]))) = l0 + 1
	goto a
j:
	A = z
p:
	B = o + A*12
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C == 0 {
		goto b
	}
	D = C + -1
	if D != l0 {
		A = D
		goto p
	}
	E = B + 8
	goto k
c:
	d = l0
	K = c
q:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*uint8)(unsafe.Add(a, uint32(ai+d))) = uint8(ah)
	L = int32(uint32(d)>>3) & 536870904
	ar = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[102]))) = int64(1)<<(uint(base.I64_extend_i32_u(d))%64) | ar
	aj = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = aj + 1
	ak = *(*int32)(unsafe.Add(a, _consts[104]))
	if uint32(ak) <= uint32(d) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = d
r:
	N = K + -1
	if N != 0 {
		d = d + 1
		K = N
		goto q
	}
	goto a
	goto a
}
func Fn2633(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var S, b, T, c, j, p, U, z, i, q, r, V, k, s, A, f int32
	var t, l, B, W, C, D, X, Y, Z, E, F, G, d, g, e, H int32
	var I, aa, J, u, ab, K, v, L, ac, ad, N, w, x, ae, O, y int32
	var af, n, P int32
	var h float64
	var o, Q, R int64
	S = m.G0
	b = S - 48
	m.G0 = b
	if base.F64_lt(l1, float64(0)) != 0 {
		goto d
	}
	h = l1
	c = l0
e:
	if base.F64_lt(h, float64(9.007199254740992e+15)) == 0 {
		goto b
	}
	if base.F64_ne(h, base.F64_trunc(h)) != 0 {
		goto b
	}
	o = base.I64_trunc_sat_f64_u(h)
	j = 0
	p = 1
f:
	Q = 10
	R = base.I64_div_u_s(o, Q)
	U = base.I32_wrap_i64(o-R*Q) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+16+j))) = uint8(U)
	z = 1
	i = j + z
	if 9 < uint64(o) {
		o = R
		j = i
		p = p + z
		goto f
	}
	if i&3 == 0 {
		s = c
		A = i
		goto g
	}
	q = 0
	r = b + 15
h:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(r+i))))
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(V)
	k = q + 1
	if p&3 != k {
		q = k
		r = r + -1
		goto h
	}
	s = c + k
	A = i - k
g:
	if uint32(j) < 3 {
		G = s
		goto i
	}
	f = s
	t = A
j:
	l = b + 12 + t
	B = 3
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l+B))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(W)
	C = 1
	D = 2
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
	*(*uint8)(unsafe.Add(a, uint32(f+C))) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l+C))))
	*(*uint8)(unsafe.Add(a, uint32(f+D))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(f+B))) = uint8(Z)
	E = f + 4
	F = t + -4
	if F != 0 {
		f = E
		t = F
		goto j
	}
	G = E
i:
	P = G - l0
k:
	m.G0 = b + 48
	return P
d:
	T = 45
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(T)
	h = base.F64_neg(l1)
	c = l0 + 1
	goto e
b:
	d = Fn2632(m, h, b+16, b+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = g + 1
	if 20 < g {
		goto c
	}
	if e < d {
		goto c
	}
	if d == 0 {
		goto l
	}
	base.MemoryCopy(m, c, b+16, d)
l:
	H = e - d
	if H == 0 {
		goto m
	}
	base.MemoryFill(m, c+d, int32(48), H)
m:
	n = c + e
a:
	P = n - l0
	goto k
c:
	if 20 < uint32(g) {
		goto n
	}
	if e == 0 {
		goto o
	}
	base.MemoryCopy(m, c, b+16, e)
o:
	I = c + e
	aa = 46
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aa)
	J = I + 1
	u = d - e
	if u == 0 {
		goto p
	}
	base.MemoryCopy(m, J, b+16+e, u)
p:
	n = J + u
	goto a
n:
	if uint32(g) < 4294967290 {
		goto q
	}
	ab = 11824
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ab)
	K = c + 2
	v = g ^ -1
	if v == 0 {
		goto r
	}
	base.MemoryFill(m, K, int32(48), v)
r:
	L = K + v
	if d == 0 {
		goto s
	}
	base.MemoryCopy(m, L, b+16, d)
s:
	n = L + d
	goto a
q:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ac)
	if 2 <= d {
		goto t
	}
	x = c + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	ae = m.G0
	O = 16
	y = ae - O
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b
	af = Fn2512(m, x, 33561714, b)
	a = m.M
	m.G0 = y + O
	n = x + af
	goto a
t:
	ad = 46
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ad)
	N = c + 2
	w = d + -1
	if w == 0 {
		goto v
	}
	base.MemoryCopy(m, N, b+16|1, w)
v:
	x = N + w
	goto u
}
func Fn2642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, f, y, z, c, d, A, t, n, B, C, L, u, o, v, D int32
	var q, E, w, x, b int32
	var F, G, N, O, g, p, i, l, P, Q, R, j, k int64
	var S, T, e, h, H, I, J, r, s, U, V float64
	K = m.G0
	f = K - 32
	m.G0 = f
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	y = base.I32_wrap_i64(F)
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	z = base.I32_wrap_i64(G)
	if z != 1 {
		goto f
	}
	if y == 1 {
		goto d
	}
f:
	N = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = F
	c = y
	p = G
	d = z
	i = N
	l = O
	e = S
	h = T
e:
	A = 1
	if d == 0 {
		t = A
		goto g
	}
	t = base.B2i32(d == 7) & base.B2i32(base.I32_trunc_sat_f64_u(h) == 0)
g:
	if c == 0 {
		C = A
		goto h
	}
	n = base.I32_trunc_sat_f64_u(e)
	B = base.B2i32(c == 7) & base.B2i32(n == 0)
	if t|B != 1 {
		goto i
	}
	C = B
h:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l1))) = e
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	b = t & C
a:
	m.G0 = f + 32
	return b
d:
	U = *(*float64)(unsafe.Add(a, uint32(l0)))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.F64_eq(U, V)
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l1))) = r
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	goto d
i:
	if d&-129 != 67 {
		goto k
	}
	if c&-129 == 67 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
		*(*float64)(unsafe.Add(a, uint32(l1))) = e
		*(*float64)(unsafe.Add(a, uint32(l0))) = h
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = i
		P = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(f))) = Q
		R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = R
		L = Fn2629(m, f+16, f)
		a = m.M
		b = L
		goto a
	}
k:
	if d != 2 {
		goto l
	}
	j = 1
	k = l
	r = e
	s = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(h))
m:
	w = base.I32_wrap_i64(k)
	x = base.I32_wrap_i64(j)
	if x != 1 {
		g = k
		c = w
		p = j
		d = x
		i = j
		l = k
		e = r
		h = s
		goto e
	}
	if w != 1 {
		g = k
		c = w
		p = j
		d = x
		i = j
		l = k
		e = r
		h = s
		goto e
	}
	goto j
l:
	if c == 2 {
		j = i
		k = 1
		r = base.F64_convert_i32_u(n)
		s = h
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l1))) = e
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	u = 1
	if 5 < uint32(d) {
		goto n
	}
	if int32(1)<<(uint(d)%32)&51 != 0 {
		o = u
		goto c
	}
n:
	if d == 67 {
		o = u
		goto c
	}
	if d == 195 {
		o = u
		goto c
	}
	o = 0
c:
	v = 1
	if 4 < uint32(c) {
		goto o
	}
	if int32(1)<<(uint(c)%32)&22 != 0 {
		q = v
		goto b
	}
o:
	if c == 67 {
		q = v
		goto b
	}
	if c == 195 {
		q = v
		goto b
	}
	D = base.B2i32(c == 5)
	if o|D != 0 {
		q = D
		goto b
	}
	if p != g {
		b = 0
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(l0)))
	if g == 1 {
		b = base.F64_eq(H, e)
		goto a
	}
	b = base.B2i32(base.I32_trunc_sat_f64_u(H) == n)
	goto a
b:
	E = 2
	if o&q != 1 {
		b = E
		goto a
	}
	if d == 5 {
		goto p
	}
	if c != 5 {
		goto q
	}
p:
	if p != g {
		b = 0
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(l0)))
	if g != 1 {
		goto r
	}
	b = base.F64_eq(I, e)
	goto a
q:
	if d != c {
		b = E
		goto a
	}
	if p != g {
		b = 0
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(l0)))
	if g != 1 {
		goto s
	}
	b = base.F64_eq(J, e)
	goto a
r:
	b = base.B2i32(base.I32_trunc_sat_f64_u(I) == n)
	goto a
s:
	b = base.B2i32(base.I32_trunc_sat_f64_u(J) == n)
	goto a
}
func Fn2686(m *base.Module, l0 float64) float64 {
	i := m.M
	var w, g, x int32
	var h int64
	var j, b, k, l, n, c, a, e, f, o, p, q, r, s, t, u float64
	var v, d float64
	w = m.G0
	g = w - 16
	m.G0 = g
	h = int64(uint64(base.I64_reinterpret_f64(l0))>>32) & 2147483647
	if 1072243195 < uint64(h) {
		if 2146435071 < uint64(h) {
			d = base.F64_sub(l0, l0)
		} else {
			x = Fn2676(m, l0, g)
			i = m.M
			c = *(*float64)(unsafe.Add(i, uint32(g)))
			a = base.F64_mul(c, c)
			e = base.F64_mul(a, a)
			f = *(*float64)(unsafe.Add(i, uint32(g)+8))
			switch x & 3 {
			default:
				o = float64(1)
				p = base.F64_mul(a, float64(0.5))
				q = base.F64_sub(o, p)
				d = base.F64_add(q, base.F64_add(base.F64_sub(base.F64_sub(o, q), p), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(c, f))))
			case 1:
				r = base.F64_mul(c, a)
				d = base.F64_neg(base.F64_sub(c, base.F64_add(base.F64_mul(r, float64(0.16666666666666632)), base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(f, float64(0.5)), base.F64_mul(r, base.F64_add(base.F64_mul(base.F64_mul(a, e), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), f))))
			case 2:
				s = float64(1)
				t = base.F64_mul(a, float64(0.5))
				u = base.F64_sub(s, t)
				d = base.F64_neg(base.F64_add(u, base.F64_add(base.F64_sub(base.F64_sub(s, u), t), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(c, f)))))
			case 3:
				v = base.F64_mul(c, a)
				d = base.F64_sub(c, base.F64_add(base.F64_mul(v, float64(0.16666666666666632)), base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(f, float64(0.5)), base.F64_mul(v, base.F64_add(base.F64_mul(base.F64_mul(a, e), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), f)))
			}
		}
	} else {
		if uint64(h) < 1044816030 {
			d = float64(1)
		} else {
			j = float64(1)
			b = base.F64_mul(l0, l0)
			k = base.F64_mul(b, float64(0.5))
			l = base.F64_sub(j, k)
			n = base.F64_mul(b, b)
			d = base.F64_add(l, base.F64_add(base.F64_sub(base.F64_sub(j, l), k), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(n, n), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, math.Float64frombits(uint64(0x8000000000000000))))))
		}
	}
	m.G0 = g + 16
	return d
}
