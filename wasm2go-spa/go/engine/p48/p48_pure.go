package p48

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p47"
	"math"
	"unsafe"
)

func Fn25(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, l, n, o, p, q, d, e, f, g, r, s, t, u, v, w int64
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int64
	var h, i, O, P, j, k, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, b, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw int32
	var ax, ay float64
	c = 0
	aa = m.G0
	b = aa - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab != 7 {
		goto c
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ax) == 0 {
		goto b
	}
c:
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	Fn2612(m, b+352, b+272, 87784, 1124936)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if o != 1 {
		goto b
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(ay, float64(6)) != 0 {
		goto d
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	Fn2612(m, b+288, b+128, 88000, 1125080)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+l1)))
	d = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	v = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	Fn755(m, b+304, af, b+112, b+96, b+80, b+64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if ah == 0 {
		goto e
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1531(m, b+320, b+48, 88040, b+32, 1125008, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l3))) = C
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj == 0 {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn1531(m, b+352, b+16, 4488, b, 1125152, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	m.G0 = b + 368
	return
h:
	Fn2501(m, 42, 67560)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2501(m, 42, 67560)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 67560)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 67560)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*int32)(unsafe.Add(a, uint32(al+l1)))
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	Fn100(m, b+304, am, b+256, b+240)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if ao == 0 {
		goto i
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	Fn1531(m, b+352, b+224, 30856, b+208, 1118096, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	Fn1531(m, b+352, b+192, 87808, b+176, 1118168, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l3))) = T
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar == 0 {
		goto h
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Fn1531(m, b+352, b+160, 4488, b+144, 1125224, 1)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto g
	}
a:
	return
}
func Fn26(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G int32
	var c, H, I, J, K, L, d, e, N, O, P, Q, R, S, T, U int64
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var f, g, al, am, h, i, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay float64
	j = m.G0
	b = j - 368
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k != 7 {
		goto c
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ax) == 0 {
		goto b
	}
c:
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	Fn2612(m, b+352, b+272, 87784, 1125512)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if J != 1 {
		goto b
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(ay, float64(7)) != 0 {
		goto d
	}
b:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	Fn2612(m, b+288, b+128, 88000, 1125584)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(o+l1)))
	d = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn755(m, b+320, p, b+112, b+96, b+80, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if r == 0 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Fn1531(m, b+336, b+48, 88040, b+32, 1119464, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aa
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t == 0 {
		goto f
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn1531(m, b+352, b+16, 4488, b, 1125656, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
g:
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	m.G0 = b + 368
	return
h:
	Fn2501(m, 42, 67560)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2501(m, 42, 67560)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 67560)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 67560)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(v+l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	Fn100(m, b+304, w, b+256, b+240)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if y == 0 {
		goto i
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	Fn1531(m, b+352, b+224, 30856, b+208, 1118096, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	an = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	Fn1531(m, b+352, b+192, 87808, b+176, 1118168, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aq
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B == 0 {
		goto h
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	Fn1531(m, b+352, b+160, 4488, b+144, 1125728, 1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto g
	}
a:
	return
}
func Fn56(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, c, e, r, s, t, u, v, w, f, x, y, z, A int32
	var B, C, D int32
	var g, E, F, h, G, H, I, J, i, K float64
	var d, L, j, k, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, ac, ad, l, n, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, au, o int64
	p = m.G0
	b = p - 352
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	c = q + l1
	g = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = g
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	d = base.I64_extend_i32_u(e) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	Fn2612(m, b+240, b+224, 69792, 1395800)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = g
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	E = *(*float64)(unsafe.Add(a, uint32(c)+360))
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = E
	if k != 1 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
d:
	F = *(*float64)(unsafe.Add(a, uint32(b)+320))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(t)
	h = base.F64_add(F, float64(1))
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = h
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	G = *(*float64)(unsafe.Add(a, uint32(c)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = G
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	Fn2612(m, b+304, b+192, 69792, 1395656)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	Fn1685(m, b+288, b+176, b+160, b+144)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e&255 == 0 {
		goto e
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	Fn1531(m, b+288, b+128, 69792, b+112, 1395728, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2672)))
	H = *(*float64)(unsafe.Add(a, uint32(c)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = base.I64_extend_i32_u(f) & 255
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	I = *(*float64)(unsafe.Add(a, uint32(c)+360))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = I
	if n != 1 {
		goto f
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
b:
	J = *(*float64)(unsafe.Add(a, uint32(b)+320))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(y)
	i = base.F64_add(J, float64(1))
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = i
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	K = *(*float64)(unsafe.Add(a, uint32(c)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = K
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	Fn2612(m, b+304, b+80, 69792, 1395656)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	Fn1685(m, b+288, b+64, b+48, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f&255 == 0 {
		goto g
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn1531(m, b+288, b+16, 69792, b, 1395728, 1)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(l0))) = o
		m.G0 = b + 352
		return
	}
a:
	return
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	Fn989(m, b+320, b+208)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
g:
	Fn2501(m, 42, 67560)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 67560)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	Fn989(m, b+320, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, u, v, w, x, y, z, d, A, B, C, D, E, F, G, H int64
	var I, e, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, ab, ac, ad, ae, af, j, ag, ah, ai, aj, ak, al, am int64
	var k int64
	var an, b, ao, ap, aq, ar, l, n, as, o, p, i, f, at, au, av int32
	var aw, g, ax, ay, h, q, r, s, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH int32
	var t, aI, aJ float64
	c = 0
	an = m.G0
	b = an - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	Fn2612(m, b+336, b+240, 87936, 1426400)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l3))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	Fn1689(m, b+288, b+224, b+208, b+192, b+176)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l4))) = H
	t = *(*float64)(unsafe.Add(a, uint32(l4)))
	aq = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	switch aq {
	case 0:
		goto e
	default:
	case 7:
		goto f
	}
b:
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	l = ar + l1
	I = int64(*(*uint8)(unsafe.Add(a, uint32(l)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	aI = *(*float64)(unsafe.Add(a, uint32(l)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aI
	n = b + 304
	as = 2
	o = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[2]))))
	i = o * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	if uint32(at) <= uint32(f) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3]))) = f + p
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	av = 7
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(f)>>4)))) = uint8(av)
	g = f
h:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(g)
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	h = ay + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(as)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ax)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	q = g + 16
	r = 2147483647
	if uint32(q) < uint32(r) {
		goto i
	}
	s = r
j:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	Fn2439(m, b+288, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = T
k:
	W = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l4))) = X
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA == 0 {
		goto l
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	Fn1531(m, b+288, b+80, 87936, b+64, 1426472, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	Fn2612(m, b+288, b+48, 88040, 1426544)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	if j != 1 {
		goto c
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_ne(aJ, float64(0)) != 0 {
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	Fn2612(m, b+320, b+32, 87960, 1426616)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if aE == 0 {
		goto m
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	Fn1531(m, b+288, b+16, 88784, b, 1426688, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 352
	return
a:
	return
d:
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = V
	goto k
f:
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto d
	}
	goto b
e:
	if base.I32_trunc_sat_f64_u(t) != 0 {
		goto b
	}
	goto d
g:
	aw = Fn2503(m, p, 7)
	a = m.M
	g = aw
	goto h
i:
	s = q
	goto j
m:
	Fn2501(m, 42, 67560)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2501(m, 42, 67560)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, o, p, N, O, q, P, Q, R, S, i, T, U, V, W, X int64
	var Y, j, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, r, aj, s, ak int64
	var al, am, an, ao, ap, t, aq, ar, as, at, au, k int64
	var av, b, aw, u, v, l, f, ax, ay, az, aA, c, aB, g, w, x int32
	var aC, y, aD, z, A, aE, d, aF, B, aG, C, D, aH, aI, aJ, E int32
	var aK, F, G, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2 int32
	var a3, a4, H, I, a5, J, a6, h, K, a7, L, a8, n float64
	e = 0
	av = m.G0
	b = av - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[2]))))
	l = u * 12
	f = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	if uint32(ax) <= uint32(f) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3]))) = f + v
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	az = 37
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(f)>>4)))) = uint8(az)
	c = f
l:
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aB+c))) = l1
	g = c + 32
	w = 0
m:
	x = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	y = aC + g
	*(*uint8)(unsafe.Add(a, uint32(y+-16))) = uint8(x)
	o = 0
	*(*int64)(unsafe.Add(a, uint32(y+-24))) = o
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	z = aD + g
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(z+-8))) = o
	A = w + 2
	if 2 != A {
		g = g + 32
		w = A
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aE+c)+4)) = 2
	d = aw + c
	a3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = a3
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto b
	}
	aF = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	if B == aF {
		goto b
	}
	if uint32(c) < uint32(B) {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, _consts[8]))
	C = int32(uint32(c) >> 5)
	D = aG + C&134217472 + C&224
	N = *(*int64)(unsafe.Add(a, uint32(D)))
	O = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if N&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(O^-1) == 0 {
		goto b
	}
n:
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(c)>>9)))) = uint8(aI)
b:
	a4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a4
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto c
	}
	aJ = 0
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	if E == aJ {
		goto c
	}
	if uint32(c) < uint32(E) {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, _consts[8]))
	F = int32(uint32(c) >> 5)
	G = aK + F&134217472 + F&224
	P = *(*int64)(unsafe.Add(a, uint32(G)))
	Q = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if P&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Q^-1) == 0 {
		goto c
	}
o:
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(c)>>9)))) = uint8(aM)
c:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	Fn2612(m, b+224, b+192, 106888, 1328048)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	if 1 < uint64(i+-1) {
		goto p
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+224))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto f
	}
g:
	a6 = *(*float64)(unsafe.Add(a, uint32(l0)))
	h = a6
q:
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = h
	if 1 < uint64(j+-1) {
		goto r
	}
	K = float64(0)
	if base.F64_gt(h, K)|base.F64_lt(h, K) == 1 {
		goto h
	}
d:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	Fn2612(m, b+240, b+80, 68920, 1328264)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 0
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	if r != s {
		goto s
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_gt(a7, float64(0)) == 0 {
		goto i
	}
e:
	a0 = *(*int32)(unsafe.Add(a, _consts[9]))
	a1 = Fn2579(m, a0+830, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	k = 6
	n = base.F64_convert_i32_u(a1)
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 256
	return
k:
	aA = Fn2503(m, v, 37)
	a = m.M
	c = aA
	goto l
a:
	return
f:
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Fn2612(m, b+240, b+160, 68920, 1328120)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	J = base.F64_convert_i32_u(base.B2i32(Y == 1) & base.F64_eq(a5, float64(0)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = J
	h = J
	goto q
p:
	if i == 0 {
		goto g
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	aO = Fn2487(m, b+176)
	a = m.M
	if aO == 0 {
		goto g
	}
	goto f
h:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	Fn2612(m, b+208, b+128, 106888, 1328192)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn144(m, b+240, aS, b+112, b+96)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto d
r:
	if j == 0 {
		goto d
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	aQ = Fn2487(m, b+144)
	a = m.M
	if aQ == 0 {
		goto d
	}
	goto h
i:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	Fn2612(m, l0, b+32, 106904, 1328336)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 0
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aq != t {
		goto t
	}
	L = float64(0)
	a8 = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_gt(a8, L) != 0 {
		goto e
	}
	k = 7
	n = L
	goto j
s:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	aV = Fn2606(m, b+64, b+48)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == -1 {
		goto e
	}
	goto i
t:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	aY = Fn2606(m, b+16, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == -1 {
		goto e
	}
	k = 7
	n = float64(0)
	goto j
}
func Fn149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, n, C, g, D, E, h, F, G, H, I, J, o, K, i, L int64
	var N, p, O, P, q, r, s, Q, R, f, S, T, U, V, t int64
	var W, b, d, e, X, u, Y, Z, v, j, aa, ab, ac, ad, w, ae int32
	var af, ag, x, ah, ai, y, aj, ak, al, am int32
	var an, k, z, A, ao, l, B, ap, aq, ar float64
	c = 0
	W = m.G0
	b = W - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	u = d + X
	an = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	n = int64(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	C = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	Fn2612(m, b+320, b+176, 106888, 1328480)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+320))
	g = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = k
	if 1 < uint64(g+-1) {
		goto f
	}
	z = float64(0)
	if base.F64_gt(k, z)|base.F64_lt(k, z) == 1 {
		goto d
	}
b:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	w = d + ad
	ao = *(*float64)(unsafe.Add(a, uint32(w)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ao
	o = int64(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn2612(m, b+320, b+96, 107016, 1328624)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+320))
	i = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = l
	if 1 < uint64(i+-1) {
		goto g
	}
	B = float64(0)
	if base.F64_gt(l, B)|base.F64_lt(l, B) == 1 {
		goto e
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto h
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
i:
	m.G0 = b + 336
	return
a:
	return
d:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	j = d + v
	A = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(v)
	h = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	F = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	Fn2612(m, b+240, b+144, 106888, 1328552)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	Fn144(m, b+320, ab, b+128, b+112)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
f:
	if g == 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	Z = Fn2487(m, b+160)
	a = m.M
	if Z == 0 {
		goto b
	}
	goto d
j:
	Fn2501(m, 42, 67560)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	x = d + ag
	ap = *(*float64)(unsafe.Add(a, uint32(x)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ap
	p = int64(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	Fn2612(m, b+320, b+64, 107016, 1328696)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	aq = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aq
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	y = d + ai
	q = int64(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	ar = *(*float64)(unsafe.Add(a, uint32(y)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ar
	if q == 0 {
		goto j
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn1531(m, b+320, b+48, 107016, b+32, 1328768, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	Fn1693(m, b+320, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
g:
	if i == 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	af = Fn2487(m, b+80)
	a = m.M
	if af == 0 {
		goto c
	}
	goto e
h:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto i
}
func Fn227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, x, ab, ac, y, f, z, A, ad, ae, af, ag, ah, q, B, ai int64
	var aj, ak, C, al, am, an, ao, ap, aq, D, ar, as, at, E, au, av int64
	var aw, ax, ay, az, aA, F, aB, aC, G, aD, aE, aF, aG, aH int64
	var aI, b, r, h, aJ, aK, c, H, s, aL, aM, aN, I, aO, t, i int32
	var aP, aQ, J, aR, K, L, u, j, aS, aT, aU, aV, k, aW, aX, l int32
	var N, O, P, d, aY, Q, aZ, a0, a1, a2, a3, R, a4, S, T, v int32
	var n, a5, a6, a7, a8, o, a9, ba, p, U, V, W, X, e, bb, Y int32
	var bc, bd, be int32
	var bf, bg, Z, w, bh, aa, bi, bj, bk, bl, bm, bn, bo float64
	g = 0
	aI = m.G0
	b = aI - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r = base.I32_wrap_i64(x)
	if r != 33 {
		goto f
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	h = b + 256
	aJ = 0
	aK = m.G0
	c = aK - 48
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*float64)(unsafe.Add(a, uint32(b+192)))
	s = H + base.I32_trunc_sat_f64_u(bf)
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if aL == aJ {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aM != 0 {
		goto h
	}
g:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = y
b:
	A = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	I = base.I32_wrap_i64(A)
	if I == 33 {
		goto i
	}
	if I != 6 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665034322607079424
c:
	m.G0 = c + 48
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	aO = Fn2593(m, b+176, 7576, 6)
	a = m.M
	Z = base.F64_convert_i32_s(aO)
k:
	q = x & 4294967295
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(Z, float64(0)) != 0 {
		goto d
	}
	if q != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(w) == 0 {
		goto d
	}
l:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	i = t + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1792)))
	bh = *(*float64)(unsafe.Add(a, uint32(i)+1784))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	ai = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	Fn1680(m, b+240, b+160, b+144)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+240))
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if base.I32_wrap_i64(C) != 0 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(aa) == 0 {
		goto n
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l0))) = aa
e:
	m.G0 = b + 320
	return
f:
	Z = base.F64_convert_i32_u(base.B2i32(2 < uint32(r&-5)) & base.B2i32(r&-129 != 67))
	goto k
h:
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = *(*int64)(unsafe.Add(a, uint32(H+aN)))
	if f == 0 {
		z = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto b
	}
	if f&4398046511104 != 0 {
		Fn2482(m, c+32, f)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665051914793123840
	goto c
i:
	ae = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = af
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	bg = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bg))
	goto c
d:
	bm = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	Fn222(m, b+304, l1, b+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	R = b + 288
	a4 = 3
	S = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[2]))))
	v = S * 12
	n = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	if uint32(a5) <= uint32(n) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3]))) = n + T
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	a7 = 7
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(n)>>4)))) = uint8(a7)
	o = n
p:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_convert_i32_u(o)
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	p = ba + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(a4)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(a9)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	U = o + 16
	V = 2147483647
	if uint32(U) < uint32(V) {
		goto q
	}
	W = V
r:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = W
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+288))
	e = X + base.I32_trunc_sat_f64_u(bn)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bm
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = w
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(F)
	bo = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bo
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aC)
	bb = 3
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bb)
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[11])))
	if Y != 0 {
		goto s
	}
	bc = Fn2581(m, 91352)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(bc)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	aD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	Fn1456(m, b+240, b+16, 1059920, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
t:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto e
a:
	return
n:
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	Fn222(m, b+288, l1, b+128)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	J = b + 272
	aR = 3
	K = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[2]))))
	u = K * 12
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	if uint32(aS) <= uint32(j) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3]))) = j + L
	aT = *(*int32)(unsafe.Add(a, _consts[5]))
	aU = 7
	*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(j)>>4)))) = uint8(aU)
	k = j
v:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_convert_i32_u(k)
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aX + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(aR)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aW)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	N = k + 16
	O = 2147483647
	if uint32(N) < uint32(O) {
		goto w
	}
	P = O
x:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = P
	bi = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = t + base.I32_trunc_sat_f64_u(bi)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = w
	bj = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bj
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ap)
	bk = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bk
	aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aq)
	aY = 3
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aY)
	Q = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[12])))
	if Q != 0 {
		goto y
	}
	aZ = Fn2581(m, 91312)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(aZ)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn1456(m, b+240, b+112, 1059848, b+96)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
z:
	E = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1792)))
	bl = *(*float64)(unsafe.Add(a, uint32(i)+1784))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	Fn1687(m, b+240, b+80, b+64, b+48)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto e
u:
	aV = Fn2503(m, L, 7)
	a = m.M
	k = aV
	goto v
w:
	P = N
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(Q)
	goto z
o:
	a8 = Fn2503(m, T, 7)
	a = m.M
	o = a8
	goto p
q:
	W = U
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(Y)
	goto t
}
func Fn288(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, n, g, h, i, j, o, p, q, r, d, s, t, c, u int64
	var v, w, x, y, z, A, B int64
	var C, b, D, k, E, F, G, H, I, J, K int32
	var L, l float64
	e = 0
	C = m.G0
	b = C - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	k = D + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(k)+256)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	L = *(*float64)(unsafe.Add(a, uint32(k)+248))
	*(*float64)(unsafe.Add(a, uint32(l0))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	n = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	Fn2612(m, b+224, b+128, 70472, 1319192)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	h = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	Fn1682(m, b+240, b+112, b+96, b+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	Fn2612(m, b+160, b+64, 69792, 1319264)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+160))
	d = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	if d == 0 {
		goto c
	}
	if d != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(l) != 0 {
		goto b
	}
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn1693(m, b+208, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if I == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn1531(m, b+192, b+16, 69792, b, 1319336, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
b:
	m.G0 = b + 256
	return
a:
	return
d:
	Fn2501(m, 42, 67560)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, j, p, q, r, d, s, t, u, v, k, w, l, n, x, y int64
	var z, A, B, C, D, E, e, F, G, H, I, J, K, L, N, O int64
	var P, Q, f, R, S, T, U, V, W, X, o int64
	var Y, a, Z, g, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, h, ak, al, i float64
	c = 0
	Y = m.G0
	a = Y - 480
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	Z = *(*int32)(unsafe.Add(b, _consts[0]))
	g = Z + l1
	j = int64(*(*uint8)(unsafe.Add(b, uint32(g)+288)))
	aj = *(*float64)(unsafe.Add(b, uint32(g)+280))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	p = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = r
	Fn1683(m, a+320, a+272, a+256)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+328))
	if d == 0 {
		goto c
	}
	h = *(*float64)(unsafe.Add(b, uint32(a)+320))
	if d != 7 {
		f = d
		i = h
		goto b
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		f = d
		i = h
		goto b
	}
c:
	s = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = t
	ak = *(*float64)(unsafe.Add(b, uint32(g)+296))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = ak
	u = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = v
	k = int64(*(*uint8)(unsafe.Add(b, uint32(g)+304)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = k
	w = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = w
	Fn2612(m, a+400, a+240, 105616, 1319408)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = l
	n = 4680375258593624064
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	Fn1510(m, a+384, a+224, -1925467671)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = y
	Fn2612(m, a+368, a+208, 106864, 1319480)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = E
	Fn1682(m, a+352, a+192, a+176, a+160)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	F = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = I
	Fn1682(m, a+336, a+144, a+128, a+112)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	N = *(*int64)(unsafe.Add(b, uint32(l2)))
	O = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = L
	Fn1685(m, a+320, a+96, a+80, a+64)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+328))
	al = *(*float64)(unsafe.Add(b, uint32(a)+320))
	f = Q
	i = al
b:
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	R = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = R
	Fn2612(m, a+432, a+48, 69848, 1319552)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = W
	X = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = X
	Fn1682(m, a+320, a+32, a+16, a)
	b = m.M
	ai = m.ExcPending
	if ai == 0 {
		o = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(b, uint32(l0))) = o
		m.G0 = a + 480
		return
	}
a:
	return
}
func Fn302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, f, g, t, u, v, w, h, i, x, y, j, z, A, k, B int64
	var C, l, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int64
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var n int64
	var ai, b, e, aj, ak, al, d, am, o, an, p, q, ao, ap, aq, ar int32
	var as, at, au, av, aw int32
	var ax, ay, az, r, s float64
	c = 0
	ai = m.G0
	b = ai - 416
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if e < 6 {
		goto b
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ax) == 0) != 0 {
		goto b
	}
	if e|128 == 195 {
		goto b
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	g = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	Fn1127(m, b+400, b+288, b+272)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	Fn1168(m, b+336, b+256, b+240)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+336))
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	d = al + l1
	j = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ay
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto c
	}
	am = 0
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	if o == am {
		goto c
	}
	if uint32(l1) < uint32(o) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	p = int32(uint32(l1) >> 5)
	q = an + p&134217472 + p&224
	z = *(*int64)(unsafe.Add(a, uint32(q)))
	A = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if z&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(A^-1) == 0 {
		goto c
	}
h:
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(l1)>>9)))) = uint8(ap)
c:
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	az = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = az
	if k != 6 {
		goto i
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	Fn1507(m, b+304, b+144)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(l+-1) {
		goto j
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+304))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto d
	}
e:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn1682(m, b+336, b+32, b+16, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto k
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
l:
	m.G0 = b + 416
	return
b:
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w
	goto g
a:
	return
i:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	Fn2612(m, b+368, b+224, 67040, 1471760)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	Fn1689(m, b+336, b+208, b+192, b+176, b+160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn2612(m, b+384, b+112, 67040, 1201616)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Fn1689(m, b+336, b+96, b+80, b+64, b+48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto f
j:
	if l == 0 {
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	aq = Fn2487(m, b+128)
	a = m.M
	if aq == 0 {
		goto e
	}
	goto d
k:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto l
}
func Fn318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, G, H, I, J, K, L, N, O, j, k, P, Q, R, S, T int64
	var l, U, V, W, n, o, X, Y, p, Z, aa, ab, ac, ad, q, ae int64
	var af, ag, r int64
	var ah, b, ai, aj, ak, al, am, an, s, t, u, ao, ap, aq, ar, v int32
	var w, x, as, y, z, at, au, av, aw int32
	var c, A, f, B, d, C, g, D, e, E, h, F float64
	i = 0
	ah = m.G0
	b = ah - 384
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	Fn2612(m, b+352, b+208, 87960, 1402352)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if aj == 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	Fn1531(m, b+320, b+192, 87960, b+176, 1402424, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto c
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	k = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	Fn1139(m, b+336, b+160, b+144, -1554927784)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if R == 1 {
		s = b + 336
		goto d
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	Fn1001(m, b+320, b+128)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = b + 320
d:
	c = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(u & -2053)
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	Fn1531(m, b+368, b+112, 32800, b+96, 1402496, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto g
	}
	n = 4680786475942412288
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn1139(m, b+320, b+80, b+64, -1595575382)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	Z = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
	if p == 1 {
		v = b + 336
		goto h
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	Fn1001(m, b+240, b+48)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	v = b + 240
h:
	d = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
j:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	Fn1001(m, b+224, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
l:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(x & (z ^ -1))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn1531(m, b+320, b+16, 88040, b, 1402568, 1)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
		*(*int64)(unsafe.Add(a, uint32(l0))) = r
		m.G0 = b + 384
		return
	}
a:
	return
g:
	Fn2501(m, 42, 67560)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2501(m, 42, 67560)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 67560)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		t = 0
		goto m
	}
	A = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), A)), c)
	if base.F64_lt(f, float64(0)) != 0 {
		goto n
	}
	B = f
o:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
m:
	u = t
	goto f
n:
	B = base.F64_add(f, A)
	goto o
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		w = 0
		goto p
	}
	C = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), C)), d)
	if base.F64_lt(g, float64(0)) != 0 {
		goto q
	}
	D = g
r:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
p:
	x = w
	goto j
q:
	D = base.F64_add(g, C)
	goto r
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		y = 0
		goto s
	}
	E = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), E)), e)
	if base.F64_lt(h, float64(0)) != 0 {
		goto t
	}
	F = h
u:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
s:
	z = y
	goto l
t:
	F = base.F64_add(h, E)
	goto u
}
func Fn331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, H, t, I, J, K, L, N, O, P, Q, R, u, d, v, w int64
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, x, y int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, b, aH, aI, e, aJ, aK, aL, z, f, aM, aN, c, A, k, aO int32
	var aP, aQ, B, aR, aS, aT, l, n, o, aU, aV, aW, C, D, p, i int32
	var aX, aY, aZ, a0, g, E, a1, j, a2, a3, a4, a5, a6, q, r, s int32
	var a7, a8 int32
	var a9, ba, bb, bc, F, G, bd, be, bf float64
	h = 0
	aG = m.G0
	b = aG - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	Fn319(m, b+320, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(l1)
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	e = aI + l1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2848)))
	if aJ != 7 {
		goto g
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(e)+2840))
	if base.I32_trunc_sat_f64_u(a9) == 0 {
		goto h
	}
g:
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+328))
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	if aK == 0 {
		goto i
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	Fn1531(m, b+384, b+256, 88784, b+240, 1278872, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = O
	P = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2848)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	ba = *(*float64)(unsafe.Add(a, uint32(e)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ba
	z = base.I32_wrap_i64(H)
	if z != 33 {
		goto j
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	f = b + 336
	aM = 0
	aN = m.G0
	c = aN - 48
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = *(*float64)(unsafe.Add(a, uint32(b+224)))
	k = A + base.I32_trunc_sat_f64_u(bb)
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if aO == aM {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aP != 0 {
		goto l
	}
k:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
b:
	w = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	S = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	B = base.I32_wrap_i64(w)
	if B == 33 {
		goto m
	}
	if B != 6 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665034322607079424
d:
	m.G0 = c + 48
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	aR = Fn2593(m, b+208, 7560, 8)
	a = m.M
	G = base.F64_convert_i32_s(aR)
o:
	if base.F64_eq(G, float64(0)) != 0 {
		goto p
	}
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Y
q:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	Fn323(m, b+272, l1, b+192, b+176, b+160)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aT == 0 {
		goto r
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	l = b + 144
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n < 6 {
		goto e
	}
	if n&2147483519 == 67 {
		goto e
	}
	be = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(be) != 0) != 0 {
		o = l
		goto s
	}
e:
	o = b + 128
s:
	ak = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
c:
	m.G0 = b + 400
	return
a:
	return
t:
	Fn2501(m, 42, 67560)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2501(m, 42, 67560)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if aU == 0 {
		goto t
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	Fn1531(m, b+304, b+112, 88784, b+96, 1281176, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = 2
	C = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[2]))))
	p = C * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	if uint32(aX) <= uint32(i) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3]))) = i + D
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	aZ = 72
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(i)>>4)))) = uint8(aZ)
	g = i
v:
	E = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	j = a1 + g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	Fn2575(m, g, 0, b+80)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	Fn2612(m, b+384, b+64, 88816, 1281248)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn2612(m, b+288, b+48, 89152, 1281320)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	Fn2578(m, g, 1, b+32)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(g)
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 0 {
		goto w
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	q = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto f
	}
	if r&2147483519 == 67 {
		goto f
	}
	bf = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bf) != 0) != 0 {
		s = q
		goto x
	}
f:
	s = b
x:
	aC = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto c
j:
	if z == 6 {
		goto y
	}
	F = float64(0)
z:
	G = F
	goto o
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = *(*int64)(unsafe.Add(a, uint32(A+aQ)))
	if d == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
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
n:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665051914793123840
	goto d
m:
	T = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = U
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	bc = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bc))
	goto d
y:
	F = float64(1)
	goto z
p:
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3072)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Z
	bd = *(*float64)(unsafe.Add(a, uint32(e)+3064))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bd
	goto q
r:
	am = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto c
u:
	a0 = Fn2503(m, D, 72)
	a = m.M
	g = a0
	goto v
w:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto c
}
func Fn393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, o, Q, R, v, f, w, x, S, T, U, V, W, X, Y, y int64
	var g, z, A, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, p, aj, B int64
	var C, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, D, e, E int64
	var F, aw, ax int64
	var ay, b, j, h, az, aA, c, G, q, aB, aC, aD, H, aE, i, aF int32
	var aG, d, I, r, aH, aI, aJ, J, aK, s, K, k, l, aL, n, t int32
	var aM, L, N, O, aN, P, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ float64
	u = 0
	ay = m.G0
	b = ay - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	j = base.I32_wrap_i64(o)
	if j != 33 {
		goto i
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	h = b + 400
	az = 0
	aA = m.G0
	c = aA - 48
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*float64)(unsafe.Add(a, uint32(b+256)))
	q = G + base.I32_trunc_sat_f64_u(aT)
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if aB == az {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aC != 0 {
		goto k
	}
j:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
a:
	x = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	S = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	H = base.I32_wrap_i64(x)
	if H == 33 {
		goto l
	}
	if H != 6 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665034322607079424
e:
	m.G0 = c + 48
	V = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	aE = Fn2593(m, b+240, 7576, 6)
	a = m.M
	if aE != 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	i = b + 384
	aF = 0
	aG = m.G0
	d = aG - 48
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*float64)(unsafe.Add(a, uint32(b+224)))
	r = I + base.I32_trunc_sat_f64_u(aV)
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if aH == aF {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aI != 0 {
		goto o
	}
n:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = y
c:
	A = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = A
	Z = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Z
	J = base.I32_wrap_i64(A)
	if J == 33 {
		goto p
	}
	if J != 6 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665034322607079424
f:
	m.G0 = d + 48
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	aK = Fn2593(m, b+208, 7560, 8)
	a = m.M
	s = base.B2i32(aK == 0)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(s)
	if o == 0 {
		goto b
	}
	if s == 0 {
		goto b
	}
	if o != 7 {
		goto g
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aX) != 0 {
		goto g
	}
b:
	K = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ae == 7 {
		goto s
	}
	l = K
t:
	if l == 0 {
		n = K
		goto u
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(k+l)+6)))
	n = aL
u:
	if n == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(k+n<<2&28)+uint32(_consts[14])))
	if int32(uint32(t)>>16) != n {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k+l)+12))
	L = k + aM
	N = t & 65535
	O = N << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	p = af
	P = L + O + t&65528 + 8
v:
	aZ = *(*float64)(unsafe.Add(a, uint32(P)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	aj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	Fn2612(m, b+416, b+96, 67472, 1075184)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto d
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	C = 4679386247884439552
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	ak = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn2440(m, b+288, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aQ == 0 {
		goto w
	}
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
x:
	m.G0 = b + 448
	return
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	E = 4679387347396067328
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	Fn984(m, b+368, b+192, b+176, b+160, b+144)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	Fn2499(m, b+128)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if uint32(j&-5) < 3 {
		goto y
	}
	if j&-129 != 67 {
		goto b
	}
y:
	s = base.B2i32(j != 6)
	goto r
k:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = *(*int64)(unsafe.Add(a, uint32(G+aD)))
	if f == 0 {
		w = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
		goto a
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto a
	}
	if f&4398046511104 != 0 {
		Fn2482(m, c+32, f)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665051914793123840
	goto e
l:
	T = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = U
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	aU = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aU))
	goto e
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int64)(unsafe.Add(a, uint32(I+aJ)))
	if g == 0 {
		z = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = z
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = z
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto c
	}
	if g&4398046511104 != 0 {
		Fn2482(m, d+32, g)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
q:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665051914793123840
	goto f
p:
	aa = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	aW = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aW))
	goto f
s:
	l = base.I32_trunc_sat_f64_u(aY)
	goto t
h:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	Fn1525(m, b+288, b+112, 67624, 1075112)
	a = m.M
	aN = m.ExcPending
	if aN == 0 {
		ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
		p = ai
		P = b + 288
		goto v
	}
d:
	return
w:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto x
}
func Fn421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, Y, b, Z, x, y, o, h, aa, ab, ac, ad, d, ae, i, z int32
	var A, af, B, ag, C, D, ah, j, g, ai, E, aj, F, G, ak, al int32
	var f, am, an, c, H, p, ao, ap, aq, I, ar, as, at, au, J, av int32
	var K, L, aw, ax, ay, az, aA, aB, q, r, s, aC, aD, aE, aF, aG int32
	var aH, aI, t, u, v, aJ int32
	var N, O, P, aK, aL, aM, aN, Q, e, R, S, aO, aP, aQ, aR, aS int64
	var k, aT, aU, aV, aW, l, aX, aY, aZ, a0, T, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, U, n, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var w, bt, bu, V, W, bv, bw, bx float64
	X = 0
	N = 0
	Y = m.G0
	b = Y - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[2]))))
	o = x * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	if uint32(aa) <= uint32(h) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3]))) = h + y
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	ac = 37
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(h)>>4)))) = uint8(ac)
	d = h
m:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ae+d))) = X
	i = d + 32
	z = 0
n:
	A = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	B = af + i
	*(*uint8)(unsafe.Add(a, uint32(B+-16))) = uint8(A)
	O = 0
	*(*int64)(unsafe.Add(a, uint32(B+-24))) = O
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	C = ag + i
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(C+-8))) = O
	D = z + 2
	if 2 != D {
		i = i + 32
		z = D
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ah+d)+4)) = 2
	j = Z + d
	w = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = w
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(P)
	g = base.I32_wrap_i64(P)
	if uint32(g) < 3 {
		goto e
	}
	ai = 0
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	if E == ai {
		goto f
	}
	if uint32(d) < uint32(E) {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	F = int32(uint32(d) >> 5)
	G = aj + F&134217472 + F&224
	aK = *(*int64)(unsafe.Add(a, uint32(G)))
	aL = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if aK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(aL^-1) == 0 {
		goto f
	}
o:
	ak = *(*int32)(unsafe.Add(a, _consts[7]))
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(d)>>9)))) = uint8(al)
f:
	if g != 33 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	f = b + 304
	am = 0
	an = m.G0
	c = an - 48
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = *(*float64)(unsafe.Add(a, uint32(b+224)))
	p = H + base.I32_trunc_sat_f64_u(bt)
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if ao == am {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ap != 0 {
		goto q
	}
p:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = Q
c:
	S = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = S
	aO = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aO
	I = base.I32_wrap_i64(S)
	if I == 33 {
		goto r
	}
	if I != 6 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665034322607079424
g:
	m.G0 = c + 48
	aR = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	ar = Fn2593(m, b+208, 7560, 8)
	a = m.M
	W = base.F64_convert_i32_s(ar)
t:
	if base.F64_eq(W, float64(0)) != 0 {
		goto u
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	Fn1693(m, b+288, b+96, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aW
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	Fn1682(m, b+288, b+64, b+48, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+288))
	T = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = bv
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto d
	}
	au = 0
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	if J == au {
		goto d
	}
	if uint32(d) < uint32(J) {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	K = int32(uint32(d) >> 5)
	L = av + K&134217472 + K&224
	a1 = *(*int64)(unsafe.Add(a, uint32(L)))
	a2 = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if a1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(a2^-1) == 0 {
		goto d
	}
v:
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(d)>>9)))) = uint8(ax)
d:
	ay = *(*int32)(unsafe.Add(a, _consts[9]))
	az = Fn2579(m, ay+445, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(az)
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aB == 0 {
		goto w
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	q = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto h
	}
	if r&2147483519 == 67 {
		goto h
	}
	bw = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bw) != 0) != 0 {
		s = q
		goto x
	}
h:
	s = b
x:
	a7 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
b:
	m.G0 = b + 336
	return
l:
	ad = Fn2503(m, y, 37)
	a = m.M
	d = ad
	goto m
e:
	if g == 6 {
		goto y
	}
	V = float64(0)
z:
	W = V
	goto t
q:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = *(*int64)(unsafe.Add(a, uint32(H+aq)))
	if e == 0 {
		R = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = R
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = R
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		Fn2482(m, c+32, e)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
s:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665051914793123840
	goto g
r:
	aP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aQ
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	bu = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bu))
	goto g
y:
	V = float64(1)
	goto z
A:
	Fn2501(m, 42, 67560)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	switch g {
	case 0:
		goto B
	default:
	case 7:
		goto C
	}
i:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	Fn1693(m, b+288, b+192, b+176)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bg
	if g == 0 {
		goto A
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bk
	Fn1531(m, b+288, b+160, 69792, b+144, 1135664, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[9]))
	aG = Fn2579(m, aF+446, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(aG)
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aI == 0 {
		goto D
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	t = b + 128
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u < 6 {
		goto j
	}
	if u&2147483519 == 67 {
		goto j
	}
	bx = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bx) != 0) != 0 {
		v = t
		goto E
	}
j:
	v = b + 112
E:
	bp = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	goto b
a:
	return
w:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	goto b
k:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC == 0 {
		goto F
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
	goto b
C:
	if base.I32_trunc_sat_f64_u(w) != 0 {
		goto i
	}
	goto k
B:
	if base.I32_trunc_sat_f64_u(w) == 0 {
		goto k
	}
	goto i
F:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto b
D:
	br = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto b
}
func Fn442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, ac, b, w, x, y, z, A, ad, ae, k, l, n, h, af, ag int32
	var B, ah, C, D, ai, aj, ak, E, F, al, am, G, p, q, i, H int32
	var an, ao, I, ap, J, aq, K, L, c, d, e, N, ar, as, at, au int32
	var O, av, P, aw, Q, R, ax, ay, az, aA, aB, r, s, t, aC, S int32
	var T, u, U, V, aD, v, aE, aF, aG, aH int32
	var W, f, g, aI, aJ float64
	var X, aK, aL, o, aM, aN, aO, aP, Y, Z, aQ, aR, aS, aT, aa, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, ab, a3, a4 int64
	_, _, _ = am, an, at
	j = 0
	ac = m.G0
	b = ac - 192
	m.G0 = b
	w = -1
	x = j
	y = j
	z = j
	W = float64(0)
	A = j
k:
	if w == 1 {
		c = x
		d = y
		e = z
		g = W
		N = A
		goto d
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ad
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	k = ae + l1
	l = k + 288
	n = k + 280
	f = *(*float64)(unsafe.Add(a, uint32(k)+280))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(k)+288)))
	if h != 1 {
		goto l
	}
	if base.F64_eq(f, float64(3)) != 0 {
		goto e
	}
	if base.F64_eq(f, float64(1)) != 0 {
		goto e
	}
	if base.F64_ne(f, float64(2)) != 0 {
		goto b
	}
e:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(n))) = 4613937818241073152
b:
	ak = 0
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	F = E + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = F
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[16]))
	if E < al {
		J = F
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+183)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = n
	am = 0
	G = *(*int32)(unsafe.Add(a, _consts[15]))
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	if G <= p {
		H = p
		goto m
	}
	q = p
n:
	if q != 0 {
		goto o
	}
	i = 8
p:
	if i < G {
		q = i
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = i
	H = i
m:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[17]))
	I = Fn906(m, ao, H*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[17])) = I
	if I != 0 {
		goto q
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 192
	return
r:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	goto a
s:
	if aa == 0 {
		goto t
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto a
g:
	aC = int32(m.ExcTag)
	a0 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aC == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
d:
	if N != 0 {
		goto w
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+183)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	Fn1693(m, b+128, b+72, b+56)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto g
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 2
	as = *(*int32)(unsafe.Add(a, _consts[15]))
	O = as
x:
	*(*float64)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, _consts[15])) = O + -1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c)
	if uint32(c&255) < 3 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+183)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	av = 0
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	if P == av {
		goto c
	}
	if uint32(l1) < uint32(P) {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = int32(uint32(l1) >> 5)
	R = aw + Q&134217472 + Q&224
	aQ = *(*int64)(unsafe.Add(a, uint32(R)))
	aR = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if aQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aR^-1) == 0 {
		goto c
	}
y:
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(l1)>>9)))) = uint8(ay)
c:
	az = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if az != 1 {
		goto z
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+183)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	aS = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	Fn2499(m, b+8)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if uint32(h) < 3 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+183)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = n
	ag = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	if B == ag {
		goto h
	}
	if uint32(l1) < uint32(B) {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	C = int32(uint32(l1) >> 5)
	D = ah + C&134217472 + C&224
	aK = *(*int64)(unsafe.Add(a, uint32(D)))
	aL = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if aK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aL^-1) == 0 {
		goto h
	}
A:
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(l1)>>9)))) = uint8(aj)
h:
	goto b
f:
	aq = *(*int32)(unsafe.Add(a, _consts[17]))
	K = aq + J*164 + -164
	L = b + 92
	if L == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	c = h
	d = l
	e = n
	g = f
	N = 0
	goto d
q:
	ap = *(*int32)(unsafe.Add(a, _consts[15]))
	J = ap
	goto f
o:
	i = q << 1
	goto p
B:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[15]))
	Y = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	O = au
	goto x
z:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aB != 2 {
		goto s
	}
	if aa == 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+183)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	aU = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	r = b + 40
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto i
	}
	if s&2147483519 == 67 {
		goto i
	}
	aI = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aI) != 0) != 0 {
		t = r
		goto C
	}
i:
	t = b + 24
C:
	aY = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	goto a
u:
	S = int32(a0)
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(S+4)))
	u = *(*int32)(unsafe.Add(a, uint32(S)))
	U = b + 92
	V = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if V == 0 {
		goto j
	}
	if U == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if aD == U {
		goto D
	}
	v = 0
E:
	if v != 0 {
		aE = *(*int32)(unsafe.Add(a, uint32(b)+188))
		aF = *(*int32)(unsafe.Add(a, uint32(b)+184))
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+183)))
		aJ = *(*float64)(unsafe.Add(a, uint32(b)+168))
		w = v
		x = aG
		y = aF
		z = aE
		W = aJ
		A = T
		goto k
	}
	Fn20(m, u, T)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	v = V
	goto E
t:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto a
}
func Fn454(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, z, A, l, B, C, n, o, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R, S, T, p, d, U, i, q, V, W, j int64
	var X, Y, Z, aa, g, ab, ac int64
	var ad, b, ae, r, s, h, t, af, ag, ah, ai, aj, ak, u, e, al int32
	var am, an, v, ao, ap, aq int32
	var w, c, x, ar, y, as, k float64
	f = 0
	ad = m.G0
	b = ad - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	Fn2612(m, b+288, b+192, 94736, 1268072)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+288))
	l = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l1))) = w
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = base.I32_trunc_sat_f64_u(w)
	h = r + s
	t = base.I32_wrap_i64(l)
	c = float64(0)
i:
	if t == 72 {
		goto j
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	Fn1690(m, b+288, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+288))
	n = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = x
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	if n != o {
		goto k
	}
	if base.F64_lt(c, x) != 0 {
		goto d
	}
e:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 304
	return
a:
	return
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn1693(m, b+288, b+16, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto i
l:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto f
	}
	e = base.I32_trunc_sat_f64_u(c)
m:
	if 2147483646 < uint32(e) {
		goto g
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(al) <= uint32(e) {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(am) <= uint32(e) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = *(*int64)(unsafe.Add(a, uint32(r+an+e<<3)))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto n
	}
	j = 1
	k = base.F64_reinterpret_i64(d)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = k
	goto b
j:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(c, base.F64_convert_i32_u(ak)) != 0 {
		goto l
	}
	goto e
d:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = c
	if t&-129 != 67 {
		goto o
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn1086(m, b+288, b+96, b+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	goto b
k:
	D = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	ag = Fn2606(m, b+160, b+144)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != -1 {
		goto e
	}
	goto d
o:
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn1683(m, b+288, b+128, b+112)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = T
	goto b
f:
	if base.F64_gt(c, float64(0)) != 0 {
		goto p
	}
	u = 0
q:
	e = u
	goto m
p:
	u = -1
	goto q
g:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	Fn1683(m, b+240, b+64, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(s)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn1583(m, b+288, b+32, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+296))
	as = *(*float64)(unsafe.Add(a, uint32(b)+288))
	j = W
	k = as
	goto h
n:
	if d&4398046511104 == 0 {
		goto r
	}
	v = b + 288
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+288))
	i = U
	y = ar
s:
	if base.I32_wrap_i64(i) != 0 {
		j = i
		k = y
		goto h
	}
	goto c
r:
	i = int64(uint64(d)>>43) & 255
	y = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto s
}
func Fn457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, t, u, v, w, x, c, g, y, z, A, B, C, D, E, F int64
	var G, H, I, J, K, L, N, O, P, Q, h, i, R, S, T, U int64
	var V, j, W, X, Y, k, l, Z, aa, ab, ac int64
	var ad, b, ae, n, af, ag, ah, ai, aj, ak, al, am, o, p, q, an int32
	var ao, ap, aq, ar int32
	var as, d, r, e, s float64
	f = 0
	ad = m.G0
	b = ad - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	n = ae + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	as = *(*float64)(unsafe.Add(a, uint32(n)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = as
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	Fn2612(m, b+400, b+272, 87840, 1411280)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	y = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	Fn2440(m, b+448, b+256, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	Fn2612(m, b+432, b+160, 87904, 1411352)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	Fn2612(m, b+416, b+144, 69488, 1411424)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn39(m, l2, l1, b+128, b+112)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak == 0 {
		goto b
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	i = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	Fn1139(m, b+384, b+96, b+80, -1554927784)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if T == 1 {
		o = b + 384
		goto c
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn1001(m, b+304, b+64)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = b + 304
c:
	d = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
e:
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_s(q | 2)
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	Fn1531(m, b+448, b+48, 32800, b+32, 1411496, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao == 0 {
		goto f
	}
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn1531(m, b+304, b+16, 87936, b, 1411568, 1)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
		ac = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ac
		m.G0 = b + 464
		return
	}
a:
	return
f:
	Fn2501(m, 42, 67560)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 67560)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		p = 0
		goto g
	}
	r = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), r)), d)
	if base.F64_lt(e, float64(0)) != 0 {
		goto h
	}
	s = e
i:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
g:
	q = p
	goto e
h:
	s = base.F64_add(e, r)
	goto i
}
func Fn514(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, e, A, c, B, C, D, f, E, F, G, H, g, I, J int32
	var K, h, L, N, O, P, i, Q, R int32
	var S, j, d float64
	var k, l, T, U, n, o, V, W, p, q, X, Y, r, s, Z, aa int64
	var t, u, ab, ac, v, w, ad, ae, x, y, af, ag int64
	z = m.G0
	b = z - 336
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e|128 != 195 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = A + base.I32_trunc_sat_f64_u(S)
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	switch B + -3 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
	}
a:
	d = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 336
	return
e:
	if e != 195 {
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = O
h:
	if i != 105 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	w = 4681436287314427904
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	j = float64(1)
	Q = Fn2594(m, b+208, b+192)
	a = m.M
	if Q != 0 {
		d = j
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	y = 4674215244699009024
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	R = Fn2594(m, b+176, b+160)
	a = m.M
	if R != 0 {
		d = j
		goto b
	}
	goto a
d:
	if e != 195 {
		goto i
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = J
j:
	switch h&65535 + -102 {
	case 0:
		goto k
	default:
		goto a
	case 6:
		goto l
	}
f:
	if e != 195 {
		goto m
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	g = G
n:
	if g != 115 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	q = 4679754584279744512
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	I = Fn2594(m, b+80, b+64)
	a = m.M
	if I == 0 {
		goto a
	}
	d = float64(1)
	goto b
c:
	if e != 195 {
		goto o
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	f = C
p:
	switch f&65535 + -99 {
	case 0:
		goto q
	default:
		goto a
	case 6:
		goto r
	}
o:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = D
	goto p
r:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	o = 4681429140488847360
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	F = Fn2594(m, b+48, b+32)
	a = m.M
	if F == 0 {
		goto a
	}
	d = float64(1)
	goto b
q:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	l = 4682113586477137920
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	E = Fn2594(m, b+16, b)
	a = m.M
	if E == 0 {
		goto a
	}
	d = float64(1)
	goto b
m:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	g = H
	goto n
i:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	h = K
	goto j
l:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	u = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	N = Fn2594(m, b+144, b+128)
	a = m.M
	if N == 0 {
		goto a
	}
	d = float64(1)
	goto b
k:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	s = 4679746337942536192
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	L = Fn2594(m, b+112, b+96)
	a = m.M
	if L == 0 {
		goto a
	}
	d = float64(1)
	goto b
g:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = P
	goto h
}
func Fn542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, i, u, j, k, v, w, x, y, z, e, A, B, C, l, n int64
	var o, p, D, E, F, G, q, H, I, J, r, s, t, K, L, N int64
	var O, P, Q, R, S, T, U, V, W, X int64
	var Y, b, Z, d, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, f int32
	var g, h int32
	var al, am, an, ao float64
	c = 0
	Y = m.G0
	b = Y - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Z + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))))
	al = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	u = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	Fn2612(m, b+432, b+288, 103016, 1282832)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	v = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	Fn1682(m, b+416, b+272, b+256, b+240)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if ac != 32 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	A = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn1421(m, b+400, b+160, b+144, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if ag != 32 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(l1)
	q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[22]))))
	am = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	H = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	J = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	Fn1286(m, b+384, b+48, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak == 0 {
		goto g
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	ao = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ao) != 0) != 0 {
		h = f
		goto h
	}
b:
	h = b
h:
	U = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
i:
	m.G0 = b + 464
	return
a:
	return
c:
	l = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	Fn2612(m, b+368, b+224, 31232, 1477016)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	Fn1682(m, b+400, b+208, b+192, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	Fn2612(m, b+352, b+112, 91096, 1477088)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = an
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	K = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	P = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn1682(m, b+384, b+96, b+80, b+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto f
g:
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto i
}
func Fn642(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32) {
	a := m.M
	var c, o, p, Q, R, q, S, T, U, r, V, W, X, Y, Z, aa int64
	var s, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, t int64
	var au, b, av, i, u, aw, ax, v, w, x, y, z, ay, A, B, C int32
	var az, D, E, j, e, aA, aB, aC, aD, f, aE, aF, g, F, G, H int32
	var h, aG, aH, I, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, d, J, k, K, L, l, N, O, n, P, aR, aS float64
	c = 0
	au = m.G0
	b = au - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	Fn631(m, b+352, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	u = i + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(u)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	aQ = *(*float64)(unsafe.Add(a, uint32(u)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aQ
	if o == 0 {
		goto c
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	q = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	Fn1139(m, b+304, b+192, b+176, -1554927784)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if S == 1 {
		v = b + 304
		goto d
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn1001(m, b+224, b+160)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	v = b + 224
d:
	d = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
f:
	if base.F64_lt(base.F64_abs(l2), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l2))
h:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(z | x)
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	X = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Fn1531(m, b+320, b+144, 32800, b+128, 1135016, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(b)+360)))
	if base.F64_lt(base.F64_abs(l3), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l3))
j:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_s(B | 1)
	C = b + 224
	az = 2
	D = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[2]))))
	j = D * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	if uint32(aA) <= uint32(e) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3]))) = e + E
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	aC = 7
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(e)>>4)))) = uint8(aC)
	f = e
l:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(f)
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	g = aF + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(az)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aE)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	F = f + 16
	G = 2147483647
	if uint32(F) < uint32(G) {
		goto m
	}
	H = G
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aa
	aR = *(*float64)(unsafe.Add(a, uint32(b)+320))
	h = i + base.I32_trunc_sat_f64_u(aR)
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 0
	aH = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aH)
	I = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	if I != 0 {
		goto o
	}
	aI = Fn2581(m, 89104)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(aI)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	ab = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	Fn1456(m, b+224, b+112, 1059056, b+96)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
p:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	aL = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aL != 0 {
		goto b
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aS) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 0
q:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	Fn634(m, b+272, l1, b+80, b+64, b+48, b+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if Y == 0 {
		goto r
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn1531(m, b+224, b+16, 87936, b, 1135592, 1)
	a = m.M
	aN = m.ExcPending
	if aN == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
		*(*int64)(unsafe.Add(a, uint32(l0))) = t
		m.G0 = b + 368
		return
	}
a:
	return
r:
	Fn2501(m, 42, 67560)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2501(m, 42, 67560)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		w = 0
		goto s
	}
	J = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), J)), d)
	if base.F64_lt(k, float64(0)) != 0 {
		goto t
	}
	K = k
u:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
s:
	x = w
	goto f
t:
	K = base.F64_add(k, J)
	goto u
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(l2)&9223372036854775807 {
		y = 0
		goto v
	}
	L = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(l2, base.F64_mul(base.F64_trunc(base.F64_mul(l2, float64(2.3283064365386963e-10))), L)), l2)
	if base.F64_lt(l, float64(0)) != 0 {
		goto w
	}
	N = l
x:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
v:
	z = y
	goto h
w:
	N = base.F64_add(l, L)
	goto x
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(l3)&9223372036854775807 {
		A = 0
		goto y
	}
	O = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(l3, base.F64_mul(base.F64_trunc(base.F64_mul(l3, float64(2.3283064365386963e-10))), O)), l3)
	if base.F64_lt(n, float64(0)) != 0 {
		goto z
	}
	P = n
A:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
y:
	B = A
	goto j
z:
	P = base.F64_add(n, O)
	goto A
k:
	aD = Fn2503(m, E, 7)
	a = m.M
	f = aD
	goto l
m:
	H = F
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(I)
	goto p
b:
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	goto q
}
func Fn651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, y, z, A, B, C, D, E, F, o, p, G, H, I, J, K int64
	var L, N, O, q, P, Q, r, s, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au int64
	var av, b, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, f, g, h, aG int32
	var t, u, i, d, aH, aI, aJ, aK, c, v, aL, e, aM, aN, aO, aP int32
	var aQ, j, k, l, aR int32
	var aS, aT, aU, w, x, aV, aW float64
	n = 0
	av = m.G0
	b = av - 384
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	Fn319(m, b+368, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ax != 0 {
		goto d
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aS) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 0
i:
	A = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l5))) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	Fn2612(m, b+352, b+240, 87936, 1272968)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = F
	az = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if az != 7 {
		goto j
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aT) == 0 {
		goto b
	}
j:
	o = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	Fn1683(m, b+320, b+224, b+208)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if aB != 7 {
		goto e
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(aU) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 0
k:
	q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(q+-1) {
		goto l
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+288))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto f
	}
b:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ae
	aG = 2
	t = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[2]))))
	i = t * 12
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	if uint32(aH) <= uint32(d) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3]))) = d + u
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	aJ = 72
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(d)>>4)))) = uint8(aJ)
	c = d
n:
	v = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	e = aL + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn2575(m, c, 0, b+80)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	Fn2575(m, c, 1, b+64)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(c)
	aO = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if aO == 0 {
		goto o
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	Fn1531(m, b+272, b+48, 87936, b+32, 1273040, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 0 {
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	j = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k < 6 {
		goto g
	}
	if k&2147483519 == 67 {
		goto g
	}
	aW = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aW) != 0) != 0 {
		l = j
		goto q
	}
g:
	l = b
q:
	ar = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
c:
	m.G0 = b + 384
	return
a:
	return
d:
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	goto i
o:
	Fn2501(m, 42, 67560)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	Fn630(m, b+288, l1, b+192, b+176)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto k
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	R = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	Fn1683(m, b+272, b+144, b+128)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto r
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	f = b + 112
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto h
	}
	if g&2147483519 == 67 {
		goto h
	}
	aV = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aV) != 0) != 0 {
		h = f
		goto s
	}
h:
	h = b + 96
s:
	Z = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto c
l:
	if q == 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	aD = Fn2487(m, b+160)
	a = m.M
	if aD == 0 {
		goto b
	}
	goto f
r:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto c
m:
	aK = Fn2503(m, u, 72)
	a = m.M
	c = aK
	goto n
p:
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto c
}
func Fn681(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, r, s, J, K, L, N, O, P, t, j, Q, R, k, S, T int64
	var u, U, V, W, X, l, v, w, x, d, y, z, A, Y, c, Z int64
	var aa, ab, ac int64
	var ad, b, B, e, ae, af, ag, ah, ai, aj, ak, al, C, D, E, n int32
	var h, am, an, ao, f, i, F, ap, aq, ar, as int32
	var G, H, o, p, I, at, au, q float64
	g = 0
	ad = m.G0
	b = ad - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	e = B + l1
	G = *(*float64)(unsafe.Add(a, uint32(e)+1720))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1728)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 4632233691727265792
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = G
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	if r != s {
		goto e
	}
	if base.F64_gt(G, float64(50)) == 0 {
		goto b
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	ak = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+1744)) = uint8(ak)
	v = 0
	*(*int64)(unsafe.Add(a, uint32(e)+1736)) = v
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+1728)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(e)+1720)) = v
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	Fn2530(m, l1)
	a = m.M
	C = 72
	D = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[2]))))
	n = D * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	if uint32(am) <= uint32(h) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3]))) = h + E
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(h)>>4)))) = uint8(C)
	f = h
h:
	i = B + f
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f + 16
	F = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	w = 4640713125400674304
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	Fn2574(m, f, F, b+144)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	y = 4640713125400674304
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(f)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn776(m, b+400, b+128, b+112, b+96, b+80)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn984(m, b+304, b+64, b+48, b+32, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn2499(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Fn2612(m, b+432, b+208, 4488, 1137320)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+432))
	t = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if base.I32_wrap_i64(t) != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(H) == 0 {
		goto j
	}
i:
	o = H
	j = t
c:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(l2))) = o
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	Fn2612(m, b+432, b+192, 4488, 1137392)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+432))
	k = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if base.I32_wrap_i64(k) != 7 {
		o = p
		j = k
		goto c
	}
	if base.I32_trunc_sat_f64_u(p) != 0 {
		o = p
		j = k
		goto c
	}
j:
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	Fn2612(m, b+432, b+176, 87784, 1137464)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = 7
	I = float64(0)
	U = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if U != 1 {
		q = I
		l = u
		goto d
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_ne(at, float64(3)) != 0 {
		q = I
		l = u
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	Fn2612(m, b+432, b+160, 87856, 1137536)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+440))
	au = *(*float64)(unsafe.Add(a, uint32(b)+432))
	q = au
	l = X
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 448
	return
e:
	J = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	ae = Fn2606(m, b+240, b+224)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == -1 {
		goto f
	}
	goto b
a:
	return
g:
	ao = Fn2503(m, E, C)
	a = m.M
	f = ao
	goto h
}
func Fn689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var U, b, V, W, X, n, o, p, Y, Z, aa, q, r, s, ab, t int32
	var u, v, w, ac, x, y, z, A, B, ad, ae, af, ag int32
	var ah, ai, C, aj, ak, al, D, E, F, am, an, ao, ap, G, H, aq int64
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, I int64
	var aM, c, J, h, K, d, L, i, N, e, O, j, P, g, f, Q float64
	var k, R, S, l, T float64
	U = m.G0
	b = U - 256
	m.G0 = b
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	Fn2612(m, b+240, b+176, 87960, 1271168)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = C
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aj
	if base.I32_wrap_i64(C) != 7 {
		goto c
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aM) == 0 {
		goto b
	}
c:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	Fn2612(m, b+224, b+160, 91576, 1271240)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l3))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if F == 1 {
		n = l4
		goto d
	}
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	Fn1001(m, b+224, b+144)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = b + 224
d:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	if p&4194048 == 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	Fn2612(m, b+208, b+128, 88040, 1271312)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	Fn2612(m, b+208, b+112, 87720, 1271384)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if au == 1 {
		q = b + 224
		goto g
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	Fn1001(m, b+208, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = b + 208
g:
	d = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
i:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if ax == 1 {
		t = b + 240
		goto j
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	Fn1001(m, b+192, b+80)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	t = b + 192
j:
	e = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
l:
	w = v & s
	if F == 1 {
		x = l4
		goto m
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	Fn1001(m, b+208, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = b + 208
m:
	g = base.F64_convert_i32_s(w)
	f = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
o:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		B = w
		goto p
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		A = 0
		goto q
	}
	S = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), S)), g)
	if base.F64_lt(l, float64(0)) != 0 {
		goto r
	}
	T = l
s:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
q:
	B = A
p:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_s(B | z)
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad == 0 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	Fn1531(m, b+208, b+48, 88040, b+32, 1271456, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn187(m, b+208, l1, b+16, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 256
	return
a:
	return
t:
	Fn2501(m, 42, 67560)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto u
	}
	J = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), J)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto v
	}
	K = h
w:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
u:
	p = o
	goto f
v:
	K = base.F64_add(h, J)
	goto w
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		r = 0
		goto x
	}
	L = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), L)), d)
	if base.F64_lt(i, float64(0)) != 0 {
		goto y
	}
	N = i
z:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
x:
	s = r
	goto i
y:
	N = base.F64_add(i, L)
	goto z
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		u = 0
		goto A
	}
	O = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), O)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto B
	}
	P = j
C:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
A:
	v = u
	goto l
B:
	P = base.F64_add(j, O)
	goto C
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		y = 0
		goto D
	}
	Q = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), Q)), f)
	if base.F64_lt(k, float64(0)) != 0 {
		goto E
	}
	R = k
F:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
D:
	z = y
	goto o
E:
	R = base.F64_add(k, Q)
	goto F
r:
	T = base.F64_add(l, S)
	goto s
}
func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var i, z, A, B, C, d, j, D, E, F, G, k, l, n, H, I int64
	var J, K, L, N, o, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, p int64
	var am, b, an, ao, q, ap, r, s, h, e, aq, ar, as, at, f, au int32
	var av, g, t, u, v, w, c, aw, x, ax, ay, az, aA, aB, y, aC int32
	var aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN float64
	i = 0
	am = m.G0
	b = am - 384
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	Fn2612(m, b+368, b+272, 101656, 1281608)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	B = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l4))) = aJ
	Fn693(m, b+336, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+336))
	C = *(*int64)(unsafe.Add(a, uint32(b)+344))
	q = b + 304
	ap = 5
	r = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[2]))))
	h = r * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	if uint32(aq) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))) = e + s
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	as = 7
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(e)>>4)))) = uint8(as)
	f = e
e:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(f)
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	g = av + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(ap)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(au)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	t = f + 16
	u = 2147483647
	if uint32(t) < uint32(u) {
		goto f
	}
	v = u
g:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+304))
	c = w + base.I32_trunc_sat_f64_u(aL)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = 117901057
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aK
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	aw = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aw)
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[26])))
	if x != 0 {
		goto h
	}
	ax = Fn2581(m, 91408)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ax)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	D = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	Fn1456(m, b+352, b+256, 1059992, b+240)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
i:
	G = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	k = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	if base.I32_wrap_i64(k) == 0 {
		goto j
	}
	l = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	H = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	Fn1531(m, b+368, b+224, 87784, b+208, 1281680, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	Fn1531(m, b+368, b+192, 91392, b+176, 1281752, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l6)))
	y = base.I32_trunc_sat_f64_u(aM)
	o = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if o != 0 {
		goto k
	}
	if y != 0 {
		goto b
	}
c:
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Fn688(m, l5, l1, b+128, b+112, b+96)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aE != 7 {
		goto l
	}
	aN = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aN) == 0 {
		goto m
	}
l:
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	Fn696(m, b+368, l1, b+80, b+64, b+48)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn689(m, b+368, l1, b+32, b+16, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
m:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH == 0 {
		goto n
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
o:
	m.G0 = b + 384
	return
a:
	return
d:
	at = Fn2503(m, s, 7)
	a = m.M
	f = at
	goto e
f:
	v = t
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(x)
	goto i
j:
	Fn2501(m, 42, 67560)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	Fn1531(m, b+368, b+160, 71024, b+144, 1281824, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
k:
	if o != 7 {
		goto b
	}
	if y == 0 {
		goto c
	}
	goto b
n:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto o
}
func Fn706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, v, w, ae, af, x, ag, ah, ai, g, y, aj, ak, al, am, an int64
	var z, A, ao, ap, aq, ar, B, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG int64
	var aH, b, e, C, D, s, h, aI, aJ, aK, aL, c, aM, i, E, F int32
	var aN, G, aO, H, I, aP, j, aQ, J, aR, K, L, aS, aT, aU, N int32
	var aV, O, P, aW, aX, Q, aY, R, S, t, k, aZ, a0, a1, a2, l int32
	var a3, a4, n, T, U, V, d, a5, W, a6, a7, a8, a9, ba, X, bb int32
	var Y, Z, u, o, bc, bd, be, bf, p, bg, bh, q, aa, ab, ac, r int32
	var bi, bj, ad, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB float64
	f = 0
	aH = m.G0
	b = aH - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[2]))))
	s = C * 12
	h = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	if uint32(aI) <= uint32(h) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3]))) = h + D
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	aK = 37
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(h)>>4)))) = uint8(aK)
	c = h
e:
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aM+c))) = l1
	i = c + 32
	E = 0
f:
	F = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aN + i
	*(*uint8)(unsafe.Add(a, uint32(G+-16))) = uint8(F)
	v = 0
	*(*int64)(unsafe.Add(a, uint32(G+-24))) = v
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	H = aO + i
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(H+-8))) = v
	I = E + 2
	if 2 != I {
		i = i + 32
		E = I
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aP+c)+4)) = 2
	j = e + c
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = bx
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto b
	}
	aQ = 0
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	if J == aQ {
		goto b
	}
	if uint32(c) < uint32(J) {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, _consts[8]))
	K = int32(uint32(c) >> 5)
	L = aR + K&134217472 + K&224
	ae = *(*int64)(unsafe.Add(a, uint32(L)))
	af = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if ae&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(af^-1) == 0 {
		goto b
	}
g:
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(aS+int32(uint32(c)>>9)))) = uint8(aT)
b:
	by = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = by
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto c
	}
	aU = 0
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	if N == aU {
		goto c
	}
	if uint32(c) < uint32(N) {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
	O = int32(uint32(c) >> 5)
	P = aV + O&134217472 + O&224
	ag = *(*int64)(unsafe.Add(a, uint32(P)))
	ah = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if ag&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ah^-1) == 0 {
		goto c
	}
h:
	aW = *(*int32)(unsafe.Add(a, _consts[7]))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(c)>>9)))) = uint8(aX)
c:
	bz = *(*float64)(unsafe.Add(a, uint32(l4)))
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Q = b + 192
	aY = 5
	R = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[2]))))
	t = R * 12
	k = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3])))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	if uint32(aZ) <= uint32(k) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[3]))) = k + S
	a0 = *(*int32)(unsafe.Add(a, _consts[5]))
	a1 = 7
	*(*uint8)(unsafe.Add(a, uint32(a0+int32(uint32(k)>>4)))) = uint8(a1)
	l = k
j:
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_convert_i32_u(l)
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	n = a4 + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(aY)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(a3)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	T = l + 16
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto k
	}
	V = U
l:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = V
	bA = *(*float64)(unsafe.Add(a, uint32(b)+192))
	d = e + base.I32_trunc_sat_f64_u(bA)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(d)+17)) = 117901057
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bz
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = g
	a5 = 5
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(a5)
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	if W != 0 {
		goto m
	}
	a6 = Fn2581(m, 91408)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(a6)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	aj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	Fn1456(m, b+240, b+144, 1059992, b+128)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
n:
	am = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l4))) = an
	a9 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if a9 == 0 {
		goto o
	}
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	A = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn1531(m, b+224, b+112, 87784, b+96, 1147976, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	X = b + 208
	bb = 2
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[2]))))
	u = Y * 12
	o = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	if uint32(bc) <= uint32(o) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3]))) = o + Z
	bd = *(*int32)(unsafe.Add(a, _consts[5]))
	be = 7
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(o)>>4)))) = uint8(be)
	p = o
q:
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_convert_i32_u(p)
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	q = bh + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(bb)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bg)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	aa = p + 16
	ab = 2147483647
	if uint32(aa) < uint32(ab) {
		goto r
	}
	ac = ab
s:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ac
	bB = *(*float64)(unsafe.Add(a, uint32(b)+208))
	r = e + base.I32_trunc_sat_f64_u(bB)
	bi = 7
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(bi)
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 0
	bj = 1
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bj)
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	if ad != 0 {
		goto t
	}
	bk = Fn2581(m, 91480)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(bk)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	as = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	Fn1456(m, b+256, b+80, 1060064, b+64)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
u:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bn == 0 {
		goto v
	}
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn1531(m, b+256, b+48, 91392, b+32, 1148048, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	bp = *(*int32)(unsafe.Add(a, _consts[9]))
	bq = Fn2579(m, bp+510, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(bq)
	bs = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bs == 0 {
		goto w
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn1531(m, b+256, b+16, 71024, b, 1148408, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	m.G0 = b + 272
	return
d:
	aL = Fn2503(m, D, 37)
	a = m.M
	c = aL
	goto e
i:
	a2 = Fn2503(m, S, 7)
	a = m.M
	l = a2
	goto j
k:
	V = T
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(W)
	goto n
a:
	return
w:
	Fn2501(m, 42, 67560)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2501(m, 42, 67560)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2501(m, 42, 67560)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bf = Fn2503(m, Z, 7)
	a = m.M
	p = bf
	goto q
r:
	ac = aa
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(ad)
	goto u
}
func Fn715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, F, b, e, g, G, h, n, H, r, s, t, I, J, K, L int32
	var N, u, v, w, o, i, O, P, Q, f, j, x, R, S, T, U int32
	var V, W, X float64
	var Y, Z, aa, ab, p, y, ac, ad, ae, af, k, l, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, z, A, B, d, C, D, E, aq, c, ar int64
	var as, at, au int64
	q = 0
	F = m.G0
	b = F - 528
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(l3)))
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if Y == 7 {
		goto c
	}
	g = q
d:
	if g == 0 {
		h = q
		goto e
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e+g)+6)))
	h = G
e:
	if h == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+h<<2&28)+uint32(_consts[28])))
	if int32(uint32(n)>>16) != h {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e+g)+12))
	r = e + H
	s = n & 65535
	t = s << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Z
	W = *(*float64)(unsafe.Add(a, uint32(r+t+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = W
f:
	p = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	y = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = p
	if base.I32_wrap_i64(p) != 7 {
		goto g
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto h
	}
g:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	Fn2612(m, b+480, b+256, 69792, 1306088)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = af
	Fn693(m, b+480, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	Fn714(m, b+288, l1, b+240, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N == 0 {
		goto i
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
j:
	m.G0 = b + 528
	return
c:
	g = base.I32_trunc_sat_f64_u(V)
	goto d
b:
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ab
	Fn1525(m, b+480, b+272, 105240, 1306016)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto f
	}
a:
	return
h:
	u = 72
	v = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[2]))))
	o = v * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	O = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	if uint32(O) <= uint32(i) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3]))) = i + w
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(i)>>4)))) = uint8(u)
	f = i
l:
	j = e + f
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f + 16
	x = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	A = 4645902820283777024
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = A
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	Fn2574(m, f, x, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	C = 4645902820283777024
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(f)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	Fn776(m, b+496, b+128, b+112, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	ar = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	Fn984(m, b+384, b+64, b+48, b+32, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	Fn2499(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto j
k:
	Q = Fn2503(m, w, u)
	a = m.M
	f = Q
	goto l
}
func Fn741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, e, f, c, y, z, A, g, B, h, C, D, E, F, i int32
	var G, H, I, J, j, K, L, N, O, k, P int32
	var l, n, o, Q, R, S, T, U, V, W, X, Y, Z, p, q, aa int64
	var ab, ac, ad, ae, r, s, af, ag, t, u, ah, ai, v, w, aj, ak int64
	var al, am, an, ao, d float64
	x = m.G0
	b = x - 352
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e|128 != 195 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = f + base.I32_trunc_sat_f64_u(al)
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	switch y + -5 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	}
a:
	d = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 352
	return
g:
	if e != 195 {
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = N
i:
	if k != 109 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	w = 4680918417337745408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	P = Fn2594(m, b+208, b+192)
	a = m.M
	if P == 0 {
		goto a
	}
	d = float64(1)
	goto b
f:
	if e != 195 {
		goto j
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = I
k:
	switch j&65535 + -102 {
	case 0:
		goto l
	default:
		goto a
	case 5:
		goto m
	}
e:
	if e != 195 {
		goto n
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = E
o:
	if i != 107 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	q = 4680563275081973760
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	G = Fn2594(m, b+112, b+96)
	a = m.M
	if G == 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	Fn2612(m, b+336, b+80, 84760, 1173464)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+336))
	d = base.F64_convert_i32_u(base.B2i32(ae != 1) | base.F64_ne(ao, float64(229)))
	goto b
d:
	if e != 195 {
		goto p
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	g = z
q:
	if g != 107 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	o = 4680564374593601536
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	B = Fn2594(m, b+64, b+48)
	a = m.M
	if B == 0 {
		goto a
	}
	h = f + l1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1264)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	am = *(*float64)(unsafe.Add(a, uint32(h)+1256))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = am
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn2612(m, b+320, b+32, 84760, 1173392)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn1696(m, b+224, b+16, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	an = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = base.F64_convert_i32_u(base.B2i32(Z != 1) | base.F64_ne(an, float64(-1)))
	goto b
p:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	g = A
	goto q
c:
	return
n:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = F
	goto o
j:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = J
	goto k
l:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	u = 4680906322709839872
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	L = Fn2594(m, b+176, b+160)
	a = m.M
	if L == 0 {
		goto a
	}
	d = float64(1)
	goto b
m:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	s = 4680559976547090432
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	K = Fn2594(m, b+144, b+128)
	a = m.M
	if K == 0 {
		goto a
	}
	d = float64(1)
	goto b
h:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = O
	goto i
}
func Fn746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, C, D, E, F, j, G, k, H, I, J, K, l, L, N, O int64
	var P, n, o, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var f, p, ad, ae, af, ag, ah, q int64
	var ai, b, aj, ak, r, c, al, am, an, ao, ap, s, t, i, g, aq int32
	var ar, as, at, d, au, u, h, v, av, aw, ax, ay int32
	var az, w, x, y, z, A, B, aA, aB float64
	e = 0
	ai = m.G0
	b = ai - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	Fn2612(m, b+320, b+224, 85464, 1170080)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	ak = Fn2593(m, b+208, 4392, 5)
	a = m.M
	if ak == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	c = r + l1
	az = *(*float64)(unsafe.Add(a, uint32(c)+1416))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = az
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1424)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	G = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	Fn725(m, b+352, b, b+192)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(k+-1) {
		goto f
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+352))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto d
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
g:
	o = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(o+-1) {
		goto h
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+256))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto e
	}
c:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay == 0 {
		goto i
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
j:
	m.G0 = b + 368
	return
a:
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	Fn729(m, b+336, b, b+160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(l+-1) {
		goto k
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+336))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto b
	}
l:
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	goto g
f:
	if k == 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	am = Fn2487(m, b+176)
	a = m.M
	if am == 0 {
		goto b
	}
	goto d
k:
	if l == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	ao = Fn2487(m, b+144)
	a = m.M
	if ao == 0 {
		goto b
	}
	goto l
e:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[2]))))
	i = s * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	if uint32(aq) <= uint32(g) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3]))) = g + t
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	as = 72
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(g)>>4)))) = uint8(as)
	d = g
n:
	au = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	h = u + d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	v = d + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	base.MemoryFill(m, u+v, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(r+d))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(d)
	aA = *(*float64)(unsafe.Add(a, uint32(c)+1416))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aA
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1424)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn736(m, b+272, b+112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn489(m, b+352, l1, b+96, b+80, b+64, b+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(c)+1432))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aB
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1440)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	Fn22(m, b+352, l1, b+32, b+16, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
h:
	if o == 0 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	ap = Fn2487(m, b+128)
	a = m.M
	if ap == 0 {
		goto c
	}
	goto e
m:
	at = Fn2503(m, t, 72)
	a = m.M
	d = at
	goto n
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto j
}
func Fn755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, v, af, w, d, x, y, z, A, ag, ah, ai, aj, ak, al, am int64
	var an, B, C, D, E, ao, o, F, G, H, I, ap, p, J, K, L int64
	var N, aq, q, O, P, Q, R, ar, r, S, T, as, at int64
	var au, b, av, U, e, s, aw, c, V, ax, W, t, ay, az, aA, aB int32
	var aC, aD, aE, X, aF, Y, Z, u, k, aG, aH, aI, aJ, l, aK, aL int32
	var n, aa, ab, ac, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, ad, ae, f, g, h, i float64
	j = 0
	au = m.G0
	b = au - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	U = av + l1
	aU = *(*float64)(unsafe.Add(a, uint32(U)+1752))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aU
	v = int64(*(*uint8)(unsafe.Add(a, uint32(U)+1760)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	e = b + 176
	s = b + 112
	aw = m.G0
	c = aw - 48
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if V == 6 {
		goto n
	}
	if V != 33 {
		goto o
	}
	ax = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*float64)(unsafe.Add(a, uint32(s)))
	t = W + base.I32_trunc_sat_f64_u(aV)
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if ay == ax {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if az != 0 {
		goto q
	}
p:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
b:
	y = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	Fn1221(m, e, c)
	a = m.M
g:
	m.G0 = c + 48
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(A+-1) {
		goto r
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+176))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto h
	}
i:
	Fn2501(m, 42, 68104)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(s)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(aW))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[29]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(aD)>>4) & 1)
	goto g
o:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto g
q:
	aA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = *(*int64)(unsafe.Add(a, uint32(W+aA)))
	if d == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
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
h:
	X = b + 208
	aF = 16
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[2]))))
	u = Y * 12
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	if uint32(aG) <= uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3]))) = k + Z
	aH = *(*int32)(unsafe.Add(a, _consts[5]))
	aI = 7
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(k)>>4)))) = uint8(aI)
	l = k
t:
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_convert_i32_u(l)
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	n = aL + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(aF)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aK)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	aa = l + 16
	ab = 2147483647
	if uint32(aa) < uint32(ab) {
		goto u
	}
	ac = ab
v:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ac
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	Fn2612(m, b+192, b+80, 328, 1114928)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	Fn1148(m, b+160, b+64, b+48)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = B + -1
	if 3 < uint64(C) {
		goto c
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto w
	}
	D = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(D) {
		goto x
	}
	E = D
y:
	o = E
j:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	g = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	G = F + -1
	if 3 < uint64(G) {
		goto d
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto z
	}
	H = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(H) {
		goto A
	}
	I = H
B:
	p = I
k:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	K = J + -1
	if 3 < uint64(K) {
		goto e
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto C
	}
	L = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(L) {
		goto D
	}
	N = L
E:
	q = N
l:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	P = O + -1
	if 3 < uint64(P) {
		goto f
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto F
	}
	Q = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(Q) {
		goto G
	}
	R = Q
H:
	r = R
m:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	as = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn1718(m, l0, b+32, b+16, b, 4, b+128)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.G0 = b + 240
	return
r:
	if A == 0 {
		goto i
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	aE = Fn2487(m, b+96)
	a = m.M
	if aE == 0 {
		goto i
	}
	goto h
s:
	aJ = Fn2503(m, Z, 7)
	a = m.M
	l = aJ
	goto t
u:
	ac = aa
	goto v
a:
	return
c:
	o = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
I:
	ao = Fn2603(m, f)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	o = ao
	goto j
x:
	E = 9221120237041090560
	goto y
d:
	p = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
z:
	if base.F64_ge(g, float64(0)) == 0 {
		goto J
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
J:
	ap = Fn2603(m, g)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	p = ap
	goto k
A:
	I = 9221120237041090560
	goto B
e:
	q = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
C:
	if base.F64_ge(h, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
K:
	aq = Fn2603(m, h)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	q = aq
	goto l
D:
	N = 9221120237041090560
	goto E
f:
	r = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto m
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto f
	}
L:
	ar = Fn2603(m, i)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	r = ar
	goto m
G:
	R = 9221120237041090560
	goto H
}
func Fn758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, H, I, J, K, L, n, N, O, o, p, P, Q, R, S, T int64
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, q, af, ag, r, ah int64
	var s, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, b, as, at, au, av, aw, t, u, k, f, ax, ay, az, aA, e int32
	var aB, v, g, w, aC, aD, aE, aF, aG, aH, x, aI, y, z, l, h int32
	var aJ, aK, aL, aM, i, aN, aO, j, A, B, C, D, c, aP, aQ, E int32
	var aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, F, G, a0, a1 float64
	d = 0
	ar = m.G0
	b = ar - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	Fn2612(m, b+336, b+224, 69488, 1124072)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if at != 7 {
		goto b
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(aY) == 0 {
		goto c
	}
b:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	Fn2612(m, b+320, b+208, 69488, 1124144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+328))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+320))
	n = L
	F = aZ
d:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = F
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	Fn2612(m, b+304, b+192, 68296, 1124216)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	Fn755(m, b+272, l1, b+176, b+160, b+144, b+128)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l3))) = W
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE == 0 {
		goto e
	}
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn1531(m, b+272, b+112, 88040, b+96, 1124288, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn2612(m, b+272, b+80, 72688, 1124360)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	G = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = G
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	Fn2612(m, b+272, b+64, 72712, 1124432)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	ah = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	x = b + 288
	aI = 3
	y = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[2]))))
	l = y * 12
	h = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	if uint32(aJ) <= uint32(h) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3]))) = h + z
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	aL = 7
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(h)>>4)))) = uint8(aL)
	i = h
g:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(i)
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	j = aO + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(aI)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aN)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	A = i + 16
	B = 2147483647
	if uint32(A) < uint32(B) {
		goto h
	}
	C = B
i:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c = D + base.I32_trunc_sat_f64_u(a1)
	aP = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = a0
	aQ = 3
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aQ)
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[31])))
	if E != 0 {
		goto j
	}
	aR = Fn2581(m, 88400)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(aR)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	Fn1456(m, b+272, b+48, 1058408, b+32)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
k:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if aU == 0 {
		goto l
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn1531(m, b+272, b+16, 87856, b, 1124504, 1)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
		aq = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aq
		m.G0 = b + 352
		return
	}
a:
	return
c:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[2]))))
	k = t * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	if uint32(ax) <= uint32(f) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3]))) = f + u
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	az = 72
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(f)>>4)))) = uint8(az)
	e = f
n:
	aB = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	g = v + e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	w = e + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	base.MemoryFill(m, v+w, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(aw+e))) = 0
	n = 72
	F = base.F64_convert_i32_u(e)
	goto d
m:
	aA = Fn2503(m, u, 72)
	a = m.M
	e = aA
	goto n
l:
	Fn2501(m, 42, 67560)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2501(m, 42, 67560)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aM = Fn2503(m, z, 7)
	a = m.M
	i = aM
	goto g
h:
	C = A
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(E)
	goto k
}
func Fn804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, z, A, B, n, o, C, D, E, F, G, H, d, I, p, J int64
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, q, Y, Z int64
	var aa, ab, r, s, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var am, b, an, ao, e, f, g, ap, t, u, aq, ar, as, at, au, av int32
	var aw, h, i, j int32
	var ax, ay, v, w, k, x, y, c, az float64
	l = 0
	am = m.G0
	b = am - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	Fn2612(m, b+320, b+240, 87784, 1290464)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if B != 1 {
		goto f
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_ne(ax, float64(6)) != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto i
	}
	n = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	e = b + 224
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto g
	}
	if f&2147483519 == 67 {
		goto g
	}
	ay = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ay) != 0) != 0 {
		g = e
		goto j
	}
g:
	g = b + 208
j:
	E = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
d:
	m.G0 = b + 336
	return
a:
	return
f:
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	Fn783(m, b+272, b, b+192)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = d
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l4))) = I
	v = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	w = *(*float64)(unsafe.Add(a, uint32(l5)))
	if d != 1 {
		goto k
	}
	if p != 1 {
		goto b
	}
	if base.F64_ne(v, w) != 0 {
		goto b
	}
c:
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	Fn2612(m, b+272, b+64, 89728, 1290608)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	Fn1693(m, b+272, b+48, b+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = float64(1)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = c
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto l
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto h
	}
	if i&2147483519 == 67 {
		goto h
	}
	az = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(az) != 0) != 0 {
		j = h
		goto m
	}
h:
	j = b
m:
	ai = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
b:
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	Fn2612(m, b+304, b+144, 98656, 1290536)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Fn1682(m, b+256, b+128, b+112, b+96)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(q+-1) {
		goto n
	}
	k = float64(0)
	x = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_gt(x, k)|base.F64_lt(x, k) == 1 {
		goto c
	}
	c = k
	goto e
k:
	t = base.I32_wrap_i64(p)
	u = base.I32_wrap_i64(d)
	if u&-129 != 67 {
		goto o
	}
	if t&-129 == 67 {
		goto p
	}
o:
	if u != t {
		goto b
	}
	if base.I32_trunc_sat_f64_u(v) != base.I32_trunc_sat_f64_u(w) {
		goto b
	}
	goto c
p:
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	aq = Fn2594(m, b+176, b+160)
	a = m.M
	if aq != 0 {
		goto c
	}
	goto b
n:
	y = float64(0)
	if q == 0 {
		c = y
		goto e
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	at = Fn2487(m, b+80)
	a = m.M
	if at == 0 {
		c = y
		goto e
	}
	goto c
l:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto d
}
func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, h, i, z, A, B, C, D, E, F, G, H, I, J, j int32
	var k, K, L, l, d, e, c, n, N, O, o, P, p, Q, q, r int32
	var s, R, S, T, U, V, W, X, Y, t, u, f, v, w, Z, g int32
	var aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, x int64
	_, _, _, _, _ = J, L, N, T, V
	y = m.G0
	b = y - 400
	m.G0 = b
	h = -1
	i = 0
f:
	if h == 1 {
		s = i
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	Fn2612(m, b+368, b+232, 68448, 1191248)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn2612(m, b+336, b+216, 87976, 1191320)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	Fn370(m, b+320, l1, b+200, b+184)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if C != 0 {
		goto g
	}
	Fn2501(m, 42, 67560)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 400
	return
c:
	goto i
a:
	Y = int32(m.ExcTag)
	aN = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Y == 0 {
		goto j
	}
	m.ExcPending = 1
k:
	return
b:
	if s != 0 {
		goto l
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	Fn2612(m, b+384, b+40, 97232, 1191608)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	Fn1693(m, b+272, b+24, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = U + -1
	goto c
g:
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	Fn1531(m, b+304, b+168, 67544, b+152, 1191392, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	Fn2612(m, b+288, b+136, 87936, 1191464)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aw
	G = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if G != 0 {
		goto m
	}
	Fn2501(m, 42, 67560)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
m:
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	Fn1531(m, b+352, b+120, 97256, b+104, 1191536, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	j = *(*int32)(unsafe.Add(a, _consts[15]))
	k = j + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = k
	K = *(*int32)(unsafe.Add(a, _consts[16]))
	if j < K {
		p = k
		goto d
	}
	L = 0
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	d = *(*int32)(unsafe.Add(a, _consts[16]))
	if l <= d {
		n = d
		goto n
	}
	e = d
o:
	if e != 0 {
		goto p
	}
	c = 8
q:
	if c < l {
		e = c
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = c
	n = c
n:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[17]))
	o = Fn906(m, O, n*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[17])) = o
	if o != 0 {
		goto r
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = *(*int32)(unsafe.Add(a, _consts[17]))
	q = Q + p*164 + -164
	r = b + 252
	if r == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	s = 0
	goto b
r:
	P = *(*int32)(unsafe.Add(a, _consts[15]))
	p = P
	goto d
p:
	c = e << 1
	goto q
s:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = W + -1
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	aL = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aM = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	Fn711(m, b+256, l1, b+88, b+72, b+56)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
j:
	t = int32(aN)
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	v = b + 252
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w == 0 {
		goto e
	}
	if v == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if Z == v {
		goto t
	}
	g = 0
u:
	if g != 0 {
		goto v
	}
	Fn20(m, f, u)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	h = g
	i = u
	goto f
e:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	g = w
	goto u
}
func Fn838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, i, j, J, K, L, k, N, O, P, Q, l, n, R, S int32
	var o, e, f, d, p, T, U, q, V, r, W, s, t, u, X, Y int32
	var Z, aa, ab, ac, ad, ae, v, w, g, x, y, af, h, ag int32
	var c, ah, ai, aj, ak, z, al, am, an, ao, A, B, ap, aq, ar, as int64
	var C, D, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, E int64
	var aI, aJ, F, aK, G, H float64
	_, _, _, _, _ = Q, S, T, Y, aa
	I = m.G0
	b = I - 304
	m.G0 = b
	i = -1
	j = 0
g:
	if i == 1 {
		u = j
		goto c
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	Fn2612(m, b+224, b+152, 87936, 1239056)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if K != 7 {
		goto b
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	Fn2612(m, b+288, b+136, 87824, 1239128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = z
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l2))) = al
	if base.I32_wrap_i64(z) == 7 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
i:
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	Fn2612(m, b+256, b+120, 87936, 1239200)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ao
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(A) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aK) != 0))
j:
	B = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(B+-1) {
		goto k
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+272))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto d
	}
b:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 304
	return
a:
	ae = int32(m.ExcTag)
	aH = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ae == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
c:
	if u != 0 {
		goto n
	}
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn625(m, b+192, l1, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = Z + -1
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.I32_trunc_sat_f64_u(aJ)
	if k != 0 {
		goto o
	}
	F = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = F
	if k == 0 {
		goto j
	}
	goto i
o:
	F = float64(1)
	goto p
d:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	Fn2612(m, b+208, b+88, 94056, 1239272)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l2))) = D
	Q = 0
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	n = l + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = n
	R = *(*int32)(unsafe.Add(a, _consts[16]))
	if l < R {
		r = n
		goto e
	}
	S = 0
	o = *(*int32)(unsafe.Add(a, _consts[15]))
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	if o <= e {
		p = e
		goto q
	}
	f = e
r:
	if f != 0 {
		goto s
	}
	d = 8
t:
	if d < o {
		f = d
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = d
	p = d
q:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	q = Fn906(m, U, p*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[17])) = q
	if q != 0 {
		goto u
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if B == 0 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	O = Fn2487(m, b+104)
	a = m.M
	if O == 0 {
		goto b
	}
	goto d
e:
	W = *(*int32)(unsafe.Add(a, _consts[17]))
	s = W + r*164 + -164
	t = b + 172
	if t == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = 0
	goto c
u:
	V = *(*int32)(unsafe.Add(a, _consts[15]))
	r = V
	goto e
s:
	d = f << 1
	goto t
v:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = ab + -1
	av = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	Fn2612(m, b+272, b+72, 4488, 1239344)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	Fn711(m, b+176, l1, b+56, b+40, b+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
l:
	v = int32(aH)
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	x = b + 172
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y == 0 {
		goto f
	}
	if x == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if af == x {
		goto w
	}
	h = 0
x:
	if h != 0 {
		goto y
	}
	Fn20(m, g, w)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	i = h
	j = w
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	h = y
	goto x
}
func Fn839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, i, j, J, K, L, k, N, O, P, Q, l, n, R, S int32
	var o, e, f, d, p, T, U, q, V, r, W, s, t, u, X, Y int32
	var Z, aa, ab, ac, ad, ae, v, w, g, x, y, af, h, ag int32
	var c, ah, ai, aj, ak, z, al, am, an, A, ao, ap, aq, ar, B, C int64
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, D int64
	var aJ, aK, E, aL, aM, F, G, H float64
	_, _, _, _, _ = Q, S, T, Y, aa
	I = m.G0
	b = I - 304
	m.G0 = b
	i = -1
	j = 0
h:
	if i == 1 {
		u = j
		goto c
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	Fn2612(m, b+208, b+152, 87936, 1239416)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if K != 7 {
		goto b
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(aJ) != 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	Fn2612(m, b+288, b+136, 87824, 1239488)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = z
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l2))) = al
	if base.I32_wrap_i64(z) == 7 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4607182418800017408
j:
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	Fn2612(m, b+256, b+120, 87936, 1239560)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = A
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ao
	if base.I32_wrap_i64(A) != 7 {
		goto d
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aL) != 0 {
		goto d
	}
	F = float64(0)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = F
l:
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(C+-1) {
		goto m
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+272))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto e
	}
b:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 304
	return
a:
	ae = int32(m.ExcTag)
	aI = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ae == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
c:
	if u != 0 {
		goto p
	}
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn625(m, b+192, l1, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = Z + -1
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.I32_trunc_sat_f64_u(aK)
	if k != 0 {
		goto q
	}
	E = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = E
	if k == 0 {
		goto l
	}
	goto j
q:
	E = float64(1)
	goto r
d:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	Fn2612(m, b+240, b+104, 94056, 1239632)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ar
	B = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = B
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	F = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(B) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aM) != 0))
	goto k
e:
	Q = 0
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	n = l + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = n
	R = *(*int32)(unsafe.Add(a, _consts[16]))
	if l < R {
		r = n
		goto f
	}
	S = 0
	o = *(*int32)(unsafe.Add(a, _consts[15]))
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	if o <= e {
		p = e
		goto s
	}
	f = e
t:
	if f != 0 {
		goto u
	}
	d = 8
v:
	if d < o {
		f = d
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = d
	p = d
s:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	q = Fn906(m, U, p*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[17])) = q
	if q != 0 {
		goto w
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if C == 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	P = Fn2487(m, b+88)
	a = m.M
	if P == 0 {
		goto b
	}
	goto e
f:
	W = *(*int32)(unsafe.Add(a, _consts[17]))
	s = W + r*164 + -164
	t = b + 172
	if t == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = 0
	goto c
w:
	V = *(*int32)(unsafe.Add(a, _consts[15]))
	r = V
	goto f
u:
	d = f << 1
	goto v
x:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = ab + -1
	aw = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	Fn2612(m, b+272, b+72, 4488, 1239704)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	Fn711(m, b+176, l1, b+56, b+40, b+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
n:
	v = int32(aI)
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	x = b + 172
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y == 0 {
		goto g
	}
	if x == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if af == x {
		goto y
	}
	h = 0
z:
	if h != 0 {
		goto A
	}
	Fn20(m, g, w)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	i = h
	j = w
	goto h
g:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	h = y
	goto z
}
func Fn859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, A, B, n, o, f, g, C, D, E, F, G, c, p, H, I int64
	var J, K, L, N, q, O, P, Q, d, R, S, T, U, h, i, V int64
	var W, j, r, X, Y, s int64
	var Z, b, aa, t, ab, ac, ad, ae, af, ag, ah, u, v, w, ai, aj int32
	var ak, al, am int32
	var x, an, e, y, k, z, ao float64
	_, _ = ad, ai
	l = 0
	Z = m.G0
	b = Z - 384
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l
	A = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	Fn2612(m, b+352, b+224, 87840, 1254464)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+352))
	n = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(l5))) = x
	if base.I32_wrap_i64(n) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(x) == 0 {
		goto f
	}
e:
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	o = 0
	f = o
	g = o
b:
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	Fn2612(m, b+320, b+208, 87784, 1254536)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if E != 1 {
		goto c
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_ne(an, float64(30)) != 0 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	Fn2612(m, b+368, b+192, 87840, 1254608)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if f == 6 {
		goto g
	}
	ad = Fn2579(m, t+580, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	p = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	H = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	J = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	Fn851(m, b+320, b+176, l2, b+160, b+144, b+128, b+112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = 6
	i = g
d:
	V = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn2612(m, b+320, b, 87808, 1254752)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	r = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = r
	*(*int64)(unsafe.Add(a, uint32(l5))) = r
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = j
	ao = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_wrap_i64(j) != 7 {
		f = h
		g = i
		goto b
	}
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		f = h
		g = i
		goto b
	}
f:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am == 0 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
i:
	m.G0 = b + 384
	return
a:
	return
c:
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	Fn2612(m, b+320, b+96, 88008, 1254680)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	O = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
	if q == 1 {
		u = b + 368
		goto j
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn1001(m, b+320, b+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	u = b + 320
j:
	e = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
l:
	if w&33554432 == 0 {
		h = f
		i = g
		goto d
	}
	if g == 6 {
		goto m
	}
	ai = Fn2579(m, t+588, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
m:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	R = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn859(m, b+320, b+64, l2, b+48, b+32, b+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = f
	i = 6
	goto d
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		v = 0
		goto n
	}
	y = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), y)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto o
	}
	z = k
p:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
n:
	w = v
	goto l
o:
	z = base.F64_add(k, y)
	goto p
h:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto i
}
func Fn875(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, A, B, f, C, D, g, E, F, G, H, c, I, h, l, J int64
	var K, i, n, L, N, o, p, q, O, P, Q, R, S, T, U, V int64
	var W, X, Y, Z, r int64
	var aa, b, ab, s, t, e, u, ac, ad, ae, af, ag, ah, ai, v, aj int32
	var ak, al, am, an int32
	var w, x, j, y, ao, z, ap, k float64
	d = 0
	aa = m.G0
	b = aa - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	Fn2612(m, b+304, b+192, 97128, 1188800)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	w = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = w
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = base.I32_trunc_sat_f64_u(w)
	e = s + t
	u = base.I32_wrap_i64(f)
g:
	if f&4294967295 != 72 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	j = base.F64_convert_i32_u(ac)
i:
	y = float64(0)
	if base.F64_gt(j, y)|base.F64_lt(j, y) == 1 {
		goto c
	}
d:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn848(m, b+304, l1, b)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
		*(*int64)(unsafe.Add(a, uint32(l0))) = r
		m.G0 = b + 320
		return
	}
a:
	return
c:
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	Fn2612(m, b+272, b+144, 97144, 1188872)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if u != 72 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ah == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(s+ai)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto k
	}
	i = 1
	k = base.F64_reinterpret_i64(c)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = k
f:
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn1682(m, b+304, b+48, b+32, b+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto g
l:
	if g == 0 {
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	ae = Fn2487(m, b+160)
	a = m.M
	if ae == 0 {
		goto d
	}
	goto c
h:
	C = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	Fn1690(m, b+304, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+304))
	g = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = x
	if 1 < uint64(g+-1) {
		goto l
	}
	j = x
	goto i
j:
	if u&-129 != 67 {
		goto m
	}
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	L = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	Fn1086(m, b+256, b+96, b+80)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
b:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(t)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	Fn1583(m, b+304, b+64, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+312))
	ap = *(*float64)(unsafe.Add(a, uint32(b)+304))
	i = K
	k = ap
	goto e
k:
	if c&4398046511104 == 0 {
		goto n
	}
	v = b + 304
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	I = *(*int64)(unsafe.Add(a, uint32(b)+312))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+304))
	h = I
	z = ao
o:
	if base.I32_wrap_i64(h) != 0 {
		i = h
		k = z
		goto e
	}
	goto b
n:
	h = int64(uint64(c)>>43) & 255
	z = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto o
m:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	Fn1683(m, b+304, b+128, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	goto f
}
func Fn878(m *base.Module, l0 float64, l1 float64, l2 float64) float64 {
	var Q, R, S, T, U, V, W, X, Y, A, g, Z, u, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, h, k, ak, al, am, an, ao, b, d int64
	var i, j, ap, B, C, D, aq, E, l, F, G, ar, as, at, au, e int64
	var av, aw, ax, ay, H, az, aA, aB int64
	var aC, aD, aE, aF, I, aG, aH, aI, aJ, J, aK, aL, aM, aN, v, w int32
	var K, aO, aP, aQ, o, c, L, aR, f, aS, x, aT, aU, aV, n, M int32
	var N, a, aW, aX, aY, aZ, p, a0, a1, a2, a3, q int32
	var a4, y, O, a5, z, a6, P, a7, a8, r, s, a9, ba, t float64
	Q = base.I64_reinterpret_f64(l0)
	aC = base.I32_wrap_i64(int64(uint64(Q) >> 52))
	aD = aC & 2047
	if aD != 0 {
		S = Q
		I = aD
		goto f
	}
	R = base.I64_reinterpret_f64(base.F64_mul(l0, float64(9.223372036854776e+18)))
	aE = base.I32_wrap_i64(int64(uint64(R)>>52)) & 2047
	if aE != 0 {
		goto g
	}
	aF = 2048
h:
	S = R
	I = aF
f:
	T = base.I64_reinterpret_f64(l1)
	aG = base.I32_wrap_i64(int64(uint64(T) >> 52))
	aH = aG & 2047
	if aH != 0 {
		V = T
		J = aH
		goto i
	}
	U = base.I64_reinterpret_f64(base.F64_mul(l1, float64(9.223372036854776e+18)))
	aI = base.I32_wrap_i64(int64(uint64(U)>>52)) & 2047
	if aI != 0 {
		goto j
	}
	aJ = 2048
k:
	V = U
	J = aJ
i:
	W = base.I64_reinterpret_f64(l2)
	aK = base.I32_wrap_i64(int64(uint64(W) >> 52))
	aL = aK & 2047
	if aL != 0 {
		v = aL
		Y = W
		goto l
	}
	X = base.I64_reinterpret_f64(base.F64_mul(l2, float64(9.223372036854776e+18)))
	aM = base.I32_wrap_i64(int64(uint64(X)>>52)) & 2047
	if aM != 0 {
		goto m
	}
	aN = 2048
n:
	v = aN
	Y = X
l:
	if 2046 < I {
		goto o
	}
	if J < 2047 {
		goto p
	}
o:
	return base.F64_add(base.F64_mul(l0, l1), l2)
g:
	aF = aE + -63
	goto h
j:
	aJ = aI + -63
	goto k
m:
	aN = aM + -63
	goto n
p:
	w = v + -1076
	if v < 2047 {
		goto q
	}
	if w == 971 {
		goto r
	}
	a4 = base.F64_add(base.F64_mul(l0, l1), l2)
s:
	return a4
q:
	K = 2048
	aO = aC & K
	aP = aG & K
	aQ = aK & K
	A = 1
	g = Y<<(uint(A)%64)&9007199254740990 | 9007199254740992
	Z = V << (uint(A) % 64)
	u = 32
	aa = 2097151
	ab = 2097152
	ac = int64(uint64(Z)>>(uint(u)%64))&aa | ab
	ad = S << (uint(A) % 64)
	ae = 4294967294
	af = ad & ae
	ag = Z & ae
	ah = int64(uint64(ad)>>(uint(u)%64))&aa | ab
	ai = ac*af + ag*ah
	aj = ai << (uint(u) % 64)
	h = aj + ag*af
	k = int64(uint64(ai)>>(uint(u)%64)) + ac*ah + base.I64_extend_i32_u(base.B2i32(uint64(h) < uint64(aj)))
	o = I + J + -2152
	c = w - o
	if c < 1 {
		goto t
	}
	if 63 < uint32(c) {
		goto u
	}
	b = g << (uint(base.I64_extend_i32_u(c)) % 64)
	f = o
	d = h
	i = int64(uint64(g) >> (uint(base.I64_extend_i32_u(64-c)) % 64))
	j = k
a:
	aS = aP ^ aO
	if aS != aQ {
		goto v
	}
	ap = b + d
	F = i + j + base.I64_extend_i32_u(base.B2i32(uint64(ap) < uint64(b)))
	aT = aQ
	G = ap
w:
	ar = base.I64_clz(F)
	aU = base.I32_wrap_i64(ar) + -1
	as = base.I64_extend_i32_u(aU)
	e = F<<(uint(as)%64) | int64(uint64(G)>>(uint(65-ar)%64)) | base.I64_extend_i32_u(base.B2i32(G<<(uint(as)%64) != 0))
	n = aT
	M = f + 64
	N = aU
e:
	if n != 0 {
		goto x
	}
	av = e
y:
	y = base.F64_convert_i64_s(av)
	a = M - N
	if -1085 < a {
		s = y
		goto d
	}
	if a != -1085 {
		goto z
	}
	if n != 0 {
		goto A
	}
	O = float64(9.223372036854776e+18)
B:
	if base.F64_eq(O, y) != 0 {
		goto C
	}
	if e&2047 == 0 {
		s = y
		goto d
	}
	aw = 1
	ax = e&aw | int64(uint64(e)>>(uint(aw)%64)) | 4611686018427387904
	if n != 0 {
		goto D
	}
	ay = ax
E:
	a5 = base.F64_convert_i64_s(ay)
	z = base.F64_sub(base.F64_add(a5, a5), O)
	a6 = base.F64_mul(z, float64(1.8928834978668395e-270))
	P = base.F64_add(base.F64_mul(base.F64_mul(a6, a6), base.F64_sub(z, z)), z)
	if a < 1024 {
		goto F
	}
	a7 = base.F64_mul(P, float64(8.98846567431158e+307))
	if 2047 <= uint32(a) {
		goto G
	}
	r = a7
	p = a + -1023
b:
	return base.F64_mul(r, base.F64_reinterpret_i64(base.I64_extend_i32_u(p+1023)<<52))
r:
	a4 = l2
	goto s
t:
	if w != o {
		goto H
	}
	b = g
	f = w
	d = h
	i = 0
	j = k
	goto a
u:
	L = v + -1140
	aR = c + -64
	if aR == 0 {
		b = 0
		f = L
		d = h
		i = g
		j = k
		goto a
	}
	if !(uint32(c) <= 127) {
		ak = 0
		b = ak
		f = L
		d = 1
		i = g
		j = ak
		goto a
	}
	al = 0
	am = base.I64_extend_i32_u(128 - c)
	an = base.I64_extend_i32_u(aR)
	b = al
	f = L
	d = k<<(uint(am)%64) | int64(uint64(h)>>(uint(an)%64)) | base.I64_extend_i32_u(base.B2i32(h<<(uint(am)%64) != al))
	i = g
	j = int64(uint64(k) >> (uint(an) % 64))
	goto a
H:
	if !(4294967233 <= uint32(c)) {
		b = 1
		f = o
		d = h
		i = 0
		j = k
		goto a
	}
	ao = 0
	b = int64(uint64(g)>>(uint(base.I64_extend_i32_u(0-c))%64)) | base.I64_extend_i32_u(base.B2i32(g<<(uint(base.I64_extend_i32_u(c+64))%64) != ao))
	f = o
	d = h
	i = ao
	j = k
	goto a
I:
	if l == 0 {
		goto J
	}
	at = base.I64_clz(l)
	if at != 0 {
		goto K
	}
	au = 1
	e = int64(uint64(l)>>(uint(au)%64)) | l&au
	n = x
	M = f
	N = -1
	goto e
v:
	B = d - b
	C = j - i - base.I64_extend_i32_u(base.B2i32(uint64(d) < uint64(b)))
	if C <= -1 {
		goto L
	}
	E = C
	x = aS
	l = B
M:
	if E == 0 {
		goto I
	}
	F = E
	aT = x
	G = l
	goto w
L:
	D = 0
	if B != D {
		goto N
	}
	aq = D
O:
	E = aq - C
	x = base.B2i32(aO == aP)
	l = D - B
	goto M
N:
	aq = -1
	goto O
K:
	aV = base.I32_wrap_i64(at) + -1
	e = l << (uint(base.I64_extend_i32_u(aV)) % 64)
	n = x
	M = f
	N = aV
	goto e
J:
	return base.F64_add(base.F64_mul(l0, l1), l2)
x:
	av = 0 - e
	goto y
d:
	if a < 1024 {
		goto P
	}
	a9 = base.F64_mul(s, float64(8.98846567431158e+307))
	if 2047 <= uint32(a) {
		goto Q
	}
	t = a9
	q = a + -1023
c:
	return base.F64_mul(t, base.F64_reinterpret_i64(base.I64_extend_i32_u(q+1023)<<52))
z:
	H = 0
	if e&1023 == H {
		goto R
	}
	az = 1024
S:
	aA = az | e&-1024
	if n != 0 {
		goto T
	}
	aB = aA
U:
	s = base.F64_convert_i64_s(aB)
	goto d
C:
	return base.F64_mul(base.F64_promote_f32(base.F32_demote_f64(base.F64_mul(y, float64(1.2744734909236908e-57)))), float64(1.8928834978668395e-270))
A:
	O = float64(-9.223372036854776e+18)
	goto B
D:
	ay = 0 - ax
	goto E
F:
	if -1023 < a {
		r = P
		p = a
		goto b
	}
	a8 = base.F64_mul(P, float64(2.004168360008973e-292))
	if uint32(a) <= 4294965304 {
		goto V
	}
	r = a8
	p = a + 969
	goto b
G:
	aW = 3069
	if uint32(a) < uint32(aW) {
		goto W
	}
	aX = aW
X:
	r = base.F64_mul(a7, float64(8.98846567431158e+307))
	p = aX + -2046
	goto b
W:
	aX = a
	goto X
V:
	aY = -2960
	if uint32(aY) < uint32(a) {
		goto Y
	}
	aZ = aY
Z:
	r = base.F64_mul(a8, float64(2.004168360008973e-292))
	p = aZ + 1938
	goto b
Y:
	aZ = a
	goto Z
R:
	az = H
	goto S
T:
	aB = H - aA
	goto U
P:
	if -1023 < a {
		t = s
		q = a
		goto c
	}
	ba = base.F64_mul(s, float64(2.004168360008973e-292))
	if uint32(a) <= 4294965304 {
		goto aa
	}
	t = ba
	q = a + 969
	goto c
Q:
	a0 = 3069
	if uint32(a) < uint32(a0) {
		goto ab
	}
	a1 = a0
ac:
	t = base.F64_mul(a9, float64(8.98846567431158e+307))
	q = a1 + -2046
	goto c
ab:
	a1 = a
	goto ac
aa:
	a2 = -2960
	if uint32(a2) < uint32(a) {
		goto ad
	}
	a3 = a2
ae:
	t = base.F64_mul(ba, float64(2.004168360008973e-292))
	q = a3 + 1938
	goto c
ad:
	a3 = a
	goto ae
}
func Fn938(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, L, b, N, q, r, j, h, O, P, Q, R, d, S, s, T int32
	var t, U, u, k, V, v, W, w, x, X, Y, g, Z, aa, c, y int32
	var l, ab, ac, ad, z, ae, af, ag, ah, n, ai, aj, ak, al, am, an int32
	var ao, e, ap int32
	var i, A, aq, ar, as, at, B, f, C, D, au, av, aw, ax, ay, az int64
	var aA, aB, aC, E, aD, aE, aF, aG, aH, aI, F, aJ, aK, aL, aM, aN int64
	var o, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, G, H, p, I, J, a4, a5 float64
	K = 0
	i = 0
	L = m.G0
	b = L - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[2]))))
	j = q * 12
	h = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	if uint32(O) <= uint32(h) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3]))) = h + r
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = 37
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(h)>>4)))) = uint8(Q)
	d = h
j:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(S+d))) = K
	s = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	t = T + d + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(s)
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(U+d)+4)) = 1
	u = N + d
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = a1
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(A)
	k = base.I32_wrap_i64(A)
	if uint32(k) < 3 {
		goto d
	}
	V = 0
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	if v == V {
		goto e
	}
	if uint32(d) < uint32(v) {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	w = int32(uint32(d) >> 5)
	x = W + w&134217472 + w&224
	aq = *(*int64)(unsafe.Add(a, uint32(x)))
	ar = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if aq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ar^-1) == 0 {
		goto e
	}
k:
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(d)>>9)))) = uint8(Y)
e:
	if k != 33 {
		goto d
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	g = b + 272
	Z = 0
	aa = m.G0
	c = aa - 48
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*float64)(unsafe.Add(a, uint32(b+224)))
	l = y + base.I32_trunc_sat_f64_u(a2)
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if ab == Z {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ac != 0 {
		goto m
	}
l:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = B
c:
	D = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D
	au = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = au
	z = base.I32_wrap_i64(D)
	if z == 33 {
		goto n
	}
	if z != 6 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665034322607079424
f:
	m.G0 = c + 48
	ax = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	ae = Fn2593(m, b+208, 64280, 8)
	a = m.M
	if ae != 0 {
		goto p
	}
	G = float64(1)
q:
	p = G
r:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = p
	if base.F64_eq(p, float64(0)) != 0 {
		goto s
	}
	e = l1
b:
	aZ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	m.G0 = b + 336
	return
i:
	R = Fn2503(m, r, 37)
	a = m.M
	d = R
	goto j
d:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	if k != 6 {
		goto t
	}
	H = float64(0)
u:
	p = H
	goto r
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(y+ad)))
	if f == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		Fn2482(m, c+32, f)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665051914793123840
	goto f
n:
	av = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aw
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a3))
	goto f
p:
	G = float64(0)
	goto q
t:
	H = float64(1)
	goto u
g:
	Fn2501(m, 42, 64696)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	az = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	Fn1686(m, b+256, b+192, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(E+-1) {
		goto v
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+256))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto h
	}
	e = l1
	goto b
a:
	return
h:
	aF = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	Fn1680(m, b+304, b+144, b+128)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = b + 304
	ai = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if ai != 0 {
		e = n
		goto b
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(a4) != 0 {
		e = n
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[37]))
	ak = Fn2579(m, aj+39, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(ak)
	aJ = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	Fn1687(m, b+240, b+112, b+96, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	aO = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	if o == 0 {
		goto g
	}
	if o != 7 {
		goto w
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(a5) == 0 {
		goto g
	}
w:
	aP = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	Fn1680(m, b+288, b+64, b+48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	Fn1687(m, b+240, b+32, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = n
	goto b
v:
	if base.B2i32(E == 0) != 0 {
		e = l1
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	ag = Fn2487(m, b+160)
	a = m.M
	if ag != 0 {
		goto h
	}
	e = l1
	goto b
}
func Fn951(m *base.Module, l0 int32) {
	a := m.M
	var q, S, b, r, s, t, T, g, U, V, W, u, v, X, Y, w int32
	var k, l, e, x, Z, aa, y, ab, z, ac, A, B, d, C, ad, ae int32
	var D, E, n, h, af, ag, ah, ai, f, aj, F, i, G, ak, al, am int32
	var an, ao, ap, aq, ar, as, H, I, o, J, K, at, p, au, av int32
	var c, aw, ax, ay, az, aA, aB, L, aC, aD, aE, j, N, aF, aG, aH int64
	var aI, aJ, aK, aL, O, P, aM, aN, aO, aP, aQ, Q int64
	var aR, R float64
	_, _, _ = W, Y, Z
	q = 0
	S = m.G0
	b = S - 432
	m.G0 = b
	r = -1
	s = q
	t = q
e:
	if r == 1 {
		d = s
		C = t
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	aR = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(b)+408)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	T = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = T
	g = b + 400
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = g
	Fn949(m, b+376)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = g
	Fn949(m, b+360)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 0
	u = *(*int32)(unsafe.Add(a, _consts[15]))
	v = u + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = v
	X = *(*int32)(unsafe.Add(a, _consts[16]))
	if u < X {
		z = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = g
	Y = 0
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	if w <= k {
		x = k
		goto f
	}
	l = k
g:
	if l != 0 {
		goto h
	}
	e = 8
i:
	if e < w {
		l = e
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = e
	x = e
f:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[17]))
	y = Fn906(m, aa, x*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[17])) = y
	if y != 0 {
		goto j
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 432
	return
a:
	as = int32(m.ExcTag)
	aQ = int64(m.ExcVals[0])
	m.ExcPending = 0
	if as == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
b:
	if C != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = d
	aw = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	Fn2612(m, b+344, b+160, 65008, 1051488)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = d
	ay = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	Fn1683(m, b+328, b+144, b+128)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = d
	D = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[2]))))
	n = D * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	af = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	if uint32(af) <= uint32(h) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3]))) = h + E
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = 72
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(h)>>4)))) = uint8(ah)
	f = h
p:
	aj = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	i = F + f
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	G = f + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	base.MemoryFill(m, F+G, int32(0), int32(32))
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(al+f))) = ak
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	R = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+280)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	aC = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	Fn1085(m, b+264, b+112, b+96)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+216)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = d
	aF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn2446(m, b+248, b+80, b+64, b+48, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aL
q:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = ap + -1
	*(*int32)(unsafe.Add(a, _consts[41])) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = d
	aM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	Fn948(m, b+200, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = d
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	Fn948(m, b+184, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto k
c:
	ac = *(*int32)(unsafe.Add(a, _consts[17]))
	A = ac + z*164 + -164
	B = b + 180
	if B == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	d = g
	C = 0
	goto b
j:
	ab = *(*int32)(unsafe.Add(a, _consts[15]))
	z = ab
	goto c
h:
	e = l << 1
	goto i
r:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	O = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	P = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = P
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 4607182418800017408
	goto q
o:
	ai = Fn2503(m, E, 72)
	a = m.M
	f = ai
	goto p
l:
	H = int32(aQ)
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	o = *(*int32)(unsafe.Add(a, uint32(H)))
	J = b + 180
	K = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if K == 0 {
		goto d
	}
	if J == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if at == J {
		goto s
	}
	p = 0
t:
	if p != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(b)+428))
		r = p
		s = au
		t = I
		goto e
	}
	Fn20(m, o, I)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	p = K
	goto t
}
func Fn968(m *base.Module, l0 int32) int32 {
	a := m.M
	var a9, D, ba, U, V, W, bb, q, b, E, i, r, k, j, bc, bd int32
	var be, X, l, bf, bg, F, Y, Z, bh, G, aa, ab, ac, s, bi, t int32
	var bj, bk, ad, bl, ae, f, H, bm, af, ag, ah, ai, aj, ak, bn, bo int32
	var al, bp, am, bq, I, g, br, n, J, bs, o, an, ao, K, bt, ap int32
	var aq, ar, L, as, h, bu, u, at, au, bv, av, aw, ax, bw, ay, az int32
	var v, N, aA, aB, aC, bx, aD, O, aE, aF, aG, aH, by, P, bz, aI int32
	var bA, Q, bB, aJ, bC, aK, aL, aM, aN, aO, bD, bE, aP, bF, p, aQ int32
	var aR, bG, aS, bH, aT, bI, bJ, bK, aU, bL, aV, aW, bM, c, aX, bN int32
	var aY, bO, bP, bQ, R, w, x, y, z, S, aZ, a0, a1 int32
	var bR, A, bS, a2, e, T, bT, bU, bV, bW, bX, a3, a4, bY, d, bZ int64
	var b0, b1, a5 int64
	var a6, B, a7, C, a8, b2, b3 float64
	_, _, _, _, _, _ = ba, bc, br, bG, bL, bO
	a9 = m.G0
	D = a9 - 80
	m.G0 = D
	ba = 4
	U = *(*int32)(unsafe.Add(a, _consts[42]))
	V = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1 <= U+V {
		goto m
	}
	a0 = D
	a1 = 0
n:
	m.G0 = a0 + 80
	return a1
m:
	W = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	q = l0
	b = D
	E = U
	i = V
	r = W
	k = bb
	j = W
o:
	bc = base.B2i32(i <= j)
	if i <= j {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, _consts[44]))
	X = bd + j<<2
q:
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	bf = *(*int32)(unsafe.Add(a, _consts[45]))
	if l == bf {
		R = q
		w = b
		x = E
		y = i
		z = r
		S = k
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, _consts[46]))
	if l == bg {
		R = q
		w = b
		x = E
		y = i
		z = r
		S = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	if i <= j {
		ae = l
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(k+l)))
	Y = b + 44
	if F != 0 {
		goto s
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	ad = Z
t:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bl == 0 {
		aY = r
		goto u
	}
	ae = ad
r:
	f = r
	H = 0
v:
	e = *(*int64)(unsafe.Add(a, uint32(k+ae+H<<3)))
	if e == -1 {
		c = f
		goto a
	}
	if uint64(e) < 18444492273895866368 {
		goto w
	}
	if e&4398046511104 != 0 {
		goto x
	}
	T = int64(uint64(e)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	a6 = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = a6
	bT = int64(*(*int32)(unsafe.Add(a, _consts[47])))
	if T != bT {
		c = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = a6
f:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	ah = b + 24
	B = *(*float64)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if ai != 4 {
		a7 = B
		goto y
	}
	if base.F64_lt(B, float64(2.251799813685248e+15)) != 0 {
		goto g
	}
	a7 = base.F64_add(B, float64(-2.251799813685248e+15))
y:
	aj = 1
	ak = base.I32_trunc_sat_f64_s(a7)
	if ak < aj {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(ak) < uint32(bn) {
		al = aj
		goto z
	}
g:
	bo = Fn2540(m, B, ai)
	a = m.M
	al = bo
z:
	if al != 0 {
		c = f
		goto a
	}
	bp = 0
	am = *(*int32)(unsafe.Add(a, _consts[48]))
	if am == bp {
		goto A
	}
	bq = *(*int32)(unsafe.Add(a, _consts[49]))
	v = am
	N = bq
h:
	aA = N + -1
	aB = aA & base.I32_wrap_i64(int64(uint64(e*-7046029254386353131)>>40))
	aC = *(*int32)(unsafe.Add(a, uint32(v+aB<<2)))
	if aC == 0 {
		c = f
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[50]))
	aD = aB
	O = aC
B:
	aE = O << 3
	bY = *(*int64)(unsafe.Add(a, uint32(bx+aE)))
	if bY == e {
		goto C
	}
	aF = (aD + 1) & aA
	aG = *(*int32)(unsafe.Add(a, uint32(v+aF<<2)))
	if aG != 0 {
		aD = aF
		O = aG
		goto B
	}
	c = f
a:
	aX = H + 1
	bN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aX) < uint32(bN) {
		f = c
		H = aX
		goto v
	}
	aY = c
u:
	bO = 4
	bP = *(*int32)(unsafe.Add(a, _consts[42]))
	bQ = *(*int32)(unsafe.Add(a, _consts[43]))
	R = q
	w = b
	x = bP
	y = bQ
	z = aY
	S = k
e:
	aZ = j + 1
	if aZ < x+y {
		q = R
		b = w
		E = x
		i = y
		r = z
		k = S
		j = aZ
		goto o
	}
	a0 = w
	a1 = z
	goto n
p:
	be = *(*int32)(unsafe.Add(a, _consts[51]))
	X = be + (j-i)<<2
	goto q
s:
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	G = bh + F
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(aa) < uint32(ab) {
		goto D
	}
	ac = ab
E:
	s = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if s == F+16 {
		goto b
	}
	if s < 1 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[8]))
	t = bi + int32(uint32(s)>>5)&67108832
	bR = *(*int64)(unsafe.Add(a, uint32(t)))
	A = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(s)>>4))) % 64)
	if bR&A == 0 {
		goto b
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[52]))
	if bk == bj {
		goto F
	}
	bS = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if bS&A == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 1
F:
	a2 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if a2&A != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = a2 | A
b:
	*(*int32)(unsafe.Add(a, uint32(Y))) = ac
	ad = s
	goto t
D:
	ac = aa
	goto E
x:
	af = b + 48
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bV = int64(*(*int32)(unsafe.Add(a, _consts[47])))
	if bU != bV {
		c = f
		goto a
	}
	ag = b + 64
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	goto f
w:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	bm = *(*int32)(unsafe.Add(a, _consts[47]))
	if bm != 1 {
		c = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	goto f
A:
	I = *(*int32)(unsafe.Add(a, _consts[54]))
	g = 64
G:
	if uint32(g) < uint32(I<<1) {
		g = g << 1
		goto G
	}
	br = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = g
	a3 = base.I64_extend_i32_u(g) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(a3)>>32)) != 0 {
		goto H
	}
	n = base.I32_wrap_i64(a3)
	J = Fn904(m, n+16, 4)
	a = m.M
	if J != 0 {
		goto I
	}
H:
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = 48
	h = bs
d:
	*(*int32)(unsafe.Add(a, _consts[48])) = h
	if uint32(I) < 2 {
		v = h
		N = g
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, _consts[50]))
	u = 1
J:
	a4 = *(*int64)(unsafe.Add(a, uint32(bu+u<<3)))
	if a4 == 0 {
		goto K
	}
	at = (g + 16777215) & base.I32_wrap_i64(int64(uint64(a4*-7046029254386353131)>>40))
	au = h + at<<2
	bv = *(*int32)(unsafe.Add(a, uint32(au)))
	if bv == 0 {
		ay = au
		goto L
	}
	av = at
M:
	aw = (av + 1) & (g + -1)
	ax = h + aw<<2
	bw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bw != 0 {
		av = aw
		goto M
	}
	ay = ax
L:
	*(*int32)(unsafe.Add(a, uint32(ay))) = u
K:
	az = u + 1
	if az != I {
		u = az
		goto J
	}
	v = h
	N = g
	goto h
I:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = base.I64_extend_i32_u(n)<<5 | 4
	o = J + 16
	if n == 0 {
		h = o
		goto d
	}
	an = n & 7
	if an == 0 {
		ar = o
		goto N
	}
	ao = an
	K = o
O:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bt)
	ap = K + 1
	aq = ao + -1
	if aq != 0 {
		ao = aq
		K = ap
		goto O
	}
	ar = ap
N:
	if uint32(n) < 8 {
		h = o
		goto d
	}
	L = ar
P:
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
	as = L + 8
	if as != o+n {
		L = as
		goto P
	}
	h = o
	goto d
C:
	aH = q + O
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if by != 0 {
		c = f
		goto a
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(P)
	bz = 0
	aI = *(*int32)(unsafe.Add(a, _consts[56]))
	if aI == bz {
		c = P
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(l) < uint32(bA) {
		c = P
		goto a
	}
	Q = 1
	bB = 0
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI+int32(uint32(l)>>4)<<(uint(Q)%32)))))
	*(*int32)(unsafe.Add(a, _consts[57])) = aJ
	if aJ == bB {
		c = Q
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[50]))
	d = *(*int64)(unsafe.Add(a, uint32(bC+aE)))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
i:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0
	aL = b + 8
	C = *(*float64)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if aM != 4 {
		a8 = C
		goto R
	}
	if base.F64_lt(C, float64(2.251799813685248e+15)) != 0 {
		goto j
	}
	a8 = base.F64_add(C, float64(-2.251799813685248e+15))
R:
	aN = 1
	aO = base.I32_trunc_sat_f64_s(a8)
	if aO < aN {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(aO) < uint32(bD) {
		aP = aN
		goto S
	}
j:
	bE = Fn2540(m, C, aM)
	a = m.M
	aP = bE
S:
	if aP != 0 {
		goto c
	}
	bF = m.G0
	p = bF - 16
	m.G0 = p
	if uint64(d) < 18444492273895866368 {
		goto k
	}
	if d&4398046511104 == 0 {
		goto T
	}
	Fn2482(m, p, d)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	a5 = b1
U:
	aQ = base.I32_wrap_i64(a5)
	if uint32(aQ) < 3 {
		goto k
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(p)))
	Fn2513(m, b2, aQ)
	a = m.M
k:
	m.G0 = p + 16
c:
	aR = *(*int32)(unsafe.Add(a, _consts[58]))
	if aR < 1 {
		goto V
	}
	bG = 0
	aS = aR + -1
	*(*int32)(unsafe.Add(a, _consts[58])) = aS
	bH = *(*int32)(unsafe.Add(a, _consts[59]))
	aT = bH + aS<<3
	bI = *(*int32)(unsafe.Add(a, uint32(aT)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	Fn2515(m, bI, bJ)
	a = m.M
	goto c
Q:
	if d&4398046511104 != 0 {
		aK = b + 64
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto i
T:
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	a5 = int64(uint64(d)>>43) & 255
	goto U
l:
	c = Q
	goto a
V:
	bK = 0
	aU = *(*int32)(unsafe.Add(a, _consts[60]))
	if aU == bK {
		goto l
	}
	bL = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = aU + -1
	aV = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = (aV + 1) & 15
	aW = aV << 4
	b3 = *(*float64)(unsafe.Add(a, uint32(aW)+uint32(_consts[62])))
	bM = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[63])))
	Fn2516(m, b3, bM)
	a = m.M
	goto c
	goto l
}
func Fn999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, h, k, G, d, l, H, I, e, n, J, K, L, N, O int32
	var o, P, p, Q, q, R, S, r, s, t, u, v, T, U, V, w int32
	var c int32
	var W, X, x, y, i, j float64
	var z, A, Y, Z, aa, ab, B, C, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, g, f, aE, aF, aG, D, E int64
	_, _ = R, S
	F = m.G0
	b = F - 256
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h&-129 == 67 {
		goto d
	}
	if h < 6 {
		goto d
	}
	W = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = 0
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(W) != k) == k {
		goto d
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	A = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	Fn1127(m, b+224, b+208, b+192)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		e = d
		goto e
	}
	if d < 6 {
		e = d
		goto e
	}
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = 0
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(X) != l) == l {
		e = d
		goto e
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	C = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	Fn1127(m, b+224, b+176, b+160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l1))) = af
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = I
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n&-129 != 67 {
		goto f
	}
	if e&-129 != 67 {
		goto f
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	J = Fn2605(m, b+16, b)
	a = m.M
	c = J
a:
	m.G0 = b + 256
	return c
c:
	return 0
f:
	if n == 4 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if K != 1 {
		goto k
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
l:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
j:
	if e == 4 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N != 1 {
		goto n
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
o:
	au = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l1))) = av
m:
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	o = -1
	P = Fn2605(m, b+112, b+96)
	a = m.M
	if P == o {
		c = o
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	p = 1
	Q = Fn2605(m, b+80, b+64)
	a = m.M
	if Q == p {
		c = p
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	aE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	q = Fn2607(m, b+48, b+32)
	a = m.M
	if q != 2 {
		w = q
		goto g
	}
	R = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto p
	}
	i = y
q:
	S = base.B2i32(base.I32_wrap_i64(f) == 2)
	if base.I32_wrap_i64(f) == 2 {
		goto r
	}
	j = x
s:
	if base.I32_wrap_i64(g) == 2 {
		goto t
	}
	D = g
u:
	r = base.I32_wrap_i64(D)
	if base.I32_wrap_i64(f) == 2 {
		goto v
	}
	E = f
w:
	s = base.I32_wrap_i64(E)
	if s&-129 != 67 {
		goto h
	}
	if r != 1 {
		goto h
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto b
	}
	t = base.I32_trunc_sat_f64_u(j)
	if t != 0 {
		v = t
		goto i
	}
	c = 0
	goto a
k:
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	Fn989(m, b+240, b+144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	goto l
n:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	Fn989(m, b+240, b+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	goto o
b:
	c = 2
	goto a
g:
	if w == 0 {
		goto b
	}
	c = 0
	goto a
p:
	i = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(y))
	goto q
r:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(x))
	goto s
t:
	D = 1
	goto u
i:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(U+v)))
	w = base.B2i32(V == T)
	goto g
h:
	if s != 1 {
		goto b
	}
	if r&-129 != 67 {
		goto b
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto b
	}
	u = base.I32_trunc_sat_f64_u(i)
	if u != 0 {
		v = u
		goto i
	}
	c = 0
	goto a
v:
	E = 1
	goto w
}
func Fn1006(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, I, J, c, p, K, L, N, q, O, P, r, Q, s, R, S int64
	var T, U, V, W, t, u, X, Y, l, Z, aa, ab, ac, ad int64
	var ae, b, af, v, w, x, y, n, i, ag, ah, ai, aj, e, ak, z int32
	var j, A, al, B, g, am, h, C, f, an, ao, ap, D, aq, ar, as int32
	var at, au, av, aw, E, o, ax int32
	var ay, k, az, F, G, H float64
	d = 0
	ae = m.G0
	b = ae - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn1008(m, b+256, b+144)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 72
	ay = *(*float64)(unsafe.Add(a, uint32(b)+256))
	v = base.I32_trunc_sat_f64_u(ay)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(v)
	w = 0
	x = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[2]))))
	n = x * 12
	i = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	if uint32(ag) <= uint32(i) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3]))) = i + y
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = 72
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(i)>>4)))) = uint8(ai)
	e = i
h:
	ak = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	j = z + e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	A = e + 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	base.MemoryFill(m, z+A, int32(0), int32(32))
	al = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	g = B + v
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == al {
		goto i
	}
	h = w
	k = float64(0)
j:
	if -1 < h {
		f = h
		goto k
	}
	if base.F64_gt(k, float64(0)) != 0 {
		goto l
	}
	C = 0
m:
	f = C
k:
	if 2147483646 < uint32(f) {
		goto e
	}
	if base.F64_ne(k, base.F64_convert_i32_u(f)) != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(an) <= uint32(f) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ao) <= uint32(f) {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int64)(unsafe.Add(a, uint32(B+ap+f<<3)))
	if c == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(c) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
o:
	r = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	s = r & 4294967295
	if l2 != 2 {
		goto p
	}
	if s != 5 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn2586(m, b+256, e, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
a:
	E = h + 1
	if E < h {
		goto q
	}
	o = E
r:
	H = base.F64_convert_i32_s(o)
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(H, base.F64_convert_i32_u(ax)) != 0 {
		h = o
		k = H
		goto j
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	m.G0 = b + 272
	return
b:
	return
g:
	aj = Fn2503(m, y, 72)
	a = m.M
	e = aj
	goto h
l:
	C = -1
	goto m
c:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	goto d
e:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = k
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	Fn1121(m, b+208, b+128, b+112)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto o
n:
	if c&4398046511104 != 0 {
		D = b + 256
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto d
p:
	if s == 5 {
		goto a
	}
	if l2 != 0 {
		goto f
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	Fn1281(m, b+192, b+96, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if at != 0 {
		goto s
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(az) == 0 {
		goto a
	}
s:
	t = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn1139(m, b+256, b+64, b+48, -2091850227)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	if 1 < uint64(l+-1) {
		goto t
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+208))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		goto a
	}
f:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	Fn2586(m, b+256, e, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto a
t:
	if l == 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	av = Fn2487(m, b+32)
	a = m.M
	if av == 0 {
		goto a
	}
	goto f
q:
	o = 2147483647
	goto r
}
func Fn1029(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, ad, b, ae, A, B, af, ag, ah, C, ai, D, E, F, s, j int32
	var aj, ak, al, am, d, an, G, k, H, I, c, h, ao, i, J, e int32
	var ap, aq, ar, K, as, L, at, au, N, t, av, O, l, aw, u, ax int32
	var P, v, n, ay, az, Q, w, R, o, aA, aB, S, x, T, p, aC int32
	var aD, q int32
	var U, V, aE, aF, W, f, X, aG, aH, aI, Y, aJ, aK, aL int64
	var aM, aN, Z, r, aa, y, aO, g, z, ab, aP, aQ, aR float64
	_, _ = ac, ae
	ac = 0
	U = 0
	ad = m.G0
	b = ad - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	aE = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	ae = 8
	aF = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	aM = *(*float64)(unsafe.Add(a, _consts[64]))
	W = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	A = Fn2607(m, b+80, b+64)
	a = m.M
	if A != 2 {
		C = A
		goto e
	}
	if W == 2 {
		goto b
	}
	if W&4294967167 != 67 {
		goto b
	}
	B = base.I32_trunc_sat_f64_u(aM)
	if B != 0 {
		goto h
	}
	q = l0
c:
	m.G0 = b + 176
	return q
b:
	*(*int64)(unsafe.Add(a, _consts[65])) = 1
	ai = 0
	aN = *(*float64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 72
	D = base.I32_trunc_sat_f64_u(aN)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(D)
	E = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[2]))))
	s = E * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	if uint32(aj) <= uint32(j) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3]))) = j + F
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	al = 72
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(j)>>4)))) = uint8(al)
	d = j
j:
	an = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	k = G + d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	H = d + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	base.MemoryFill(m, G+H, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(d)
	I = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + D
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if ao == I {
		O = I
		goto k
	}
	Z = float64(0)
	r = Z
	i = 0
	aa = Z
l:
	if -1 < i {
		e = i
		goto m
	}
	if base.F64_gt(r, float64(0)) != 0 {
		goto n
	}
	J = 0
o:
	e = J
m:
	if 2147483646 < uint32(e) {
		goto f
	}
	if base.F64_ne(r, base.F64_convert_i32_u(e)) != 0 {
		goto f
	}
	y = float64(0)
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ap) <= uint32(e) {
		g = y
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aq) <= uint32(e) {
		g = y
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+ar+e<<3)))
	if f == 0 {
		g = y
		goto a
	}
	if 18444492273895866367 < uint64(f) {
		goto p
	}
	g = base.F64_reinterpret_i64(f)
a:
	L = base.I32_trunc_sat_f64_u(g)
	at = *(*int32)(unsafe.Add(a, uint32(c+L)))
	if at != 0 {
		goto q
	}
	z = float64(1)
r:
	N = i + 1
	if N < i {
		goto s
	}
	t = N
t:
	ab = base.F64_convert_i32_s(t)
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(ab, base.F64_convert_i32_u(av)) != 0 {
		r = ab
		i = t
		aa = z
		goto l
	}
	O = base.F64_ne(z, float64(0))
k:
	l = Fn1018(m, 8, 0)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c+d)))
	if aw != 0 {
		goto u
	}
	aP = *(*float64)(unsafe.Add(a, _consts[66]))
	Q = l * 24
	w = base.I32_trunc_sat_f64_u(aP)
v:
	R = c + Q
	o = R + w
	aA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aA != -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l0
x:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = l0
	if O == 0 {
		q = l
		goto c
	}
	S = 0
	x = Fn1018(m, S, S)
	a = m.M
	aR = *(*float64)(unsafe.Add(a, _consts[66]))
	T = base.I32_trunc_sat_f64_u(aR)
	p = R + T
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aC != -1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
z:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = x
	q = l
	goto c
e:
	if C == 0 {
		goto b
	}
	q = l0
	goto c
h:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+B)))
	C = base.B2i32(ah == af)
	goto e
i:
	am = Fn2503(m, F, 72)
	a = m.M
	d = am
	goto j
n:
	J = -1
	goto o
g:
	aO = *(*float64)(unsafe.Add(a, uint32(b)+160))
	g = aO
	goto a
f:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = r
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	aG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	aI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn1121(m, b+160, b+48, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	goto g
p:
	if f&4398046511104 != 0 {
		K = b + 160
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	g = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto a
d:
	return 0
q:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(L)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	Fn2586(m, b+160, d, b+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	z = aa
	goto r
s:
	t = 2147483647
	goto t
u:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	u = Fn1025(m, b, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
	P = l * 24
	aQ = *(*float64)(unsafe.Add(a, _consts[66]))
	v = base.I32_trunc_sat_f64_u(aQ)
	n = c + P + v
	ay = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ay != -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = u
B:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = u
	Q = P
	w = v
	goto v
A:
	az = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(c+az*24+v)+16)) = u
	goto B
w:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(c+aB*24+w)+16)) = l0
	goto x
y:
	aD = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(c+aD*24+T)+16)) = x
	goto z
}
func Fn1071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bB, b, bC, bD, N, g, ap, bE, bF, aq, ar, c, as, h, at, au int32
	var bG, i, o, bH, bI, bJ, O, bK, av, P, w, bL, bM, aw, bN, bO int32
	var bP, bQ, ax, ay, Q, x, bR, bS, bT, az, bU, j, p, bV, bW, bX int32
	var R, bY, aA, S, y, bZ, b0, aB, b1, b2, b3, b4, q, aC, T, U int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, b5, aL, z, b6, A, B, aM, r int32
	var aN, aO, s, V, b7, W, X, b8, aP, Y, aQ, aR, b9, aS, C, ca int32
	var D, E, aT, t, aU, aV, u, Z, cb, aa, ab, cc, aW, k, aX, aY int32
	var ac, aZ, a0, cd, ad, a1, ae, F, a2, ce, a3, l, af, ag, a4, cf int32
	var cg, a5, a6, a7, a8, a9, v int32
	var ba, ch, ci, cj, ck, cl, cm, bb, cn, co, bc, ah, cp, cq, bd, be int64
	var ai, bf, aj, bg, bh, G, bi, bj, bk, cr, cs, ct, bl, ak, cu, cv int64
	var bm, bn, al, bo, am, bp, bq, H, br, bs, bt, cw, an, bu, cx, cy int64
	var cz, cA, cB, cC int64
	var cD, cE, cF, n, bv, bw, d, bx, ao, by, cG, cH, I, cI, J, e float64
	var K, cJ, L, f, bz, bA float64
	_, _, _, _, _, _ = bI, bN, bQ, bW, b1, b4
	bB = m.G0
	b = bB - 80
	m.G0 = b
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC != 0 {
		goto x
	}
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l3))) = ba
x:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ci
	Fn1418(m, b+64, b+48)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto i
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ck
	N = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	cD = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(cD))))
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE != 1 {
		goto y
	}
	cE = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = cE
z:
	bv = float64(0)
	if base.F64_gt(n, bv)|base.F64_lt(n, bv) != 1 {
		c = N
		goto a
	}
	if base.F64_eq(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		d = n
		goto A
	}
	bw = base.F64_trunc(n)
	if base.F64_eq(bw, float64(0)) != 0 {
		c = N
		goto a
	}
	d = bw
A:
	if base.F64_le(d, float64(0)) != 0 {
		c = N
		goto a
	}
	if base.F64_ge(d, base.F64_convert_i32_s(ap)) != 0 {
		c = ap
		goto a
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto j
	}
	c = base.I32_trunc_sat_f64_s(d)
a:
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if bb == 195 {
		by = bx
		bu = bb
		goto k
	}
	as = g + base.I32_trunc_sat_f64_u(bx)
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = h + 6
	if uint32(at) < 8193 {
		goto B
	}
	au = 195
	bG = m.G0
	i = bG - 32
	m.G0 = i
	o = at
l:
	bH = *(*int32)(unsafe.Add(a, _consts[6]))
	if bH != 0 {
		goto C
	}
	Fn2505(m)
	a = m.M
	goto l
i:
	return
y:
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	Fn989(m, b+64, b+32)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto i
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+64))
	n = cF
	goto z
j:
	if base.F64_lt(d, float64(0)) != 0 {
		goto D
	}
	aq = 2147483647
E:
	if base.F64_ne(d, d) != 0 {
		goto F
	}
	ar = aq
G:
	c = ar
	goto a
D:
	aq = -2147483648
	goto E
F:
	ar = 0
	goto G
k:
	if base.I32_wrap_i64(bu) != 0 {
		goto H
	}
	if base.I32_trunc_sat_f64_u(by) == 0 {
		bA = float64(0)
		goto I
	}
H:
	cG = *(*float64)(unsafe.Add(a, uint32(l2)))
	cH = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = g + base.I32_trunc_sat_f64_u(cH)
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != -1 {
		Y = aJ
		goto J
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cy
	aK = b + 16
	I = float64(0)
	b5 = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = *(*float64)(unsafe.Add(a, uint32(aK)))
	z = aL + base.I32_trunc_sat_f64_u(cI)
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	B = *(*int32)(unsafe.Add(a, uint32(aL+(b6-A)+-4)))
	if B < b5 {
		e = I
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if -1 < aM {
		X = aM
		goto m
	}
	cz = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	r = base.I32_wrap_i64(cz)
	if 83 <= r {
		goto K
	}
	s = 1
e:
	V = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if -1 < V {
		goto L
	}
	if B < A {
		e = I
		goto b
	}
	J = base.F64_floor(base.F64_div(base.F64_convert_i32_s(B-A), base.F64_convert_i32_u(s)))
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto n
	}
	W = base.I32_trunc_sat_f64_s(J)
M:
	if W < 0 {
		e = I
		goto b
	}
	X = W
m:
	e = base.F64_convert_i32_u(X)
b:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aP = base.I32_trunc_sat_f64_s(e)
N:
	Y = aP
J:
	aQ = g + base.I32_trunc_sat_f64_u(cG)
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR != -1 {
		k = aR
		goto O
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cB
	K = float64(0)
	b9 = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = *(*float64)(unsafe.Add(a, uint32(b)))
	C = aS + base.I32_trunc_sat_f64_u(cJ)
	ca = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	E = *(*int32)(unsafe.Add(a, uint32(aS+(ca-D)+-4)))
	if E < b9 {
		f = K
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if -1 < aT {
		ab = aT
		goto p
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	t = base.I32_wrap_i64(cC)
	if 83 <= t {
		goto P
	}
	u = 1
f:
	Z = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if -1 < Z {
		goto Q
	}
	if E < D {
		f = K
		goto c
	}
	L = base.F64_floor(base.F64_div(base.F64_convert_i32_s(E-D), base.F64_convert_i32_u(u)))
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto q
	}
	aa = base.I32_trunc_sat_f64_s(L)
R:
	if aa < 0 {
		f = K
		goto c
	}
	ab = aa
p:
	f = base.F64_convert_i32_u(ab)
c:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto r
	}
	aW = base.I32_trunc_sat_f64_s(f)
S:
	k = aW
O:
	if Y-c < k {
		v = -1
		goto d
	}
	if k != 0 {
		goto T
	}
	v = c
d:
	if v != -1 {
		goto U
	}
	bz = float64(0)
V:
	bA = bz
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = bA
	m.G0 = b + 80
	return
g:
	if h < 1 {
		goto s
	}
	aC = 4
	T = as + aC
	U = q + g + aC
	aD = h
W:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if uint32(aE) <= 255 {
		goto X
	}
	ao = float64(0)
	an = 0
Y:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = an
	*(*float64)(unsafe.Add(a, uint32(l2))) = ao
	by = ao
	bu = an
	goto k
B:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[67]))))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[2]))))
	Q = ax * 12
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	bR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	if uint32(bR) <= uint32(x) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3]))) = x + ay
	bS = *(*int32)(unsafe.Add(a, _consts[5]))
	bT = 195
	*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(x)>>4)))) = uint8(bT)
	q = x
	goto g
aa:
	q = aw
	goto g
ab:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bO
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	cr = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(cr) >> 20)
	bP = *(*int32)(unsafe.Add(a, _consts[70]))
	bQ = Fn2475(m, bP, 16784746, i)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = i + 32
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3]))) = w + av
	bM = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(w)>>4)))) = uint8(au)
	aw = w
	goto t
C:
	bI = 0
	cn = *(*int64)(unsafe.Add(a, _consts[71]))
	co = *(*int64)(unsafe.Add(a, _consts[72]))
	bc = cn + co
	ah = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	cp = *(*int64)(unsafe.Add(a, _consts[74]))
	if cp < 51 {
		aj = ah
		goto ad
	}
	cq = *(*int64)(unsafe.Add(a, _consts[75]))
	bd = cq << 1
	be = 134217728
	if bd < be {
		goto ae
	}
	ai = be
af:
	if ah < ai {
		goto ag
	}
	bf = ah
ah:
	aj = bf
ad:
	bg = 134217728
	bh = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(bh) < uint64(bg) {
		goto ai
	}
	G = 0
aj:
	bi = 1048576
	if uint64(bi) < uint64(G) {
		goto ak
	}
	bj = bi
al:
	if uint64(G) < uint64(aj) {
		goto am
	}
	bk = aj
an:
	if bc < bk {
		goto ao
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2524(m, bc)
	a = m.M
ao:
	if uint32(o) < 8193 {
		goto ap
	}
	bJ = Fn2525(m, o, au)
	a = m.M
	aw = bJ
	goto t
ae:
	ai = bd
	goto af
ag:
	bf = ai
	goto ah
ai:
	G = int64(uint64(bg-bh) >> 2)
	goto aj
ak:
	bj = G
	goto al
am:
	bk = bj
	goto an
ap:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[67]))))
	bK = Fn2523(m, O)
	a = m.M
	if bK == 0 {
		goto ab
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[2]))))
	P = O * 12
	w = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	bL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	if uint32(bL) <= uint32(w) {
		o = av
		goto l
	}
	goto ac
Z:
	az = 195
	bU = m.G0
	j = bU - 32
	m.G0 = j
	p = ay
u:
	bV = *(*int32)(unsafe.Add(a, _consts[6]))
	if bV != 0 {
		goto aq
	}
	Fn2505(m)
	a = m.M
	goto u
ar:
	q = aB
	goto g
as:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = b2
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	cw = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cw) >> 20)
	b3 = *(*int32)(unsafe.Add(a, _consts[70]))
	b4 = Fn2475(m, b3, 16784746, j)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = j + 32
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3]))) = y + aA
	b0 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(y)>>4)))) = uint8(az)
	aB = y
	goto v
aq:
	bW = 0
	cs = *(*int64)(unsafe.Add(a, _consts[71]))
	ct = *(*int64)(unsafe.Add(a, _consts[72]))
	bl = cs + ct
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	cu = *(*int64)(unsafe.Add(a, _consts[74]))
	if cu < 51 {
		am = ak
		goto au
	}
	cv = *(*int64)(unsafe.Add(a, _consts[75]))
	bm = cv << 1
	bn = 134217728
	if bm < bn {
		goto av
	}
	al = bn
aw:
	if ak < al {
		goto ax
	}
	bo = ak
ay:
	am = bo
au:
	bp = 134217728
	bq = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(bq) < uint64(bp) {
		goto az
	}
	H = 0
aA:
	br = 1048576
	if uint64(br) < uint64(H) {
		goto aB
	}
	bs = br
aC:
	if uint64(H) < uint64(am) {
		goto aD
	}
	bt = am
aE:
	if bl < bt {
		goto aF
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2524(m, bl)
	a = m.M
aF:
	if uint32(p) < 8193 {
		goto aG
	}
	bX = Fn2525(m, p, az)
	a = m.M
	aB = bX
	goto v
av:
	al = bm
	goto aw
ax:
	bo = al
	goto ay
az:
	H = int64(uint64(bp-bq) >> 2)
	goto aA
aB:
	bs = H
	goto aC
aD:
	bt = bs
	goto aE
aG:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[67]))))
	bY = Fn2523(m, R)
	a = m.M
	if bY == 0 {
		goto as
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[2]))))
	S = R * 12
	y = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	if uint32(bZ) <= uint32(y) {
		p = aA
		goto u
	}
	goto at
s:
	aG = 0
	if aG < h {
		goto aH
	}
	aH = aG
aI:
	*(*int32)(unsafe.Add(a, uint32(g+q))) = aH
	ao = base.F64_convert_i32_u(q)
	an = 195
	goto Y
X:
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aE)
	aF = aD + -1
	if aF != 0 {
		T = T + 2
		U = U + 1
		aD = aF
		goto W
	}
	goto s
aH:
	aH = h
	goto aI
K:
	if !(85 <= uint32(r)) {
		s = 2
		goto e
	}
	if !(87 <= uint32(r)) {
		s = 4
		goto e
	}
	if r == 90 {
		goto aJ
	}
	aN = 8
aK:
	if r == 89 {
		goto aL
	}
	aO = aN
aM:
	s = aO
	goto e
aJ:
	aN = 4
	goto aK
aL:
	aO = 2
	goto aM
n:
	b7 = Fn2490(m, J)
	a = m.M
	W = b7
	goto M
L:
	if V*s+A <= B {
		X = V
		goto m
	}
	e = I
	goto b
o:
	b8 = Fn2490(m, e)
	a = m.M
	aP = b8
	goto N
P:
	if !(85 <= uint32(t)) {
		u = 2
		goto f
	}
	if !(87 <= uint32(t)) {
		u = 4
		goto f
	}
	if t == 90 {
		goto aN
	}
	aU = 8
aO:
	if t == 89 {
		goto aP
	}
	aV = aU
aQ:
	u = aV
	goto f
aN:
	aU = 4
	goto aO
aP:
	aV = 2
	goto aQ
q:
	cb = Fn2490(m, L)
	a = m.M
	aa = cb
	goto R
Q:
	if Z*u+D <= E {
		ab = Z
		goto p
	}
	f = K
	goto c
r:
	cc = Fn2490(m, f)
	a = m.M
	aW = cc
	goto S
T:
	aX = Y - k
	if aX < c {
		v = -1
		goto d
	}
	aY = 4
	ac = aI + aY
	aZ = ac + aX
	a0 = aQ + aY
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	ad = ac + c
aR:
	a1 = aZ + 1 - ad
	ae = 0
	if a1 == ae {
		l = ae
		goto h
	}
	F = ad
	a2 = a1
aS:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ce == cd&255 {
		goto aT
	}
	a3 = a2 + -1
	if a3 == 0 {
		l = ae
		goto h
	}
	F = F + 1
	a2 = a3
	goto aS
w:
	v = -1
	goto d
aU:
	if l == 0 {
		goto w
	}
	if k == 0 {
		goto aV
	}
	af = l
	ag = a0
	a4 = k
aW:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	a5 = cf - cg
	if a5 != 0 {
		a8 = a5
		goto aX
	}
	a6 = 1
	a7 = a4 + -1
	if a7 != 0 {
		af = af + a6
		ag = ag + a6
		a4 = a7
		goto aW
	}
aV:
	a8 = 0
aX:
	if a8 != 0 {
		goto aY
	}
	v = l - ac
	goto d
h:
	goto aU
aT:
	l = F
	goto h
aY:
	a9 = l + 1
	if uint32(a9) <= uint32(aZ) {
		ad = a9
		goto aR
	}
	goto w
U:
	bz = float64(1)
	goto V
}
func Fn1072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var by, b, bz, bA, g, ap, h, aq, ar, bB, i, p, bC, bD, bE, O int32
	var bF, as, P, w, bG, bH, at, bI, bJ, bK, bL, au, av, Q, x, bM int32
	var bN, bO, aw, bP, j, q, bQ, bR, bS, R, bT, ax, S, y, bU, bV int32
	var ay, bW, bX, bY, bZ, r, az, T, U, aA, aB, aC, aD, aE, aF, b0 int32
	var b1, V, aG, aH, c, aI, aJ, aK, b2, aL, z, b3, A, B, aM, s int32
	var aN, aO, t, W, b4, X, Y, b5, aP, Z, aQ, aR, b6, aS, C, b7 int32
	var D, E, aT, u, aU, aV, v, aa, b8, ab, ac, b9, aW, k, F, aX int32
	var aY, ad, aZ, a0, ca, ae, a1, af, G, a2, cb, a3, l, ag, ah, a4 int32
	var cc, cd, a5, a6, a7, a8, a9, n int32
	var ce, cf, cg, ch, ci, cj, ck, ba, cl, cm, bb, ai, cn, co, bc, bd int64
	var aj, be, ak, bf, bg, H, bh, bi, bj, cp, cq, cr, bk, al, cs, ct int64
	var bl, bm, am, bn, an, bo, bp, I, bq, br, bs, cu, ao, bt, cv, cw int64
	var cx, cy, cz, cA, cB, cC int64
	var cD, bu, cE, cF, cG, o, bv, bw, d, cH, cI, cJ, J, cK, K, e float64
	var L, cL, N, f, bx float64
	_, _, _, _, _, _ = bD, bI, bL, bR, bW, bZ
	by = m.G0
	b = by - 80
	m.G0 = b
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bz != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
x:
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ce&4294967167 != 67 {
		goto y
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
z:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ck
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ba == 195 {
		bt = ba
		goto i
	}
	cD = *(*float64)(unsafe.Add(a, uint32(l2)))
	ap = g + base.I32_trunc_sat_f64_u(cD)
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = h + 6
	if uint32(aq) < 8193 {
		goto A
	}
	ar = 195
	bB = m.G0
	i = bB - 32
	m.G0 = i
	p = aq
j:
	bC = *(*int32)(unsafe.Add(a, _consts[6]))
	if bC != 0 {
		goto B
	}
	Fn2505(m)
	a = m.M
	goto j
y:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	Fn982(m, b+64, b+48)
	a = m.M
	bA = m.ExcPending
	if bA == 0 {
		goto z
	}
C:
	return
i:
	cE = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(cE))))
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 != 1 {
		goto D
	}
	cF = *(*float64)(unsafe.Add(a, uint32(l3)))
	o = cF
E:
	V = 0
	bv = float64(0)
	if base.F64_gt(o, bv)|base.F64_lt(o, bv) != 1 {
		c = V
		goto a
	}
	if base.F64_eq(base.F64_abs(o), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		d = o
		goto F
	}
	bw = base.F64_trunc(o)
	if base.F64_eq(bw, float64(0)) != 0 {
		c = V
		goto a
	}
	d = bw
F:
	if base.F64_le(d, float64(0)) != 0 {
		c = V
		goto a
	}
	if base.F64_ge(d, base.F64_convert_i32_s(aF)) != 0 {
		c = aF
		goto a
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto k
	}
	c = base.I32_trunc_sat_f64_s(d)
a:
	if base.I32_wrap_i64(bt) != 0 {
		goto l
	}
	cH = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(cH) != 0 {
		goto l
	}
	bx = float64(-1)
G:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = bx
	m.G0 = b + 80
	return
e:
	if h < 1 {
		goto m
	}
	az = 4
	T = ap + az
	U = r + g + az
	aA = h
H:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if uint32(aB) <= 255 {
		goto I
	}
	ao = 0
	bu = float64(0)
J:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ao
	*(*float64)(unsafe.Add(a, uint32(l2))) = bu
	bt = ao
	goto i
A:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[67]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[2]))))
	Q = au * 12
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	if uint32(bM) <= uint32(x) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3]))) = x + av
	bN = *(*int32)(unsafe.Add(a, _consts[5]))
	bO = 195
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(x)>>4)))) = uint8(bO)
	r = x
	goto e
L:
	r = at
	goto e
M:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bJ
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	cp = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(cp) >> 20)
	bK = *(*int32)(unsafe.Add(a, _consts[70]))
	bL = Fn2475(m, bK, 16784746, i)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = i + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3]))) = w + as
	bH = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(w)>>4)))) = uint8(ar)
	at = w
	goto n
B:
	bD = 0
	cl = *(*int64)(unsafe.Add(a, _consts[71]))
	cm = *(*int64)(unsafe.Add(a, _consts[72]))
	bb = cl + cm
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	cn = *(*int64)(unsafe.Add(a, _consts[74]))
	if cn < 51 {
		ak = ai
		goto O
	}
	co = *(*int64)(unsafe.Add(a, _consts[75]))
	bc = co << 1
	bd = 134217728
	if bc < bd {
		goto P
	}
	aj = bd
Q:
	if ai < aj {
		goto R
	}
	be = ai
S:
	ak = be
O:
	bf = 134217728
	bg = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(bg) < uint64(bf) {
		goto T
	}
	H = 0
U:
	bh = 1048576
	if uint64(bh) < uint64(H) {
		goto V
	}
	bi = bh
W:
	if uint64(H) < uint64(ak) {
		goto X
	}
	bj = ak
Y:
	if bb < bj {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2524(m, bb)
	a = m.M
Z:
	if uint32(p) < 8193 {
		goto aa
	}
	bE = Fn2525(m, p, ar)
	a = m.M
	at = bE
	goto n
P:
	aj = bc
	goto Q
R:
	be = aj
	goto S
T:
	H = int64(uint64(bf-bg) >> 2)
	goto U
V:
	bi = H
	goto W
X:
	bj = bi
	goto Y
aa:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[67]))))
	bF = Fn2523(m, O)
	a = m.M
	if bF == 0 {
		goto M
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[2]))))
	P = O * 12
	w = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	bG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	if uint32(bG) <= uint32(w) {
		p = as
		goto j
	}
	goto N
K:
	aw = 195
	bP = m.G0
	j = bP - 32
	m.G0 = j
	q = av
o:
	bQ = *(*int32)(unsafe.Add(a, _consts[6]))
	if bQ != 0 {
		goto ab
	}
	Fn2505(m)
	a = m.M
	goto o
ac:
	r = ay
	goto e
ad:
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = bX
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	cu = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cu) >> 20)
	bY = *(*int32)(unsafe.Add(a, _consts[70]))
	bZ = Fn2475(m, bY, 16784746, j)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = j + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3]))) = y + ax
	bV = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bV+int32(uint32(y)>>4)))) = uint8(aw)
	ay = y
	goto p
ab:
	bR = 0
	cq = *(*int64)(unsafe.Add(a, _consts[71]))
	cr = *(*int64)(unsafe.Add(a, _consts[72]))
	bk = cq + cr
	al = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	cs = *(*int64)(unsafe.Add(a, _consts[74]))
	if cs < 51 {
		an = al
		goto af
	}
	ct = *(*int64)(unsafe.Add(a, _consts[75]))
	bl = ct << 1
	bm = 134217728
	if bl < bm {
		goto ag
	}
	am = bm
ah:
	if al < am {
		goto ai
	}
	bn = al
aj:
	an = bn
af:
	bo = 134217728
	bp = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(bp) < uint64(bo) {
		goto ak
	}
	I = 0
al:
	bq = 1048576
	if uint64(bq) < uint64(I) {
		goto am
	}
	br = bq
an:
	if uint64(I) < uint64(an) {
		goto ao
	}
	bs = an
ap:
	if bk < bs {
		goto aq
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2524(m, bk)
	a = m.M
aq:
	if uint32(q) < 8193 {
		goto ar
	}
	bS = Fn2525(m, q, aw)
	a = m.M
	ay = bS
	goto p
ag:
	am = bl
	goto ah
ai:
	bn = am
	goto aj
ak:
	I = int64(uint64(bo-bp) >> 2)
	goto al
am:
	br = I
	goto an
ao:
	bs = br
	goto ap
ar:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[67]))))
	bT = Fn2523(m, R)
	a = m.M
	if bT == 0 {
		goto ad
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[2]))))
	S = R * 12
	y = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	if uint32(bU) <= uint32(y) {
		q = ax
		goto o
	}
	goto ae
m:
	aD = 0
	if aD < h {
		goto as
	}
	aE = aD
at:
	*(*int32)(unsafe.Add(a, uint32(g+r))) = aE
	ao = 195
	bu = base.F64_convert_i32_u(r)
	goto J
I:
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aB)
	aC = aA + -1
	if aC != 0 {
		T = T + 2
		U = U + 1
		aA = aC
		goto H
	}
	goto m
as:
	aE = h
	goto at
D:
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cw
	Fn989(m, b+64, b+32)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto C
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+64))
	o = cG
	goto E
k:
	if base.F64_lt(d, float64(0)) != 0 {
		goto au
	}
	aG = 2147483647
av:
	if base.F64_ne(d, d) != 0 {
		goto aw
	}
	aH = aG
ax:
	c = aH
	goto a
au:
	aG = -2147483648
	goto av
aw:
	aH = 0
	goto ax
l:
	cI = *(*float64)(unsafe.Add(a, uint32(l2)))
	cJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = g + base.I32_trunc_sat_f64_u(cJ)
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != -1 {
		Z = aJ
		goto ay
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cy
	aK = b + 16
	J = float64(0)
	b2 = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = *(*float64)(unsafe.Add(a, uint32(aK)))
	z = aL + base.I32_trunc_sat_f64_u(cK)
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	B = *(*int32)(unsafe.Add(a, uint32(aL+(b3-A)+-4)))
	if B < b2 {
		e = J
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if -1 < aM {
		Y = aM
		goto q
	}
	cz = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	s = base.I32_wrap_i64(cz)
	if 83 <= s {
		goto az
	}
	t = 1
f:
	W = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if -1 < W {
		goto aA
	}
	if B < A {
		e = J
		goto c
	}
	K = base.F64_floor(base.F64_div(base.F64_convert_i32_s(B-A), base.F64_convert_i32_u(t)))
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto r
	}
	X = base.I32_trunc_sat_f64_s(K)
aB:
	if X < 0 {
		e = J
		goto c
	}
	Y = X
q:
	e = base.F64_convert_i32_u(Y)
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aP = base.I32_trunc_sat_f64_s(e)
aC:
	Z = aP
ay:
	aQ = g + base.I32_trunc_sat_f64_u(cI)
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR != -1 {
		k = aR
		goto aD
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cB
	L = float64(0)
	b6 = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	cL = *(*float64)(unsafe.Add(a, uint32(b)))
	C = aS + base.I32_trunc_sat_f64_u(cL)
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	E = *(*int32)(unsafe.Add(a, uint32(aS+(b7-D)+-4)))
	if E < b6 {
		f = L
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if -1 < aT {
		ac = aT
		goto t
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	u = base.I32_wrap_i64(cC)
	if 83 <= u {
		goto aE
	}
	v = 1
g:
	aa = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if -1 < aa {
		goto aF
	}
	if E < D {
		f = L
		goto d
	}
	N = base.F64_floor(base.F64_div(base.F64_convert_i32_s(E-D), base.F64_convert_i32_u(v)))
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto u
	}
	ab = base.I32_trunc_sat_f64_s(N)
aG:
	if ab < 0 {
		f = L
		goto d
	}
	ac = ab
t:
	f = base.F64_convert_i32_u(ac)
d:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto v
	}
	aW = base.I32_trunc_sat_f64_s(f)
aH:
	k = aW
aD:
	F = -1
	if Z-c < k {
		n = F
		goto b
	}
	if k != 0 {
		goto aI
	}
	n = c
b:
	bx = base.F64_convert_i32_s(n)
	goto G
az:
	if !(85 <= uint32(s)) {
		t = 2
		goto f
	}
	if !(87 <= uint32(s)) {
		t = 4
		goto f
	}
	if s == 90 {
		goto aJ
	}
	aN = 8
aK:
	if s == 89 {
		goto aL
	}
	aO = aN
aM:
	t = aO
	goto f
aJ:
	aN = 4
	goto aK
aL:
	aO = 2
	goto aM
r:
	b4 = Fn2490(m, K)
	a = m.M
	X = b4
	goto aB
aA:
	if W*t+A <= B {
		Y = W
		goto q
	}
	e = J
	goto c
s:
	b5 = Fn2490(m, e)
	a = m.M
	aP = b5
	goto aC
aE:
	if !(85 <= uint32(u)) {
		v = 2
		goto g
	}
	if !(87 <= uint32(u)) {
		v = 4
		goto g
	}
	if u == 90 {
		goto aN
	}
	aU = 8
aO:
	if u == 89 {
		goto aP
	}
	aV = aU
aQ:
	v = aV
	goto g
aN:
	aU = 4
	goto aO
aP:
	aV = 2
	goto aQ
u:
	b8 = Fn2490(m, N)
	a = m.M
	ab = b8
	goto aG
aF:
	if aa*v+D <= E {
		ac = aa
		goto t
	}
	f = L
	goto d
v:
	b9 = Fn2490(m, f)
	a = m.M
	aW = b9
	goto aH
aI:
	aX = Z - k
	if aX < c {
		n = F
		goto b
	}
	aY = 4
	ad = aI + aY
	aZ = ad + aX
	a0 = aQ + aY
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	ae = ad + c
aR:
	a1 = aZ + 1 - ae
	af = 0
	if a1 == af {
		l = af
		goto h
	}
	G = ae
	a2 = a1
aS:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cb == ca&255 {
		goto aT
	}
	a3 = a2 + -1
	if a3 == 0 {
		l = af
		goto h
	}
	G = G + 1
	a2 = a3
	goto aS
w:
	n = F
	goto b
aU:
	if l == 0 {
		n = F
		goto b
	}
	if k == 0 {
		goto aV
	}
	ag = l
	ah = a0
	a4 = k
aW:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	a5 = cc - cd
	if a5 != 0 {
		a8 = a5
		goto aX
	}
	a6 = 1
	a7 = a4 + -1
	if a7 != 0 {
		ag = ag + a6
		ah = ah + a6
		a4 = a7
		goto aW
	}
aV:
	a8 = 0
aX:
	if a8 != 0 {
		goto aY
	}
	n = l - ad
	goto b
h:
	goto aU
aT:
	l = G
	goto h
aY:
	a9 = l + 1
	if uint32(a9) <= uint32(aZ) {
		ae = a9
		goto aR
	}
	goto w
	goto w
}
func Fn1123(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, d, v, w, x, i, y, p, R, S, T, z, j, A, U int32
	var k, l, B, C, g, q, D, E, r, F, G, H, s, V, I, W int32
	var X int32
	var Y, e, Z, aa, ab, n, f, c, J, t, ac, o float64
	var ad, K, ae, af, ag, u, L, N, ah, ai, aj, h, ak, al, am, an int64
	var O, P, ao, ap int64
	Q = m.G0
	b = Q - 144
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 72 {
		goto m
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = base.I32_trunc_sat_f64_u(Y)
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto g
	}
	i = base.I32_trunc_sat_f64_s(e)
n:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	p = y + v
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(R) <= uint32(i) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(S) <= uint32(i) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ad = *(*int64)(unsafe.Add(a, uint32(y+T+i<<3)))
	if ad == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
c:
	m.G0 = b + 144
	return
h:
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(u) != 7 {
		o = t
		h = u
		goto i
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		o = t
		h = u
		goto i
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn1127(m, b+112, b+64, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+112))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	o = ac
	h = aj
i:
	I = base.I32_wrap_i64(h)
	if I != 5 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = o
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn1090(m, l0, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	goto c
m:
	if 11 < uint32(d+-80) {
		goto h
	}
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	aa = *(*float64)(unsafe.Add(a, uint32(b)+96))
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = z + base.I32_trunc_sat_f64_u(ab)
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if A != -1 {
		s = A
		goto j
	}
	n = float64(0)
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = *(*int32)(unsafe.Add(a, uint32(z+(U-k)+-4)))
	if l < 0 {
		c = n
		goto a
	}
	if 83 <= uint32(d) {
		goto p
	}
	g = 1
f:
	q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if -1 < q {
		goto q
	}
	if l < k {
		c = n
		goto a
	}
	f = base.F64_floor(base.F64_div(base.F64_convert_i32_s(l-k), base.F64_convert_i32_u(g)))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto k
	}
	r = base.I32_trunc_sat_f64_s(f)
r:
	if r < 0 {
		c = n
		goto a
	}
	F = r
s:
	c = base.F64_convert_i32_u(F)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto l
	}
	s = base.I32_trunc_sat_f64_s(c)
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if base.F64_lt(aa, base.F64_convert_i32_s(s)) != 0 {
		goto t
	}
	J = float64(0)
u:
	*(*float64)(unsafe.Add(a, uint32(l0))) = J
	goto c
g:
	if base.F64_lt(e, float64(0)) != 0 {
		goto v
	}
	w = 2147483647
w:
	if base.F64_ne(e, e) != 0 {
		goto x
	}
	x = w
y:
	i = x
	goto n
v:
	w = -2147483648
	goto w
x:
	x = 0
	goto y
b:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(v)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	ae = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	Fn1134(m, b+128, b+80)
	a = m.M
	Z = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_eq(Z, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
p:
	if !(85 <= uint32(d)) {
		g = 2
		goto f
	}
	if !(87 <= uint32(d)) {
		g = 4
		goto f
	}
	if d == 90 {
		goto z
	}
	B = 8
A:
	if d == 89 {
		goto B
	}
	C = B
C:
	g = C
	goto f
z:
	B = 4
	goto A
B:
	C = 2
	goto C
k:
	if base.F64_lt(f, float64(0)) != 0 {
		goto D
	}
	D = 2147483647
E:
	if base.F64_ne(f, f) != 0 {
		goto F
	}
	E = D
G:
	r = E
	goto r
q:
	if q*g+k <= l {
		F = q
		goto s
	}
	c = n
	goto a
D:
	D = -2147483648
	goto E
F:
	E = 0
	goto G
l:
	if base.F64_lt(c, float64(0)) != 0 {
		goto H
	}
	G = 2147483647
I:
	if base.F64_ne(c, c) != 0 {
		goto J
	}
	H = G
K:
	s = H
	goto j
H:
	G = -2147483648
	goto I
J:
	H = 0
	goto K
t:
	J = float64(1)
	goto u
d:
	return
o:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = o
	if I&-129 == 67 {
		ak = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
		al = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
		goto e
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	Fn982(m, b+112, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn1167(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bN, r, s, t, b, L, e, N, c, j, ax, ay, bO, f, k, bP int32
	var bQ, bR, O, bS, az, P, u, bT, bU, aA, bV, bW, bX, bY, aB, aC int32
	var Q, v, bZ, b0, b1, aD, b2, g, l, b3, b4, b5, R, b6, aE, S int32
	var w, b7, b8, aF, b9, ca, cb, cc, x, aG, aH, aI, aJ, aK, cd, h int32
	var n, ce, cf, cg, T, ch, aL, U, y, ci, cj, aM, ck, cl, cm, cn int32
	var aN, aO, V, z, co, cp, cq, aP, cr, i, o, cs, ct, cu, W, cv int32
	var aQ, X, A, cw, cx, aR, cy, cz, cA, cB, d, aS, aT, aU, Y, aV int32
	var Z, B, C, D, cC, aW, cD, aX, cE, cF, aa, ab, aY, ac, ad, aZ int32
	var cG, a0, a1, a2, ae, a3, af, E, F, G, cH, a4, cI, a5, cJ, cK int32
	var ag, ah, a6, a7, ai, aj, a8, cL, a9, ba, p int32
	var bb, bc, cM, cN, bd, ak, cO, cP, be, bf, al, bg, am, bh, bi, H int64
	var bj, bk, bl, cQ, cR, cS, bm, an, cT, cU, bn, bo, ao, bp, ap, bq int64
	var br, I, bs, bt, bu, cV, cW, cX, bv, aq, cY, cZ, bw, bx, ar, by int64
	var as, bz, bA, J, bB, bC, bD, c0, c1, c2, bE, at, c3, c4, bF, bG int64
	var au, bH, av, bI, bJ, K, bK, bL, bM, c5, aw, q int64
	var c6, c7 float64
	_, _, _, _, _, _, _, _, _, _, _, _ = bQ, bV, bY, b4, b9, cc, cf, ck, cn, ct, cy, cB
	bN = m.G0
	r = bN - 16
	m.G0 = r
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(c7)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = s
	t = base.I32_trunc_sat_f64_u(c6)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = t
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	L = b + t
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	N = b + s
	c = *(*int32)(unsafe.Add(a, uint32(N)))
	j = e + c
	if bc != 195 {
		goto e
	}
	if bb != 195 {
		goto e
	}
	ax = j + 4
	if uint32(ax) < 8193 {
		goto n
	}
	ay = 195
	bO = m.G0
	f = bO - 32
	m.G0 = f
	k = ax
f:
	bP = *(*int32)(unsafe.Add(a, _consts[6]))
	if bP != 0 {
		goto o
	}
	Fn2505(m)
	a = m.M
	goto f
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(p)
	m.G0 = r + 16
	return
e:
	aI = j << 1
	aJ = aI + 4
	if uint32(aJ) < 8193 {
		goto p
	}
	aK = 67
	cd = m.G0
	h = cd - 32
	m.G0 = h
	n = aJ
g:
	ce = *(*int32)(unsafe.Add(a, _consts[6]))
	if ce != 0 {
		goto q
	}
	Fn2505(m)
	a = m.M
	goto g
c:
	aG = b + x
	*(*int32)(unsafe.Add(a, uint32(aG))) = j
	aH = aG + 4
	if c == 0 {
		goto r
	}
	base.MemoryCopy(m, aH, N+4, c)
r:
	if e == 0 {
		goto s
	}
	base.MemoryCopy(m, aH+c, L+4, e)
s:
	q = 195
	p = x
	goto a
n:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+11)>>3))+uint32(_consts[67]))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[2]))))
	Q = aB * 12
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	if uint32(bZ) <= uint32(v) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3]))) = v + aC
	b0 = *(*int32)(unsafe.Add(a, _consts[5]))
	b1 = 195
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(v)>>4)))) = uint8(b1)
	x = v
	goto c
u:
	x = aA
	goto c
v:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bW
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	cQ = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(cQ) >> 20)
	bX = *(*int32)(unsafe.Add(a, _consts[70]))
	bY = Fn2475(m, bX, 16784746, f)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = f + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3]))) = u + az
	bU = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bU+int32(uint32(u)>>4)))) = uint8(ay)
	aA = u
	goto h
o:
	bQ = 0
	cM = *(*int64)(unsafe.Add(a, _consts[71]))
	cN = *(*int64)(unsafe.Add(a, _consts[72]))
	bd = cM + cN
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	cO = *(*int64)(unsafe.Add(a, _consts[74]))
	if cO < 51 {
		am = ak
		goto x
	}
	cP = *(*int64)(unsafe.Add(a, _consts[75]))
	be = cP << 1
	bf = 134217728
	if be < bf {
		goto y
	}
	al = bf
z:
	if ak < al {
		goto A
	}
	bg = ak
B:
	am = bg
x:
	bh = 134217728
	bi = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(bi) < uint64(bh) {
		goto C
	}
	H = 0
D:
	bj = 1048576
	if uint64(bj) < uint64(H) {
		goto E
	}
	bk = bj
F:
	if uint64(H) < uint64(am) {
		goto G
	}
	bl = am
H:
	if bd < bl {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2524(m, bd)
	a = m.M
I:
	if uint32(k) < 8193 {
		goto J
	}
	bR = Fn2525(m, k, ay)
	a = m.M
	aA = bR
	goto h
y:
	al = be
	goto z
A:
	bg = al
	goto B
C:
	H = int64(uint64(bh-bi) >> 2)
	goto D
E:
	bk = H
	goto F
G:
	bl = bk
	goto H
J:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[67]))))
	bS = Fn2523(m, O)
	a = m.M
	if bS == 0 {
		goto v
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[2]))))
	P = O * 12
	u = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	bT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	if uint32(bT) <= uint32(u) {
		k = az
		goto f
	}
	goto w
t:
	aD = 195
	b2 = m.G0
	g = b2 - 32
	m.G0 = g
	l = aC
i:
	b3 = *(*int32)(unsafe.Add(a, _consts[6]))
	if b3 != 0 {
		goto K
	}
	Fn2505(m)
	a = m.M
	goto i
L:
	x = aF
	goto c
M:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = ca
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	cV = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(cV) >> 20)
	cb = *(*int32)(unsafe.Add(a, _consts[70]))
	cc = Fn2475(m, cb, 16784746, g)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = g + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3]))) = w + aE
	b8 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(w)>>4)))) = uint8(aD)
	aF = w
	goto j
K:
	b4 = 0
	cR = *(*int64)(unsafe.Add(a, _consts[71]))
	cS = *(*int64)(unsafe.Add(a, _consts[72]))
	bm = cR + cS
	an = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	cT = *(*int64)(unsafe.Add(a, _consts[74]))
	if cT < 51 {
		ap = an
		goto O
	}
	cU = *(*int64)(unsafe.Add(a, _consts[75]))
	bn = cU << 1
	bo = 134217728
	if bn < bo {
		goto P
	}
	ao = bo
Q:
	if an < ao {
		goto R
	}
	bp = an
S:
	ap = bp
O:
	bq = 134217728
	br = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(br) < uint64(bq) {
		goto T
	}
	I = 0
U:
	bs = 1048576
	if uint64(bs) < uint64(I) {
		goto V
	}
	bt = bs
W:
	if uint64(I) < uint64(ap) {
		goto X
	}
	bu = ap
Y:
	if bm < bu {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2524(m, bm)
	a = m.M
Z:
	if uint32(l) < 8193 {
		goto aa
	}
	b5 = Fn2525(m, l, aD)
	a = m.M
	aF = b5
	goto j
P:
	ao = bn
	goto Q
R:
	bp = ao
	goto S
T:
	I = int64(uint64(bq-br) >> 2)
	goto U
V:
	bt = I
	goto W
X:
	bu = bt
	goto Y
aa:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[67]))))
	b6 = Fn2523(m, R)
	a = m.M
	if b6 == 0 {
		goto M
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[2]))))
	S = R * 12
	w = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	b7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	if uint32(b7) <= uint32(w) {
		l = aE
		goto i
	}
	goto N
d:
	aS = b + d
	*(*int32)(unsafe.Add(a, uint32(aS))) = j
	aT = aS + 4
	if bc != 195 {
		goto ab
	}
	if c == 0 {
		goto b
	}
	aU = c & 3
	if uint32(c) < 4 {
		ab = 0
		goto ac
	}
	Y = d
	aV = 0
	Z = s
ad:
	B = b + Y
	C = 4
	D = b + Z
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(D+C))))
	*(*uint16)(unsafe.Add(a, uint32(B+C))) = uint16(cC)
	aW = 6
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(D+5))))
	*(*uint16)(unsafe.Add(a, uint32(B+aW))) = uint16(cD)
	aX = 8
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(D+aW))))
	*(*uint16)(unsafe.Add(a, uint32(B+aX))) = uint16(cE)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(D+7))))
	*(*uint16)(unsafe.Add(a, uint32(B+10))) = uint16(cF)
	aa = aV + C
	if c&-4 != aa {
		Y = Y + aX
		aV = aa
		Z = Z + C
		goto ad
	}
	if aU == 0 {
		goto b
	}
	ab = aa
ac:
	aY = 4
	ac = ab + s + b + aY
	ad = d + ab<<1 + b + aY
	aZ = aU
ae:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(cG)
	a0 = aZ + -1
	if a0 != 0 {
		ac = ac + 1
		ad = ad + 2
		aZ = a0
		goto ae
	}
b:
	if bb != 195 {
		goto af
	}
	aw = 67
	if e == 0 {
		q = aw
		p = d
		goto a
	}
	a2 = e & 3
	if uint32(e) < 4 {
		ah = 0
		goto ag
	}
	ae = d + c<<1
	a3 = 0
	af = t
ah:
	E = b + ae
	F = 4
	G = b + af
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(G+F))))
	*(*uint16)(unsafe.Add(a, uint32(E+F))) = uint16(cH)
	a4 = 6
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(G+5))))
	*(*uint16)(unsafe.Add(a, uint32(E+a4))) = uint16(cI)
	a5 = 8
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(G+a4))))
	*(*uint16)(unsafe.Add(a, uint32(E+a5))) = uint16(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(G+7))))
	*(*uint16)(unsafe.Add(a, uint32(E+10))) = uint16(cK)
	ag = a3 + F
	if e&-4 != ag {
		ae = ae + a5
		a3 = ag
		af = af + F
		goto ah
	}
	if a2 == 0 {
		q = aw
		p = d
		goto a
	}
	ah = ag
ag:
	a6 = 1
	a7 = 4
	ai = d + ah<<(uint(a6)%32) + c<<(uint(a6)%32) + b + a7
	aj = ah + t + b + a7
	a8 = a2
ai:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(cL)
	a9 = a8 + -1
	if a9 != 0 {
		ai = ai + 2
		aj = aj + 1
		a8 = a9
		goto ai
	}
	q = aw
	p = d
	goto a
p:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI+11)>>3))+uint32(_consts[67]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[2]))))
	V = aN * 12
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	co = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	if uint32(co) <= uint32(z) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3]))) = z + aO
	cp = *(*int32)(unsafe.Add(a, _consts[5]))
	cq = 67
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(z)>>4)))) = uint8(cq)
	d = z
	goto d
ak:
	d = aM
	goto d
al:
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = cl
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	c0 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(c0) >> 20)
	cm = *(*int32)(unsafe.Add(a, _consts[70]))
	cn = Fn2475(m, cm, 16784746, h)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = h + 32
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3]))) = y + aL
	cj = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cj+int32(uint32(y)>>4)))) = uint8(aK)
	aM = y
	goto k
q:
	cf = 0
	cW = *(*int64)(unsafe.Add(a, _consts[71]))
	cX = *(*int64)(unsafe.Add(a, _consts[72]))
	bv = cW + cX
	aq = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	cY = *(*int64)(unsafe.Add(a, _consts[74]))
	if cY < 51 {
		as = aq
		goto an
	}
	cZ = *(*int64)(unsafe.Add(a, _consts[75]))
	bw = cZ << 1
	bx = 134217728
	if bw < bx {
		goto ao
	}
	ar = bx
ap:
	if aq < ar {
		goto aq
	}
	by = aq
ar:
	as = by
an:
	bz = 134217728
	bA = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(bA) < uint64(bz) {
		goto as
	}
	J = 0
at:
	bB = 1048576
	if uint64(bB) < uint64(J) {
		goto au
	}
	bC = bB
av:
	if uint64(J) < uint64(as) {
		goto aw
	}
	bD = as
ax:
	if bv < bD {
		goto ay
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2524(m, bv)
	a = m.M
ay:
	if uint32(n) < 8193 {
		goto az
	}
	cg = Fn2525(m, n, aK)
	a = m.M
	aM = cg
	goto k
ao:
	ar = bw
	goto ap
aq:
	by = ar
	goto ar
as:
	J = int64(uint64(bz-bA) >> 2)
	goto at
au:
	bC = J
	goto av
aw:
	bD = bC
	goto ax
az:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[67]))))
	ch = Fn2523(m, T)
	a = m.M
	if ch == 0 {
		goto al
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[2]))))
	U = T * 12
	y = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3])))
	ci = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4])))
	if uint32(ci) <= uint32(y) {
		n = aL
		goto g
	}
	goto am
aj:
	aP = 67
	cr = m.G0
	i = cr - 32
	m.G0 = i
	o = aO
l:
	cs = *(*int32)(unsafe.Add(a, _consts[6]))
	if cs != 0 {
		goto aA
	}
	Fn2505(m)
	a = m.M
	goto l
aB:
	d = aR
	goto d
aC:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cz
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	c5 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(c5) >> 20)
	cA = *(*int32)(unsafe.Add(a, _consts[70]))
	cB = Fn2475(m, cA, 16784746, i)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = i + 32
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3]))) = A + aQ
	cx = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(A)>>4)))) = uint8(aP)
	aR = A
	goto m
aA:
	ct = 0
	c1 = *(*int64)(unsafe.Add(a, _consts[71]))
	c2 = *(*int64)(unsafe.Add(a, _consts[72]))
	bE = c1 + c2
	at = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	c3 = *(*int64)(unsafe.Add(a, _consts[74]))
	if c3 < 51 {
		av = at
		goto aE
	}
	c4 = *(*int64)(unsafe.Add(a, _consts[75]))
	bF = c4 << 1
	bG = 134217728
	if bF < bG {
		goto aF
	}
	au = bG
aG:
	if at < au {
		goto aH
	}
	bH = at
aI:
	av = bH
aE:
	bI = 134217728
	bJ = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(bJ) < uint64(bI) {
		goto aJ
	}
	K = 0
aK:
	bK = 1048576
	if uint64(bK) < uint64(K) {
		goto aL
	}
	bL = bK
aM:
	if uint64(K) < uint64(av) {
		goto aN
	}
	bM = av
aO:
	if bE < bM {
		goto aP
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2524(m, bE)
	a = m.M
aP:
	if uint32(o) < 8193 {
		goto aQ
	}
	cu = Fn2525(m, o, aP)
	a = m.M
	aR = cu
	goto m
aF:
	au = bF
	goto aG
aH:
	bH = au
	goto aI
aJ:
	K = int64(uint64(bI-bJ) >> 2)
	goto aK
aL:
	bL = K
	goto aM
aN:
	bM = bL
	goto aO
aQ:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[67]))))
	cv = Fn2523(m, W)
	a = m.M
	if cv == 0 {
		goto aC
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[2]))))
	X = W * 12
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	cw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	if uint32(cw) <= uint32(A) {
		o = aQ
		goto l
	}
	goto aD
ab:
	a1 = c << 1
	if a1 == 0 {
		goto b
	}
	base.MemoryCopy(m, aT, N+4, a1)
	goto b
af:
	ba = e << 1
	if ba == 0 {
		goto aR
	}
	base.MemoryCopy(m, aT+c<<1, L+4, ba)
aR:
	q = 67
	p = d
	goto a
}
func Fn1259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, g, c, u, v, w, x, y, z, h, l, n, A, B, C, e int64
	var D, E, F, G, H, I, J, K, L, N, o, O, P, p, Q, R int64
	var q, S, T, r, U, V, W, X, i, Y, s int64
	var Z, b, j, aa, ab, t, ac, ad, ae, af, ag, ah, ai int32
	var aj, k, ak, f, al, am, an float64
	d = 0
	Z = m.G0
	b = Z - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == d {
		goto b
	}
	if g != 7 {
		goto h
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aj) == 0 {
		goto b
	}
h:
	j = base.I32_wrap_i64(g)
	if uint32(j+-1) < 2 {
		goto c
	}
	if j == 195 {
		goto c
	}
	if j != 67 {
		goto i
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	Fn1365(m, b+240, b+192, b+176, b+160)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
j:
	y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(h) != 7 {
		e = h
		f = k
		goto d
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		e = h
		f = k
		goto d
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	n = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	Fn1127(m, b+320, b+144, b+128)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+320))
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	e = C
	f = ak
d:
	t = base.I32_wrap_i64(e)
	if t != 5 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = f
e:
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
f:
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn1141(m, b+272, b+96, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ae != 0 {
		goto l
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(al) == 0 {
		goto m
	}
l:
	am = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(am, float64(0)) != 0 {
		goto n
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	p = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	Fn1139(m, b+256, b+32, b+16, 1512546099)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
g:
	m.G0 = b + 352
	return
b:
	Fn2501(m, 42, 5200)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	goto j
a:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = f
	if t&-129 == 67 {
		D = *(*int64)(unsafe.Add(a, uint32(b)+344))
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+336))
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = E
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn982(m, b+320, b+112)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
o:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto g
m:
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn1251(m, b+336, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	if i == 0 {
		goto p
	}
	if i != 7 {
		goto f
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(an) != 0 {
		goto f
	}
p:
	goto o
n:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	r = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	Fn1139(m, b+256, b+64, b+48, -1892672149)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto g
}
func Fn1290(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, r, s, f, t, P, Q, u, R, S, T, v, w, U, V int32
	var x, i, j, c, y, W, X, z, Y, A, Z, B, C, D, aa, E int32
	var ab, ac, ad, F, G, k, H, I, ae, l, af, ag, ah, ai, aj int32
	var ak, n, al, g, o, am, h float64
	var p, J, K, an, ao, ap, d, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, q, L, N, aA, aB, aC, e, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL int64
	_, _, _, _, _ = T, V, W, ag, ai
	O = m.G0
	b = O - 304
	m.G0 = b
	r = -1
	s = 0
k:
	if r == 1 {
		D = s
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f&-129 == 67 {
		goto d
	}
	if f < 6 {
		goto d
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = 0
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ak) == t) == t {
		goto l
	}
d:
	Fn2501(m, 42, 37672)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 304
	return
m:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = aj + -1
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = ah + -1
	goto b
a:
	ad = int32(m.ExcTag)
	aL = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ad == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if D != 0 {
		goto n
	}
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(q) != 7 {
		h = o
		e = q
		goto e
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		h = o
		e = q
		goto e
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	Fn1127(m, b+256, b+72, b+56)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+256))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+264))
	h = am
	e = aC
e:
	E = base.I32_wrap_i64(e)
	if E != 5 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = h
f:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	Fn1229(m, l0, b+24, b+8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto m
l:
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(p) != 7 {
		g = n
		d = p
		goto g
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		g = n
		d = p
		goto g
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	K = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	Fn1127(m, b+208, b+152, b+136)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+208))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	g = al
	d = ap
g:
	u = base.I32_wrap_i64(d)
	if u != 5 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
h:
	au = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l2))) = av
	if f != 33 {
		goto s
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	Fn1143(m, l0, b+104, b+88)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = g
	if u&-129 == 67 {
		aq = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
		ar = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
		goto h
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn982(m, b+192, b+120)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
s:
	T = 0
	v = *(*int32)(unsafe.Add(a, _consts[15]))
	w = v + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = w
	U = *(*int32)(unsafe.Add(a, _consts[16]))
	if v < U {
		A = w
		goto i
	}
	V = 0
	x = *(*int32)(unsafe.Add(a, _consts[15]))
	i = *(*int32)(unsafe.Add(a, _consts[16]))
	if x <= i {
		y = i
		goto t
	}
	j = i
u:
	if j != 0 {
		goto v
	}
	c = 8
w:
	if c < x {
		j = c
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = c
	y = c
t:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[17]))
	z = Fn906(m, X, y*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[17])) = z
	if z != 0 {
		goto x
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Z = *(*int32)(unsafe.Add(a, _consts[17]))
	B = Z + A*164 + -164
	C = b + 172
	if C == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	D = 0
	goto c
x:
	Y = *(*int32)(unsafe.Add(a, _consts[15]))
	A = Y
	goto i
v:
	c = j << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = h
	if E&-129 == 67 {
		aD = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
		aE = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
		goto f
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	Fn982(m, b+176, b+40)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto f
o:
	F = int32(aL)
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	H = b + 172
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if I == 0 {
		goto j
	}
	if H == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if ae == H {
		goto z
	}
	l = 0
A:
	if l != 0 {
		goto B
	}
	Fn20(m, k, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	r = l
	s = G
	goto k
j:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	l = I
	goto A
}
func Fn1329(m *base.Module) int32 {
	b := m.M
	var A, a, B, C, D, E, F, G, H, I, J, K int32
	var d, e, f, g, h, i, j, L, N, k, l, c, O, P, Q, R int64
	var n, o, p, q, S, T, r, s, t, u, U, V, v, w, x, y int64
	var W, X, z, Y, Z, aa, ab, ac int64
	A = m.G0
	a = A - 560
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = d
	B = *(*int32)(unsafe.Add(b, _consts[76]))
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[76])) = 1
	e = 4678152595838074880
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = f
	Fn1129(m, a+544, a+304)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = g
	h = 4675641311280234496
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = h
	i = 4678834293047296000
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = i
	j = 6
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = j
	L = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = N
	Fn1516(m, a+480, a+288, a+272, a+256, 10)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 4678824397442646016
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = k
	l = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = l
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	O = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = P
	Q = *(*int64)(unsafe.Add(b, _consts[77]))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = Q
	R = *(*int64)(unsafe.Add(b, _consts[78]))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = R
	Fn1519(m, a+480, a+240, a+224, a+208, a+192, 3)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 4676109703233667072
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = o
	p = 4678825496954273792
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = p
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = q
	S = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = T
	Fn1516(m, a+480, a+176, a+160, a+144, 10)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 4676110802745294848
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = s
	t = 4678826596465901568
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = u
	U = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = V
	Fn1516(m, a+480, a+128, a+112, a+96, 10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	v = 4676113001768550400
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = w
	x = 4678833193535668224
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	W = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = X
	Fn1516(m, a+480, a+80, a+64, a+48, 10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = 4644477853214179328
	I = Fn1330(m)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = base.F64_convert_i32_u(I)
	z = 7
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	Y = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a))) = ac
	Fn1516(m, a+480, a+32, a+16, a, 0)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = a + 560
	return 57624
a:
	return 0
}
func Fn1343(m *base.Module) int32 {
	b := m.M
	var E, a, f, F, G, c, H, e, g, h, i, I, J, K, L, N int32
	var O, P, Q, R, S, j int32
	var k, l, n, o, p, d, T, q, r, s, t, U, V, u, v, w int64
	var x, W, X, y, z, Y, Z, aa, ab, A, B, ac, ad, ae, af, C int64
	var D, ag, ah, ai, aj int64
	_ = O
	E = m.G0
	a = E - 512
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[79]))
	if f != 0 {
		j = f
		goto b
	}
	F = *(*int32)(unsafe.Add(b, _consts[0]))
	G = int32(*(*uint8)(unsafe.Add(b, _consts[80])))
	c = Fn2481(m, G, 7)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = F + c
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 281474977169408
	g = c + 16
	h = 2147483647
	if uint32(g) < uint32(h) {
		goto c
	}
	i = h
d:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(b, _consts[79])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(c)
	k = 4676249341210394624
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = k
	l = 4678922253977518080
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = l
	n = 7
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = p
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = p
	T = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d
	Fn1519(m, a+432, a+288, a+272, a+256, a+240, 3)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = r
	s = 4678923353489145856
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = t
	U = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = V
	Fn1312(m, a+432, a+224, a+208, a+192, 10)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = 4657584031817269248
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = v
	w = 4678924453000773632
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = x
	W = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = X
	Fn1312(m, a+432, a+176, a+160, a+144, 10)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	y = 4678921154465890304
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = z
	Y = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Z
	aa = *(*int64)(unsafe.Add(b, _consts[81]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aa
	ab = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ab
	Fn1312(m, a+432, a+128, a+112, a+96, 2)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = 4625196817309499392
	N = *(*int32)(unsafe.Add(b, _consts[83]))
	if N != 0 {
		goto e
	}
	O = Fn1342(m)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = A
	B = 4678160292419469312
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = B
	ac = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	Fn1312(m, a+432, a+80, a+64, a+48, 10)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	C = 4674630860094308352
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = D
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	ag = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ah
	ai = *(*int64)(unsafe.Add(b, _consts[84]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ai
	aj = *(*int64)(unsafe.Add(b, _consts[85]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aj
	Fn1312(m, a+432, a+32, a+16, a, 2)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, _consts[79]))
	j = S
b:
	m.G0 = a + 512
	return j
a:
	return 0
c:
	i = g
	goto d
}
func Fn1421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, j, k, D, E, l, n, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, o, d, p, q, r, s, S, T, t, u, U, V, v int64
	var W, X int64
	var Y, b, Z, aa, ab, ac, ad, ae, w, af, x, ag, e, y, ah, ai int32
	var h, f, z, aj, A, ak, al, B, i, am, an, ao, C, ap, aq, ar int32
	var g int32
	var as, at float64
	c = 0
	Y = m.G0
	b = Y - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z != 32 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa == 6 {
		goto g
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l2))) = j
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab == 6 {
		goto h
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l3))) = k
h:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	Fn1278(m, b+272, b+160)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ad != 6 {
		goto d
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(as) != 57624 {
		goto d
	}
	ae = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	af = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	x = Fn2481(m, af, 32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = w + x
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+34)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(y)
	n = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(x)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 32
	h = ae
	f = w
i:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	z = Fn1217(m, b+128, b+112, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	A = Fn1217(m, b+96, b+80, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(f+z)+33)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(f+A)+33)) = uint8(h)
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	Fn1032(m, b+208, b+64, z, A)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if h == 0 {
		g = b + 256
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch B + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto j
	case 5:
		goto k
	default:
	}
	if B == 195 {
		goto e
	}
j:
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn1121(m, b+240, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = b + 240
c:
	W = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 288
	return
e:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	U = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1086(m, b+240, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	g = b + 240
	goto c
f:
	Fn2501(m, 42, 31488)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn1277(m, b+256, b+144)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 1
	f = ai
	goto i
k:
	at = *(*float64)(unsafe.Add(a, uint32(b)+256))
	i = f + base.I32_trunc_sat_f64_u(at)
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if am == 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if an != 0 {
		goto m
	}
l:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
b:
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	g = b + 240
	goto c
m:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int64)(unsafe.Add(a, uint32(f+ao)))
	if d == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		C = b + 208
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
}
func Fn1524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, b, F, c, d, an, ao, t, g, G, H, I, J, o, K, ap int32
	var aq, L, N, h, u, ar, O, as, P, Q, at, R, p, au, v, w int32
	var q, S, T, av, r, x, s, aw, U, i, V, W, ax, X, Y, ay int32
	var Z, y, az, aA, aa, z, ab, ac, j, ad, aB, aC, A, B, C, aD int32
	var ae, aE, e, aF, af, ag, D, aG, E, aH, aI, aJ int32
	var ah, k, ai, aK, aL, aM, aN, aj, ak, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW int64
	var al, l, aX, n, f, aY, aZ float64
	am = m.G0
	b = am - 176
	m.G0 = b
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(ah) != 7 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = base.I32_trunc_sat_f64_u(al)
	if F == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + F
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if an != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = al
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	t = ao * 20
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = t + g
	if base.I32_wrap_i64(k) != 5 {
		goto h
	}
	if t < 1 {
		goto a
	}
	H = base.I32_trunc_sat_f64_u(l)
	I = 2147483647
	if uint32(H) < uint32(I) {
		goto i
	}
	J = I
j:
	o = g
k:
	K = c + o
	ap = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if ap != J {
		goto l
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K+18))))
	if aq&255 == 5 {
		e = o
		goto b
	}
l:
	L = o + 20
	if L < G {
		o = L
		goto k
	}
a:
	if l4 == 0 {
		goto m
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	Fn2612(m, l0, b+32, base.I32_trunc_sat_f64_u(aZ), l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto n
	}
c:
	m.G0 = b + 176
	return
b:
	if e == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = base.F64_add(base.F64_div(base.F64_convert_i32_s(e-aF), float64(20)), float64(1))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto d
	}
	D = base.I32_trunc_sat_f64_s(f)
o:
	if D == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = c + aG + D*20
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(E+-4))))
	if aH&1 != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(E+-12)))
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(E+-3))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*float64)(unsafe.Add(a, uint32(l0))) = aY
	goto c
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&8 != 0 {
		goto p
	}
	if t < 1 {
		goto a
	}
	h = g
q:
	u = c + h
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if ar != l3 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if O == base.I32_trunc_sat_f64_u(l) {
		e = h
		goto b
	}
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(u+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(O)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	aK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	as = Fn2594(m, b+64, b+48)
	a = m.M
	if as != 0 {
		e = h
		goto b
	}
r:
	P = h + 20
	if P < G {
		h = P
		goto q
	}
	goto a
i:
	J = H
	goto j
p:
	if N&32 == 0 {
		goto s
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	Q = b + 160
	at = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b+112)))
	p = R + base.I32_trunc_sat_f64_u(aX)
	au = *(*int32)(unsafe.Add(a, uint32(p)+12))
	v = R + au
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+19)))
	q = w & 31
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	T = int32(1) << (uint(w) % 32)
	if T < 16 {
		r = at
		goto e
	}
	if 15 < uint32(q) {
		goto t
	}
	n = base.F64_convert_i32_u(int32(5) << (uint(q) % 32))
u:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto f
	}
	r = base.I32_trunc_sat_f64_s(n)
e:
	x = int32(int64(v) + int64(int32(20)<<(uint(w)%32)))
	if r == 0 {
		goto v
	}
	base.MemoryFill(m, x, int32(0), r)
v:
	if S < 1 {
		goto w
	}
	s = 0
x:
	aw = *(*int32)(unsafe.Add(a, uint32(v+s*20)))
	U = aw
y:
	i = U & int32(int64(int32(2)<<(uint(q)%32))+int64(int32(-1)))
	if T < 32769 {
		goto z
	}
	V = 2
	W = x + int32(uint32(i)>>(uint(V)%32))*20 + i<<(uint(V)%32)&12
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if ax != 0 {
		goto g
	}
	X = s + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	y = X
A:
	if y != S {
		s = y
		goto x
	}
w:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(Q))) = aj
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = aj
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	aA = az & 223
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(aA)
s:
	aa = c + g
	z = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+19)))
	ab = int32(int64(aa) + int64(int32(20)<<(uint(z)%32)))
	ac = l3
B:
	j = ac & int32(int64(int32(2)<<(uint(z)%32))+int64(int32(-1)))
	if int32(1)<<(uint(z)%32) < 32769 {
		goto C
	}
	ad = 2
	aB = *(*int32)(unsafe.Add(a, uint32(ab+int32(uint32(j)>>(uint(ad)%32))*20+j<<(uint(ad)%32)&12)))
	A = aB
D:
	if A == 0 {
		goto a
	}
	B = g + -20 + A*20
	C = c + B
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD != l3 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ae == base.I32_trunc_sat_f64_u(l) {
		e = B
		goto b
	}
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(C)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	aO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aE = Fn2594(m, b+96, b+80)
	a = m.M
	if aE != 0 {
		e = B
		goto b
	}
E:
	ac = j + 1
	goto B
f:
	av = Fn2490(m, n)
	a = m.M
	r = av
	goto e
t:
	n = base.F64_convert_i32_s(int32(10) << (uint(q) % 32))
	goto u
F:
	Z = s + 1
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(Z)
	y = Z
	goto A
g:
	U = i + 1
	goto y
z:
	Y = x + i>>3*20 + i<<1&14
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ay == 0 {
		goto F
	}
	goto g
C:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(ab+j>>3*20+j<<1&14))))
	A = aC
	goto D
d:
	if base.F64_lt(f, float64(0)) != 0 {
		goto G
	}
	af = 2147483647
H:
	if base.F64_ne(f, f) != 0 {
		goto I
	}
	ag = af
J:
	D = ag
	goto o
G:
	af = -2147483648
	goto H
I:
	ag = 0
	goto J
m:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn1139(m, l0, b+16, b, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		goto c
	}
n:
	return
}
func Fn1702(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, v, w, l, x, y, z, A, B, n, C, D, E, F, G, H int64
	var I, J, K, L, N, c, O, P, Q, R, S, T, U, V, o, W int64
	var X, Y int64
	var Z, b, p, aa, ab, e, ac, f, q, ad, ae, af, ag, g, ah, h int32
	var r, ai, aj, ak, al, am, an, s, t, ao, ap, aq, i, ar, as, at int32
	var au, j, av, k, u, aw, ax int32
	var ay float64
	_ = as
	d = 0
	Z = m.G0
	b = Z - 416
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch p + -67 {
	case 0:
		goto d
	case 1, 2, 3, 4:
		goto e
	case 5:
		goto f
	default:
	}
	if p == 195 {
		goto g
	}
e:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn2612(m, b+352, b+128, 119832, 1483568)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if al == 6 {
		goto h
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn1681(m, b+288, b+112, b+96, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	S = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
b:
	m.G0 = b + 416
	return
g:
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	au = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	j = Fn2481(m, au, 72)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	k = at + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	u = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	Fn2575(m, j, u, b+272)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(j)
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	Fn1166(m, l0, b+256, b+240)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
f:
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	g = Fn2481(m, ag, 72)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = af + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	r = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	Fn2575(m, g, r, b+224)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(g)
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	Fn1120(m, l0, b+208, b+192)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
d:
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	e = Fn2481(m, ab, 72)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = aa + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 16
	q = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	Fn2575(m, e, q, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(e)
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	Fn1103(m, l0, b+160, b+144)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		goto b
	}
a:
	return
i:
	aq = m.G0
	i = aq - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(i))) = 16784570
	ar = *(*int32)(unsafe.Add(a, _consts[70]))
	as = Fn2475(m, ar, 16784588, i)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*float64)(unsafe.Add(a, uint32(b)+352))
	s = base.I32_trunc_sat_f64_u(ay)
	t = *(*int32)(unsafe.Add(a, uint32(an+s)))
	if 1843 <= uint32(t) {
		goto i
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	ao = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[86])))
	m.T0[ao].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+288, base.I64_extend_i32_u(s)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, ab, b, y, q, f, r, z, ac, ad, ae, d, A, af, h, ag int32
	var B, ah, C, D, ai, aj, e, s, ak, E, i, al, F, am, G, H int32
	var an, ao, I, ap, aq, j, ar, as, J, t, u, k, K, at, au, L int32
	var av, N, O, l, g, c, P, aw, n, ax, Q, ay, R, S, az, aA int32
	var aB, aC, aD, aE, o, aF, T, aG, U, V, aH, aI, aJ, aK, aL, W int32
	var X, v, Y, Z, aM, w, aN, aO, aP, aQ, x int32
	var aR, aS float64
	var aT, aU, aV, aW, aX, aY, aa, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	_, _, _ = aq, as, at
	p = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	y = -1
	q = p
	f = p
	r = p
	z = p
n:
	if y == 1 {
		l = q
		g = f
		c = r
		P = z
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 4294967293 < uint32(ac+-40) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	Fn2501(m, 42, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = b + 64
	return x
d:
	goto p
b:
	aL = int32(m.ExcTag)
	bi = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aL == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return 0
h:
	if P != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	aw = *(*int32)(unsafe.Add(a, uint32(c)+136))
	switch aw {
	case 0:
		goto a
	default:
	case 2:
		goto t
	}
	Fn2504(m, 16784443)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = ae + base.I32_trunc_sat_f64_u(aR)
	if l2 != 2 {
		e = l2
		goto i
	}
	A = 2
	af = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if af != A {
		e = A
		goto i
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aU
	h = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if h == 0 {
		goto e
	}
	ag = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	if B == ag {
		goto e
	}
	if uint32(h) < uint32(B) {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	C = int32(uint32(h) >> 5)
	D = ah + C&134217472 + C&224
	aV = *(*int64)(unsafe.Add(a, uint32(D)))
	aW = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if aV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(aW^-1) == 0 {
		goto e
	}
u:
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(h)>>9)))) = uint8(aj)
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 38
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	e = 1
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if s != 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	Fn2501(m, 42, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto c
v:
	if e == 0 {
		goto w
	}
	if s == 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = 3
	if e != 2 {
		goto k
	}
	E = d + 48
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(E))) = aY
x:
	i = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if i == 0 {
		goto f
	}
	al = 0
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	if F == al {
		goto f
	}
	if uint32(i) < uint32(F) {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	G = int32(uint32(i) >> 5)
	H = am + G&134217472 + G&224
	aZ = *(*int64)(unsafe.Add(a, uint32(H)))
	a0 = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if aZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(a0^-1) == 0 {
		goto f
	}
y:
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(i)>>9)))) = uint8(ao)
f:
	I = 1
	if e != I {
		x = I
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	Fn2499(m, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto c
j:
	aq = 0
	j = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = j + 1
	ar = *(*int32)(unsafe.Add(a, _consts[16]))
	if j < ar {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	as = 0
	J = *(*int32)(unsafe.Add(a, _consts[15]))
	t = *(*int32)(unsafe.Add(a, _consts[16]))
	if J <= t {
		K = t
		goto z
	}
	u = t
A:
	if u != 0 {
		goto B
	}
	k = 8
C:
	if k < J {
		u = k
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = k
	K = k
z:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[17]))
	L = Fn906(m, au, K*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[17])) = L
	if L != 0 {
		goto l
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aa
	goto x
w:
	if s != 3 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = 3
	goto k
l:
	av = *(*int32)(unsafe.Add(a, _consts[17]))
	N = av + j*164
	O = b + 48
	if O == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	l = e
	g = j
	c = d
	P = 0
	goto h
B:
	k = u << 1
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	aD = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, _consts[87])) = aD
	a9 = *(*int64)(unsafe.Add(a, _consts[88]))
	ba = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, _consts[88])) = ba
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = a9
	bb = *(*int64)(unsafe.Add(a, _consts[89]))
	bc = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, _consts[89])) = bc
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bb
	aE = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, _consts[90])) = aE
	o = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if o == aC {
		goto g
	}
	aF = 0
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	if T == aF {
		goto g
	}
	if uint32(o) < uint32(T) {
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, _consts[8]))
	U = int32(uint32(o) >> 5)
	V = aG + U&134217472 + U&224
	bd = *(*int64)(unsafe.Add(a, uint32(V)))
	be = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if bd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(be^-1) == 0 {
		goto g
	}
E:
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(o)>>9)))) = uint8(aI)
g:
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 3
	bf = *(*int64)(unsafe.Add(a, _consts[19]))
	if bf != 38 {
		goto F
	}
	aJ = 0
	aS = *(*float64)(unsafe.Add(a, _consts[18]))
	if base.I32_trunc_sat_f64_u(aS) == aJ {
		x = 1
		goto d
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	bg = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	Fn2499(m, b+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto c
G:
	*(*int32)(unsafe.Add(a, _consts[15])) = g
	x = aB
	goto d
a:
	aB = Fn2622(m, c)
	a = m.M
	goto G
t:
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = base.B2i32(l == 1)
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a6
	n = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if n == 0 {
		goto a
	}
	ax = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	if Q == ax {
		goto a
	}
	if uint32(n) < uint32(Q) {
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, _consts[8]))
	R = int32(uint32(n) >> 5)
	S = ay + R&134217472 + R&224
	a7 = *(*int64)(unsafe.Add(a, uint32(S)))
	a8 = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if a7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(a8^-1) == 0 {
		goto a
	}
H:
	az = *(*int32)(unsafe.Add(a, _consts[7]))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(n)>>9)))) = uint8(aA)
	goto a
q:
	W = int32(bi)
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(W+4)))
	v = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = b + 48
	Z = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if Z == 0 {
		goto m
	}
	if Y == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if aM == Y {
		goto I
	}
	w = 0
J:
	if w != 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
		aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
		aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
		y = w
		q = aO
		f = aP
		r = aN
		z = X
		goto n
	}
	Fn20(m, v, X)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	w = Z
	goto J
}
func Fn2500(m *base.Module) {
	a := m.M
	var p, ab, b, B, C, D, E, F, ac, ad, G, f, s, H, q, h int32
	var ae, af, r, t, ag, ah, ai, I, e, aj, u, ak, al, am, J, an int32
	var K, ao, ap, v, k, aq, ar, l, L, N, O, P, as, Q, R, w int32
	var S, T, at, x, au, av, aw, ax, ay, az, aA, aB int32
	var U, V, W, d, i, aC, aD, g, X, aE, aF, aG, aH, aI, aJ, aK int64
	var n, y int64
	var Y, Z, aa, c, z, aL, aM, j, aN, aO, aP, o, A float64
	_, _, _, _, _ = ae, aj, an, ay, aB
	p = 0
	ab = m.G0
	b = ab - 128
	m.G0 = b
	B = -1
	U = 0
	Y = float64(0)
	C = p
	D = p
	E = p
	F = p
i:
	if B == 1 {
		goto j
	}
	ac = 0
	V = *(*int64)(unsafe.Add(a, _consts[19]))
	Z = *(*float64)(unsafe.Add(a, _consts[18]))
	ad = *(*int32)(unsafe.Add(a, _consts[89]))
	if ad == ac {
		y = V
		A = Z
		goto b
	}
	G = 0
	W = V
	aa = Z
	f = b + 56
k:
	s = G
	d = W
	c = aa
	H = D
	q = E
	h = F
e:
	switch s {
	case 0:
		goto l
	default:
	}
	if H != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	aG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn983(m, b+32, b+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto n
	}
	n = d
	o = c
c:
	az = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = q
	aA = *(*int32)(unsafe.Add(a, _consts[89]))
	if aA == az {
		y = n
		A = o
		goto b
	}
	s = 0
	d = n
	c = o
	goto e
b:
	aB = 0
	*(*int64)(unsafe.Add(a, _consts[19])) = y
	*(*float64)(unsafe.Add(a, _consts[18])) = A
	m.G0 = b + 128
	return
j:
	G = 1
	W = U
	aa = Y
	f = C
	goto k
m:
	if d != 38 {
		n = d
		o = c
		goto c
	}
	if base.I32_trunc_sat_f64_u(c) != 0 {
		n = 38
		o = c
		goto c
	}
	ay = 0
	aK = *(*int64)(unsafe.Add(a, _consts[19]))
	aP = *(*float64)(unsafe.Add(a, _consts[18]))
	n = aK
	o = aP
	goto c
n:
	as = int32(m.ExcTag)
	aI = int64(m.ExcVals[0])
	m.ExcPending = 0
	if as == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = L + e*164
	P = b + 28
	if P == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	s = 1
	H = 0
	q = e
	h = N
	goto e
s:
	v = K
t:
	if v != 0 {
		goto u
	}
	k = 8
v:
	if k <= e {
		v = k
		goto t
	}
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	ar = *(*int32)(unsafe.Add(a, _consts[17]))
	l = Fn906(m, ar, k*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[17])) = l
	if l == aq {
		goto q
	}
	L = l
	N = l
	goto f
l:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[90]))
	z = float64(0)
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*float64)(unsafe.Add(a, _consts[88]))
	t = r + base.I32_trunc_sat_f64_u(aL)
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(ag) < 6 {
		j = z
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(ah) < 6 {
		j = z
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = *(*int64)(unsafe.Add(a, uint32(r+ai)+40))
	if i == 0 {
		j = z
		goto a
	}
	if 18444492273895866367 < uint64(i) {
		goto w
	}
	j = base.F64_reinterpret_i64(i)
a:
	e = *(*int32)(unsafe.Add(a, _consts[15]))
	if af+base.I32_trunc_sat_f64_s(j) < e {
		y = d
		A = c
		goto b
	}
	aj = 0
	aC = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aN = *(*float64)(unsafe.Add(a, uint32(b)+64))
	u = r + base.I32_trunc_sat_f64_u(aN)
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ak) < 5 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(al) <= 4 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = *(*int64)(unsafe.Add(a, uint32(r+am)+32))
	if g != 0 {
		goto x
	}
g:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
d:
	an = 0
	aE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, _consts[89])) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, _consts[88])) = aF
	*(*int32)(unsafe.Add(a, _consts[15])) = e + 1
	K = *(*int32)(unsafe.Add(a, _consts[16]))
	if K <= e {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, _consts[17]))
	L = ao
	N = h
	goto f
w:
	if i&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
		*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
		I = b + 80
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		aM = *(*float64)(unsafe.Add(a, uint32(b)+80))
		j = aM
		goto a
	}
	j = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto a
x:
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(f))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
		*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
		J = b + 48
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
u:
	k = v << 1
	goto v
r:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Q = int32(aI)
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	w = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = b + 28
	T = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if T == 0 {
		goto h
	}
	if S == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == S {
		goto y
	}
	x = 0
z:
	if x != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(b)+124))
		aJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
		aO = *(*float64)(unsafe.Add(a, uint32(b)+104))
		av = *(*int32)(unsafe.Add(a, uint32(b)+100))
		aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
		B = x
		U = aJ
		Y = aO
		C = au
		D = R
		E = av
		F = aw
		goto i
	}
	Fn20(m, w, R)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	x = T
	goto z
}
func Fn2516(m *base.Module, l0 float64, l1 int32) {
	a := m.M
	var O, P, c, b, n, bc, bd, be, Q, o, R, p, f, q, bf, S int32
	var bg, bh, bi, bj, bk, bl, T, bm, bn, r, U, V, s, W, bo, bp int32
	var bq, br, bs, t, X, Y, bt, Z, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, aa, ab, ac, g, bF, u, v, bG, bH, ad, w, ae, bI int32
	var bJ, bK, af, bL, bM, ag, bN, bO, bP, ah, ai, bQ, bR, aj, h, bS int32
	var x, y, bT, bU, ak, z, al, bV, bW, am, an, bX, A, bY, bZ, b0 int32
	var b1, b2, ao, b3, ap, b4, B, aq, ar, as, d, b5, at, b6, b7, C int32
	var b8, b9, ca, cb, cc, au, av, aw, i, cd, j, ax, ay, az, aA, aB int32
	var ce, cf, aC, aD, aE, aF, aG, aH, aI, aJ, aK, cg, ch, aL, D, aM int32
	var ci, aN, cj, ck, cl, aO, cm, cn, aP, co, cp, E, aQ, aR, F, aS int32
	var cq, cr, cs, ct, cu, G, aT, aU, aV, cv, cw, aW, k, cx, H, I int32
	var cy, cz, J, aX, aY int32
	var aZ float64
	var cA, e, cB, a0, cC, cD, cE, l, a1, cF, a2, a3, a4, K, L, a5 int64
	var a6, a7, a8, a9, N, ba, bb, cG, cH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bc, bq, bv, bD, bG, bO, bR, bT, b5, cg, cs, cw, cy
	O = 72
	if uint32(l1+-51) < 7 {
		goto o
	}
	P = l1
p:
	if l1 == 33 {
		goto q
	}
	c = P
r:
	if uint32(c) < 3 {
		goto a
	}
	if c != 4 {
		aZ = l0
		goto s
	}
	if base.F64_lt(l0, float64(2.251799813685248e+15)) != 0 {
		goto a
	}
	aZ = base.F64_add(l0, float64(-2.251799813685248e+15))
s:
	b = base.I32_trunc_sat_f64_s(aZ)
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	if c&-129 != 67 {
		goto t
	}
	if uint32(b) < uint32(n) {
		goto a
	}
t:
	bc = base.B2i32(b < 1)
	if b < 1 {
		goto e
	}
	if uint32(b) < uint32(n) {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(bd) <= uint32(b) {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = int32(uint32(b) >> 8)
	o = Q & 8388576
	R = 3
	p = Q & 28
	f = be + o<<(uint(R)%32) + p<<(uint(R)%32)
	cA = *(*int64)(unsafe.Add(a, uint32(f)))
	q = int32(uint32(b) >> 4)
	e = int64(1) << (uint(base.I64_extend_i32_u(q)) % 64)
	if cA&e == 0 {
		goto e
	}
	bf = 0
	S = *(*int32)(unsafe.Add(a, _consts[52]))
	if S == bf {
		goto u
	}
	cB = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if cB&e == 0 {
		goto a
	}
u:
	a0 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if a0&e == 0 {
		goto v
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[57]))
	if bh == bg {
		goto b
	}
	if c == 4 {
		goto b
	}
	if c == 67 {
		goto b
	}
	if c == 195 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(b) < uint32(bi) {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, _consts[56]))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj+int32(uint32(b)>>3)&536870910))))
	Fn964(m, bk)
	a = m.M
x:
	bt = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = bt + q
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bu != c&255 {
		goto y
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[53]))
	bx = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[53])) = bw | bx
	return
z:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
o:
	P = O
	goto p
q:
	c = O
	goto r
e:
	if b < 1 {
		goto a
	}
	if uint32(n) <= uint32(b) {
		goto a
	}
	switch c + -4 {
	case 0, 1, 2, 5, 6, 7, 8, 24, 25, 26, 27, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 63, 191:
		goto f
	case 3:
		goto A
	default:
		goto a
	case 68:
		goto B
	}
v:
	if c != 7 {
		goto C
	}
	bI = Fn2533(m, b)
	a = m.M
	if bI == 0 {
		goto a
	}
C:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a0 | e
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = bK | S
	af = *(*int32)(unsafe.Add(a, _consts[57]))
	if af == bJ {
		goto d
	}
	if c == 4 {
		goto d
	}
	if c == 67 {
		goto d
	}
	if c == 195 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(b) < uint32(bL) {
		goto D
	}
	bM = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*uint16)(unsafe.Add(a, uint32(bM+int32(uint32(b)>>3)&536870910))) = uint16(af)
j:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = 3
	ai = bP + o<<(uint(ah)%32) + p<<(uint(ah)%32)
	cD = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = cD | e
	bQ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(bQ+q))) = uint8(c)
	switch c + -4 {
	case 0, 6, 9, 10, 30, 31, 63:
		goto a
	case 1, 2, 3, 4, 5, 7, 8, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62:
		goto E
	default:
	}
	if c == 195 {
		goto a
	}
E:
	bR = 0
	aj = *(*int32)(unsafe.Add(a, _consts[59]))
	h = *(*int32)(unsafe.Add(a, _consts[58]))
	bS = *(*int32)(unsafe.Add(a, _consts[91]))
	if h != bS {
		ak = aj
		z = h
		goto F
	}
	if h != 0 {
		goto G
	}
	x = 4096
H:
	y = Fn906(m, aj, x<<3)
	a = m.M
	if y == 0 {
		goto I
	}
	bT = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = x
	*(*int32)(unsafe.Add(a, _consts[59])) = y
	bU = *(*int32)(unsafe.Add(a, _consts[58]))
	ak = y
	z = bU
F:
	*(*int32)(unsafe.Add(a, _consts[58])) = z + 1
	al = ak + z<<3
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(al))) = b
	return
b:
	goto x
w:
	if c == 6 {
		goto b
	}
	bl = 0
	T = *(*int32)(unsafe.Add(a, _consts[92]))
	if T == bl {
		goto b
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[93]))
	r = 4
	U = bm
	V = T
	s = bn
J:
	W = s + r
	bo = *(*int32)(unsafe.Add(a, uint32(W+-4)))
	if bo != b {
		t = V
		X = s
		goto K
	}
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	Fn964(m, bp)
	a = m.M
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[92]))
	bs = *(*int32)(unsafe.Add(a, _consts[93]))
	t = br
	X = bs
K:
	Y = U + 2
	if uint32(Y) < uint32(t) {
		r = r + 8
		U = Y
		V = t
		s = X
		goto J
	}
	goto b
y:
	if c != 7 {
		goto L
	}
	by = Fn2533(m, b)
	a = m.M
	if by == 0 {
		goto a
	}
L:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[53]))
	bB = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[53])) = bA | bB
	bC = Fn2547(m, b, c)
	a = m.M
	if bC == bz {
		goto a
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[8]))
	aa = 3
	ab = bE + o<<(uint(aa)%32) + p<<(uint(aa)%32)
	cC = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = cC | e
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(c)
	ac = *(*int32)(unsafe.Add(a, _consts[59]))
	g = *(*int32)(unsafe.Add(a, _consts[58]))
	bF = *(*int32)(unsafe.Add(a, _consts[91]))
	if g != bF {
		ad = ac
		w = g
		goto M
	}
	if g != 0 {
		goto N
	}
	u = 4096
O:
	v = Fn906(m, ac, u<<3)
	a = m.M
	if v == 0 {
		goto P
	}
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = u
	*(*int32)(unsafe.Add(a, _consts[59])) = v
	bH = *(*int32)(unsafe.Add(a, _consts[58]))
	ad = v
	w = bH
M:
	*(*int32)(unsafe.Add(a, _consts[58])) = w + 1
	ae = ad + w<<3
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ae))) = b
	return
P:
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	u = g << 1
	goto O
Q:
	ag = 16998816
	Fn965(m, ag, b)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn965(m, ag, bN)
	a = m.M
	goto j
d:
	goto j
D:
	if c == 6 {
		goto d
	}
	goto Q
I:
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	x = h << 1
	goto H
f:
	cd = 0
	j = *(*int32)(unsafe.Add(a, _consts[94]))
	if j == cd {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, _consts[95]))
	ay = j + -1
	L = base.I64_extend_i32_u(b)<<8 | base.I64_extend_i32_u(c&255) | int64(-9223372036854775807-1)
	a5 = 33
	a6 = (int64(uint64(L)>>(uint(a5)%64)) ^ L) * -49064778989728563
	az = ay & base.I32_wrap_i64(int64(uint64(a6)>>(uint(a5)%64))^a6)
	a7 = *(*int64)(unsafe.Add(a, uint32(ax+az<<3)))
	if a7 == 0 {
		goto g
	}
	a8 = a7
	aA = az
R:
	if a8 != L {
		goto S
	}
	D = 0
T:
	aM = D ^ 1
	ci = 0
	aN = *(*int32)(unsafe.Add(a, _consts[57]))
	if aN == ci {
		goto c
	}
	if c == 4 {
		goto c
	}
	if c == 67 {
		goto c
	}
	if c == 195 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(b) < uint32(cj) {
		goto U
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[56]))
	aO = cl + int32(uint32(b)>>3)&536870910
	if aM == ck {
		goto V
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	Fn964(m, cm)
	a = m.M
h:
	if D == 0 {
		goto a
	}
	cw = 0
	aW = *(*int32)(unsafe.Add(a, _consts[59]))
	k = *(*int32)(unsafe.Add(a, _consts[58]))
	cx = *(*int32)(unsafe.Add(a, _consts[91]))
	if k != cx {
		J = k
		aX = aW
		goto W
	}
	if k != 0 {
		goto X
	}
	H = 4096
Y:
	I = Fn906(m, aW, H<<3)
	a = m.M
	if I == 0 {
		goto z
	}
	cy = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = H
	*(*int32)(unsafe.Add(a, _consts[59])) = I
	cz = *(*int32)(unsafe.Add(a, _consts[58]))
	J = cz
	aX = I
W:
	*(*int32)(unsafe.Add(a, _consts[58])) = J + 1
	aY = aX + J<<3
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aY))) = b
	goto a
B:
	if 1 <= b {
		goto Z
	}
	i = 0
i:
	if i == 0 {
		goto a
	}
	goto f
A:
	bV = Fn2533(m, b)
	a = m.M
	if bV != 0 {
		goto f
	}
	goto a
Z:
	bW = 0
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	an = int32(uint32(b) >> 5)
	cE = *(*int64)(unsafe.Add(a, uint32(am+an&67108608+an&224)))
	if int64(uint64(cE)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto aa
	}
	bX = *(*int32)(unsafe.Add(a, _consts[96]))
	A = int32(uint32(b) >> 13)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX+A))))
	switch bY + -1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
		ao = bW
	}
ad:
	l = base.I64_extend_i32_u(ao)
k:
	if 16 <= l {
		goto ae
	}
	i = 0
	goto i
l:
	i = aw
	goto i
aa:
	b3 = 0
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(ap) <= uint32(b) {
		aw = b3
		goto l
	}
	l = base.I64_extend_i32_u(ap) - base.I64_extend_i32_u(b)
	goto k
ac:
	b1 = *(*int32)(unsafe.Add(a, _consts[97]))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+A*12)+8))
	ao = b2 << 13
	goto ad
ab:
	bZ = *(*int32)(unsafe.Add(a, _consts[97]))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+A*12))))
	l = base.I64_extend_i32_u(b0)
	goto k
ae:
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	B = b4 + b
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(aq) < uint32(ar) {
		goto af
	}
	as = ar
ag:
	a1 = base.I64_extend_i32_u(as) << 3
	d = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if d != b+16 {
		goto ah
	}
	i = base.B2i32(uint64(a1+16) <= uint64(l))
	goto i
af:
	as = aq
	goto ag
ah:
	b5 = base.B2i32(d < 1)
	if d < 1 {
		goto m
	}
	at = int32(uint32(d) >> 5)
	cF = *(*int64)(unsafe.Add(a, uint32(am+at&67108608+at&224)))
	if int64(uint64(cF)>>(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&1 == 0 {
		goto m
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[96]))
	C = int32(uint32(d) >> 13)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+C))))
	switch b8 + -1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
		au = b6
	}
ak:
	K = base.I64_extend_i32_u(au)
n:
	aw = base.B2i32(a1 <= K)
	goto l
m:
	a2 = -1
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(av) <= uint32(d) {
		goto al
	}
	a3 = base.I64_extend_i32_u(av) - base.I64_extend_i32_s(d)
am:
	if d < 1 {
		goto an
	}
	a4 = a3
ao:
	K = a4
	goto n
aj:
	cb = *(*int32)(unsafe.Add(a, _consts[97]))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+C*12)+8))
	au = cc << 13
	goto ak
ai:
	b9 = *(*int32)(unsafe.Add(a, _consts[97]))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9+C*12))))
	K = base.I64_extend_i32_u(ca)
	goto n
al:
	a3 = a2
	goto am
an:
	a4 = a2
	goto ao
g:
	ce = *(*int32)(unsafe.Add(a, _consts[98]))
	if ce<<1 < j {
		aC = j
		goto ap
	}
	Fn2538(m)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, _consts[94]))
	aC = cf
ap:
	aD = *(*int32)(unsafe.Add(a, _consts[95]))
	aE = aC + -1
	N = base.I64_extend_i32_u(b)<<8 | base.I64_extend_i32_u(c&255) | int64(-9223372036854775807-1)
	ba = 33
	bb = (int64(uint64(N)>>(uint(ba)%64)) ^ N) * -49064778989728563
	aF = aE & base.I32_wrap_i64(int64(uint64(bb)>>(uint(ba)%64))^bb)
	aG = aD + aF<<3
	cG = *(*int64)(unsafe.Add(a, uint32(aG)))
	if cG == 0 {
		aK = aG
		goto aq
	}
	aH = aF
ar:
	aI = (aH + 1) & aE
	aJ = aD + aI<<3
	cH = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if cH != 0 {
		aH = aI
		goto ar
	}
	aK = aJ
aq:
	*(*int64)(unsafe.Add(a, uint32(aK))) = N
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[98]))
	aL = 1
	*(*int32)(unsafe.Add(a, _consts[98])) = ch + aL
	D = aL
	goto T
S:
	aB = (aA + 1) & ay
	a9 = *(*int64)(unsafe.Add(a, uint32(ax+aB<<3)))
	if a9 != 0 {
		a8 = a9
		aA = aB
		goto R
	}
	goto g
as:
	aV = 16998816
	Fn965(m, aV, b)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn965(m, aV, cv)
	a = m.M
	goto h
c:
	goto h
U:
	if c == 6 {
		goto c
	}
	if aM == 0 {
		goto as
	}
	cn = 0
	aP = *(*int32)(unsafe.Add(a, _consts[92]))
	if aP == cn {
		goto c
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[93]))
	E = 4
	aQ = co
	aR = aP
	F = cp
at:
	aS = F + E
	cq = *(*int32)(unsafe.Add(a, uint32(aS+-4)))
	if cq != b {
		G = aR
		aT = F
		goto au
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aS)))
	Fn964(m, cr)
	a = m.M
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[92]))
	cu = *(*int32)(unsafe.Add(a, _consts[93]))
	G = ct
	aT = cu
au:
	aU = aQ + 2
	if uint32(aU) < uint32(G) {
		E = E + 8
		aQ = aU
		aR = G
		F = aT
		goto at
	}
	goto c
V:
	*(*uint16)(unsafe.Add(a, uint32(aO))) = uint16(aN)
	goto h
X:
	H = k << 1
	goto Y
}
func Fn2523(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, al, bm, bn, am, an, bo, bp, x, g, y, z, bq, br, A int32
	var B, ao, h, e, bs, bt, ap, aq, bu, bv, ar, as, at, O, bw, bx int32
	var i, au, C, av, aw, ax, j, f, by, ay, az, D, bz, k, bA, aA int32
	var E, P, bB, Q, aB, aC, R, aD, aE, aF, bC, bD, aG, F, bE, S int32
	var bF, T, bG, U, aH, aI, aJ, V, aK, bH, bI, bJ, aL, l, n, o int32
	var p, bK, bL, bM, aM, bN, bO, aN, G, bP, q, bQ, aO, H, W, bR int32
	var X, aP, aQ, Y, aR, aS, aT, bS, bT, aU, I, bU, Z, bV, aa, bW int32
	var ab, aV, aW, aX, bX, bY, bZ, J, K, aY, ac, c, aZ, b0, a0, r int32
	var ad, a1, b1, s, b2, a2, a3, a4, t, L, a5, b3, u, a6, b4, ae int32
	var b5, v, a7, b6, a8, a9, ba, b7, b8, bb, w, b9, ca, cb, af, ag int32
	var cc, cd, bc, bd, ce, cf, be, N, cg, ah, ch, ai, ci, aj, bf, bg int32
	var bh int32
	var cj, bi, ck, cl, ak, bj, cm, bk, cn, co, bl int64
	_, _, _, _, _, _ = by, bD, bH, bT, bX, cf
	b = l0
	d = b * 12
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	if al == 0 {
		goto f
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[97]))
	am = int32(uint32(al+-1) >> 13)
	an = bn + am*12
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	if bo&8 == bm {
		x = am
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(an)+8))
	x = bp & 524287
g:
	g = b * 12
	if 23 < uint32(b+-32) {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	if uint32(z) <= uint32(y) {
		j = y
		f = z
		goto a
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[2]))))
	br = *(*int32)(unsafe.Add(a, _consts[8]))
	A = y
i:
	B = br + int32(uint32(A)>>5)&134217696
	cj = *(*int64)(unsafe.Add(a, uint32(B)))
	bi = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(A)>>4))) % 64)
	*(*int64)(unsafe.Add(a, uint32(B))) = cj | bi
	ck = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = ck | bi
	ao = A + bq
	if uint32(ao) < uint32(z) {
		A = ao
		goto i
	}
	j = y
	f = z
a:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99]))) = f
	by = 0
	co = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, _consts[72])) = co + base.I64_extend_i32_u(f-j)
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99]))) = ay
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[3]))) = 0
	az = 1
	D = x << 13
	bz = *(*int32)(unsafe.Add(a, _consts[97]))
	k = bz + x*12
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	aA = b << (uint(az) % 32)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+uint32(_consts[100]))))
	P = Fn2521(m, D, b, bA, E, ay)
	a = m.M
	if uint32(P) < uint32(E) {
		goto j
	}
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(E)
	aJ = 0
k:
	if aJ != 0 {
		goto c
	}
f:
	V = b << 2
	aK = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[101])))
	if aK == 0 {
		goto l
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[96]))
	bJ = *(*int32)(unsafe.Add(a, _consts[97]))
	aL = aK
	l = bI
	n = bJ
m:
	o = aL + -1
	p = n + o*12
	bK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[101]))) = bK
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l+o))))
	if bL != 1 {
		J = l
		K = n
		goto b
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	if bM != b&255 {
		J = l
		K = n
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if aM&4 == 0 {
		J = l
		K = n
		goto b
	}
	bN = aM & 251
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(bN)
	bO = 0
	aN = 1
	G = o << 13
	bP = *(*int32)(unsafe.Add(a, _consts[97]))
	q = bP + o*12
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	aO = b << (uint(aN) % 32)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+uint32(_consts[100]))))
	W = Fn2521(m, G, b, bQ, H, bO)
	a = m.M
	if uint32(W) < uint32(H) {
		goto n
	}
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(H)
	aX = 0
o:
	if aX != 0 {
		goto c
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[96]))
	bZ = *(*int32)(unsafe.Add(a, _consts[97]))
	J = bY
	K = bZ
b:
	aY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[101])))
	if aY != 0 {
		aL = aY
		l = J
		n = K
		goto m
	}
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))))
	c = Fn2510(m, ac)
	a = m.M
	if c != 0 {
		goto p
	}
	return 0
q:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return bh
c:
	bh = 1
	goto d
h:
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	if uint32(h) <= uint32(e) {
		j = e
		f = h
		goto a
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[97]))
	ap = int32(uint32(e) >> 13)
	aq = bt + ap*12
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	if bu&8 == bs {
		ar = ap
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = bv
r:
	as = 4
	at = int32(uint32(e) >> (uint(as) % 32))
	O = int32(uint32(h) >> (uint(as) % 32))
	if uint32(O) <= uint32(at) {
		j = e
		f = h
		goto a
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[103]))))
	bx = *(*int32)(unsafe.Add(a, _consts[8]))
	i = at
s:
	au = int32(uint32(i) >> 1)
	C = bx + au&2147483392 + au&224
	cl = *(*int64)(unsafe.Add(a, uint32(C)))
	ak = -1
	av = i & -64
	aw = O - av
	if uint32(aw) < 64 {
		goto t
	}
	bj = ak
u:
	cm = *(*int64)(unsafe.Add(a, uint32(bw<<3+16985264+int32(uint32(i-ar<<9&268434944)>>3)&536870904)))
	bk = bj & (int64(-1) << (uint(base.I64_extend_i32_u(i)) % 64)) & cm
	*(*int64)(unsafe.Add(a, uint32(C))) = cl | bk
	cn = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cn | bk
	ax = av + 64
	if uint32(ax) < uint32(O) {
		i = ax
		goto s
	}
	j = e
	f = h
	goto a
t:
	bj = ak<<(uint(base.I64_extend_i32_u(aw))%64) ^ ak
	goto u
j:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+uint32(_consts[2]))))
	Q = 4
	aB = 1
	aC = Fn2521(m, D, b, P+int32(uint32(bB)>>(uint(Q)%32)), E, aB)
	a = m.M
	R = b * 12
	aD = P<<(uint(Q)%32) + D
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[99]))) = aD
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3]))) = aD
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))) = aC<<(uint(Q)%32) + D
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if aE&aB != 0 {
		aI = az
		goto v
	}
	aF = 1
	bC = aE | aF
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(bC)
	bD = 0
	aG = *(*int32)(unsafe.Add(a, _consts[104]))
	F = *(*int32)(unsafe.Add(a, _consts[105]))
	bE = *(*int32)(unsafe.Add(a, _consts[106]))
	if F != bE {
		U = F
		aH = aG
		goto w
	}
	if F != 0 {
		goto x
	}
	S = 64
y:
	*(*int32)(unsafe.Add(a, _consts[106])) = S
	bF = 0
	T = Fn906(m, aG, S<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[104])) = T
	if T == bF {
		goto z
	}
	bG = *(*int32)(unsafe.Add(a, _consts[105]))
	U = bG
	aH = T
w:
	*(*int32)(unsafe.Add(a, _consts[105])) = U + 1
	*(*int32)(unsafe.Add(a, uint32(aH+U<<2))) = x
	aI = aF
v:
	aJ = aI
	goto k
z:
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	S = F << 1
	goto y
n:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+uint32(_consts[2]))))
	X = 4
	aP = 1
	aQ = Fn2521(m, G, b, W+int32(uint32(bR)>>(uint(X)%32)), H, aP)
	a = m.M
	Y = b * 12
	aR = W<<(uint(X)%32) + G
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[99]))) = aR
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3]))) = aR
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4]))) = aQ<<(uint(X)%32) + G
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if aS&aP != 0 {
		aW = aN
		goto A
	}
	aT = 1
	bS = aS | aT
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(bS)
	bT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[104]))
	I = *(*int32)(unsafe.Add(a, _consts[105]))
	bU = *(*int32)(unsafe.Add(a, _consts[106]))
	if I != bU {
		ab = I
		aV = aU
		goto B
	}
	if I != 0 {
		goto C
	}
	Z = 64
D:
	*(*int32)(unsafe.Add(a, _consts[106])) = Z
	bV = 0
	aa = Fn906(m, aU, Z<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[104])) = aa
	if aa == bV {
		goto E
	}
	bW = *(*int32)(unsafe.Add(a, _consts[105]))
	ab = bW
	aV = aa
B:
	*(*int32)(unsafe.Add(a, _consts[105])) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(aV+ab<<2))) = o
	aW = aT
A:
	aX = aW
	goto o
E:
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Z = I << 1
	goto D
p:
	aZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[97]))
	a0 = c * 12
	r = b0 + a0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aZ
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(aZ)
	ad = 1
	a1 = b << (uint(ad) % 32)
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+uint32(_consts[100]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(b1)
	s = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(s)
	b2 = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*uint8)(unsafe.Add(a, uint32(b2+c))) = uint8(ad)
	bl = int64(1) << (uint(base.I64_extend_i32_u(b)) % 64)
	if bl&8795536274439424 == 0 {
		goto e
	}
	if bl&63263295787953919 != 0 {
		ba = ad
		goto F
	}
	a2 = 2
	if uint32(a2) < uint32(ac) {
		goto G
	}
	a3 = a2
H:
	a4 = a3 + -1
	t = 0
	L = c * 12
I:
	a5 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[97]))
	u = b3 + L
	*(*int32)(unsafe.Add(a, uint32(u+20))) = c
	*(*uint16)(unsafe.Add(a, uint32(u+16))) = uint16(a5)
	*(*uint8)(unsafe.Add(a, uint32(u+15))) = uint8(b)
	a6 = 8
	*(*uint8)(unsafe.Add(a, uint32(u+14))) = uint8(a6)
	*(*uint16)(unsafe.Add(a, uint32(u+12))) = uint16(s)
	b4 = *(*int32)(unsafe.Add(a, _consts[96]))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(b4+c+t+ae))) = uint8(ae)
	b5 = *(*int32)(unsafe.Add(a, _consts[97]))
	v = b5 + L
	*(*int32)(unsafe.Add(a, uint32(v+32))) = c
	*(*uint16)(unsafe.Add(a, uint32(v+28))) = uint16(a5)
	*(*uint8)(unsafe.Add(a, uint32(v+27))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(v+26))) = uint8(a6)
	a7 = 24
	*(*uint16)(unsafe.Add(a, uint32(v+a7))) = uint16(s)
	b6 = *(*int32)(unsafe.Add(a, _consts[96]))
	a8 = 2
	*(*uint8)(unsafe.Add(a, uint32(b6+c+t+a8))) = uint8(ae)
	a9 = t + a8
	if a4&-2 != a9 {
		t = a9
		L = L + a7
		goto I
	}
	if a4&1 == 0 {
		goto e
	}
	ba = t + 3
F:
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[97]))
	bb = ba + c
	w = b8 + bb*12
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(b7)
	*(*uint8)(unsafe.Add(a, uint32(w)+3)) = uint8(b)
	b9 = 8
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(b9)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(s)
	ca = *(*int32)(unsafe.Add(a, _consts[96]))
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(ca+bb))) = uint8(cb)
e:
	af = c << 13
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99]))) = af
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3]))) = af
	ag = 1
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(ag)%32))+uint32(_consts[107]))))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))) = cc*s + af
	cd = *(*int32)(unsafe.Add(a, _consts[97]))
	bc = cd + a0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+2)))
	if bd&ag != 0 {
		bh = ag
		goto d
	}
	ce = bd | 1
	*(*uint8)(unsafe.Add(a, uint32(bc)+2)) = uint8(ce)
	cf = 0
	be = *(*int32)(unsafe.Add(a, _consts[104]))
	N = *(*int32)(unsafe.Add(a, _consts[105]))
	cg = *(*int32)(unsafe.Add(a, _consts[106]))
	if N != cg {
		aj = N
		bf = be
		goto J
	}
	if N != 0 {
		goto K
	}
	ah = 64
L:
	*(*int32)(unsafe.Add(a, _consts[106])) = ah
	ch = 0
	ai = Fn906(m, be, ah<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[104])) = ai
	if ai == ch {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, _consts[105]))
	aj = ci
	bf = ai
J:
	bg = 1
	*(*int32)(unsafe.Add(a, _consts[105])) = aj + bg
	*(*int32)(unsafe.Add(a, uint32(bf+aj<<2))) = c
	return bg
G:
	a3 = ac
	goto H
K:
	ah = N << 1
	goto L
}
func Fn2554(m *base.Module, l0 int32) int32 {
	a := m.M
	var bu, b, bv, ad, ae, af, u, bw, bx, ag, by, bz, D, bA, bB, bC int32
	var E, bD, bE, ah, bF, bG, bH, bI, bJ, ai, k, bK, bL, aj, l, F int32
	var bM, G, n, H, ak, v, w, al, bN, bO, I, am, o, x, J, bP int32
	var an, K, ao, p, y, ap, bQ, L, q, N, f, bR, aq, ar, as, at int32
	var au, av, aw, ax, bS, O, ay, bT, bU, c, P, Q, g, bV, az, aA int32
	var aB, aC, aD, aE, aF, aG, bW, R, aH, bX, bY, h, S, aI, aJ, bZ int32
	var T, b0, z, b1, aK, b2, b3, b4, A, b5, b6, b7, b8, b9, aL, aM int32
	var i, ca, aN, aO, aP, aQ, aR, aS, aT, aU, cb, U, aV, cc, cd, j int32
	var V, aW, r, B, aX, aY, ce, aZ, cf, a0, cg, ch, a1, ci, a2, a3 int32
	var cj, W int32
	var ck, s, cl, cm, a4, cn, d, co, a5, a6, X, a7, a8, a9, ba, bb int64
	var cp, bc, cq, cr, Y, bd, be, bf, bg, bh, cs, bi, ct, cu, bj, cv int64
	var cw, cx, Z, bk, bl, bm, bn, bo, cy, bp, cz, cA int64
	var bq, cB, br, e, C, aa, t, bs, ab, ac, bt, cC, cD float64
	_, _ = ce, ci
	bu = m.G0
	b = bu - 64
	m.G0 = b
	if l0 < 1 {
		goto i
	}
	bv = 0
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	ae = int32(uint32(l0) >> 5)
	ck = *(*int64)(unsafe.Add(a, uint32(ad+ae&67108608+ae&224)))
	af = int32(uint32(l0) >> 4)
	s = int64(1) << (uint(base.I64_extend_i32_u(af)) % 64)
	if ck&s == 0 {
		W = bv
		goto e
	}
	u = ad + int32(uint32(l0)>>8)&8388604<<3
	cl = *(*int64)(unsafe.Add(a, uint32(u)))
	if cl&s == 0 {
		goto f
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[52]))
	if bx == bw {
		goto y
	}
	cm = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if cm&s == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 1
y:
	a4 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if a4&s != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = a4 | s
f:
	ag = 0
	by = *(*int32)(unsafe.Add(a, _consts[6]))
	if by == ag {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, _consts[96]))
	D = int32(uint32(l0) >> 13)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz+D))))
	switch bA + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
d:
	bJ = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(ai+l0)))
	bK = *(*int32)(unsafe.Add(a, _consts[52]))
	if bK == bJ {
		w = ag
		goto B
	}
	bL = 0
	aj = *(*int32)(unsafe.Add(a, _consts[108]))
	if uint32(k) < uint32(aj) {
		goto C
	}
	l = aj
D:
	if uint32(k) < uint32(l) {
		goto E
	}
	F = k
F:
	bM = *(*int32)(unsafe.Add(a, _consts[8]))
	G = l0 + l<<4 + ai + 16
	n = l
G:
	if F != n {
		goto H
	}
	v = F
j:
	*(*int32)(unsafe.Add(a, _consts[108])) = v
	w = v
B:
	if uint32(k) <= uint32(w) {
		goto i
	}
	al = 0
I:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	I = l0 + w<<4 + 16
	am = k - w
	o = bN
	x = bO
J:
	J = x + I
	d = *(*int64)(unsafe.Add(a, uint32(J+-8)))
	if 18444492273895866367 < uint64(d) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	bq = base.F64_reinterpret_i64(d)
	p = bP
	y = 1
	C = bq
	aa = bq
k:
	ap = base.I32_trunc_sat_f64_s(aa)
	if ap < 1 {
		L = p
		q = y
		t = C
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(ap) < uint32(bQ) {
		Q = p
		goto L
	}
	L = p
	q = y
	t = C
l:
	N = 1
	if uint32(q) < 3 {
		c = N
		goto a
	}
	if q != 4 {
		bs = t
		goto M
	}
	if base.F64_lt(t, float64(2.251799813685248e+15)) != 0 {
		c = N
		goto a
	}
	bs = base.F64_add(t, float64(-2.251799813685248e+15))
M:
	f = base.I32_trunc_sat_f64_s(bs)
	if f == 0 {
		c = N
		goto a
	}
	if f < 1 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(bR) <= uint32(f) {
		goto m
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[94]))
	if ar == aq {
		c = aq
		goto a
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[95]))
	au = ar + -1
	X = base.I64_extend_i32_u(f)<<8 | base.I64_extend_i32_u(q&255) | int64(-9223372036854775807-1)
	a7 = 33
	a8 = (int64(uint64(X)>>(uint(a7)%64)) ^ X) * -49064778989728563
	av = au & base.I32_wrap_i64(int64(uint64(a8)>>(uint(a7)%64))^a8)
	a9 = *(*int64)(unsafe.Add(a, uint32(at+av<<3)))
	if a9 == 0 {
		c = as
		goto a
	}
	aw = av
	ba = a9
N:
	if ba != X {
		goto O
	}
	P = 1
n:
	if P == 0 {
		r = o
		B = x
		goto g
	}
	Q = L
L:
	if Q == 0 {
		r = o
		B = x
		goto g
	}
	ab = base.F64_convert_i32_u(Q)
	g = base.I32_trunc_sat_f64_s(ab)
	if g == 0 {
		h = 1
		goto b
	}
	if g < 1 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(bV) <= uint32(g) {
		goto o
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[94]))
	if aA == az {
		h = az
		goto b
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[95]))
	aD = aA + -1
	Y = base.I64_extend_i32_u(g)<<8 | base.I64_extend_i32_u(int32(7)) | int64(-9223372036854775807-1)
	bd = 33
	be = (int64(uint64(Y)>>(uint(bd)%64)) ^ Y) * -49064778989728563
	aE = aD & base.I32_wrap_i64(int64(uint64(be)>>(uint(bd)%64))^be)
	bf = *(*int64)(unsafe.Add(a, uint32(aC+aE<<3)))
	if bf == 0 {
		h = aB
		goto b
	}
	aF = aE
	bg = bf
P:
	if bg != Y {
		goto Q
	}
	S = 1
p:
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = ab
	bj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	cv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = cx
	aI = b + 16
	aJ = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[57]))
	T = *(*int32)(unsafe.Add(a, _consts[56]))
	if T == aJ {
		goto h
	}
	ac = *(*float64)(unsafe.Add(a, uint32(aI)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if b0 != 4 {
		bt = ac
		goto R
	}
	if base.F64_lt(ac, float64(2.251799813685248e+15)) != 0 {
		z = 0
		goto S
	}
	bt = base.F64_add(ac, float64(-2.251799813685248e+15))
R:
	z = base.I32_trunc_sat_f64_s(bt)
S:
	b1 = 0
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(z) < uint32(aK) {
		A = b1
		goto q
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(b3) <= uint32(z) {
		A = b2
		goto q
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(T+int32(uint32(z)>>3)&536870910))))
	A = b4
q:
	*(*int32)(unsafe.Add(a, _consts[57])) = A
	if uint32(aJ) < uint32(aK) {
		goto h
	}
	if A != 0 {
		goto h
	}
	b5 = 0
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(T+b5))))
	*(*int32)(unsafe.Add(a, _consts[57])) = b6
h:
	cC = *(*float64)(unsafe.Add(a, uint32(b)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2516(m, cC, b7)
	a = m.M
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[56]))
	if b9 == b8 {
		goto T
	}
	Fn2552(m)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, _consts[57])) = bZ
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	if S != 0 {
		r = o
		B = aL
		goto g
	}
	aM = 1
	i = base.I32_trunc_sat_f64_s(ab)
	if i == 0 {
		j = aM
		goto c
	}
	if i < 1 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(ca) <= uint32(i) {
		goto r
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[94]))
	if aO == aN {
		j = aN
		goto c
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[95]))
	aR = aO + -1
	Z = base.I64_extend_i32_u(i)<<8 | base.I64_extend_i32_u(int32(7)) | int64(-9223372036854775807-1)
	bk = 33
	bl = (int64(uint64(Z)>>(uint(bk)%64)) ^ Z) * -49064778989728563
	aS = aR & base.I32_wrap_i64(int64(uint64(bl)>>(uint(bk)%64))^bl)
	bm = *(*int64)(unsafe.Add(a, uint32(aQ+aS<<3)))
	if bm == 0 {
		j = aP
		goto c
	}
	aT = aS
	bn = bm
U:
	if bn != Z {
		goto V
	}
	V = 1
s:
	if V != 0 {
		goto W
	}
	aW = o
X:
	r = aW
	B = aL
g:
	aX = am + -1
	if aX != 0 {
		I = I + 16
		am = aX
		o = r
		x = B
		goto J
	}
	if r == 0 {
		W = al
		goto e
	}
t:
	aY = *(*int32)(unsafe.Add(a, _consts[58]))
	if aY < 1 {
		goto Y
	}
	ce = 0
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, _consts[58])) = aZ
	cf = *(*int32)(unsafe.Add(a, _consts[59]))
	a0 = cf + aZ<<3
	cg = *(*int32)(unsafe.Add(a, uint32(a0)))
	ch = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Fn2515(m, cg, ch)
	a = m.M
	goto t
e:
	m.G0 = b + 64
	return W
i:
	W = 0
	goto e
u:
	bH = *(*int32)(unsafe.Add(a, _consts[5]))
	bI = 252
	*(*uint8)(unsafe.Add(a, uint32(bH+af))) = uint8(bI)
	goto d
A:
	if l0&8191 != 0 {
		goto d
	}
	goto u
z:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[97]))
	E = bC + D*12
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if bD&8 == bB {
		ah = D
		goto Z
	}
	bE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ah = bE
Z:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	bG = base.I32_rem_u_s(l0-ah<<13, bF)
	if bG == 0 {
		goto u
	}
	goto d
C:
	l = bL
	goto D
E:
	F = l
	goto F
aa:
	v = n
	goto j
H:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H < 1 {
		v = n
		goto j
	}
	ak = int32(uint32(H) >> 5)
	cn = *(*int64)(unsafe.Add(a, uint32(bM+ak&67108608+ak&224)+16))
	if int64(uint64(cn)>>(uint(base.I64_extend_i32_u(int32(uint32(H)>>4)))%64))&1 == 0 {
		G = G + 16
		n = n + 1
		goto G
	}
	goto aa
K:
	if d&4398046511104 == 0 {
		goto ab
	}
	an = b + 48
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	co = *(*int64)(unsafe.Add(a, uint32(b)+56))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+48))
	a6 = co
	e = cB
ac:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	ao = base.I32_wrap_i64(a6)
	if ao == 4 {
		goto ad
	}
	p = K
	y = ao
	C = e
	aa = e
	goto k
ab:
	a5 = int64(uint64(d)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	br = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = br
	a6 = a5
	e = br
	goto ac
ad:
	if base.F64_lt(e, float64(2.251799813685248e+15)) != 0 {
		L = K
		q = 4
		t = e
		goto l
	}
	p = K
	y = 4
	C = e
	aa = base.F64_add(e, float64(-2.251799813685248e+15))
	goto k
a:
	P = c
	goto n
m:
	bS = *(*int32)(unsafe.Add(a, _consts[8]))
	O = bS + int32(uint32(f)>>5)&134217696
	cp = *(*int64)(unsafe.Add(a, uint32(O)))
	ay = int32(uint32(f) >> 4)
	bc = int64(1) << (uint(base.I64_extend_i32_u(ay)) % 64)
	if cp&bc == 0 {
		c = 0
		goto a
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[52]))
	if bU == bT {
		goto v
	}
	cq = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if base.B2i32(cq&bc == 0) == 0 {
		goto v
	}
	P = 1
	goto n
O:
	ax = (aw + 1) & au
	bb = *(*int64)(unsafe.Add(a, uint32(at+ax<<3)))
	if base.B2i32(bb == 0) == 0 {
		aw = ax
		ba = bb
		goto N
	}
	c = as
	goto a
v:
	cr = *(*int64)(unsafe.Add(a, uint32(O)+8))
	c = base.I32_wrap_i64(int64(uint64(cr)>>(uint(base.I64_extend_i32_u(ay&63))%64))) & 1
	goto a
b:
	S = h
	goto p
o:
	bW = *(*int32)(unsafe.Add(a, _consts[8]))
	R = bW + int32(uint32(g)>>5)&134217696
	cs = *(*int64)(unsafe.Add(a, uint32(R)))
	aH = int32(uint32(g) >> 4)
	bi = int64(1) << (uint(base.I64_extend_i32_u(aH)) % 64)
	if cs&bi == 0 {
		h = 0
		goto b
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[52]))
	if bY == bX {
		goto w
	}
	ct = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if base.B2i32(ct&bi == 0) == 0 {
		goto w
	}
	S = 1
	goto p
Q:
	aG = (aF + 1) & aD
	bh = *(*int64)(unsafe.Add(a, uint32(aC+aG<<3)))
	if base.B2i32(bh == 0) == 0 {
		aF = aG
		bg = bh
		goto P
	}
	h = aB
	goto b
w:
	cu = *(*int64)(unsafe.Add(a, uint32(R)+8))
	h = base.I32_wrap_i64(int64(uint64(cu)>>(uint(base.I64_extend_i32_u(aH&63))%64))) & 1
	goto b
c:
	V = j
	goto s
r:
	cb = *(*int32)(unsafe.Add(a, _consts[8]))
	U = cb + int32(uint32(i)>>5)&134217696
	cy = *(*int64)(unsafe.Add(a, uint32(U)))
	aV = int32(uint32(i) >> 4)
	bp = int64(1) << (uint(base.I64_extend_i32_u(aV)) % 64)
	if cy&bp == 0 {
		j = 0
		goto c
	}
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[52]))
	if cd == cc {
		goto x
	}
	cz = *(*int64)(unsafe.Add(a, uint32(U)+16))
	if base.B2i32(cz&bp == 0) == 0 {
		goto x
	}
	V = 1
	goto s
V:
	aU = (aT + 1) & aR
	bo = *(*int64)(unsafe.Add(a, uint32(aQ+aU<<3)))
	if base.B2i32(bo == 0) == 0 {
		aT = aU
		bn = bo
		goto U
	}
	j = aP
	goto c
x:
	cA = *(*int64)(unsafe.Add(a, uint32(U)+8))
	j = base.I32_wrap_i64(int64(uint64(cA)>>(uint(base.I64_extend_i32_u(aV&63))%64))) & 1
	goto c
W:
	aW = aM
	goto X
Y:
	a1 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a1 == 0 {
		al = 1
		goto I
	}
	ci = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = a1 + -1
	a2 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = (a2 + 1) & 15
	a3 = a2 << 4
	cD = *(*float64)(unsafe.Add(a, uint32(a3)+uint32(_consts[62])))
	cj = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[63])))
	Fn2516(m, cD, cj)
	a = m.M
	goto t
}
func Fn2561(m *base.Module) int32 {
	a := m.M
	var bo, bp, b, ai, aj, u, B, P, bq, q, Q, ak, C, D, R, S int32
	var T, U, al, am, k, d, E, br, bs, f, l, an, V, ao, ap, n int32
	var e, F, bt, bu, g, o, v, aq, bv, ar, as, G, at, w, W, x int32
	var au, X, bw, av, aw, ax, ay, az, bx, by, aA, aB, r, Y, s, bz int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, bA, Z, aK, bB, bC, h, aa, aL int32
	var aM, bD, bE, ab, bF, H, bG, aN, bH, bI, bJ, I, bK, bL, bM, bN int32
	var aO, J, t, bO, aP, aQ, aR, aS, aT, aU, aV, aW, bP, ac, aX, bQ int32
	var bR, i, ad, aY, y, K, aZ, a0, bS, z, A, a1, a2 int32
	var bT, bU, L, bV, a3, bW, N, bX, a4, c, bY, bZ, p, a5, b0, a6 int64
	var ae, af, a7, a8, a9, ba, bb, b1, bc, b2, b3, b4, b5, b6, b7, ag int64
	var bd, be, bf, bg, bh, b8, bi, b9, ca int64
	var O, bj, cb, bk, j, bl, ah, bm, cc, bn float64
	_ = bw
	bo = 0
	bp = m.G0
	b = bp - 96
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, _consts[43]))
	if ai < 1 {
		a2 = bo
		goto s
	}
	aj = 0
	u = aj
	B = ai
	P = aj
t:
	bq = *(*int32)(unsafe.Add(a, _consts[44]))
	q = *(*int32)(unsafe.Add(a, uint32(bq+P<<2)))
	if q < 1 {
		z = u
		A = B
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	ak = int32(uint32(q) >> 5)
	bT = *(*int64)(unsafe.Add(a, uint32(Q+ak&67108608+ak&224)))
	if int64(uint64(bT)>>(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&1 == 0 {
		z = u
		A = B
		goto e
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	R = D + q
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	T = *(*int32)(unsafe.Add(a, uint32(R)))
	if T == C {
		f = C
		l = C
		goto c
	}
	U = D + T
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	am = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(al) < uint32(am) {
		goto u
	}
	k = am
v:
	d = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if d == T+16 {
		f = k
		l = d
		goto c
	}
	if d < 1 {
		f = k
		l = d
		goto c
	}
	E = Q + int32(uint32(d)>>5)&67108832
	bU = *(*int64)(unsafe.Add(a, uint32(E)))
	L = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(d)>>4))) % 64)
	if bU&L == 0 {
		f = k
		l = d
		goto c
	}
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[52]))
	if bs == br {
		goto w
	}
	bV = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if bV&L == 0 {
		f = k
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 1
w:
	a3 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if a3&L != 0 {
		f = k
		l = d
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = a3 | L
	f = k
	l = d
c:
	an = 0
	if S == an {
		g = C
		o = an
		goto d
	}
	V = D + S
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	ap = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(ao) < uint32(ap) {
		goto x
	}
	n = ap
y:
	e = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if e == S+16 {
		g = n
		o = e
		goto d
	}
	if e < 1 {
		g = n
		o = e
		goto d
	}
	F = Q + int32(uint32(e)>>5)&67108832
	bW = *(*int64)(unsafe.Add(a, uint32(F)))
	N = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(e)>>4))) % 64)
	if bW&N == 0 {
		g = n
		o = e
		goto d
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[52]))
	if bu == bt {
		goto z
	}
	bX = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if bX&N == 0 {
		g = n
		o = e
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 1
z:
	a4 = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if a4&N != 0 {
		g = n
		o = e
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = a4 | N
	g = n
	o = e
d:
	if uint32(f) < uint32(g) {
		goto A
	}
	v = g
B:
	aq = 0
	bv = *(*int32)(unsafe.Add(a, _consts[52]))
	if bv == aq {
		G = aq
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if uint32(ar) < uint32(v) {
		goto D
	}
	as = v
E:
	G = as
C:
	if uint32(v) <= uint32(G) {
		z = u
		A = B
		goto e
	}
	at = G << 3
	w = u
	W = l + at
	x = D
	au = v - G
	X = o + at
F:
	c = *(*int64)(unsafe.Add(a, uint32(x+W)))
	if c == -1 {
		y = w
		K = x
		goto f
	}
	bw = base.B2i32(18444492273895866367 < uint64(c))
	if 18444492273895866367 < uint64(c) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
h:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	aw = b + 32
	O = *(*float64)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if ax != 4 {
		bj = O
		goto H
	}
	if base.F64_lt(O, float64(2.251799813685248e+15)) != 0 {
		goto i
	}
	bj = base.F64_add(O, float64(-2.251799813685248e+15))
H:
	ay = 1
	az = base.I32_trunc_sat_f64_s(bj)
	if az < ay {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(az) < uint32(bx) {
		aA = ay
		goto I
	}
i:
	by = Fn2540(m, O, ax)
	a = m.M
	aA = by
I:
	if aA == 0 {
		y = w
		K = x
		goto f
	}
	p = *(*int64)(unsafe.Add(a, uint32(x+X)))
	if 18444492273895866367 < uint64(p) {
		goto J
	}
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	ae = a5
	j = base.F64_reinterpret_i64(p)
j:
	r = base.I32_wrap_i64(ae)
	Y = 1
	if uint32(r) < 3 {
		h = Y
		goto a
	}
	if r != 4 {
		bl = j
		goto K
	}
	if base.F64_lt(j, float64(2.251799813685248e+15)) != 0 {
		h = Y
		goto a
	}
	bl = base.F64_add(j, float64(-2.251799813685248e+15))
K:
	s = base.I32_trunc_sat_f64_s(bl)
	if s == 0 {
		h = Y
		goto a
	}
	if s < 1 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(bz) <= uint32(s) {
		goto k
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[94]))
	if aD == aC {
		h = aC
		goto a
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[95]))
	aG = aD + -1
	af = base.I64_extend_i32_u(s)<<8 | base.I64_extend_i32_u(r&255) | int64(-9223372036854775807-1)
	a7 = 33
	a8 = (int64(uint64(af)>>(uint(a7)%64)) ^ af) * -49064778989728563
	aH = aG & base.I32_wrap_i64(int64(uint64(a8)>>(uint(a7)%64))^a8)
	a9 = *(*int64)(unsafe.Add(a, uint32(aF+aH<<3)))
	if a9 == 0 {
		h = aE
		goto a
	}
	aI = aH
	ba = a9
L:
	if ba != af {
		goto M
	}
	aa = 1
l:
	if 18444492273895866367 < uint64(c) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
m:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	aM = b + 16
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[57]))
	ab = *(*int32)(unsafe.Add(a, _consts[56]))
	if ab == bD {
		goto g
	}
	ah = *(*float64)(unsafe.Add(a, uint32(aM)))
	bF = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if bF != 4 {
		bm = ah
		goto O
	}
	if base.F64_lt(ah, float64(2.251799813685248e+15)) != 0 {
		H = 0
		goto P
	}
	bm = base.F64_add(ah, float64(-2.251799813685248e+15))
O:
	H = base.I32_trunc_sat_f64_s(bm)
P:
	bG = 0
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(H) < uint32(aN) {
		I = bG
		goto n
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(bI) <= uint32(H) {
		I = bH
		goto n
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(ab+int32(uint32(H)>>3)&536870910))))
	I = bJ
n:
	*(*int32)(unsafe.Add(a, _consts[57])) = I
	if uint32(q) < uint32(aN) {
		goto g
	}
	if I != 0 {
		goto g
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(ab+int32(uint32(q)>>3)&536870910))))
	*(*int32)(unsafe.Add(a, _consts[57])) = bK
g:
	cc = *(*float64)(unsafe.Add(a, uint32(b)))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2516(m, cc, bL)
	a = m.M
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[56]))
	if bN == bM {
		goto Q
	}
	Fn2552(m)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, _consts[57])) = bE
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	if aa != 0 {
		y = w
		K = aO
		goto f
	}
	J = 1
	if uint32(r) < 3 {
		i = J
		goto b
	}
	if r != 4 {
		bn = j
		goto R
	}
	if base.F64_lt(j, float64(2.251799813685248e+15)) != 0 {
		i = J
		goto b
	}
	bn = base.F64_add(j, float64(-2.251799813685248e+15))
R:
	t = base.I32_trunc_sat_f64_s(bn)
	if t == 0 {
		i = J
		goto b
	}
	if t < 1 {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(bO) <= uint32(t) {
		goto o
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[94]))
	if aQ == aP {
		i = aP
		goto b
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[95]))
	aT = aQ + -1
	ag = base.I64_extend_i32_u(t)<<8 | base.I64_extend_i32_u(r&255) | int64(-9223372036854775807-1)
	bd = 33
	be = (int64(uint64(ag)>>(uint(bd)%64)) ^ ag) * -49064778989728563
	aU = aT & base.I32_wrap_i64(int64(uint64(be)>>(uint(bd)%64))^be)
	bf = *(*int64)(unsafe.Add(a, uint32(aS+aU<<3)))
	if bf == 0 {
		i = aR
		goto b
	}
	aV = aU
	bg = bf
S:
	if bg != ag {
		goto T
	}
	ad = 1
p:
	if ad != 0 {
		goto U
	}
	aY = w
V:
	y = aY
	K = aO
f:
	aZ = 8
	a0 = au + -1
	if a0 != 0 {
		w = y
		W = W + aZ
		x = K
		au = a0
		X = X + aZ
		goto F
	}
	bS = *(*int32)(unsafe.Add(a, _consts[43]))
	z = y
	A = bS
e:
	a1 = P + 1
	if a1 < A {
		u = z
		B = A
		P = a1
		goto t
	}
	a2 = z
s:
	m.G0 = b + 96
	return a2
u:
	k = al
	goto v
x:
	n = ao
	goto y
A:
	v = f
	goto B
D:
	as = ar
	goto E
G:
	if c&4398046511104 != 0 {
		av = b + 80
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto h
J:
	if p&4398046511104 != 0 {
		aB = b + 64
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		b0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
		cb = *(*float64)(unsafe.Add(a, uint32(b)+64))
		ae = b0
		j = cb
		goto j
	}
	a6 = int64(uint64(p)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	bk = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = bk
	ae = a6
	j = bk
	goto j
a:
	aa = h
	goto l
k:
	bA = *(*int32)(unsafe.Add(a, _consts[8]))
	Z = bA + int32(uint32(s)>>5)&134217696
	b1 = *(*int64)(unsafe.Add(a, uint32(Z)))
	aK = int32(uint32(s) >> 4)
	bc = int64(1) << (uint(base.I64_extend_i32_u(aK)) % 64)
	if b1&bc == 0 {
		h = 0
		goto a
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[52]))
	if bC == bB {
		goto q
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	if base.B2i32(b2&bc == 0) == 0 {
		goto q
	}
	aa = 1
	goto l
M:
	aJ = (aI + 1) & aG
	bb = *(*int64)(unsafe.Add(a, uint32(aF+aJ<<3)))
	if base.B2i32(bb == 0) == 0 {
		aI = aJ
		ba = bb
		goto L
	}
	h = aE
	goto a
q:
	b3 = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	h = base.I32_wrap_i64(int64(uint64(b3)>>(uint(base.I64_extend_i32_u(aK&63))%64))) & 1
	goto a
N:
	if c&4398046511104 != 0 {
		aL = b + 48
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto m
b:
	ad = i
	goto p
o:
	bP = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = bP + int32(uint32(t)>>5)&134217696
	b8 = *(*int64)(unsafe.Add(a, uint32(ac)))
	aX = int32(uint32(t) >> 4)
	bi = int64(1) << (uint(base.I64_extend_i32_u(aX)) % 64)
	if b8&bi == 0 {
		i = 0
		goto b
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[52]))
	if bR == bQ {
		goto r
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if base.B2i32(b9&bi == 0) == 0 {
		goto r
	}
	ad = 1
	goto p
T:
	aW = (aV + 1) & aT
	bh = *(*int64)(unsafe.Add(a, uint32(aS+aW<<3)))
	if base.B2i32(bh == 0) == 0 {
		aV = aW
		bg = bh
		goto S
	}
	i = aR
	goto b
r:
	ca = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	i = base.I32_wrap_i64(int64(uint64(ca)>>(uint(base.I64_extend_i32_u(aX&63))%64))) & 1
	goto b
U:
	aY = J
	goto V
}
func Fn2589(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a5, d, ap, o, v, g, p, aq, e, I, q, J, r, a6, a7, ar int32
	var K, as, at, a8, h, s, a9, ba, bb, L, bc, w, N, i, bd, be int32
	var bf, bg, bh, O, bi, bj, bk, bl, au, x, P, j, bm, bn, bo, bp int32
	var bq, br, bs, k, t, bt, bu, bv, Q, bw, y, R, l, bx, by, bz int32
	var bA, bB, S, bC, bD, bE, bF, f, b, z, A, av, aw, bG, ax, T int32
	var ay, U, B, az, C, bH, aA, bI, bJ, bK, aB, V, W, aC, aD, X int32
	var Y, aE, bL, aF, u, c, n, Z, D, bM, aG, bN, aH, aa, aI, ab int32
	var E, F, ac, bO, bP, bQ, bR, ad, ae, aJ, af, ag, aK, bS, aL, ah int32
	var bT, aM, bU, bV, bW, ai, bX int32
	var bY, bZ float64
	var b0, b1, b2, b3, b4, aN, aj, b5, b6, aO, aP, ak, aQ, al, aR, aS int64
	var G, aT, aU, aV, b7, b8, b9, aW, am, ca, cb, aX, aY, an, aZ, ao int64
	var a0, a1, H, a2, a3, a4, cc int64
	_, _, _, _, _, _ = ba, bi, bl, bu, bC, bF
	a5 = m.G0
	d = a5 - 16
	m.G0 = d
	bY = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = base.I32_trunc_sat_f64_u(bY)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	bZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = base.I32_trunc_sat_f64_u(bZ)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(v+o)))
	if g != 0 {
		goto i
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b2
j:
	m.G0 = d + 16
	return
i:
	p = base.B2i32(b0 == 67)
	aq = v + ap
	e = *(*int32)(unsafe.Add(a, uint32(aq)))
	I = g + e
	q = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	J = v + q
	r = *(*int32)(unsafe.Add(a, uint32(J)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if e != a6 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if uint32(a7) < uint32(I) {
		goto b
	}
	if uint32(r) < uint32(p) {
		goto b
	}
	c = v
	n = q
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	Z = c + n
	D = *(*int32)(unsafe.Add(a, uint32(Z)))
	bM = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if bM != p {
		goto l
	}
	aG = g << (uint(p) % 32)
	if aG == 0 {
		goto m
	}
	base.MemoryCopy(m, int32(int64(Z+12)+int64(D<<(uint(p)%32))), c+o+4, aG)
m:
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = bN
f:
	*(*int32)(unsafe.Add(a, uint32(ah+n))) = D + g
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bT
	aM = Fn2481(m, 0, 58)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto n
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = aM + bW
	*(*int32)(unsafe.Add(a, uint32(ai))) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 58
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aM)
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bV
	goto j
b:
	ar = I << 1
	K = r | p
	as = ar << (uint(K) % 32)
	at = int32(int64(as) + int64(int32(12)))
	if uint32(at) < 8193 {
		goto o
	}
	a8 = m.G0
	h = a8 - 32
	m.G0 = h
	s = at
g:
	a9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if a9 != 0 {
		goto p
	}
	Fn2505(m)
	a = m.M
	goto g
a:
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	z = b + f
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ar
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if K != r {
		goto q
	}
	av = e << (uint(r) % 32)
	if av == 0 {
		goto r
	}
	aw = 12
	base.MemoryCopy(m, int32(int64(z+aw)+int64(A<<(uint(r)%32))), b+q+aw, av)
r:
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	u = bG
c:
	*(*int32)(unsafe.Add(a, uint32(u+f))) = A + e
	c = u
	n = f
	goto k
o:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(as)+int64(int32(19))))>>3))+uint32(_consts[67]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[2]))))
	P = au * 12
	j = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	if uint32(bm) <= uint32(j) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3]))) = j + x
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[5]))
	bp = 254
	*(*uint8)(unsafe.Add(a, uint32(bo+int32(uint32(j)>>4)))) = uint8(bp)
	if x == bn {
		f = j
		goto a
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, br+j, bq, x)
	f = j
	goto a
t:
	f = O
	goto a
u:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bj
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	b7 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(b7) >> 20)
	bk = *(*int32)(unsafe.Add(a, _consts[70]))
	bl = Fn2475(m, bk, 16784746, h)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 32
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3]))) = i + w
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	bf = -2
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(i)>>4)))) = uint8(bf)
	if w == 0 {
		O = i
		goto d
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bh+i, bg, w)
	O = i
	goto d
p:
	ba = 0
	b3 = *(*int64)(unsafe.Add(a, _consts[71]))
	b4 = *(*int64)(unsafe.Add(a, _consts[72]))
	aN = b3 + b4
	aj = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	b5 = *(*int64)(unsafe.Add(a, _consts[74]))
	if b5 < 51 {
		al = aj
		goto w
	}
	b6 = *(*int64)(unsafe.Add(a, _consts[75]))
	aO = b6 << 1
	aP = 134217728
	if aO < aP {
		goto x
	}
	ak = aP
y:
	if aj < ak {
		goto z
	}
	aQ = aj
A:
	al = aQ
w:
	aR = 134217728
	aS = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(aS) < uint64(aR) {
		goto B
	}
	G = 0
C:
	aT = 1048576
	if uint64(aT) < uint64(G) {
		goto D
	}
	aU = aT
E:
	if uint64(G) < uint64(al) {
		goto F
	}
	aV = al
G:
	if aN < aV {
		goto H
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2524(m, aN)
	a = m.M
H:
	if uint32(s) < 8193 {
		goto I
	}
	bb = Fn2525(m, s, 0)
	a = m.M
	O = bb
	goto d
x:
	ak = aO
	goto y
z:
	aQ = ak
	goto A
B:
	G = int64(uint64(aR-aS) >> 2)
	goto C
D:
	aU = G
	goto E
F:
	aV = aU
	goto G
I:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[67]))))
	bc = Fn2523(m, L)
	a = m.M
	if bc == 0 {
		goto u
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[2]))))
	N = L * 12
	i = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	bd = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	if uint32(bd) <= uint32(i) {
		s = w
		goto g
	}
	goto v
s:
	bs = m.G0
	k = bs - 32
	m.G0 = k
	t = x
h:
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	if bt != 0 {
		goto J
	}
	Fn2505(m)
	a = m.M
	goto h
K:
	f = S
	goto a
L:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = bD
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	cc = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(cc) >> 20)
	bE = *(*int32)(unsafe.Add(a, _consts[70]))
	bF = Fn2475(m, bE, 16784746, k)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = k + 32
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3]))) = l + y
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	bz = -2
	*(*uint8)(unsafe.Add(a, uint32(by+int32(uint32(l)>>4)))) = uint8(bz)
	if y == 0 {
		S = l
		goto e
	}
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bB+l, bA, y)
	S = l
	goto e
J:
	bu = 0
	b8 = *(*int64)(unsafe.Add(a, _consts[71]))
	b9 = *(*int64)(unsafe.Add(a, _consts[72]))
	aW = b8 + b9
	am = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	ca = *(*int64)(unsafe.Add(a, _consts[74]))
	if ca < 51 {
		ao = am
		goto N
	}
	cb = *(*int64)(unsafe.Add(a, _consts[75]))
	aX = cb << 1
	aY = 134217728
	if aX < aY {
		goto O
	}
	an = aY
P:
	if am < an {
		goto Q
	}
	aZ = am
R:
	ao = aZ
N:
	a0 = 134217728
	a1 = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if uint64(a1) < uint64(a0) {
		goto S
	}
	H = 0
T:
	a2 = 1048576
	if uint64(a2) < uint64(H) {
		goto U
	}
	a3 = a2
V:
	if uint64(H) < uint64(ao) {
		goto W
	}
	a4 = ao
X:
	if aW < a4 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	Fn2524(m, aW)
	a = m.M
Y:
	if uint32(t) < 8193 {
		goto Z
	}
	bv = Fn2525(m, t, 0)
	a = m.M
	S = bv
	goto e
O:
	an = aX
	goto P
Q:
	aZ = an
	goto R
S:
	H = int64(uint64(a0-a1) >> 2)
	goto T
U:
	a3 = H
	goto V
W:
	a4 = a3
	goto X
Z:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[67]))))
	bw = Fn2523(m, Q)
	a = m.M
	if bw == 0 {
		goto L
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[2]))))
	R = Q * 12
	l = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
	bx = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	if uint32(bx) <= uint32(l) {
		t = y
		goto h
	}
	goto M
q:
	if e == 0 {
		u = b
		goto c
	}
	ax = e & 3
	if uint32(e) < 4 {
		W = 0
		goto aa
	}
	T = f + A<<1
	ay = 0
	U = q
ab:
	B = b + T
	az = 12
	C = b + U
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(C+az))))
	*(*uint16)(unsafe.Add(a, uint32(B+az))) = uint16(bH)
	aA = 14
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(C+13))))
	*(*uint16)(unsafe.Add(a, uint32(B+aA))) = uint16(bI)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(C+aA))))
	*(*uint16)(unsafe.Add(a, uint32(B+16))) = uint16(bJ)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(C+15))))
	*(*uint16)(unsafe.Add(a, uint32(B+18))) = uint16(bK)
	aB = 4
	V = ay + aB
	if e&-4 != V {
		T = T + 8
		ay = V
		U = U + aB
		goto ab
	}
	if ax == 0 {
		u = b
		goto c
	}
	W = V
aa:
	aC = 1
	aD = 12
	X = W + q + b + aD
	Y = f + W<<(uint(aC)%32) + A<<(uint(aC)%32) + b + aD
	aE = ax
ac:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(bL)
	aF = aE + -1
	if aF != 0 {
		X = X + 1
		Y = Y + 2
		aE = aF
		goto ac
	}
	u = b
	goto c
l:
	aH = g & 3
	if uint32(g) < 4 {
		ae = 0
		goto ad
	}
	aa = n + D<<1
	aI = 0
	ab = o
ae:
	E = c + aa
	F = c + ab
	ac = 4
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(F+ac))))
	*(*uint16)(unsafe.Add(a, uint32(E+12))) = uint16(bO)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(F+5))))
	*(*uint16)(unsafe.Add(a, uint32(E+14))) = uint16(bP)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(F+6))))
	*(*uint16)(unsafe.Add(a, uint32(E+16))) = uint16(bQ)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(F+7))))
	*(*uint16)(unsafe.Add(a, uint32(E+18))) = uint16(bR)
	ad = aI + ac
	if g&-4 != ad {
		aa = aa + 8
		aI = ad
		ab = ab + ac
		goto ae
	}
	if aH == 0 {
		ah = c
		goto f
	}
	ae = ad
ad:
	aJ = 1
	af = ae + o + c + 4
	ag = n + ae<<(uint(aJ)%32) + D<<(uint(aJ)%32) + c + 12
	aK = aH
af:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(bS)
	aL = aK + -1
	if aL != 0 {
		af = af + 1
		ag = ag + 2
		aK = aL
		goto af
	}
	ah = c
	goto f
n:
	return
}
