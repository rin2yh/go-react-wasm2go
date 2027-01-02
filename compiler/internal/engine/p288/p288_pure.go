package p288

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p287"
	"unsafe"
)

func Fn252(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, e, d, A, B, C, D, E, F, f, g, i, G int32
	var H, I, J, K, j, L, N, O int32
	var c, k, P, Q, R, l, S, T, U, V, W, X, Y, n, Z, aa int64
	var ab, ac, ad, o, p, ae, af, ag, ah, h, ai, q, r, s, t, u int64
	var aj, ak, al, am, an, ao, ap, v int64
	var aq, ar, as, w, at float64
	x = m.G0
	b = x - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	c = 0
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	P = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Fn10157(m, b+416, b+272, 710344, 5807112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if B != 72 {
		goto d
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+416))
	C = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ar))+12))
	if C == 0 {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	Fn10157(m, b+320, b+192, 111680, 5807184)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = as
	l = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	S = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	Fn9870(m, b+384, b+176, b+160, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	w = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	ai = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	Fn10157(m, b+320, b+80, 710344, 5807256)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	j = e + K
	at = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = at
	s = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	t = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	Fn8818(m, b+320, b+64, b+48, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	if h != 0 {
		goto f
	}
	Fn10017(m, 42, 96824)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	Fn10157(m, b+352, b+256, 111680, 6312120)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	ae = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	Fn9870(m, b+400, b+240, b+224, b+208)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
e:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	f = Fn10049(m, F, 72)
	a = m.M
	g = e + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	i = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Fn10109(m, f, i, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(f)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	Z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	Fn9301(m, b+384, b+112, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
f:
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn9166(m, b+336, b+16, 392, b, 5807328, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2496
	return
}
func Fn380(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, i, d, e, F, j, G, H, I, f, g, k, J int32
	var l, K, L, N, O, P, Q, R int32
	var c, n, S, T, U, V, W, o, X, Y, Z, p, q, r, s, aa int64
	var ab, ac, ad, t, ae, af, u, ag, ah, ai, aj, h, ak, al, am, v int64
	var w, x, y, z, an, ao, ap, aq int64
	var ar, A, B float64
	C = m.G0
	b = C - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+448)) < 131073 {
		goto c
	}
	Fn8678(m, b+448)
	a = m.M
	E = m.ExcPending
	if E != 0 {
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
	i = 2
	Fn9120(m, b+432, i)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+432))
	e = d + base.I32_trunc_sat_f64_u(ar)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = c
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(F)
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if j != 0 {
		goto e
	}
	G = Fn10115(m, 586064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(G)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	S = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	Fn9394(m, b+352, b+256, 2342976, b+240)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	I = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	f = Fn10049(m, I, 72)
	a = m.M
	g = d + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	k = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	Fn10109(m, f, k, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(f)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	X = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	Fn9309(m, l1, b+208, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = Fn10115(m, 586272)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l)
	K = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	if K == 0 {
		goto g
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	Fn10157(m, b+384, b+176, 97264, 4505208)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	s = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	Fn9870(m, b+416, b+160, b+144, b+128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
h:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	Fn10157(m, b+352, b+80, 586048, 4505280)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	if 1 < uint64(h+-1) {
		goto i
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+416))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto b
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4686004483249930240
j:
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	z = 4680774381314506752
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	Fn9511(m, l0, b+48, b+32, b+16, b)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		m.G0 = b + 2496
		return
	}
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(j)
	goto f
g:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	ae = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	u = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn9192(m, b+416, b+112, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
b:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	goto j
i:
	if h == 0 {
		goto d
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	Q = Fn10003(m, b+64)
	a = m.M
	if Q == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, n, c, d, N, e, j, O, o, p, q, P, Q int32
	var r, f, R, g, k, S, s, t, u, T, U, V, v, h, W, i int32
	var l, X, w, x, y, Y, Z, aa int32
	var z, ab, ac, ad, ae, A, B, C, D, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, E, F, G int64
	var H, az, aA, aB, aC, I int64
	var aD, aE, aF, aG, aH, aI float64
	J = m.G0
	b = J - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ab == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = N
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[6])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + O
	p = j & 65535
	q = p << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	aE = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aE
i:
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	C = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	Fn9870(m, b+240, b+176, b+160, b+144)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 0
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ah == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = R
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[7])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + S
	t = k & 65535
	u = t << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	aG = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aG
m:
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	Fn10157(m, b+256, b+112, 128816, 3949008)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	Fn9870(m, b+240, b+96, b+80, b+64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = 0
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if av == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = W
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[8])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + X
	x = l & 65535
	y = x << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	aI = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aI
q:
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	G = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		goto r
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
s:
	m.G0 = b + 2336
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aD)
	goto g
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	Fn9162(m, b+240, b+192, 444056, 3948864)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aF)
	goto k
d:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	Fn9162(m, b+240, b+128, 444120, 3948936)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aH)
	goto o
e:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	Fn9162(m, b+240, b+48, 444056, 3949080)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto q
r:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto s
}
func Fn734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var C, b, D, E, i, j, l, n, e, F, G, o, H, I, J, K int32
	var L, f, h, N, c, p, O, P, Q, R, S, T, U, V, W int32
	var d, q, X, r, Y, Z, aa, s, t, u, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, v, ak, al, am, an, ao, ap, aq, ar, w, x, y, z int64
	var as, k, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, g, aH, A, B float64
	C = m.G0
	b = C - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Fn10114(m, l1, 1)
	a = m.M
	l = i + j
	aF = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = aF
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto h
	}
	Fn10056(m, j)
	a = m.M
h:
	aG = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Fn9120(m, b+384, 3)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+384))
	n = base.I32_trunc_sat_f64_u(g)
	e = i + n
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4663679724281659392
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(G)
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	if o != 0 {
		goto i
	}
	H = Fn10115(m, 731984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(H)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	Fn9394(m, b+304, b+232, 2486400, b+216)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
j:
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	K = Fn10113(m, J+6806, j)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(K)
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	t = 4694443097554157568
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	Fn9217(m, b+304, b+200, b+184, b+168)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	f = b + 256
	h = b + 152
	N = m.G0
	c = N - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if p == 6 {
		goto k
	}
	if p != 33 {
		goto l
	}
	ag = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	Fn8721(m, c+32, c+16)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	v = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(v+-1) {
		goto m
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+256))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(o)
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*float64)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(aH))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[11]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(Q)>>4) & 1)
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+368, 4)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	Fn10157(m, b+352, b+120, 376, 5505144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	Fn9306(m, b+304, b+104, b+88)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+392))
	x = w + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto n
	}
	y = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(y) {
		goto o
	}
	z = y
p:
	k = z
g:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	Fn9895(m, b+336, b+72, b+56, b+40, 1, b+248)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto q
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	Fn10004(m, l0, b+24, b+8)
	a = m.M
r:
	m.G0 = b + 2448
	return
m:
	if v == 0 {
		goto f
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	R = Fn10003(m, b+136)
	a = m.M
	if R == 0 {
		goto f
	}
	goto e
b:
	k = w<<43 | base.I64_extend_i32_u(n) | -2251799813685248
	goto g
n:
	if base.F64_ge(g, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
s:
	as = Fn9997(m, g)
	a = m.M
	k = as
	goto g
o:
	z = 9221120237041090560
	goto p
q:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto r
}
func Fn751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, n, c, d, I, e, j, J, o, p, q, K, L int32
	var N, r, f, O, g, k, P, s, t, u, Q, R, v, h, S, i int32
	var l, T, w, x, y, U, V, W, X int32
	var z, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, ap, aq, ar, A, B, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, C, D, aC, aD, aE, aF, aG, aH, E int64
	var aI, aJ, aK, aL, aM, aN float64
	F = m.G0
	b = F - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = z
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = I
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[12])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + J
	p = j & 65535
	q = p << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	aJ = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aJ
i:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	Fn10157(m, b+224, b+176, 131160, 3877872)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	Fn9870(m, b+208, b+160, b+144, b+128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = 0
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = O
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[13])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + P
	t = k & 65535
	u = t << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	aL = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aL
m:
	A = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	Fn9881(m, b+208, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = 0
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if au == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = S
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[14])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + T
	x = l & 65535
	y = x << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	aN = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aN
q:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn10157(m, b+208, b+48, 127912, 3878088)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	aC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	Fn9870(m, b+208, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X == 0 {
		goto r
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
s:
	m.G0 = b + 2320
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aI)
	goto g
c:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	Fn9162(m, b+208, b+192, 444072, 3877800)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aK)
	goto k
d:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	Fn9162(m, b+208, b+112, 444040, 3877944)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aM)
	goto o
e:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	Fn9162(m, b+208, b+64, 443768, 3878016)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto q
r:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto s
}
func Fn759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, b, u, v, w, c, x, y, g, e, z, A, h, f, B, C int32
	var D, E, F, G int32
	var H, i, j, k, l, I float64
	var n, J, K, L, N, O, o, p, P, Q, R, S, T, U, V, W int64
	var q, r, X, Y, Z, aa, ab, ac, ad, ae, s, d, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD int64
	t = m.G0
	b = t - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+416)) < 131073 {
		goto g
	}
	Fn8678(m, b+416)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
g:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	c = w + l1
	H = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = H
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	J = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = J
	Fn10157(m, b+368, b+320, 488904, 4372080)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	Fn9878(m, b+400, b+304, b+288)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	o = *(*int64)(unsafe.Add(a, uint32(b)+408))
	j = *(*float64)(unsafe.Add(a, uint32(b)+400))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if p != 1 {
		goto h
	}
	if o != 1 {
		goto a
	}
	if base.F64_eq(i, j) != 0 {
		goto e
	}
a:
	k = *(*float64)(unsafe.Add(a, uint32(l5)))
	q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	l = *(*float64)(unsafe.Add(a, uint32(b)+400))
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if r != 1 {
		goto i
	}
	if q != 1 {
		goto b
	}
	if base.F64_eq(k, l) != 0 {
		goto f
	}
b:
	I = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = I
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	Fn9876(m, b+352, b+80, b+64, b+48, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = al
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto j
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2464
	return
d:
	return
e:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto k
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	Fn10004(m, l0, b+208, b+192)
	a = m.M
	goto c
h:
	g = base.I32_wrap_i64(o)
	e = base.I32_wrap_i64(p)
	if e&-129 != 67 {
		goto l
	}
	if g&-129 == 67 {
		goto m
	}
l:
	if e != g {
		goto a
	}
	if e != 4 {
		goto n
	}
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	z = Fn10146(m, b+272, b+256)
	a = m.M
	if z == 0 {
		goto e
	}
	goto a
n:
	if base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(j) {
		goto e
	}
	goto a
m:
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	A = Fn10130(m, b+240, b+224)
	a = m.M
	if A == 0 {
		goto a
	}
	goto e
f:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto o
	}
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto c
i:
	h = base.I32_wrap_i64(q)
	f = base.I32_wrap_i64(r)
	if f&-129 != 67 {
		goto p
	}
	if h&-129 == 67 {
		goto q
	}
p:
	if f != h {
		goto b
	}
	if f != 4 {
		goto r
	}
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	B = Fn10146(m, b+176, b+160)
	a = m.M
	if B == 0 {
		goto f
	}
	goto b
r:
	if base.I32_trunc_sat_f64_u(k) == base.I32_trunc_sat_f64_u(l) {
		goto f
	}
	goto b
q:
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	C = Fn10130(m, b+144, b+128)
	a = m.M
	if C == 0 {
		goto b
	}
	goto f
j:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto c
o:
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto c
k:
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto c
}
func Fn1181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, d, B, e, C, f, c, j, D, k, g, E, l int32
	var F, G, H, I, J, K, L, N, O, P, n, o, Q, R int32
	var h, S, T, p, U, V, W, q, r, X, Y, Z, aa, ab, ac, ad int64
	var ae, s, af, ag, ah, ai, aj, t, ak, al, am, an, ao, u, ap, aq int64
	var ar, v, i, as, w, x int64
	var at, au, av, aw, ax float64
	y = m.G0
	b = y - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	d = Fn10114(m, l1, 3)
	a = m.M
	B = 0
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	C = Fn10113(m, e+489, B)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + f
	j = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(C)
	Fn10056(m, d)
	a = m.M
	D = Fn10113(m, e+490, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(D)
	Fn10056(m, d)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = T
	k = 2
	Fn9120(m, b+336, k)
	a = m.M
	at = *(*float64)(unsafe.Add(a, uint32(b)+336))
	g = f + base.I32_trunc_sat_f64_u(at)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(E)
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	if l != 0 {
		goto c
	}
	F = Fn10115(m, 178352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(F)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	Fn9394(m, b+272, b+224, 2164200, b+208)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	Fn9304(m, b+272, b+192, b+176, b+160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn10113(m, e+487, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(I)
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J == 0 {
		goto e
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	Fn9166(m, b+352, b+144, 6328, b+128, 2761728, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	au = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = au
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	Fn9166(m, b+272, b+112, 128752, b+96, 2761800, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	av = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = av
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	Fn9166(m, b+272, b+80, 129360, b+64, 2761872, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	O = Fn10113(m, e+488, d)
	a = m.M
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(O)
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn9166(m, b+272, b+48, 178376, b+32, 2762520, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(n)
	o = f + n
	v = int64(*(*uint8)(unsafe.Add(a, uint32(o)+208)))
	aw = *(*float64)(unsafe.Add(a, uint32(o)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	as = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	Fn9881(m, b+272, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+272))
	w = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ax
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2416
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(l)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var y, b, z, A, j, d, c, B, C, D, E, F, G, H, k, l int32
	var I, J, n, K, o, e, L, p, N, O, P int32
	var q, r, s, t, Q, R, f, S, T, g, U, V, u, W, X, Y int64
	var Z, aa, ab, ac, ad, ae, v, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, h, i, ar, as, w, x, at float64
	y = m.G0
	b = y - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+208)) < 131073 {
		goto d
	}
	Fn8678(m, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 5)
	a = m.M
	c = j + d
	ao = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ao
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	ap = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ap
	s = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if t == 0 {
		goto e
	}
	if t != 7 {
		goto h
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		goto e
	}
h:
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	Fn10157(m, b+2256, b+160, 262352, 4380936)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	f = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = h
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	S = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	Fn10157(m, b+2256, b+144, 503448, 4381008)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = i
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	Fn10157(m, b+2256, b+128, 503464, 4381080)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = ar
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	Fn1203(m, b+2256, E, b+112, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	as = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = f
	if 1 < uint64(f+-1) {
		goto l
	}
	w = float64(0)
	if base.F64_gt(h, w)|base.F64_lt(h, w) != 1 {
		goto b
	}
m:
	k = 4339
n:
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	I = Fn10113(m, l+k, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g
	if 1 < uint64(g+-1) {
		goto o
	}
	x = float64(0)
	if base.F64_gt(i, x)|base.F64_lt(i, x) != 1 {
		goto c
	}
p:
	n = 4341
q:
	K = Fn10113(m, l+n, d)
	a = m.M
	o = 3
	Fn9120(m, b+192, o)
	a = m.M
	at = *(*float64)(unsafe.Add(a, uint32(b)+192))
	e = j + base.I32_trunc_sat_f64_u(at)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aa)
	L = 1542
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(L)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = as
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(K)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	if p != 0 {
		goto r
	}
	N = Fn10115(m, 503520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(N)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn9394(m, b+2256, b+48, 2306472, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
s:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn10004(m, l0, b+16, b)
	a = m.M
u:
	m.G0 = b + 2272
	return
a:
	return
e:
	Fn10017(m, 42, 96968)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = 4340
	goto n
l:
	if f == 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	G = Fn10003(m, b+80)
	a = m.M
	if G != 0 {
		goto m
	}
	goto b
c:
	n = 4342
	goto q
o:
	if g == 0 {
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	J = Fn10003(m, b+64)
	a = m.M
	if J != 0 {
		goto p
	}
	goto c
r:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto s
t:
	am = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto u
}
func Fn1247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var n, a, o, p, q, r, s, e, t, u, v, w, x, y, z, A int32
	var B, C int32
	var c, D, E, F, G, f, H, I, g, J, K, h, i, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var d, j, au, k, l float64
	n = m.G0
	a = n - 2528
	m.G0 = a
	if 33030144 <= uint32(a+480) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(o-(a+480)) < 131073 {
		goto b
	}
	Fn8678(m, a+480)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	D = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = E
	Fn10157(m, a+464, a+288, 97528, 4012440)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = G
	r = Fn10129(m, a+272, 134216, 11)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = 2
	d = base.F64_convert_i32_s(r)
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = d
	j = float64(0)
	if base.F64_gt(d, j)|base.F64_lt(d, j) != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, _consts[0]))
	e = s + l1
	f = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = f
	au = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = au
	if f != 9 {
		goto f
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = I
	Fn8778(m, a+304, a+176)
	b = m.M
	g = *(*int64)(unsafe.Add(b, uint32(a)+312))
	if 1 < uint64(g+-1) {
		goto g
	}
	k = *(*float64)(unsafe.Add(b, uint32(a)+304))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto c
	}
d:
	ae = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = af
	Fn10157(m, a+384, a+64, 3152, 4012656)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aj
	Fn8800(m, a+400, a+48, a+32)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = al
i:
	am = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = an
e:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if C == 0 {
		goto j
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ar
	Fn10004(m, l0, a+16, a)
	b = m.M
k:
	m.G0 = a + 2528
	return
a:
	return
f:
	U = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = V
	Fn10157(m, a+336, a+256, 97168, 6226512)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = X
	Fn10157(m, a+320, a+240, 3152, 6226584)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ad
	Fn9870(m, a+416, a+224, a+208, a+192)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto i
c:
	h = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	Fn10157(m, a+368, a+144, 97168, 4012512)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = N
	Fn10157(m, a+352, a+128, 3152, 4012584)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = T
	Fn9870(m, a+400, a+112, a+96, a+80)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
g:
	if g == 0 {
		goto d
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = K
	t = Fn10003(m, a+160)
	b = m.M
	if t == 0 {
		goto d
	}
	goto c
j:
	as = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(l0))) = at
	goto k
}
func Fn1248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I, J, K int32
	var c, L, N, O, P, Q, R, d, S, T, U, V, W, X, Y, Z int64
	var e, aa, ab, ac, ad, f, g, ae, af, ag, ah, h, i, ai, aj, ak int64
	var al, am, an, ao, ap, j, k, aq, ar, as, at, l int64
	var n, o, au, p, q, r float64
	s = m.G0
	b = s - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+448)) < 131073 {
		goto d
	}
	Fn8678(m, b+448)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	Fn10157(m, b+432, b+256, 107080, 4053192)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	Fn9881(m, b+320, b+240, b+224)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(d+-1) {
		goto f
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+320))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto e
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto g
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
c:
	m.G0 = b + 2496
	return
a:
	return
e:
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	Fn10157(m, b+416, b+192, 214592, 4053264)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Fn10157(m, b+400, b+176, 127112, 4053336)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if A != 72 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(b)+400))
	C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(au))))
	p = base.F64_convert_i32_u(C)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = p
	r = p
i:
	if base.F64_ne(r, float64(1)) != 0 {
		goto b
	}
j:
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	Fn10157(m, b+304, b+144, 435256, 4053408)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	Fn10157(m, b+368, b+128, 214592, 4053480)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	Fn10157(m, b+352, b+112, 127112, 4053552)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	Fn9878(m, b+336, b+96, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	Fn9870(m, b+304, b+64, b+48, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto k
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	k = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
f:
	if d == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	x = Fn10003(m, b+208)
	a = m.M
	if x == 0 {
		goto b
	}
	goto e
l:
	if base.I32_wrap_i64(e) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(q) != 1 {
		goto b
	}
	goto j
h:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	Fn9872(m, b+384, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if e != 1 {
		goto l
	}
	r = q
	goto i
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
g:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto c
}
func Fn1298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, w, x, y, z int32
	var c, g, A, B, C, D, E, F, h, i, G, H, I, J, e, K int64
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var j, k, f, d, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap, l, n float64
	o = m.G0
	b = o - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == c {
		goto c
	}
	if g != 7 {
		goto h
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto c
	}
h:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	Fn10157(m, b+416, b+192, 504008, 4417584)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	Fn10157(m, b+400, b+176, 149184, 4417656)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	Fn10157(m, l0, b+160, 316048, 4417728)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto i
	}
	if h != 7 {
		goto d
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(ap) != 0 {
		goto d
	}
i:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
j:
	e = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	K = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = K
	if 1 < uint64(e+-1) {
		goto k
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+368))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
l:
	m.G0 = b + 2480
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn9878(m, b+368, b+144, b+128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto j
e:
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Q&4294967167 != 67 {
		goto m
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
n:
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if X&4294967167 != 67 {
		goto o
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
g:
	j = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4692461502722998272
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4692461777600905216
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	Fn10143(m, b+320, 5, b+224)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	ak = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn9933(m, b+304, b+64, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto l
k:
	if e == 0 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	v = Fn10003(m, b+112)
	a = m.M
	if v == 0 {
		goto f
	}
	goto e
m:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9072(m, b+304, b+96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto n
o:
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	Fn9072(m, b+304, b+80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, B, f, g, h, i, C int32
	var D, E, F, G, H, I, J int32
	var c, K, L, N, O, j, P, Q, R, S, e, T, U, V, W, d int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, k, ah, ai, aj, ak, al int64
	var l, n, am, an, ao, ap, aq, ar, as, at, au, av, o int64
	var aw, p, q, ax, ay, r float64
	s = m.G0
	b = s - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+464)) < 131073 {
		goto d
	}
	Fn8678(m, b+464)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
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
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	Fn10157(m, b+448, b+272, 710344, 5606232)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if w != 72 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+448))
	y = *(*int32)(unsafe.Add(a, uint32(x+base.I32_trunc_sat_f64_u(aw))))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(y)
g:
	j = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(j+-1) {
		goto h
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+432))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto b
	}
c:
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	Fn10157(m, b+304, b+64, 3152, 5606448)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	Fn10157(m, b+400, b+48, 3152, 5606520)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	Fn9873(m, b+304, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(l0))) = o
		m.G0 = b + 2512
		return
	}
a:
	return
f:
	N = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	Fn9872(m, b+432, b+256)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
e:
	Fn10017(m, 42, 97192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	Fn10157(m, b+416, b+224, 710344, 5606304)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	T = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	if e == 0 {
		goto e
	}
	if e != 7 {
		goto i
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(ax) == 0 {
		goto e
	}
i:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn10106(m, f, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+h))) = f
	i = g + l1
	ay = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ay
	U = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	Fn10157(m, b+368, b+208, 710344, 5606376)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 72
	r = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = r
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	Fn9876(m, b+336, b+192, b+176, b+160, b+144)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	Fn9212(m, b+304, b+128, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = r
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	Fn9899(m, b+304, b+96, b+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
h:
	if j == 0 {
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	A = Fn10003(m, b+240)
	a = m.M
	if A == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn1480(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, N, O, p, c, e, P, f, k, Q, q, r, s, R, S int32
	var T, U, t, g, V, h, l, W, u, v, w, X, Y, Z, x, i int32
	var aa, j, n, ab, y, z, A, ac, ad int32
	var d, ae, af, ag, ah, B, C, ai, aj, D, ak, al, am, an, ao, ap int64
	var aq, E, ar, as, at, o, au, av, aw, ax, ay, az, aA, F, G, aB int64
	var aC int64
	var aD, aE, H, I, aF, aG, J, K, aH, aI float64
	L = m.G0
	b = L - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+240)) < 131073 {
		goto d
	}
	Fn8678(m, b+240)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ae == 7 {
		goto k
	}
	e = p
l:
	if e == 0 {
		f = p
		goto m
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = P
m:
	if f == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[19])))
	if int32(uint32(k)>>16) != f {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	q = c + Q
	r = k & 65535
	s = r << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	aE = *(*float64)(unsafe.Add(a, uint32(q+s+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aE
n:
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	Fn10157(m, b+208, b+128, 97528, 3287688)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	Fn1473(m, b+192, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(D+-1) {
		goto o
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+192))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto f
	}
b:
	o = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	au = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	if 1 < uint64(o+-1) {
		goto p
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+192))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto g
	}
c:
	m.G0 = b + 2288
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(aD)
	goto l
e:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	Fn9162(m, b+160, b+144, 245536, 3287616)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
f:
	t = 0
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if am == 7 {
		goto q
	}
	g = t
r:
	if g == 0 {
		h = t
		goto s
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = V
s:
	if h == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[20])))
	if int32(uint32(l)>>16) != h {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	u = c + W
	v = l & 65535
	w = v << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	aG = *(*float64)(unsafe.Add(a, uint32(u+w+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aG
t:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn10157(m, b+176, b+64, 263592, 3287832)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	goto b
o:
	if D == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	U = Fn10003(m, b+96)
	a = m.M
	if U == 0 {
		goto b
	}
	goto f
q:
	g = base.I32_trunc_sat_f64_u(aF)
	goto r
h:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	Fn9162(m, b+160, b+80, 245536, 3287760)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto t
g:
	x = 0
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ax == 7 {
		goto u
	}
	i = x
v:
	if i == 0 {
		j = x
		goto w
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aa
w:
	if j == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[21])))
	if int32(uint32(n)>>16) != j {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	y = c + ab
	z = n & 65535
	A = z << 3
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	aI = *(*float64)(unsafe.Add(a, uint32(y+A+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aI
j:
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	Fn9881(m, l0, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
p:
	if o == 0 {
		goto c
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	Z = Fn10003(m, b+48)
	a = m.M
	if Z == 0 {
		goto c
	}
	goto g
u:
	i = base.I32_trunc_sat_f64_u(aH)
	goto v
i:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	Fn9162(m, b+160, b+32, 267976, 3287904)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn1759(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, e, f, z, h, A, B, C, D, E, F, G, i int32
	var H, I, j, k, d, l, J, K int32
	var c, n, o, L, N, O, P, p, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah, ai, aj, ak, q, al int64
	var am, an, ao, ap int64
	var aq, ar, r, s, as, at, au, t, u, av, aw, v, ax float64
	w = m.G0
	b = w - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	h = e + z
	n = int64(*(*uint8)(unsafe.Add(a, uint32(h)+240)))
	aq = *(*float64)(unsafe.Add(a, uint32(h)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	o = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	ar = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	L = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Fn9876(m, b+272, b+208, b+192, b+176, b+160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(p+-1) {
		goto h
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+272))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto c
	}
d:
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn10157(m, b+304, b+128, 130592, 4367256)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	as = *(*float64)(unsafe.Add(a, uint32(b)+304))
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	Fn10157(m, b+304, b+112, 3152, 4367328)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	at = *(*float64)(unsafe.Add(a, uint32(b)+304))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	Fn10157(m, b+336, b+96, 488616, 4367400)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	au = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Fn10157(m, b+320, b+80, 488352, 4367472)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ad
	if 1 < uint64(g+-1) {
		goto i
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+320))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 0
	i = 1
j:
	if ac != 1 {
		goto g
	}
	if i == 0 {
		goto g
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+304))
	j = 1
	v = base.F64_add(au, av)
k:
	k = 3
	Fn9120(m, b+288, k)
	a = m.M
	ax = *(*float64)(unsafe.Add(a, uint32(b)+288))
	d = e + base.I32_trunc_sat_f64_u(ax)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = as
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = at
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = v
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	if l != 0 {
		goto l
	}
	J = Fn10115(m, 488632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(J)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	Fn9394(m, b+240, b+16, 2298768, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
m:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
n:
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto n
h:
	if p == 0 {
		goto d
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	B = Fn10003(m, b+144)
	a = m.M
	if B == 0 {
		goto d
	}
	goto c
e:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+312))
	i = base.B2i32(ag == 1)
	goto j
i:
	if g == 0 {
		goto f
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	G = Fn10003(m, b+64)
	a = m.M
	if G == 0 {
		goto f
	}
	goto e
g:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn9558(m, b+240, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+240))
	j = I
	v = aw
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(l)
	goto m
}
func Fn1777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, u, v, f, w, j, x, c, k, y, z, A, B, g, C int32
	var D, l, E, F, G, h, H, I, n, J, K, L, e, i, o, N int32
	var O int32
	var d, P, Q, p, R, S, T, U, V, W, X, Y, Z, aa, ab, q int64
	var ac, ad, ae, af, ag, ah, ai, r, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av int64
	var aw, s, ax, ay float64
	t = m.G0
	b = t - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+400)) < 131073 {
		goto b
	}
	Fn8678(m, b+400)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	f = Fn10114(m, l2, 1)
	a = m.M
	aw = *(*float64)(unsafe.Add(a, uint32(l5)))
	w = 0
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	x = Fn10113(m, j+8377, f)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	k = f + c
	y = 6
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = base.F64_convert_i32_u(x)
	Fn10056(m, f)
	a = m.M
	z = Fn10113(m, j+8378, f)
	a = m.M
	s = base.F64_convert_i32_u(z)
	A = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aw))+12))
	if A == w {
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	Fn10157(m, b+352, b+256, 221528, 5018640)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = s
	Fn9120(m, b+336, 2)
	a = m.M
	ax = *(*float64)(unsafe.Add(a, uint32(b)+336))
	g = c + base.I32_trunc_sat_f64_u(ax)
	C = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693975942551306240
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(D)
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if l != 0 {
		goto d
	}
	E = Fn10115(m, 667336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(E)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	R = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	Fn9394(m, b+304, b+240, 2423760, b+224)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	Fn9876(m, b+384, b+208, b+192, b+176, b+160)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O == 0 {
		goto g
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2448
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = s
	Fn9120(m, b+352, 2)
	a = m.M
	ay = *(*float64)(unsafe.Add(a, uint32(b)+352))
	h = c + base.I32_trunc_sat_f64_u(ay)
	H = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693975942551306240
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(I)
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if n != 0 {
		goto i
	}
	J = Fn10115(m, 667360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(J)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	Fn9394(m, b+304, b+144, 2423832, b+128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	e = Fn10049(m, L, 72)
	a = m.M
	i = c + e
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e + 16
	o = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	Fn10109(m, e, o, b+112)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	Fn10109(m, e, 1, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(e)
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	Fn9194(m, b+384, b+80, b+64, b+48, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
d:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(l)
	goto e
i:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(n)
	goto j
g:
	au = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	goto h
}
func Fn1908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, J, K, L, l, N, O, P, n, Q, o, p, i int32
	var e, R, S, T, U, c, q, V, f, W, r, X int32
	var s, t, Y, Z, u, v, w, aa, ab, ac, ad, x, y, ae, af, j int64
	var ag, z, A, ah, ai, aj, ak, B, C, al, am, an, ao, g, ap, aq int64
	var ar, as, at, au, av, aw int64
	var ax, ay, k, az, aA, d, D, E, h, F float64
	G = m.G0
	b = G - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	s = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	Fn9878(m, b+416, b+256, b+240)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if base.I32_wrap_i64(u) != 4 {
		goto c
	}
	v = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	Fn9070(m, b+384, 3, b+208, b+192)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+384))
	k = ax
d:
	x = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	Fn9878(m, b+384, b+176, b+160)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	ag = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ag
	if base.I32_wrap_i64(j) != 4 {
		goto e
	}
	z = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	Fn9070(m, b+384, 3, b+128, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+384))
	d = az
f:
	D = base.F64_add(k, k)
	if base.F64_lt(d, float64(0.5)) != 0 {
		E = d
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = D
	E = base.F64_sub(float64(1), d)
g:
	h = base.F64_mul(D, E)
	if base.F64_lt(h, float64(1)) == 0 {
		F = float64(0)
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = d
	F = base.F64_mul(base.F64_div(base.F64_add(base.F64_mul(h, float64(-0.5)), d), base.F64_sub(float64(1), h)), float64(100))
h:
	Q = 3
	o = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[26]))))
	i = o * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	if uint32(R) <= uint32(e) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = e + p
	S = *(*int32)(unsafe.Add(a, _consts[29]))
	T = 72
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(e)>>4)))) = uint8(T)
	c = e
j:
	q = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	f = V + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9878(m, b+320, b+96, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	r = 0
	Fn10112(m, c, r, b+64)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_mul(h, float64(100))
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	Fn10112(m, c, 1, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	Fn10112(m, c, 2, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(c)
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X == r {
		goto k
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn10004(m, l0, b+16, b)
	a = m.M
l:
	m.G0 = b + 2480
	return
a:
	return
c:
	if u == 1 {
		l = b + 416
		goto m
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	Fn9067(m, b+384, b+224)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = b + 384
m:
	ay = *(*float64)(unsafe.Add(a, uint32(l)))
	k = base.F64_div(ay, float64(100))
	goto d
e:
	if j == 1 {
		n = b + 416
		goto n
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	Fn9067(m, b+384, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = b + 384
n:
	aA = *(*float64)(unsafe.Add(a, uint32(n)))
	d = base.F64_div(aA, float64(100))
	goto f
i:
	U = Fn10019(m, p, 72)
	a = m.M
	c = U
	goto j
k:
	av = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto l
}
func Fn1949(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O int32
	var c, f, d, h, P, Q, R, S, i, T, U, j, V, W, X, Y int64
	var k, l, Z, aa, n, ab, ac, ad, ae, af, ag, ah, ai, o, p, aj int64
	var ak, al, am, an, ao, e, g, q, r, ap, aq int64
	var ar, s, t, u, v, w, x float64
	y = m.G0
	b = y - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+384)) < 131073 {
		goto f
	}
	Fn8678(m, b+384)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	if d == c {
		goto d
	}
	h = d
i:
	if h != 7 {
		goto j
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto d
	}
j:
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	Fn10157(m, b+304, b+224, 428544, 4034760)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	i = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(i+-1) {
		goto k
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+336))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto g
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		goto l
	}
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2432
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto d
g:
	j = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(j+-1) {
		goto n
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+304))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) != 1 {
		goto b
	}
o:
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Fn10157(m, b+272, b+176, 103912, 4034832)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	Z = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	Fn9881(m, b+256, b+160, b+144)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(n+-1) {
		goto p
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+256))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto h
	}
c:
	e = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	g = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	if base.B2i32(e == 0) == 0 {
		h = e
		goto i
	}
	goto m
k:
	if i == 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	C = Fn10003(m, b+208)
	a = m.M
	if C == 0 {
		goto b
	}
	goto g
n:
	if j == 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	D = Fn10003(m, b+192)
	a = m.M
	if D == 0 {
		goto b
	}
	goto o
h:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	Fn10157(m, b+288, b+112, 130592, 4034904)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	I = Fn10129(m, b+96, 130592, 3)
	a = m.M
	if I != 0 {
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	Fn10157(m, b+272, b+80, 430920, 4034976)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	K = Fn10129(m, b+64, 136208, 10)
	a = m.M
	if K != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto q
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto e
p:
	if n == 0 {
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	G = Fn10003(m, b+128)
	a = m.M
	if G == 0 {
		goto c
	}
	goto h
q:
	an = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto e
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
}
func Fn2742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, b, y, z, A, c, B, C, D, E, F, G, H, I, J, K int32
	var L, h, i, N, d, j, O float64
	var k, P, e, l, n, o, f, p, q, Q, R, r, s, S, T, U int64
	var V, W, X, t, u, Y, Z, v, w, aa, g, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, ao int64
	x = m.G0
	b = x - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+480)) < 131073 {
		goto d
	}
	Fn8678(m, b+480)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	c = A + l1
	L = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = L
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	P = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	Fn10157(m, b+432, b+288, 6328, 2665320)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	o = 4682099842581790720
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	p = 4682096544046907392
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	Fn9876(m, b+352, b+272, b+256, b+240, b+224)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(q+-1) {
		goto e
	}
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto c
	}
f:
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	Fn10157(m, b+464, b+192, 97528, 2665392)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	G = Fn10129(m, b+176, 107176, 14)
	a = m.M
	if G != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto h
	}
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn10004(m, l0, b+48, b+32)
	a = m.M
b:
	m.G0 = b + 2528
	return
a:
	return
c:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto i
	}
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
e:
	if q == 0 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	D = Fn10003(m, b+208)
	a = m.M
	if D != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
g:
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(v == 0) == 0 {
		goto j
	}
	d = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = d
	j = float64(0)
	if base.F64_gt(d, j)|base.F64_lt(d, j) != 0 {
		goto l
	}
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	O = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	aa = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn10157(m, b+416, b+160, 6328, 2665464)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	Fn9876(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
l:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto m
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
j:
	N = *(*float64)(unsafe.Add(a, uint32(l5)))
	d = base.F64_convert_i32_u(base.B2i32(v == 7) & base.B2i32(base.I32_trunc_sat_f64_u(N) == 0))
	goto k
m:
	an = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto b
}
func Fn3007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, b, y, z, A, c, B, C, D, E, F, G, H, I, J, K int32
	var L, h, i, N, d, j, O float64
	var k, P, e, l, n, o, f, p, q, Q, R, r, s, S, T, U int64
	var V, W, X, t, u, Y, Z, v, w, aa, g, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, ao int64
	x = m.G0
	b = x - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+480)) < 131073 {
		goto d
	}
	Fn8678(m, b+480)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	c = A + l1
	L = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = L
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	P = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	Fn10157(m, b+432, b+288, 6328, 2663592)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	o = 4682084999174815744
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	p = 4682083349907374080
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	Fn9876(m, b+352, b+272, b+256, b+240, b+224)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(q+-1) {
		goto e
	}
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto c
	}
f:
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	Fn10157(m, b+464, b+192, 97528, 2663664)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	G = Fn10129(m, b+176, 106960, 12)
	a = m.M
	if G != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto h
	}
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn10004(m, l0, b+48, b+32)
	a = m.M
b:
	m.G0 = b + 2528
	return
a:
	return
c:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto i
	}
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
e:
	if q == 0 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	D = Fn10003(m, b+208)
	a = m.M
	if D != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
g:
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(v == 0) == 0 {
		goto j
	}
	d = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = d
	j = float64(0)
	if base.F64_gt(d, j)|base.F64_lt(d, j) != 0 {
		goto l
	}
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	O = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	aa = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn10157(m, b+416, b+160, 6328, 2663736)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	Fn9876(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
l:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto m
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
j:
	N = *(*float64)(unsafe.Add(a, uint32(l5)))
	d = base.F64_convert_i32_u(base.B2i32(v == 7) & base.B2i32(base.I32_trunc_sat_f64_u(N) == 0))
	goto k
m:
	an = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto b
}
func Fn3220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, n, c, d, N, e, j, O, o, p, q, P, Q int32
	var r, f, R, g, k, S, s, t, u, T, U, V, v, h, W, i int32
	var l, X, w, x, y, Y, Z, aa int32
	var z, ab, ac, ad, ae, A, B, C, D, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, E, F, G int64
	var H, az, aA, aB, aC, I int64
	var aD, aE, aF, aG, aH, aI float64
	J = m.G0
	b = J - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ab == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = N
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[30])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + O
	p = j & 65535
	q = p << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	aE = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aE
i:
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	C = 4633641066610819072
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	Fn9870(m, b+240, b+176, b+160, b+144)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 0
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ah == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = R
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[31])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + S
	t = k & 65535
	u = t << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	aG = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aG
m:
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	Fn10157(m, b+256, b+112, 135176, 3951600)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	Fn9870(m, b+240, b+96, b+80, b+64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = 0
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if av == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = W
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[32])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + X
	x = l & 65535
	y = x << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	aI = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aI
q:
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	G = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		goto r
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
s:
	m.G0 = b + 2336
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aD)
	goto g
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	Fn9162(m, b+240, b+192, 444056, 3951456)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aF)
	goto k
d:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	Fn9162(m, b+240, b+128, 444120, 3951528)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aH)
	goto o
e:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	Fn9162(m, b+240, b+48, 444056, 3951672)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto q
r:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto s
}
func Fn3457(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, e, H, c, d, I, J, f, g, K, L, N, O int32
	var h, P, Q, R, S, i, T, U, V, j, W, X, Y, Z int32
	var aa float64
	var k, l, ab, ac, n, o, ad, ae, p, q, af, ag, r, s, ah, ai int64
	var t, u, aj, ak, v, w, al, am, x, y, an, ao, z, A, ap, aq int64
	var B, C, D, ar, as int64
	E = m.G0
	b = E - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+432)) < 131073 {
		goto g
	}
	Fn8678(m, b+432)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e|128 != 195 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = H + base.I32_trunc_sat_f64_u(aa)
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	switch base.I32_rotl(d+-11, int32(31)) {
	case 0:
		goto j
	default:
	case 3:
		goto e
	case 5:
		goto h
	case 7:
		goto c
	}
a:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
d:
	m.G0 = b + 2480
	return
b:
	return
i:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	D = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	Fn9906(m, l0, b+208, b+192)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto d
k:
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	A = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	Fn9906(m, l0, b+80, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto d
c:
	if e != 195 {
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = U
m:
	if j != 84 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	w = 4688990069636202496
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	W = Fn10130(m, b+48, b+32)
	a = m.M
	if W == 0 {
		goto a
	}
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	y = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn9906(m, l0, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto d
e:
	if e != 195 {
		goto n
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = R
o:
	if i != 84 {
		goto p
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	u = 4688989657319342080
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	T = Fn10130(m, b+112, b+96)
	a = m.M
	if T != 0 {
		goto k
	}
p:
	if d != 25 {
		goto a
	}
	goto c
q:
	if d != 17 {
		goto a
	}
	goto e
h:
	if e != 195 {
		goto r
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = N
s:
	if h != 72 {
		goto t
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	q = 4688989107563528192
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	P = Fn10130(m, b+176, b+160)
	a = m.M
	if P != 0 {
		goto u
	}
t:
	if d == 25 {
		goto c
	}
	if d != 17 {
		goto a
	}
	goto e
j:
	if e != 195 {
		goto v
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	f = I
w:
	g = f & 65535
	if g == 84 {
		goto x
	}
	if g != 69 {
		goto f
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	l = 4688988557807714304
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	K = Fn10130(m, b+240, b+224)
	a = m.M
	if K == 0 {
		goto f
	}
	goto i
v:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = J
	goto w
f:
	switch d + -21 {
	case 0:
		goto h
	case 1, 2, 3:
		goto a
	case 4:
		goto c
	default:
		goto q
	}
x:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	o = 4688988832685621248
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = o
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	L = Fn10130(m, b+272, b+256)
	a = m.M
	if L != 0 {
		goto i
	}
	goto f
r:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	h = O
	goto s
u:
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	s = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	Fn9906(m, l0, b+144, b+128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto d
n:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = S
	goto o
l:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = V
	goto m
}
func Fn3462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, n, c, d, N, e, j, O, o, p, q, P, Q int32
	var r, f, R, g, k, S, s, t, u, T, U, V, v, h, W, i int32
	var l, X, w, x, y, Y, Z, aa int32
	var z, ab, ac, ad, ae, A, B, C, D, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, E, F, G int64
	var H, az, aA, aB, aC, I int64
	var aD, aE, aF, aG, aH, aI float64
	J = m.G0
	b = J - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ab == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = N
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[33])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + O
	p = j & 65535
	q = p << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	aE = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aE
i:
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	C = 4691395526199869440
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	Fn9870(m, b+240, b+176, b+160, b+144)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 0
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ah == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = R
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[34])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + S
	t = k & 65535
	u = t << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	aG = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aG
m:
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	Fn10157(m, b+256, b+112, 133880, 3855336)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	Fn9870(m, b+240, b+96, b+80, b+64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = 0
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if av == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = W
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[35])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + X
	x = l & 65535
	y = x << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	aI = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aI
q:
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	G = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		goto r
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
s:
	m.G0 = b + 2336
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aD)
	goto g
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	Fn9162(m, b+240, b+192, 241168, 3855192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aF)
	goto k
d:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	Fn9162(m, b+240, b+128, 443768, 3855264)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aH)
	goto o
e:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	Fn9162(m, b+240, b+48, 444056, 3855408)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto q
r:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto s
}
func Fn3499(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, g, e, H, I, J, K, L, j, N, O, P, Q int32
	var R, q, r, s, c, t, u, S, T int32
	var f, v, w, x, U, V, y, d, W, X, Y, Z, aa, z, A, ab int64
	var ac, h, ad, B, C, ae, af, ag, ah, ai, i, aj, k, ak, D, al int64
	var am, an int64
	var ao, ap, l, aq, ar, n, as, o, at, p, au, av float64
	E = m.G0
	b = E - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	e = g + l1
	ao = *(*float64)(unsafe.Add(a, uint32(e)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ao
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	w = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	U = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	Fn9900(m, b+416, b+208, b+192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(l1)
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	ap = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ap
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	J = Fn10113(m, I+7452, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(J)
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	Fn7140(m, b+256, b+176, K, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+192)))
	if j == 0 {
		goto e
	}
	z = base.I64_extend_i32_u(j)
	l = *(*float64)(unsafe.Add(a, uint32(e)+184))
	if j != 7 {
		h = z
		n = l
		goto c
	}
	if base.I32_trunc_sat_f64_u(l) != 0 {
		h = z
		n = l
		goto c
	}
e:
	aq = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aq
	A = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	ab = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	Fn10157(m, b+256, b+80, 111736, 4620120)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+256))
	h = ac
	n = ar
c:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn3492(m, b+256, O, b+64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	as = *(*float64)(unsafe.Add(a, uint32(b)+256))
	Fn10157(m, b+336, b+48, 214592, 4620192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	Fn10157(m, b+256, b+32, 128032, 4620264)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if i == 0 {
		goto f
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if i != 7 {
		k = i
		p = o
		goto d
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		k = i
		p = o
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	r = g + q
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[36]))))
	at = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[37])))
	k = aj
	p = at
d:
	s = 5
	Fn9120(m, l0, s)
	a = m.M
	au = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = g + base.I32_trunc_sat_f64_u(au)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ag)
	t = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4686656218767294464
	av = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4693531327536824320
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = as
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = p
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(s)
	u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	if u != 0 {
		goto g
	}
	S = Fn10115(m, 615536)
	a = m.M
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(S)
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9394(m, b+256, b+16, 2372064, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	m.G0 = b + 2480
	return
a:
	return
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(u)
	goto h
}
func Fn3792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var v, b, w, x, h, e, f, y, z, A, B, C, D, E, F, G int32
	var j, H, d, g, k, I, J int32
	var c, l, K, L, N, O, n, P, Q, R, o, i, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, p, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, q, r, ay, s, t, u, az float64
	v = m.G0
	b = v - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+400)) < 131073 {
		goto b
	}
	Fn8678(m, b+400)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	c = 0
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 2)
	a = m.M
	f = h + e
	ax = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ax
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	K = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	Fn9878(m, b+384, b+256, b+240)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(n+-1) {
		goto f
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+384))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto c
	}
d:
	Fn9120(m, b+288, 2)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	s = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = s
	i = o
	t = s
g:
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = t
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	S = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	Fn9551(m, b+288, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = V
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = Fn10113(m, C+4292, e)
	a = m.M
	u = base.F64_convert_i32_u(D)
	az = *(*float64)(unsafe.Add(a, uint32(b)+384))
	E = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(az))+12))
	if E == B {
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Fn10157(m, b+336, b+192, 221528, 4374384)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = u
	Fn9120(m, b+304, 2)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	Fn9876(m, b+368, b+176, b+160, b+144, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
j:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto k
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn10004(m, l0, b+16, b)
	a = m.M
l:
	m.G0 = b + 2448
	return
a:
	return
c:
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	ay = *(*float64)(unsafe.Add(a, uint32(b)+384))
	i = R
	t = ay
	goto g
f:
	if n == 0 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	z = Fn10003(m, b+224)
	a = m.M
	if z == 0 {
		goto d
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = u
	j = 2
	Fn9120(m, b+336, j)
	a = m.M
	H = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	d = Fn10049(m, H, 72)
	a = m.M
	g = h + d
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d + 16
	k = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	Fn10109(m, d, k, b+112)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	Fn10109(m, d, 1, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(d)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	ak = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	Fn9194(m, b+368, b+80, b+64, b+48, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto j
k:
	av = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto l
}
func Fn3874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, P, Q, r, c, f, R, g, n, S, s, t, u, T, U int32
	var v, V, w, h, W, i, o, X, x, y, z, Y, Z, A, e, aa int32
	var j, p, ab, B, C, D, E, ac, ad int32
	var d, ae, af, ag, ah, k, F, ai, aj, G, q, ak, al, am, an, ao int64
	var H, I, l, ap, aq, J, ar, as, at, au, av, aw int64
	var ax, ay, K, L, az, N, aA, aB, aC float64
	O = m.G0
	b = O - 2320
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(P-(b+240)) < 131073 {
		goto d
	}
	Fn8678(m, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ae == 7 {
		goto i
	}
	f = r
j:
	if f == 0 {
		g = r
		goto k
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = R
k:
	if g == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[39])))
	if int32(uint32(n)>>16) != g {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + S
	t = n & 65535
	u = t << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = af
	ay = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = ay
l:
	k = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	F = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	if 1 < uint64(k+-1) {
		goto m
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+224))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		goto b
	}
f:
	m.G0 = b + 2320
	return
a:
	return
i:
	f = base.I32_trunc_sat_f64_u(ax)
	goto j
e:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	Fn9162(m, b+2304, b+128, 440768, 3773184)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto l
n:
	Fn10017(m, 42, 96824)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = c + l1
	az = *(*float64)(unsafe.Add(a, uint32(v)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = az
	G = int64(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	Fn10157(m, b+192, b+96, 440240, 3773256)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if al == 7 {
		goto o
	}
	h = w
p:
	if h == 0 {
		i = w
		goto q
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = W
q:
	if i == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[40])))
	if int32(uint32(o)>>16) != i {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	x = c + X
	y = o & 65535
	z = y << 3
	am = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = am
	aB = *(*float64)(unsafe.Add(a, uint32(x+z+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = aB
r:
	H = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	ap = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn9870(m, b+160, b+64, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if base.I32_wrap_i64(q) == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = N
	A = 0
	if q == 7 {
		goto s
	}
	e = A
t:
	if e == 0 {
		j = A
		goto u
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	j = aa
u:
	if j == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[41])))
	if int32(uint32(p)>>16) != j {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ab = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	B = c + ab
	C = p & 65535
	D = 3
	E = C << (uint(D) % 32)
	aC = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*float64)(unsafe.Add(a, uint32(B+E+p&65528)+8)) = aC
	*(*uint8)(unsafe.Add(a, uint32(B+C+E&524224))) = uint8(J)
	if uint32(base.I32_wrap_i64(J)) < uint32(D) {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	av = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto f
m:
	if k == 0 {
		goto b
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	U = Fn10003(m, b+112)
	a = m.M
	if U != 0 {
		goto f
	}
	goto b
o:
	h = base.I32_trunc_sat_f64_u(aA)
	goto p
g:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	Fn9162(m, b+2304, b+80, 440760, 3773328)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto r
s:
	e = base.I32_trunc_sat_f64_u(N)
	goto t
h:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn9166(m, b+2304, b+16, 440768, b, 3773400, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, g, d, e, h, i, C, D, E, F, G, j, k int32
	var H, l, I, J, K, L, N, O, P, Q int32
	var c, n, o, R, S, T, U, V, W, X, Y, Z, aa, ab, p, ac int64
	var ad, q, ae, af, ag, r, s, t, f, u, v, ah, ai, aj, ak, al int64
	var am, an, w, x, ao, ap, aq, ar, y int64
	var as, at, au float64
	z = m.G0
	b = z - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 1)
	a = m.M
	e = g + d
	as = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = as
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(h)
	i = g + h
	o = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[42]))))
	at = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	R = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	Fn10157(m, b+368, b+256, 127168, 5624520)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	Fn9876(m, b+320, b+240, b+224, b+208, b+192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	Fn10157(m, b+400, b+176, 721928, 5624592)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if F == 0 {
		goto d
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	q = 4683538553546735616
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	Fn9166(m, b+384, b+160, 740440, b+144, 5624664, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(j)
	k = g + j
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[44]))))
	au = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn10157(m, b+320, b+128, 721928, 5624736)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	I = Fn10113(m, l+6344, d)
	a = m.M
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	u = 4691882197534113792
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(I)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	ah = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	Fn9933(m, b+320, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn10157(m, b+320, b+32, 721928, 5625024)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	L = Fn10113(m, l+6345, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(L)
	N = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if N == 0 {
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn9166(m, b+352, b+16, 244040, b, 5626032, 1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
		*(*int64)(unsafe.Add(a, uint32(l0))) = y
		m.G0 = b + 2464
		return
	}
a:
	return
e:
	Fn10017(m, 42, 96824)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 96824)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, g, d, e, h, i, C, D, E, F, G, j, k int32
	var H, l, I, J, K, L, N, O, P, Q int32
	var c, n, o, R, S, T, U, V, W, X, Y, Z, aa, ab, p, ac int64
	var ad, q, ae, af, ag, r, s, t, f, u, v, ah, ai, aj, ak, al int64
	var am, an, w, x, ao, ap, aq, ar, y int64
	var as, at, au float64
	z = m.G0
	b = z - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 1)
	a = m.M
	e = g + d
	as = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = as
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(h)
	i = g + h
	o = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[42]))))
	at = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	R = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	Fn10157(m, b+368, b+256, 127168, 5626104)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	Fn9876(m, b+320, b+240, b+224, b+208, b+192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	Fn10157(m, b+400, b+176, 721928, 5626176)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if F == 0 {
		goto d
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	q = 4683538553546735616
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	Fn9166(m, b+384, b+160, 740440, b+144, 5626248, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(j)
	k = g + j
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[44]))))
	au = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn10157(m, b+320, b+128, 721928, 5626320)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	I = Fn10113(m, l+6349, d)
	a = m.M
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	u = 4691882197534113792
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(I)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	ah = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	Fn9933(m, b+320, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn10157(m, b+320, b+32, 721928, 5626608)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	L = Fn10113(m, l+6350, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(L)
	N = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if N == 0 {
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn9166(m, b+352, b+16, 244040, b, 5627400, 1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
		*(*int64)(unsafe.Add(a, uint32(l0))) = y
		m.G0 = b + 2464
		return
	}
a:
	return
e:
	Fn10017(m, 42, 96824)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 96824)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, b, y, z, A, c, B, C, D, E, F, G, H, I, J, K int32
	var L, h, i, N, d, j, O float64
	var k, P, e, l, n, o, f, p, q, Q, R, r, s, S, T, U int64
	var V, W, X, t, u, Y, Z, v, w, aa, g, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, ao int64
	x = m.G0
	b = x - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+480)) < 131073 {
		goto d
	}
	Fn8678(m, b+480)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	c = A + l1
	L = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = L
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	P = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	Fn10157(m, b+432, b+288, 6328, 2655960)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	o = 4682019028477149184
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	p = 4682020677744590848
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	Fn9876(m, b+352, b+272, b+256, b+240, b+224)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(q+-1) {
		goto e
	}
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto c
	}
f:
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	Fn10157(m, b+464, b+192, 97528, 2656032)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	G = Fn10129(m, b+176, 106024, 13)
	a = m.M
	if G != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto h
	}
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn10004(m, l0, b+48, b+32)
	a = m.M
b:
	m.G0 = b + 2528
	return
a:
	return
c:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto i
	}
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
e:
	if q == 0 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	D = Fn10003(m, b+208)
	a = m.M
	if D != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
g:
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(v == 0) == 0 {
		goto j
	}
	d = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = d
	j = float64(0)
	if base.F64_gt(d, j)|base.F64_lt(d, j) != 0 {
		goto l
	}
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	O = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	aa = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn10157(m, b+416, b+160, 6328, 2656104)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	Fn9876(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
l:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto m
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
j:
	N = *(*float64)(unsafe.Add(a, uint32(l5)))
	d = base.F64_convert_i32_u(base.B2i32(v == 7) & base.B2i32(base.I32_trunc_sat_f64_u(N) == 0))
	goto k
m:
	an = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto b
}
func Fn4647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, u, v, w, x, h, d, y, e, z, f, g, A, i, j int32
	var k, B, C, D, l, E, F, G, H int32
	var c, I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, n, o, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, p int64
	var al, am, an, q, r, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, s int64
	var aC, aD, aE float64
	t = m.G0
	b = t - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	Fn9878(m, b+480, b+320, b+304)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	Fn10157(m, b+464, b+288, 97528, 3613776)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	y = Fn10129(m, b+272, 308888, 20)
	a = m.M
	if y == h {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	aC = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if X == 7 {
		goto f
	}
	e = 0
g:
	if e == 0 {
		f = h
		goto h
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = z
h:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[46])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + A
	j = g & 65535
	k = j << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Y
	aD = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aD
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	Fn9870(m, b+384, b+240, b+224, b+208)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	Fn9873(m, b+368, b+192, b+176, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	l = d + l1
	aE = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aE
	p = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	al = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	Fn10157(m, b+432, b+144, 376, 3613920)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	Fn8763(m, b+352, b+128)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	r = 4688372968735113216
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	ao = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	Fn9218(m, b+416, b+112, b+96, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	Fn9933(m, b+368, b+64, b+48, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		s = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
		*(*int64)(unsafe.Add(a, uint32(l0))) = s
		m.G0 = b + 2544
		return
	}
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(aC)
	goto g
c:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	Fn9162(m, b+368, b+256, 279488, 3613848)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, b, C, D, j, x, E, F, G, H, I, J, K, L, y, c int32
	var z, N, O, P, Q int32
	var d, R, S, T, e, U, V, W, k, X, Y, f, Z, aa, ab, l int64
	var ac, ad, g, ae, af, ag, n, ah, ai, h, aj, ak, al, o, A, am int64
	var an, ao, ap, i, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, p, aC, q, r, aD, s, t, aE, u, v, aF, w, aG float64
	B = m.G0
	b = B - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	x = j + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	aB = *(*float64)(unsafe.Add(a, uint32(x)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aB
	S = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	Fn10157(m, b+288, b+240, 475400, 4304400)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if e == 0 {
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if e != 7 {
		k = e
		q = p
		goto c
	}
	if base.I32_trunc_sat_f64_u(p) != 0 {
		k = e
		q = p
		goto c
	}
g:
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	Fn10157(m, b+288, b+224, 475400, 4304472)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aC = *(*float64)(unsafe.Add(a, uint32(b)+288))
	k = W
	q = aC
c:
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Fn10157(m, b+288, b+208, 475416, 4304544)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if f == 0 {
		goto h
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if f != 7 {
		l = f
		s = r
		goto d
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		l = f
		s = r
		goto d
	}
h:
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	Fn10157(m, b+288, b+192, 475416, 4304616)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aD = *(*float64)(unsafe.Add(a, uint32(b)+288))
	l = ab
	s = aD
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	Fn10157(m, b+288, b+176, 475432, 4304688)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if g == 0 {
		goto i
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if g != 7 {
		n = g
		u = t
		goto e
	}
	if base.I32_trunc_sat_f64_u(t) != 0 {
		n = g
		u = t
		goto e
	}
i:
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	Fn10157(m, b+288, b+160, 475432, 4304760)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aE = *(*float64)(unsafe.Add(a, uint32(b)+288))
	n = ag
	u = aE
e:
	ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	Fn10157(m, b+288, b+144, 475384, 4304832)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if h == 0 {
		goto j
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if h != 7 {
		o = h
		w = v
		goto f
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		o = h
		w = v
		goto f
	}
j:
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	Fn10157(m, b+288, b+128, 475384, 4304904)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+288))
	o = al
	w = aF
f:
	y = 4
	Fn9120(m, b+320, y)
	a = m.M
	aG = *(*float64)(unsafe.Add(a, uint32(b)+320))
	c = j + base.I32_trunc_sat_f64_u(aG)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = s
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = u
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = w
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47])))
	if z != 0 {
		goto k
	}
	N = Fn10115(m, 475496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(N)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	am = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	Fn9394(m, b+288, b+112, 2291496, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
l:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	aq = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	Fn9876(m, b+304, b+80, b+64, b+48, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto m
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn10004(m, l0, b+16, b)
	a = m.M
n:
	m.G0 = b + 2400
	return
a:
	return
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
	goto l
m:
	az = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto n
}
func Fn4894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, B, f, g, h, i, C int32
	var D, E, F, G, H, I, J int32
	var c, K, L, N, O, j, P, Q, R, S, e, T, U, V, W, d int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, k, ah, ai, aj, ak, al int64
	var l, n, am, an, ao, ap, aq, ar, as, at, au, av, o int64
	var aw, p, q, ax, ay, r float64
	s = m.G0
	b = s - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+464)) < 131073 {
		goto d
	}
	Fn8678(m, b+464)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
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
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	Fn10157(m, b+448, b+272, 710344, 5590104)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if w != 72 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+448))
	y = *(*int32)(unsafe.Add(a, uint32(x+base.I32_trunc_sat_f64_u(aw))))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(y)
g:
	j = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(j+-1) {
		goto h
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+432))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto b
	}
c:
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	Fn10157(m, b+304, b+64, 3152, 5590320)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	Fn10157(m, b+400, b+48, 3152, 5590392)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	Fn9873(m, b+304, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(l0))) = o
		m.G0 = b + 2512
		return
	}
a:
	return
f:
	N = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	Fn9872(m, b+432, b+256)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
e:
	Fn10017(m, 42, 97192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	Fn10157(m, b+416, b+224, 710344, 5590176)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	T = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	if e == 0 {
		goto e
	}
	if e != 7 {
		goto i
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(ax) == 0 {
		goto e
	}
i:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn10106(m, f, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+h))) = f
	i = g + l1
	ay = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ay
	U = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	Fn10157(m, b+368, b+208, 710344, 5590248)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 72
	r = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = r
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	Fn9876(m, b+336, b+192, b+176, b+160, b+144)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	Fn9212(m, b+304, b+128, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = r
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	Fn9899(m, b+304, b+96, b+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
h:
	if j == 0 {
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	A = Fn10003(m, b+240)
	a = m.M
	if A == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn4951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, d, e, c, f, g, B, C, D, E, h, F, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	var i, j, k, W, l, n, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, ak, al, o, p, q, r, s, t, u, am, an, ao, ap int64
	var aq, ar, as, at, au, v, w, av, aw, ax, ay, x int64
	var az, aA, aB float64
	y = m.G0
	b = y - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	c = d + e
	az = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = az
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	g = d + f
	aA = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aA
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	W = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
	Fn10157(m, b+336, b+256, 127168, 5586360)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	X = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	Fn9876(m, b+304, b+240, b+224, b+208, b+192)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	Fn10157(m, b+368, b+176, 721928, 5586432)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	h = d + E
	af = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	aB = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aB
	F = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if F == 0 {
		goto d
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	Fn9166(m, b+320, b+160, 137896, b+144, 5586504, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	Fn10157(m, b+304, b+128, 721928, 5586576)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	I = Fn10115(m, 753264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(I)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	r = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	Fn8869(m, b+304, b+112, b+96, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao
	K = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if K == 0 {
		goto e
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	Fn9166(m, b+304, b+64, 473728, b+48, 5586648, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	Fn10157(m, b+304, b+32, 721928, 5586720)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = Fn10113(m, P+6224, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(Q)
	R = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if R == O {
		goto f
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn9166(m, b+304, b+16, 244040, b, 5587080, 1)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
		*(*int64)(unsafe.Add(a, uint32(l0))) = x
		m.G0 = b + 2432
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 96824)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5177(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var S, a, T, U, V, g, W, X, Y, Z, aa, ab, n, o, ac, p int32
	var q, r, ad, s, t, ae, u, v, w, af, ag, ah, x int32
	var y, z, A, ai, aj, ak, B, al, C, am, an, D, ao, ap, aq, ar int64
	var as, at, au, av, aw, E, h, ax, ay, az, aA, aB, aC, aD, aE, F int64
	var G, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, c, H, i, I, e, J, j, K, aO, d, L float64
	var k, N, f, O, l, P, Q, R float64
	S = m.G0
	a = S - 2416
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto b
	}
	T = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(T-(a+336)) < 131073 {
		goto b
	}
	Fn8678(m, a+336)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = y
	V = *(*int32)(unsafe.Add(b, _consts[0]))
	g = V + l1
	aJ = *(*float64)(unsafe.Add(b, uint32(g)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = aJ
	z = int64(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = z
	aK = *(*float64)(unsafe.Add(b, uint32(l2)))
	A = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = z
	ai = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ai
	Fn10157(m, a+304, a+208, 442360, 3786936)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ak
	Fn10157(m, a+288, a+192, 182800, 3787008)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aL = *(*float64)(unsafe.Add(b, uint32(g)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = aL
	B = int64(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = B
	al = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = al
	aM = *(*float64)(unsafe.Add(b, uint32(a)+288))
	C = *(*int64)(unsafe.Add(b, uint32(a)+296))
	Fn10157(m, a+256, a+176, 442360, 3787080)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = an
	Fn10157(m, a+240, a+160, 442376, 3787152)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if base.I32_wrap_i64(C) == 4 {
		goto d
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+248))
	if D&4294967295 != 4 {
		goto e
	}
d:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ar
	Fn9070(m, a+224, 7, a+112, a+96)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+232))
	h = as
f:
	if base.I32_wrap_i64(A) == 4 {
		goto c
	}
	if h&4294967295 == 4 {
		goto c
	}
	if A == 1 {
		d = aK
		goto g
	}
	ax = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ay
	Fn9067(m, a+2400, a+80)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	d = aO
g:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
i:
	if h == 1 {
		u = a + 224
		goto j
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aA
	Fn9067(m, a+2384, a+64)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	u = a + 2384
j:
	f = *(*float64)(unsafe.Add(b, uint32(u)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
l:
	R = base.F64_convert_i32_s(w & t)
m:
	x = base.F64_gt(R, float64(0))
n:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(x)
	m.G0 = a + 2416
	return
a:
	return
e:
	if C == 1 {
		c = aM
		goto o
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = au
	Fn9067(m, a+2400, a+144)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	c = aN
o:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
q:
	if D == 1 {
		p = a + 240
		goto r
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aw
	Fn9067(m, a+2384, a+128)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	p = a + 2384
r:
	e = *(*float64)(unsafe.Add(b, uint32(p)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
t:
	E = 1
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = E
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = base.F64_convert_i32_s(r | o)
	h = E
	goto f
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		n = 0
		goto u
	}
	H = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), H)), c)
	if base.F64_lt(i, float64(0)) != 0 {
		goto v
	}
	I = i
w:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
u:
	o = n
	goto q
v:
	I = base.F64_add(i, H)
	goto w
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		q = 0
		goto x
	}
	J = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), J)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto y
	}
	K = j
z:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
x:
	r = q
	goto t
y:
	K = base.F64_add(j, J)
	goto z
A:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a))) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aI
	ag = Fn10149(m, a+16, a)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = base.B2i32(ag == 1)
	goto n
c:
	aB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aE
	Fn9070(m, a+2400, 6, a+48, a+32)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	F = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = F
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = 0
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = G
	if F != G {
		goto A
	}
	R = Q
	goto m
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		s = 0
		goto B
	}
	L = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), L)), d)
	if base.F64_lt(k, float64(0)) != 0 {
		goto C
	}
	N = k
D:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
B:
	t = s
	goto i
C:
	N = base.F64_add(k, L)
	goto D
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		v = 0
		goto E
	}
	O = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), O)), f)
	if base.F64_lt(l, float64(0)) != 0 {
		goto F
	}
	P = l
G:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
E:
	w = v
	goto l
F:
	P = base.F64_add(l, O)
	goto G
}
func Fn5273(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, K, q, c, e, L, f, k, N, r, s, t, O, P int32
	var u, g, Q, h, l, R, v, w, x, S, T, U, V, y, i, W int32
	var j, n, X, z, A, B, Y, Z, aa int32
	var d, ab, ac, ad, ae, C, D, af, ag, ah, ai, aj, ak, al, am, E int64
	var F, an, ao, ap, aq, ar, as, at, au, av, aw, o, p, G, H, ax int64
	var ay, az, aA int64
	var aB, aC, aD, aE, aF, aG float64
	I = m.G0
	b = I - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ab == 7 {
		goto g
	}
	e = q
h:
	if e == 0 {
		f = q
		goto i
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = L
i:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[50])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + N
	s = k & 65535
	t = s << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	aC = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aC
j:
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	Fn9881(m, b+288, b+176, b+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	u = 0
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aj == 7 {
		goto k
	}
	g = u
l:
	if g == 0 {
		h = u
		goto m
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = Q
m:
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[51])))
	if int32(uint32(l)>>16) != h {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	v = c + R
	w = l & 65535
	x = w << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	aE = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aE
n:
	E = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	Fn9881(m, b+240, b+128, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if U == 0 {
		goto o
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	Fn9166(m, b+224, b+96, 127912, b+80, 3179688, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 0
	aF = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at == 7 {
		goto p
	}
	i = y
q:
	if i == 0 {
		j = y
		goto r
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = W
r:
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[52])))
	if int32(uint32(n)>>16) != j {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	z = c + X
	A = n & 65535
	B = A << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	aG = *(*float64)(unsafe.Add(a, uint32(z+B+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aG
f:
	o = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	G = 4681860698802749440
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		m.G0 = b + 2352
		return
	}
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(aB)
	goto h
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	Fn9162(m, b+224, b+192, 244960, 3179544)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto j
k:
	g = base.I32_trunc_sat_f64_u(aD)
	goto l
d:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	Fn9162(m, b+224, b+144, 277016, 3179616)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto n
o:
	Fn10017(m, 42, 96824)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i = base.I32_trunc_sat_f64_u(aF)
	goto q
e:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	Fn9162(m, b+224, b+64, 245008, 3179760)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var A, b, B, C, i, k, D, E, l, n, c, F, o, G, H, f int32
	var h, I, d, p, J, K, L, N, O, P, Q, R, S int32
	var e, T, U, V, W, X, Y, Z, aa, ab, q, ac, ad, ae, af, ag int64
	var ah, ai, aj, ak, r, al, am, an, ao, ap, aq, ar, as, s, t, u int64
	var v, at, j, w, x, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, g, aH, y, z float64
	A = m.G0
	b = A - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	k = i + l1
	T = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1984)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	aC = *(*float64)(unsafe.Add(a, uint32(k)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aC
	aD = *(*float64)(unsafe.Add(a, uint32(l5)))
	aE = *(*float64)(unsafe.Add(a, uint32(l4)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	Fn10157(m, b+336, b+216, 436112, 5485920)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	Z = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	Fn10157(m, b+336, b+200, 436208, 5485992)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+336))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	l = 5
	Fn9120(m, b+336, l)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+336))
	n = base.I32_trunc_sat_f64_u(g)
	c = i + n
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(Y)
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4694449900782354432
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aD
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aF
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aG
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	if o != 0 {
		goto h
	}
	G = Fn10115(m, 722120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(G)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	ac = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	Fn9394(m, b+256, b+184, 2476752, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	f = b + 240
	h = b + 152
	I = m.G0
	d = I - 48
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	ah = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ai
	Fn8721(m, d+32, d+16)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = ak
	Fn8779(m, f, d)
	a = m.M
d:
	m.G0 = d + 48
	r = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(r+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+240))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*float64)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aH))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[11]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+320, 4)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	Fn10157(m, b+304, b+120, 376, 5486064)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	Fn9306(m, b+256, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+344))
	t = s + -1
	if 3 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	u = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(u) {
		goto n
	}
	v = u
o:
	j = v
g:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	w = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	au = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn9895(m, b+288, b+72, b+56, b+40, 1, b+232)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto p
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2416
	return
l:
	if r == 0 {
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
		goto f
	}
	goto e
b:
	j = s<<43 | base.I64_extend_i32_u(n) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	at = Fn9997(m, g)
	a = m.M
	j = at
	goto g
n:
	v = 9221120237041090560
	goto o
p:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto q
}
func Fn5472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var H, b, I, J, K, j, L, k, N, O, P, l, n, o, Q, p int32
	var q, r, R, S, T, s, U, t, V, W int32
	var c, X, Y, Z, aa, ab, ac, u, ad, ae, af, v, w, ag, ah, ai int64
	var aj, ak, al, am, an, x, y, ao, ap, aq, ar, f, z, as, at, au int64
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, d, A, h, B, e, C, i, D, E, F, g, G, aG float64
	H = m.G0
	b = H - 2448
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Fn10157(m, b+352, b+256, 131160, 3794928)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	j = Fn10129(m, b+240, 123752, 5)
	a = m.M
	if j != 0 {
		goto d
	}
	g = base.F64_convert_i32_u(j)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = g
	G = float64(0)
	if base.F64_gt(g, G)|base.F64_lt(g, G) != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	t = U + l1
	aG = *(*float64)(unsafe.Add(a, uint32(t)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aG
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	z = int64(*(*uint8)(unsafe.Add(a, uint32(t)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	as = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn9933(m, b+336, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto g
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2448
	return
a:
	return
d:
	ab = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	k = L + l1
	aF = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aF
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	Fn10157(m, b+304, b+224, 442360, 3795000)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	Fn10157(m, b+288, b+208, 182800, 3795072)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if base.I32_wrap_i64(v) == 4 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if w&4294967295 == 4 {
		goto c
	}
	if v == 1 {
		l = b + 336
		goto i
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	Fn9067(m, b+2432, b+192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = b + 2432
i:
	d = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
k:
	if w == 1 {
		p = b + 288
		goto l
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	Fn9067(m, b+2416, b+176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = b + 2416
l:
	e = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
n:
	F = base.F64_convert_i32_s(r & o)
o:
	s = base.F64_gt(F, float64(0))
p:
	g = base.F64_convert_i32_u(s)
	goto e
q:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	S = Fn10149(m, b+128, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = base.B2i32(S == 1)
	goto p
c:
	ak = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	Fn9070(m, b+2432, 6, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	x = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 0
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = y
	if x != y {
		goto q
	}
	F = E
	goto o
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto r
	}
	A = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), A)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto s
	}
	B = h
t:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
r:
	o = n
	goto k
s:
	B = base.F64_add(h, A)
	goto t
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		q = 0
		goto u
	}
	C = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), C)), e)
	if base.F64_lt(i, float64(0)) != 0 {
		goto v
	}
	D = i
w:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
u:
	r = q
	goto n
v:
	D = base.F64_add(i, C)
	goto w
g:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto h
}
func Fn5768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, v, e, w, x, f, y, z, A, B, C, D, E int32
	var g, F, G, H int32
	var c, I, J, K, L, h, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, d, ae, af, ag, ah, i, j, k, l int64
	var ai, aj, ak, al, am, an, ao, ap, aq, n, ar, as int64
	var at, o, p, q, au, r float64
	s = m.G0
	b = s - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	c = 0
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
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	Fn10157(m, b+416, b+272, 139696, 5099208)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	h = 2
	e = Fn10129(m, b+256, 606096, 13)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(e)
	if e == 0 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = O
	Fn10157(m, b+400, b+240, 150880, 5099280)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	Fn10157(m, b+384, b+224, 139696, 5099352)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	f = Fn10129(m, b+208, 102208, 10)
	a = m.M
	if f != 0 {
		goto f
	}
	d = h
	o = base.F64_convert_i32_u(f)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	if 1 < uint64(d+-1) {
		goto h
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+368))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
d:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
e:
	m.G0 = b + 2480
	return
a:
	return
f:
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	Fn10157(m, b+368, b+192, 150880, 5099424)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	Fn10157(m, b+352, b+176, 183536, 5099496)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Fn10157(m, b+336, b+160, 111736, 5099568)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	Fn9886(m, b+288, b+144, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	at = *(*float64)(unsafe.Add(a, uint32(b)+288))
	d = ad
	o = at
	goto g
b:
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	Fn10157(m, b+288, b+96, 150880, 5099640)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	Fn10157(m, b+288, b+80, 139696, 5099712)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	g = Fn10129(m, b+64, 603816, 10)
	a = m.M
	if g != 0 {
		goto i
	}
	n = 2
	r = base.F64_convert_i32_u(g)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = r
	goto d
h:
	if d == 0 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	C = Fn10003(m, b+112)
	a = m.M
	if C != 0 {
		goto d
	}
	goto b
i:
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	Fn10157(m, b+320, b+48, 150880, 5099784)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	Fn10157(m, b+304, b+32, 368, 5099856)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn5764(m, b+288, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	au = *(*float64)(unsafe.Add(a, uint32(b)+288))
	n = aq
	r = au
	goto j
}
func Fn5838(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, P, Q, R, S, x, T, o, g, y, p, q, c, z, U int32
	var V, A, W, X, Y, Z, aa, B, ab, h, ac, C, i, ad int32
	var D, j, ae, af, ag, ah, E, F, ai, aj, ak, al, d, am, r, G int64
	var an, ao, s, ap, aq, t, e, H, I, ar, as, f, at, au, av, J int64
	var aw, k, ax, ay, az int64
	var aA, aB, aC, K, aD, u, v, w, L, l, N, aE, n float64
	O = m.G0
	b = O - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(P-(b+272)) < 131073 {
		goto g
	}
	Fn8678(m, b+272)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R != 6 {
		goto k
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	m.G0 = b + 2320
	return
a:
	return
k:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = 0
	F = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if F == 72 {
		o = x
		goto l
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	Fn9115(m, b+256, b+160)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	Fn10116(m, b+144)
	a = m.M
	aB = *(*float64)(unsafe.Add(a, uint32(b)+256))
	o = base.I32_trunc_sat_f64_u(aB)
l:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	y = base.I32_trunc_sat_f64_u(aA)
	p = g + y
	q = g + o
	c = x
m:
	if F != 72 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z <= c {
		goto i
	}
	if uint32(z) <= uint32(c) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(U) <= uint32(c) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+V+c<<3)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto o
	}
	u = base.F64_reinterpret_i64(d)
	s = 1
j:
	l = u
	h = c + 1
	f = s
c:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = l
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	Fn9879(m, b+208, b+80, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = 1
	N = float64(1)
	J = 2
	aw = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if aw != 1 {
		i = C
		k = J
		n = N
		goto d
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_eq(aE, float64(-1)) != 0 {
		c = h
		goto m
	}
	i = C
	k = J
	n = N
d:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if ax != 0 {
		goto p
	}
	if o == 0 {
		goto q
	}
p:
	Fn10117(m)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	Fn9116(m, b+208, b+48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
q:
	if i == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	goto h
i:
	i = 0
	k = 0
	n = float64(0)
	goto d
n:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	Fn9207(m, b+208, b+128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	v = *(*float64)(unsafe.Add(a, uint32(b)+208))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(Y) < 3 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(Z) <= 2 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = *(*int64)(unsafe.Add(a, uint32(g+aa)+16))
	if e == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(e) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
f:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(I+-1) {
		goto t
	}
	w = float64(0)
	L = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_gt(L, w)|base.F64_lt(L, w) != 1 {
		l = v
		h = c
		f = t
		goto c
	}
	i = 0
	k = 0
	n = w
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(y)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	an = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	Fn9424(m, b+208, b+96, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+216))
	aD = *(*float64)(unsafe.Add(a, uint32(b)+208))
	u = aD
	s = ao
	goto j
o:
	if d&4398046511104 == 0 {
		goto u
	}
	A = b + 208
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	aC = *(*float64)(unsafe.Add(a, uint32(b)+208))
	K = aC
	r = am
v:
	if base.I32_wrap_i64(r) != 0 {
		u = K
		s = r
		goto j
	}
	goto b
u:
	K = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	r = int64(uint64(d)>>43) & 255
	goto v
e:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	goto f
s:
	if e&4398046511104 != 0 {
		B = b + 176
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto f
t:
	if I == 0 {
		l = v
		h = c
		f = t
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	ab = Fn10003(m, b+112)
	a = m.M
	if ab != 0 {
		goto i
	}
	l = v
	h = c
	f = t
	goto c
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
}
func Fn5925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, h, c, p, D, E, F, i, j, q, e, r, k int32
	var G, H, I, s, J, K, L, N, O, P int32
	var d, t, f, Q, l, u, R, S, n, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, v, an, ao int64
	var ap, aq int64
	var ar, w, g, as, x, at, o, y, z float64
	A = m.G0
	b = A - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+256)) < 131073 {
		goto f
	}
	Fn8678(m, b+256)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	p = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4663679724281659392
	Fn10056(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = d
	Fn10056(m, l1)
	a = m.M
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+464)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = 4607182418800017408
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+448)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = d
c:
	Fn5926(m, b+240, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*float64)(unsafe.Add(a, uint32(c)+472)) = ar
	t = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*uint8)(unsafe.Add(a, uint32(c)+480)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto k
	}
	Fn10056(m, l1)
	a = m.M
k:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+496)))
	w = *(*float64)(unsafe.Add(a, uint32(c)+488))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = base.I64_extend_i32_u(i)
	g = *(*float64)(unsafe.Add(a, uint32(c)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = g
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(j) & 255
	if i != 72 {
		goto l
	}
	if j&255 != 1 {
		goto d
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto g
	}
	e = base.I32_trunc_sat_f64_u(g)
m:
	if 2147483646 < uint32(e) {
		goto h
	}
	if base.F64_ne(g, base.F64_convert_i32_u(e)) != 0 {
		goto h
	}
	r = base.I32_trunc_sat_f64_u(w)
	k = h + r
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(G) <= uint32(e) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(H) <= uint32(e) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = *(*int64)(unsafe.Add(a, uint32(h+I+e<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto n
	}
	n = 1
	o = base.F64_reinterpret_i64(f)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = o
e:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn9881(m, b+224, b+32, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(v+-1) {
		goto o
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+224))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto c
	}
j:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	m.G0 = b + 2304
	return
a:
	return
d:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn9878(m, b+176, b+112, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	goto e
l:
	if i&127 != 67 {
		goto d
	}
	if j&255 != 1 {
		goto d
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	Fn9060(m, b+176, b+144, b+128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	goto e
g:
	if base.F64_gt(g, float64(0)) != 0 {
		goto p
	}
	q = 0
q:
	e = q
	goto m
p:
	q = -1
	goto q
h:
	T = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn9878(m, b+192, b+80, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
b:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(r)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	Fn9424(m, b+176, b+48, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	at = *(*float64)(unsafe.Add(a, uint32(b)+176))
	n = S
	o = at
	goto i
n:
	if f&4398046511104 == 0 {
		goto r
	}
	s = b + 176
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	as = *(*float64)(unsafe.Add(a, uint32(b)+176))
	l = Q
	x = as
s:
	if base.I32_wrap_i64(l) != 0 {
		n = l
		o = x
		goto i
	}
	goto b
r:
	l = int64(uint64(f)>>43) & 255
	x = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto s
o:
	if v == 0 {
		goto c
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	P = Fn10003(m, b)
	a = m.M
	if P == 0 {
		goto c
	}
	goto j
	goto j
}
func Fn5935(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var z, a, A, B, j, k, C, D, E, F, G, H, d, I, l, J int32
	var K, f, e, L, N, O, P int32
	var c, n, Q, R, S, T, U, V, W, o, X, Y, p, q, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, g, r, s, al, t, h int64
	var u, v, am, an, ao, ap, aq int64
	var i, ar, w, x, as, at, y, au float64
	z = m.G0
	a = z - 2448
	m.G0 = a
	if 33030144 <= uint32(a+400) {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(A-(a+400)) < 131073 {
		goto c
	}
	Fn8678(m, a+400)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	k = j + l1
	i = float64(3)
g:
	Fn5926(m, a+368, l1)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = int64(*(*uint8)(unsafe.Add(b, uint32(k)+576)))
	ar = *(*float64)(unsafe.Add(b, uint32(k)+568))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = n
	Q = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Q
	Fn10157(m, a+320, a+208, 569688, 4488936)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = W
	Fn9870(m, a+288, a+192, a+176, a+160)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if 1 < uint64(o+-1) {
		goto h
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+288))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto d
	}
e:
	Fn5927(m, a+304, l1)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ao
	Fn5930(m, a+272, l1, a+16)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a))) = aq
	Fn10015(m, a)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	y = *(*float64)(unsafe.Add(b, uint32(a)+384))
	g = *(*int64)(unsafe.Add(b, uint32(a)+392))
	if g&-129 != 67 {
		goto j
	}
	d = -32
k:
	I = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[54])))
	if I != base.I32_trunc_sat_f64_u(y) {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[55]))) = 0
l:
	l = d + 4
	if l != 0 {
		d = l
		goto k
	}
j:
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	r = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = r
	s = 1
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	al = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = al
	au = Fn9549(m, a+64, a+48)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, _consts[4])))
	f = Fn10049(m, K, 72)
	b = m.M
	e = j + f
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = f + 16
	*(*int32)(unsafe.Add(b, uint32(e))) = 1
	t = base.I64_reinterpret_f64(au)
	if 18444492273895866367 < uint64(t) {
		goto m
	}
	h = t
n:
	if h == 0 {
		goto o
	}
	u = h
p:
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = u
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = base.F64_convert_i32_u(f)
	v = 72
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	am = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = am
	Fn9100(m, l0, a+32)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.G0 = a + 2448
	return
d:
	Fn5927(m, a+352, l1)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+360))
	q = *(*int64)(unsafe.Add(b, uint32(a)+392))
	if q&4294967167 != 67 {
		goto q
	}
	if p&4294967167 != 67 {
		goto b
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ac
	Fn10122(m, a+336, a+96, a+80)
	b = m.M
f:
	aj = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ak
	if base.F64_gt(i, float64(0)) != 0 {
		i = base.F64_add(i, float64(-1))
		goto g
	}
	goto i
h:
	if o == 0 {
		goto e
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Y
	F = Fn10003(m, a+144)
	b = m.M
	if F == 0 {
		goto e
	}
	goto d
b:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ag
	Fn9559(m, a+256, a+128, a+112)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ai
	goto f
q:
	if q != 1 {
		goto b
	}
	if p != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = 1
	as = *(*float64)(unsafe.Add(b, uint32(a)+384))
	at = *(*float64)(unsafe.Add(b, uint32(a)+352))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = base.F64_add(as, at)
	goto f
m:
	h = 9221120237041090560
	goto n
o:
	u = -2243003720663040
	goto p
}
func Fn7210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, n, c, d, N, e, j, O, o, p, q, P, Q int32
	var r, f, R, g, k, S, s, t, u, T, U, V, v, h, W, i int32
	var l, X, w, x, y, Y, Z, aa int32
	var z, ab, ac, ad, ae, A, B, C, D, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, E, F, G int64
	var H, az, aA, aB, aC, I int64
	var aD, aE, aF, aG, aH, aI float64
	J = m.G0
	b = J - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ab == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = N
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[56])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + O
	p = j & 65535
	q = p << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	aE = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aE
i:
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	C = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	Fn9870(m, b+240, b+176, b+160, b+144)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 0
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ah == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = R
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[57])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + S
	t = k & 65535
	u = t << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	aG = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aG
m:
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	Fn10157(m, b+256, b+112, 127912, 3871896)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	Fn9870(m, b+240, b+96, b+80, b+64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = 0
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if av == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = W
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[58])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + X
	x = l & 65535
	y = x << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	aI = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aI
q:
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	G = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		goto r
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
s:
	m.G0 = b + 2336
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aD)
	goto g
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	Fn9162(m, b+240, b+192, 444056, 3871752)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aF)
	goto k
d:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	Fn9162(m, b+240, b+128, 443768, 3871824)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aH)
	goto o
e:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	Fn9162(m, b+240, b+48, 444056, 3871968)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto q
r:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto s
}
func Fn7446(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var y, a, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, d int32
	var c, P, Q, R, S, T, U, V, W, f, X, Y, Z, aa, g, h int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, e, al, am, an, ao, ap int64
	var i, j, k, l, n, o, p, q, r, aq, ar int64
	var s, t, u, v, w, x float64
	y = m.G0
	a = y - 2496
	m.G0 = a
	if 33030144 <= uint32(a+448) {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(z-(a+448)) < 131073 {
		goto d
	}
	Fn8678(m, a+448)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	P = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = Q
	Fn10157(m, a+432, a+272, 428544, 5398008)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = S
	Fn10157(m, a+416, a+256, 98880, 5398080)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = W
	Fn9881(m, a+400, a+240, a+224)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+408))
	if 1 < uint64(f+-1) {
		goto h
	}
	s = *(*float64)(unsafe.Add(b, uint32(a)+400))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto e
	}
b:
	e = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = e
	al = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = al
	if 1 < uint64(e+-1) {
		goto i
	}
	u = *(*float64)(unsafe.Add(b, uint32(a)+400))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto f
	}
c:
	r = *(*int64)(unsafe.Add(b, uint32(a)+392))
	if 1 < uint64(r+-1) {
		goto j
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+384))
	x = float64(0)
	d = base.F64_gt(w, x) | base.F64_lt(w, x)
g:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(d)
	m.G0 = a + 2496
	return
a:
	return
e:
	Z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aa
	Fn10157(m, a+384, a+192, 428544, 5398152)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = g
	h = 4683614969604866048
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	ab = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ac
	Fn9900(m, a+368, a+176, a+160)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ae
	Fn10157(m, a+352, a+144, 101728, 5398224)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ai
	Fn9881(m, a+320, a+128, a+112)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ak
	goto b
h:
	if f == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Y
	E = Fn10003(m, a+208)
	b = m.M
	if E == 0 {
		goto b
	}
	goto e
f:
	ao = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ap
	Fn10157(m, a+320, a+80, 428544, 5399160)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = j
	k = 4683614969604866048
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	Fn9900(m, a+320, a+64, a+48)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = o
	p = 4694307514026557440
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	Fn7449(m, a+384, a+32, a+16)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
i:
	if e == 0 {
		goto c
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = an
	J = Fn10003(m, a+96)
	b = m.M
	if J == 0 {
		goto c
	}
	goto f
j:
	if base.B2i32(r == 0) != 0 {
		d = 0
		goto g
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a))) = ar
	O = Fn10003(m, a)
	b = m.M
	d = O
	goto g
}
func Fn8415(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, Q, p, c, d, R, e, j, S, q, r, s, T, U int32
	var V, t, f, W, g, k, X, u, v, w, Y, Z, aa, x, h, ab int32
	var i, l, ac, y, z, A, ad, ae, af int32
	var B, ag, ah, ai, aj, C, D, n, ak, al, am, an, ao, ap, aq, E int64
	var F, o, ar, as, at, au, av, aw, ax, G, ay, H, I, az, aA int64
	var aB, aC, J, K, aD, aE, L, N, aF, aG float64
	O = m.G0
	b = O - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(P-(b+208)) < 131073 {
		goto d
	}
	Fn8678(m, b+208)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ag == 7 {
		goto j
	}
	d = p
k:
	if d == 0 {
		e = p
		goto l
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = R
l:
	if e == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[59])))
	if int32(uint32(j)>>16) != e {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	q = c + S
	r = j & 65535
	s = r << 3
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	aC = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aC
m:
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	Fn10157(m, b+176, b+112, 267624, 3361704)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	ak = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	if 1 < uint64(n+-1) {
		goto n
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+176))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto f
	}
b:
	m.G0 = b + 2256
	return
a:
	return
j:
	d = base.I32_trunc_sat_f64_u(aB)
	goto k
e:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	Fn9162(m, b+160, b+128, 268136, 3361632)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto m
o:
	Fn10017(m, 42, 96824)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = 0
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an == 7 {
		goto p
	}
	f = t
q:
	if f == 0 {
		g = t
		goto r
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = W
r:
	if g == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[60])))
	if int32(uint32(k)>>16) != g {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	u = c + X
	v = k & 65535
	w = v << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	aE = *(*float64)(unsafe.Add(a, uint32(u+w+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aE
s:
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn10157(m, b+160, b+64, 261424, 3361848)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	ar = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	if 1 < uint64(o+-1) {
		goto t
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+176))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		goto c
	}
	goto b
n:
	if n == 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	V = Fn10003(m, b+96)
	a = m.M
	if V == 0 {
		goto b
	}
	goto f
p:
	f = base.I32_trunc_sat_f64_u(aD)
	goto q
g:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	Fn9162(m, b+160, b+80, 268120, 3361776)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto s
c:
	x = 0
	aF = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if au == 7 {
		goto u
	}
	h = x
v:
	if h == 0 {
		i = x
		goto w
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ab
w:
	if i == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[61])))
	if int32(uint32(l)>>16) != i {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	y = c + ac
	z = l & 65535
	A = z << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	aG = *(*float64)(unsafe.Add(a, uint32(y+A+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aG
i:
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	ay = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	if base.I32_wrap_i64(G) == 0 {
		goto o
	}
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	az = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9166(m, b+160, b+16, 263608, b, 3361992, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
t:
	if o == 0 {
		goto c
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	aa = Fn10003(m, b+48)
	a = m.M
	if aa != 0 {
		goto b
	}
	goto c
u:
	h = base.I32_trunc_sat_f64_u(aF)
	goto v
h:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	Fn9162(m, b+160, b+32, 245536, 3361920)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn9056(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, h, i, d, E, F, j, k, G, H, l, n, I, J, o, K int64
	var L, N, O, P, p, q, e, Q, R, r, s, S, T, U, V, t int64
	var u, W, X, Y, Z, v, aa, ab, ac, ad, ae, af, ag int64
	var ah, b, w, ai, aj, ak, x, al, am, an, f, y, ao, ap, aq, z int32
	var ar, as, at, g, au int32
	var A, B, av, C, D, aw float64
	c = 0
	ah = m.G0
	b = ah - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	i = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	d = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	w = Fn10151(m, b+240, b+224)
	a = m.M
	if w != 2 {
		x = w
		goto e
	}
	if base.B2i32(d != 2)&base.B2i32(d != 1) != 0 {
		goto c
	}
	if d == 2 {
		goto f
	}
	B = A
g:
	if base.F64_ne(B, float64(0)) != 0 {
		goto c
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+2856))
	x = base.B2i32(ak == ai)
e:
	if x == 0 {
		goto c
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	k = 4658604378607845376
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	Fn9303(m, b+320, b+208, b+192, 1769632442)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
h:
	o = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
	if base.I32_wrap_i64(o) != 6 {
		goto i
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Fn9881(m, l0, b+144, b+128)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f&-129 == 67 {
		goto b
	}
	if f < 6 {
		goto b
	}
	av = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(av) == 0) != 0 {
		goto b
	}
i:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	q = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	e = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	y = Fn10151(m, b+112, b+96)
	a = m.M
	if y != 2 {
		z = y
		goto j
	}
	if base.B2i32(e != 2)&base.B2i32(e != 1) != 0 {
		goto d
	}
	if e == 2 {
		goto k
	}
	D = C
l:
	if base.F64_ne(D, float64(0)) != 0 {
		goto d
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+2856))
	z = base.B2i32(aq == ao)
j:
	if z == 0 {
		goto d
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	s = 4658639562979934208
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn9303(m, b+352, b+80, b+64, -1308455042)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
m:
	v = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	if base.I32_wrap_i64(v) != 6 {
		goto n
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn9881(m, b+352, b+16, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g&-129 == 67 {
		goto b
	}
	if g < 6 {
		goto b
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aw) == 0) != 0 {
		goto b
	}
n:
	Fn10017(m, 42, 2936)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	n = 4658639562979934208
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	Fn9303(m, b+320, b+176, b+160, -1308455042)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto h
f:
	B = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(A))
	goto g
a:
	return
b:
	m.G0 = b + 368
	return
d:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	u = 4658604378607845376
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn9303(m, b+352, b+48, b+32, 1769632442)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	goto m
k:
	D = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto l
}
func Fn9235(m *base.Module, l0 int32) int32 {
	a := m.M
	var aO, b, aP, Q, c, w, R, p, S, aQ, T, U, x, y, aR, V int32
	var z, f, W, X, Y, Z, A, aa, B, aS, aT, i, q, d, C, ab int32
	var aU, aV, aW, aX, aY, aZ, ac, a0, D, ad, E, r, s, a1, ae, a2 int32
	var af, a3, a4, ag, a5, ah, ai, a6, aj, ak, a7, a8, a9, al, j, F int32
	var k, am, an, l, G, ba, ao, bb, ap, H, I, t, aq, ar, as, u int32
	var J, v, bc, at, n, au, av, bd, aw, ax, be, ay, K, bf, bg, az int32
	var L, aA, aB, o, aC, bh, bi, N, O, P, bj, aD, bk, g, bl, aE int32
	var bm, h int32
	var bn, bo, aF, bp, bq, br, bs, bt, aG, aH, aI, aJ, bu, aK, aL, aM int64
	var bv int64
	var aN, bw, e, bx float64
	_ = aV
	aO = m.G0
	b = aO - 144
	m.G0 = b
	bn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	Fn9295(m, b+128, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto g
	}
	Q = 352
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(c)+352))
	R = w + Q
	if w < 4 {
		x = Q
		y = 374761393
		goto h
	}
	p = 356
	S = 374761393
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(c+p)))
	T = base.I32_rotl(aQ*-1028477379+S, int32(17)) * 668265263
	U = p + 4
	if U <= R {
		p = U
		S = T
		goto i
	}
	x = p + 0
	y = T
h:
	aN = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if x == R {
		z = y
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+x)+4))
	V = -1
	z = base.I32_rotl(aR&int32(int64(V<<(uint(w<<3)%32))^int64(V))*-1028477379+y, int32(17)) * 668265263
j:
	f = 0
	W = base.I32_trunc_sat_f64_u(aN)
	if W == f {
		h = f
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	X = (int32(uint32(z)>>15) ^ z) * -2048144777
	Y = (int32(uint32(X)>>13) ^ X) * -1028477379
	Z = 16
	A = int32(uint32(Y)>>(uint(Z)%32)) ^ Y
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	bp = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	aa = b + 128
	B = b + 64
	aS = 0
	aT = m.G0
	i = aT - Z
	m.G0 = i
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*float64)(unsafe.Add(a, uint32(B)))
	d = base.I32_trunc_sat_f64_u(bw)
	C = q + d
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(C)+6)))
	if ab == aS {
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if aU&16 == 0 {
		goto k
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = aW + 1
k:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[63]))
	aZ = *(*int32)(unsafe.Add(a, uint32(q+aY+ab*24)+8))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	bq = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(i))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = br
	a0 = Fn9161(m, i)
	a = m.M
	if ac == aX {
		goto l
	}
	D = aZ
	ad = ac
	E = a0
m:
	r = q + E
	s = q + D
	a1 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	ae = 12
	a2 = *(*int32)(unsafe.Add(a, uint32(s+ae)))
	*(*int32)(unsafe.Add(a, uint32(r+4))) = a2
	af = 16
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(s+af))))
	*(*uint8)(unsafe.Add(a, uint32(r+af))) = uint8(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(s+17))))
	*(*uint8)(unsafe.Add(a, uint32(r+18))) = uint8(a4)
	ag = ad + -1
	if ag != 0 {
		D = D + ae
		ad = ag
		E = E + 20
		goto m
	}
l:
	if d == 0 {
		goto b
	}
	a5 = 0
	ah = *(*int32)(unsafe.Add(a, _consts[64]))
	if ah == a5 {
		goto b
	}
	ai = int32(uint32(d) >> 4)
	if uint32(d) < uint32(ah) {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[65]))
	aj = int32(uint32(d) >> 5)
	ak = a6 + aj&134217472 + aj&224
	bs = *(*int64)(unsafe.Add(a, uint32(ak)))
	bt = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	if bs&(int64(1)<<(uint(base.I64_extend_i32_u(ai))%64))&(bt^-1) == 0 {
		goto o
	}
n:
	a7 = *(*int32)(unsafe.Add(a, _consts[66]))
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(a7+int32(uint32(d)>>9)))) = uint8(a8)
o:
	a9 = *(*int32)(unsafe.Add(a, _consts[29]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(a9+ai))))
	if al == 7 {
		goto b
	}
	if al == 246 {
		goto b
	}
	Fn10053(m, d, 7)
	a = m.M
b:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(aa))) = aG
	m.G0 = i + 16
	j = c + W
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if am&8 != 0 {
		goto p
	}
	an = F * 20
	if an < 1 {
		h = f
		goto a
	}
	l = k
q:
	G = c + l
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if ba != A {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if ao == 352 {
		g = l
		goto c
	}
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(G+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(ao)
	aI = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	bu = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	bb = Fn10130(m, b+16, b)
	a = m.M
	if bb != 0 {
		g = l
		goto c
	}
r:
	ap = l + 20
	if ap < an+k {
		l = ap
		goto q
	}
	h = f
a:
	m.G0 = b + 144
	return h
g:
	return 0
c:
	if g == 0 {
		h = f
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(l0)))
	bl = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bx))))
	aE = c + g
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+17)) = uint8(bm)
	*(*float64)(unsafe.Add(a, uint32(aE)+8)) = base.F64_convert_i32_u(bl)
	h = g
	goto a
p:
	if am&32 == 0 {
		goto s
	}
	H = c + k
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+19)))
	t = I & 31
	aq = int32(1) << (uint(I) % 32)
	if aq < 16 {
		u = 0
		goto d
	}
	if 15 < uint32(t) {
		goto t
	}
	e = base.F64_convert_i32_u(int32(5) << (uint(t) % 32))
u:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto e
	}
	u = base.I32_trunc_sat_f64_s(e)
d:
	J = int32(int64(H) + int64(int32(20)<<(uint(I)%32)))
	if u == 0 {
		goto v
	}
	base.MemoryFill(m, J, int32(0), u)
v:
	if F < 1 {
		goto w
	}
	v = 0
x:
	bc = *(*int32)(unsafe.Add(a, uint32(H+v*20)))
	at = bc
y:
	n = at & int32(int64(int32(2)<<(uint(t)%32))+int64(int32(-1)))
	if aq < 32769 {
		goto z
	}
	au = 2
	av = J + int32(uint32(n)>>(uint(au)%32))*20 + n<<(uint(au)%32)&12
	bd = *(*int32)(unsafe.Add(a, uint32(av)))
	if bd != 0 {
		goto f
	}
	aw = v + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	K = aw
A:
	if K != F {
		v = K
		goto x
	}
w:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bg = bf & 223
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(bg)
s:
	az = c + k
	L = int32(*(*uint8)(unsafe.Add(a, uint32(az)+19)))
	aA = int32(int64(az) + int64(int32(20)<<(uint(L)%32)))
	aB = A
B:
	o = aB & int32(int64(int32(2)<<(uint(L)%32))+int64(int32(-1)))
	if int32(1)<<(uint(L)%32) < 32769 {
		goto C
	}
	aC = 2
	bh = *(*int32)(unsafe.Add(a, uint32(aA+int32(uint32(o)>>(uint(aC)%32))*20+o<<(uint(aC)%32)&12)))
	N = bh
D:
	if N == 0 {
		h = f
		goto a
	}
	O = k + -20 + N*20
	P = c + O
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if bj != A {
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if aD == 352 {
		g = O
		goto c
	}
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(P)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(aD)
	aL = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	bv = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	bk = Fn10130(m, b+48, b+32)
	a = m.M
	if bk != 0 {
		g = O
		goto c
	}
E:
	aB = o + 1
	goto B
e:
	if base.F64_lt(e, float64(0)) != 0 {
		goto F
	}
	ar = 2147483647
G:
	if base.F64_ne(e, e) != 0 {
		goto H
	}
	as = ar
I:
	u = as
	goto d
t:
	e = base.F64_convert_i32_s(int32(10) << (uint(t) % 32))
	goto u
F:
	ar = -2147483648
	goto G
H:
	as = 0
	goto I
J:
	ay = v + 1
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(ay)
	K = ay
	goto A
f:
	at = n + 1
	goto y
z:
	ax = J + n>>3*20 + n<<1&14
	be = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if be == 0 {
		goto J
	}
	goto f
C:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(aA+o>>3*20+o<<1&14))))
	N = bi
	goto D
}
func Fn9236(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a1, b, a2, y, X, c, z, Y, n, Z, a3, aa, ab, A, B, a4 int32
	var ac, C, ad, ae, af, D, ag, E, a5, a6, f, o, d, F, ah, a7 int32
	var a8, a9, ba, bb, bc, ai, bd, G, aj, H, p, q, be, ak, bf, al int32
	var bg, bh, am, bi, an, ao, bj, ap, aq, bk, bl, bm, ar, I, r, as int32
	var bn, at, g, J, bo, au, bp, av, aw, bq, ax, s, br, K, L, t int32
	var ay, az, bs, u, N, v, bt, aA, h, aB, aC, bu, aD, aE, bv, aF int32
	var O, bw, bx, aG, P, aH, aI, i, aJ, by, bz, Q, R, S, bA, aK int32
	var bB, j, bC, aL, aM, e, w, T, U, V, aN, aO, bD, bE, W, bF int32
	var bG, bH int32
	var k, aP, bI, bJ, l, bK float64
	var bL, bM, x, bN, bO, bP, bQ, bR, aQ, aR, aS, aT, bS, bT, bU, aU int64
	var aV, aW, aX, bV, aY, aZ, bW, bX, bY, bZ, a0 int64
	_ = a8
	a1 = m.G0
	b = a1 - 224
	m.G0 = b
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a2 != 72 {
		goto j
	}
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(k, float64(4.294967295e+09)) != 0 {
		goto k
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bM
	Fn8778(m, b+208, b+96)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if x == 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+208))
	y = base.I32_trunc_sat_f64_u(aP)
	if x != 7 {
		goto l
	}
	if y == 0 {
		goto a
	}
l:
	X = 352
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+352))
	Y = z + X
	if z < 4 {
		A = X
		B = 374761393
		goto m
	}
	n = 356
	Z = 374761393
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+n)))
	aa = base.I32_rotl(a3*-1028477379+Z, int32(17)) * 668265263
	ab = n + 4
	if ab <= Y {
		n = ab
		Z = aa
		goto n
	}
	A = n + 0
	B = aa
m:
	if A == Y {
		C = B
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+A)+4))
	ac = -1
	C = base.I32_rotl(a4&int32(int64(ac<<(uint(z<<3)%32))^int64(ac))*-1028477379+B, int32(17)) * 668265263
o:
	if y == 0 {
		goto a
	}
	ad = (int32(uint32(C)>>15) ^ C) * -2048144777
	ae = (int32(uint32(ad)>>13) ^ ad) * -1028477379
	af = 16
	D = int32(uint32(ae)>>(uint(af)%32)) ^ ae
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aP
	bN = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	ag = b + 208
	E = b + 80
	a5 = 0
	a6 = m.G0
	f = a6 - af
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = *(*float64)(unsafe.Add(a, uint32(E)))
	d = base.I32_trunc_sat_f64_u(bI)
	F = o + d
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(F)+6)))
	if ah == a5 {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if a7&16 == 0 {
		goto p
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = a9 + 1
p:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[63]))
	bc = *(*int32)(unsafe.Add(a, uint32(o+bb+ah*24)+8))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	bO = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bP
	bd = Fn9161(m, f)
	a = m.M
	if ai == ba {
		goto q
	}
	G = bc
	aj = ai
	H = bd
r:
	p = o + H
	q = o + G
	be = *(*int32)(unsafe.Add(a, uint32(q+8)))
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	ak = 12
	bf = *(*int32)(unsafe.Add(a, uint32(q+ak)))
	*(*int32)(unsafe.Add(a, uint32(p+4))) = bf
	al = 16
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(q+al))))
	*(*uint8)(unsafe.Add(a, uint32(p+al))) = uint8(bg)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(q+17))))
	*(*uint8)(unsafe.Add(a, uint32(p+18))) = uint8(bh)
	am = aj + -1
	if am != 0 {
		G = G + ak
		aj = am
		H = H + 20
		goto r
	}
q:
	if d == 0 {
		goto b
	}
	bi = 0
	an = *(*int32)(unsafe.Add(a, _consts[64]))
	if an == bi {
		goto b
	}
	ao = int32(uint32(d) >> 4)
	if uint32(d) < uint32(an) {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, _consts[65]))
	ap = int32(uint32(d) >> 5)
	aq = bj + ap&134217472 + ap&224
	bQ = *(*int64)(unsafe.Add(a, uint32(aq)))
	bR = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	if bQ&(int64(1)<<(uint(base.I64_extend_i32_u(ao))%64))&(bR^-1) == 0 {
		goto t
	}
s:
	bk = *(*int32)(unsafe.Add(a, _consts[66]))
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(d)>>9)))) = uint8(bl)
t:
	bm = *(*int32)(unsafe.Add(a, _consts[29]))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(bm+ao))))
	if ar == 7 {
		goto b
	}
	if ar == 246 {
		goto b
	}
	Fn10053(m, d, 7)
	a = m.M
b:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(ag))) = aQ
	m.G0 = f + 16
	I = c + y
	r = *(*int32)(unsafe.Add(a, uint32(I)+12))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if as&8 != 0 {
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	at = bn * 20
	if at < 1 {
		goto a
	}
	g = r
v:
	J = c + g
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if bo != D {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if au == 352 {
		j = g
		goto c
	}
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(J+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(au)
	aS = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = bS
	bp = Fn10130(m, b+16, b)
	a = m.M
	if bp != 0 {
		j = g
		goto c
	}
w:
	av = g + 20
	if av < at+r {
		g = av
		goto v
	}
a:
	bK = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = base.I32_trunc_sat_f64_u(bK)
	if base.F64_gt(k, float64(-1)) == 0 {
		goto e
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto e
	}
	e = base.I32_trunc_sat_f64_u(k)
x:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	T = w + aL
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(U) <= uint32(e) {
		W = w
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(V) <= uint32(e) {
		W = w
		goto f
	}
	if uint32(U) < uint32(V) {
		goto y
	}
	aN = V
z:
	aO = (aN - e) << 3
	if aO == 0 {
		goto A
	}
	bD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	base.MemoryFill(m, w+bD+e<<3, int32(0), aO)
A:
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	W = bE
f:
	*(*int32)(unsafe.Add(a, uint32(W+aL))) = e
B:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	m.G0 = b + 224
	return
C:
	Fn10017(m, 42, 6216)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 45, 6192)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bZ
	Fn9292(m, b+208, b+144, b+128, b+112)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto d
	}
	goto B
c:
	if j == 0 {
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c+j)+16)))
	if bC&8 == 0 {
		goto C
	}
	goto a
u:
	if as&32 == 0 {
		goto D
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bU
	aw = b + 208
	bq = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*float64)(unsafe.Add(a, uint32(b+64)))
	s = ax + base.I32_trunc_sat_f64_u(bJ)
	br = *(*int32)(unsafe.Add(a, uint32(s)+12))
	K = ax + br
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+19)))
	t = L & 31
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	az = int32(1) << (uint(L) % 32)
	if az < 16 {
		u = bq
		goto g
	}
	if 15 < uint32(t) {
		goto E
	}
	l = base.F64_convert_i32_u(int32(5) << (uint(t) % 32))
F:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto h
	}
	u = base.I32_trunc_sat_f64_s(l)
g:
	N = int32(int64(K) + int64(int32(20)<<(uint(L)%32)))
	if u == 0 {
		goto G
	}
	base.MemoryFill(m, N, int32(0), u)
G:
	if ay < 1 {
		goto H
	}
	v = 0
I:
	bt = *(*int32)(unsafe.Add(a, uint32(K+v*20)))
	aA = bt
J:
	h = aA & int32(int64(int32(2)<<(uint(t)%32))+int64(int32(-1)))
	if az < 32769 {
		goto K
	}
	aB = 2
	aC = N + int32(uint32(h)>>(uint(aB)%32))*20 + h<<(uint(aB)%32)&12
	bu = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bu != 0 {
		goto i
	}
	aD = v + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	O = aD
L:
	if O != ay {
		v = O
		goto I
	}
H:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(aw))) = aU
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = aU
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	bx = bw & 223
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(bx)
D:
	aG = c + r
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+19)))
	aH = int32(int64(aG) + int64(int32(20)<<(uint(P)%32)))
	aI = D
M:
	i = aI & int32(int64(int32(2)<<(uint(P)%32))+int64(int32(-1)))
	if int32(1)<<(uint(P)%32) < 32769 {
		goto N
	}
	aJ = 2
	by = *(*int32)(unsafe.Add(a, uint32(aH+int32(uint32(i)>>(uint(aJ)%32))*20+i<<(uint(aJ)%32)&12)))
	Q = by
O:
	if Q == 0 {
		goto a
	}
	R = r + -20 + Q*20
	S = c + R
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	if bA != D {
		goto P
	}
	aK = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aK == 352 {
		j = R
		goto c
	}
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(S)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(aK)
	aW = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	bV = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bV
	bB = Fn10130(m, b+48, b+32)
	a = m.M
	if bB != 0 {
		j = R
		goto c
	}
P:
	aI = i + 1
	goto M
h:
	bs = Fn10005(m, l)
	a = m.M
	u = bs
	goto g
E:
	l = base.F64_convert_i32_s(int32(10) << (uint(t) % 32))
	goto F
Q:
	aF = v + 1
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(aF)
	O = aF
	goto L
i:
	aA = h + 1
	goto J
K:
	aE = N + h>>3*20 + h<<1&14
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if bv == 0 {
		goto Q
	}
	goto i
N:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aH+i>>3*20+i<<1&14))))
	Q = bz
	goto O
e:
	if base.F64_gt(k, float64(0)) != 0 {
		goto R
	}
	aM = 0
S:
	e = aM
	goto x
R:
	aM = -1
	goto S
y:
	aN = U
	goto z
d:
	return
}
func Fn9365(m *base.Module) int32 {
	b := m.M
	var E, a, F, G, H, I, J, K, L, N, O, P, Q int32
	var d, e, f, g, h, i, j, R, S, k, l, n, o, T, U, p int64
	var q, c, V, W, X, Y, r, s, t, u, Z, aa, v, w, x, y int64
	var ab, ac, z, A, B, C, ad, ae, D, af, ag, ah, ai, aj int64
	E = m.G0
	a = E - 640
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = d
	F = *(*int32)(unsafe.Add(b, _consts[67]))
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[67])) = 1
	e = 4680772182291251200
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = f
	Fn9295(m, a+624, a+352)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = g
	h = 4678298830884569088
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = h
	i = 4681222982058639360
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = i
	j = 6
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = j
	R = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = S
	Fn9136(m, a+560, a+336, a+320, a+304, 10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 4679285642570498048
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = l
	n = 4681222432302825472
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = o
	T = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = U
	Fn9136(m, a+560, a+288, a+272, a+256, 10)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 4681218584012128256
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = p
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = q
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	V = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = W
	X = *(*int64)(unsafe.Add(b, _consts[68]))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = X
	Y = *(*int64)(unsafe.Add(b, _consts[69]))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = Y
	Fn9341(m, a+560, a+240, a+224, a+208, a+192, 3)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 4679286742082125824
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = s
	t = 4681219133767942144
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = u
	Z = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aa
	Fn9136(m, a+560, a+176, a+160, a+144, 10)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	v = 4679287291837939712
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = w
	x = 4681219683523756032
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = y
	ab = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ac
	Fn9136(m, a+560, a+128, a+112, a+96, 10)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	z = 4679287841593753600
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = A
	B = 4681223531814453248
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = C
	ad = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ae
	Fn9136(m, a+560, a+80, a+64, a+48, 10)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = 4645322278144311296
	O = Fn9366(m)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = base.F64_convert_i32_u(O)
	D = 7
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	af = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a))) = aj
	Fn9136(m, a+560, a+32, a+16, a, 0)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = a + 640
	return 87832
a:
	return 0
}
func Fn9391(m *base.Module) int32 {
	b := m.M
	var J, a, e, K, L, N, c, d, f, g, h, O, P, Q, R, S int32
	var T, U, V, W, X, Y, i int32
	var j, k, l, n, o, Z, p, q, r, s, aa, ab, t, u, v, w int64
	var ac, ad, x, y, z, A, ae, af, B, C, D, E, ag, ah, F, G int64
	var ai, aj, ak, al, H, I, am, an, ao, ap int64
	_ = U
	J = m.G0
	a = J - 576
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[70]))
	if e != 0 {
		i = e
		goto b
	}
	K = 0
	L = *(*int32)(unsafe.Add(b, _consts[0]))
	N = int32(*(*uint8)(unsafe.Add(b, _consts[71])))
	c = Fn10049(m, N, 7)
	b = m.M
	d = L + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474977759232
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[70])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(c)
	j = 4678206471907835904
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = j
	k = 4681303796163280896
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = o
	Z = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = k
	Fn9338(m, a+512, a+320, a+304, a+288, 10)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = q
	r = 4681303246407467008
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = s
	aa = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ab
	Fn9338(m, a+512, a+272, a+256, a+240, 10)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = u
	v = 4681304345919094784
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = v
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = w
	ac = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ad
	Fn9338(m, a+512, a+224, a+208, a+192, 10)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = 4679383499105370112
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = y
	z = 4681302696651653120
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = z
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = A
	ae = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = af
	Fn9338(m, a+512, a+176, a+160, a+144, 10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	B = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = C
	D = 4681304895674908672
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = E
	ag = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ah
	Fn9338(m, a+512, a+128, a+112, a+96, 10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = 4635329916471083008
	T = *(*int32)(unsafe.Add(b, _consts[72]))
	if T != 0 {
		goto e
	}
	U = Fn9390(m)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = F
	G = 4680779329116831744
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = G
	ai = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = F
	Fn9338(m, a+512, a+80, a+64, a+48, 10)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	H = 4676867266745204736
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = I
	*(*int64)(unsafe.Add(b, uint32(a))) = H
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = I
	am = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = an
	ao = *(*int64)(unsafe.Add(b, _consts[73]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ao
	ap = *(*int64)(unsafe.Add(b, _consts[74]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ap
	Fn9338(m, a+512, a+32, a+16, a, 2)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, _consts[70]))
	i = Y
b:
	m.G0 = a + 576
	return i
c:
	h = f
	goto d
a:
	return 0
}
func Fn9426(m *base.Module, l0 int32) int32 {
	a := m.M
	var aA, b, p, q, F, d, j, r, G, H, I, J, s, f, K, t int32
	var L, N, O, P, k, u, g, Q, R, S, v, w, T, U, V, W int32
	var X, Y, aB, x, Z, y, aa, aC, aD, aE, ab, ac, ad, aF, aG, aH int32
	var ae, aI, af, ag, ah, z, ai, aj, ak, A, al, B, am, l, an, aJ int32
	var ao, C, n, aK, ap, D, aq, ar, h, as, at, c int32
	var au, i, aL, aM, aN, av, aw, ax, ay, aO, aP, aQ, aR int64
	var aS, az, o, aT, E, e, aU float64
	_ = aB
	aA = m.G0
	b = aA - 96
	m.G0 = b
	au = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	p = base.I32_wrap_i64(au)
	if p&-129 != 67 {
		goto j
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = base.I32_trunc_sat_f64_u(aS)
	F = 2147483647
	if uint32(q) < uint32(F) {
		goto k
	}
	d = F
l:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(j+q)))
	if p != 67 {
		goto m
	}
	G = 1
	H = r << (uint(G) % 32)
	if G <= H {
		goto n
	}
	h = 374761393
b:
	as = (int32(uint32(h)>>15) ^ h) * -2048144777
	at = (int32(uint32(as)>>13) ^ as) * -1028477379
	c = int32(uint32(at)>>16) ^ at
a:
	m.G0 = b + 96
	return c
m:
	B = d + r
	if r < 4 {
		C = 374761393
		n = d
		goto o
	}
	am = 374761393
	l = d
p:
	an = l + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(j+4+l)))
	ao = base.I32_rotl(aJ*-1028477379+am, int32(17)) * 668265263
	if l+8 <= B {
		am = ao
		l = an
		goto p
	}
	C = ao
	n = an
o:
	if B == n {
		D = C
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j+n)+4))
	ap = -1
	D = base.I32_rotl(aK&int32(int64(ap<<(uint((B-n)<<3)%32))^int64(ap))*-1028477379+C, int32(17)) * 668265263
q:
	aq = (int32(uint32(D)>>15) ^ D) * -2048144777
	ar = (int32(uint32(aq)>>13) ^ aq) * -1028477379
	c = int32(uint32(ar)>>16) ^ ar
	goto a
j:
	if p != 1 {
		goto r
	}
	az = *(*float64)(unsafe.Add(a, uint32(l0)))
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	aL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	Y = Fn10151(m, b+64, b+48)
	a = m.M
	if Y != 2 {
		ab = Y
		goto c
	}
	aB = base.B2i32(base.I32_wrap_i64(i) == 2)
	if base.I32_wrap_i64(i) == 2 {
		goto s
	}
	o = az
t:
	if base.I32_wrap_i64(i) == 2 {
		goto u
	}
	av = i
v:
	x = base.I32_wrap_i64(av)
	Z = x & -129
	if Z != 67 {
		goto d
	}
	if x != 1 {
		goto d
	}
	if base.F64_eq(o, float64(0)) != 0 {
		goto e
	}
w:
	c = 32760
	goto a
k:
	d = q
	goto l
n:
	I = H + d
	J = 0
	s = J
	f = d + 2
	K = J
	t = 374761393
x:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(j+f+2))))
	N = int32(int64(L&255<<(uint(s)%32)) | int64(K))
	O = s + 8
	if O != 32 {
		k = O
		u = N
		g = t
		goto y
	}
	P = 0
	k = P
	u = P
	g = base.I32_rotl(N*-1028477379+t, int32(17)) * 668265263
y:
	Q = int32(uint32(L) >> 8)
	if Q == 0 {
		v = k
		w = u
		goto z
	}
	R = int32(int64(Q<<(uint(k)%32)) | int64(u))
	S = k + 8
	if S == 32 {
		goto A
	}
	v = S
	w = R
z:
	if I <= f {
		goto B
	}
	V = v
	W = w
	X = g
C:
	s = V
	f = f + 2
	K = W
	t = X
	goto x
B:
	if v == 0 {
		h = g
		goto b
	}
	h = base.I32_rotl(w*-1028477379+g, int32(17)) * 668265263
	goto b
A:
	T = base.I32_rotl(R*-1028477379+g, int32(17)) * 668265263
	U = 0
	if f < I {
		V = U
		W = U
		X = T
		goto C
	}
	h = T
	goto b
f:
	c = 0
	goto a
r:
	aU = *(*float64)(unsafe.Add(a, uint32(l0)))
	aj = base.I32_trunc_sat_f64_u(aU)
	ak = 2147483647
	if uint32(aj) < uint32(ak) {
		goto D
	}
	A = ak
E:
	al = (int32(uint32(A)>>3) ^ int32(uint32(A)>>19)) * 2146121005
	c = int32(uint32(al)>>15) ^ al
	goto a
g:
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	aT = *(*float64)(unsafe.Add(a, uint32(l0)))
	aO = *(*int64)(unsafe.Add(a, uint32(l0)))
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ac = Fn10151(m, b+32, b+16)
	a = m.M
	if ac != 2 {
		ae = ac
		goto F
	}
	if ay == 2 {
		goto h
	}
	if ay&4294967167 != 67 {
		goto h
	}
	ad = base.I32_trunc_sat_f64_u(aT)
	if ad == 0 {
		goto f
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+ad)))
	ae = base.B2i32(aH == aF)
F:
	if ae != 0 {
		goto f
	}
h:
	if au == 1 {
		af = l0
		goto G
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	Fn9067(m, b+80, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto H
	}
	af = b + 80
G:
	E = *(*float64)(unsafe.Add(a, uint32(af)))
	e = base.F64_copysign(base.F64_add(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(4.656612873077393e-10))), float64(-2.147483648e+09))), E)
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto i
	}
	z = base.I32_trunc_sat_f64_s(e)
I:
	ai = (int32(uint32(z)>>16) ^ z) * 2146121005
	c = int32(uint32(ai)>>15) ^ ai
	goto a
c:
	if ab == 0 {
		goto w
	}
	goto g
s:
	o = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(az))
	goto t
e:
	aa = base.I32_trunc_sat_f64_u(o)
	if aa == 0 {
		goto g
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+aa)))
	ab = base.B2i32(aE == aC)
	goto c
d:
	y = 32760
	if x != 1 {
		c = y
		goto a
	}
	if Z != 67 {
		c = y
		goto a
	}
	if base.F64_ne(o, float64(0)) != 0 {
		c = y
		goto a
	}
	goto e
u:
	av = 1
	goto v
H:
	return 0
i:
	if base.F64_lt(e, float64(0)) != 0 {
		goto J
	}
	ag = 2147483647
K:
	if base.F64_ne(e, e) != 0 {
		goto L
	}
	ah = ag
M:
	z = ah
	goto I
J:
	ag = -2147483648
	goto K
L:
	ah = 0
	goto M
D:
	A = aj
	goto E
}
func Fn9655(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, h, i, g, e, J, K, L, N, d, j, O, f, P int32
	var c, k, l, Q, R, n, o, S, T, U, V, W, p, X, Y, q int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, r, s int64
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD float64
	t = m.G0
	b = t - 4640
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	l = 4697529495412801536
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	Fn9879(m, b+512, b+320, b+304)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	U = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	Fn9874(m, b+496, b+288, b+272, b+256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if W != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	aC = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(aC, float64(1))
f:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	Fn9877(m, b+480, b+208, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	Fn9802(m, b+448, b+176)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	Fn9740(m, b+432, b+160, b+144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	C = Fn10129(m, b+128, 1112640, 2)
	a = m.M
	if C == 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	D = Fn10129(m, b+112, 1111976, 12)
	a = m.M
	if D == 0 {
		goto b
	}
	r = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	ap = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
	Fn9877(m, b+416, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2592) {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+2592)) < 131073 {
		goto d
	}
	Fn8678(m, b+2592)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	Fn9674(m, b+2576, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if av != 1 {
		goto g
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.F64_eq(aD, float64(-1)) != 0 {
		goto b
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4697529598492016640
b:
	I = 2
	h = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[26]))))
	g = h * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	if uint32(J) <= uint32(e) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = e + i
	K = *(*int32)(unsafe.Add(a, _consts[29]))
	L = 72
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(e)>>4)))) = uint8(L)
	d = e
i:
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	f = O + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	Fn10109(m, d, 0, b+32)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	Fn9803(m, b+336, b+16)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
		aB = *(*int64)(unsafe.Add(a, uint32(b)+336))
		*(*int64)(unsafe.Add(a, uint32(b))) = aB
		Fn10112(m, d, 1, b)
		a = m.M
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
		m.G0 = b + 4640
		return
	}
a:
	return
e:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	X = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	Fn9558(m, b+464, b+240, b+224)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
h:
	N = Fn10019(m, i, 72)
	a = m.M
	d = N
	goto i
}
func Fn9674(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, l, n, g, o, p, q, r, G, H, s, d, I int32
	var J, K, t, L, N, O, P, Q, R, j, S, T int32
	var u, v, U, V, w, x, e, W, k, y, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, h, ap, aq, ar int64
	var as, at, au, av, aw int64
	var ax, z, c, A, ay, B, az, i, C, f float64
	D = m.G0
	b = D - 2336
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(E-(b+256)) < 131073 {
		goto g
	}
	Fn8678(m, b+256)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(ax)
	g = l + n
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = base.I32_wrap_i64(v)
	q = -129
	r = 67
	c = float64(0)
j:
	if o == 72 {
		goto k
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	Fn9872(m, b+2320, b+208)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	w = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = A
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = x
	if w != x {
		goto l
	}
	if base.F64_lt(c, A) == 0 {
		goto e
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = c
	if o&q != r {
		goto n
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	Fn9060(m, b+2320, b+128, b+112)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	az = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	i = az
	h = ao
o:
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = h
	if h != 1 {
		goto p
	}
	C = i
q:
	if v != 1 {
		goto b
	}
	if base.F64_eq(C, z) != 0 {
		f = c
		goto c
	}
b:
	c = base.F64_add(c, float64(1))
	goto j
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2336
	return
e:
	f = float64(-1)
	goto c
p:
	j = base.I32_wrap_i64(h)
	if j&-129 != 67 {
		goto r
	}
	if p&q == r {
		goto s
	}
r:
	if j != p {
		goto b
	}
	if j != 4 {
		goto t
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	S = Fn10146(m, b+48, b+32)
	a = m.M
	if S == 0 {
		f = c
		goto c
	}
	goto b
l:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	O = Fn10149(m, b+192, b+176)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != -1 {
		goto e
	}
	goto m
k:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(c, base.F64_convert_i32_u(H)) == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto h
	}
	d = base.I32_trunc_sat_f64_u(c)
u:
	if 2147483646 < uint32(d) {
		goto i
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(I) <= uint32(d) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(J) <= uint32(d) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(l+K+d<<3)))
	if e == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(e) {
		goto v
	}
	C = base.F64_reinterpret_i64(e)
	goto q
h:
	if base.F64_gt(c, float64(0)) != 0 {
		goto w
	}
	s = 0
x:
	d = s
	goto u
w:
	s = -1
	goto x
i:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	Fn9878(m, b+2320, b+96, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
d:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(n)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Fn9424(m, b+2320, b+64, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto f
v:
	if e&4398046511104 == 0 {
		goto y
	}
	t = b + 2320
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	W = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	ay = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	B = ay
	k = W
z:
	if base.I32_wrap_i64(k) != 0 {
		i = B
		h = k
		goto o
	}
	goto d
y:
	B = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	k = int64(uint64(e)>>43) & 255
	goto z
n:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	Fn9878(m, b+2320, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto f
s:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	T = Fn10130(m, b+16, b)
	a = m.M
	if T != 0 {
		f = c
		goto c
	}
	goto b
t:
	if base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(z) {
		f = c
		goto c
	}
	goto b
	goto b
}
func Fn9765(m *base.Module) {
	a := m.M
	var s, t, b, c, u, d, e, v, w, x, y, z, A, B, C, D int32
	var E, F, i, f, G, H, I, J, K, L, N, O, P, g, Q, R int32
	var S, T int32
	var U, V, j, W, X, Y, Z, aa, k, l, n, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, o, as, at, au int64
	var av, aw, ax, ay, p, q, az, aA, h, aB, aC, aD, aE, aF int64
	var aG, r, aH, aI float64
	s = 0
	t = m.G0
	b = t - 480
	m.G0 = b
	U = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = U
	V = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	c = *(*int32)(unsafe.Add(a, _consts[79]))
	u = Fn10113(m, c+150, s)
	a = m.M
	Fn9120(m, b+432, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+432))
	e = d + base.I32_trunc_sat_f64_u(aG)
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_convert_i32_u(u)
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = Fn10115(m, 1234384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(x)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	W = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	Fn9394(m, b+448, b+288, 6347328, b+272)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	Fn9074(m, b+416, b+256)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn10113(m, c+151, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(A)
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	Fn9237(m, b+448, b+240, b+224, b+208)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	Fn9432(m, b+448, b+192, b+176, b+160)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	Fn9736(m, b+448, b+144, b+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	ao = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ap
	F = Fn10113(m, c+152, E)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 6
	r = base.F64_convert_i32_u(F)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = r
	i = b + 352
	Fn9120(m, i, 2)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ar
	aH = *(*float64)(unsafe.Add(a, uint32(b)+432))
	f = d + base.I32_trunc_sat_f64_u(aH)
	G = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = r
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(H)
	I = Fn10115(m, 1234544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(I)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	as = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	Fn9394(m, i, b+112, 6347328, b+96)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn9736(m, b+352, b+80, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 4698053240904744960
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	az = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	Fn9737(m, b+352, b+48, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn10115(m, 1234752)
	a = m.M
	h = 72
	*(*int64)(unsafe.Add(a, _consts[84])) = h
	O = 0
	*(*float64)(unsafe.Add(a, _consts[85])) = base.F64_convert_i32_u(N)
	P = Fn10113(m, c+154, O)
	a = m.M
	Fn9120(m, b+448, 2)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+448))
	g = d + base.I32_trunc_sat_f64_u(aI)
	Q = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(P)
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(R)
	S = Fn10115(m, 1234928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(S)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	Fn9394(m, b+352, b+16, 6347328, b)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, _consts[86])) = aE
		aF = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, _consts[87])) = aF
		m.G0 = b + 480
		return
	}
a:
	return
}
func Fn10050(m *base.Module) int64 {
	b := m.M
	var o int32
	var c, p, q, f, g, d, h, e, i, j, a, k, l, n int64
	_ = o
	o = 0
	c = int64(*(*uint32)(unsafe.Add(b, _consts[88])))
	p = *(*int64)(unsafe.Add(b, _consts[89]))
	if p < 51 {
		e = c
	} else {
		q = *(*int64)(unsafe.Add(b, _consts[90]))
		f = q << 1
		g = 134217728
		if f < g {
			d = f
		} else {
			d = g
		}
		if c < d {
			h = d
		} else {
			h = c
		}
		e = h
	}
	i = 1073741824
	j = int64(*(*uint32)(unsafe.Add(b, _consts[91])))
	if uint64(j) < uint64(i) {
		a = int64(uint64(i-j) >> 2)
	} else {
		a = 0
	}
	k = 1048576
	if uint64(k) < uint64(a) {
		l = a
	} else {
		l = k
	}
	if uint64(a) < uint64(e) {
		n = l
	} else {
		n = e
	}
	return n
}
func Fn17969(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var ah, ai, e, f, aj, G, ak, al, am, an, ao, h, B, u, H, ap int64
	var aq, ar, I, J, aV, aW, K, as, i, v, at, au, L, N, aX, aY int64
	var av, O, P, aw, j, k, ax, Q, R, ay, S, T, aZ, a0, a1, a2 int64
	var w, g, U, C, V, W, X, D, Y, p, q, az, aA, Z, aa, a3 int64
	var a4, ab, ac, x, l, aB, ad, ae, a5, a6, aC, aD, aE, aF, af, aG int64
	var aH, c, d int64
	var a7, b, aI, aJ, aK, aL, aM, a8, y, aN, aO, aP, aQ, r, n, aR int32
	var s, ag, o, aS, z, aT, aU, t, E, F, A int32
	_ = a8
	ah = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	ai = 9223372036854775807
	e = l4 & ai
	aI = base.B2i32(l1 == ah)
	f = l2 & ai
	aj = -9223090561878065152
	if f == ah {
		goto l
	}
	aJ = base.B2i32(uint64(f+aj) < uint64(aj))
m:
	if aJ != 0 {
		goto n
	}
	G = -9223090561878065152
	ak = e + G
	if ak == G {
		goto o
	}
	aK = base.B2i32(uint64(ak) < uint64(G))
p:
	if aK == 0 {
		goto c
	}
n:
	al = 9223090561878065152
	if f == al {
		goto q
	}
	aL = base.B2i32(uint64(f) < uint64(al))
r:
	if aL != 0 {
		goto s
	}
	c = l1
	d = l2 | 140737488355328
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = b + 96
	return
c:
	if e == f {
		goto t
	}
	y = base.B2i32(uint64(f) < uint64(e))
u:
	if y != 0 {
		goto v
	}
	h = l1
w:
	if y != 0 {
		goto x
	}
	B = l2
y:
	u = B & 281474976710655
	if y != 0 {
		goto z
	}
	H = l4
A:
	ap = 48
	aN = 32767
	aO = base.I32_wrap_i64(int64(uint64(H)>>(uint(ap)%64))) & aN
	aP = base.I32_wrap_i64(int64(uint64(B)>>(uint(ap)%64))) & aN
	if aP != 0 {
		K = h
		n = aP
		as = u
		goto B
	}
	aQ = b + 80
	if u != 0 {
		goto C
	}
	aq = base.I64_clz(h) + 64
D:
	r = (base.I32_wrap_i64(aq) + -15) & 255
	if r <= 63 {
		goto E
	}
	I = 0
	J = h << (uint(base.I64_extend_i32_u(r)) % 64)
d:
	*(*int64)(unsafe.Add(a, uint32(aQ))) = I
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = J
	aV = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	K = aW
	n = 1 - r
	as = aV
B:
	if y != 0 {
		goto F
	}
	i = l3
G:
	v = H & 281474976710655
	if aO != 0 {
		av = v
		O = i
		ag = aO
		goto H
	}
	aR = b + 64
	if v != 0 {
		goto I
	}
	at = base.I64_clz(i) + 64
J:
	s = (base.I32_wrap_i64(at) + -15) & 255
	if s <= 63 {
		goto K
	}
	L = 0
	N = i << (uint(base.I64_extend_i32_u(s)) % 64)
e:
	*(*int64)(unsafe.Add(a, uint32(aR))) = L
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = N
	aX = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+64))
	av = aX
	O = aY
	ag = 1 - s
H:
	P = 3
	aw = 61
	j = av<<(uint(P)%64) | int64(uint64(O)>>(uint(aw)%64)) | 2251799813685248
	k = O << (uint(P) % 64)
	if n == ag {
		w = j
		g = k
		goto f
	}
	o = n - ag
	if uint32(o) <= 127 {
		goto L
	}
	w = 0
	g = 1
f:
	U = as<<(uint(P)%64) | int64(uint64(K)>>(uint(aw)%64)) | 2251799813685248
	C = K << 3
	V = B & int64(-9223372036854775807-1)
	if -1 < l4^l2 {
		goto M
	}
	W = 0
	if base.B2i32(C^g|(U^w) == W) == 0 {
		goto N
	}
	c = W
	d = W
	goto a
l:
	aJ = aI
	goto m
o:
	aK = base.B2i32(l3 == 0)
	goto p
s:
	am = 9223090561878065152
	if e == am {
		goto O
	}
	aM = base.B2i32(uint64(e) < uint64(am))
P:
	if aM != 0 {
		goto Q
	}
	c = l3
	d = l4 | 140737488355328
	goto a
q:
	aL = aI
	goto r
Q:
	if l1|(f^9223090561878065152) != 0 {
		goto R
	}
	a8 = base.B2i32(l3^l1|(l4^l2^int64(-9223372036854775807-1)) == 0)
	if l3^l1|(l4^l2^int64(-9223372036854775807-1)) == 0 {
		goto S
	}
	an = l2
T:
	if l3^l1|(l4^l2^int64(-9223372036854775807-1)) == 0 {
		goto U
	}
	ao = l1
V:
	c = ao
	d = an
	goto a
O:
	aM = base.B2i32(l3 == 0)
	goto P
R:
	if l3|(e^9223090561878065152) == 0 {
		c = l3
		d = l4
		goto a
	}
	if l1|f != 0 {
		goto W
	}
	if base.B2i32(l3|e == 0) == 0 {
		c = l3
		d = l4
		goto a
	}
	c = l3 & l1
	d = l4 & l2
	goto a
S:
	an = 9223231299366420480
	goto T
U:
	ao = 0
	goto V
W:
	if base.B2i32(l3|e == 0) == 0 {
		goto c
	}
	c = l1
	d = l2
	goto a
t:
	y = base.B2i32(uint64(l1) < uint64(l3))
	goto u
v:
	h = l3
	goto w
x:
	B = l4
	goto y
z:
	H = l2
	goto A
C:
	aq = base.I64_clz(u)
	goto D
E:
	if r == 0 {
		I = h
		J = u
		goto d
	}
	ar = base.I64_extend_i32_u(r)
	I = h << (uint(ar) % 64)
	J = int64(uint64(h)>>(uint(base.I64_extend_i32_u(0-r))%64)) | u<<(uint(ar)%64)
	goto d
F:
	i = l1
	goto G
I:
	at = base.I64_clz(v)
	goto J
K:
	if s == 0 {
		L = i
		N = v
		goto e
	}
	au = base.I64_extend_i32_u(s)
	L = i << (uint(au) % 64)
	N = int64(uint64(i)>>(uint(base.I64_extend_i32_u(0-s))%64)) | v<<(uint(au)%64)
	goto e
L:
	aS = b + 48
	z = (0 - o) & 127
	if z <= 63 {
		goto X
	}
	Q = 0
	R = k << (uint(base.I64_extend_i32_u(z)) % 64)
g:
	*(*int64)(unsafe.Add(a, uint32(aS))) = Q
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = R
	aT = b + 32
	if o <= 63 {
		goto Y
	}
	S = int64(uint64(j) >> (uint(base.I64_extend_i32_u(o)) % 64))
	T = 0
h:
	*(*int64)(unsafe.Add(a, uint32(aT))) = S
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = T
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	w = a2
	g = aZ | base.I64_extend_i32_u(base.B2i32(a0|a1 != 0))
	goto f
X:
	if z == 0 {
		Q = k
		R = j
		goto g
	}
	ax = base.I64_extend_i32_u(z)
	Q = k << (uint(ax) % 64)
	R = int64(uint64(k)>>(uint(base.I64_extend_i32_u(0-z))%64)) | j<<(uint(ax)%64)
	goto g
Y:
	if o == 0 {
		S = k
		T = j
		goto h
	}
	ay = base.I64_extend_i32_u(o)
	S = j<<(uint(base.I64_extend_i32_u(0-o))%64) | int64(uint64(k)>>(uint(ay)%64))
	T = int64(uint64(j) >> (uint(ay) % 64))
	goto h
i:
	if 0 < F {
		goto Z
	}
	A = 4 - F
	if A <= 63 {
		goto aa
	}
	ad = int64(uint64(l) >> (uint(base.I64_extend_i32_u(A)) % 64))
	ae = 0
j:
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)))
	c = a6
	d = a5 | V
	goto a
b:
	if E <= 32766 {
		x = ab
		l = ac
		F = E
		goto i
	}
	c = 0
	d = V | 9223090561878065152
	goto a
N:
	p = C - g
	q = U - w - base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(g)))
	if 2251799813685247 < uint64(q) {
		ab = p
		ac = q
		E = n
		goto b
	}
	aU = b + 16
	if q != 0 {
		goto ab
	}
	az = base.I64_clz(p) + 64
ac:
	t = base.I32_wrap_i64(az) + -12
	if t <= 63 {
		goto ad
	}
	Z = 0
	aa = p << (uint(base.I64_extend_i32_u(t)) % 64)
k:
	*(*int64)(unsafe.Add(a, uint32(aU))) = Z
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = aa
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	x = a4
	l = a3
	F = n - t
	goto i
M:
	X = g + C
	D = w + U + base.I64_extend_i32_u(base.B2i32(uint64(X) < uint64(g)))
	if D&4503599627370496 == 0 {
		ab = X
		ac = D
		E = n
		goto b
	}
	Y = 1
	ab = int64(uint64(X)>>(uint(Y)%64)) | D<<63 | g&Y
	ac = int64(uint64(D) >> (uint(Y) % 64))
	E = n + 1
	goto b
ab:
	az = base.I64_clz(q)
	goto ac
ad:
	if t == 0 {
		Z = p
		aa = q
		goto k
	}
	aA = base.I64_extend_i32_u(t)
	Z = p << (uint(aA) % 64)
	aa = int64(uint64(p)>>(uint(base.I64_extend_i32_u(0-t))%64)) | q<<(uint(aA)%64)
	goto k
Z:
	aC = 3
	aD = int64(uint64(x)>>(uint(aC)%64)) | l<<61
	aE = x & 7
	aF = 4
	af = aD + base.I64_extend_i32_u(base.B2i32(uint64(aF) < uint64(aE)))
	aG = base.I64_extend_i32_u(base.B2i32(aE == aF)) & af & 1
	aH = aG + af
	c = aH
	d = base.I64_extend_i32_u(F)<<48 | int64(uint64(l)>>(uint(aC)%64))&281474976710655 | V + base.I64_extend_i32_u(base.B2i32(uint64(af) < uint64(aD))) + base.I64_extend_i32_u(base.B2i32(uint64(aH) < uint64(aG)))
	goto a
aa:
	if A == 0 {
		ad = x
		ae = l
		goto j
	}
	aB = base.I64_extend_i32_u(A)
	ad = l<<(uint(base.I64_extend_i32_u(0-A))%64) | int64(uint64(x)>>(uint(aB)%64))
	ae = int64(uint64(l) >> (uint(aB) % 64))
	goto j
}
