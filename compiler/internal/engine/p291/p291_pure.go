package p291

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p290"
	"math"
	"unsafe"
)

func Fn288(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, E, j, g, F, G, H, l, n, d, I, o, J, K int32
	var e, h, L, c, p, N, O, P, Q, R, S, T, U int32
	var i, q, V, r, W, X, Y, Z, aa, ab, ac, s, ad, ae, af, ag int64
	var ah, ai, aj, ak, al, t, am, an, ao, ap, aq, ar, as, at, u, v int64
	var w, x, au, k, y, z, av, aw int64
	var ax, ay, az, aA, f, aB, A, B float64
	C = m.G0
	b = C - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	g = j + l1
	ax = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ax
	q = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	V = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	Fn10157(m, b+336, b+200, 80, 5647848)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	ay = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ay
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Fn10157(m, b+320, b+184, 758112, 5647920)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	Fn10157(m, b+304, b+168, 45304, 5647992)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l = 3
	Fn9120(m, b+304, l)
	a = m.M
	f = *(*float64)(unsafe.Add(a, uint32(b)+304))
	n = base.I32_trunc_sat_f64_u(f)
	d = j + n
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ab)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681374714663272448
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = az
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aA
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	if o != 0 {
		goto h
	}
	J = Fn10115(m, 758480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(J)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	Fn9394(m, b+240, b+152, 2504688, b+136)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
i:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	e = b + 224
	h = b + 120
	L = m.G0
	c = L - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	Fn8721(m, c+32, c+16)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(t+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+224))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*float64)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(N+base.I32_trunc_sat_f64_u(aB))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[3]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(P)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	Fn10157(m, b+272, b+88, 376, 5648064)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	Fn9306(m, b+240, b+72, b+56)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+312))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	k = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	av = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	Fn9895(m, l0, b+40, b+24, b+8, 1, b+216)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.G0 = b + 2432
	return
l:
	if t == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	Q = Fn10003(m, b+104)
	a = m.M
	if Q == 0 {
		goto f
	}
	goto e
b:
	k = u<<43 | base.I64_extend_i32_u(n) | -2251799813685248
	goto g
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	au = Fn9997(m, f)
	a = m.M
	k = au
	goto g
n:
	x = 9221120237041090560
	goto o
}
func Fn317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C, D, d int32
	var e, g, h, E, F, G, H int32
	var c, i, I, J, j, k, K, L, N, O, P, Q, R, S, T, l int64
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, n, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, o int64
	var ar, as, p, q float64
	r = m.G0
	b = r - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if i == c {
		goto d
	}
	if i != 7 {
		goto f
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto d
	}
f:
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	Fn10157(m, b+416, b+272, 459496, 4135632)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	k = 4683614969604866048
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	N = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	as = *(*float64)(unsafe.Add(a, uint32(b)+416))
	Fn9900(m, b+400, b+256, b+240)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Fn10157(m, b+384, b+224, 107536, 4135704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	Fn9881(m, b+320, b+208, b+192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(l+-1) {
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+320))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto e
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2480
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if N != 72 {
		goto h
	}
	z = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(as))+12))
	if A == z {
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn10157(m, b+368, b+96, 111680, 4135776)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	Fn9870(m, b+304, b+80, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	if l == 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	y = Fn10003(m, b+176)
	a = m.M
	if y == 0 {
		goto b
	}
	goto e
h:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	Fn10157(m, b+352, b+160, 111680, 6233928)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	Fn9870(m, b+304, b+144, b+128, b+112)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	d = Fn10049(m, D, 72)
	a = m.M
	e = f + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	g = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + g
	h = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	Fn10109(m, d, h, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(d)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	Fn9301(m, b+304, b+g, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn437(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var v, a, w, x, h, f, y, z, A, B, i, j, C, D, E, F int32
	var G int32
	var c, k, H, I, J, K, L, g, N, O, P, Q, R, S, T, U int64
	var V, W, X, e, Y, Z, aa, ab, ac, ad, ae, af, ag, l, n, o int64
	var p, d, q, r, ah, ai, s int64
	var aj, t, u, ak float64
	v = m.G0
	a = v - 2512
	m.G0 = a
	if 33030144 <= uint32(a+464) {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(w-(a+464)) < 131073 {
		goto b
	}
	Fn8678(m, a+464)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	f = h + l1
	k = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	aj = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = k
	H = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	Fn10157(m, a+432, a+208, 721248, 5621208)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	Fn10157(m, a+416, a+192, 721928, 5621280)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = L
	Fn10157(m, a+400, a+176, 137896, 5621352)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+408))
	if 1 < uint64(g+-1) {
		goto f
	}
	t = *(*float64)(unsafe.Add(b, uint32(a)+400))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto c
	}
d:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(b, uint32(l0))) = s
g:
	m.G0 = a + 2512
	return
a:
	return
c:
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = 37
	i = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = base.F64_convert_i32_u(i)
	j = h + i
	P = int64(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[5]))))
	ak = *(*float64)(unsafe.Add(b, uint32(j)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = P
	if base.I32_wrap_i64(g) != 9 {
		goto h
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = R
	Fn8799(m, a+336, a+128)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = T
i:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = e
	Y = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	aa = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ab
	Fn9870(m, a+384, a+112, a+96, a+80)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+392))
	if ac&4294967167 != 67 {
		goto j
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ae
e:
	l = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4694733849660227584
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = 4694753572150050816
	Fn10143(m, a+352, 3, a+272)
	b = m.M
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = p
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d
	q = 7
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	r = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	ah = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ai
	Fn9511(m, l0, a+48, a+32, a+16, a)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
f:
	if g == 0 {
		goto d
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = O
	B = Fn10003(m, a+160)
	b = m.M
	if B == 0 {
		goto d
	}
	goto c
h:
	U = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = V
	Fn10157(m, a+336, a+144, 46288, 5621424)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = X
	goto i
j:
	af = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ag
	Fn9072(m, a+336, a+64)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, h, e, d, E, i, F, G, H, j, I, J, K int32
	var L, N, O, P int32
	var k, l, Q, f, n, c, o, p, q, R, S, r, s, T, t, u int64
	var g, v, w, x, y, z, A, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag float64
	B = m.G0
	b = B - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 2)
	a = m.M
	d = h + e
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	i = h + E
	ad = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ad
	l = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	Fn10157(m, b+416, b+240, 129072, 2715936)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	n = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	o = 4681762292512063488
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	p = 4681747998860902400
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	q = 4681474770221400064
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	R = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	Fn9924(m, b+384, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+384))
	r = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ae
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	j = h + H
	af = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = af
	s = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	T = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	Fn10157(m, b+384, b+128, 129072, 2716008)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	v = 4681790330058571776
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Fn9870(m, b+384, b+112, b+96, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ag
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = Fn10113(m, K+427, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(L)
	N = Fn10115(m, 139960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(N)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	z = 4683599026686263296
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	U = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	Fn9183(m, b+384, b+64, b+48, b+32, 1044242923)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto e
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2496
	return
a:
	return
e:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto f
}
func Fn687(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var v, a, w, x, h, f, y, z, A, B, i, j, C, D, E, F int32
	var G int32
	var c, k, H, I, J, K, L, g, N, O, P, Q, R, S, T, U int64
	var V, W, X, e, Y, Z, aa, ab, ac, ad, ae, af, ag, l, n, o int64
	var p, d, q, r, ah, ai, s int64
	var aj, t, u, ak float64
	v = m.G0
	a = v - 2512
	m.G0 = a
	if 33030144 <= uint32(a+464) {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(w-(a+464)) < 131073 {
		goto b
	}
	Fn8678(m, a+464)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	f = h + l1
	k = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	aj = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = k
	H = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	Fn10157(m, a+432, a+208, 721248, 5623296)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	Fn10157(m, a+416, a+192, 721928, 5623368)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = L
	Fn10157(m, a+400, a+176, 137896, 5623440)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+408))
	if 1 < uint64(g+-1) {
		goto f
	}
	t = *(*float64)(unsafe.Add(b, uint32(a)+400))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto c
	}
d:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(b, uint32(l0))) = s
g:
	m.G0 = a + 2512
	return
a:
	return
c:
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = 37
	i = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = base.F64_convert_i32_u(i)
	j = h + i
	P = int64(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[5]))))
	ak = *(*float64)(unsafe.Add(b, uint32(j)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = P
	if base.I32_wrap_i64(g) != 9 {
		goto h
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = R
	Fn8799(m, a+336, a+128)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = T
i:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = e
	Y = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	aa = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ab
	Fn9870(m, a+384, a+112, a+96, a+80)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+392))
	if ac&4294967167 != 67 {
		goto j
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ae
e:
	l = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4694733849660227584
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = 4694753915747434496
	Fn10143(m, a+352, 3, a+272)
	b = m.M
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = p
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d
	q = 7
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	r = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	ah = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ai
	Fn9511(m, l0, a+48, a+32, a+16, a)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
f:
	if g == 0 {
		goto d
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = O
	B = Fn10003(m, a+160)
	b = m.M
	if B == 0 {
		goto d
	}
	goto c
h:
	U = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = V
	Fn10157(m, a+336, a+144, 46288, 5623512)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = X
	goto i
j:
	af = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ag
	Fn9072(m, a+336, a+64)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, k, e, I, o, c, f, J, g, l, K, p, q int32
	var r, L, s, N, t, d, O, h, n, P, u, v, w, Q, R, S int32
	var x, T, U, V, W, X int32
	var i, y, Y, Z, aa, ab, ac, z, A, ad, ae, af, ag, ah, ai, aj int64
	var B, ak, al, am, C, D, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, E int64
	var j, az, aA, aB, aC float64
	_ = I
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+272)) < 131073 {
		goto d
	}
	Fn8678(m, b+272)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	j = *(*float64)(unsafe.Add(a, uint32(l3)))
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if y != 1 {
		goto h
	}
	if base.F64_eq(j, float64(135)) != 0 {
		goto a
	}
	if base.F64_eq(j, float64(13)) != 0 {
		goto a
	}
	if base.F64_ne(j, float64(28)) != 0 {
		goto c
	}
a:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	x = S + l1
	aC = *(*float64)(unsafe.Add(a, uint32(x)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = aC
	B = int64(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	Fn10157(m, b+256, b+128, 376, 3118416)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	Fn8763(m, b+224, b+112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	D = 4688296140360122368
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	Fn9218(m, b+240, b+96, b+80, b+64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn9876(m, b+192, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
		*(*int64)(unsafe.Add(a, uint32(l0))) = E
		m.G0 = b + 2352
		return
	}
b:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Y == 7 {
		goto j
	}
	f = o
k:
	if f == 0 {
		g = o
		goto l
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = J
l:
	if g == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[8])))
	if int32(uint32(l)>>16) != g {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + K
	q = l & 65535
	r = q << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	z = Z
	s = p + r + l&65528 + 8
m:
	if base.I32_wrap_i64(z) != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 0
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = A
	t = 0
	aB = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ad == A {
		goto n
	}
	d = t
o:
	if d == 0 {
		h = t
		goto p
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	h = O
p:
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[9])))
	if int32(uint32(n)>>16) != h {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	u = c + P
	v = n & 65535
	w = v << 3
	*(*int64)(unsafe.Add(a, uint32(u+w+n&65528)+8)) = 0
	Q = 7
	*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))) = uint8(Q)
	Fn10056(m, d)
	a = m.M
g:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	goto a
h:
	k = base.I32_trunc_sat_f64_u(j)
	e = base.I32_wrap_i64(y)
	I = base.B2i32(e != 1)
	if e != 1 {
		goto q
	}
	if k == 135 {
		goto a
	}
q:
	if e != 1 {
		goto r
	}
	if k == 13 {
		goto a
	}
r:
	if e != 1 {
		goto c
	}
	if k == 28 {
		goto a
	}
	goto c
j:
	f = base.I32_trunc_sat_f64_u(az)
	goto k
e:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	Fn9162(m, b+2336, b+176, 276920, 3118272)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2344)))
	z = ac
	s = b + 2336
	goto m
n:
	d = base.I32_trunc_sat_f64_u(aB)
	goto o
f:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	Fn9166(m, b+2336, b+160, 276920, b+144, 3118344, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn1128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var k, a, l, n, o, c, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G int32
	var f, g, H, I, J, K, L, N, O, P, Q, R, S, T, U, h int64
	var V, W, X, Y, Z, e, d, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, i, as, at, au int64
	var av, j, aw, ax, ay float64
	k = m.G0
	a = k - 2496
	m.G0 = a
	if 33030144 <= uint32(a+448) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(l-(a+448)) < 131073 {
		goto b
	}
	Fn8678(m, a+448)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = f
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	c = o + l1
	av = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = av
	g = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g
	H = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = H
	Fn10157(m, a+400, a+288, 721248, 5627976)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = J
	Fn10157(m, a+384, a+272, 721928, 5628048)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = L
	Fn10157(m, a+368, a+256, 455464, 5628120)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = U
	Fn9876(m, a+432, a+240, a+224, a+208, a+192)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(a)+440))
	if t != 33 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, _consts[10]))
	if u != 0 {
		j = float64(87832)
		goto e
	}
	v = Fn9365(m)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = base.F64_convert_i32_u(v)
e:
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = j
	h = 6
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = h
	V = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	X = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = X
	Fn9164(m, a+336, a+160, a+144)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	aw = *(*float64)(unsafe.Add(b, uint32(a)+336))
	if base.F64_eq(aw, float64(0)) != 0 {
		goto g
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+440))
	if e == 0 {
		goto c
	}
	if e != 7 {
		goto h
	}
	ax = *(*float64)(unsafe.Add(b, uint32(a)+432))
	if base.I32_trunc_sat_f64_u(ax) == 0 {
		goto c
	}
h:
	A = *(*int32)(unsafe.Add(b, _consts[7]))
	B = Fn10113(m, A+6355, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = base.F64_convert_i32_u(B)
	if base.I32_wrap_i64(e) != 32 {
		goto i
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	aa = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ad
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	Fn8768(m, a+336, a+32, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = af
j:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ar
k:
	m.G0 = a + 2496
	return
a:
	return
d:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = Z
	y = *(*int32)(unsafe.Add(b, _consts[11]))
	Fn9034(m, a+336, a+176, 32, y)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto f
c:
	Fn10017(m, 42, 97192)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ay = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = ay
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = i
	as = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	au = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = au
	Fn1129(m, l0, a+128, a+112)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
i:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ah
	Fn10157(m, a+352, a+96, 54560, 6309744)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = an
	Fn9870(m, a+336, a+80, a+64, a+48)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ap
	goto j
}
func Fn1431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, H, i, I, J, j, K, c, k, e, L, f, h int32
	var N, l, n, o, O, P, Q, g, p, R, S, T, U, V int32
	var d, q, r, W, X, s, Y, Z, aa, ab, ac, ad, ae, t, u, af int64
	var ag, ah, ai, aj, ak, v, al, w, x, y, z, am, an, ao, ap, A int64
	var B, aq, ar, as, at int64
	var C, D, au, av, aw float64
	E = m.G0
	b = E - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	q = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	Fn9906(m, b+320, b+240, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(s+-1) {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*float64)(unsafe.Add(a, uint32(b)+320))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		c = i
		goto d
	}
	g = i
b:
	p = g + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	aw = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	Fn10157(m, b+288, b+112, 376, 3202224)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	Fn8763(m, b+272, b+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	z = 4687660622639267840
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	am = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	Fn9218(m, b+288, b+80, b+64, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		m.G0 = b + 2432
		return
	}
a:
	return
h:
	Fn10017(m, 42, 96824)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = 0
	au = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 7 {
		goto i
	}
	e = k
j:
	if e == 0 {
		f = k
		goto k
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = L
k:
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if f == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[12])))
	if int32(uint32(h)>>16) != f {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + N
	n = h & 65535
	o = n << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	av = *(*float64)(unsafe.Add(a, uint32(l+o+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = av
f:
	t = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	Fn9881(m, b+352, b+176, b+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if ab == 0 {
		goto h
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	Fn9166(m, b+336, b+144, 127912, b+128, 3202152, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = c
	goto b
g:
	if s == 0 {
		I = *(*int32)(unsafe.Add(a, _consts[0]))
		g = I
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	J = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	K = Fn10003(m, b+208)
	a = m.M
	if K == J {
		g = j
		goto b
	}
	c = j
	goto d
i:
	e = base.I32_trunc_sat_f64_u(au)
	goto j
e:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	Fn9162(m, b+288, b+192, 277704, 3202080)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, r, d, s, t, u, v, w, x, y, z, A, B int32
	var c, e, f, g, C, D, E, F, G, h, H, I, J, K, i, L int64
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, j, k, l, n float64
	o = m.G0
	b = o - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	d = r + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+224)))
	aq = *(*float64)(unsafe.Add(a, uint32(d)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	g = 4692887288600854528
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	Fn9933(m, b+336, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(h+-1) {
		goto g
	}
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto d
	}
e:
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn9900(m, l0, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	m.G0 = b + 2512
	return
a:
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if u != 6 {
		goto i
	}
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	Fn8778(m, b+320, b+144)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(i+-1) {
		goto j
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+320))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto b
	}
f:
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn9881(m, b+416, b+48, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
k:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aj
l:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto h
g:
	if h == 0 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	t = Fn10003(m, b+224)
	a = m.M
	if t == 0 {
		goto e
	}
	goto d
i:
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Fn10157(m, b+384, b+208, 96720, 6254232)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	Fn9870(m, b+432, b+192, b+176, b+160)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto l
b:
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Fn10157(m, b+400, b+112, 96720, 4478136)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	Fn9870(m, b+416, b+96, b+80, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto k
j:
	if i == 0 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	v = Fn10003(m, b+128)
	a = m.M
	if v == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn2180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C, D, d int32
	var e, g, h, E, F, G, H int32
	var c, i, I, J, j, k, K, L, N, O, P, Q, R, S, T, l int64
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, n, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, o int64
	var ar, as, p, q float64
	r = m.G0
	b = r - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if i == c {
		goto d
	}
	if i != 7 {
		goto f
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto d
	}
f:
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	Fn10157(m, b+416, b+272, 458528, 4137360)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	k = 4683614969604866048
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	N = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	as = *(*float64)(unsafe.Add(a, uint32(b)+416))
	Fn9900(m, b+400, b+256, b+240)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Fn10157(m, b+384, b+224, 107536, 4137432)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	Fn9881(m, b+320, b+208, b+192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(l+-1) {
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+320))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto e
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2480
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if N != 72 {
		goto h
	}
	z = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(as))+12))
	if A == z {
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn10157(m, b+368, b+96, 111680, 4137504)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	Fn9870(m, b+304, b+80, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	if l == 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	y = Fn10003(m, b+176)
	a = m.M
	if y == 0 {
		goto b
	}
	goto e
h:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	Fn10157(m, b+352, b+160, 111680, 6234144)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	Fn9870(m, b+304, b+144, b+128, b+112)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	d = Fn10049(m, D, 72)
	a = m.M
	e = f + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	g = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + g
	h = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	Fn10109(m, d, h, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(d)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	Fn9301(m, b+304, b+g, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2239(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, u, v, w, g, x, y, z, A, B, C, D, E int32
	var F, d, G, H, I, e, J int32
	var c, K, L, h, N, O, P, Q, R, f, S, T, U, V, W, X int64
	var i, Y, Z, aa, j, k, ab, ac, ad, ae, af, ag, l, n, ah, ai int64
	var aj, ak, al, am, an, ao int64
	var o, p, ap, q, aq, ar, as, at float64
	r = m.G0
	b = r - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	Fn10157(m, b+416, b+256, 5512, 4478280)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(h+-1) {
		goto f
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+416))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto c
	}
d:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Fn10157(m, b+400, b+160, 3152, 4478424)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	if A != 0 {
		q = float64(87832)
		goto g
	}
	B = Fn9365(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = base.F64_convert_i32_u(B)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = q
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	Fn9043(m, b+384, b+144, b+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if E != 32 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	d = F + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	aq = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	ar = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ar
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	ae = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	Fn8768(m, b+368, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	an = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
i:
	m.G0 = b + 2480
	return
a:
	return
c:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	g = w + l1
	P = int64(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = P
	ap = *(*float64)(unsafe.Add(a, uint32(g)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ap
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	Fn10157(m, b+368, b+224, 3152, 4478352)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	Fn9870(m, l0, b+208, b+192, b+176)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto i
f:
	if h == 0 {
		goto d
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = O
	v = Fn10003(m, b+240)
	a = m.M
	if v == 0 {
		goto d
	}
	goto c
h:
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	Fn10157(m, b+352, b+112, 54560, 6254376)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	e = I + l1
	as = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = as
	at = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = at
	l = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	n = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	Fn9876(m, b+368, b+96, b+80, b+64, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, B, l, c, e, C, f, j, D, n, o, p, E int32
	var F, g, G, q, H, I, J, r, h, K, i, k, L, s, t, u int32
	var N, O int32
	var d, P, Q, R, S, T, U, V, W, X, v, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, w, x, ap, aq int64
	var ar, as, at, au int64
	var av, aw, ax, ay, az, aA float64
	y = m.G0
	b = y - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	B = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if B != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l4))) = 4665734161758158848
f:
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if P == 7 {
		goto g
	}
	e = l
h:
	if e == 0 {
		f = l
		goto i
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = C
i:
	if f == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[13])))
	if int32(uint32(j)>>16) != f {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + D
	o = j & 65535
	p = o << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	aw = *(*float64)(unsafe.Add(a, uint32(n+p+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aw
j:
	T = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	Fn10157(m, b+272, b+192, 147544, 3473880)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l3)))
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Fn9120(m, b+256, 2)
	a = m.M
	ay = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = c + base.I32_trunc_sat_f64_u(ay)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = ax
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(G)
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if q != 0 {
		goto k
	}
	H = Fn10115(m, 296376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(H)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn9394(m, b+240, b+176, 2222232, b+160)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
l:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	af = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	Fn9933(m, b+240, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if al == 7 {
		goto m
	}
	h = r
n:
	if h == 0 {
		i = r
		goto o
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = K
o:
	if i == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[15])))
	if int32(uint32(k)>>16) != i {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	s = c + L
	t = k & 65535
	u = t << 3
	am = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	aA = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aA
e:
	w = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		m.G0 = b + 2352
		return
	}
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(av)
	goto h
c:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	Fn9162(m, b+240, b+208, 270008, 3473808)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(q)
	goto l
m:
	h = base.I32_trunc_sat_f64_u(az)
	goto n
d:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	Fn9162(m, b+240, b+64, 245008, 3473952)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C, D, d int32
	var e, g, h, E, F, G, H int32
	var c, i, I, J, j, k, K, L, N, O, P, Q, R, S, T, l int64
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, n, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, o int64
	var ar, as, p, q float64
	r = m.G0
	b = r - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if i == c {
		goto d
	}
	if i != 7 {
		goto f
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto d
	}
f:
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	Fn10157(m, b+416, b+272, 458512, 4137576)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	k = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	N = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	as = *(*float64)(unsafe.Add(a, uint32(b)+416))
	Fn9900(m, b+400, b+256, b+240)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Fn10157(m, b+384, b+224, 107536, 4137648)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	Fn9881(m, b+320, b+208, b+192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(l+-1) {
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+320))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto e
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2480
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if N != 72 {
		goto h
	}
	z = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(as))+12))
	if A == z {
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn10157(m, b+368, b+96, 111680, 4137720)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	Fn9870(m, b+304, b+80, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	if l == 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	y = Fn10003(m, b+176)
	a = m.M
	if y == 0 {
		goto b
	}
	goto e
h:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	Fn10157(m, b+352, b+160, 111680, 6234216)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	Fn9870(m, b+304, b+144, b+128, b+112)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	d = Fn10049(m, D, 72)
	a = m.M
	e = f + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	g = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + g
	h = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	Fn10109(m, d, h, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(d)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	Fn9301(m, b+304, b+g, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2568(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, B, C, D, h, d, i, j, k, e, E, l, F int32
	var G, H, I, J, K, L, N int32
	var c, O, P, Q, R, S, T, n, U, V, o, p, q, W, X, Y int64
	var Z, r, s, aa, ab, t, u, ac, ad, ae, af, ag, ah, ai, aj, f int64
	var g, ak, al, am, an, v int64
	var w, x, ao, ap float64
	y = m.G0
	b = y - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Fn10157(m, b+368, b+224, 104960, 4122384)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	Fn9881(m, b+288, b+208, b+192)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(n+-1) {
		goto d
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+288))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto b
	}
	h = b + 272
e:
	d = h
	i = 336
	j = 328
f:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = o
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	e = k + l1
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	l = k + E
	ao = *(*float64)(unsafe.Add(a, uint32(l+j)))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ao
	ap = *(*float64)(unsafe.Add(a, uint32(e)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ap
	p = int64(*(*uint8)(unsafe.Add(a, uint32(e)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l+i))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	Fn9870(m, b+352, b+160, b+144, b+128)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn10157(m, b+240, b+112, 214592, 4122456)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn10157(m, b+336, b+96, 128032, 4122528)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if I != 0 {
		goto g
	}
	Fn10017(m, 42, 96824)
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
b:
	d = b + 256
	i = 160
	j = 152
	goto f
d:
	if n == 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	D = Fn10003(m, b+176)
	a = m.M
	if D == 0 {
		goto b
	}
	h = b + 272
	goto e
g:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	Fn9166(m, b+240, b+80, 128032, b+64, 4122600, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	Fn10157(m, b+240, b+48, 435256, 4122672)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2448
	return
}
func Fn2602(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, l, n, j, g, c, C, D, E, F, h, i, o int32
	var G, H, I, d, p, J, K, L, N, O, P, Q int32
	var q, r, s, R, S, T, U, V, W, X, Y, Z, aa, t, ab, ac int64
	var ad, ae, af, e, ag, ah, ai, aj, ak, al, am, an, ao, ap, u, v int64
	var aq, ar, as, at int64
	var f, w, k, x, y float64
	z = m.G0
	b = z - 2384
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	l = 0
	n = Fn10106(m, l, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + j
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	c = j + l1
	C = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
b:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == 0 {
		goto h
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	s = 4691225651653378048
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	Fn9303(m, b+288, b+240, b+224, 451046371)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Fn9870(m, b+2368, b+208, b+192, b+176)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn10157(m, b+2368, b+112, 428544, 4033752)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l2))) = f
	if 1 < uint64(e+-1) {
		goto j
	}
	w = float64(0)
	if base.F64_gt(f, w)|base.F64_lt(f, w) == 1 {
		goto f
	}
c:
	x = *(*float64)(unsafe.Add(a, uint32(c)+8))
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	y = base.F64_convert_i32_u(L)
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = x
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = v
	if u != v {
		goto k
	}
	if base.F64_gt(x, y) != 0 {
		goto d
	}
g:
	m.G0 = b + 2384
	return
a:
	return
h:
	h = Fn10049(m, C, 72)
	a = m.M
	i = j + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	o = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn10109(m, h, o, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(h)
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int64)(unsafe.Add(a, uint32(l0)))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	Fn8742(m, b+2368, b+144, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
f:
	k = *(*float64)(unsafe.Add(a, uint32(c)+24))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = k
	if e != 1 {
		goto l
	}
	if d != 1 {
		goto b
	}
	if base.F64_ne(f, k) != 0 {
		goto b
	}
	goto c
j:
	if e == 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	I = Fn10003(m, b+96)
	a = m.M
	if I == 0 {
		goto c
	}
	goto f
l:
	p = base.I32_wrap_i64(e)
	if p&-129 != 67 {
		goto m
	}
	if d&127 == 67 {
		goto n
	}
m:
	if p != d {
		goto b
	}
	if d != 4 {
		goto o
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	J = Fn10146(m, b+80, b+64)
	a = m.M
	if J != 0 {
		goto b
	}
	goto c
n:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	K = Fn10130(m, b+48, b+32)
	a = m.M
	if K == 0 {
		goto b
	}
	goto c
o:
	if base.I32_trunc_sat_f64_u(f) != base.I32_trunc_sat_f64_u(k) {
		goto b
	}
	goto c
d:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(P)
	goto g
k:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	N = Fn10149(m, b+16, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != -1 {
		goto g
	}
	goto d
	goto d
}
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var L, b, N, O, P, p, Q, R int32
	var S, c, d, e, f, g float64
	var q, h, T, U, V, i, r, s, t, u, W, j, v, w, x, y int64
	var X, k, z, A, B, C, Y, l, D, E, F, G, Z, n, H, I int64
	var J, K, aa, o, ab, ac, ad, ae, af, ag int64
	L = m.G0
	b = L - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto g
	}
f:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	p = P + l1
	S = *(*float64)(unsafe.Add(a, uint32(p)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = S
	q = int64(*(*uint8)(unsafe.Add(a, uint32(p)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn9870(m, b+192, b+88, b+72, b+56)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	c = *(*float64)(unsafe.Add(a, uint32(b)+192))
	r = *(*int64)(unsafe.Add(a, uint32(b)+200))
	s = r + -1
	if 3 < uint64(s) {
		goto a
	}
	switch base.I32_wrap_i64(s) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto m
	}
	t = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(t) {
		goto n
	}
	u = t
o:
	j = u
h:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	d = *(*float64)(unsafe.Add(a, uint32(l3)))
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	w = v + -1
	if 3 < uint64(w) {
		goto b
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto p
	}
	x = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(x) {
		goto q
	}
	y = x
r:
	k = y
i:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	e = *(*float64)(unsafe.Add(a, uint32(l4)))
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = z + -1
	if 3 < uint64(A) {
		goto c
	}
	switch base.I32_wrap_i64(A) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto s
	}
	B = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(B) {
		goto t
	}
	C = B
u:
	l = C
j:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	f = *(*float64)(unsafe.Add(a, uint32(l5)))
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	E = D + -1
	if 3 < uint64(E) {
		goto d
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto v
	}
	F = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(F) {
		goto w
	}
	G = F
x:
	n = G
k:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	g = *(*float64)(unsafe.Add(a, uint32(l6)))
	H = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	I = H + -1
	if 3 < uint64(I) {
		goto e
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto y
	}
	J = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(J) {
		goto z
	}
	K = J
A:
	o = K
l:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	ab = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	Fn9895(m, l0, b+40, b+24, b+8, 5, b+104)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		m.G0 = b + 2272
		return
	}
g:
	return
a:
	j = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto h
m:
	if base.F64_ge(c, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
B:
	W = Fn9997(m, c)
	a = m.M
	j = W
	goto h
n:
	u = 9221120237041090560
	goto o
b:
	k = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto i
p:
	if base.F64_ge(d, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
C:
	X = Fn9997(m, d)
	a = m.M
	k = X
	goto i
q:
	y = 9221120237041090560
	goto r
c:
	l = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto j
s:
	if base.F64_ge(e, float64(0)) == 0 {
		goto D
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
D:
	Y = Fn9997(m, e)
	a = m.M
	l = Y
	goto j
t:
	C = 9221120237041090560
	goto u
d:
	n = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
v:
	if base.F64_ge(f, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
E:
	Z = Fn9997(m, f)
	a = m.M
	n = Z
	goto k
w:
	G = 9221120237041090560
	goto x
e:
	o = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto l
y:
	if base.F64_ge(g, float64(0)) == 0 {
		goto F
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
F:
	aa = Fn9997(m, g)
	a = m.M
	o = aa
	goto l
z:
	K = 9221120237041090560
	goto A
}
func Fn2703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, e, j, d, f, F, k, G, H, I, J, K, L int32
	var N, O, c, l, n, P, o, p, Q, q, r, R, S int32
	var T, U, s, V, W, X, t, u, Y, Z, aa, ab, ac, ad, ae, af int64
	var v, g, ag, w, x, h, ah, y, z, i, ai, A, B int64
	var aj, ak, al, am, an, ao, ap float64
	C = m.G0
	b = C - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	e = Fn10114(m, l1, 3)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	j = 2
	Fn9120(m, b+320, j)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+320))
	f = d + base.I32_trunc_sat_f64_u(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(F)
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	if k != 0 {
		goto c
	}
	G = Fn10115(m, 318016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(G)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Fn9394(m, b+304, b+192, 2228496, b+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	u = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	Fn9304(m, b+304, b+160, b+144, b+128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = Fn10113(m, K+2541, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(L)
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N == J {
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	Fn9166(m, b+336, b+112, 6328, b+96, 3669288, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	c = d + e
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(l)
	n = d + l
	v = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1600)))
	ak = *(*float64)(unsafe.Add(a, uint32(n)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn9881(m, b+256, b+80, b+64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+256))
	w = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = al
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(o)
	p = d + o
	x = int64(*(*uint8)(unsafe.Add(a, uint32(p)+1616)))
	am = *(*float64)(unsafe.Add(a, uint32(p)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn9881(m, b+256, b+48, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+256))
	y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = an
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(q)
	r = d + q
	z = int64(*(*uint8)(unsafe.Add(a, uint32(r)+1632)))
	ao = *(*float64)(unsafe.Add(a, uint32(r)+1624))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	Fn9881(m, b+256, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+256))
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ap
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2400
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(k)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, k, d, f, E, g, i, F, l, n, o, G, H int32
	var I, p, q, J, K, L, N, r, e, s, O, P, Q, R, j, c int32
	var t, S, T int32
	var h, U, V, W, X, Y, Z, aa, ab, u, v, ac, w, x, ad, ae int64
	var y, af, ag, ah, ai, aj, ak, al, am, z, an, ao, ap int64
	var aq, ar, as, at, au, av, A, aw, ax, ay float64
	B = m.G0
	b = B - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if U == 7 {
		goto d
	}
	f = k
e:
	if f == 0 {
		g = k
		goto f
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = E
f:
	if g == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[17])))
	if int32(uint32(i)>>16) != g {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	l = d + F
	n = i & 65535
	o = n << 3
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	p = G
	q = l + o + i&65528 + 8
g:
	ar = *(*float64)(unsafe.Add(a, uint32(q)))
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Fn10157(m, b+224, b+128, 593888, 5910720)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	as = *(*float64)(unsafe.Add(a, uint32(b)+224))
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn10157(m, b+224, b+112, 368, 5910792)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	ac = *(*int64)(unsafe.Add(a, uint32(b)+232))
	at = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn3499(m, b+224, l1, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	au = *(*float64)(unsafe.Add(a, uint32(b)+224))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	Fn3499(m, b+224, l1, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+224))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	r = 2
	Fn9120(m, b+240, r)
	a = m.M
	A = *(*float64)(unsafe.Add(a, uint32(b)+240))
	e = d + base.I32_trunc_sat_f64_u(A)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = av
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = au
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	if s != 0 {
		goto h
	}
	O = Fn10115(m, 871152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(O)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn9394(m, b+224, b+64, 2583672, b+48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	Fn2991(m, b+224, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+224))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	Fn10157(m, b+224, b+32, 128032, 5910864)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+224))
	am = *(*int64)(unsafe.Add(a, uint32(b)+232))
	j = 7
	Fn9120(m, l0, j)
	a = m.M
	ay = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(ay)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = as
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ar
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = at
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = aw
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = ax
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	if t != 0 {
		goto j
	}
	S = Fn10115(m, 871184)
	a = m.M
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(S)
	an = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn9394(m, b+224, b+16, 2583744, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
k:
	m.G0 = b + 2304
	return
a:
	return
d:
	f = base.I32_trunc_sat_f64_u(aq)
	goto e
c:
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	Fn9162(m, b+224, b+144, 870984, 5910648)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	p = I
	q = b + 224
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(s)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(t)
	goto k
}
func Fn3173(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, N, O, o, c, e, P, f, k, Q, p, q, r, R, S int32
	var T, s, g, U, h, l, V, t, u, v, W, X, w, i, Y, j int32
	var n, Z, x, y, z, aa, ab int32
	var d, ac, ad, ae, af, A, B, ag, ah, C, ai, aj, ak, al, am, an int64
	var D, E, ao, ap, aq, ar, as, at, F, G, H, I, au, av int64
	var aw, ax, J, K, ay, az, aA, aB float64
	L = m.G0
	b = L - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ac == 7 {
		goto i
	}
	e = o
j:
	if e == 0 {
		f = o
		goto k
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = P
k:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[20])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + Q
	q = k & 65535
	r = q << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	ax = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ax
l:
	A = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	Fn9881(m, b+192, b+144, b+128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(C+-1) {
		goto m
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+192))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto d
	}
e:
	w = 0
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aq == 7 {
		goto n
	}
	i = w
o:
	if i == 0 {
		j = w
		goto p
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = Y
p:
	if j == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[21])))
	if int32(uint32(n)>>16) != j {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	x = c + Z
	y = n & 65535
	z = y << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	aB = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aB
g:
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
q:
	m.G0 = b + 2320
	return
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(aw)
	goto j
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	Fn9162(m, b+208, b+160, 308176, 3545880)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto l
d:
	s = 0
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ak == 7 {
		goto r
	}
	g = s
s:
	if g == 0 {
		h = s
		goto t
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = U
t:
	if h == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[22])))
	if int32(uint32(l)>>16) != h {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + V
	u = l & 65535
	v = u << 3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	az = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = az
u:
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	Fn9881(m, l0, b+80, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto q
m:
	if C == 0 {
		goto e
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	T = Fn10003(m, b+112)
	a = m.M
	if T == 0 {
		goto e
	}
	goto d
r:
	g = base.I32_trunc_sat_f64_u(ay)
	goto s
h:
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	Fn9162(m, b+208, b+96, 308208, 3545952)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto u
n:
	i = base.I32_trunc_sat_f64_u(aA)
	goto o
f:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	Fn9162(m, b+208, b+48, 305600, 3546024)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn3179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, p, D, q, r, c, s, i, E, F, G, t, H int32
	var I, J, K, L, N, O int32
	var f, P, Q, u, R, S, d, T, j, v, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, g, ai, aj, ak, al, k, am, an int64
	var ao int64
	var e, ap, aq, w, ar, l, n, x, o, y, z, h float64
	A = m.G0
	b = A - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+240)) < 131073 {
		goto g
	}
	Fn8678(m, b+240)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
h:
	R = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	Fn10157(m, b+192, b+160, 318968, 3723936)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if q != 72 {
		goto k
	}
	if u != 1 {
		goto d
	}
	if base.F64_gt(e, float64(-1))&base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		c = base.I32_trunc_sat_f64_u(e)
		goto l
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto m
	}
	r = 0
n:
	c = r
l:
	if 2147483646 < uint32(c) {
		goto i
	}
	if base.F64_ne(e, base.F64_convert_i32_u(c)) != 0 {
		goto i
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+192))
	s = base.I32_trunc_sat_f64_u(ap)
	i = p + s
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(E) <= uint32(c) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(F) <= uint32(c) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int64)(unsafe.Add(a, uint32(p+G+c<<3)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto o
	}
	n = base.F64_reinterpret_i64(d)
p:
	x = float64(0)
	if base.F64_gt(n, x)|base.F64_lt(n, x) != 1 {
		goto e
	}
q:
	h = float64(1)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2304
	return
a:
	return
e:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn10157(m, b+208, b+16, 317016, 3723864)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	am = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	if 1 < uint64(k+-1) {
		goto r
	}
	o = float64(0)
	y = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(y, o)|base.F64_lt(y, o) == 1 {
		goto h
	}
	h = o
	goto f
s:
	if g == 0 {
		goto e
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	L = Fn10003(m, b+32)
	a = m.M
	if L != 0 {
		goto q
	}
	goto e
j:
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = g
	if 1 < uint64(g+-1) {
		goto s
	}
	n = l
	goto p
c:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	l = ar
	g = ah
	goto j
d:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn9878(m, b+2288, b+112, b+96)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
k:
	if q&-129 != 67 {
		goto d
	}
	if u != 1 {
		goto d
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	Fn9060(m, b+2288, b+144, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
m:
	r = -1
	goto n
i:
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn9878(m, b+2288, b+80, b+64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(s)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	U = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn9424(m, b+2288, b+48, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
o:
	if d&4398046511104 == 0 {
		goto t
	}
	t = b + 2288
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	T = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	w = aq
	j = T
u:
	if base.I32_wrap_i64(j) != 0 {
		l = w
		g = j
		goto j
	}
	goto b
t:
	w = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	j = int64(uint64(d)>>43) & 255
	goto u
r:
	z = float64(0)
	if k == 0 {
		h = z
		goto f
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	O = Fn10003(m, b)
	a = m.M
	if O != 0 {
		goto h
	}
	h = z
	goto f
}
func Fn3230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, J, K, j, L, N, O, k, P, l, n, h int32
	var e, Q, R, S, T, c, o, U, f, V, p, W int32
	var q, r, X, Y, s, t, u, Z, aa, ab, ac, v, w, ad, ae, i int64
	var af, x, y, ag, ah, ai, aj, z, A, ak, al, am, an, g, ao, ap int64
	var aq, ar, as, at, au, av int64
	var aw, ax, d, ay, az, B, C, D, E float64
	F = m.G0
	b = F - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	Fn9878(m, b+416, b+256, b+240)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if base.I32_wrap_i64(s) != 4 {
		goto c
	}
	t = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	Z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	Fn9070(m, b+384, 3, b+208, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+384))
	d = aw
d:
	v = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	Fn9878(m, b+384, b+176, b+160)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = af
	if base.I32_wrap_i64(i) != 4 {
		goto e
	}
	x = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn9070(m, b+384, 3, b+128, b+112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+384))
	B = ay
f:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = d
	P = 3
	l = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[24]))))
	h = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	if uint32(Q) <= uint32(e) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25]))) = e + n
	R = *(*int32)(unsafe.Add(a, _consts[27]))
	S = 72
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(e)>>4)))) = uint8(S)
	c = e
h:
	o = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	f = U + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn9878(m, b+320, b+96, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	p = 0
	Fn10112(m, c, p, b+64)
	a = m.M
	C = float64(1)
	D = base.F64_add(base.F64_mul(B, base.F64_sub(C, d)), d)
	E = float64(100)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_mul(base.F64_sub(D, d), E)
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	Fn10112(m, c, 1, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_mul(base.F64_sub(C, D), E)
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	Fn10112(m, c, 2, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(c)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == p {
		goto i
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn10004(m, l0, b+16, b)
	a = m.M
j:
	m.G0 = b + 2480
	return
a:
	return
c:
	if s == 1 {
		j = b + 416
		goto k
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	Fn9067(m, b+384, b+224)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = b + 384
k:
	ax = *(*float64)(unsafe.Add(a, uint32(j)))
	d = base.F64_div(ax, float64(100))
	goto d
e:
	if i == 1 {
		k = b + 416
		goto l
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	Fn9067(m, b+384, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = b + 384
l:
	az = *(*float64)(unsafe.Add(a, uint32(k)))
	B = base.F64_div(az, float64(100))
	goto f
g:
	T = Fn10019(m, n, 72)
	a = m.M
	c = T
	goto h
i:
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	goto j
}
func Fn3237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, d, p, g, q, r, s, H, h, t, u, v, w int32
	var i, x, I, J, K, L, y, N, O, P, Q, e, f, z, R, S int32
	var T, U int32
	var c, j, V, W, k, X, A, Y, Z, aa, l, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, B, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax int64
	var n, o, C, D, ay, az, aA float64
	E = m.G0
	b = E - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	d = Fn10114(m, l1, 1)
	a = m.M
	j = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if j != c {
		goto e
	}
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+q))) = p
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 72
	n = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(l3))) = n
	r = g + d
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = n
	s = 72
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(s)
	v = g
	w = s
	C = n
f:
	Fn10056(m, d)
	a = m.M
	i = v
	D = C
	x = base.B2i32(w == 72)
g:
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	Fn8719(m, b+240, b+208)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_eq(ay, float64(0)) != 0 {
		goto h
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	if k == 0 {
		goto d
	}
	if k != 7 {
		goto i
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(az) == 0 {
		goto d
	}
i:
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	K = Fn10113(m, J+5132, d)
	a = m.M
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(K)
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9892(m, b+240, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	m.G0 = b + 2368
	return
a:
	return
e:
	H = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	t = h + d
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(j)
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(t)+8)) = o
	u = base.I32_wrap_i64(j)
	if uint32(u) < 3 {
		i = h
		D = o
		x = H
		goto g
	}
	v = h
	w = u
	C = o
	goto f
d:
	Fn10017(m, 42, 97192)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto b
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = base.I32_trunc_sat_f64_u(aA)
	if l != 7 {
		goto j
	}
	if y == 0 {
		goto b
	}
j:
	if base.I32_wrap_i64(l) != 2 {
		goto k
	}
	if y == 0 {
		goto b
	}
k:
	if x == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(D))+12))
	if N == 0 {
		goto m
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	Fn10157(m, b+272, b+128, 111680, 4526448)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	Fn9870(m, b+288, b+112, b+96, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
l:
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	Fn10157(m, b+256, b+192, 111680, 6258192)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	Fn9870(m, b+304, b+176, b+160, b+144)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
m:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	e = Fn10049(m, Q, 72)
	a = m.M
	f = i + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 16
	z = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	Fn10109(m, e, z, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(e)
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	an = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	Fn9301(m, b+288, b+48, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3384(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, n, c, d, K, e, h, L, o, p, q, N, i int32
	var r, O, P, Q, f, R, g, j, S, s, t, u, T, v, w, U int32
	var V, W, X, Y int32
	var x, Z, aa, ab, ac, k, ad, ae, af, y, ag, ah, ai, z, aj, ak int64
	var al, am, an, ao, ap, l, aq, ar, as, A, B, C, at, D, au, av int64
	var aw, E int64
	var ax, ay, az, F, aA, aB, aC, G float64
	H = m.G0
	b = H - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z == 7 {
		goto h
	}
	d = n
i:
	if d == 0 {
		e = n
		goto j
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = K
j:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[28])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + L
	p = h & 65535
	q = p << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ay = *(*float64)(unsafe.Add(a, uint32(o+q+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ay
k:
	k = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ad
	if k == 0 {
		goto d
	}
	if k != 7 {
		goto l
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(az) == 0 {
		goto d
	}
l:
	i = 0
	r = Fn10106(m, i, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+r))) = i
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	Fn10157(m, b+272, b+160, 243488, 5479080)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	F = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = F
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	Fn9212(m, b+256, b+144, b+128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = F
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	Fn9899(m, b+256, b+112, b+96)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if am == 7 {
		goto m
	}
	f = 0
n:
	if f == 0 {
		g = i
		goto o
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = R
o:
	if g == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[29])))
	if int32(uint32(j)>>16) != g {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + S
	t = j & 65535
	u = t << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	aB = *(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aB
f:
	l = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	if l == 0 {
		goto g
	}
	if l != 7 {
		goto p
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(aC) == 0 {
		goto g
	}
p:
	v = 0
	w = Fn10106(m, v, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+w))) = v
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	Fn10157(m, b+256, b+64, 720848, 5479224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	G = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = G
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	at = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	Fn9212(m, b+256, b+48, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = G
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	au = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn9899(m, b+256, b+16, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
		*(*int64)(unsafe.Add(a, uint32(l0))) = E
		m.G0 = b + 2352
		return
	}
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(ax)
	goto i
c:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	Fn9162(m, b+256, b+176, 243488, 5479008)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
g:
	Fn10017(m, 42, 97192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 97192)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f = base.I32_trunc_sat_f64_u(aA)
	goto n
e:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	Fn9162(m, b+256, b+80, 720848, 5479152)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn3743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, f, e, d, x, j, y, k, l, z, A, B, C int32
	var D, E, F, G, H, I, J, K int32
	var c, n, L, o, p, g, N, q, O, i, P, Q, r, R, S, s int64
	var T, U, V, W, X, Y, h, Z, aa, ab, ac, ad, ae, af, ag, t int64
	var ah, ai, aj, ak, al, am float64
	u = m.G0
	b = u - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 3)
	a = m.M
	d = f + e
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	j = f + x
	n = int64(*(*uint8)(unsafe.Add(a, uint32(j)+832)))
	ah = *(*float64)(unsafe.Add(a, uint32(j)+824))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	L = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	Fn9881(m, b+400, b+224, b+208)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ai
	o = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(k)
	l = f + k
	p = int64(*(*uint8)(unsafe.Add(a, uint32(l)+848)))
	aj = *(*float64)(unsafe.Add(a, uint32(l)+840))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	N = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn9881(m, b+288, b+192, b+176)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+288))
	q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ak
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	Fn9120(m, b+384, 2)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+384))
	i = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	al = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	Fn9551(m, b+336, b+160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = Fn10113(m, C+5039, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(D)
	am = *(*float64)(unsafe.Add(a, uint32(b)+336))
	E = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(am))+12))
	if E == B {
		goto f
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	R = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	s = 4684979738412843008
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	Fn9303(m, b+320, b+144, b+128, 1046541801)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Fn9870(m, b+368, b+112, b+96, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if I != 0 {
		goto h
	}
	Fn10017(m, 42, 96824)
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
f:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	Fn9190(m, b+368, b+64, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto g
h:
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn9166(m, b+288, b+16, 96504, b, 4499520, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2464
	return
}
func Fn3745(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var A, a, B, C, D, E, F, G, H, I, J, K, L, N int32
	var c, d, e, O, P, f, g, Q, R, S, T, h, i, U, V, j int64
	var k, l, n, W, X, o, p, Y, Z, q, r, s, t, aa, ab, u int64
	var v, ac, ad, w, x, y, z, ae, af, ag, ah int64
	A = m.G0
	a = A - 2528
	m.G0 = a
	if 33030144 <= uint32(a+480) {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(B-(a+480)) < 131073 {
		goto b
	}
	Fn8678(m, a+480)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	D = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if D != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	d = 1
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = d
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = e
	O = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	Fn9166(m, a+464, a+304, 715592, a+288, 5465904, 1)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = f
	g = 4694394100567244800
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = g
	Q = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	Fn9873(m, a+416, a+272, a+256, a+240)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 1
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = h
	i = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = i
	U = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	V = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = U
	Fn9166(m, a+416, a+224, 715608, a+208, 5465976, 1)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = k
	l = 4694394238006198272
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = n
	W = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = n
	Fn9873(m, a+416, a+192, a+176, a+160)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 1
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = o
	p = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = p
	Y = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	Z = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Y
	Fn9166(m, a+416, a+144, 715624, a+128, 5466048, 1)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = r
	s = 4694394375445151744
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = t
	aa = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	Fn9873(m, a+416, a+112, a+96, a+80)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = 1
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = u
	v = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = v
	ac = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	ad = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ac
	Fn9166(m, a+416, a+64, 715640, a+48, 5466120, 1)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = x
	y = 4694394512884105216
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = z
	ae = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = w
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	Fn9873(m, a+416, a+32, a+16, a)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ah
	m.G0 = a + 2528
	return
}
func Fn3768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, e, j, d, f, F, k, G, H, I, J, K, L int32
	var N, O, c, l, n, P, o, p, Q, q, r, R, S int32
	var T, U, s, V, W, X, t, u, Y, Z, aa, ab, ac, ad, ae, af int64
	var v, g, ag, w, x, h, ah, y, z, i, ai, A, B int64
	var aj, ak, al, am, an, ao, ap float64
	C = m.G0
	b = C - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	e = Fn10114(m, l1, 3)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	j = 2
	Fn9120(m, b+320, j)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+320))
	f = d + base.I32_trunc_sat_f64_u(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(F)
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if k != 0 {
		goto c
	}
	G = Fn10115(m, 207080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(G)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Fn9394(m, b+304, b+192, 2184432, b+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	u = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	Fn9304(m, b+304, b+160, b+144, b+128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = Fn10113(m, K+1085, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(L)
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N == J {
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	Fn9166(m, b+336, b+112, 6328, b+96, 2901840, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	c = d + e
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(l)
	n = d + l
	v = int64(*(*uint8)(unsafe.Add(a, uint32(n)+560)))
	ak = *(*float64)(unsafe.Add(a, uint32(n)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn9881(m, b+256, b+80, b+64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+256))
	w = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = al
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(o)
	p = d + o
	x = int64(*(*uint8)(unsafe.Add(a, uint32(p)+640)))
	am = *(*float64)(unsafe.Add(a, uint32(p)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn9881(m, b+256, b+48, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+256))
	y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = an
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(q)
	r = d + q
	z = int64(*(*uint8)(unsafe.Add(a, uint32(r)+160)))
	ao = *(*float64)(unsafe.Add(a, uint32(r)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	Fn9881(m, b+256, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+256))
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ap
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2400
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(k)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3782(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, b, L, N, p, c, d, O, e, k, P, q, r, s, Q, t int32
	var u, f, R, g, l, S, v, w, x, T, U, y, z, h, V, i int32
	var n, W, A, B, C, X, Y, Z, aa int32
	var j, ab, ac, ad, ae, D, E, af, ag, ah, ai, F, G, aj, ak, al int64
	var am, H, I, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, o, J, aB, aC float64
	K = m.G0
	b = K - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(L-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ab == 7 {
		goto f
	}
	d = p
g:
	if d == 0 {
		e = p
		goto h
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = O
h:
	if e == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[31])))
	if int32(uint32(k)>>16) != e {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	q = c + P
	r = k & 65535
	s = r << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	ay = *(*float64)(unsafe.Add(a, uint32(q+s+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ay
i:
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	t = Fn10129(m, b+128, 127168, 4)
	a = m.M
	if t != 0 {
		y = t
		goto j
	}
	u = 0
	az = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if af == 7 {
		goto k
	}
	f = u
l:
	if f == 0 {
		g = u
		goto m
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = R
m:
	if g == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[32])))
	if int32(uint32(l)>>16) != g {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + S
	w = l & 65535
	x = w << 3
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	aA = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aA
n:
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	U = Fn10129(m, b+96, 127160, 4)
	a = m.M
	y = U
j:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 2
	o = base.F64_convert_i32_s(y)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = o
	J = float64(0)
	if base.F64_gt(o, J)|base.F64_lt(o, J) != 1 {
		goto o
	}
	z = 0
	aB = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aj == 7 {
		goto p
	}
	h = z
q:
	if h == 0 {
		i = z
		goto r
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = V
r:
	if i == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[33])))
	if int32(uint32(n)>>16) != i {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	A = c + W
	B = n & 65535
	C = B << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	aC = *(*float64)(unsafe.Add(a, uint32(A+C+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aC
s:
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn10157(m, b+176, b+64, 103800, 4145496)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	Fn9881(m, b+208, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		goto t
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn10004(m, l0, b+16, b)
	a = m.M
u:
	m.G0 = b + 2288
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(ax)
	goto g
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	Fn9162(m, b+208, b+144, 130592, 4145280)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto i
k:
	f = base.I32_trunc_sat_f64_u(az)
	goto l
d:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	Fn9162(m, b+160, b+112, 130592, 4145352)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto n
p:
	h = base.I32_trunc_sat_f64_u(aB)
	goto q
e:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	Fn9162(m, b+160, b+80, 428544, 4145424)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto s
t:
	av = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto u
}
func Fn4328(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, Q, R, c, d, S, T, U, V, l, e, W, f, j, X int32
	var n, o, p, Y, Z, q, g, aa, h, k, ab, r, s, t, ac, ad int32
	var i, u, ae, af, v, w, ag, x, ah, ai, y, aj, ak, al, z, A int64
	var B, C, am, an, D, ao, ap, aq, E, F, ar, as, G int64
	var H, I, J, at, K, L, N, au, O, av float64
	P = m.G0
	b = P - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Q-(b+240)) < 131073 {
		goto d
	}
	Fn8678(m, b+240)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	H = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = H
	if u != 72 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(H))))
	J = base.F64_convert_i32_u(S)
j:
	if base.F64_eq(J, float64(1)) != 0 {
		goto e
	}
b:
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	N = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = N
	l = 0
	if y == 7 {
		goto k
	}
	e = l
l:
	if e == 0 {
		f = l
		goto m
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = W
m:
	if f == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[34])))
	if int32(uint32(j)>>16) != f {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + X
	o = j & 65535
	p = o << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	au = *(*float64)(unsafe.Add(a, uint32(n+p+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = au
n:
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	B = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	am = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn9870(m, b+176, b+80, b+64, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	O = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = O
	q = 0
	if D == 7 {
		goto o
	}
	g = q
p:
	if g == 0 {
		h = q
		goto q
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aa
q:
	if h == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[35])))
	if int32(uint32(k)>>16) != h {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	r = c + ab
	s = k & 65535
	t = s << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	av = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = av
h:
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	ar = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn9881(m, b+176, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2288
	return
a:
	return
e:
	at = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = at
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	ag = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	Fn10157(m, b+192, b+128, 159928, 3941304)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(x+-1) {
		goto r
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+192))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto b
	}
	goto c
s:
	if base.I32_wrap_i64(v) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(I) != 1 {
		goto b
	}
	goto e
i:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	Fn9872(m, b+176, b+144)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+176))
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if v != 1 {
		goto s
	}
	J = I
	goto j
r:
	if x == 0 {
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	V = Fn10003(m, b+112)
	a = m.M
	if V == 0 {
		goto c
	}
	goto b
k:
	e = base.I32_trunc_sat_f64_u(N)
	goto l
f:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	Fn9162(m, b+176, b+96, 444056, 3941376)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(O)
	goto p
g:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	Fn9162(m, b+176, b+32, 444040, 3941448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4364(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, k, d, e, D, f, i, E, l, n, o, F, G int32
	var H, I, J, K, p, q, g, L, h, j, N, r, s, t, O, P int32
	var Q, R int32
	var c, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, u, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, v int64
	var ax, ay, w, x, az, y, aA, aB, aC, z float64
	A = m.G0
	b = A - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S == 7 {
		goto i
	}
	e = k
j:
	if e == 0 {
		f = k
		goto k
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = D
k:
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[36])))
	if int32(uint32(i)>>16) != f {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	l = d + E
	n = i & 65535
	o = n << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	ay = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ay
l:
	W = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	Fn10157(m, b+240, b+144, 111736, 5916048)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	Fn9886(m, l0, b+128, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(u+-1) {
		goto m
	}
	w = *(*float64)(unsafe.Add(a, uint32(l0)))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto b
	}
e:
	m.G0 = b + 2320
	return
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(ax)
	goto j
d:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	Fn9162(m, b+176, b+160, 592120, 5915976)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto l
b:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn10157(m, b+176, b+80, 368, 5916120)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if K != 7 {
		goto f
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+176))
	p = base.I32_trunc_sat_f64_u(az)
	if p != 0 {
		goto f
	}
	if p != 0 {
		goto n
	}
	y = float64(0)
o:
	v = 2
	z = y
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	goto e
m:
	if u == 0 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	I = Fn10003(m, b+96)
	a = m.M
	if I != 0 {
		goto e
	}
	goto b
f:
	q = 0
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ai == 7 {
		goto q
	}
	g = q
r:
	if g == 0 {
		h = q
		goto s
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = L
s:
	if h == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[37])))
	if int32(uint32(j)>>16) != h {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	r = d + N
	s = j & 65535
	t = s << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	aB = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aB
h:
	am = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	Fn10157(m, b+208, b+48, 368, 5916264)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	Fn10157(m, b+192, b+32, 3152, 5916336)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn9886(m, b+176, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+184))
	aC = *(*float64)(unsafe.Add(a, uint32(b)+176))
	v = aw
	z = aC
	goto p
n:
	y = float64(1)
	goto o
q:
	g = base.I32_trunc_sat_f64_u(aA)
	goto r
g:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	Fn9162(m, b+176, b+64, 469880, 5916192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4654(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, j, C, D, f, k, E, F, p, q, r, s, G, H, I int64
	var J, K, L, N, O, P, Q, R, S, t, u, l, T, U, v, d int64
	var w, x, V, W, X, Y int64
	var Z, b, aa, n, ab, y, ac, g, ad, z, ae, h, af, A, ag, o int32
	var ah, B, ai, aj, ak, al, am, i, an, ao int32
	_ = ao
	c = 0
	Z = m.G0
	b = Z - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aa != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if n < 1 {
		j = -2251799813685248
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	e = *(*int64)(unsafe.Add(a, uint32(l1+ab)+168))
	if 18444492273895866367 < uint64(e) {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	g = n
c:
	C = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	if g < 2 {
		k = -2251799813685248
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	f = *(*int64)(unsafe.Add(a, uint32(l1+ad)+176))
	if 18444492273895866367 < uint64(f) {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	h = g
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = F
	if h < 3 {
		o = h
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	p = *(*int64)(unsafe.Add(a, uint32(l1+af)+184))
	q = -2247401767174144
	if p&q != q {
		o = h
		goto f
	}
	A = b + 256
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	o = ag
f:
	if o < 4 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	r = *(*int64)(unsafe.Add(a, uint32(l1+ah)+192))
	s = -2247401767174144
	if r&s == s {
		B = b + 256
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	}
k:
	G = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if G&4294967167 != 67 {
		goto l
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
m:
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if O&4294967167 != 67 {
		goto n
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
g:
	t = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4692031318798630912
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4692031593676537856
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4692032005993398272
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	Fn10143(m, b+272, 5, b+176)
	a = m.M
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	x = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn9118(m, b+160, b+64, b+48, b+32, b+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn10015(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	am = m.G0
	i = am - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(i))) = 33554836
	an = *(*int32)(unsafe.Add(a, _consts[38]))
	ao = Fn9991(m, an, 33554854, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	g = n
	goto c
i:
	if e&4398046511104 == 0 {
		j = e
		goto b
	}
	y = b + 256
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	g = ac
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	h = g
	goto e
j:
	if f&4398046511104 == 0 {
		k = f
		goto d
	}
	z = b + 256
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	h = ae
	goto e
l:
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn9072(m, b+256, b+96)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		goto m
	}
a:
	return
n:
	R = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	Fn9072(m, b+256, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, B, C, i, e, d, j, D, k, E, F, l, f, G, H int32
	var I, g, J, K, L int32
	var c, n, o, p, q, r, s, N, O, P, Q, t, u, v, w, R int64
	var S, T, U, V, W, x, X, Y, h, Z, aa, ab, ac, y int64
	var ad, ae, z, af, ag, ah, ai, aj, ak float64
	A = m.G0
	b = A - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	C = m.ExcPending
	if C != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 5)
	a = m.M
	d = i + e
	ad = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ad
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	ae = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ae
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	D = Fn10113(m, j+4853, e)
	a = m.M
	k = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = base.F64_convert_i32_u(D)
	Fn10056(m, e)
	a = m.M
	E = Fn10113(m, j+4854, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = base.F64_convert_i32_u(E)
	Fn10056(m, e)
	a = m.M
	F = Fn10113(m, j+4855, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	z = base.F64_convert_i32_u(F)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = z
	Fn10056(m, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = z
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = i + l
	p = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	af = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = af
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	if p != q {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(l)
	r = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	ag = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	ah = *(*float64)(unsafe.Add(a, uint32(f)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ah
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	N = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	Fn8974(m, b+304, b+96, b+80, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	ak = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = ak
	x = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto g
	}
	Fn10056(m, l)
	a = m.M
g:
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Fn9907(m, b+288, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9870(m, b+192, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
		*(*int64)(unsafe.Add(a, uint32(l0))) = y
		m.G0 = b + 2400
		return
	}
a:
	return
f:
	t = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	Fn10157(m, b+272, b+176, 26152, 6254448)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	g = i + I
	ai = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ai
	aj = *(*float64)(unsafe.Add(a, uint32(g)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aj
	v = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	w = int64(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	Fn9876(m, b+304, b+160, b+144, b+128, b+112)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4727(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, L, c, d, j, N, q, e, O, f, k, P, r, s int32
	var t, Q, R, u, v, g, S, h, l, T, w, x, y, U, V, W int32
	var X int32
	var i, Y, Z, z, aa, ab, ac, n, o, A, B, ad, ae, C, af, ag int64
	var ah, D, E, ai, aj, ak, al, am, an, F int64
	var p, G, H, ao, ap, I, aq float64
	J = m.G0
	b = J - 2320
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	p = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = base.I64_extend_i32_u(j) & 255
	if 1 < uint32((j+-1)&255) {
		goto g
	}
	G = float64(0)
	if base.F64_gt(p, G)|base.F64_lt(p, G) == 1 {
		goto d
	}
b:
	ap = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = ap
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	I = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = I
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = base.I64_extend_i32_u(u) & 255
	v = 0
	if C == 7 {
		goto h
	}
	g = v
i:
	if g == 0 {
		h = v
		goto j
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = S
j:
	if h == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[39])))
	if int32(uint32(l)>>16) != h {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + T
	x = l & 65535
	y = x << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	aq = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aq
k:
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	Fn9881(m, b+192, b+48, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if u&255 != 0 {
		goto l
	}
	Fn10017(m, 42, 96824)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(l1)
	z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	H = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = H
	q = 0
	if z == 7 {
		goto m
	}
	e = q
n:
	if e == 0 {
		f = q
		goto o
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = O
o:
	if f == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[40])))
	if int32(uint32(k)>>16) != f {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + P
	s = k & 65535
	t = s << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ao = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ao
p:
	n = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	A = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	ad = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn9870(m, b+176, b+112, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
g:
	if j&255 == 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	N = Fn10003(m, b+144)
	a = m.M
	if N == 0 {
		goto b
	}
	goto d
m:
	e = base.I32_trunc_sat_f64_u(H)
	goto n
f:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	Fn9162(m, b+176, b+128, 268080, 3528744)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto p
h:
	g = base.I32_trunc_sat_f64_u(I)
	goto i
e:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	Fn9162(m, b+176, b+64, 306640, 3528816)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto k
l:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn9166(m, b+176, b+16, 127912, b, 3528888, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 2320
	return
}
func Fn4832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var u, a, v, w, x, g, e, y, z, f, A, B, C, D, E, F int32
	var c, h, G, H, i, I, J, j, k, K, L, l, N, O, n, P int64
	var Q, o, R, S, p, T, U, V, W, X, Y, Z, aa, q, d, r int64
	var s, ab, ac, ad, ae int64
	var t, af, ag, ah float64
	u = m.G0
	a = u - 2544
	m.G0 = a
	if 33030144 <= uint32(a+496) {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(v-(a+496)) < 131073 {
		goto d
	}
	Fn8678(m, a+496)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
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
	x = *(*int32)(unsafe.Add(b, _consts[0]))
	g = x + l1
	e = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	t = *(*float64)(unsafe.Add(b, uint32(g)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = base.I64_extend_i32_u(e)
	if uint32(e) < 6 {
		goto b
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(t) == 0)&base.B2i32(e == 7) != 0 {
		goto b
	}
	if e|128 == 195 {
		goto b
	}
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = h
	G = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = H
	i = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h
	Fn9293(m, a+464, a+240, a+224)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = j
	k = 4692716864298549248
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	K = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = L
	Fn9233(m, a+448, a+208, a+192)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+456))
	if f < 6 {
		goto c
	}
	af = *(*float64)(unsafe.Add(b, uint32(a)+448))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(af) == 0) != 0 {
		goto c
	}
	if f|128 == 195 {
		goto c
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = l
	N = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = O
	n = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l
	Fn9293(m, a+432, a+176, a+160)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
h:
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = o
	R = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = S
	p = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = o
	Fn9233(m, a+416, a+144, a+128)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = U
	Fn10157(m, a+400, a+112, 97064, 4452720)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if V != 1 {
		goto e
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+408))
	if W != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 1
	ag = *(*float64)(unsafe.Add(b, uint32(a)+416))
	ah = *(*float64)(unsafe.Add(b, uint32(a)+400))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = base.F64_add(ag, ah)
f:
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = q
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	s = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	ab = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	Fn9118(m, a+304, a+64, a+48, a+32, a+16)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a))) = ae
	Fn10015(m, a)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	I = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = J
	goto g
c:
	P = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = Q
	goto h
e:
	X = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aa
	Fn9558(m, a+384, a+96, a+80)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, H, n, I, o, d, p, J, K, e, L, N, q int32
	var f, h, i, O, j, k, P, r, s, t, Q, R int32
	var c, S, T, U, V, u, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, v, ai, aj, ak, w, x, y, al, am, an, ao, ap int64
	var z, l, A, B, g, C, D, aq, ar float64
	E = m.G0
	b = E - 2336
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	Fn10157(m, b+256, b+192, 97528, 3103584)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	n = Fn10129(m, b+176, 98512, 12)
	a = m.M
	if n == 0 {
		goto h
	}
	if n != 0 {
		goto i
	}
	z = float64(1)
j:
	g = z
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	C = float64(0)
	if base.F64_gt(g, C)|base.F64_lt(g, C) != 1 {
		goto k
	}
	q = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	h = f + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(h)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	D = *(*float64)(unsafe.Add(a, uint32(h)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = D
	if v == 7 {
		goto l
	}
	i = q
m:
	if i == 0 {
		j = q
		goto n
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(f+i)+6)))
	j = O
n:
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(f+j<<2&28)+uint32(_consts[41])))
	if int32(uint32(k)>>16) != j {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(f+i)+12))
	r = f + P
	s = k & 65535
	t = s << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ai
	aq = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = aq
f:
	w = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	ar = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	al = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	m.G0 = b + 2336
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	o = I + l1
	l = *(*float64)(unsafe.Add(a, uint32(o)+8))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = l
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if u != 1 {
		goto o
	}
	e = base.B2i32(d == 1) & base.F64_eq(A, l)
b:
	if e == 0 {
		goto g
	}
	g = base.F64_convert_i32_s(e)
	goto d
i:
	z = float64(0)
	goto j
g:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	Fn10157(m, b+240, b+96, 97528, 3103656)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	N = Fn10129(m, b+80, 107128, 13)
	a = m.M
	if N != 0 {
		goto p
	}
	B = float64(1)
q:
	g = B
	goto d
o:
	p = base.I32_wrap_i64(u)
	if p&-129 != 67 {
		goto r
	}
	if d&127 == 67 {
		W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
		X = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
		Y = *(*int64)(unsafe.Add(a, uint32(b)+2320))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
		Z = *(*int64)(unsafe.Add(a, uint32(b)+2328))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
		J = Fn10130(m, b+128, b+112)
		a = m.M
		e = J
		goto b
	}
r:
	if p != d {
		goto g
	}
	if d == 4 {
		aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
		ab = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
		ac = *(*int64)(unsafe.Add(a, uint32(b)+2320))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
		ad = *(*int64)(unsafe.Add(a, uint32(b)+2328))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
		K = Fn10146(m, b+160, b+144)
		a = m.M
		e = base.B2i32(K == 0)
		goto b
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(A) == base.I32_trunc_sat_f64_u(l))
	goto b
p:
	B = float64(0)
	goto q
l:
	i = base.I32_trunc_sat_f64_u(D)
	goto m
e:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	Fn9162(m, b+2320, b+64, 245336, 3103728)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var w, b, x, y, z, f, e, A, B, C, D, E, F, G, g, H int32
	var I int32
	var c, h, J, K, i, j, L, N, O, P, Q, R, S, T, U, V int64
	var k, l, n, W, X, o, p, Y, Z, d, q, aa, ab, ac, ad, ae int64
	var af, ag, ah, ai, aj, ak, al, am int64
	var r, s, t, u, v, an float64
	w = m.G0
	b = w - 2400
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+336)) < 131073 {
		goto e
	}
	Fn8678(m, b+336)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	r = *(*float64)(unsafe.Add(a, uint32(l6)))
	h = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if h != 1 {
		goto h
	}
	if base.F64_eq(r, float64(28)) != 0 {
		goto f
	}
a:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	g = G + l1
	an = *(*float64)(unsafe.Add(a, uint32(g)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = an
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	q = int64(*(*uint8)(unsafe.Add(a, uint32(g)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn9933(m, b+304, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto i
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2400
	return
b:
	return
f:
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	Fn10157(m, b+320, b+256, 127056, 3784416)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	s = *(*float64)(unsafe.Add(a, uint32(l4)))
	t = *(*float64)(unsafe.Add(a, uint32(b)+320))
	j = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if j != 1 {
		goto j
	}
	if i != 1 {
		goto a
	}
	if base.F64_eq(t, s) != 0 {
		goto c
	}
	goto a
h:
	if base.I32_wrap_i64(h) != 1 {
		goto a
	}
	if base.I32_trunc_sat_f64_u(r) != 28 {
		goto a
	}
	goto f
c:
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	Fn10157(m, b+2384, b+176, 127032, 3786576)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	Fn5220(m, b+2384, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if 1 < uint64(n+-1) {
		goto k
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto g
	}
	goto a
j:
	f = base.I32_wrap_i64(i)
	e = base.I32_wrap_i64(j)
	if e&-129 != 67 {
		goto l
	}
	if f&-129 == 67 {
		goto m
	}
l:
	if e != f {
		goto a
	}
	if e != 4 {
		goto n
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	A = Fn10146(m, b+240, b+224)
	a = m.M
	if A == 0 {
		goto c
	}
	goto a
n:
	if base.I32_trunc_sat_f64_u(t) != base.I32_trunc_sat_f64_u(s) {
		goto a
	}
	goto c
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	B = Fn10130(m, b+208, b+192)
	a = m.M
	if B == 0 {
		goto a
	}
	goto c
g:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto o
	}
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	p = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	Fn10004(m, l0, b+128, b+112)
	a = m.M
	goto d
k:
	if n == 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	E = Fn10003(m, b+144)
	a = m.M
	if E == 0 {
		goto a
	}
	goto g
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
i:
	al = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto d
}
func Fn5237(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, g, A, h, B, C, D, E, d, F, G, i int32
	var H, j, I, e, f, k, l, J, K, L, n, N, O int32
	var c, P, Q, o, R, S, T, U, V, W, X, Y, p, Z, aa, ab int64
	var q, r, s, ac, ad, ae, af, ag, ah, t, ai, aj, ak, al, am, u int64
	var v, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay float64
	w = m.G0
	b = w - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	Fn10157(m, b+352, b+224, 430584, 5515656)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if o == 0 {
		goto e
	}
	if o != 7 {
		goto d
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(at) != 0 {
		goto d
	}
e:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	g = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn10106(m, g, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A+h))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(h)
	B = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if B == g {
		goto f
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	Fn9166(m, b+304, b+208, 430584, b+192, 5515728, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Fn10157(m, b+272, b+176, 430584, 5515800)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Z
	if base.I32_wrap_i64(p) != 72 {
		goto g
	}
	E = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(b)+352))
	F = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(au))+12))
	if F == E {
		goto h
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	Fn10157(m, b+272, b+96, 435512, 5515872)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	i = d + l1
	av = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = av
	s = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	Fn9870(m, b+336, b+80, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	m.G0 = b + 2416
	return
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	Fn10157(m, b+272, b+160, 435512, 6293400)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ax
	u = *(*int64)(unsafe.Add(a, uint32(b)+280))
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	n = L + l1
	ay = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	v = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	ao = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	Fn9870(m, b+240, b+144, b+128, b+112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
h:
	j = d + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	aw = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aw
	I = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	e = Fn10049(m, I, 72)
	a = m.M
	f = d + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	k = 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + k
	l = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	ag = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn10109(m, e, l, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(e)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	Fn8742(m, b+336, b+k, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5873(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, e, h, f, C, D, E, F, i, j, k, G, H int32
	var I, J, K, l, n, L, N, O, P, Q, R int32
	var c, o, S, T, U, V, p, q, W, X, Y, Z, aa, ab, ac, d int64
	var ad, ae, r, af, ag, ah, ai, aj, s, ak, al, am int64
	var an, ao, t, u, v, w, ap, g, x, y, aq float64
	z = m.G0
	b = z - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn10114(m, l1, 1)
	a = m.M
	f = e + h
	an = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = an
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto g
	}
	Fn10056(m, h)
	a = m.M
g:
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	Fn10157(m, b+288, b+160, 430584, 6017496)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if D != 72 {
		goto h
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+288))
	E = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ao))))
	u = base.F64_convert_i32_u(E)
i:
	i = base.F64_eq(u, float64(0))
	if i != 0 {
		goto f
	}
	if i != 0 {
		goto j
	}
	v = float64(0)
k:
	d = 2
	g = v
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	if 1 < uint64(d+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(l0)))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto c
	}
d:
	m.G0 = b + 2352
	return
a:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Fn10157(m, b+272, b+128, 183536, 6017712)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	Fn10157(m, b+256, b+112, 97528, 6017784)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+k)))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	Fn5874(m, b+176, I, b+96)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+184))
	ap = *(*float64)(unsafe.Add(a, uint32(b)+176))
	d = ac
	g = ap
	goto b
m:
	q = 2
	if base.I32_wrap_i64(p) == 1 {
		goto n
	}
	d = q
	g = float64(0)
	goto b
h:
	U = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	Fn9872(m, b+176, b+144)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+176))
	p = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if p != 1 {
		goto m
	}
	u = t
	goto i
j:
	v = float64(1)
	goto k
n:
	j = base.I32_trunc_sat_f64_u(t)
	if j == 0 {
		goto f
	}
	if j != 0 {
		goto o
	}
	w = float64(1)
p:
	d = q
	g = w
	goto b
o:
	w = float64(0)
	goto p
c:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(l)
	n = e + l
	r = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	aq = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	Fn10157(m, b+240, b+64, 268120, 6017856)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn10157(m, b+224, b+48, 143416, 6017928)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	Fn9920(m, b+208, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = Fn10113(m, P+7930, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(Q)
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	Fn5872(m, l0, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
l:
	if d == 0 {
		goto d
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	K = Fn10003(m, b+80)
	a = m.M
	if K == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn5945(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, i, c, z, A, B, f, g, C, D, E, d int32
	var F, G, H, h, I, J, K, L, N, O, P, Q int32
	var e, j, R, k, l, S, n, T, U, V, W, X, o, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, p, q, ai, aj, ak, al, am, an int64
	var ao, r, ap, aq, s, t, u, ar float64
	v = m.G0
	b = v - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	y = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	ao = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	z = Fn10129(m, b+192, 265928, 1)
	a = m.M
	if z == y {
		goto h
	}
	Fn5922(m, b+288, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn5930(m, b+304, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+304))
	k = *(*int64)(unsafe.Add(a, uint32(b)+312))
	f = base.I32_wrap_i64(k)
	if f|128 != 195 {
		goto e
	}
	g = i + base.I32_trunc_sat_f64_u(r)
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if C != 1 {
		goto e
	}
	if f != 195 {
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	d = D
j:
	if d&65534 == 8204 {
		goto b
	}
	if d == 36 {
		goto b
	}
	if d == 95 {
		goto b
	}
e:
	ap = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ap
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	S = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	Fn10157(m, b+240, b+176, 569648, 4489152)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aq
	n = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Fn9870(m, b+224, b+160, b+144, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(o+-1) {
		goto k
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+224))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto b
	}
f:
	Fn5934(m, b+208, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	Fn10015(m, b+32)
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
h:
	Fn5922(m, b+320, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	Fn5925(m, b+256, l1, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	Fn10015(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = u
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = base.I64_extend_i32_u(h)
	if h&127 != 67 {
		goto l
	}
	if f&-129 != 67 {
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	Fn10122(m, b+240, b+64, b+48)
	a = m.M
m:
	ar = *(*float64)(unsafe.Add(a, uint32(b)+240))
	p = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = ar
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto g
	}
	Fn10056(m, l1)
	a = m.M
g:
	K = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4686878869871919104
	Fn10056(m, l1)
	a = m.M
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2384
	return
i:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	d = E
	goto j
k:
	if o == 0 {
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	H = Fn10003(m, b+112)
	a = m.M
	if H == 0 {
		goto f
	}
	goto b
c:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn9559(m, b+240, b+96, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto m
l:
	if k != 1 {
		goto c
	}
	if h != 1 {
		goto c
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(r, u)
	goto g
}
func Fn6281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, h, d, e, B, f, g, C, i, j, k, D, E int32
	var F, G, H, I, l, J, K, L, N int32
	var c, O, P, Q, R, n, o, p, q, S, T, U, V, W, X, Y int64
	var Z, r, aa, ab, s, ac, ad, ae, t, u, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, v int64
	var ap, aq, w, x, ar float64
	y = m.G0
	b = y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+448)) < 131073 {
		goto c
	}
	Fn8678(m, b+448)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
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
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O == 7 {
		goto f
	}
	e = h
g:
	if e == 0 {
		f = h
		goto h
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = B
h:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[42])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + C
	j = g & 65535
	k = j << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	aq = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aq
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	Fn9878(m, b+416, b+224, b+208)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	Fn10157(m, b+400, b+192, 262064, 2988384)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	Fn10157(m, b+384, b+176, 368, 2988456)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	Fn9886(m, b+288, b+160, b+144)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(r+-1) {
		goto j
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+288))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto b
	}
e:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2496
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(ap)
	goto g
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	Fn9162(m, b+320, b+240, 261336, 2988312)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto i
b:
	l = d + l1
	ar = *(*float64)(unsafe.Add(a, uint32(l)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ar
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+544)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	ac = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	Fn10157(m, b+352, b+112, 376, 2988528)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	Fn8763(m, b+272, b+96)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	u = 4688238141121757184
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	af = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn9218(m, b+336, b+80, b+64, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	Fn9870(m, b+320, b+32, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto e
j:
	if r == 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	I = Fn10003(m, b+128)
	a = m.M
	if I != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn6829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, b, y, z, c, g, A, B, C, D, E, F, h, d, G, e int32
	var f, H, i, j, k, I, J, K, L int32
	var N, l, n, O, P float64
	var o, Q, R, S, p, q, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, r, s, ah, ai, t, aj, ak, al, am, an, ao, ap int64
	var u, v, aq, ar, as, at, au, av, aw, ax, w int64
	x = m.G0
	b = x - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = c + l1
	N = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = N
	o = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	Q = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	Fn10157(m, b+384, b+272, 376, 3195024)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	Fn8763(m, b+352, b+256)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	q = 4688557274371719168
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	Fn9218(m, b+368, b+240, b+224, b+208)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn9933(m, b+320, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	s = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn9906(m, b+304, b+112, b+96)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(t+-1) {
		goto g
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+304))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto d
	}
b:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2464
	return
a:
	return
h:
	Fn10017(m, 42, 96824)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = 0
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if al == 7 {
		goto i
	}
	d = h
j:
	if d == 0 {
		e = h
		goto k
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = G
k:
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[43])))
	if int32(uint32(f)>>16) != e {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + H
	j = f & 65535
	k = j << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	P = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = P
f:
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	Fn9881(m, b+320, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	if am == 0 {
		goto h
	}
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn9166(m, b+320, b+16, 127936, b, 3195168, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
	if t == 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	F = Fn10003(m, b+80)
	a = m.M
	if F == 0 {
		goto b
	}
	goto d
i:
	d = base.I32_trunc_sat_f64_u(O)
	goto j
e:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	Fn9162(m, b+320, b+64, 277256, 3195096)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6831(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, k, c, e, I, f, i, J, l, n, o, K, L int32
	var p, g, N, h, j, O, q, r, s, P, Q, t, R, S, T, U int32
	var d, V, W, X, Y, u, v, w, Z, aa, ab, ac, x, y, z, A int64
	var ad, ae, B, af, ag, ah, C, D, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, E, as, at, au float64
	F = m.G0
	b = F - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if V == 7 {
		goto h
	}
	e = k
i:
	if e == 0 {
		f = k
		goto j
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = I
j:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[44])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + J
	n = i & 65535
	o = n << 3
	W = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	ar = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ar
k:
	u = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	Fn10157(m, b+304, b+176, 97528, 3610752)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+304))
	w = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if w != 1 {
		goto l
	}
	if base.F64_eq(E, float64(78)) != 0 {
		goto d
	}
e:
	t = c + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	au = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	Fn10157(m, b+288, b+160, 376, 3610896)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	Fn8763(m, b+224, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	D = 4688375717514182656
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	Fn9218(m, b+272, b+128, b+112, b+96)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	Fn9881(m, l0, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
m:
	m.G0 = b + 2384
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aq)
	goto i
c:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Fn9162(m, b+256, b+192, 245536, 3610680)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
d:
	p = 0
	as = *(*float64)(unsafe.Add(a, uint32(l2)))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Z == 7 {
		goto n
	}
	g = p
o:
	if g == 0 {
		h = p
		goto p
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = N
p:
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[45])))
	if int32(uint32(j)>>16) != h {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + O
	r = j & 65535
	s = r << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	at = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = at
g:
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	A = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto m
l:
	if base.I32_wrap_i64(w) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(E) != 78 {
		goto e
	}
	goto d
n:
	g = base.I32_trunc_sat_f64_u(as)
	goto o
f:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	Fn9162(m, b+256, b+48, 269720, 3610824)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn6894(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, K, o, c, e, L, f, k, N, p, q, r, O, s int32
	var g, P, h, l, Q, t, u, v, R, S, w, i, T, j, n, U int32
	var x, y, z, V, W, X int32
	var d, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, A, B, ai, aj, ak int64
	var al, am, an, C, D, E, F, G, H, ao, ap, aq, ar, as, at, au int64
	var av int64
	var aw, ax, ay, az, aA, aB float64
	I = m.G0
	b = I - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Y == 7 {
		goto g
	}
	e = o
h:
	if e == 0 {
		f = o
		goto i
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = L
i:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[46])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + N
	q = k & 65535
	r = q << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	ax = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ax
j:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ad
	s = 0
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ae == 7 {
		goto k
	}
	g = s
l:
	if g == 0 {
		h = s
		goto m
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = P
m:
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[47])))
	if int32(uint32(l)>>16) != h {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + Q
	u = l & 65535
	v = u << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	az = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = az
n:
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	Fn9881(m, b+272, b+144, b+128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = 0
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ak == 7 {
		goto o
	}
	i = w
p:
	if i == 0 {
		j = w
		goto q
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = T
q:
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[48])))
	if int32(uint32(n)>>16) != j {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	x = c + U
	y = n & 65535
	z = y << 3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	aB = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aB
f:
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn10157(m, b+240, b+96, 97528, 3550560)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	E = 2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	as = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn9924(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		m.G0 = b + 2368
		return
	}
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(aw)
	goto h
c:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	Fn9162(m, b+224, b+176, 308400, 3550344)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto j
k:
	g = base.I32_trunc_sat_f64_u(ay)
	goto l
d:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	Fn9162(m, b+224, b+160, 244960, 3550416)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
o:
	i = base.I32_trunc_sat_f64_u(aA)
	goto p
e:
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	Fn9162(m, b+224, b+112, 245536, 3550488)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn7128(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var r, a, s, t, u, c, v, f, w, x, y, z, A, B, C, D int32
	var E, F, G int32
	var e, g, H, h, i, I, J, K, j, L, N, O, k, P, Q, R int64
	var S, T, U, l, n, o, V, W, X, Y, Z, aa, ab, p, ac, d int64
	var ad, ae, af, ag, ah, ai, q int64
	var aj, ak, al, am, an, ao float64
	_ = D
	r = m.G0
	a = r - 2512
	m.G0 = a
	if 33030144 <= uint32(a+464) {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(s-(a+464)) < 131073 {
		goto b
	}
	Fn8678(m, a+464)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = e
	u = *(*int32)(unsafe.Add(b, _consts[0]))
	c = u + l1
	aj = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = aj
	g = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = g
	H = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = H
	Fn10157(m, a+432, a+224, 622176, 5444376)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+440))
	if h == 0 {
		goto c
	}
	if h != 7 {
		goto e
	}
	ak = *(*float64)(unsafe.Add(b, uint32(a)+432))
	if base.I32_trunc_sat_f64_u(ak) == 0 {
		goto c
	}
e:
	f = *(*int32)(unsafe.Add(b, _consts[7]))
	w = Fn10113(m, f+7285, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = base.F64_convert_i32_u(w)
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	I = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = K
	Fn9892(m, a+400, a+208, a+192)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = al
	j = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	L = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = L
	Fn10157(m, a+400, a+176, 435984, 5444448)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = O
	k = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	am = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = k
	P = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = P
	Fn10157(m, a+384, a+160, 111736, 5444520)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+392))
	if Q&4294967167 != 67 {
		goto f
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = S
d:
	l = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = 4672772685443366912
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = 4693958350365261824
	Fn10143(m, a+352, 3, a+288)
	b = m.M
	V = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aa
	Fn9870(m, a+336, a+128, a+112, a+96)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ab = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	an = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ab
	ao = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = ao
	p = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = p
	ac = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ac
	Fn10157(m, a+400, a+80, 3152, 5444592)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn10113(m, f+7278, l1)
	b = m.M
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	ad = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	af = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a))) = ai
	Fn7122(m, a+240, a+64, E, a+48, a+32, a+16, a)
	b = m.M
	F = m.ExcPending
	if F == 0 {
		q = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = q
		*(*int64)(unsafe.Add(b, uint32(l0))) = q
		m.G0 = a + 2512
		return
	}
a:
	return
c:
	Fn10017(m, 42, 97192)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = U
	Fn9072(m, a+336, a+144)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, H, i, I, J, j, K, c, k, e, L, f, h int32
	var N, l, n, o, O, P, Q, g, p, R, S, T, U, V int32
	var d, q, r, W, X, s, Y, Z, aa, ab, ac, ad, ae, t, u, af int64
	var ag, ah, ai, aj, ak, v, al, w, x, y, z, am, an, ao, ap, A int64
	var B, aq, ar, as, at int64
	var C, D, au, av, aw float64
	E = m.G0
	b = E - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	q = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	Fn9906(m, b+320, b+240, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(s+-1) {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*float64)(unsafe.Add(a, uint32(b)+320))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		c = i
		goto d
	}
	g = i
b:
	p = g + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	aw = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	Fn10157(m, b+288, b+112, 376, 3202440)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	Fn8763(m, b+272, b+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	z = 4687662271906709504
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	am = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	Fn9218(m, b+288, b+80, b+64, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		m.G0 = b + 2432
		return
	}
a:
	return
h:
	Fn10017(m, 42, 96824)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = 0
	au = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 7 {
		goto i
	}
	e = k
j:
	if e == 0 {
		f = k
		goto k
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = L
k:
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if f == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[49])))
	if int32(uint32(h)>>16) != f {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + N
	n = h & 65535
	o = n << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	av = *(*float64)(unsafe.Add(a, uint32(l+o+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = av
f:
	t = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	Fn9881(m, b+352, b+176, b+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if ab == 0 {
		goto h
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	Fn9166(m, b+336, b+144, 127912, b+128, 3202368, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = c
	goto b
g:
	if s == 0 {
		I = *(*int32)(unsafe.Add(a, _consts[0]))
		g = I
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	J = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	K = Fn10003(m, b+208)
	a = m.M
	if K == J {
		g = j
		goto b
	}
	c = j
	goto d
i:
	e = base.I32_trunc_sat_f64_u(au)
	goto j
e:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	Fn9162(m, b+288, b+192, 277704, 3202296)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn7294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, e, j, d, f, F, k, G, H, I, J, K, L int32
	var N, O, c, l, n, P, o, p, Q, q, r, R, S int32
	var T, U, s, V, W, X, t, u, Y, Z, aa, ab, ac, ad, ae, af int64
	var v, g, ag, w, x, h, ah, y, z, i, ai, A, B int64
	var aj, ak, al, am, an, ao, ap float64
	C = m.G0
	b = C - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	e = Fn10114(m, l1, 3)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	j = 2
	Fn9120(m, b+320, j)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+320))
	f = d + base.I32_trunc_sat_f64_u(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(F)
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if k != 0 {
		goto c
	}
	G = Fn10115(m, 208768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(G)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Fn9394(m, b+304, b+192, 2187600, b+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	u = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	Fn9304(m, b+304, b+160, b+144, b+128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = Fn10113(m, K+1118, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(L)
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N == J {
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	Fn9166(m, b+336, b+112, 6328, b+96, 2905800, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	c = d + e
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(l)
	n = d + l
	v = int64(*(*uint8)(unsafe.Add(a, uint32(n)+704)))
	ak = *(*float64)(unsafe.Add(a, uint32(n)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn9881(m, b+256, b+80, b+64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+256))
	w = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = al
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(o)
	p = d + o
	x = int64(*(*uint8)(unsafe.Add(a, uint32(p)+720)))
	am = *(*float64)(unsafe.Add(a, uint32(p)+712))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn9881(m, b+256, b+48, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+256))
	y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = an
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(q)
	r = d + q
	z = int64(*(*uint8)(unsafe.Add(a, uint32(r)+736)))
	ao = *(*float64)(unsafe.Add(a, uint32(r)+728))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	Fn9881(m, b+256, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+256))
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ap
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2400
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(k)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, y, z, f, A, B, i, g, C, D, d, E, F int32
	var G, j, h, H, I, e int32
	var c, J, K, k, L, N, O, l, P, Q, n, R, S, T, U, V int64
	var W, X, Y, Z, aa, o, ab, ac, ad, ae, af, p, q, ag, ah, ai int64
	var aj, ak, al, am, an int64
	var ao, r, s, ap, t, u float64
	v = m.G0
	b = v - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+384)) < 131073 {
		goto d
	}
	Fn8678(m, b+384)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	Fn10157(m, b+368, b+240, 111688, 5215704)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = z + l1
	ao = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ao
	k = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	L = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	r = *(*float64)(unsafe.Add(a, uint32(b)+368))
	l = *(*int64)(unsafe.Add(a, uint32(b)+376))
	Fn9878(m, b+336, b+224, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	Fn10157(m, b+320, b+192, 111688, 5215776)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+328))
	s = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if l != 1 {
		goto f
	}
	d = base.B2i32(n == 1) & base.F64_eq(r, s)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto e
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	Fn10157(m, b+304, b+112, 128088, 5215848)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ap
	o = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	Fn9878(m, b+272, b+96, b+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	Fn10157(m, b+256, b+64, 128088, 5215920)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+304))
	p = *(*int64)(unsafe.Add(a, uint32(b)+264))
	u = *(*float64)(unsafe.Add(a, uint32(b)+256))
	q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if q != 1 {
		goto g
	}
	e = base.B2i32(p == 1) & base.F64_eq(t, u)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(e)
e:
	m.G0 = b + 2432
	return
a:
	return
f:
	i = base.I32_wrap_i64(n)
	g = base.I32_wrap_i64(l)
	if g&-129 != 67 {
		goto h
	}
	if i&-129 == 67 {
		R = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
		S = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
		T = *(*int64)(unsafe.Add(a, uint32(b)+320))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
		U = *(*int64)(unsafe.Add(a, uint32(b)+328))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
		C = Fn10130(m, b+144, b+128)
		a = m.M
		d = C
		goto c
	}
h:
	if g != i {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto e
	}
	if g == 4 {
		V = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
		W = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
		X = *(*int64)(unsafe.Add(a, uint32(b)+320))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
		Y = *(*int64)(unsafe.Add(a, uint32(b)+328))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
		D = Fn10146(m, b+176, b+160)
		a = m.M
		d = base.B2i32(D == 0)
		goto c
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(r) == base.I32_trunc_sat_f64_u(s))
	goto c
g:
	j = base.I32_wrap_i64(p)
	h = base.I32_wrap_i64(q)
	if h&-129 != 67 {
		goto i
	}
	if j&-129 == 67 {
		ag = *(*int64)(unsafe.Add(a, uint32(b)+312))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
		ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b))) = ai
		aj = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
		H = Fn10130(m, b+16, b)
		a = m.M
		e = H
		goto b
	}
i:
	if h != j {
		e = 0
		goto b
	}
	if h == 4 {
		ak = *(*int64)(unsafe.Add(a, uint32(b)+312))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
		al = *(*int64)(unsafe.Add(a, uint32(b)+304))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
		am = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
		an = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
		I = Fn10146(m, b+48, b+32)
		a = m.M
		e = base.B2i32(I == 0)
		goto b
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(t) == base.I32_trunc_sat_f64_u(u))
	goto b
}
func Fn7461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, b, y, z, A, B, C, D, E, F, G, H, f, g, c, h int32
	var I, J, K int32
	var d, i, j, k, l, L, N, n, O, P, e, Q, o, p, R, S int64
	var T, U, V, W, q, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var r, ai, aj, ak, al, am, an, ao, ap, aq, s int64
	var t, u, ar, as, v, w, at, au, av float64
	x = m.G0
	b = x - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	i = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if i != d {
		k = i
		goto i
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l5))) = 4607182418800017408
	k = j
i:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(l+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto d
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2336
	return
a:
	return
d:
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto e
	}
	if n != 7 {
		goto k
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto e
	}
k:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Fn10157(m, b+256, b+176, 207456, 3079752)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	if e == 0 {
		goto l
	}
	if e != 7 {
		goto f
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(as) != 0 {
		goto f
	}
l:
	Fn9120(m, b+224, 2)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn9166(m, b+224, b+160, 207456, b+144, 3079824, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
f:
	q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(q+-1) {
		goto n
	}
	v = *(*float64)(unsafe.Add(a, uint32(l5)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto g
	}
h:
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	at = *(*float64)(unsafe.Add(a, uint32(l5)))
	au = *(*float64)(unsafe.Add(a, uint32(l4)))
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	f = 2
	Fn9120(m, b+240, f)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(b)+240))
	c = g + base.I32_trunc_sat_f64_u(av)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = au
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = at
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	if h != 0 {
		goto o
	}
	I = Fn10115(m, 267800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(I)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	ai = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	Fn9394(m, b+224, b+64, 2213448, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
p:
	al = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	Fn9304(m, b+224, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
j:
	if l == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	A = Fn10003(m, b+192)
	a = m.M
	if A == 0 {
		goto b
	}
	goto d
m:
	Fn10017(m, 42, 96824)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96968)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn9873(m, b+224, b+112, b+96, b+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
n:
	if q == 0 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	E = Fn10003(m, b+128)
	a = m.M
	if E == 0 {
		goto h
	}
	goto g
o:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto p
}
func Fn7489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, k, l, f, n, z, A, B, C, D, E, o, d int32
	var F, G, H, p, I, J, K int32
	var g, L, N, q, r, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, ac, ad, ae, af, s, ag, ah, e, ai, h, t, aj, ak int64
	var i, al, am, an, ao, ap, aq, ar, as int64
	var at, c, u, au, v, av, j float64
	w = m.G0
	b = w - 2336
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+256)) < 131073 {
		goto d
	}
	Fn8678(m, b+256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*float64)(unsafe.Add(a, uint32(l3)))
	l = base.I32_trunc_sat_f64_u(at)
	f = k + l
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	c = float64(0)
j:
	if n == 72 {
		goto k
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	Fn9872(m, b+2320, b+176)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	q = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = u
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = r
	if q != r {
		goto l
	}
	if base.F64_lt(c, u) != 0 {
		goto e
	}
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2336
	return
a:
	return
b:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn7471(m, b+2320, b, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto j
m:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	d = base.I32_trunc_sat_f64_u(c)
n:
	if 2147483646 < uint32(d) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(F) <= uint32(d) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(G) <= uint32(d) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(k+H+d<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto o
	}
	j = base.F64_reinterpret_i64(e)
	i = 1
i:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = j
	goto b
k:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(c, base.F64_convert_i32_u(E)) != 0 {
		goto m
	}
	goto f
e:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = c
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = T
	if n&-129 != 67 {
		goto p
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Fn9060(m, b+2320, b+96, b+80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	goto b
l:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	A = Fn10149(m, b+160, b+144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != -1 {
		goto f
	}
	goto e
p:
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	Fn9878(m, b+2320, b+128, b+112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	goto b
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto q
	}
	o = 0
r:
	d = o
	goto n
q:
	o = -1
	goto r
h:
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn9878(m, b+208, b+64, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(l)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	Fn9424(m, b+2320, b+32, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	av = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	j = av
	i = ak
	goto i
o:
	if e&4398046511104 == 0 {
		goto s
	}
	p = b + 2320
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	au = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	v = au
	h = ai
t:
	if base.I32_wrap_i64(h) != 0 {
		j = v
		i = h
		goto i
	}
	goto c
s:
	v = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	h = int64(uint64(e)>>43) & 255
	goto t
}
func Fn7576(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, f, d, z, A, B, C, D, i, c, j, E, F int32
	var g, G, H, I, e, J int32
	var k, l, K, L, N, n, O, P, o, Q, R, S, T, U, V, W int64
	var X, Y, p, Z, aa, ab, ac, ad, q, r, ae, af, s, ag, ah, ai int64
	var aj, ak, al, am int64
	var an, t, u, ao, ap, aq, ar, as, h, v, at float64
	w = m.G0
	b = w - 2368
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = f + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	an = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	Fn9900(m, b+288, b+208, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(n+-1) {
		goto h
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+288))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) != 1 {
		goto b
	}
	e = b + 288
f:
	al = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	m.G0 = b + 2368
	return
a:
	return
g:
	Fn10017(m, 42, 96968)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto g
	}
	if o != 7 {
		goto i
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto g
	}
i:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	Fn10157(m, b+2352, b+160, 97528, 2903208)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	S = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn10157(m, b+272, b+144, 3152, 2903280)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	Fn10157(m, b+2352, b+128, 128032, 2903352)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	X = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	i = 3
	Fn9120(m, b+256, i)
	a = m.M
	ar = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c = f + base.I32_trunc_sat_f64_u(ar)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ap
	as = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = as
	Y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aq
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	if j != 0 {
		goto j
	}
	E = Fn10115(m, 207416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(E)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	Fn9394(m, b+2352, b+112, 2185152, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
k:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	h = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = base.I64_extend_i32_u(g) & 255
	if 1 < uint32((g+-1)&255) {
		goto l
	}
	v = float64(0)
	if base.F64_gt(h, v)|base.F64_lt(h, v) == 1 {
		goto c
	}
d:
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	at = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	Fn9901(m, b+2352, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = b + 256
	goto f
h:
	if n == 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	A = Fn10003(m, b+176)
	a = m.M
	if A == 0 {
		goto b
	}
	e = b + 288
	goto f
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	goto k
c:
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	ae = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	Fn9166(m, b+2352, b+64, 128032, b+48, 2185224, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
l:
	if g&255 == 0 {
		goto d
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	G = Fn10003(m, b+80)
	a = m.M
	if G == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn7691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F, g, h, c, i, G, H, I int32
	var d, J, K, L, N, j, O, P, k, l, Q, R, S, T, U, V int64
	var e, f, W, X, Y, Z, aa, ab, n, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am int64
	var an, o, p, ao, ap, aq float64
	q = m.G0
	b = q - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	Fn10157(m, b+336, b+224, 710344, 5634960)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if u != 72 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+336))
	w = *(*int32)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(an))))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(w)
f:
	j = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(j+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+320))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto c
	}
d:
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	Fn10157(m, b+256, b+144, 721928, 5635104)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	Fn10157(m, b+304, b+128, 455464, 5635176)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Fn10157(m, b+256, b+112, 3152, 5635248)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+256))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn10157(m, b+256, b+96, 710344, 5635320)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+256))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+264))
	g = 2
	Fn9120(m, b+288, g)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c = h + base.I32_trunc_sat_f64_u(aq)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ap
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ao
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	if i != 0 {
		goto h
	}
	G = Fn10115(m, 757800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(G)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn9394(m, b+256, b+80, 2503968, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
j:
	m.G0 = b + 2400
	return
a:
	return
e:
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	Fn9872(m, b+320, b+208)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto k
	}
	k = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	l = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	Fn9166(m, b+304, b+176, 268408, b+160, 5635032, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto j
g:
	if j == 0 {
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	y = Fn10003(m, b+192)
	a = m.M
	if y == 0 {
		goto d
	}
	goto c
k:
	Fn10017(m, 42, 96824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto i
}
func Fn7780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, e, j, d, f, F, k, G, H, I, J, K, L int32
	var N, O, c, l, n, P, o, p, Q, q, r, R, S int32
	var T, U, s, V, W, X, t, u, Y, Z, aa, ab, ac, ad, ae, af int64
	var v, g, ag, w, x, h, ah, y, z, i, ai, A, B int64
	var aj, ak, al, am, an, ao, ap float64
	C = m.G0
	b = C - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	e = Fn10114(m, l1, 3)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	j = 2
	Fn9120(m, b+320, j)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+320))
	f = d + base.I32_trunc_sat_f64_u(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(F)
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	if k != 0 {
		goto c
	}
	G = Fn10115(m, 317920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(G)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Fn9394(m, b+304, b+192, 2228352, b+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	u = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	Fn9304(m, b+304, b+160, b+144, b+128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = Fn10113(m, K+2538, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(L)
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N == J {
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	Fn9166(m, b+336, b+112, 6328, b+96, 3667920, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	c = d + e
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(l)
	n = d + l
	v = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1600)))
	ak = *(*float64)(unsafe.Add(a, uint32(n)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn9881(m, b+256, b+80, b+64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+256))
	w = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = al
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(o)
	p = d + o
	x = int64(*(*uint8)(unsafe.Add(a, uint32(p)+1616)))
	am = *(*float64)(unsafe.Add(a, uint32(p)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn9881(m, b+256, b+48, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+256))
	y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = an
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(q)
	r = d + q
	z = int64(*(*uint8)(unsafe.Add(a, uint32(r)+1632)))
	ao = *(*float64)(unsafe.Add(a, uint32(r)+1624))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	Fn9881(m, b+256, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+256))
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ap
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2400
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(k)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7835(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, e, x, d, y, z, f, A, g, B, C, D, E int32
	var h, F, G, H, i, I, J, j, K int32
	var c, L, N, k, O, P, Q, R, S, l, T, U, V, W, X, n int64
	var Y, Z, aa, ab, o, ac, ad, ae, af, ag, ah, ai, p, aj, ak, al int64
	var am, an, q, ao, ap, aq, r int64
	var ar, as, at, s, t, au, av, aw float64
	u = m.G0
	b = u - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e == 81 {
		goto f
	}
	if e != 72 {
		goto g
	}
	x = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ar))+12))
	if y == x {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	Fn10157(m, b+384, b+144, 435952, 3745392)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = d + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(f)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	as = *(*float64)(unsafe.Add(a, uint32(f)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = as
	O = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn9870(m, b+320, b+128, b+112, b+96)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 2448
	return
a:
	return
c:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	j = J + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(j)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	aw = *(*float64)(unsafe.Add(a, uint32(j)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aw
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	Fn9055(m, b+368, b+176, b+160)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn10157(m, b+352, b+48, 435952, 6215208)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	i = H + l1
	av = *(*float64)(unsafe.Add(a, uint32(i)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = av
	p = int64(*(*uint8)(unsafe.Add(a, uint32(i)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	Fn9870(m, b+288, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
f:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	Fn8778(m, b+304, b+272)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(n+-1) {
		goto i
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+304))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto d
	}
	goto c
h:
	g = d + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(g)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	at = *(*float64)(unsafe.Add(a, uint32(g)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = at
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	Fn8739(m, b+320, b+80, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
d:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	Fn10157(m, b+336, b+240, 435952, 6215136)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	h = E + l1
	au = *(*float64)(unsafe.Add(a, uint32(h)+392))
	o = int64(*(*uint8)(unsafe.Add(a, uint32(h)+400)))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = au
	ad = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	Fn9870(m, b+368, b+224, b+208, b+192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	if n == 0 {
		goto c
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	C = Fn10003(m, b+256)
	a = m.M
	if C == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn7994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, e, j, d, f, F, k, G, H, I, J, K, L int32
	var N, O, c, l, n, P, o, p, Q, q, r, R, S int32
	var T, U, s, V, W, X, t, u, Y, Z, aa, ab, ac, ad, ae, af int64
	var v, g, ag, w, x, h, ah, y, z, i, ai, A, B int64
	var aj, ak, al, am, an, ao, ap float64
	C = m.G0
	b = C - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	e = Fn10114(m, l1, 3)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	j = 2
	Fn9120(m, b+320, j)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+320))
	f = d + base.I32_trunc_sat_f64_u(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(F)
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	if k != 0 {
		goto c
	}
	G = Fn10115(m, 490304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(G)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Fn9394(m, b+304, b+192, 2299704, b+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	u = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	Fn9304(m, b+304, b+160, b+144, b+128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = Fn10113(m, K+4291, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(L)
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N == J {
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	Fn9166(m, b+336, b+112, 490328, b+96, 4374456, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	c = d + e
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(l)
	n = d + l
	v = int64(*(*uint8)(unsafe.Add(a, uint32(n)+2928)))
	ak = *(*float64)(unsafe.Add(a, uint32(n)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn9881(m, b+256, b+80, b+64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+256))
	w = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = al
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(o)
	p = d + o
	x = int64(*(*uint8)(unsafe.Add(a, uint32(p)+3120)))
	am = *(*float64)(unsafe.Add(a, uint32(p)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn9881(m, b+256, b+48, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+256))
	y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = an
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(q)
	r = d + q
	z = int64(*(*uint8)(unsafe.Add(a, uint32(r)+3136)))
	ao = *(*float64)(unsafe.Add(a, uint32(r)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	Fn9881(m, b+256, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+256))
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ap
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2400
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(k)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8130(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, p, D, q, r, c, s, i, E, F, G, t, H int32
	var I, J, K, L, N, O int32
	var f, P, Q, u, R, S, d, T, j, v, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, g, ai, aj, ak, al, k, am, an int64
	var ao int64
	var e, ap, aq, w, ar, l, n, x, o, y, z, h float64
	A = m.G0
	b = A - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+240)) < 131073 {
		goto g
	}
	Fn8678(m, b+240)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
h:
	R = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	Fn10157(m, b+192, b+160, 433496, 3723792)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if q != 72 {
		goto k
	}
	if u != 1 {
		goto d
	}
	if base.F64_gt(e, float64(-1))&base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		c = base.I32_trunc_sat_f64_u(e)
		goto l
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto m
	}
	r = 0
n:
	c = r
l:
	if 2147483646 < uint32(c) {
		goto i
	}
	if base.F64_ne(e, base.F64_convert_i32_u(c)) != 0 {
		goto i
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+192))
	s = base.I32_trunc_sat_f64_u(ap)
	i = p + s
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(E) <= uint32(c) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(F) <= uint32(c) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int64)(unsafe.Add(a, uint32(p+G+c<<3)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto o
	}
	n = base.F64_reinterpret_i64(d)
p:
	x = float64(0)
	if base.F64_gt(n, x)|base.F64_lt(n, x) != 1 {
		goto e
	}
q:
	h = float64(1)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2304
	return
a:
	return
e:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn10157(m, b+208, b+16, 317016, 3723720)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	am = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	if 1 < uint64(k+-1) {
		goto r
	}
	o = float64(0)
	y = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(y, o)|base.F64_lt(y, o) == 1 {
		goto h
	}
	h = o
	goto f
s:
	if g == 0 {
		goto e
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	L = Fn10003(m, b+32)
	a = m.M
	if L != 0 {
		goto q
	}
	goto e
j:
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = g
	if 1 < uint64(g+-1) {
		goto s
	}
	n = l
	goto p
c:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	l = ar
	g = ah
	goto j
d:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn9878(m, b+2288, b+112, b+96)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
k:
	if q&-129 != 67 {
		goto d
	}
	if u != 1 {
		goto d
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	Fn9060(m, b+2288, b+144, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
m:
	r = -1
	goto n
i:
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn9878(m, b+2288, b+80, b+64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(s)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	U = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn9424(m, b+2288, b+48, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
o:
	if d&4398046511104 == 0 {
		goto t
	}
	t = b + 2288
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	T = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	w = aq
	j = T
u:
	if base.I32_wrap_i64(j) != 0 {
		l = w
		g = j
		goto j
	}
	goto b
t:
	w = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	j = int64(uint64(d)>>43) & 255
	goto u
r:
	z = float64(0)
	if k == 0 {
		h = z
		goto f
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	O = Fn10003(m, b)
	a = m.M
	if O != 0 {
		goto h
	}
	h = z
	goto f
}
func Fn8975(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, g, y, T, z, A, l, B, U, n, h, c, C, j, V int32
	var W, X, Y, D, Z, E, o, F, aa, p, q, s, G, H, I, J int32
	var t, ab, ac, ad, K, u, ae int32
	var af, k, v, w, L, N, r, d, ag, f float64
	var ah, ai, x, i, O, aj, ak, al, P, am, an, ao, Q, R, ap, aq int64
	var ar, as, e, at int64
	S = m.G0
	b = S - 208
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g&-129 == 67 {
		goto e
	}
	if g < 6 {
		goto e
	}
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = base.I32_trunc_sat_f64_u(af)
	if base.B2i32(g == 7)&base.B2i32(y == 0) != 0 {
		goto e
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	Fn9188(m, b+192, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto f
	}
	l = base.I32_trunc_sat_f64_s(k)
m:
	B = Fn10106(m, 0, l)
	a = m.M
	if l < 1 {
		goto n
	}
	U = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	h = n + y
	c = U
o:
	if 80 < g {
		goto p
	}
	if g == 67 {
		goto g
	}
	if base.B2i32(g == 72) == 0 {
		goto h
	}
	v = base.F64_convert_i32_s(c)
	if -1 < c {
		j = c
		goto q
	}
	if base.F64_gt(v, float64(0)) != 0 {
		goto r
	}
	C = 0
s:
	j = C
q:
	if 2147483646 < uint32(j) {
		goto i
	}
	if base.F64_ne(v, base.F64_convert_i32_u(j)) != 0 {
		goto i
	}
	w = float64(0)
	x = 0
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(V) <= uint32(j) {
		f = w
		e = x
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(W) <= uint32(j) {
		f = w
		e = x
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int64)(unsafe.Add(a, uint32(n+X+j<<3)))
	if i == 0 {
		f = w
		e = x
		goto a
	}
	if 18444492273895866367 < uint64(i) {
		goto t
	}
	f = base.F64_reinterpret_i64(i)
	e = 1
a:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	at = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	Fn10120(m, b+192, B, b)
	a = m.M
	K = c + 1
	if K < c {
		goto u
	}
	u = K
v:
	if u < l {
		c = u
		goto o
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(B)
	m.G0 = b + 208
	return
e:
	Fn10017(m, 42, 26232)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
f:
	if base.F64_lt(k, float64(0)) != 0 {
		goto w
	}
	z = 2147483647
x:
	if base.F64_ne(k, k) != 0 {
		goto y
	}
	A = z
z:
	l = A
	goto m
w:
	z = -2147483648
	goto x
y:
	A = 0
	goto z
c:
	as = *(*int64)(unsafe.Add(a, uint32(b)+200))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+192))
	f = ag
	e = as
	goto a
h:
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(c)
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	Fn9290(m, b+192, b+32, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto c
A:
	L = base.F64_convert_i32_s(c)
	if -1 < c {
		o = c
		goto B
	}
	if base.F64_gt(L, float64(0)) != 0 {
		goto C
	}
	E = 0
D:
	o = E
B:
	N = float64(0)
	Q = 0
	if base.F64_ne(L, base.F64_convert_i32_u(o)) != 0 {
		f = N
		e = Q
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if F != -1 {
		t = F
		goto j
	}
	r = float64(0)
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	q = *(*int32)(unsafe.Add(a, uint32(n+(aa-p)+-4)))
	if q < 0 {
		d = r
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < s {
		goto E
	}
	if q < p {
		d = r
		goto d
	}
	G = q - p
	if 0 <= G {
		H = G
		goto k
	}
	d = r
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto l
	}
	t = base.I32_trunc_sat_f64_s(d)
j:
	if uint32(t) <= uint32(o) {
		f = N
		e = Q
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n+ab+o)+4)))
	f = base.F64_convert_i32_u(ac)
	e = 1
	goto a
i:
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = v
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	Fn9290(m, b+192, b+64, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto c
t:
	if i&4398046511104 == 0 {
		goto F
	}
	D = b + 192
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	goto c
g:
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(c)
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	al = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	Fn9060(m, b+192, b+96, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto c
p:
	if g == 81 {
		goto A
	}
	if base.B2i32(g == 195) == 0 {
		goto h
	}
	goto g
r:
	C = -1
	goto s
F:
	f = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	e = int64(uint64(i)>>43) & 255
	goto a
C:
	E = -1
	goto D
k:
	d = base.F64_convert_i32_u(H)
	goto d
E:
	if q < s+p {
		d = r
		goto d
	}
	H = s
	goto k
l:
	if base.F64_lt(d, float64(0)) != 0 {
		goto G
	}
	I = 2147483647
H:
	if base.F64_ne(d, d) != 0 {
		goto I
	}
	J = I
J:
	t = J
	goto j
G:
	I = -2147483648
	goto H
I:
	J = 0
	goto J
u:
	u = 2147483647
	goto v
}
func Fn9497(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, r, ac, ad, k, ae, C, l, D, E, F, af, d, g, ag int32
	var ah, ai, s, aj, G, t, n, ak, al, H, am, an, ao, ap, I, J int32
	var u, o, aq, ar, as, K, at, e, h, au, av, aw, v, ax, L, w int32
	var p, ay, az, N, aA, aB, aC, aD, q, O, P, x, y, Q, aE, R int32
	var aF, aG, i, S, aH, aI, aJ, aK, aL, T, U, aM int32
	var aN, V, aO, z, aP, aQ, f, j, W, X, c, A float64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, Y, a0, a1, a2, a3, Z, a4 int64
	var a5, a6, a7, aa, B int64
	_, _, _, _, _, _ = ah, am, ap, av, aA, aD
	ab = m.G0
	b = ab - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 7 {
		goto k
	}
	if r == 67 {
		goto l
	}
	if r != 0 {
		goto e
	}
	Fn10017(m, 42, 54224)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = base.I32_trunc_sat_f64_u(z)
	aH = *(*int32)(unsafe.Add(a, uint32(i+S)))
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aI != 1 {
		goto m
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l2)))
	f = aP
n:
	j = float64(0)
	if base.F64_gt(f, j)|base.F64_lt(f, j) != 1 {
		c = j
		goto c
	}
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto o
	}
	c = f
c:
	aa = 195
	if base.F64_lt(c, float64(0)) != 0 {
		A = j
		B = aa
		goto f
	}
	if base.F64_ge(c, base.F64_convert_i32_s(aH)) != 0 {
		A = j
		B = aa
		goto f
	}
	aK = 1
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	T = Fn10049(m, aL, 67)
	a = m.M
	U = i + T
	*(*int32)(unsafe.Add(a, uint32(U))) = aK
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(c, c), base.F64_convert_i32_u(S))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(aM)
	A = base.F64_convert_i32_u(T)
	B = 67
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 48
	return
p:
	Fn10017(m, 42, 54224)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	i = aF
	z = aO
	goto b
e:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aR&4294967167 != 67 {
		goto q
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
r:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aX
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae != 195 {
		i = k
		z = V
		goto b
	}
	C = k + base.I32_trunc_sat_f64_u(V)
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	D = l << 1
	E = D + 6
	if uint32(E) < 8193 {
		goto s
	}
	F = 67
	af = m.G0
	d = af - 32
	m.G0 = d
	g = E
g:
	ag = *(*int32)(unsafe.Add(a, _consts[57]))
	if ag != 0 {
		goto t
	}
	Fn10023(m)
	a = m.M
	goto g
k:
	aN = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aN) == 0 {
		goto p
	}
	goto e
a:
	return
q:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	Fn9072(m, b+32, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto r
d:
	O = k + q
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	if l == 0 {
		goto u
	}
	P = 4
	x = O + P
	y = C + P
	Q = l
v:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(aE)
	R = Q + -1
	if R != 0 {
		x = x + 2
		y = y + 1
		Q = R
		goto v
	}
u:
	i = k
	z = base.F64_convert_i32_u(q)
	goto b
s:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+13)>>3))+uint32(_consts[58]))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[24]))))
	u = I * 12
	o = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[25])))
	aq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[26])))
	if uint32(aq) <= uint32(o) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[25]))) = o + J
	ar = *(*int32)(unsafe.Add(a, _consts[27]))
	as = 67
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(o)>>4)))) = uint8(as)
	q = o
	goto d
x:
	q = H
	goto d
y:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = an
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	a1 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(a1) >> 20)
	ao = *(*int32)(unsafe.Add(a, _consts[38]))
	ap = Fn9991(m, ao, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 32
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[25]))) = n + G
	al = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(n)>>4)))) = uint8(F)
	H = n
	goto h
t:
	ah = 0
	aY = *(*int64)(unsafe.Add(a, _consts[61]))
	aZ = *(*int64)(unsafe.Add(a, _consts[62]))
	Y = aY + aZ
	a0 = Fn10050(m)
	a = m.M
	if Y < a0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, _consts[61])) = 0
	Fn10051(m, Y)
	a = m.M
A:
	if !(uint32(g) < 8193) {
		ai = Fn10052(m, g, F)
		a = m.M
		H = ai
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[58]))))
	aj = Fn10048(m, s)
	a = m.M
	if aj == 0 {
		goto y
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[24]))))
	t = s * 12
	n = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[25])))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[26])))
	if uint32(ak) <= uint32(n) {
		g = G
		goto g
	}
	goto z
w:
	K = 67
	at = m.G0
	e = at - 32
	m.G0 = e
	h = J
i:
	au = *(*int32)(unsafe.Add(a, _consts[57]))
	if au != 0 {
		goto B
	}
	Fn10023(m)
	a = m.M
	goto i
C:
	q = N
	goto d
D:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aB
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	a5 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a5) >> 20)
	aC = *(*int32)(unsafe.Add(a, _consts[38]))
	aD = Fn9991(m, aC, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = e + 32
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[25]))) = p + L
	az = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(p)>>4)))) = uint8(K)
	N = p
	goto j
B:
	av = 0
	a2 = *(*int64)(unsafe.Add(a, _consts[61]))
	a3 = *(*int64)(unsafe.Add(a, _consts[62]))
	Z = a2 + a3
	a4 = Fn10050(m)
	a = m.M
	if Z < a4 {
		goto F
	}
	*(*int64)(unsafe.Add(a, _consts[61])) = 0
	Fn10051(m, Z)
	a = m.M
F:
	if !(uint32(h) < 8193) {
		aw = Fn10052(m, h, K)
		a = m.M
		N = aw
		goto j
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[58]))))
	ax = Fn10048(m, v)
	a = m.M
	if ax == 0 {
		goto D
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[24]))))
	w = v * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[25])))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[26])))
	if uint32(ay) <= uint32(p) {
		h = L
		goto i
	}
	goto E
m:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	Fn9062(m, b+32, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+32))
	f = aQ
	goto n
o:
	W = float64(0)
	X = base.F64_trunc(f)
	if base.F64_eq(X, W) != 0 {
		c = W
		goto c
	}
	c = X
	goto c
}
func Fn9696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, f, C, D, E, F int32
	var c, g, h, G, H, I, J, K, L, N, O, e, P, Q, R, S int64
	var T, U, i, V, W, j, k, X, Y, Z, aa, l, n, ab, ac, o int64
	var d, p, q, ad, ae, af, ag int64
	var ah, ai, r, s, aj float64
	t = m.G0
	b = t - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+528)) < 131073 {
		goto d
	}
	Fn8678(m, b+528)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	g = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	Fn9646(m, l0, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x != 0 {
		goto f
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		goto e
	}
f:
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	Fn9768(m, b+432, b+208)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z != 7 {
		goto g
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(ai) == 0 {
		goto b
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	Fn9870(m, b+416, b+192, b+176, b+160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(i+-1) {
		goto h
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+416))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto b
	}
e:
	m.G0 = b + 2576
	return
a:
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f < 6 {
		goto c
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aj) == 0) != 0 {
		goto c
	}
	if f|128 == 195 {
		goto c
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	k = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	Fn9293(m, b+512, b+128, b+112)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	n = 4697652743794327552
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	ab = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn9233(m, b+496, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	q = 4680773281802878976
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	ad = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn9122(m, b+352, b+64, b+48, b+32, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	Fn10015(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if i == 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	B = Fn10003(m, b+144)
	a = m.M
	if B != 0 {
		goto e
	}
	goto b
c:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aa
	goto i
}
func Fn9940(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, d, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y int32
	var c, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, e, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, av int64
	var aw, f, g float64
	h = m.G0
	b = h - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+416)) < 131073 {
		goto d
	}
	Fn8678(m, b+416)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 80 < d {
		goto f
	}
	if d == 67 {
		goto g
	}
	if d == 72 {
		goto h
	}
i:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	Fn10157(m, b+368, b+48, 1236680, 6362456)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 2464
	return
a:
	return
j:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	Fn8778(m, b+352, b+336)
	a = m.M
	e = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(e+-1) {
		goto k
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+352))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto c
	}
e:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	Fn9176(m, b+400, b+240, b+224)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
l:
	am = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto b
h:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(aw))+12))
	if p == n {
		goto m
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	Fn10157(m, b+384, b+176, 1236680, 6356768)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Fn9870(m, b+400, b+160, b+144, b+128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
n:
	U = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto b
g:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn9496(m, l0, b+80, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
f:
	if d == 81 {
		goto j
	}
	if d != 195 {
		goto i
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	Fn9076(m, l0, b+208, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
m:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	Fn8722(m, b+400, b+112, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto n
c:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	Fn10157(m, b+384, b+304, 1236680, 6356840)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	Fn9870(m, b+400, b+288, b+272, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto l
k:
	if e == 0 {
		goto e
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	t = Fn10003(m, b+320)
	a = m.M
	if t == 0 {
		goto e
	}
	goto c
	goto c
}
