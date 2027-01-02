package p287

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p286"
	"unsafe"
)

func Fn287(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var k, a, l, n, o, p, q, c, f, r, s, t, u, g, v, w int32
	var x, y, h, z, A, B, C, D int32
	var i, E, F, G, H, d, I, J, K, L, N, O, P, Q, R, S int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var j int64
	var e, az, aA, aB float64
	k = m.G0
	a = k - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+336)) < 131073 {
		goto b
	}
	Fn8678(m, a+336)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = i
	E = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = F
	Fn10157(m, a+320, a+256, 721928, 5538768)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = H
	Fn10157(m, a+304, a+240, 723760, 5538840)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(b, uint32(a)+304))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = e
	d = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	q = *(*int32)(unsafe.Add(b, _consts[1]))
	c = q + l1
	az = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = az
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = base.I64_extend_i32_u(f)
	switch f + -11 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = O
	Fn10157(m, a+288, a+192, 293344, 5538912)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	if base.I32_wrap_i64(d) == 0 {
		goto h
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = S
	Fn9166(m, a+272, a+176, 725136, a+160, 5538984, 1)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	aA = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = aA
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = base.I64_extend_i32_u(g)
	switch g + -11 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ac
	Fn10157(m, a+272, a+112, 293344, 5539056)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ae
d:
	af = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ai
	Fn9166(m, a+272, a+96, 724936, a+80, 5539128, 1)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	aB = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = aB
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = base.I64_extend_i32_u(h)
	switch h + -11 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = as
	Fn10157(m, a+272, a+32, 293344, 5539200)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = au
e:
	av = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ay
	Fn9166(m, a+272, a+16, 293344, a, 5539272, 1)
	b = m.M
	C = m.ExcPending
	if C == 0 {
		j = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(b, uint32(l0))) = j
		m.G0 = a + 2384
		return
	}
a:
	return
f:
	K = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = L
	Fn8796(m, a+288, a+224)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
g:
	I = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = J
	Fn8760(m, a+288, a+208)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
h:
	Fn10017(m, 42, 96824)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	X = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Y
	Fn8796(m, a+272, a+144)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aa
	goto d
j:
	T = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = U
	Fn8760(m, a+272, a+128)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = W
	goto d
k:
	an = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ao
	Fn8796(m, a+272, a+64)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aq
	goto e
l:
	aj = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ak
	Fn8760(m, a+272, a+48)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = am
	goto e
}
func Fn626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, e, d, g, h, c, i, B, C, D, E, j, F int32
	var G, H, I, J, k, K, L, N, l, O, P int32
	var f, Q, R, S, T, n, U, V, W, X, Y, Z, aa, o, ab, p int64
	var ac, ad, ae, af, ag, q, ah, ai, aj, r, ak, al, s, am, an, ao int64
	var ap, aq, ar, as, t, at, u, au, av, aw, ax, ay int64
	var v, az, aA, aB, aC, aD, aE, w, x, aF, aG, aH float64
	y = m.G0
	b = y - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	v = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = v
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(g) & 255
	az = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = 3
	Fn9120(m, b+352, h)
	a = m.M
	aA = *(*float64)(unsafe.Add(a, uint32(b)+352))
	c = e + base.I32_trunc_sat_f64_u(aA)
	T = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = v
	aB = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aB
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = az
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	if i != 0 {
		goto f
	}
	B = Fn10115(m, 476000)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(B)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
	Fn9394(m, b+304, b+272, 2292000, b+256)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	X = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	D = Fn10129(m, b+240, 2752, 9)
	a = m.M
	if D == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	j = e + E
	aC = *(*float64)(unsafe.Add(a, uint32(j)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aC
	o = int64(*(*uint8)(unsafe.Add(a, uint32(j)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	Fn10157(m, b+304, b+224, 435776, 4308072)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aD
	p = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	ac = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	Fn9870(m, l0, b+208, b+192, b+176)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	m.G0 = b + 2464
	return
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto g
h:
	aE = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aE
	q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	ah = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	Fn9886(m, b+288, b+160, b+144)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(r+-1) {
		goto i
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+288))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto b
	}
e:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	l = e + N
	aG = *(*float64)(unsafe.Add(a, uint32(l)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aG
	t = int64(*(*uint8)(unsafe.Add(a, uint32(l)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	Fn10157(m, b+304, b+48, 6328, 4308216)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aH
	u = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	au = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
b:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	k = e + J
	s = int64(*(*uint8)(unsafe.Add(a, uint32(k)+176)))
	aF = *(*float64)(unsafe.Add(a, uint32(k)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	Fn10157(m, b+336, b+112, 130528, 4308144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	Fn9870(m, l0, b+96, b+80, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
i:
	if r == 0 {
		goto e
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	I = Fn10003(m, b+128)
	a = m.M
	if I == 0 {
		goto e
	}
	goto b
	goto b
}
func Fn1461(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, u, v, w, j, h, x, d, y, z, A, B, C int32
	var k, i, D, e, E, F, G, H, I, J int32
	var c, K, L, N, O, P, Q, l, R, f, n, S, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, o, ah, g, p, ai, aj int64
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, q int64
	var av, aw, ax, ay, az, aA float64
	r = m.G0
	b = r - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+496)) < 131073 {
		goto c
	}
	Fn8678(m, b+496)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	Fn10157(m, b+480, b+304, 139696, 6033552)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	v = Fn10129(m, b+288, 102208, 10)
	a = m.M
	if v != 0 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	w = Fn10129(m, b+144, 596568, 6)
	a = m.M
	if w == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	h = j + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	av = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = av
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	d = j + x
	R = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	aw = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aw
	if l == 0 {
		goto e
	}
	ax = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ax
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	S = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	U = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	W = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	Fn9876(m, b+416, b+128, b+112, b+96, b+80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Fn10157(m, b+400, b+64, 594416, 6033768)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn10157(m, b+384, b+48, 183536, 6033840)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	Fn10157(m, b+368, b+32, 111736, 6033912)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn9887(m, b+336, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2544
	return
a:
	return
e:
	Fn10017(m, 43, 262008)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 43, 262008)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	i = k + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	ay = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ay
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	e = k + D
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ah
	az = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = az
	if o == 0 {
		goto f
	}
	aA = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aA
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	p = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	ai = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	am = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	Fn9876(m, b+416, b+272, b+256, b+240, b+224)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	Fn10157(m, b+400, b+208, 183536, 6033624)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	Fn10157(m, b+384, b+192, 111736, 6033696)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	Fn9887(m, b+336, b+176, b+160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681901930488791040
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 184632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2171112, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 104272, 2789160)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 368, 2789232)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674354320
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn1854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, b, L, N, O, P, n, c, d, Q, e, j, R, o, p, q int32
	var S, T, r, f, U, g, k, V, s, t, u, W, X, v, h, Y int32
	var i, l, Z, w, x, y, aa, ab int32
	var z, ac, ad, ae, af, ag, ah, ai, aj, A, B, C, D, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, au, av, E, F, aw, ax, ay, az, aA int64
	var aB, G, H, I, J, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, aL float64
	K = m.G0
	b = K - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	O = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if O != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
g:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	Fn9907(m, b+320, b+240)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ag == 7 {
		goto h
	}
	d = n
i:
	if d == 0 {
		e = n
		goto j
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = Q
j:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[6])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + R
	p = j & 65535
	q = p << 3
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	aH = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aH
k:
	A = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	D = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	Fn9924(m, b+288, b+208, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if as == 7 {
		goto l
	}
	f = r
m:
	if f == 0 {
		g = r
		goto n
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = U
n:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[7])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + V
	t = k & 65535
	u = t << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	aJ = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aJ
o:
	E = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	Fn9881(m, b+288, b+96, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 0
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay == 7 {
		goto p
	}
	h = v
q:
	if h == 0 {
		i = v
		goto r
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = Y
r:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[8])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + Z
	x = l & 65535
	y = x << 3
	az = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	aL = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aL
f:
	G = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	J = 4681586370651619328
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		m.G0 = b + 2384
		return
	}
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(aG)
	goto i
c:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	Fn9162(m, b+288, b+224, 294624, 3410088)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto k
l:
	f = base.I32_trunc_sat_f64_u(aI)
	goto m
d:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	Fn9162(m, b+288, b+112, 268064, 3410160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto o
p:
	h = base.I32_trunc_sat_f64_u(aK)
	goto q
e:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	Fn9162(m, b+288, b+64, 245008, 3410232)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681807922244616192
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 195280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2181192, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 102904, 2829912)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 128816, 2829984)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674225872
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn2688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681471471686516736
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 179008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2164992, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 98008, 2764392)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 141216, 2764464)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674213472
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn2743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681831561744613376
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 195560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2181552, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 103248, 2831352)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 135176, 2831424)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674219512
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn2795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681920072430649344
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 183840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2170248, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 104536, 2785992)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 147544, 2786064)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674207144
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn2842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681953607535296512
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 185544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2171904, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 105024, 2792544)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 141216, 2792616)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674213472
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn2935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681860698802749440
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 195376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2181336, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 103672, 2830488)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 127912, 2830560)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn3063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681905229023674368
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 184960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2171400, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 104320, 2790240)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 133880, 2790312)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674220808
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn3207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681769439337644032
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 187744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2174136, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 102344, 2801760)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 133880, 2801832)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674220808
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn3255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681771638360899584
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 187928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2174352, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 102376, 2802264)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 133880, 2802336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674220808
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn3406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681744700326019072
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 188216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2174712, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 101984, 2803704)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 130624, 2803776)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674224064
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn3521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681597915523710976
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 182488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2168808, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 99848, 2779512)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 146776, 2779584)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674207912
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn3616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681793628593455104
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 182824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2169168, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 102696, 2780880)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 133880, 2780952)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674220808
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn3667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682209243988754432
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 190952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2177448, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 108744, 2814216)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 133880, 2814288)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674220808
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn3712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681885987570188288
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 186752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2173272, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 104040, 2797296)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 130624, 2797368)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674224064
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn3863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681984393860874240
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 193104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2179248, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 105472, 2822064)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 169440, 2822136)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674185248
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn4067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681736453988810752
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 187800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2174208, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 101864, 2801976)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 129200, 2802048)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674225488
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn4220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681851352953913344
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 184480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2170968, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 103536, 2788584)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 128816, 2788656)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674225872
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn4586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681853551977168896
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 195624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2181624, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 103568, 2831568)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 135176, 2831640)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674219512
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn4632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682276314198048768
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 193184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2179320, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 109720, 2822352)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 127912, 2822424)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn4678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681721610581835776
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 182704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2169024, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 101648, 2780376)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 136600, 2780448)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674218088
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn4725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681840357837635584
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 186328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2172840, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 103376, 2795568)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 127912, 2795640)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn4814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682228485442240512
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 191480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2177880, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 109024, 2816448)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 172984, 2816520)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674181704
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn4863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681756794953924608
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 188472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2175000, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 102160, 2804928)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 127112, 2805000)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674227576
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn5157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	d = i + l1
	l = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = l
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))))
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
func Fn5168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682113036721324032
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 190736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2177304, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 107344, 2813568)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 133880, 2813640)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674220808
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn5261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682329640511995904
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 194632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2180544, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 110496, 2827536)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 135176, 2827608)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674219512
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn5418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682136676221321216
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 189544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2176368, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 107688, 2808744)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 156064, 2808816)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674198624
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn5665(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, e, d, F, G, H, I, J, K, L, N, k, O int32
	var l, n, f, P, g, h, Q, o, p, q, R, S int32
	var c, r, T, U, V, s, W, X, Y, t, Z, aa, ab, u, ac, ad int64
	var ae, af, ag, ah, ai, v, w, aj, ak, al, x, y, am, an, z int64
	var ao, ap, i, aq, ar, A, as, B, at, au, j float64
	C = m.G0
	b = C - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ao = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	Fn10157(m, b+304, b+176, 3152, 6141768)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	Fn10157(m, b+2416, b+160, 139696, 6141840)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ap
	s = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	i = base.F64_convert_i32_u(l1)
	H = Fn10129(m, b+144, 98904, 14)
	a = m.M
	if H != 0 {
		goto f
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	I = Fn10129(m, b+96, 599464, 10)
	a = m.M
	if I == 0 {
		goto g
	}
	aq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = i
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	Fn10157(m, b+256, b+80, 3152, 6142128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	Fn10157(m, b+240, b+64, 111688, 6142200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 6142272
h:
	af = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+224, b+48, 183536, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
g:
	A = float64(0)
	v = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if v == 0 {
		j = A
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	l = 0
	as = *(*float64)(unsafe.Add(a, uint32(b)+352))
	n = base.B2i32(v != 7) | base.B2i32(base.I32_trunc_sat_f64_u(as) != l)
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	if n != 1 {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	B = *(*float64)(unsafe.Add(a, uint32(d)+40))
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = B
	if w == 7 {
		goto j
	}
	f = 0
k:
	if f == 0 {
		g = l
		goto l
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = P
l:
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[37])))
	if int32(uint32(h)>>16) != g {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	o = e + Q
	p = h & 65535
	q = p << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	at = *(*float64)(unsafe.Add(a, uint32(o+q+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = at
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn5661(m, b+192, b, b+16, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if z == 0 {
		j = A
		goto c
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+192))
	j = base.F64_convert_i32_u(base.B2i32(z != 7) | base.B2i32(base.I32_trunc_sat_f64_u(au) != 0))
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
i:
	m.G0 = b + 2432
	return
a:
	return
f:
	ar = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = i
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	Fn10157(m, b+256, b+128, 3152, 6141912)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	Fn10157(m, b+240, b+112, 129200, 6141984)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 6142056
	goto h
j:
	f = base.I32_trunc_sat_f64_u(B)
	goto k
d:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	Fn9162(m, b+208, b+32, 316048, 6142344)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6092(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U int32
	var e, j, V, W, X, Y, k, l, Z, aa, ab, f, ac, ad, ae, af int64
	var ag, ah, n, ai, aj, ak, al, o, c, am, an, p, q, ao, ap, aq int64
	var ar, i, as, at, au, av, aw, r, s int64
	var t, u, ax, d, v, h, w, x, g, y, z, A, B float64
	C = m.G0
	b = C - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+320)) < 131073 {
		goto f
	}
	Fn8678(m, b+320)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	F = *(*int32)(unsafe.Add(a, _consts[38]))
	if F != 0 {
		t = float64(87824)
		goto i
	}
	G = Fn9363(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = base.F64_convert_i32_u(G)
i:
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = t
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	Fn9164(m, b+2368, b+224, b+208)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.F64_ne(u, float64(0)) != 0 {
		goto j
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	d = u
	f = Y
k:
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = f
	if 1 < uint64(f+-1) {
		goto l
	}
	v = float64(0)
	if base.F64_gt(d, v)|base.F64_lt(d, v) == 1 {
		goto g
	}
	g = d
	c = f
b:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	if 1 < uint64(c+-1) {
		goto m
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+304))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto h
	}
c:
	i = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	as = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	if 1 < uint64(i+-1) {
		goto n
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+304))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto d
	}
e:
	m.G0 = b + 2384
	return
a:
	return
j:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	l = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	Fn8774(m, b+2368, b+192, b+176)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	d = ax
	f = ab
	goto k
g:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	Fn10157(m, b+304, b+144, 368, 5433792)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	n = 2
	N = Fn10129(m, b+128, 710312, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	h = base.F64_convert_i32_s(N)
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	w = float64(0)
	if base.F64_gt(h, w)|base.F64_lt(h, w) != 0 {
		g = h
		c = n
		goto b
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	Fn10157(m, b+288, b+112, 368, 5433864)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	o = 2
	P = Fn10129(m, b+96, 710328, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	x = base.F64_convert_i32_s(P)
	*(*float64)(unsafe.Add(a, uint32(l0))) = x
	g = x
	c = o
	goto b
l:
	if f == 0 {
		g = d
		c = 0
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	K = Fn10003(m, b+160)
	a = m.M
	if K == 0 {
		g = d
		c = f
		goto b
	}
	goto g
h:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	q = 4694349020590505984
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	Fn8774(m, b+2368, b+64, b+48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	goto c
m:
	if c == 0 {
		goto c
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	Q = Fn10003(m, b+80)
	a = m.M
	if Q == 0 {
		goto c
	}
	goto h
d:
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	Fn10157(m, b+2368, b+16, 710344, 5433936)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn8719(m, l0, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
n:
	if i == 0 {
		goto e
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	S = Fn10003(m, b+32)
	a = m.M
	if S == 0 {
		goto e
	}
	goto d
	goto d
}
func Fn6239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682306001011998720
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 195024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2180904, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 110152, 2829120)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 128816, 2829192)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674225872
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn6831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682098193314349056
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 188528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2175072, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 107128, 2805144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 141216, 2805216)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674213472
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn6864(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, l, d, e, f, L, g, j, N, n, o, p, O int32
	var P, Q, R, S, q, h, T, i, k, U, r, s, t, V, W, X int32
	var Y int32
	var c, u, Z, aa, ab, v, w, ac, ad, x, y, ae, af, ag, ah, ai int64
	var aj, z, ak, al, A, am, an, ao, B, C, ap, aq, ar, as, at, au int64
	var av, aw, D int64
	var E, ax, F, G, H, ay float64
	I = m.G0
	b = I - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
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
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	E = *(*float64)(unsafe.Add(a, uint32(e)+24))
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = E
	if u == 7 {
		goto h
	}
	f = l
i:
	if f == 0 {
		g = l
		goto j
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = L
j:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[41])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	n = d + N
	o = j & 65535
	p = o << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	ax = *(*float64)(unsafe.Add(a, uint32(n+p+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ax
k:
	v = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	Fn10157(m, b+336, b+192, 268120, 4327728)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	Fn10157(m, b+320, b+176, 433872, 4327800)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	ae = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	Fn9876(m, b+240, b+160, b+144, b+128, b+112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(z+-1) {
		goto l
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+240))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto e
	}
b:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 2432
	return
a:
	return
h:
	f = base.I32_trunc_sat_f64_u(E)
	goto i
d:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	Fn9162(m, b+256, b+208, 430584, 4327656)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto k
e:
	H = *(*float64)(unsafe.Add(a, uint32(e)+24))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = H
	q = 0
	if A == 7 {
		goto m
	}
	h = q
n:
	if h == 0 {
		i = q
		goto o
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = T
o:
	if i == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[42])))
	if int32(uint32(k)>>16) != i {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	r = d + U
	s = k & 65535
	t = s << 3
	am = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	ay = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ay
g:
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn10157(m, b+288, b+64, 268120, 4327944)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	Fn10157(m, b+272, b+48, 430568, 4328016)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn9870(m, b+2416, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
l:
	if z == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	S = Fn10003(m, b+96)
	a = m.M
	if S == 0 {
		goto b
	}
	goto e
m:
	h = base.I32_trunc_sat_f64_u(H)
	goto n
f:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	Fn9162(m, b+256, b+80, 430584, 4327872)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn6982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682114685988765696
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 192576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2178744, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 107368, 2820624)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 111736, 2820696)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn7031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681456628279541760
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 178728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2164704, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 97792, 2763168)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 156064, 2763240)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674198624
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn7253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681618256488824832
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 181296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2167368, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 100144, 2775192)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 111736, 2775264)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn7292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681656189639983104
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 181448)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2167584, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 100696, 2775840)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 3152, 2775912)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674351536
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn7345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681564380419063808
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 189312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2176080, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 99360, 2807952)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 141216, 2808024)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674213472
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn7463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681899181709721600
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 185624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2171976, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 104232, 2792832)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 133880, 2792904)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674220808
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn7524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682324692709670912
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 194536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2180472, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 110424, 2827248)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 135176, 2827320)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674219512
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn7578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681739752523694080
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 186600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2173128, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 101912, 2796432)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 130624, 2796504)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674224064
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn7661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681883788546932736
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 188344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2174856, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 104008, 2804352)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 141216, 2804424)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674213472
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn7769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681926119744602112
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 183968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2170392, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 104624, 2786496)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 147544, 2786568)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674207144
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn8122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681827713453916160
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 195680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2181696, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 103192, 2831784)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 141216, 2831856)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674213472
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn8167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681715013512069120
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 182552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2168880, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 101552, 2779728)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 136600, 2779800)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674218088
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn8503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681651241837658112
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 181352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2167440, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 100624, 2775408)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 3152, 2775480)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674351536
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn8563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, b, F, G, e, k, f, c, H, I, l, g, J, h, i, K int32
	var n, o, p, L, N, O, P, Q, q, R, S, T, U int32
	var d, r, s, j, t, u, V, W, X, Y, Z, aa, ab, ac, v, ad int64
	var ae, af, ag, ah, ai, aj, w, ak, al, am, x, y, an, ao, ap, aq int64
	var z, A, ar, as, at, au, av, aw, ax, ay, B int64
	var az, aA, aB, C, D, aC, aD, aE float64
	E = m.G0
	b = E - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	k = 3
	f = Fn10114(m, l1, k)
	a = m.M
	c = e + f
	az = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = az
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < uint32(k) {
		goto h
	}
	Fn10056(m, f)
	a = m.M
h:
	aA = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aA
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto i
	}
	Fn10056(m, f)
	a = m.M
i:
	j = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if j != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l5))) = t
	H = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
c:
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(u+-1) {
		goto k
	}
	C = *(*float64)(unsafe.Add(a, uint32(l4)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto d
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	q = e + Q
	aE = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aE
	w = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	Fn10157(m, b+352, b+144, 376, 3181416)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	Fn8763(m, b+288, b+128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	y = 4687655399959035904
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	Fn9218(m, b+336, b+112, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	Fn9933(m, b+304, b+64, b+48, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
l:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2432
	return
a:
	return
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(j)
	aB = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aB
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
	goto c
d:
	l = 0
	aC = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if X == 7 {
		goto m
	}
	g = l
n:
	if g == 0 {
		h = l
		goto o
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e+g)+6)))
	h = J
o:
	if h == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+h<<2&28)+uint32(_consts[56])))
	if int32(uint32(i)>>16) != h {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(e+g)+12))
	n = e + K
	o = i & 65535
	p = o << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	aD = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aD
g:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ac
	N = *(*int32)(unsafe.Add(a, _consts[57]))
	O = Fn10113(m, N+1789, f)
	a = m.M
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(O)
	ad = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	Fn9876(m, b+304, b+208, b+192, b+176, b+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto l
k:
	if u == 0 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	I = Fn10003(m, b+240)
	a = m.M
	if I == 0 {
		goto e
	}
	goto d
m:
	g = base.I32_trunc_sat_f64_u(aC)
	goto n
f:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	Fn9162(m, b+304, b+224, 279512, 3181272)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn8658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, o, p, b, c, W, X, e, F, aZ, f, Y, q, G, a0, Z int32
	var aa, d, ab, ac, ad, H, ae, af, r, h, a1, i, a2, ag, ah, a3 int32
	var ai, a4, aj, ak, a5, al, a6, am, an, a7, ao, a8, I, J, s, t int32
	var ap, a9, ba, aq, ar, K, u, v, as, L, bb, w, j, bc, k, bd int32
	var at, au, be, av, bf, aw, ax, bg, ay, bh, az, aA, bi, aB, bj, N int32
	var aC, x, aD, aE, bk, aF, bl, aG, O, y, P, aH, Q, z, R, A int32
	var S, bm, B, l, bn, n, bo, aI, aJ, bp, aK, bq, aL, aM, br, aN int32
	var bs, aO, aP, bt, aQ, bu, T, aR, C, aS, aT, bv, aU, bw, aV, aW int32
	var aX, U, D, bx, aY, V, E int32
	_ = aZ
	g = l0 + 1
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l1-l0) < 50 {
		goto i
	}
	W = 0
	X = W - b
	e = b & 3
	F = b & -4
	aZ = base.B2i32(uint32(b) < 4)
	f = g
	Y = W
j:
	if uint32(l1) <= uint32(f) {
		d = f
		goto d
	}
	q = c
	G = f
k:
	a0 = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, q+b*f, q+b*(f+-1), o)
	a = m.M
	if a0 < 0 {
		d = G
		goto d
	}
	Z = 1
	aa = G + Z
	if l1 != aa {
		q = q + b
		G = aa
		goto k
	}
	E = Z
a:
	return E
i:
	if uint32(l1) <= uint32(g) {
		V = g
		goto e
	}
	U = g
	D = c
l:
	bx = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, D+b*g, D+b*l0, o)
	a = m.M
	if bx < 0 {
		V = U
		goto e
	}
	aY = U + 1
	if l1 != aY {
		U = aY
		D = D + b
		goto l
	}
	V = l1
e:
	E = base.B2i32(V == l1)
	goto a
d:
	ab = base.B2i32(l1 == d)
	if l1 == d {
		E = ab
		goto a
	}
	ac = d * b
	ad = c + ac
	H = d + -1
	ae = H * b
	af = c + ae
	if b == 0 {
		goto f
	}
	if uint32(b) < 4 {
		J = 0
		goto m
	}
	r = 0
n:
	h = ad + r
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = af + r
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(a1)
	ag = 1
	ah = h + ag
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = i + ag
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(a3)
	aj = 2
	ak = h + aj
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	al = i + aj
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(a5)
	am = 3
	an = h + am
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ao = i + am
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(a7)
	I = r + 4
	if F != I {
		r = I
		goto n
	}
	if e == 0 {
		goto f
	}
	J = I
m:
	s = c + (J + ac)
	t = c + (J + ae)
	ap = e
o:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(a9)
	aq = 1
	ar = ap + -1
	if ar != 0 {
		s = s + aq
		t = t + aq
		ap = ar
		goto o
	}
f:
	if uint32(d-l0) < 2 {
		goto b
	}
	if uint32(H) <= uint32(l0) {
		goto b
	}
	K = H
	u = af
	v = c + b*(d+-2)
p:
	as = -1
	L = K + as
	bb = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, c+K*b, c+L*b, o)
	a = m.M
	if as < bb {
		goto b
	}
	if b == 0 {
		goto g
	}
	if uint32(b) < 4 {
		aC = 0
		goto q
	}
	w = 0
r:
	j = u + w
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	k = v + w
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bc)
	at = 1
	au = j + at
	be = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	av = k + at
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(be)
	aw = 2
	ax = j + aw
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ay = k + aw
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(bg)
	az = 3
	aA = j + az
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aB = k + az
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bi)
	N = w + 4
	if F != N {
		w = N
		goto r
	}
	if e == 0 {
		goto g
	}
	aC = N
q:
	x = aC
	aD = e
s:
	aE = u + x
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aF = v + x
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bk)
	aG = aD + -1
	if aG != 0 {
		x = x + 1
		aD = aG
		goto s
	}
g:
	if uint32(l0) < uint32(L) {
		K = L
		u = u + X
		v = v + X
		goto p
	}
b:
	if uint32(l1-d) < 2 {
		goto c
	}
	O = d + 1
	if uint32(l1) <= uint32(O) {
		goto c
	}
	P = O
	Q = d
	R = ad
	S = c + b*O
	y = P
	aH = Q
	z = R
	A = S
t:
	bm = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, c+y*b, c+aH*b, o)
	a = m.M
	if -1 < bm {
		goto c
	}
	if b == 0 {
		goto h
	}
	if uint32(b) < 4 {
		aR = 0
		goto u
	}
	B = 0
v:
	l = A + B
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = z + B
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bn)
	aI = 1
	aJ = l + aI
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	aK = n + aI
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(bp)
	aL = 2
	aM = l + aL
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	aN = n + aL
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(br)
	aO = 3
	aP = l + aO
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aQ = n + aO
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(bt)
	T = B + 4
	if F != T {
		B = T
		goto v
	}
	if e == 0 {
		goto h
	}
	aR = T
u:
	C = aR
	aS = e
w:
	aT = A + C
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aU = z + C
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(bv)
	aV = aS + -1
	if aV != 0 {
		C = C + 1
		aS = aV
		goto w
	}
h:
	aW = y + 1
	if aW != l1 {
		P = aW
		Q = y
		R = z + b
		S = A + b
		y = P
		aH = Q
		z = R
		A = S
		goto t
	}
c:
	aX = Y + 1
	if aX != 5 {
		f = d
		Y = aX
		goto j
	}
	E = ab
	goto a
}
func Fn8771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, F, G, j, k, H, I, J, K, l, n, L, N, O, P, o int64
	var p, q, r, Q, R, s, t, u, v, S, T, e, w, x, U, V int64
	var W, c, X, Y, Z, aa, y, z, ab, ac, ad, ae, A int64
	var af, b, ag, ah, ai, aj, ak, al, f, g, B, C, D, am, an, ao int32
	var ap, aq, E, ar, as, at int32
	var au, av, h, aw, d float64
	i = 0
	af = m.G0
	b = af - 480
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	Fn8723(m, b+432, b+288)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah == 6 {
		goto d
	}
	au = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_ne(au, float64(0)) != 0 {
		goto e
	}
	Fn10017(m, 42, 64000)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	Fn10017(m, 42, 63968)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	al = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	f = Fn10049(m, al, 7)
	a = m.M
	g = ak + f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(g))) = 281474976841728
	B = f + 16
	C = 2147483647
	if uint32(B) < uint32(C) {
		goto f
	}
	D = C
g:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(f)
	av = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(av, float64(0)) != 0 {
		goto h
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	k = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	H = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	Fn9183(m, b+464, b+224, b+208, b+192, 1512546099)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
i:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	p = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	Fn9183(m, b+464, b+176, b+160, b+144, -2091850227)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	s = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	S = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn9183(m, b+464, b+128, b+112, b+96, 378559351)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(e) != 7 {
		d = h
		c = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		d = h
		c = e
		goto c
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	x = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = x
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	Fn9293(m, b+448, b+80, b+64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+448))
	W = *(*int64)(unsafe.Add(a, uint32(b)+456))
	d = aw
	c = W
c:
	E = base.I32_wrap_i64(c)
	if E != 5 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = d
b:
	y = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = z
	ab = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	ad = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn9304(m, b+464, b+32, b+16, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 480
	return
f:
	D = B
	goto g
h:
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	n = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	L = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Fn9183(m, b+464, b+272, b+256, b+240, -1892672149)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = d
	if E&-129 == 67 {
		X = *(*int64)(unsafe.Add(a, uint32(b)+472))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
		Y = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = Y
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9072(m, b+448, b+48)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
	goto b
}
