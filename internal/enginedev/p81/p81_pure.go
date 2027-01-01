package p81

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p80"
	"math"
	"unsafe"
)

func Fn235(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, c, z, A, B, g, C, h, D, E, F, G int32
	var H, I, J, K int32
	var d, i, j, L, N, O, P, k, e, Q, R, S, T, U, V, l int64
	var n, W, X, o, Y, Z, aa, ab, ac, ad, ae, af, ag, p, ah, ai int64
	var aj, q int64
	var r, s, ak, t, al, am, u, f, an float64
	v = m.G0
	b = v - 2432
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(w-(b+352)) < 131073 {
		goto b
	}
	Fn1437(m, b+352)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	c = y + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = r
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = j
	if i != j {
		goto f
	}
	if base.F64_ge(r, float64(0)) != 0 {
		goto c
	}
d:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2432
	return
a:
	return
g:
	Fn3714(m, 42, 85048)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	s = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = s
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	ak = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = s
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	Fn2485(m, b+320, b+176, b+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = t
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = base.I64_extend_i32_u(g) & 255
	R = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if R == 1 {
		h = b + 320
		goto h
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	Fn1533(m, b+272, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = b + 272
h:
	al = *(*float64)(unsafe.Add(a, uint32(h)))
	if g&255 == 1 {
		u = t
		goto i
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	Fn1533(m, b+256, b+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+256))
	u = am
i:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto g
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	n = 4684688367831482368
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	Fn1787(m, b+2400, b+112, b+96, 1691921956)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = base.F64_sub(al, u)
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = f
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if Y != o {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	an = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_add(f, an)
e:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn1569(m, b+2416, b+48, 158568, b+32, 1666088, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = f
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn1569(m, b+272, b+16, 158736, b, 1666160, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = -4616189618054758400
	goto d
f:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	z = Fn3820(m, b+208, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 0 < z {
		goto d
	}
	goto c
j:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	Fn1984(m, b+224, b+80, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, H, c, d, g, h, I, q, e, J, K, r, L int32
	var N, O, P, i, Q, R, S, T, U int32
	var s, V, W, X, Y, j, Z, aa, t, u, v, ab, w, x, ac, ad int64
	var ae, af, ag, ah, ai, aj, y, z int64
	var ak, A, k, l, n, al, B, C, f, am, o, an, p, D float64
	E = m.G0
	b = E - 4272
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(F-(b+160)) < 131073 {
		goto e
	}
	Fn1437(m, b+160)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	c = H + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	if d != 7 {
		goto g
	}
	ak = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	if base.I32_trunc_sat_f64_u(ak) == 0 {
		goto h
	}
g:
	A = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	k = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	l = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = base.I64_extend_i32_u(g) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = k
	if h != 1 {
		goto i
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	if g&255 != 1 {
		e = d
		f = n
		goto b
	}
	if base.F64_eq(l, k) != 0 {
		i = d
		o = n
		goto c
	}
	e = d
	f = n
b:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(e) & 255
	if 33030144 <= uint32(b+2224) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(J-(b+2224)) < 131073 {
		goto f
	}
	Fn1437(m, b+2224)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	r = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+3840)) = uint8(r)
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+3832)) = j
	Fn3743(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+3824)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(c)+3816)) = j
	Fn3743(m, l1)
	a = m.M
	L = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+3856)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(c)+3848)) = j
	Z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn677(m, b+2224, l1, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = uint8(O)
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = t
	Fn3743(m, l1)
	a = m.M
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = t
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	am = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	p = am
	x = u
j:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = p
	if base.I32_wrap_i64(x) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto k
	}
d:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	Fn3826(m, b+144, b+48, 146928, 1215080)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	Fn33(m, b+2208, l1, b+32, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn3826(m, b+2208, b, 5712, 1215152)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	D = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = D
	if base.I32_wrap_i64(y) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(D) != 0 {
		goto d
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = A
	U = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = 0
	Fn3743(m, l1)
	a = m.M
h:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 4272
	return
a:
	return
c:
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = o
	v = base.I64_extend_i32_u(i) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = v
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	Fn3826(m, b+2208, b+80, 5712, 1215008)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	an = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	p = an
	x = w
	goto j
i:
	if h&127 != 67 {
		goto l
	}
	if g&127 == 67 {
		goto m
	}
l:
	if h != g&255 {
		al = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
		e = d
		f = al
		goto b
	}
	C = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	if base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(k) {
		i = d
		o = C
		goto c
	}
	e = d
	f = C
	goto b
m:
	V = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	I = Fn3807(m, b+112, b+96)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	B = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	if I == 0 {
		e = q
		f = B
		goto b
	}
	i = q
	o = B
	goto c
}
func Fn275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int64
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var c, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw int64
	var d, e float64
	f = m.G0
	b = f - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(g-(b+432)) < 131073 {
		goto d
	}
	Fn1437(m, b+432)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	Fn3826(m, b+416, b+272, 86568, 1094840)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	Fn3826(m, b+384, b+256, 85032, 1094912)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	Fn3826(m, b+352, b+240, 88008, 1094984)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	Fn3826(m, b+320, b+224, 88432, 1095056)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	Fn3826(m, b+304, b+208, 88496, 1095128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	Fn1218(m, b+288, l1, b+192, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	Fn3826(m, b+288, b+96, 88288, 1095200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	if 1 < uint64(c+-1) {
		goto e
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+416))
	e = float64(0)
	if base.F64_gt(d, e)|base.F64_lt(d, e) == 1 {
		goto b
	}
c:
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	m.G0 = b + 2480
	return
a:
	return
f:
	Fn3714(m, 42, 85048)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	Fn3826(m, b+400, b+64, 88288, 1095272)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	Fn3826(m, b+368, b+48, 88288, 1095344)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	Fn3826(m, b+288, b+32, 88304, 1095416)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	u = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if u == 0 {
		goto f
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn1569(m, b+336, b+16, 88304, b, 1095488, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
e:
	if c == 0 {
		goto c
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	q = Fn3700(m, b+80)
	a = m.M
	if q == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, w, f, x, y, z, A, B, C, D, g, h, i int32
	var E, F, G, H, I, J int32
	var j, K, L, N, c, k, O, P, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, ab, ac, ad, l, n, ae, af, ag, ah, ai, o, aj, ak int64
	var al, am, an, p, q, ao, ap, aq, ar int64
	var as, d, r, e, s float64
	t = m.G0
	b = t - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(u-(b+448)) < 131073 {
		goto b
	}
	Fn1437(m, b+448)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	f = w + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = K
	as = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = as
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	Fn3826(m, b+400, b+272, 145080, 1661768)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	O = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	Fn2517(m, b+432, b+256, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	Fn3826(m, b+416, b+160, 149184, 1661840)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	Fn1312(m, l2, l1, b+144, b+128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto c
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	n = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	Fn1787(m, b+384, b+112, b+96, -1554927784)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if ag == 1 {
		g = b + 384
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	Fn1533(m, b+304, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = b + 304
d:
	d = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
f:
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_s(i | 2)
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn1569(m, b+432, b+64, 48512, b+48, 1661912, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn410(m, b+304, l1, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G == 0 {
		goto g
	}
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	Fn1569(m, b+304, b+16, 148144, b, 1661984, 1)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
		ar = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ar
		m.G0 = b + 2496
		return
	}
a:
	return
g:
	Fn3714(m, 42, 85048)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn3714(m, 42, 85048)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		h = 0
		goto h
	}
	r = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), r)), d)
	if base.F64_lt(e, float64(0)) != 0 {
		goto i
	}
	s = e
j:
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
h:
	i = h
	goto f
i:
	s = base.F64_add(e, r)
	goto j
}
func Fn440(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var s, a, t, u, v, w, x, y, z, d, A, B, C, D, E int32
	var c, F, G, f, H, I, J, K, g, L, N, h, O, P, Q, R int64
	var i, S, T, j, U, V, k, l, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, n int64
	var o, p, q, r, e, ai float64
	s = m.G0
	a = s - 2432
	m.G0 = a
	if 33030144 <= uint32(a+368) {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(t-(a+368)) < 131073 {
		goto e
	}
	Fn1437(m, a+368)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	F = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = G
	Fn3826(m, a+352, a+224, 155152, 1258424)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+360))
	if 1 < uint64(f+-1) {
		goto h
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+352))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto b
	}
f:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(l0))) = n
	m.G0 = a + 2432
	return
a:
	return
i:
	Fn3714(m, 42, 85048)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = K
	Fn437(m, a+2416, a+192)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	if 1 < uint64(g+-1) {
		goto j
	}
	q = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto c
	}
	e = float64(119456)
g:
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = h
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = e
	O = int64(*(*uint32)(unsafe.Add(b, uint32(l2)+8)))
	P = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	R = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Q
	Fn2481(m, a+320, a+160, a+144)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+328))
	if d < 6 {
		goto d
	}
	ai = *(*float64)(unsafe.Add(b, uint32(a)+320))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ai) == 0) != 0 {
		goto d
	}
	if d|128 == 195 {
		goto d
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = i
	S = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = T
	j = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	Fn1775(m, a+304, a+128, a+112)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
k:
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = k
	W = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = X
	Fn1720(m, a+288, a+96, a+80)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ad
	Fn1044(m, a+272, l1, a+64, a+48, a+32)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if O == 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a))) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ah
	Fn1569(m, a+2416, a+16, 155152, a, 1259216, 1)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto f
h:
	if f == 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = I
	w = Fn3700(m, a+208)
	b = m.M
	if w != 0 {
		goto f
	}
	goto b
c:
	e = float64(3152)
	goto g
j:
	if g == 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = N
	y = Fn3700(m, a+176)
	b = m.M
	if y == 0 {
		goto c
	}
	e = float64(119456)
	goto g
d:
	U = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = V
	goto k
}
func Fn457(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, z, A, B, C, D, E, e, f, F, c, G int32
	var d, H, I, g, J, K, L, N, O, P, h, i, Q, R, S, T int64
	var U, V, W, X, Y, Z, j, aa, ab, k, l, ac, ad, ae, af, n int64
	var o, ag, ah, ai, aj, ak, al int64
	var p, q, r, s, t, u float64
	v = m.G0
	b = v - 2352
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(w-(b+288)) < 131073 {
		goto d
	}
	Fn1437(m, b+288)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	Fn456(m, b+2336, b+192)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if 1 < uint64(g+-1) {
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
h:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Fn3826(m, b+256, b+160, 156944, 1541600)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	i = 4686527575906844672
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	Fn2474(m, b+272, b+144, b+128, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	Fn3826(m, b+2336, b+96, 97048, 1541672)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Fn3826(m, b+224, b+80, 176360, 1541744)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	j = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(j+-1) {
		goto i
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+272))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto e
	}
f:
	n = 4686528125662658560
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn2492(m, b+224, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aj
j:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
k:
	m.G0 = b + 2352
	return
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto k
g:
	if g == 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	z = Fn3700(m, b+176)
	a = m.M
	if z != 0 {
		goto h
	}
	goto b
e:
	t = *(*float64)(unsafe.Add(a, uint32(b)+272))
	k = *(*int64)(unsafe.Add(a, uint32(b)+264))
	u = *(*float64)(unsafe.Add(a, uint32(b)+256))
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if l != 1 {
		goto l
	}
	c = base.B2i32(k == 1) & base.F64_eq(t, u)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_s(c)
	goto j
i:
	if j == 0 {
		goto f
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	E = Fn3700(m, b+64)
	a = m.M
	if E == 0 {
		goto f
	}
	goto e
l:
	e = base.I32_wrap_i64(k)
	f = base.I32_wrap_i64(l)
	if f&-129 != 67 {
		goto m
	}
	if e&-129 == 67 {
		ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
		ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
		ae = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
		af = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
		F = Fn3807(m, b+48, b+32)
		a = m.M
		c = F
		goto c
	}
m:
	if f != e {
		c = 0
		goto c
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(t) == base.I32_trunc_sat_f64_u(u))
	goto c
}
func Fn492(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, j, k, E, F, G, H, I, l, n, J, K, o, f, g int32
	var c, p, L, N, q, O, r, P, s, t, u, Q, v, R, S, T int32
	var U, V, W, X, Y, Z, w, x, h, y, z, aa, i, ab int32
	var d, ac, ad, ae, af, ag, ah, A, B, ai, aj, ak, al, am, e, an int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, C int64
	var aM float64
	_, _, _, _, _ = I, K, L, T, V
	D = m.G0
	b = D - 2464
	m.G0 = b
	j = -1
	k = 0
g:
	if j == 1 {
		u = k
		goto b
	}
	if 33030144 <= uint32(b+416) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(E-(b+416)) < 131073 {
		goto c
	}
	Fn1437(m, b+416)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	Fn3826(m, b+384, b+216, 146200, 1303928)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	Fn3826(m, b+288, b+200, 158616, 1304000)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 0
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	n = l + 1
	*(*int32)(unsafe.Add(a, _consts[16])) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	J = *(*int32)(unsafe.Add(a, _consts[17]))
	if l < J {
		r = n
		goto d
	}
	K = 0
	o = *(*int32)(unsafe.Add(a, _consts[16]))
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	if o <= f {
		p = f
		goto h
	}
	g = f
i:
	if g != 0 {
		goto j
	}
	c = 8
k:
	if c < o {
		g = c
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = c
	p = c
h:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[18]))
	q = Fn1433(m, N, p*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[18])) = q
	if q != 0 {
		goto l
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2464
	return
e:
	goto m
a:
	Z = int32(m.ExcTag)
	aL = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Z == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
b:
	if u != 0 {
		goto p
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aj
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Q + l1
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	aM = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aM
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	Fn3826(m, b+320, b+120, 86568, 1304576)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ar = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn467(m, b+256, l1, b+104, b+88, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = U + -1
	goto e
d:
	P = *(*int32)(unsafe.Add(a, _consts[18]))
	s = P + r*164 + -164
	t = b + 236
	if t == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = 0
	goto b
l:
	O = *(*int32)(unsafe.Add(a, _consts[16]))
	r = O
	goto d
j:
	c = g << 1
	goto k
q:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = W + -1
	az = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	Fn3826(m, b+352, b+184, 5712, 1304648)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	Fn1403(m, b+240, l1, b+168, b+152, b+136)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto e
n:
	w = int32(aL)
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	y = b + 236
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if z == 0 {
		goto f
	}
	if y == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if aa == y {
		goto r
	}
	i = 0
s:
	if i != 0 {
		goto t
	}
	Fn21(m, h, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	j = i
	k = x
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	i = z
	goto s
}
func Fn531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, C, D, d, e, f, E, l, n, F, G, H, I int32
	var J, K, L, g, h, i int32
	var o, N, O, P, p, q, Q, R, S, T, U, V, j, W, r, X int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, s, al, am int64
	var an, ao, t, u, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, v, w, k, x, y, c, aB float64
	z = m.G0
	b = z - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(A-(b+336)) < 131073 {
		goto f
	}
	Fn1437(m, b+336)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	Fn3826(m, b+320, b+240, 86328, 1428632)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if P != 1 {
		goto g
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_ne(az, float64(6)) != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto j
	}
	p = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	d = b + 224
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto h
	}
	if e&2147483519 == 67 {
		goto h
	}
	aA = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aA) != 0) != 0 {
		f = d
		goto k
	}
h:
	f = b + 208
k:
	S = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
d:
	m.G0 = b + 2384
	return
a:
	return
g:
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	Fn512(m, b+272, b+192)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = j
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l4))) = W
	v = *(*float64)(unsafe.Add(a, uint32(l4)))
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	w = *(*float64)(unsafe.Add(a, uint32(l5)))
	if j != 1 {
		goto l
	}
	if r != 1 {
		goto b
	}
	if base.F64_ne(v, w) != 0 {
		goto b
	}
c:
	an = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	Fn3826(m, b+272, b+64, 153808, 1428776)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	Fn2485(m, b+272, b+48, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = float64(1)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = c
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto m
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto i
	}
	if h&2147483519 == 67 {
		goto i
	}
	aB = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aB) != 0) != 0 {
		i = g
		goto n
	}
i:
	i = b
n:
	av = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
b:
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	Fn3826(m, b+304, b+144, 171800, 1428704)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	Fn2474(m, b+256, b+128, b+112, b+96)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(s+-1) {
		goto o
	}
	k = float64(0)
	x = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_gt(x, k)|base.F64_lt(x, k) == 1 {
		goto c
	}
	c = k
	goto e
l:
	l = base.I32_wrap_i64(r)
	n = base.I32_wrap_i64(j)
	if n&-129 != 67 {
		goto p
	}
	if l&-129 == 67 {
		goto q
	}
p:
	if n != l {
		goto b
	}
	if base.I32_trunc_sat_f64_u(v) != base.I32_trunc_sat_f64_u(w) {
		goto b
	}
	goto c
q:
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	F = Fn3807(m, b+176, b+160)
	a = m.M
	if F != 0 {
		goto c
	}
	goto b
o:
	y = float64(0)
	if s == 0 {
		c = y
		goto e
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	I = Fn3700(m, b+80)
	a = m.M
	if I == 0 {
		c = y
		goto e
	}
	goto c
m:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto d
}
func Fn565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var v, b, w, x, y, e, z, A, B, C, l, D, n, E, F, G int32
	var H, I, J, K int32
	var L, N, o, c, O, P, Q, R, S, T, U, V, W, X, Y, d int64
	var Z, aa, ab, ac, ad, p, q, h, ae, i, af, ag, ah, ai, r, aj int64
	var ak int64
	var f, s, al, g, t, am, j, k, u, an float64
	v = m.G0
	b = v - 2352
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(w-(b+288)) < 131073 {
		goto c
	}
	Fn1437(m, b+288)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(l1)
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	e = y + l1
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))) = 0
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	Fn3826(m, b+272, b+208, 145080, 1486016)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[25]))
	l = Fn3694(m, B, 6)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	n = l + D
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 761
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(l)
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn607(m, b+2336, b+192, l1, b+176, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = d
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(l3))) = Z
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = f
	if 1 < uint64(d+-1) {
		goto i
	}
	s = float64(0)
	if base.F64_gt(f, s)|base.F64_lt(f, s) == 1 {
		goto d
	}
	g = f
	h = d
e:
	t = float64(0)
	if base.F64_gt(g, t)|base.F64_lt(g, t) == 1 {
		goto f
	}
	j = g
	i = h
j:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = i
	if uint64(i+-1) <= 1 {
		k = j
		goto g
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	J = Fn3700(m, b+16)
	a = m.M
	if J != 0 {
		goto h
	}
b:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	m.G0 = b + 2352
	return
a:
	return
h:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn3826(m, b+2336, b, 88496, 1486160)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = an
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto b
	}
	Fn3743(m, l1)
	a = m.M
	goto b
g:
	u = float64(0)
	if base.F64_gt(k, u)|base.F64_lt(k, u) != 1 {
		goto b
	}
	goto h
f:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))))
	am = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	k = base.F64_convert_i32_u(base.B2i32(I == 7) & base.B2i32(base.I32_trunc_sat_f64_u(am) == 0))
	goto g
k:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	H = Fn3700(m, b+48)
	a = m.M
	if H == 0 {
		j = f
		i = d
		goto j
	}
	goto f
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	Fn3826(m, b+2336, b+32, 88496, 1486088)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 2
	q = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if base.B2i32(q == 0) == 0 {
		goto l
	}
	g = float64(0)
	h = p
	goto e
i:
	if d == 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	F = Fn3700(m, b+64)
	a = m.M
	if F == 0 {
		goto k
	}
	goto d
l:
	al = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	g = base.F64_convert_i32_u(base.B2i32(q != 7) | base.B2i32(base.I32_trunc_sat_f64_u(al) != 0))
	h = p
	goto e
}
func Fn577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, D, E, F, l, G, H, I, J, K, n, L, N, O, o int32
	var p, q, P, Q, R, r, S, T, U int32
	var s, V, W, t, u, f, g, X, Y, Z, aa, ab, c, v, ac, ad int64
	var ae, af, ag, ah, w, ai, aj, ak, d, al, am, an, ao, h, i, ap int64
	var aq, j, x, ar, as, y int64
	var z, at, e, A, k, B, au float64
	C = m.G0
	b = C - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+384)) < 131073 {
		goto b
	}
	Fn1437(m, b+384)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	V = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	Fn3826(m, b+352, b+224, 145080, 1339280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+352))
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l5))) = z
	if base.I32_wrap_i64(t) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto g
	}
f:
	l = *(*int32)(unsafe.Add(a, _consts[25]))
	u = 0
	f = u
	g = u
c:
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Fn3826(m, b+320, b+208, 86328, 1339352)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if Z != 1 {
		goto d
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_ne(at, float64(30)) != 0 {
		goto d
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	Fn3826(m, b+368, b+192, 145080, 1339424)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if f != 6 {
		I = 0
		J = Fn3694(m, I, 6)
		a = m.M
		K = *(*int32)(unsafe.Add(a, _consts[0]))
		n = J + K
		*(*int32)(unsafe.Add(a, uint32(n)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(n))) = l + 762
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	ae = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	Fn566(m, b+320, b+176, l2, b+160, b+144, b+128, b+112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = 6
	i = g
e:
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn3826(m, b+320, b, 148128, 1339568)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = x
	*(*int64)(unsafe.Add(a, uint32(l5))) = x
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = j
	au = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_wrap_i64(j) != 7 {
		f = h
		g = i
		goto c
	}
	if base.I32_trunc_sat_f64_u(au) != 0 {
		f = h
		g = i
		goto c
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U == 0 {
		goto h
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
i:
	m.G0 = b + 2432
	return
a:
	return
d:
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	Fn3826(m, b+320, b+96, 147848, 1339496)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	if w == 1 {
		o = b + 368
		goto j
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	Fn1533(m, b+320, b+80)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = b + 320
j:
	e = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
l:
	if q&33554432 == 0 {
		h = f
		i = g
		goto e
	}
	if g != 6 {
		P = 0
		Q = Fn3694(m, P, 6)
		a = m.M
		R = *(*int32)(unsafe.Add(a, _consts[0]))
		r = Q + R
		*(*int32)(unsafe.Add(a, uint32(r)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(r))) = l + 770
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	Fn577(m, b+320, b+64, l2, b+48, b+32, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = f
	i = 6
	goto e
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		p = 0
		goto m
	}
	A = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), A)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto n
	}
	B = k
o:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
m:
	q = p
	goto l
n:
	B = base.F64_add(k, A)
	goto o
h:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto i
}
func Fn587(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, D, l, n, d, o, E, F, G, H, I, J, K int32
	var p, L, N, O, P, Q int32
	var e, R, S, f, T, U, g, V, W, X, Y, c, Z, h, q, aa int64
	var ab, i, r, ac, ad, s, t, u, ae, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, v int64
	var w, x, j, y, aq, z, ar, k float64
	A = m.G0
	b = A - 2368
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(B-(b+304)) < 131073 {
		goto c
	}
	Fn1437(m, b+304)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	Fn3826(m, b+2352, b+192, 161016, 1233080)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	w = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = w
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = base.I32_trunc_sat_f64_u(w)
	d = l + n
	o = base.I32_wrap_i64(f)
h:
	if f&4294967295 != 72 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	j = base.F64_convert_i32_u(E)
j:
	y = float64(0)
	if base.F64_gt(j, y)|base.F64_lt(j, y) == 1 {
		goto d
	}
e:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn560(m, b+2352, l1, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2368
		return
	}
a:
	return
d:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Fn3826(m, b+272, b+144, 161032, 1233152)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if o != 72 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int64)(unsafe.Add(a, uint32(l+K)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto l
	}
	i = 1
	k = base.F64_reinterpret_i64(c)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = k
g:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn2474(m, b+2352, b+48, b+32, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto h
m:
	if g == 0 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	G = Fn3700(m, b+160)
	a = m.M
	if G == 0 {
		goto e
	}
	goto d
i:
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	Fn2475(m, b+2352, b+176)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = x
	if 1 < uint64(g+-1) {
		goto m
	}
	j = x
	goto j
k:
	if o&-129 != 67 {
		goto n
	}
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	Fn1689(m, b+256, b+96, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto g
b:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(n)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	Fn2167(m, b+2352, b+64, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	i = ab
	k = ar
	goto f
l:
	if c&4398046511104 == 0 {
		goto o
	}
	p = b + 2352
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	h = Z
	z = aq
p:
	if base.I32_wrap_i64(h) != 0 {
		i = h
		k = z
		goto f
	}
	goto b
o:
	h = int64(uint64(c)>>43) & 255
	z = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto p
n:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	Fn2481(m, b+2352, b+128, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	goto g
}
func Fn652(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, k, l, y, z, A, B, C, D, h, E, F, G int32
	var H, I int32
	var c, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, n int64
	var o, d, p, q, e, r, s, f, t, i, ah, g, u, ai, j float64
	v = m.G0
	b = v - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(w-(b+240)) < 131073 {
		goto b
	}
	Fn1437(m, b+240)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	k = Fn3806(m, b+160, 149792, 8)
	a = m.M
	if k == 0 {
		goto e
	}
	d = base.F64_convert_i32_s(k)
c:
	p = float64(0)
	if base.F64_gt(d, p)|base.F64_lt(d, p) != 0 {
		e = d
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn3826(m, b+192, b+112, 90728, 1539584)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if A == 1 {
		goto g
	}
	q = float64(0)
h:
	e = q
f:
	r = float64(0)
	if base.F64_gt(e, r)|base.F64_lt(e, r) != 0 {
		f = e
		goto i
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn3826(m, l0, b+96, 90728, 1539656)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C == 4 {
		goto j
	}
	s = float64(0)
k:
	f = s
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	t = float64(0)
	if base.F64_gt(f, t)|base.F64_lt(f, t) != 0 {
		goto l
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	Fn3826(m, b+224, b+80, 119664, 1539728)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if h != 33 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Fn1906(m, b+176, b+64)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	E = Fn3806(m, b+48, 26712, 6)
	a = m.M
	i = base.F64_convert_i32_s(E)
n:
	if base.F64_eq(i, float64(0)) != 0 {
		g = i
		goto o
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn3826(m, b+192, b+32, 119664, 1539800)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+192))
	g = base.F64_convert_i32_u(base.B2i32(G != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ah) != 0))
o:
	u = float64(0)
	if base.F64_gt(g, u)|base.F64_lt(g, u) != 1 {
		j = g
		goto d
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	Fn3826(m, b+208, b+16, 119664, 1539872)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn3826(m, b+192, b, 159848, 1539944)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if base.B2i32(n == 0) == 0 {
		goto p
	}
	j = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
l:
	m.G0 = b + 2288
	return
a:
	return
e:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	l = Fn3806(m, b+144, 148856, 8)
	a = m.M
	if l != 0 {
		d = base.F64_convert_i32_s(l)
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Fn3826(m, b+192, b+128, 90728, 1539512)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if Q&4294967167 == 67 {
		goto q
	}
	o = float64(0)
r:
	d = o
	goto c
q:
	o = float64(1)
	goto r
g:
	q = float64(1)
	goto h
j:
	s = float64(1)
	goto k
m:
	i = base.F64_convert_i32_u(base.B2i32(2 < uint32(h&-5)) & base.B2i32(h&-129 != 67))
	goto n
p:
	ai = *(*float64)(unsafe.Add(a, uint32(b)+192))
	j = base.F64_convert_i32_u(base.B2i32(n != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ai) != 0))
	goto d
}
func Fn695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, A, B, e, f, C, k, l, c, D, E, n, F, G, H int32
	var I, o, d, p, J, K, L, N, O, P, g, h, i int32
	var Q, q, R, S, T, U, V float64
	var j, r, W, X, Y, Z, aa, s, t, ab, ac, ad, ae, af, u, ag int64
	var ah, ai, aj, ak, al, am, v, w, an, ao, x, y, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay int64
	z = m.G0
	b = z - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(A-(b+336)) < 131073 {
		goto b
	}
	Fn1437(m, b+336)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(l1)
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	Q = *(*float64)(unsafe.Add(a, uint32(f)+232))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+240)))
	q = *(*float64)(unsafe.Add(a, uint32(l4)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	l = 6
	Fn1521(m, b+304, l)
	a = m.M
	R = *(*float64)(unsafe.Add(a, uint32(b)+304))
	c = e + base.I32_trunc_sat_f64_u(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(k)
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(D)
	E = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(E)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = Q
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = q
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = j
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	if n != 0 {
		goto d
	}
	F = Fn3794(m, 90864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(F)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Fn2030(m, b+272, b+208, 1054880, b+192)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aa
	s = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	Fn1569(m, b+272, b+176, 90832, b+160, 1054952, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	S = *(*float64)(unsafe.Add(a, uint32(f)+248))
	T = *(*float64)(unsafe.Add(a, uint32(l4)))
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	o = 2
	Fn1521(m, b+272, o)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	U = *(*float64)(unsafe.Add(a, uint32(b)+304))
	d = e + base.I32_trunc_sat_f64_u(U)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = T
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = S
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	if p != 0 {
		goto f
	}
	J = Fn3794(m, 90928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(J)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	Fn2030(m, b+272, b+144, 1055024, b+128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
g:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	Fn1569(m, b+272, b+112, 90848, b+96, 1055096, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	Fn1569(m, b+272, b+80, 90960, b+64, 1055168, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1569(m, b+272, b+48, 90984, b+32, 1055240, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto h
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto c
	}
	if h&2147483519 == 67 {
		goto c
	}
	V = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(V) != 0) != 0 {
		i = g
		goto i
	}
c:
	i = b
i:
	av = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
j:
	m.G0 = b + 2384
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(n)
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto g
h:
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto j
}
func Fn743(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, B, C, D, E, c int32
	var g, F, G, d, H, I, J, K, L, N, e, O, P, Q, h, i int64
	var R, S, T, U, V, W, f, X, Y, Z, aa, j, k, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj int64
	var ak, l, n, o, p, al, q, r, am float64
	s = m.G0
	b = s - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(t-(b+208)) < 131073 {
		goto f
	}
	Fn1437(m, b+208)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	Fn3826(m, b+176, b+144, 120928, 1182752)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+176))
	d = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = ak
	if 1 < uint64(d+-1) {
		goto j
	}
	l = *(*float64)(unsafe.Add(a, uint32(l0)))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) != 1 {
		goto b
	}
g:
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	if 1 < uint64(e+-1) {
		goto k
	}
	o = *(*float64)(unsafe.Add(a, uint32(l0)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
h:
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l1))) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn3826(m, b+176, b+64, 154432, 1182896)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+176))
	f = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = al
	if 1 < uint64(f+-1) {
		goto l
	}
	q = *(*float64)(unsafe.Add(a, uint32(l0)))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto d
	}
e:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	Fn3826(m, b+176, b+16, 94944, 1183040)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if ad != 1 {
		c = l1
		goto i
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_ne(am, float64(3)) != 0 {
		c = l1
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn3826(m, b+176, b, 148168, 1183112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	c = b + 192
i:
	ai = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	m.G0 = b + 2256
	return
a:
	return
b:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn3826(m, b+192, b+112, 134904, 1182824)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto g
j:
	if d == 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	w = Fn3700(m, b+128)
	a = m.M
	if w != 0 {
		goto g
	}
	goto b
c:
	h = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	Fn1988(m, b+176, b+80, -199021106)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	goto h
k:
	if e == 0 {
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	y = Fn3700(m, b+96)
	a = m.M
	if y != 0 {
		goto h
	}
	goto c
d:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn3826(m, b+176, b+32, 154432, 1182968)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l1))) = k
	goto e
l:
	if f == 0 {
		goto e
	}
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	B = Fn3700(m, b+48)
	a = m.M
	if B == 0 {
		goto e
	}
	goto d
	goto d
}
func Fn747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, C, D, E, F, G, H, g, h, s, I, J, K int32
	var i, j, t, L, k, N, l, O int32
	var P, Q, R, S, T, U, V, W, X, Y, n, Z, aa, ab, ac, ad int64
	var ae, c, u, af, ag, ah, ai, aj, ak, v, e, al int64
	var o, p, d, q, w, r, x, y, f, am float64
	z = m.G0
	b = z - 2256
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(A-(b+176)) < 131073 {
		goto g
	}
	Fn1437(m, b+176)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
g:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	C = Fn3806(m, b+160, 154384, 14)
	a = m.M
	if C != 0 {
		goto h
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	D = Fn3806(m, b+128, 136896, 8)
	a = m.M
	if D != 0 {
		goto i
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	E = Fn3806(m, b+64, 154056, 9)
	a = m.M
	if E != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 2256
	return
b:
	return
e:
	O = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+2400)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(g)+2392)) = 4607182418800017408
	al = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2416)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*float64)(unsafe.Add(a, uint32(g)+2408))
	*(*float64)(unsafe.Add(a, uint32(l0))) = am
	goto c
j:
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Fn3826(m, b+2240, b+48, 100296, 1202840)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	c = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	i = K + l1
	q = *(*float64)(unsafe.Add(a, uint32(i)+2408))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2416)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = q
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if u != 1 {
		goto k
	}
	if j != 1 {
		f = d
		e = c
		goto a
	}
	if base.F64_eq(w, q) != 0 {
		goto f
	}
	f = d
	e = c
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	goto c
i:
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Fn3826(m, b+2240, b+112, 137032, 1202768)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	g = H + l1
	p = *(*float64)(unsafe.Add(a, uint32(g)+2376))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2384)))
	n = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = base.I64_extend_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = p
	if n != 1 {
		goto l
	}
	if h != 1 {
		goto d
	}
	if base.F64_eq(o, p) != 0 {
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
h:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	Fn746(m, l0, b+144)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto c
l:
	s = base.I32_wrap_i64(n)
	if s&-129 != 67 {
		goto m
	}
	if h&127 == 67 {
		goto n
	}
m:
	if s != h {
		goto d
	}
	if base.I32_trunc_sat_f64_u(o) != base.I32_trunc_sat_f64_u(p) {
		goto d
	}
	goto e
n:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	I = Fn3807(m, b+96, b+80)
	a = m.M
	if I != 0 {
		goto e
	}
	goto d
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2400)))
	r = *(*float64)(unsafe.Add(a, uint32(i)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = base.I64_extend_i32_u(k) & 255
	if 1 < uint32((k+-1)&255) {
		goto o
	}
	x = float64(0)
	l = base.F64_gt(r, x) | base.F64_lt(r, x) ^ 1
p:
	if l != 0 {
		goto q
	}
	v = 7
r:
	if l != 0 {
		goto s
	}
	y = float64(0)
t:
	f = y
	e = v
	goto a
k:
	t = base.I32_wrap_i64(u)
	if t&-129 != 67 {
		goto u
	}
	if j&127 == 67 {
		goto v
	}
u:
	if t != j {
		f = d
		e = c
		goto a
	}
	if base.I32_trunc_sat_f64_u(w) == base.I32_trunc_sat_f64_u(q) {
		goto f
	}
	f = d
	e = c
	goto a
v:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	L = Fn3807(m, b+32, b+16)
	a = m.M
	if L == 0 {
		f = d
		e = c
		goto a
	}
	goto f
o:
	if k&255 == 0 {
		f = d
		e = c
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	N = Fn3700(m, b)
	a = m.M
	l = base.B2i32(N == 0)
	goto p
q:
	v = c
	goto r
s:
	y = d
	goto t
}
func Fn793(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, y, z, s, i, ag, ah, ai, aj, d, ak, j, A int32
	var B, al, C, am, D, E, an, ao, c, F, G, t, k, ap, aq, ar int32
	var as, g, at, H, l, I, J, f, au, K, L, av, N, O, h, aw int32
	var P, ax, ay, Q, e, az, n, u, aA, R, S, T, o, aB, aC, U int32
	var aD, V, aE, p, v, aF, W, X, Y, aG, aH, aI, aJ int32
	var Z, q, aa, aK, aL, aM, w, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, ab int64
	var x, aX, r, ac float64
	ad = m.G0
	b = ad - 2224
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ae-(b+128)) < 131073 {
		goto b
	}
	Fn1437(m, b+128)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[31]))))
	s = y * 12
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32])))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	if uint32(ag) <= uint32(i) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32]))) = i + z
	ah = *(*int32)(unsafe.Add(a, _consts[34]))
	ai = 37
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(i)>>4)))) = uint8(ai)
	d = i
h:
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ak+d))) = 0
	j = d + 32
	A = 0
i:
	B = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	C = al + j
	*(*uint8)(unsafe.Add(a, uint32(C+-16))) = uint8(B)
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(C+-24))) = Z
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	D = am + j
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(D+-8))) = Z
	E = A + 2
	if 2 != E {
		j = j + 32
		A = E
		goto i
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(an+d)+4)) = 2
	ao = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[31]))))
	t = F * 12
	k = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32])))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33])))
	if uint32(ap) <= uint32(k) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32]))) = k + G
	aq = *(*int32)(unsafe.Add(a, _consts[34]))
	ar = 72
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(k)>>4)))) = uint8(ar)
	g = k
k:
	at = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	l = H + g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	I = g + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	base.MemoryFill(m, H+I, int32(0), int32(32))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c+g))) = J
	f = c + d
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_convert_i32_u(g)
	au = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(au)
	Fn3743(m, d)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	x = *(*float64)(unsafe.Add(a, uint32(l2)))
	K = *(*int32)(unsafe.Add(a, _consts[25]))
	L = Fn3694(m, J, 6)
	a = m.M
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	N = L + av
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(N))) = K + 1122
	O = 2
	Fn1521(m, b+112, O)
	a = m.M
	aX = *(*float64)(unsafe.Add(a, uint32(b)+112))
	h = c + base.I32_trunc_sat_f64_u(aX)
	aw = 1538
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(aw)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(L)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if P != 0 {
		goto l
	}
	ax = Fn3794(m, 140416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(ax)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	aK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	Fn2030(m, b+2208, b+80, 1061144, b+64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
m:
	if base.I32_wrap_i64(q) == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = x
	Q = 0
	if q == 7 {
		goto o
	}
	e = Q
p:
	if e == 0 {
		n = Q
		goto q
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	n = az
q:
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	r = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if n == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[37])))
	if int32(uint32(u)>>16) != n {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	R = c + aA
	S = u & 65535
	T = S << 3
	*(*float64)(unsafe.Add(a, uint32(R+T+u&65528)+8)) = r
	o = base.I32_wrap_i64(w)
	*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))) = uint8(o)
	if 2 < uint32(o) {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = r
d:
	aC = 0
	U = Fn3694(m, aC, 6)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	V = U + aD
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(V))) = K + 1123
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 6
	ac = base.F64_convert_i32_u(U)
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = x
	if e != 0 {
		goto s
	}
	p = 0
t:
	if p == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[38])))
	if int32(uint32(v)>>16) != p {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	W = c + aF
	X = v & 65535
	Y = X << 3
	*(*float64)(unsafe.Add(a, uint32(W+Y+v&65528)+8)) = ac
	aG = 6
	*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))) = uint8(aG)
	Fn3743(m, e)
	a = m.M
u:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aI == 0 {
		goto v
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
w:
	m.G0 = b + 2224
	return
a:
	return
g:
	aj = Fn3716(m, z, 37)
	a = m.M
	d = aj
	goto h
j:
	as = Fn3716(m, G, 72)
	a = m.M
	g = as
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(P)
	goto m
n:
	Fn3714(m, 42, 85048)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e = base.I32_trunc_sat_f64_u(x)
	goto p
f:
	Fn3743(m, d)
	a = m.M
	goto d
c:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn1569(m, b+2208, b+48, 140384, b+32, 1143800, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = r
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto d
	}
	goto f
r:
	Fn3743(m, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = r
	goto f
s:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	p = aE
	goto t
e:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn1569(m, b+2208, b+16, 140448, b, 1143944, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto u
v:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto w
}
func Fn995(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, e, C, c, D, E, F, f, G, H, I, J, g int32
	var K, L, N, h, O, P, Q, R, i, S, T int32
	var U, j, d float64
	var k, l, V, W, n, o, X, Y, p, q, Z, aa, r, s, ab, ac int64
	var t, u, ad, ae, v, w, af, ag, x, y, ah, ai int64
	z = m.G0
	b = z - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(A-(b+336)) < 131073 {
		goto c
	}
	Fn1437(m, b+336)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e|128 != 195 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = C + base.I32_trunc_sat_f64_u(U)
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	switch D + -3 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
a:
	d = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2384
	return
d:
	return
g:
	if e != 195 {
		goto i
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = Q
j:
	if i != 105 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	w = 4681657289151610880
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	j = float64(1)
	S = Fn3807(m, b+208, b+192)
	a = m.M
	if S != 0 {
		d = j
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	y = 4676659459047555072
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	T = Fn3807(m, b+176, b+160)
	a = m.M
	if T != 0 {
		d = j
		goto b
	}
	goto a
f:
	if e != 195 {
		goto k
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = L
l:
	switch h&65535 + -102 {
	case 0:
		goto m
	default:
		goto a
	case 6:
		goto n
	}
h:
	if e != 195 {
		goto o
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	g = I
p:
	if g != 115 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	q = 4681406600500477952
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	K = Fn3807(m, b+80, b+64)
	a = m.M
	if K == 0 {
		goto a
	}
	d = float64(1)
	goto b
e:
	if e != 195 {
		goto q
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	f = E
r:
	switch f&65535 + -99 {
	case 0:
		goto s
	default:
		goto a
	case 6:
		goto t
	}
q:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = F
	goto r
t:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	o = 4684958297936101376
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	H = Fn3807(m, b+48, b+32)
	a = m.M
	if H == 0 {
		goto a
	}
	d = float64(1)
	goto b
s:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	l = 4686456382528946176
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	G = Fn3807(m, b+16, b)
	a = m.M
	if G == 0 {
		goto a
	}
	d = float64(1)
	goto b
o:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	g = J
	goto p
k:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	h = N
	goto l
n:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	u = 4684354116296638464
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	P = Fn3807(m, b+144, b+128)
	a = m.M
	if P == 0 {
		goto a
	}
	d = float64(1)
	goto b
m:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	s = 4681432439023730688
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	O = Fn3807(m, b+112, b+96)
	a = m.M
	if O == 0 {
		goto a
	}
	d = float64(1)
	goto b
i:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = R
	goto j
}
func Fn1014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, y, i, z, A, B, C, d, D, E, e, F int32
	var G, H, f, g, h int32
	var c, I, J, K, L, j, N, O, k, l, P, Q, n, R, S, o int64
	var p, T, U, q, V, W, r, X, Y, s, Z, aa, t, ab, ac, ad int64
	var ae, af, ag, ah, ai int64
	var aj, ak, al, am float64
	u = m.G0
	b = u - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(v-(b+416)) < 131073 {
		goto d
	}
	Fn1437(m, b+416)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x != 195 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(l3)))
	i = y + base.I32_trunc_sat_f64_u(aj)
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if z < 1 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(A)
g:
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	N = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	k = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	Fn2497(m, b+368, b+176, b+160)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if d < 6 {
		goto b
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ak) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	P = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	n = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	Fn1775(m, b+352, b+144, b+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	p = 4684566322040799232
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	Fn1720(m, b+336, b+112, b+96)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if e < 6 {
		goto c
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(al) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	r = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn1775(m, b+320, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	Z = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	t = 4677078372977737728
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn1720(m, b+304, b+48, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		goto j
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto f
	}
	if g&2147483519 == 67 {
		goto f
	}
	am = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(am) != 0) != 0 {
		h = f
		goto k
	}
f:
	h = b
k:
	af = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
l:
	m.G0 = b + 2464
	return
a:
	return
e:
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn2472(m, b+384, b+208, b+192)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto g
b:
	R = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	goto h
c:
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	goto i
j:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto l
}
func Fn1021(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, t, c, e, u, v, w, x, y, z, A, B, C int32
	var d, f, D, E, F, h, G, H, I, J, i, K, L, N, O, P int64
	var Q, R, S, T, j, k, U, V, W, X, Y, Z, l, aa, ab, ac int64
	var ad, ae int64
	var g, n, o, p, af, ag, ah, ai float64
	q = m.G0
	b = q - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(r-(b+368)) < 131073 {
		goto d
	}
	Fn1437(m, b+368)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	c = t + l1
	g = *(*float64)(unsafe.Add(a, uint32(c)+3784))
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3792)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(e)
	if e != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(g) == 0 {
		goto h
	}
g:
	n = *(*float64)(unsafe.Add(a, uint32(c)+3800))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3808)))
	if f != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(n) != 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3808)) = uint8(e)
	*(*float64)(unsafe.Add(a, uint32(c)+3800)) = g
	if uint32(e) < 3 {
		goto b
	}
	Fn3743(m, l1)
	a = m.M
b:
	C = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+3792)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(c)+3784)) = 0
	Fn3743(m, l1)
	a = m.M
h:
	m.G0 = b + 2416
	return
a:
	return
e:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	D = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	Fn3826(m, b+336, b+240, 88560, 1544048)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if v != 6 {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	Fn1937(m, b+272, b+144)
	a = m.M
	h = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(h+-1) {
		goto j
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+272))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto c
	}
f:
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3808)))
	ai = *(*float64)(unsafe.Add(a, uint32(c)+3800))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn1957(m, b+288, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
i:
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	Fn3826(m, b+288, b+224, 26592, 1698128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ag
	j = *(*int64)(unsafe.Add(a, uint32(b)+296))
	ah = *(*float64)(unsafe.Add(a, uint32(c)+3800))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3808)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	Fn2479(m, b+256, b+208, b+192, b+176, b+160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	I = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	Fn3826(m, b+320, b+112, 26592, 1544120)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(c)+3800))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = af
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3808)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	Fn2479(m, b+288, b+96, b+80, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
j:
	if h == 0 {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	w = Fn3700(m, b+128)
	a = m.M
	if w == 0 {
		goto f
	}
	goto c
	goto c
}
func Fn1090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, o, p, K, e, L, N, q, i, r, O, d, P int32
	var Q, f, R, j, k, l int32
	var s, t, u, S, T, U, V, v, W, X, Y, Z, aa, w, ab, ac int64
	var ad, ae, x, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var y, z, A, n, g, ar, B, C, as, D, c, E, F, G, h, at float64
	_ = P
	H = m.G0
	b = H - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(I-(b+192)) < 131073 {
		goto f
	}
	Fn1437(m, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	y = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	z = *(*float64)(unsafe.Add(a, uint32(l4)))
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if u != 1 {
		goto i
	}
	e = base.B2i32(t == 1) & base.F64_eq(y, z)
g:
	if e != 0 {
		goto j
	}
	c = base.F64_convert_i32_u(e)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = c
	E = float64(0)
	if base.F64_gt(c, E)|base.F64_lt(c, E) != 0 {
		goto k
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if w != 1 {
		goto l
	}
	F = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(F, F) != 0 {
		goto c
	}
	h = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = h
k:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R == 0 {
		goto m
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	j = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k < 6 {
		goto h
	}
	if k&2147483519 == 67 {
		goto h
	}
	at = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(at) != 0) != 0 {
		l = j
		goto n
	}
h:
	l = b
n:
	an = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
o:
	m.G0 = b + 2240
	return
a:
	return
i:
	o = base.I32_wrap_i64(t)
	p = base.I32_wrap_i64(u)
	if p&-129 != 67 {
		goto p
	}
	if o&-129 == 67 {
		S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
		T = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
		U = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
		V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
		K = Fn3807(m, b+144, b+128)
		a = m.M
		e = K
		goto g
	}
p:
	if p != o {
		c = float64(0)
		goto b
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(y) == base.I32_trunc_sat_f64_u(z))
	goto g
j:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = float64(0)
	g = base.F64_convert_i32_u(base.B2i32(v != 1) | base.F64_ne(A, n))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = g
	if base.F64_gt(g, n)|base.F64_lt(g, n) != 0 {
		c = g
		goto b
	}
	if v == 1 {
		B = A
		goto q
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Fn1533(m, b+160, b+112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+160))
	B = ar
q:
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if Y == 1 {
		q = l4
		goto r
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn1533(m, b+160, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = b + 160
r:
	C = float64(1)
	as = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_eq(base.F64_div(float64(1), B), base.F64_div(C, as)) != 0 {
		goto s
	}
	D = float64(0)
t:
	c = D
	goto b
s:
	D = C
	goto t
c:
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if x != 1 {
		goto u
	}
	G = *(*float64)(unsafe.Add(a, uint32(l4)))
	f = base.F64_ne(G, G)
e:
	h = base.F64_convert_i32_u(f)
	goto d
l:
	i = base.I32_wrap_i64(w)
	r = i & -129
	if r != 67 {
		goto v
	}
	if r == 67 {
		goto w
	}
v:
	if i != i {
		goto c
	}
	h = float64(0)
	goto d
w:
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	O = Fn3807(m, b+80, b+64)
	a = m.M
	if O == 0 {
		goto c
	}
	h = float64(0)
	goto d
u:
	d = base.I32_wrap_i64(x)
	P = base.B2i32(d&-129 != 67)
	if d&-129 != 67 {
		goto x
	}
	if d&-129 == 67 {
		af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
		ag = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
		ah = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
		Q = Fn3807(m, b+48, b+32)
		a = m.M
		f = base.B2i32(Q == 0)
		goto e
	}
x:
	if d != d {
		f = 1
		goto e
	}
	f = 0
	goto e
m:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto o
}
func Fn1098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, w, f, x, y, z, A, B, C, D, E, g, h int32
	var i, F, G, H, I, J int32
	var j, K, L, N, O, P, c, k, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, l, n, ai, aj, ak, al int64
	var am, o, an, ao, ap, p, q, aq, ar, as, at int64
	var au, d, r, e, s float64
	t = m.G0
	b = t - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(u-(b+464)) < 131073 {
		goto b
	}
	Fn1437(m, b+464)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	f = w + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	au = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = au
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Fn3826(m, b+400, b+272, 145080, 1592072)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Fn2517(m, b+448, b+256, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	Fn3826(m, b+432, b+160, 149184, 1592144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	Fn3826(m, b+416, b+144, 90728, 1592216)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	Fn1318(m, l2, l1, b+128, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto c
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	n = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn1787(m, b+384, b+96, b+80, -1554927784)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if ak == 1 {
		g = b + 384
		goto d
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	Fn1533(m, b+304, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = b + 304
d:
	d = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
f:
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_s(i | 2)
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn1569(m, b+448, b+48, 48512, b+32, 1592288, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G == 0 {
		goto g
	}
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	Fn1569(m, b+304, b+16, 148144, b, 1592360, 1)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
		at = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = at
		m.G0 = b + 2512
		return
	}
a:
	return
g:
	Fn3714(m, 42, 85048)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn3714(m, 42, 85048)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		h = 0
		goto h
	}
	r = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), r)), d)
	if base.F64_lt(e, float64(0)) != 0 {
		goto i
	}
	s = e
j:
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
h:
	i = h
	goto f
i:
	s = base.F64_add(e, r)
	goto j
}
func Fn1117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, A, B, h, c, k, C, D, E, F, f, G, l, H, I int32
	var J, K, L, N int32
	var d, n, o, O, g, P, Q, p, R, i, S, T, U, q, V, W int64
	var X, r, s, Y, Z, aa, ab, t, ac, ad, ae, af, ag, ah, u int64
	var v, ai, e, w, aj, x, j, y, ak, al, am float64
	z = m.G0
	b = z - 2352
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(A-(b+288)) < 131073 {
		goto c
	}
	Fn1437(m, b+288)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	v = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = v
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	k = base.I32_wrap_i64(n)
	if uint32(k) < 3 {
		goto g
	}
	Fn3743(m, l1)
	a = m.M
g:
	ai = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ai
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn3826(m, b+2336, b+160, 368, 1113920)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = e
	if 1 < uint64(g+-1) {
		goto h
	}
	w = float64(0)
	if base.F64_gt(e, w)|base.F64_lt(e, w) == 1 {
		j = e
		goto i
	}
d:
	aj = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aj
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	Fn3826(m, b+240, b+128, 84520, 1113992)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+240))
	i = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = x
	if 1 < uint64(i+-1) {
		goto j
	}
	j = x
i:
	y = float64(0)
	if base.F64_gt(j, y)|base.F64_lt(j, y) != 1 {
		goto b
	}
e:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto k
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
l:
	m.G0 = b + 2352
	return
a:
	return
m:
	Fn3714(m, 42, 85048)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	ak = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ak
	Fn1521(m, b+224, 2)
	a = m.M
	al = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = h + base.I32_trunc_sat_f64_u(al)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = v
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(G)
	l = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	if l != 0 {
		goto n
	}
	H = Fn3794(m, 93112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(H)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Fn2030(m, b+2336, b+96, 1056320, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
o:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	s = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn1788(m, b+2336, b+64, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	am = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = am
	if t == 0 {
		goto m
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn1569(m, b+2336, b+16, 84520, b, 1114064, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
f:
	S = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	F = Fn3700(m, b+112)
	a = m.M
	if F != 0 {
		goto e
	}
	goto b
j:
	if i == 0 {
		goto b
	}
	goto f
h:
	if g == 0 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	D = Fn3700(m, b+144)
	a = m.M
	if D == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = e
	goto f
n:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto o
k:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto l
}
func Fn1148(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, u, e, f, v, w, x, y, z, g, h, c int32
	var A, i, B, C, D, E int32
	var j, F, G, H, I, J, K, d, L, k, N, O, P, Q, R, S int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, l, ae, af, ag, ah int64
	var ai, aj, ak, n int64
	var o, p, al, am, an, ao, ap float64
	q = m.G0
	b = q - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(r-(b+256)) < 131073 {
		goto d
	}
	Fn1437(m, b+256)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	Fn3826(m, b+240, b+176, 146216, 1628648)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l1))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	Fn3826(m, b+208, b+160, 146216, 1628720)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if d != 1 {
		goto e
	}
	if k != 1 {
		goto b
	}
	if base.F64_eq(p, o) != 0 {
		goto c
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2304
	return
a:
	return
f:
	Fn3714(m, 42, 85048)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	Fn3826(m, b+208, b+112, 157224, 1628792)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+208))
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn3826(m, b+208, b+96, 203528, 1628864)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+208))
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	Fn3826(m, b+208, b+80, 203552, 1628936)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+208))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	Fn3826(m, b+208, b+64, 146232, 1629008)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+208))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	g = 5
	Fn1521(m, b+224, g)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	c = h + base.I32_trunc_sat_f64_u(ap)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aa)
	A = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = am
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = al
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = an
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	if i != 0 {
		goto g
	}
	B = Fn3794(m, 225008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(B)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	ae = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	Fn2030(m, b+208, b+48, 1085480, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	if R == 0 {
		goto f
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn1569(m, b+208, b+16, 146216, b, 1629080, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	e = base.I32_wrap_i64(k)
	f = base.I32_wrap_i64(d)
	if f&-129 != 67 {
		goto i
	}
	if e&-129 == 67 {
		goto j
	}
i:
	if f != e {
		goto b
	}
	if base.I32_trunc_sat_f64_u(p) == base.I32_trunc_sat_f64_u(o) {
		goto c
	}
	goto b
j:
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	v = Fn3807(m, b+144, b+128)
	a = m.M
	if v == 0 {
		goto b
	}
	goto c
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto h
}
func Fn1198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, d, C, D, E, F, e int32
	var G, H, I, J, K int32
	var f, L, N, O, P, g, h, Q, R, S, T, U, V, i, j, k int64
	var l, n, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, c, ai int64
	var aj, ak, al, am, o, p, an, ao, q int64
	var ap, r, s float64
	t = m.G0
	b = t - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(u-(b+336)) < 131073 {
		goto d
	}
	Fn1437(m, b+336)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	Fn3826(m, b+304, b+208, 88760, 1399832)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto e
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	h = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	Fn1569(m, b+272, b+192, 88760, b+176, 1399904, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	z = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if z != 7 {
		goto f
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		goto c
	}
f:
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	Fn3826(m, b+272, b+160, 5336, 1399976)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B == 0 {
		goto g
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+320))
	k = *(*int64)(unsafe.Add(a, uint32(b)+328))
	d = base.I32_wrap_i64(k)
h:
	l = 4680833754942406656
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	Fn1569(m, b+272, b+144, 88696, b+128, 1400048, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	Fn1569(m, b+272, b+112, 88744, b+96, 1400120, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	Fn1200(m, b+272, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	Fn3826(m, b+288, b+64, 5336, 1400192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = c
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ai
	s = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if c != 1 {
		goto i
	}
	if k != 1 {
		goto b
	}
	if base.F64_eq(s, r) != 0 {
		goto c
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H != 0 {
		goto h
	}
g:
	Fn3714(m, 42, 85048)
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
c:
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	Fn1569(m, b+272, b+16, 100320, b, 1400264, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2384
	return
e:
	Fn3714(m, 42, 85048)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = base.I32_wrap_i64(c)
	if e&-129 != 67 {
		goto j
	}
	if d&-129 == 67 {
		goto k
	}
j:
	if e != d {
		goto b
	}
	if base.I32_trunc_sat_f64_u(s) != base.I32_trunc_sat_f64_u(r) {
		goto b
	}
	goto c
k:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	G = Fn3807(m, b+48, b+32)
	a = m.M
	if G != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn1213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var t, a, u, v, w, f, x, y, d, z, A, e, B, C, D, E int32
	var F int32
	var g, h, G, H, i, j, I, J, k, K, L, l, N, O, n, o int64
	var p, P, Q, R, S, T, U, q, r, V, W, c, X, Y, Z, aa int64
	var ab, ac, s int64
	var ad, ae, af float64
	t = m.G0
	a = t - 2496
	m.G0 = a
	if 33030144 <= uint32(a+448) {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(u-(a+448)) < 131073 {
		goto d
	}
	Fn1437(m, a+448)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = base.F64_convert_i32_u(l1)
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = g
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	f = w + l1
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+1536)))
	ad = *(*float64)(unsafe.Add(b, uint32(f)+1528))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h
	G = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = G
	Fn3826(m, a+400, a+224, 94096, 1450376)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	i = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = i
	ae = *(*float64)(unsafe.Add(b, uint32(a)+400))
	y = Fn3806(m, a+208, 94112, 6)
	b = m.M
	if y != 0 {
		goto e
	}
	d = base.I32_wrap_i64(i)
	if d < 6 {
		goto b
	}
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ae) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = j
	I = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = J
	k = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	Fn1775(m, a+432, a+192, a+176)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = l
	N = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = O
	n = 4686118282703405056
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = l
	Fn1720(m, a+416, a+160, a+144)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+424))
	if e < 6 {
		goto c
	}
	af = *(*float64)(unsafe.Add(b, uint32(a)+416))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(af) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	o = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = p
	P = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = p
	Fn1775(m, a+336, a+128, a+112)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = S
g:
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = q
	r = 4686113609778987008
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = q
	V = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = W
	Fn1720(m, a+384, a+96, a+80)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	X = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Y
	Fn1519(m, a+288, a+64, a+48, a+32, a+16)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = aa
	Fn3712(m, a)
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
e:
	F = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if F == 0 {
		goto h
	}
	ab = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ac
i:
	m.G0 = a + 2496
	return
b:
	K = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = L
	goto f
c:
	T = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = U
	goto g
h:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(b, uint32(l0))) = s
	goto i
}
func Fn1243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var u, a, v, w, x, d, y, z, A, B, C, D, E, F, G, H int32
	var I, f, g, h int32
	var c, i, J, j, k, K, L, N, O, P, e, Q, R, S, l, n int64
	var o, p, T, U, V, W, q, X, Y, Z, r, s, t, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, ap, aq float64
	u = m.G0
	a = u - 2512
	m.G0 = a
	if 33030144 <= uint32(a+464) {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(v-(a+464)) < 131073 {
		goto b
	}
	Fn1437(m, a+464)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	c = 0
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
	x = *(*int32)(unsafe.Add(b, _consts[0]))
	d = x + l1
	i = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[41]))))
	an = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = i
	J = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = J
	Fn3826(m, a+432, a+288, 195680, 1421216)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 7
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = j
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = j
	K = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = O
	Fn2474(m, a+416, a+272, a+256, a+240)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(a)+424))
	if A != 32 {
		goto d
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = P
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e
	Q = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	S = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = R
	Fn1909(m, a+400, a+160, a+144, a+128)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	E = *(*int32)(unsafe.Add(b, uint32(a)+408))
	if E != 32 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = base.F64_convert_i32_u(l1)
	q = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[43]))))
	ao = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = q
	X = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	Z = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Z
	Fn2075(m, a+384, a+48, a+32)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	I = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if I == 0 {
		goto h
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ai
	f = a + 16
	g = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if g < 6 {
		goto c
	}
	if g&2147483519 == 67 {
		goto c
	}
	aq = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aq) != 0) != 0 {
		h = f
		goto i
	}
c:
	h = a
i:
	aj = *(*int64)(unsafe.Add(b, uint32(h)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ak
j:
	m.G0 = a + 2512
	return
a:
	return
d:
	l = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	Fn3826(m, a+368, a+224, 47120, 1692008)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = p
	T = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = W
	Fn2474(m, a+400, a+208, a+192, a+176)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
f:
	r = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = r
	Fn3826(m, a+352, a+112, 145360, 1692080)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = ap
	t = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = t
	aa = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = t
	ae = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ae
	Fn2474(m, a+384, a+96, a+80, a+64)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto g
h:
	al = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(l0))) = am
	goto j
}
func Fn1281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var p, a, q, r, s, d, t, u, v, w, x, y, z, A, B int32
	var c, j, C, D, E, e, F, G, H, I, k, J, l, n, K, L int64
	var N, O, P, Q, R, S, f, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, g, ae, af, ag, ah, ai, aj, ak, o int64
	var al, h, am, an, i float64
	p = m.G0
	a = p - 2528
	m.G0 = a
	if 33030144 <= uint32(a+480) {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(q-(a+480)) < 131073 {
		goto b
	}
	Fn1437(m, a+480)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	c = 0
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
	s = *(*int32)(unsafe.Add(b, _consts[0]))
	d = s + l1
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+352)))
	al = *(*float64)(unsafe.Add(b, uint32(d)+344))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	C = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = E
	Fn2481(m, a+320, a+272, a+256)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+328))
	if e == 0 {
		goto d
	}
	h = *(*float64)(unsafe.Add(b, uint32(a)+320))
	if e != 7 {
		g = e
		i = h
		goto c
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		g = e
		i = h
		goto c
	}
d:
	F = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = G
	am = *(*float64)(unsafe.Add(b, uint32(d)+360))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = am
	H = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = I
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+368)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = k
	J = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = J
	Fn3826(m, a+400, a+240, 202096, 1473344)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = l
	n = 4683852464116465664
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	Fn1988(m, a+384, a+224, -1925467671)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = L
	Fn3826(m, a+368, a+208, 205904, 1473416)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = S
	Fn2474(m, a+352, a+192, a+176, a+160)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	T = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = W
	Fn2474(m, a+336, a+144, a+128, a+112)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	aa = *(*int64)(unsafe.Add(b, uint32(l2)))
	ab = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Z
	Fn2476(m, a+320, a+96, a+80, a+64)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+328))
	an = *(*float64)(unsafe.Add(b, uint32(a)+320))
	g = ad
	i = an
c:
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	ae = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ae
	Fn3826(m, a+432, a+48, 86520, 1473488)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ak
	Fn2474(m, a+320, a+32, a+16, a)
	b = m.M
	B = m.ExcPending
	if B == 0 {
		o = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(b, uint32(l0))) = o
		m.G0 = a + 2528
		return
	}
a:
	return
}
func Fn1326(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B, C int32
	var e, D, E, F, G, H, I, c, d, J, K, L, N, O, P, f int64
	var g, Q, R, S, T, U, V, W, X, Y, Z, h, aa, ab, ac, ad int64
	var ae, af, i int64
	var ag, ah, ai, j, k float64
	l = m.G0
	a = l - 4448
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(n-(a+288)) < 131073 {
		goto d
	}
	Fn1437(m, a+288)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = E
	Fn3826(m, a+2400, a+240, 86328, 1208312)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	if F != 1 {
		goto g
	}
	ag = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	if base.F64_eq(ag, float64(13)) != 0 {
		goto h
	}
g:
	G = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = H
	Fn3826(m, a+2400, a+224, 86328, 1208384)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	if I != 1 {
		goto b
	}
	ah = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	if base.F64_ne(ah, float64(31)) != 0 {
		goto b
	}
h:
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = 4724276009111650304
	if 33030144 <= uint32(a+2400) {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(r-(a+2400)) < 131073 {
		goto e
	}
	Fn1437(m, a+2400)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	c = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = c
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = c
	J = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	L = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = N
	Fn894(m, a+2352, l1, a+208, a+192, a+176, a+160)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	Fn471(m, a+272, l1, a+144)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(a)+280))
	if v != 7 {
		goto i
	}
	ai = *(*float64)(unsafe.Add(b, uint32(a)+272))
	if base.I32_trunc_sat_f64_u(ai) == 0 {
		goto j
	}
i:
	f = 1
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	g = 4724276009111650304
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g
	Q = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	T = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = S
	Fn300(m, a+2400, l1, a+128, a+112, a+96)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
j:
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = 4724276009111650304
	if 33030144 <= uint32(a+2400) {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(x-(a+2400)) < 131073 {
		goto f
	}
	Fn1437(m, a+2400)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = X
	Fn1325(m, a+2384, a+80, a+64)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Z
	Fn3826(m, a+2384, a+48, 146928, 1222568)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	if 1 < uint64(h+-1) {
		goto k
	}
	j = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto c
	}
b:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(l0))) = i
	m.G0 = a + 4448
	return
a:
	return
c:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a))) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = af
	Fn1325(m, a+2368, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
k:
	if h == 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ab
	B = Fn3700(m, a+32)
	b = m.M
	if B == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1405(m *base.Module, l0 float64, l1 float64, l2 float64) float64 {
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
func Fn1468(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, D, E, l, n, g, e, F, G, H, I, d, J int32
	var o, K, p, L, q, h, N, O, P, Q, i, R, S, T, r, U int32
	var s, V, W, X, c, Y int32
	var f, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj, ak, al int64
	var am, v, an, ao, ap, aq, ar, j, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE int64
	var aF, w, x, k, y, z, aG, aH float64
	A = m.G0
	b = A - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(B-(b+336)) < 131073 {
		goto c
	}
	Fn1437(m, b+336)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[31]))))
	g = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	if uint32(F) <= uint32(e) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = e + n
	G = *(*int32)(unsafe.Add(a, _consts[34]))
	H = 37
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(e)>>4)))) = uint8(H)
	d = e
g:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(J+d))) = D
	o = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	p = K + d + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(o)
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(L+d)+4)) = 1
	q = E + d
	aF = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = aF
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(t)
	h = base.I32_wrap_i64(t)
	if uint32(h) < 3 {
		goto d
	}
	Fn3743(m, d)
	a = m.M
	if h != 33 {
		goto d
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	Fn1906(m, b+272, b+224)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	N = Fn3806(m, b+208, 81240, 8)
	a = m.M
	if N != 0 {
		goto h
	}
	w = float64(1)
i:
	k = w
j:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = k
	if base.F64_eq(k, float64(0)) != 0 {
		goto k
	}
	c = l1
b:
	aD = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	m.G0 = b + 2384
	return
a:
	return
f:
	I = Fn3716(m, n, 37)
	a = m.M
	d = I
	goto g
d:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	if h != 6 {
		goto l
	}
	x = float64(0)
m:
	k = x
	goto j
h:
	w = float64(0)
	goto i
l:
	x = float64(1)
	goto m
e:
	Fn3714(m, 42, 81656)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ad = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	Fn2493(m, b+256, b+192, b+176)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(u+-1) {
		goto n
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+256))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		c = l1
		goto b
	}
o:
	aj = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	Fn2491(m, b+304, b+144, b+128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = b + 304
	R = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if R != 0 {
		c = i
		goto b
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(aG) != 0 {
		c = i
		goto b
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[50]))
	r = Fn3694(m, S, 6)
	a = m.M
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	s = r + U
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(s))) = T + 39
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(r)
	an = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	Fn2494(m, b+240, b+112, b+96, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	as = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	if j == 0 {
		goto e
	}
	if j != 7 {
		goto p
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(aH) == 0 {
		goto e
	}
p:
	at = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	Fn2491(m, b+288, b+64, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	Fn2494(m, b+240, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = i
	goto b
n:
	if base.B2i32(u == 0) != 0 {
		c = l1
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	P = Fn3700(m, b+160)
	a = m.M
	if P != 0 {
		goto o
	}
	c = l1
	goto b
}
func Fn1476(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, h, H, I, J, K, L, e, N, i, O, P, j, Q, k int32
	var R, l, S, T, U, V, W, n, X, Y, o, Z, f, p, q, aa int32
	var ab, ac, ad int32
	var r, s, d, ae, af, ag, ah, t, ai, aj, u, ak, al, am, an, ao int64
	var ap, v, w, x, y, aq, ar, as, at, au, av, z, A, B, C, D int64
	var g, aw, ax, ay, az, aA, aB int64
	var aC, aD, E, F, aE, c float64
	_ = aa
	G = m.G0
	b = G - 4368
	m.G0 = b
	h = 33030144
	if uint32(h) <= uint32(b+256) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(H-(b+256)) < 131073 {
		goto d
	}
	Fn1437(m, b+256)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	if uint32(h) <= uint32(b+2320) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(J-(b+2320)) < 131073 {
		goto e
	}
	Fn1437(m, b+2320)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	L = *(*int32)(unsafe.Add(a, _consts[51]))
	e = base.I32_trunc_sat_f64_u(aC)
	if uint32(L) <= uint32(e) {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[52]))
	d = *(*int64)(unsafe.Add(a, uint32(N+e<<3)))
	if d == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(d) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = d
g:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
f:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O != 0 {
		goto b
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(aD) != 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(t+-1) {
		goto o
	}
	E = *(*float64)(unsafe.Add(a, uint32(l2)))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto h
	}
i:
	Fn1521(m, b+2320, 2)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	aE = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aE
	if base.I32_wrap_i64(u) != 0 {
		goto j
	}
	Fn3714(m, 42, 81080)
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
n:
	if d&4398046511104 != 0 {
		i = b + 2304
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto g
b:
	m.G0 = b + 4368
	return
j:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	am = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	Fn1774(m, b+2320, b+160, b+144, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 4679806261326249984
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	Fn1590(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2320) {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(V-(b+2320)) < 131073 {
		goto k
	}
	Fn1437(m, b+2320)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
k:
	au = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	n = b + 48
	X = 0
	Fn3842(m, e)
	a = m.M
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	z = *(*int64)(unsafe.Add(a, uint32(n)+8))
	A = z + -1
	if 3 < uint64(A) {
		goto c
	}
	switch base.I32_wrap_i64(A) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto p
	}
	B = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(B) {
		goto q
	}
	C = B
r:
	g = C
l:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(ab+e<<3))) = g
	ac = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*uint8)(unsafe.Add(a, uint32(ac+e))) = uint8(X)
	aw = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	Fn2494(m, b+2320, b+32, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
h:
	j = 0
	Q = *(*int32)(unsafe.Add(a, _consts[50]))
	k = Fn3694(m, j, 6)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	l = k + R
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 47
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	goto j
o:
	if t == 0 {
		goto i
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	P = Fn3700(m, b+176)
	a = m.M
	if P == 0 {
		goto i
	}
	goto h
c:
	g = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto l
p:
	if base.F64_ge(c, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
s:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	q = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
t:
	g = base.I64_extend_i32_u(q) | -2212217395085312
	goto l
q:
	C = 9221120237041090560
	goto r
m:
	Y = 0
	o = Fn3694(m, Y, 4)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = o + Z
	D = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f))) = base.F64_lt(c, float64(0))
	if uint64(D) < 4294967296 {
		goto u
	}
	p = 2
v:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	q = o
	goto t
u:
	p = 1
	goto v
}
func Fn1486(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, O, b, v, i, w, P, Q, R, o, S, T, x, y, U, V int32
	var z, p, q, c, A, W, X, B, Y, C, Z, D, E, d, F, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, G, H, r, I, J, aj, s, ak int32
	var al int32
	var e, K, am, an, j, ao, ap, aq, k, f, l, ar, as, at, au, av int64
	var aw, ax, ay, L, az, aA, aB, aC, aD, aE, aF, N int64
	var g, t, aG, n, h, aH, aI float64
	_, _, _, _, _, _ = T, V, W, ab, ad, af
	u = 0
	O = m.G0
	b = O - 2336
	m.G0 = b
	v = -1
	e = 0
	g = float64(0)
	i = u
	w = u
f:
	if v != 1 {
		goto g
	}
	f = e
	h = g
	d = i
	F = w
h:
	if F != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = h
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	ar = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	Fn2474(m, b+192, b+40, b+24, b+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = ac + -1
j:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 2336
	return
a:
	ai = int32(m.ExcTag)
	aE = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ai == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return
g:
	if 33030144 <= uint32(b+256) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(P-(b+256)) < 131073 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = i
	Fn1437(m, b+256)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = i
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	am = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	Fn3826(m, b+240, b+136, 82016, 1051704)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = b + 248
	j = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if j == 0 {
		goto m
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if j != 7 {
		k = j
		n = t
		goto c
	}
	if base.I32_trunc_sat_f64_u(t) != 0 {
		k = j
		n = t
		goto c
	}
m:
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = o
	ao = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn3826(m, b+224, b+120, 82032, 1051776)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+224))
	k = aq
	n = aG
c:
	T = 0
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	y = x + 1
	*(*int32)(unsafe.Add(a, _consts[16])) = y
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	if x < U {
		C = y
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = o
	V = 0
	z = *(*int32)(unsafe.Add(a, _consts[16]))
	p = *(*int32)(unsafe.Add(a, _consts[17]))
	if z <= p {
		A = p
		goto n
	}
	q = p
o:
	if q != 0 {
		goto p
	}
	c = 8
q:
	if c < z {
		q = c
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = c
	A = c
n:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[18]))
	B = Fn1433(m, X, A*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[18])) = B
	if B != 0 {
		goto r
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = *(*int32)(unsafe.Add(a, _consts[18]))
	D = Z + C*164 + -164
	E = b + 156
	if E == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	f = k
	h = n
	d = o
	F = 0
	goto h
r:
	Y = *(*int32)(unsafe.Add(a, _consts[16]))
	C = Y
	goto d
p:
	c = q << 1
	goto q
s:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = ae + -1
	av = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	af = 8
	aw = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = d
	ax = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	Fn3826(m, b+176, b+104, 82032, 1051848)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	aH = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2332)) = d
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	aA = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	Fn2474(m, b+160, b+88, b+72, b+56)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto j
k:
	G = int32(aE)
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(G+4)))
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	I = b + 156
	J = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if J == 0 {
		goto e
	}
	if I == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if aj == I {
		goto t
	}
	s = 0
u:
	if s != 0 {
		ak = *(*int32)(unsafe.Add(a, uint32(b)+2332))
		aI = *(*float64)(unsafe.Add(a, uint32(b)+2320))
		aF = *(*int64)(unsafe.Add(a, uint32(b)+2312))
		v = s
		e = aF
		g = aI
		i = ak
		w = H
		goto f
	}
	Fn21(m, r, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	s = J
	goto u
}
func Fn1552(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	Fn1775(m, b+224, b+208, b+192)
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
	C = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	Fn1775(m, b+224, b+176, b+160)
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
	J = Fn3819(m, b+16, b)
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
	P = Fn3819(m, b+112, b+96)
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
	Q = Fn3819(m, b+80, b+64)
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
	q = Fn3821(m, b+48, b+32)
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
	Fn1524(m, b+240, b+144)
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
	Fn1524(m, b+240, b+128)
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
func Fn1587(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn3714(m, 42, 51264)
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
	aj = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = aj + -1
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = ah + -1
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
	N = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	Fn1775(m, b+256, b+72, b+56)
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
	Fn1548(m, l0, b+24, b+8)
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
	K = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	Fn1775(m, b+208, b+152, b+136)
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
	Fn1791(m, l0, b+104, b+88)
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
	Fn1516(m, b+192, b+120)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
s:
	T = 0
	v = *(*int32)(unsafe.Add(a, _consts[16]))
	w = v + 1
	*(*int32)(unsafe.Add(a, _consts[16])) = w
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	if v < U {
		A = w
		goto i
	}
	V = 0
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	i = *(*int32)(unsafe.Add(a, _consts[17]))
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
	*(*int32)(unsafe.Add(a, _consts[17])) = c
	y = c
t:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[18]))
	z = Fn1433(m, X, y*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[18])) = z
	if z != 0 {
		goto x
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Z = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn1516(m, b+176, b+40)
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
	Fn21(m, k, G)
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
func Fn1605(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, I, J, c, p, K, L, N, q, O, P, r, Q, s, R, S int64
	var T, U, V, W, t, u, X, Y, l, Z, aa, ab, ac, ad int64
	var ae, b, af, v, w, x, y, n, i, ag, ah, ai, aj, e, ak, z int32
	var j, A, al, B, g, am, h, C, f, an, ao, ap, D, aq, ar, as int32
	var at, au, E, o, av int32
	var aw, k, ax, F, G, H float64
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
	Fn1607(m, b+256, b+144)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 72
	aw = *(*float64)(unsafe.Add(a, uint32(b)+256))
	v = base.I32_trunc_sat_f64_u(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(v)
	w = 0
	x = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[31]))))
	n = x * 12
	i = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32])))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[33])))
	if uint32(ag) <= uint32(i) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32]))) = i + y
	ah = *(*int32)(unsafe.Add(a, _consts[34]))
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
	Fn3799(m, b+256, e, b)
	a = m.M
a:
	E = h + 1
	if E < h {
		goto q
	}
	o = E
r:
	H = base.F64_convert_i32_s(o)
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(H, base.F64_convert_i32_u(av)) != 0 {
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
	aj = Fn3716(m, y, 72)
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
	Fn1769(m, b+208, b+128, b+112)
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
	Fn1574(m, b+192, b+96, b+80)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if as != 0 {
		goto s
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(ax) == 0 {
		goto a
	}
s:
	t = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn1787(m, b+256, b+64, b+48, -2091850227)
	a = m.M
	at = m.ExcPending
	if at != 0 {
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
	Fn3799(m, b+256, e, b+16)
	a = m.M
	goto a
t:
	if l == 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	au = Fn3700(m, b+32)
	a = m.M
	if au == 0 {
		goto a
	}
	goto f
q:
	o = 2147483647
	goto r
}
func Fn1628(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, ad, b, ae, A, B, af, ag, ah, C, ai, D, E, F, s, j int32
	var aj, ak, al, am, d, an, G, k, H, I, c, h, ao, i, J, e int32
	var ap, aq, ar, K, as, L, at, N, t, au, O, l, av, u, aw, P int32
	var v, n, ax, ay, Q, w, R, o, az, aA, S, x, T, p, aB, aC int32
	var q int32
	var U, V, aD, aE, W, f, X, aF, aG, aH, Y, aI, aJ, aK int64
	var aL, aM, Z, r, aa, y, aN, g, z, ab, aO, aP, aQ float64
	_, _ = ac, ae
	ac = 0
	U = 0
	ad = m.G0
	b = ad - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	aD = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	ae = 8
	aE = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	aL = *(*float64)(unsafe.Add(a, _consts[62]))
	W = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	A = Fn3821(m, b+80, b+64)
	a = m.M
	if A != 2 {
		C = A
		goto d
	}
	if W == 2 {
		goto b
	}
	if W&4294967167 != 67 {
		goto b
	}
	B = base.I32_trunc_sat_f64_u(aL)
	if B != 0 {
		goto h
	}
	q = l0
c:
	m.G0 = b + 176
	return q
b:
	*(*int64)(unsafe.Add(a, _consts[63])) = 1
	ai = 0
	aM = *(*float64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 72
	D = base.I32_trunc_sat_f64_u(aM)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(D)
	E = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[31]))))
	s = E * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32])))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	if uint32(aj) <= uint32(j) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32]))) = j + F
	ak = *(*int32)(unsafe.Add(a, _consts[34]))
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
		goto e
	}
	if base.F64_ne(r, base.F64_convert_i32_u(e)) != 0 {
		goto e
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
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(ab, base.F64_convert_i32_u(au)) != 0 {
		r = ab
		i = t
		aa = z
		goto l
	}
	O = base.F64_ne(z, float64(0))
k:
	l = Fn1617(m, 8, 0)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c+d)))
	if av != 0 {
		goto u
	}
	aO = *(*float64)(unsafe.Add(a, _consts[64]))
	Q = l * 24
	w = base.I32_trunc_sat_f64_u(aO)
v:
	R = c + Q
	o = R + w
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if az != -1 {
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
	x = Fn1617(m, S, S)
	a = m.M
	aQ = *(*float64)(unsafe.Add(a, _consts[64]))
	T = base.I32_trunc_sat_f64_u(aQ)
	p = R + T
	aB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aB != -1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
z:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = x
	q = l
	goto c
d:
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
	goto d
i:
	am = Fn3716(m, F, 72)
	a = m.M
	d = am
	goto j
n:
	J = -1
	goto o
f:
	aN = *(*float64)(unsafe.Add(a, uint32(b)+160))
	g = aN
	goto a
e:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = r
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	aF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	aH = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	Fn1769(m, b+160, b+48, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto g
	}
	goto f
p:
	if f&4398046511104 != 0 {
		K = b + 160
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	g = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto a
g:
	return 0
q:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(L)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	aI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	Fn3799(m, b+160, d, b+16)
	a = m.M
	z = aa
	goto r
s:
	t = 2147483647
	goto t
u:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	u = Fn1624(m, b, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto g
	}
	P = l * 24
	aP = *(*float64)(unsafe.Add(a, _consts[64]))
	v = base.I32_trunc_sat_f64_u(aP)
	n = c + P + v
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ax != -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = u
B:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = u
	Q = P
	w = v
	goto v
A:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(c+ay*24+v)+16)) = u
	goto B
w:
	aA = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(c+aA*24+w)+16)) = l0
	goto x
y:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(c+aC*24+T)+16)) = x
	goto z
}
func Fn1674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1583(m, b+64, b+48)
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
	bH = *(*int32)(unsafe.Add(a, _consts[65]))
	if bH != 0 {
		goto C
	}
	Fn3718(m)
	a = m.M
	goto l
i:
	return
y:
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	Fn1524(m, b+64, b+32)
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
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[66]))))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[31]))))
	Q = ax * 12
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32])))
	bR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[33])))
	if uint32(bR) <= uint32(x) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32]))) = x + ay
	bS = *(*int32)(unsafe.Add(a, _consts[34]))
	bT = 195
	*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(x)>>4)))) = uint8(bT)
	q = x
	goto g
aa:
	q = aw
	goto g
ab:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bO
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	cr = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(cr) >> 20)
	bP = *(*int32)(unsafe.Add(a, _consts[69]))
	bQ = Fn3688(m, bP, 33562026, i)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = i + 32
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[32]))) = w + av
	bM = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(w)>>4)))) = uint8(au)
	aw = w
	goto t
C:
	bI = 0
	cn = *(*int64)(unsafe.Add(a, _consts[70]))
	co = *(*int64)(unsafe.Add(a, _consts[71]))
	bc = cn + co
	ah = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	cp = *(*int64)(unsafe.Add(a, _consts[73]))
	if cp < 51 {
		aj = ah
		goto ad
	}
	cq = *(*int64)(unsafe.Add(a, _consts[74]))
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
	bh = int64(*(*uint32)(unsafe.Add(a, _consts[67])))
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
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn3737(m, bc)
	a = m.M
ao:
	if uint32(o) < 8193 {
		goto ap
	}
	bJ = Fn3738(m, o, au)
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[66]))))
	bK = Fn3736(m, O)
	a = m.M
	if bK == 0 {
		goto ab
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[31]))))
	P = O * 12
	w = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[32])))
	bL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[33])))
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
	bV = *(*int32)(unsafe.Add(a, _consts[65]))
	if bV != 0 {
		goto aq
	}
	Fn3718(m)
	a = m.M
	goto u
ar:
	q = aB
	goto g
as:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = b2
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	cw = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cw) >> 20)
	b3 = *(*int32)(unsafe.Add(a, _consts[69]))
	b4 = Fn3688(m, b3, 33562026, j)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = j + 32
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[32]))) = y + aA
	b0 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(y)>>4)))) = uint8(az)
	aB = y
	goto v
aq:
	bW = 0
	cs = *(*int64)(unsafe.Add(a, _consts[70]))
	ct = *(*int64)(unsafe.Add(a, _consts[71]))
	bl = cs + ct
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	cu = *(*int64)(unsafe.Add(a, _consts[73]))
	if cu < 51 {
		am = ak
		goto au
	}
	cv = *(*int64)(unsafe.Add(a, _consts[74]))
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
	bq = int64(*(*uint32)(unsafe.Add(a, _consts[67])))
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
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn3737(m, bl)
	a = m.M
aF:
	if uint32(p) < 8193 {
		goto aG
	}
	bX = Fn3738(m, p, az)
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
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[66]))))
	bY = Fn3736(m, R)
	a = m.M
	if bY == 0 {
		goto as
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[31]))))
	S = R * 12
	y = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[32])))
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[33])))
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
	b7 = Fn3703(m, J)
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
	b8 = Fn3703(m, e)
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
	cb = Fn3703(m, L)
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
	cc = Fn3703(m, f)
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
func Fn1675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bC = *(*int32)(unsafe.Add(a, _consts[65]))
	if bC != 0 {
		goto B
	}
	Fn3718(m)
	a = m.M
	goto j
y:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	Fn1516(m, b+64, b+48)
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
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[66]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[31]))))
	Q = au * 12
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32])))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[33])))
	if uint32(bM) <= uint32(x) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32]))) = x + av
	bN = *(*int32)(unsafe.Add(a, _consts[34]))
	bO = 195
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(x)>>4)))) = uint8(bO)
	r = x
	goto e
L:
	r = at
	goto e
M:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bJ
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	cp = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(cp) >> 20)
	bK = *(*int32)(unsafe.Add(a, _consts[69]))
	bL = Fn3688(m, bK, 33562026, i)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = i + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[32]))) = w + as
	bH = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(w)>>4)))) = uint8(ar)
	at = w
	goto n
B:
	bD = 0
	cl = *(*int64)(unsafe.Add(a, _consts[70]))
	cm = *(*int64)(unsafe.Add(a, _consts[71]))
	bb = cl + cm
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	cn = *(*int64)(unsafe.Add(a, _consts[73]))
	if cn < 51 {
		ak = ai
		goto O
	}
	co = *(*int64)(unsafe.Add(a, _consts[74]))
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
	bg = int64(*(*uint32)(unsafe.Add(a, _consts[67])))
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
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn3737(m, bb)
	a = m.M
Z:
	if uint32(p) < 8193 {
		goto aa
	}
	bE = Fn3738(m, p, ar)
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[66]))))
	bF = Fn3736(m, O)
	a = m.M
	if bF == 0 {
		goto M
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[31]))))
	P = O * 12
	w = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[32])))
	bG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[33])))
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
	bQ = *(*int32)(unsafe.Add(a, _consts[65]))
	if bQ != 0 {
		goto ab
	}
	Fn3718(m)
	a = m.M
	goto o
ac:
	r = ay
	goto e
ad:
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = bX
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	cu = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cu) >> 20)
	bY = *(*int32)(unsafe.Add(a, _consts[69]))
	bZ = Fn3688(m, bY, 33562026, j)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = j + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[32]))) = y + ax
	bV = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(bV+int32(uint32(y)>>4)))) = uint8(aw)
	ay = y
	goto p
ab:
	bR = 0
	cq = *(*int64)(unsafe.Add(a, _consts[70]))
	cr = *(*int64)(unsafe.Add(a, _consts[71]))
	bk = cq + cr
	al = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	cs = *(*int64)(unsafe.Add(a, _consts[73]))
	if cs < 51 {
		an = al
		goto af
	}
	ct = *(*int64)(unsafe.Add(a, _consts[74]))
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
	bp = int64(*(*uint32)(unsafe.Add(a, _consts[67])))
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
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn3737(m, bk)
	a = m.M
aq:
	if uint32(q) < 8193 {
		goto ar
	}
	bS = Fn3738(m, q, aw)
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
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[66]))))
	bT = Fn3736(m, R)
	a = m.M
	if bT == 0 {
		goto ad
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[31]))))
	S = R * 12
	y = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[32])))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[33])))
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
	Fn1524(m, b+64, b+32)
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
	b4 = Fn3703(m, K)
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
	b5 = Fn3703(m, e)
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
	b8 = Fn3703(m, N)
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
	b9 = Fn3703(m, f)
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
func Fn1676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var be, b, bf, bg, bh, bi, G, af, g, ag, ah, bj, h, k, bk, bl int32
	var bm, H, bn, ai, I, s, bo, bp, aj, bq, br, bs, bt, ak, al, J int32
	var t, bu, bv, bw, am, bx, i, l, by, bz, bA, K, bB, an, L, u int32
	var bC, bD, ao, bE, bF, bG, bH, n, ap, N, O, aq, ar, as, at, au int32
	var v, w, P, av, aw, bI, ax, x, bJ, y, z, ay, o, az, aA, p int32
	var Q, bK, R, S, bL, aB, q, aC, aD, aE, j, aF, aG, aH, aI, T int32
	var A, U, V, aJ, bM, bN, aK, aL, aM, aN int32
	var aO, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, aP, bZ, b0, aQ int64
	var W, b1, b2, aR, aS, X, aT, Y, aU, aV, B, aW, aX, aY, b3, b4 int64
	var b5, aZ, Z, b6, b7, a0, a1, aa, a2, ab, a3, a4, C, a5, a6, a7 int64
	var b8, ac, a8, b9, ca, cb int64
	var d, ad, a9, ba, e, bb, ae, bc, D, cc, E, cd, F, c, bd, f float64
	var r float64
	_, _, _, _, _, _ = bl, bq, bt, bz, bE, bH
	be = m.G0
	b = be - 64
	m.G0 = b
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf != 0 {
		goto r
	}
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(l3))) = aO
r:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bO&4294967167 != 67 {
		goto s
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
t:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bU
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh != 1 {
		goto u
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
v:
	d = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_eq(d, d) != 0 {
		goto w
	}
	e = math.Float64frombits(uint64(0x7ff0000000000000))
a:
	bb = *(*float64)(unsafe.Add(a, uint32(l2)))
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aP == 195 {
		bc = bb
		a8 = aP
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	af = G + base.I32_trunc_sat_f64_u(bb)
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = g + 6
	if uint32(ag) < 8193 {
		goto x
	}
	ah = 195
	bj = m.G0
	h = bj - 32
	m.G0 = h
	k = ag
g:
	bk = *(*int32)(unsafe.Add(a, _consts[65]))
	if bk != 0 {
		goto y
	}
	Fn3718(m)
	a = m.M
	goto g
s:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bS
	Fn1516(m, b+48, b+32)
	a = m.M
	bg = m.ExcPending
	if bg == 0 {
		goto t
	}
z:
	return
u:
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bY
	Fn1524(m, b+48, b+16)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto z
	}
	goto v
w:
	ad = float64(0)
	if base.F64_gt(d, ad)|base.F64_lt(d, ad) != 1 {
		e = ad
		goto a
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		e = d
		goto a
	}
	a9 = float64(0)
	ba = base.F64_trunc(d)
	if base.F64_eq(ba, a9) != 0 {
		e = a9
		goto a
	}
	e = ba
	goto a
f:
	v = base.I32_trunc_sat_f64_u(bc)
	D = float64(-1)
	if base.I32_wrap_i64(a8) != 0 {
		goto A
	}
	if v == 0 {
		r = D
		goto b
	}
A:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = base.I32_trunc_sat_f64_u(cc)
	av = *(*int32)(unsafe.Add(a, uint32(w+P)))
	aw = *(*int32)(unsafe.Add(a, uint32(w+v)))
	if aw != -1 {
		q = aw
		goto B
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ca
	E = float64(0)
	bI = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = *(*float64)(unsafe.Add(a, uint32(b)))
	x = ax + base.I32_trunc_sat_f64_u(cd)
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	z = *(*int32)(unsafe.Add(a, uint32(ax+(bJ-y)+-4)))
	if z < bI {
		c = E
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if -1 < ay {
		S = ay
		goto h
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	o = base.I32_wrap_i64(cb)
	if 83 <= o {
		goto C
	}
	p = 1
d:
	Q = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if -1 < Q {
		goto D
	}
	if z < y {
		c = E
		goto c
	}
	F = base.F64_floor(base.F64_div(base.F64_convert_i32_s(z-y), base.F64_convert_i32_u(p)))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto i
	}
	R = base.I32_trunc_sat_f64_s(F)
E:
	if R < 0 {
		c = E
		goto c
	}
	S = R
h:
	c = base.F64_convert_i32_u(S)
c:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto j
	}
	aB = base.I32_trunc_sat_f64_s(c)
F:
	q = aB
B:
	if av < q {
		r = D
		goto b
	}
	aC = av - q
	if base.F64_lt(e, base.F64_convert_i32_s(aC)) == 0 {
		j = aC
		goto k
	}
	bd = float64(0)
	if base.F64_lt(e, bd) != 0 {
		goto G
	}
	f = e
H:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto l
	}
	j = base.I32_trunc_sat_f64_s(f)
k:
	if j < 0 {
		r = D
		goto b
	}
	aF = 2147483647
	if uint32(v) < uint32(aF) {
		goto I
	}
	aG = aF
J:
	aH = 2147483647
	if uint32(P) < uint32(aH) {
		goto K
	}
	aI = aH
L:
	T = j + aI + w + 4
	A = j
M:
	if q < 1 {
		aM = j
		goto N
	}
	U = T
	V = aG + w + 4
	aJ = q
O:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bM != bN {
		goto P
	}
	aK = 1
	aL = aJ + -1
	if aL != 0 {
		U = U + aK
		V = V + aK
		aJ = aL
		goto O
	}
	aM = A
N:
	r = base.F64_convert_i32_u(aM)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 64
	return
e:
	if g < 1 {
		goto m
	}
	ap = 4
	N = af + ap
	O = n + G + ap
	aq = g
Q:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if uint32(ar) <= 255 {
		goto R
	}
	ae = float64(0)
	ac = 0
S:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ac
	*(*float64)(unsafe.Add(a, uint32(l2))) = ae
	bc = ae
	a8 = ac
	goto f
x:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+13)>>3))+uint32(_consts[66]))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[31]))))
	J = ak * 12
	t = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[32])))
	bu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[33])))
	if uint32(bu) <= uint32(t) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[32]))) = t + al
	bv = *(*int32)(unsafe.Add(a, _consts[34]))
	bw = 195
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(t)>>4)))) = uint8(bw)
	n = t
	goto e
U:
	n = aj
	goto e
V:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = br
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	b3 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(b3) >> 20)
	bs = *(*int32)(unsafe.Add(a, _consts[69]))
	bt = Fn3688(m, bs, 33562026, h)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = h + 32
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[32]))) = s + ai
	bp = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(s)>>4)))) = uint8(ah)
	aj = s
	goto n
y:
	bl = 0
	bZ = *(*int64)(unsafe.Add(a, _consts[70]))
	b0 = *(*int64)(unsafe.Add(a, _consts[71]))
	aQ = bZ + b0
	W = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	b1 = *(*int64)(unsafe.Add(a, _consts[73]))
	if b1 < 51 {
		Y = W
		goto X
	}
	b2 = *(*int64)(unsafe.Add(a, _consts[74]))
	aR = b2 << 1
	aS = 134217728
	if aR < aS {
		goto Y
	}
	X = aS
Z:
	if W < X {
		goto aa
	}
	aT = W
ab:
	Y = aT
X:
	aU = 134217728
	aV = int64(*(*uint32)(unsafe.Add(a, _consts[67])))
	if uint64(aV) < uint64(aU) {
		goto ac
	}
	B = 0
ad:
	aW = 1048576
	if uint64(aW) < uint64(B) {
		goto ae
	}
	aX = aW
af:
	if uint64(B) < uint64(Y) {
		goto ag
	}
	aY = Y
ah:
	if aQ < aY {
		goto ai
	}
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn3737(m, aQ)
	a = m.M
ai:
	if uint32(k) < 8193 {
		goto aj
	}
	bm = Fn3738(m, k, ah)
	a = m.M
	aj = bm
	goto n
Y:
	X = aR
	goto Z
aa:
	aT = X
	goto ab
ac:
	B = int64(uint64(aU-aV) >> 2)
	goto ad
ae:
	aX = B
	goto af
ag:
	aY = aX
	goto ah
aj:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[66]))))
	bn = Fn3736(m, H)
	a = m.M
	if bn == 0 {
		goto V
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[31]))))
	I = H * 12
	s = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[32])))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[33])))
	if uint32(bo) <= uint32(s) {
		k = ai
		goto g
	}
	goto W
T:
	am = 195
	bx = m.G0
	i = bx - 32
	m.G0 = i
	l = al
o:
	by = *(*int32)(unsafe.Add(a, _consts[65]))
	if by != 0 {
		goto ak
	}
	Fn3718(m)
	a = m.M
	goto o
al:
	n = ao
	goto e
am:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bF
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	b8 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(b8) >> 20)
	bG = *(*int32)(unsafe.Add(a, _consts[69]))
	bH = Fn3688(m, bG, 33562026, i)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = i + 32
	goto al
an:
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[32]))) = u + an
	bD = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(bD+int32(uint32(u)>>4)))) = uint8(am)
	ao = u
	goto p
ak:
	bz = 0
	b4 = *(*int64)(unsafe.Add(a, _consts[70]))
	b5 = *(*int64)(unsafe.Add(a, _consts[71]))
	aZ = b4 + b5
	Z = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	b6 = *(*int64)(unsafe.Add(a, _consts[73]))
	if b6 < 51 {
		ab = Z
		goto ao
	}
	b7 = *(*int64)(unsafe.Add(a, _consts[74]))
	a0 = b7 << 1
	a1 = 134217728
	if a0 < a1 {
		goto ap
	}
	aa = a1
aq:
	if Z < aa {
		goto ar
	}
	a2 = Z
as:
	ab = a2
ao:
	a3 = 134217728
	a4 = int64(*(*uint32)(unsafe.Add(a, _consts[67])))
	if uint64(a4) < uint64(a3) {
		goto at
	}
	C = 0
au:
	a5 = 1048576
	if uint64(a5) < uint64(C) {
		goto av
	}
	a6 = a5
aw:
	if uint64(C) < uint64(ab) {
		goto ax
	}
	a7 = ab
ay:
	if aZ < a7 {
		goto az
	}
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn3737(m, aZ)
	a = m.M
az:
	if uint32(l) < 8193 {
		goto aA
	}
	bA = Fn3738(m, l, am)
	a = m.M
	ao = bA
	goto p
ap:
	aa = a0
	goto aq
ar:
	a2 = aa
	goto as
at:
	C = int64(uint64(a3-a4) >> 2)
	goto au
av:
	a6 = C
	goto aw
ax:
	a7 = a6
	goto ay
aA:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[66]))))
	bB = Fn3736(m, K)
	a = m.M
	if bB == 0 {
		goto am
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[31]))))
	L = K * 12
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[32])))
	bC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[33])))
	if uint32(bC) <= uint32(u) {
		l = an
		goto o
	}
	goto an
m:
	at = 0
	if at < g {
		goto aB
	}
	au = at
aC:
	*(*int32)(unsafe.Add(a, uint32(G+n))) = au
	ae = base.F64_convert_i32_u(n)
	ac = 195
	goto S
R:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ar)
	as = aq + -1
	if as != 0 {
		N = N + 2
		O = O + 1
		aq = as
		goto Q
	}
	goto m
aB:
	au = g
	goto aC
C:
	if !(85 <= uint32(o)) {
		p = 2
		goto d
	}
	if !(87 <= uint32(o)) {
		p = 4
		goto d
	}
	if o == 90 {
		goto aD
	}
	az = 8
aE:
	if o == 89 {
		goto aF
	}
	aA = az
aG:
	p = aA
	goto d
aD:
	az = 4
	goto aE
aF:
	aA = 2
	goto aG
i:
	bK = Fn3703(m, F)
	a = m.M
	R = bK
	goto E
D:
	if Q*p+y <= z {
		S = Q
		goto h
	}
	c = E
	goto c
j:
	bL = Fn3703(m, c)
	a = m.M
	aB = bL
	goto F
l:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aH
	}
	aD = 2147483647
aI:
	if base.F64_ne(f, f) != 0 {
		goto aJ
	}
	aE = aD
aK:
	j = aE
	goto k
G:
	f = bd
	goto H
aH:
	aD = -2147483648
	goto aI
aJ:
	aE = 0
	goto aK
I:
	aG = v
	goto J
K:
	aI = P
	goto L
q:
	r = D
	goto b
P:
	aN = -1
	if 0 < A {
		T = T + aN
		A = A + aN
		goto M
	}
	goto q
	goto q
}
func Fn1719(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bP = *(*int32)(unsafe.Add(a, _consts[65]))
	if bP != 0 {
		goto o
	}
	Fn3718(m)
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
	ce = *(*int32)(unsafe.Add(a, _consts[65]))
	if ce != 0 {
		goto q
	}
	Fn3718(m)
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
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+11)>>3))+uint32(_consts[66]))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[31]))))
	Q = aB * 12
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32])))
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[33])))
	if uint32(bZ) <= uint32(v) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32]))) = v + aC
	b0 = *(*int32)(unsafe.Add(a, _consts[34]))
	b1 = 195
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(v)>>4)))) = uint8(b1)
	x = v
	goto c
u:
	x = aA
	goto c
v:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bW
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	cQ = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(cQ) >> 20)
	bX = *(*int32)(unsafe.Add(a, _consts[69]))
	bY = Fn3688(m, bX, 33562026, f)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = f + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[32]))) = u + az
	bU = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(bU+int32(uint32(u)>>4)))) = uint8(ay)
	aA = u
	goto h
o:
	bQ = 0
	cM = *(*int64)(unsafe.Add(a, _consts[70]))
	cN = *(*int64)(unsafe.Add(a, _consts[71]))
	bd = cM + cN
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	cO = *(*int64)(unsafe.Add(a, _consts[73]))
	if cO < 51 {
		am = ak
		goto x
	}
	cP = *(*int64)(unsafe.Add(a, _consts[74]))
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
	bi = int64(*(*uint32)(unsafe.Add(a, _consts[67])))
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
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn3737(m, bd)
	a = m.M
I:
	if uint32(k) < 8193 {
		goto J
	}
	bR = Fn3738(m, k, ay)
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[66]))))
	bS = Fn3736(m, O)
	a = m.M
	if bS == 0 {
		goto v
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[31]))))
	P = O * 12
	u = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[32])))
	bT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[33])))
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
	b3 = *(*int32)(unsafe.Add(a, _consts[65]))
	if b3 != 0 {
		goto K
	}
	Fn3718(m)
	a = m.M
	goto i
L:
	x = aF
	goto c
M:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = ca
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	cV = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(cV) >> 20)
	cb = *(*int32)(unsafe.Add(a, _consts[69]))
	cc = Fn3688(m, cb, 33562026, g)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = g + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[32]))) = w + aE
	b8 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(w)>>4)))) = uint8(aD)
	aF = w
	goto j
K:
	b4 = 0
	cR = *(*int64)(unsafe.Add(a, _consts[70]))
	cS = *(*int64)(unsafe.Add(a, _consts[71]))
	bm = cR + cS
	an = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	cT = *(*int64)(unsafe.Add(a, _consts[73]))
	if cT < 51 {
		ap = an
		goto O
	}
	cU = *(*int64)(unsafe.Add(a, _consts[74]))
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
	br = int64(*(*uint32)(unsafe.Add(a, _consts[67])))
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
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn3737(m, bm)
	a = m.M
Z:
	if uint32(l) < 8193 {
		goto aa
	}
	b5 = Fn3738(m, l, aD)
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
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[66]))))
	b6 = Fn3736(m, R)
	a = m.M
	if b6 == 0 {
		goto M
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[31]))))
	S = R * 12
	w = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[32])))
	b7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[33])))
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
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI+11)>>3))+uint32(_consts[66]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[31]))))
	V = aN * 12
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[32])))
	co = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[33])))
	if uint32(co) <= uint32(z) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[32]))) = z + aO
	cp = *(*int32)(unsafe.Add(a, _consts[34]))
	cq = 67
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(z)>>4)))) = uint8(cq)
	d = z
	goto d
ak:
	d = aM
	goto d
al:
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = cl
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	c0 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(c0) >> 20)
	cm = *(*int32)(unsafe.Add(a, _consts[69]))
	cn = Fn3688(m, cm, 33562026, h)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = h + 32
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[32]))) = y + aL
	cj = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(cj+int32(uint32(y)>>4)))) = uint8(aK)
	aM = y
	goto k
q:
	cf = 0
	cW = *(*int64)(unsafe.Add(a, _consts[70]))
	cX = *(*int64)(unsafe.Add(a, _consts[71]))
	bv = cW + cX
	aq = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	cY = *(*int64)(unsafe.Add(a, _consts[73]))
	if cY < 51 {
		as = aq
		goto an
	}
	cZ = *(*int64)(unsafe.Add(a, _consts[74]))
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
	bA = int64(*(*uint32)(unsafe.Add(a, _consts[67])))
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
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn3737(m, bv)
	a = m.M
ay:
	if uint32(n) < 8193 {
		goto az
	}
	cg = Fn3738(m, n, aK)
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
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[66]))))
	ch = Fn3736(m, T)
	a = m.M
	if ch == 0 {
		goto al
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[31]))))
	U = T * 12
	y = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[32])))
	ci = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[33])))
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
	cs = *(*int32)(unsafe.Add(a, _consts[65]))
	if cs != 0 {
		goto aA
	}
	Fn3718(m)
	a = m.M
	goto l
aB:
	d = aR
	goto d
aC:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cz
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	c5 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(c5) >> 20)
	cA = *(*int32)(unsafe.Add(a, _consts[69]))
	cB = Fn3688(m, cA, 33562026, i)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = i + 32
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[32]))) = A + aQ
	cx = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(A)>>4)))) = uint8(aP)
	aR = A
	goto m
aA:
	ct = 0
	c1 = *(*int64)(unsafe.Add(a, _consts[70]))
	c2 = *(*int64)(unsafe.Add(a, _consts[71]))
	bE = c1 + c2
	at = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	c3 = *(*int64)(unsafe.Add(a, _consts[73]))
	if c3 < 51 {
		av = at
		goto aE
	}
	c4 = *(*int64)(unsafe.Add(a, _consts[74]))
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
	bJ = int64(*(*uint32)(unsafe.Add(a, _consts[67])))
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
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn3737(m, bE)
	a = m.M
aP:
	if uint32(o) < 8193 {
		goto aQ
	}
	cu = Fn3738(m, o, aP)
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
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[66]))))
	cv = Fn3736(m, W)
	a = m.M
	if cv == 0 {
		goto aC
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[31]))))
	X = W * 12
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[32])))
	cw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[33])))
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
func Fn1722(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1721(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1919(m, b+240, b+192, b+176, b+160)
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
	n = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	Fn1775(m, b+320, b+144, b+128)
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
	Fn1789(m, b+272, b+96, b+80)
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
	p = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	Fn1787(m, b+256, b+32, b+16, 1512546099)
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
	Fn3714(m, 42, 4816)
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
	Fn1516(m, b+320, b+112)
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
	Fn1721(m, b+336, b)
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
	r = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	Fn1787(m, b+256, b+64, b+48, -1892672149)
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
func Fn1747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, B, C, g, D, E, h, i, j, F, G, H, I int32
	var k, l, J, K, L, N, n, o, p, q, O, P, Q, R, S, T int64
	var U, V, W, X, r, s, t, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai int64
	var aj, ak, d, f, u, v, e, w, x, c, al, am float64
	y = m.G0
	b = y - 336
	m.G0 = b
	k = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	Fn1769(m, b+304, b+192, b+176)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if A != 1 {
		goto f
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+304))
	d = aj
g:
	f = float64(0)
	if base.F64_gt(d, f)|base.F64_lt(d, f) != 1 {
		c = f
		goto b
	}
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		e = d
		goto h
	}
	u = float64(0)
	v = base.F64_trunc(d)
	if base.F64_eq(v, u) != 0 {
		c = u
		goto b
	}
	e = v
h:
	w = float64(0)
	if base.F64_le(e, w) != 0 {
		c = w
		goto b
	}
	x = float64(9.007199254740991e+15)
	if base.F64_gt(e, x) != 0 {
		c = x
		goto b
	}
	c = e
b:
	if l4&33 == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	C = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(al))))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = c
	if base.F64_gt(c, base.F64_convert_i32_s(D)) == C {
		goto j
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	o = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn1774(m, b+320, b+64, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	switch l3 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 336
	return
a:
	return
f:
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	Fn1524(m, b+320, b+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+320))
	d = ak
	goto g
d:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto c
i:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn1613(m, b+240, b+16, b, l3, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	goto d
j:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	j = base.I32_trunc_sat_f64_s(c)
m:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn1613(m, b+240, b+144, b+128, l3, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	r = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(am))+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(G)
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn1774(m, b+240, b+112, b+96, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto n
	}
	h = 2147483647
o:
	if base.F64_ne(c, c) != 0 {
		goto p
	}
	i = h
q:
	j = i
	goto m
n:
	h = -2147483648
	goto o
p:
	i = 0
	goto q
}
func Fn1756(m *base.Module) int32 {
	a := m.M
	var H, I, b, c, g, J, p, K, L, q, N, i, r, h, s, O int32
	var P, t, Q, R, S, T, j, U, V, W, X, Y, Z, u, aa, ab int32
	var ac, ad, ae, af, d, k, ag, ah, l, n, ai, aj, ak, al, am, an int32
	var o, v, e, f, w, ao int32
	var x, y, z, A, ap, aq, ar, as, at, au, av, aw, ax float64
	var B, C, D, E, F, G int64
	_, _, _, _, _, _, _, _, _ = H, J, L, U, X, aa, ad, ai, al
	H = 0
	I = m.G0
	b = I - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[75]))
	g = *(*int32)(unsafe.Add(a, _consts[76]))
	if g <= c {
		d = -1
		goto c
	}
	x = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(x, float64(0)) != 0 {
		goto e
	}
	J = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*float64)(unsafe.Add(a, _consts[80]))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(y)+c<<1)+4)))
	i = K
	r = p
	A = y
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
d:
	as = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(as, float64(0)) != 0 {
		goto j
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*float64)(unsafe.Add(a, _consts[80]))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab+base.I32_trunc_sat_f64_u(at)+c<<1)+4)))
	d = ac
c:
	k = 1
	*(*int32)(unsafe.Add(a, _consts[77])) = k
	if d&-1024 != 55296 {
		e = d
		f = k
		goto a
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[78]))
	if ah&144 == ag {
		e = d
		f = k
		goto a
	}
	l = 1
	n = c + l
	if g <= n {
		e = d
		f = l
		goto a
	}
	av = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(av, float64(0)) != 0 {
		goto k
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, _consts[80]))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj+base.I32_trunc_sat_f64_u(aw)+n<<1)+4)))
	o = ak
l:
	if o&64512 != 56320 {
		e = d
		f = l
		goto a
	}
	v = 2
	*(*int32)(unsafe.Add(a, _consts[77])) = v
	e = d<<10 + o + -56613888
	f = v
a:
	*(*int32)(unsafe.Add(a, _consts[75])) = f + c
	w = e
m:
	m.G0 = b + 96
	return w
n:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = 4679731494535561216
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	Fn1728(m, c, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, _consts[80]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(z)+c)+4)))
	i = N
	r = q
	A = z
	goto f
g:
	j = c + 1
	if g <= j {
		goto d
	}
	ap = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(ap, float64(0)) != 0 {
		goto o
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*float64)(unsafe.Add(a, _consts[80]))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V+base.I32_trunc_sat_f64_u(aq)+j<<1)+4)))
	u = W
p:
	if u == i {
		goto n
	}
	goto d
h:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = 4679728745756491776
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	Fn1728(m, c, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	h = c + 1
	*(*int32)(unsafe.Add(a, _consts[75])) = h
	if g <= h {
		goto q
	}
	s = r + base.I32_trunc_sat_f64_u(A)
	if base.F64_eq(x, float64(0)) != 0 {
		goto r
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(s+h<<1)+4)))
	t = O
s:
	switch t&65535 + -68 {
	case 0, 12, 15, 19, 32, 44, 45, 47, 51:
		goto t
	default:
	}
q:
	*(*int32)(unsafe.Add(a, _consts[75])) = c
	R = Fn1755(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	w = R
	goto m
r:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s+h)+4)))
	t = P
	goto s
t:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = 4679725447221608448
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn1728(m, c, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
o:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*float64)(unsafe.Add(a, _consts[80]))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(ar)+j)+4)))
	u = Z
	goto p
j:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, _consts[80]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+base.I32_trunc_sat_f64_u(au)+c)+4)))
	d = af
	goto c
k:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, _consts[80]))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+base.I32_trunc_sat_f64_u(ax)+n)+4)))
	o = an
	goto l
}
func Fn1771(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	N = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn1775(m, b+112, b+64, b+48)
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
	Fn1888(m, l0, b+16, b)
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
	Fn1782(m, b+128, b+80)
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
	Fn1516(m, b+112, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn1853(m *base.Module) int32 {
	b := m.M
	var J, a, h, K, i, j, k, f, d, L, N, O, c, g, l, n int32
	var o, P, Q, R, S, T, U, V, W, X, Y, p int32
	var q, r, s, t, u, e, Z, v, w, x, y, aa, ab, z, A, B int64
	var C, ac, ad, D, E, ae, af, ag, ah, F, G, ai, aj, ak, al, H int64
	var I, am, an, ao, ap int64
	_ = U
	J = m.G0
	a = J - 512
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, _consts[81]))
	if h != 0 {
		p = h
		goto b
	}
	K = *(*int32)(unsafe.Add(b, _consts[0]))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[82])))
	j = 7
	k = int32(*(*uint16)(unsafe.Add(b, uint32(i<<1)+uint32(_consts[31]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[32])))
	L = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[33])))
	if uint32(L) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[32]))) = d + k
	N = *(*int32)(unsafe.Add(b, _consts[34]))
	*(*uint8)(unsafe.Add(b, uint32(N+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	g = K + c
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 281474977169408
	l = c + 16
	n = 2147483647
	if uint32(l) < uint32(n) {
		goto e
	}
	o = n
f:
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(b, _consts[81])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(c)
	q = 4678502240535707648
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = q
	r = 4680245516221546496
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = r
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = u
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = u
	Z = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = e
	Fn1824(m, a+432, a+288, a+272, a+256, a+240, 3)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = w
	x = 4680246065977360384
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = y
	aa = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ab
	Fn1821(m, a+432, a+224, a+208, a+192, 10)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = 4658639562979934208
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = A
	B = 4680246615733174272
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	ac = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ad
	Fn1821(m, a+432, a+176, a+160, a+144, 10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	D = 4680244966465732608
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = E
	ae = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = af
	ag = *(*int64)(unsafe.Add(b, _consts[83]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ag
	ah = *(*int64)(unsafe.Add(b, _consts[84]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ah
	Fn1821(m, a+432, a+128, a+112, a+96, 2)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = 4635329916471083008
	T = *(*int32)(unsafe.Add(b, _consts[85]))
	if T != 0 {
		goto g
	}
	U = Fn1852(m)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = F
	G = 4679809559861133312
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = G
	ai = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = F
	Fn1821(m, a+432, a+80, a+64, a+48, 10)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	H = 4676843077489393664
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = I
	*(*int64)(unsafe.Add(b, uint32(a))) = H
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = I
	am = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = an
	ao = *(*int64)(unsafe.Add(b, _consts[86]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ao
	ap = *(*int64)(unsafe.Add(b, _consts[87]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ap
	Fn1821(m, a+432, a+32, a+16, a, 2)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, _consts[81]))
	p = Y
b:
	m.G0 = a + 512
	return p
c:
	O = Fn3716(m, k, j)
	b = m.M
	c = O
	goto d
e:
	o = l
	goto f
a:
	return 0
}
func Fn1909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, u, v, X, Y, w, x, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, f, y, z, g, A, B, C, D, e int64
	var E, F, G, H, ap, aq, I, J, ar, as, K, at, au int64
	var av, b, aw, ax, ay, az, aA, aB, L, N, O, P, p, l, aC, aD int32
	var aE, q, h, Q, aF, aG, n, i, aH, r, R, S, s, T, j, aI int32
	var c, aJ, o, aK, U, V, t, aL, aM, aN, W, aO, aP, aQ, k int32
	var aR, aS, aT float64
	d = 0
	av = m.G0
	b = av - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aw != 32 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 6 {
		goto j
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l2))) = u
j:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay == 6 {
		goto k
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l3))) = v
k:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Fn1572(m, b+272, b+160)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if aA != 6 {
		goto d
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(aR) != 73768 {
		goto d
	}
	aB = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	O = 32
	P = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[31]))))
	p = N * 12
	l = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	if uint32(aC) <= uint32(l) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32]))) = l + P
	aD = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(l)>>4)))) = uint8(O)
	q = l
m:
	h = L + q
	w = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = w
	x = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(h))) = x
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = w
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+34)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 32
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(q)
	n = aB
	i = L
n:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	aH = 0
	r = Fn1902(m, b+128, b+112, aH)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	R = 96
	S = 1
	s = Fn1902(m, b+R, b+80, S)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(i+r)+33)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(i+s)+33)) = uint8(n)
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	T = b + 208
	j = b + 64
	aI = m.G0
	c = aI - R
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*float64)(unsafe.Add(a, uint32(j)))
	o = aJ + base.I32_trunc_sat_f64_u(aS)
	*(*uint8)(unsafe.Add(a, uint32(o)+34)) = uint8(S)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	switch aK {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	g = *(*int64)(unsafe.Add(a, uint32(o)))
	if 18444492273895866367 < uint64(g) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = g
e:
	A = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	Fn2063(m, c+64, s, c)
	a = m.M
f:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(T))) = C
	m.G0 = c + 96
	if n == 0 {
		k = b + 256
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch V + -67 {
	case 0:
		goto g
	case 1, 2, 3, 4:
		goto r
	case 5:
		goto s
	default:
	}
	if V == 195 {
		goto g
	}
r:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn1769(m, b+240, b+16, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	k = b + 240
c:
	at = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	m.G0 = b + 288
	return
g:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	ar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	Fn1689(m, b+240, b+48, b+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	k = b + 240
	goto c
i:
	Fn3714(m, 42, 47376)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	Fn1816(m, b+256, b+144)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	n = 1
	i = aG
	goto n
l:
	aE = Fn3716(m, P, O)
	a = m.M
	q = aE
	goto m
p:
	f = *(*int64)(unsafe.Add(a, uint32(o)))
	if 18444492273895866367 < uint64(f) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = f
h:
	y = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = y
	Fn2063(m, c+64, r, c+48)
	a = m.M
	goto f
o:
	al = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = am
	U = c + 80
	Fn2171(m, U, c+32, r)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao
	Fn2061(m, U, c+16, s)
	a = m.M
	goto f
t:
	if f&4398046511104 != 0 {
		Fn3695(m, c+64, f)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
q:
	if g&4398046511104 != 0 {
		Fn3695(m, c+64, g)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
s:
	aT = *(*float64)(unsafe.Add(a, uint32(b)+256))
	t = i + base.I32_trunc_sat_f64_u(aT)
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if aL == 0 {
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aM != 0 {
		goto v
	}
u:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
b:
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	k = b + 240
	goto c
v:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+aN)))
	if e == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		W = b + 208
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
}
func Fn2229(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bB, b, ar, bC, bD, bE, d, bF, I, e, as, at, au, bG, f, k int32
	var bH, bI, bJ, J, bK, av, K, r, bL, bM, aw, bN, bO, bP, bQ, ax int32
	var ay, L, s, bR, bS, bT, az, bU, g, l, bV, bW, bX, N, bY, aA int32
	var O, t, bZ, b0, aB, b1, b2, b3, b4, h, aC, aD, P, Q, u, v int32
	var w, b5, aE, b6, aF, b7, b8, R, S, aG, T, U, aH, b9, aI, n int32
	var o, aJ, x, aK, aL, V, y, c, aM, W, X, z, aN, aO, ca, i int32
	var p, cb, cc, cd, Y, ce, aP, Z, A, cf, cg, aQ, ch, ci, cj, ck int32
	var aR, aS, aa, B, cl, cm, cn, aT, co, j, q, cp, cq, cr, ab, cs int32
	var aU, ac, C, ct, cu, aV, cv, cw, cx, cy, D, aW, aX, aY, aZ, ad int32
	var cz int32
	var cA, cB, a0, ae float64
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, a1, af, cL, cM, a2, a3, ag int64
	var a4, ah, a5, a6, E, a7, a8, a9, cN, cO, cP, ba, ai, cQ, cR, bb int64
	var bc, aj, bd, ak, be, bf, F, bg, bh, bi, cS, cT, cU, bj, al, cV int64
	var cW, bk, bl, am, bm, an, bn, bo, G, bp, bq, br, cX, cY, cZ, bs int64
	var ao, c0, c1, bt, bu, ap, bv, aq, bw, bx, H, by, bz, bA, c2 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = bI, bN, bQ, bW, b1, b4, cc, ch, ck, cq, cv, cy
	bB = m.G0
	b = bB - 32
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch ar {
	case 0:
		goto q
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto r
	default:
	}
	if ar != 67 {
		goto b
	}
	cA = *(*float64)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = cA
	n = bC
g:
	o = base.I32_trunc_sat_f64_u(ae)
	aJ = n + o
	x = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if x < 1 {
		ad = o
		goto c
	}
	aK = 2147483647
	if uint32(o) < uint32(aK) {
		goto s
	}
	aL = aK
t:
	V = aL + n + 4
	y = 0
u:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if c == 65279 {
		goto a
	}
	if c == 12288 {
		goto a
	}
	if c == 8287 {
		goto a
	}
	if c == 8239 {
		goto a
	}
	if c&65534 == 8232 {
		goto a
	}
	if uint32((c+-8192)&65535) < 11 {
		goto a
	}
	if c == 5760 {
		goto a
	}
	if uint32((c+-9)&65535) < 5 {
		goto a
	}
	if c&65407 != 32 {
		goto v
	}
a:
	aM = y + 1
	if x != aM {
		V = V + 2
		y = aM
		goto u
	}
	W = x
w:
	X = x - W
	z = X << 1
	aN = z + 6
	if uint32(aN) < 8193 {
		goto x
	}
	aO = 67
	ca = m.G0
	i = ca - 32
	m.G0 = i
	p = aN
h:
	cb = *(*int32)(unsafe.Add(a, _consts[65]))
	if cb != 0 {
		goto y
	}
	Fn3718(m)
	a = m.M
	goto h
z:
	Fn3714(m, 42, 56024)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cC&4294967167 != 67 {
		goto A
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cE
B:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = cI
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bF != 195 {
		ae = a0
		n = d
		goto g
	}
	I = base.I32_trunc_sat_f64_u(a0)
	e = *(*int32)(unsafe.Add(a, uint32(d+I)))
	as = e << 1
	at = as + 6
	if uint32(at) < 8193 {
		goto C
	}
	au = 67
	bG = m.G0
	f = bG - 32
	m.G0 = f
	k = at
i:
	bH = *(*int32)(unsafe.Add(a, _consts[65]))
	if bH != 0 {
		goto D
	}
	Fn3718(m)
	a = m.M
	goto i
r:
	cB = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cB) == 0 {
		goto z
	}
	goto b
q:
	Fn3714(m, 42, 56024)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
A:
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cG
	Fn1516(m, b+16, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto d
	}
	goto B
e:
	*(*int32)(unsafe.Add(a, uint32(d+h))) = e
	if e == 0 {
		goto j
	}
	aC = e & 3
	if uint32(e) < 4 {
		S = 0
		goto E
	}
	aD = 0
	P = h
	Q = I
F:
	u = d + P
	v = 4
	w = d + Q
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(w+v))))
	*(*uint16)(unsafe.Add(a, uint32(u+v))) = uint16(b5)
	aE = 6
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(w+5))))
	*(*uint16)(unsafe.Add(a, uint32(u+aE))) = uint16(b6)
	aF = 8
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(w+aE))))
	*(*uint16)(unsafe.Add(a, uint32(u+aF))) = uint16(b7)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(w+7))))
	*(*uint16)(unsafe.Add(a, uint32(u+10))) = uint16(b8)
	R = aD + v
	if e&-4 != R {
		aD = R
		P = P + aF
		Q = Q + v
		goto F
	}
	if aC == 0 {
		goto j
	}
	S = R
E:
	aG = 4
	T = S + I + d + aG
	U = h + S<<1 + d + aG
	aH = aC
G:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(b9)
	aI = aH + -1
	if aI != 0 {
		T = T + 1
		U = U + 2
		aH = aI
		goto G
	}
j:
	ae = base.F64_convert_i32_u(h)
	n = d
	goto g
C:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+13)>>3))+uint32(_consts[66]))))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[31]))))
	L = ax * 12
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[32])))
	bR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[33])))
	if uint32(bR) <= uint32(s) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[32]))) = s + ay
	bS = *(*int32)(unsafe.Add(a, _consts[34]))
	bT = 67
	*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(s)>>4)))) = uint8(bT)
	h = s
	goto e
I:
	h = aw
	goto e
J:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bO
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	cN = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(cN) >> 20)
	bP = *(*int32)(unsafe.Add(a, _consts[69]))
	bQ = Fn3688(m, bP, 33562026, f)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = f + 32
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[32]))) = r + av
	bM = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(r)>>4)))) = uint8(au)
	aw = r
	goto k
D:
	bI = 0
	cJ = *(*int64)(unsafe.Add(a, _consts[70]))
	cK = *(*int64)(unsafe.Add(a, _consts[71]))
	a1 = cJ + cK
	af = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	cL = *(*int64)(unsafe.Add(a, _consts[73]))
	if cL < 51 {
		ah = af
		goto L
	}
	cM = *(*int64)(unsafe.Add(a, _consts[74]))
	a2 = cM << 1
	a3 = 134217728
	if a2 < a3 {
		goto M
	}
	ag = a3
N:
	if af < ag {
		goto O
	}
	a4 = af
P:
	ah = a4
L:
	a5 = 134217728
	a6 = int64(*(*uint32)(unsafe.Add(a, _consts[67])))
	if uint64(a6) < uint64(a5) {
		goto Q
	}
	E = 0
R:
	a7 = 1048576
	if uint64(a7) < uint64(E) {
		goto S
	}
	a8 = a7
T:
	if uint64(E) < uint64(ah) {
		goto U
	}
	a9 = ah
V:
	if a1 < a9 {
		goto W
	}
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn3737(m, a1)
	a = m.M
W:
	if uint32(k) < 8193 {
		goto X
	}
	bJ = Fn3738(m, k, au)
	a = m.M
	aw = bJ
	goto k
M:
	ag = a2
	goto N
O:
	a4 = ag
	goto P
Q:
	E = int64(uint64(a5-a6) >> 2)
	goto R
S:
	a8 = E
	goto T
U:
	a9 = a8
	goto V
X:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[66]))))
	bK = Fn3736(m, J)
	a = m.M
	if bK == 0 {
		goto J
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[31]))))
	K = J * 12
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[32])))
	bL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[33])))
	if uint32(bL) <= uint32(r) {
		k = av
		goto i
	}
	goto K
H:
	az = 67
	bU = m.G0
	g = bU - 32
	m.G0 = g
	l = ay
l:
	bV = *(*int32)(unsafe.Add(a, _consts[65]))
	if bV != 0 {
		goto Y
	}
	Fn3718(m)
	a = m.M
	goto l
Z:
	h = aB
	goto e
aa:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = b2
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	cS = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(cS) >> 20)
	b3 = *(*int32)(unsafe.Add(a, _consts[69]))
	b4 = Fn3688(m, b3, 33562026, g)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = g + 32
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[32]))) = t + aA
	b0 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(t)>>4)))) = uint8(az)
	aB = t
	goto m
Y:
	bW = 0
	cO = *(*int64)(unsafe.Add(a, _consts[70]))
	cP = *(*int64)(unsafe.Add(a, _consts[71]))
	ba = cO + cP
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	cQ = *(*int64)(unsafe.Add(a, _consts[73]))
	if cQ < 51 {
		ak = ai
		goto ac
	}
	cR = *(*int64)(unsafe.Add(a, _consts[74]))
	bb = cR << 1
	bc = 134217728
	if bb < bc {
		goto ad
	}
	aj = bc
ae:
	if ai < aj {
		goto af
	}
	bd = ai
ag:
	ak = bd
ac:
	be = 134217728
	bf = int64(*(*uint32)(unsafe.Add(a, _consts[67])))
	if uint64(bf) < uint64(be) {
		goto ah
	}
	F = 0
ai:
	bg = 1048576
	if uint64(bg) < uint64(F) {
		goto aj
	}
	bh = bg
ak:
	if uint64(F) < uint64(ak) {
		goto al
	}
	bi = ak
am:
	if ba < bi {
		goto an
	}
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn3737(m, ba)
	a = m.M
an:
	if uint32(l) < 8193 {
		goto ao
	}
	bX = Fn3738(m, l, az)
	a = m.M
	aB = bX
	goto m
ad:
	aj = bb
	goto ae
af:
	bd = aj
	goto ag
ah:
	F = int64(uint64(be-bf) >> 2)
	goto ai
aj:
	bh = F
	goto ak
al:
	bi = bh
	goto am
ao:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[66]))))
	bY = Fn3736(m, N)
	a = m.M
	if bY == 0 {
		goto aa
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[31]))))
	O = N * 12
	t = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[32])))
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[33])))
	if uint32(bZ) <= uint32(t) {
		l = aA
		goto l
	}
	goto ab
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ad)
	m.G0 = b + 32
	return
s:
	aL = o
	goto t
v:
	if y == 0 {
		ad = o
		goto c
	}
	W = y
	goto w
f:
	aW = n + D
	if z == 0 {
		goto ap
	}
	aX = 4
	base.MemoryCopy(m, aW+aX, aJ+W<<1+aX, z)
ap:
	aY = 0
	if aY < X {
		goto aq
	}
	aZ = aY
ar:
	*(*int32)(unsafe.Add(a, uint32(aW))) = aZ
	ad = D
	goto c
x:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+13)>>3))+uint32(_consts[66]))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[31]))))
	aa = aR * 12
	B = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[32])))
	cl = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[33])))
	if uint32(cl) <= uint32(B) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[32]))) = B + aS
	cm = *(*int32)(unsafe.Add(a, _consts[34]))
	cn = 67
	*(*uint8)(unsafe.Add(a, uint32(cm+int32(uint32(B)>>4)))) = uint8(cn)
	D = B
	goto f
at:
	D = aQ
	goto f
au:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = ci
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	cX = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(cX) >> 20)
	cj = *(*int32)(unsafe.Add(a, _consts[69]))
	ck = Fn3688(m, cj, 33562026, i)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = i + 32
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[32]))) = A + aP
	cg = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(A)>>4)))) = uint8(aO)
	aQ = A
	goto n
y:
	cc = 0
	cT = *(*int64)(unsafe.Add(a, _consts[70]))
	cU = *(*int64)(unsafe.Add(a, _consts[71]))
	bj = cT + cU
	al = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	cV = *(*int64)(unsafe.Add(a, _consts[73]))
	if cV < 51 {
		an = al
		goto aw
	}
	cW = *(*int64)(unsafe.Add(a, _consts[74]))
	bk = cW << 1
	bl = 134217728
	if bk < bl {
		goto ax
	}
	am = bl
ay:
	if al < am {
		goto az
	}
	bm = al
aA:
	an = bm
aw:
	bn = 134217728
	bo = int64(*(*uint32)(unsafe.Add(a, _consts[67])))
	if uint64(bo) < uint64(bn) {
		goto aB
	}
	G = 0
aC:
	bp = 1048576
	if uint64(bp) < uint64(G) {
		goto aD
	}
	bq = bp
aE:
	if uint64(G) < uint64(an) {
		goto aF
	}
	br = an
aG:
	if bj < br {
		goto aH
	}
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn3737(m, bj)
	a = m.M
aH:
	if uint32(p) < 8193 {
		goto aI
	}
	cd = Fn3738(m, p, aO)
	a = m.M
	aQ = cd
	goto n
ax:
	am = bk
	goto ay
az:
	bm = am
	goto aA
aB:
	G = int64(uint64(bn-bo) >> 2)
	goto aC
aD:
	bq = G
	goto aE
aF:
	br = bq
	goto aG
aI:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[66]))))
	ce = Fn3736(m, Y)
	a = m.M
	if ce == 0 {
		goto au
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[31]))))
	Z = Y * 12
	A = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[32])))
	cf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[33])))
	if uint32(cf) <= uint32(A) {
		p = aP
		goto h
	}
	goto av
as:
	aT = 67
	co = m.G0
	j = co - 32
	m.G0 = j
	q = aS
o:
	cp = *(*int32)(unsafe.Add(a, _consts[65]))
	if cp != 0 {
		goto aJ
	}
	Fn3718(m)
	a = m.M
	goto o
aK:
	D = aV
	goto f
aL:
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cw
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	c2 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(c2) >> 20)
	cx = *(*int32)(unsafe.Add(a, _consts[69]))
	cy = Fn3688(m, cx, 33562026, j)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = j + 32
	goto aK
aM:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[32]))) = C + aU
	cu = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(cu+int32(uint32(C)>>4)))) = uint8(aT)
	aV = C
	goto p
aJ:
	cq = 0
	cY = *(*int64)(unsafe.Add(a, _consts[70]))
	cZ = *(*int64)(unsafe.Add(a, _consts[71]))
	bs = cY + cZ
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	c0 = *(*int64)(unsafe.Add(a, _consts[73]))
	if c0 < 51 {
		aq = ao
		goto aN
	}
	c1 = *(*int64)(unsafe.Add(a, _consts[74]))
	bt = c1 << 1
	bu = 134217728
	if bt < bu {
		goto aO
	}
	ap = bu
aP:
	if ao < ap {
		goto aQ
	}
	bv = ao
aR:
	aq = bv
aN:
	bw = 134217728
	bx = int64(*(*uint32)(unsafe.Add(a, _consts[67])))
	if uint64(bx) < uint64(bw) {
		goto aS
	}
	H = 0
aT:
	by = 1048576
	if uint64(by) < uint64(H) {
		goto aU
	}
	bz = by
aV:
	if uint64(H) < uint64(aq) {
		goto aW
	}
	bA = aq
aX:
	if bs < bA {
		goto aY
	}
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	Fn3737(m, bs)
	a = m.M
aY:
	if uint32(q) < 8193 {
		goto aZ
	}
	cr = Fn3738(m, q, aT)
	a = m.M
	aV = cr
	goto p
aO:
	ap = bt
	goto aP
aQ:
	bv = ap
	goto aR
aS:
	H = int64(uint64(bw-bx) >> 2)
	goto aT
aU:
	bz = H
	goto aV
aW:
	bA = bz
	goto aX
aZ:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[66]))))
	cs = Fn3736(m, ab)
	a = m.M
	if cs == 0 {
		goto aL
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[31]))))
	ac = ab * 12
	C = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[32])))
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[33])))
	if uint32(ct) <= uint32(C) {
		q = aU
		goto o
	}
	goto aM
aq:
	aZ = X
	goto ar
}
func Fn2240(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, g, i int32
	var A, B, o int64
	var k, d, p, q, r, s, l, f, t, u, j, e, v, w, x, y float64
	var n, h, b, c float64
	z = m.G0
	g = z - 32
	m.G0 = g
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(g))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = B
	i = g + 16
	o = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(i))) = o
	k = *(*float64)(unsafe.Add(a, uint32(g)))
	d = base.F64_add(base.F64_floor(base.F64_div(k, float64(3.1556952e+10))), float64(1970))
	p = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(d, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(d, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(d, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(d, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(p, k) == 0 {
		goto g
	}
	f = base.F64_add(d, float64(-1))
b:
	t = float64(400)
	if base.F64_eq(base.F64_sub(f, base.F64_mul(base.F64_floor(base.F64_div(f, t)), t)), float64(0)) != 0 {
		goto h
	}
	u = float64(100)
	if base.F64_eq(base.F64_sub(f, base.F64_mul(base.F64_floor(base.F64_div(f, u)), u)), float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_add(f, base.F64_mul(base.F64_floor(base.F64_mul(f, float64(0.25))), float64(-4))), float64(0)) != 0 {
		goto c
	}
h:
	*(*int64)(unsafe.Add(a, uint32(i))) = 4607182418800017408
c:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_add(base.F64_floor(base.F64_div(j, float64(3.1556952e+10))), float64(1970))
	v = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(e, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(e, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(e, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(e, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(v, j) == 0 {
		goto i
	}
	h = base.F64_add(e, float64(-1))
d:
	b = base.F64_sub(base.F64_floor(base.F64_div(j, float64(8.64e+07))), base.F64_add(base.F64_floor(base.F64_div(base.F64_add(h, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(h, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(h, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(h, float64(-1901)), float64(100))))))
	if base.F64_lt(b, float64(31)) != 0 {
		goto j
	}
	c = *(*float64)(unsafe.Add(a, uint32(g)+16))
	if base.F64_lt(b, base.F64_add(c, float64(59))) != 0 {
		goto k
	}
	if base.F64_lt(b, base.F64_add(c, float64(90))) != 0 {
		goto l
	}
	if base.F64_lt(b, base.F64_add(c, float64(120))) != 0 {
		goto m
	}
	if base.F64_lt(b, base.F64_add(c, float64(151))) != 0 {
		goto n
	}
	if base.F64_lt(b, base.F64_add(c, float64(181))) != 0 {
		goto o
	}
	if base.F64_lt(b, base.F64_add(c, float64(212))) != 0 {
		goto p
	}
	if base.F64_lt(b, base.F64_add(c, float64(243))) != 0 {
		goto q
	}
	if base.F64_lt(b, base.F64_add(c, float64(273))) != 0 {
		goto r
	}
	if base.F64_lt(b, base.F64_add(c, float64(304))) != 0 {
		goto s
	}
	if base.F64_lt(b, base.F64_add(c, float64(334))) == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-303)), c)
a:
	m.G0 = g + 32
	return
g:
	q = float64(366)
	r = float64(400)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, r)), r)), float64(0)) != 0 {
		l = q
		goto e
	}
	s = float64(100)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, s)), s)), float64(0)) != 0 {
		goto u
	}
	if base.F64_eq(base.F64_add(d, base.F64_mul(base.F64_floor(base.F64_mul(d, float64(0.25))), float64(-4))), float64(0)) != 0 {
		l = q
		goto e
	}
u:
	l = float64(365)
e:
	if base.F64_le(base.F64_add(base.F64_mul(l, float64(8.64e+07)), p), k) == 0 {
		f = d
		goto b
	}
	f = base.F64_add(d, float64(1))
	goto b
i:
	w = float64(366)
	x = float64(400)
	if base.F64_eq(base.F64_sub(e, base.F64_mul(base.F64_floor(base.F64_div(e, x)), x)), float64(0)) != 0 {
		n = w
		goto f
	}
	y = float64(100)
	if base.F64_eq(base.F64_sub(e, base.F64_mul(base.F64_floor(base.F64_div(e, y)), y)), float64(0)) != 0 {
		goto v
	}
	if base.F64_eq(base.F64_add(e, base.F64_mul(base.F64_floor(base.F64_mul(e, float64(0.25))), float64(-4))), float64(0)) != 0 {
		n = w
		goto f
	}
v:
	n = float64(365)
f:
	if base.F64_le(base.F64_add(base.F64_mul(n, float64(8.64e+07)), v), j) == 0 {
		h = e
		goto d
	}
	h = base.F64_add(e, float64(1))
	goto d
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-333)), c)
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-272)), c)
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-242)), c)
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-211)), c)
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-180)), c)
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-150)), c)
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-119)), c)
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-89)), c)
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-58)), c)
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(b, float64(-30))
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(b, float64(1))
	goto a
}
func Fn2243(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, g, i int32
	var j, b, o, p, q, r, k, h, l, c, s, t, u, v, n, f float64
	var w, x, d, e float64
	var A, B, y int64
	z = m.G0
	g = z - 32
	m.G0 = g
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.F64_add(base.F64_floor(base.F64_div(j, float64(3.1556952e+10))), float64(1970))
	o = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(b, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(b, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(b, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(b, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(o, j) == 0 {
		goto g
	}
	h = base.F64_add(b, float64(-1))
b:
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(g))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = B
	i = g + 16
	y = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(i))) = y
	l = *(*float64)(unsafe.Add(a, uint32(g)))
	c = base.F64_add(base.F64_floor(base.F64_div(l, float64(3.1556952e+10))), float64(1970))
	s = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(c, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(c, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(c, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(c, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(s, l) == 0 {
		goto h
	}
	f = base.F64_add(c, float64(-1))
c:
	w = float64(400)
	if base.F64_eq(base.F64_sub(f, base.F64_mul(base.F64_floor(base.F64_div(f, w)), w)), float64(0)) != 0 {
		goto i
	}
	x = float64(100)
	if base.F64_eq(base.F64_sub(f, base.F64_mul(base.F64_floor(base.F64_div(f, x)), x)), float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(base.F64_add(f, base.F64_mul(base.F64_floor(base.F64_mul(f, float64(0.25))), float64(-4))), float64(0)) != 0 {
		goto d
	}
i:
	*(*int64)(unsafe.Add(a, uint32(i))) = 4607182418800017408
d:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1
	d = base.F64_sub(base.F64_floor(base.F64_div(j, float64(8.64e+07))), base.F64_add(base.F64_floor(base.F64_div(base.F64_add(h, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(h, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(h, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(h, float64(-1901)), float64(100))))))
	if base.F64_lt(d, float64(31)) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = g + 32
	return
g:
	p = float64(366)
	q = float64(400)
	if base.F64_eq(base.F64_sub(b, base.F64_mul(base.F64_floor(base.F64_div(b, q)), q)), float64(0)) != 0 {
		k = p
		goto e
	}
	r = float64(100)
	if base.F64_eq(base.F64_sub(b, base.F64_mul(base.F64_floor(base.F64_div(b, r)), r)), float64(0)) != 0 {
		goto k
	}
	if base.F64_eq(base.F64_add(b, base.F64_mul(base.F64_floor(base.F64_mul(b, float64(0.25))), float64(-4))), float64(0)) != 0 {
		k = p
		goto e
	}
k:
	k = float64(365)
e:
	if base.F64_le(base.F64_add(base.F64_mul(k, float64(8.64e+07)), o), j) == 0 {
		h = b
		goto b
	}
	h = base.F64_add(b, float64(1))
	goto b
h:
	t = float64(366)
	u = float64(400)
	if base.F64_eq(base.F64_sub(c, base.F64_mul(base.F64_floor(base.F64_div(c, u)), u)), float64(0)) != 0 {
		n = t
		goto f
	}
	v = float64(100)
	if base.F64_eq(base.F64_sub(c, base.F64_mul(base.F64_floor(base.F64_div(c, v)), v)), float64(0)) != 0 {
		goto l
	}
	if base.F64_eq(base.F64_add(c, base.F64_mul(base.F64_floor(base.F64_mul(c, float64(0.25))), float64(-4))), float64(0)) != 0 {
		n = t
		goto f
	}
l:
	n = float64(365)
f:
	if base.F64_le(base.F64_add(base.F64_mul(n, float64(8.64e+07)), s), l) == 0 {
		f = c
		goto c
	}
	f = base.F64_add(c, float64(1))
	goto c
j:
	e = *(*float64)(unsafe.Add(a, uint32(g)+16))
	if base.F64_lt(d, base.F64_add(e, float64(59))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
		goto a
	}
	if base.F64_lt(d, base.F64_add(e, float64(90))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4611686018427387904
		goto a
	}
	if base.F64_lt(d, base.F64_add(e, float64(120))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4613937818241073152
		goto a
	}
	if base.F64_lt(d, base.F64_add(e, float64(151))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4616189618054758400
		goto a
	}
	if base.F64_lt(d, base.F64_add(e, float64(181))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4617315517961601024
		goto a
	}
	if base.F64_lt(d, base.F64_add(e, float64(212))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4618441417868443648
		goto a
	}
	if base.F64_lt(d, base.F64_add(e, float64(243))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4619567317775286272
		goto a
	}
	if base.F64_lt(d, base.F64_add(e, float64(273))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4620693217682128896
		goto a
	}
	if base.F64_lt(d, base.F64_add(e, float64(304))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4621256167635550208
		goto a
	}
	if base.F64_lt(d, base.F64_add(e, float64(334))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4621819117588971520
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4622382067542392832
	goto a
}
func Fn2285(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, i, w, x, y, g, j, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, N, O int32
	var d, P, Q, k, l, R, S, T, U, V, W, X, Y, Z, e, aa int64
	var n, ab, ac, o, ad, ae, af, ag, p, ah, ai, q int64
	var aj, c, r, s, ak, f, t, u, h float64
	v = m.G0
	b = v - 4320
	m.G0 = b
	i = 33030144
	if uint32(i) <= uint32(b+208) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(w-(b+208)) < 131073 {
		goto f
	}
	Fn1437(m, b+208)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = y + base.I32_trunc_sat_f64_u(aj)
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = float64(0)
j:
	if j != 72 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	s = base.F64_convert_i32_u(z)
l:
	if base.F64_lt(c, s) != 0 {
		goto g
	}
	h = float64(1)
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 4320
	return
a:
	return
b:
	c = base.F64_add(c, float64(1))
	goto j
g:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = c
	if j != 195 {
		goto d
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(c, base.F64_convert_i32_s(D)) == 0 {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(c))+4)))
	f = base.F64_convert_i32_u(E)
	e = 1
m:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	Fn2284(m, b+2256, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if 1 < uint64(n+-1) {
		goto n
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) != 1 {
		goto e
	}
	goto b
o:
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	B = Fn3820(m, b+144, b+128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto g
	}
	h = float64(1)
	goto h
k:
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	Fn2475(m, b+2256, b+160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	k = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = r
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = l
	if k != l {
		goto o
	}
	s = r
	goto l
d:
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Fn2472(m, b+2256, b+112, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	f = ak
	e = Z
	goto m
e:
	if uint32(i) <= uint32(b+2256) {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(I-(b+2256)) < 131073 {
		goto i
	}
	Fn1437(m, b+2256)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = 4631952216750555136
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = o
	if e != o {
		goto p
	}
	if base.F64_ge(f, float64(48)) == 0 {
		goto c
	}
	if base.F64_le(f, float64(57)) != 0 {
		goto b
	}
c:
	h = float64(0)
	goto h
n:
	if n == 0 {
		goto e
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	H = Fn3700(m, b+64)
	a = m.M
	if H != 0 {
		goto b
	}
	goto e
p:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	K = Fn3820(m, b+48, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if 2 <= uint32(K) {
		goto c
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = p
	ah = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	q = 4633218854145753088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	N = Fn3820(m, b+16, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N <= 0 {
		goto b
	}
	goto c
	goto c
}
func Fn2343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, h, e, d, j, y, z, A, k, c, B, C int32
	var l, D, E, F, G, H int32
	var I, J, K, L, N, n, O, P, Q, f, o, p, R, S, T, U int64
	var V, W, X, Y, i, q, Z, aa, ab, g, r, s, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, t int64
	var ao, ap, aq float64
	_ = x
	u = m.G0
	b = u - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(v-(b+432)) < 131073 {
		goto b
	}
	Fn1437(m, b+432)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = 0
	I = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
	J = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = L
	h = 2
	Fn1521(m, b+384, h)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+384))
	d = e + base.I32_trunc_sat_f64_u(ao)
	ap = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ap
	N = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	if j != 0 {
		goto c
	}
	y = Fn3794(m, 403416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(y)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	Fn2030(m, b+352, b+256, 1702232, b+240)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	o = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	R = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	V = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	Fn3653(m, b+352, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Y
	k = 3
	Fn1521(m, b+400, k)
	a = m.M
	aq = *(*float64)(unsafe.Add(a, uint32(b)+400))
	c = e + base.I32_trunc_sat_f64_u(aq)
	B = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(B)
	C = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(C)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	if l != 0 {
		goto e
	}
	D = Fn3794(m, 403448)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(D)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	Fn2030(m, b+352, b+144, 1702304, b+128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	r = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	ag = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	Fn3653(m, b+352, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	Fn3826(m, b+416, b+32, 376, 1717064)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn2342(m, b+352, b+16, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
		*(*int64)(unsafe.Add(a, uint32(l0))) = t
		m.G0 = b + 2480
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(l)
	goto f
}
func Fn2352(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, w, x, y, z, f, A, B int32
	var C, D int32
	var d, E, F, G, H, I, J, K, L, N, O, P, Q, e, R, S int64
	var T, U, V, W, X, Y, g, h, Z, aa, ab, ac, i, j, ad, ae int64
	var k, c, l, n, af, ag, ah, ai int64
	var aj float64
	o = m.G0
	b = o - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(p-(b+416)) < 131073 {
		goto d
	}
	Fn1437(m, b+416)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	r = Fn3806(m, b+256, 402216, 8)
	a = m.M
	if r == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
b:
	m.G0 = b + 2464
	return
a:
	return
e:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	s = Fn3806(m, b+240, 402232, 9)
	a = m.M
	if s != 0 {
		K = *(*int64)(unsafe.Add(a, _consts[96]))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
		L = *(*int64)(unsafe.Add(a, _consts[97]))
		*(*int64)(unsafe.Add(a, uint32(l0))) = L
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	t = Fn3806(m, b+224, 416400, 8)
	a = m.M
	if t == 0 {
		goto f
	}
	Fn2267(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	v = Fn3806(m, b+208, 402632, 15)
	a = m.M
	if v == 0 {
		goto g
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	R = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	Fn2485(m, l0, b+192, b+176)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	x = Fn3806(m, b+160, 416416, 8)
	a = m.M
	if x == 0 {
		goto h
	}
	Fn2266(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
h:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	z = Fn3806(m, b+144, 416456, 4)
	a = m.M
	if z != 0 {
		X = *(*int64)(unsafe.Add(a, _consts[100]))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
		Y = *(*int64)(unsafe.Add(a, _consts[101]))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Y
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f < 6 {
		goto c
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aj) == 0) != 0 {
		goto c
	}
	if f|128 == 195 {
		goto c
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	h = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	Fn1775(m, b+400, b+128, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	j = 4690898409505161216
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn1720(m, b+384, b+96, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	n = 4679806811082063872
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn1525(m, b+320, b+64, b+48, b+32, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	Fn3712(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ac
	goto i
}
func Fn2372(m *base.Module) {
	a := m.M
	var Y, b, o, p, k, g, Z, aa, ab, ac, h, ad, q, ae, r, af int32
	var ag, s, d, t, ah, u, ai, v, w, aj, x, ak, y, z, al, A int32
	var am, B, C, an, D, ao, ap, aq, ar, as, E, at, F, au, G, av int32
	var H, I, aw, J, ax, ay, K, L, l, i, az, aA, aB, aC, f, aD int32
	var N, j, O, aE, aF, aG, aH, aI int32
	var P, Q, c, aJ, aK, R, aL, aM, aN, S, aO, aP, aQ, T, aR, aS int64
	var aT, U, aU, aV, aW, e, V, aX, aY, aZ, a0, W, a1, a2, a3, X int64
	var a4, a5, a6, n int64
	_, _, _, _ = ap, aq, as, aE
	Y = m.G0
	b = Y - 304
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[31]))))
	k = o * 12
	g = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	if uint32(Z) <= uint32(g) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32]))) = g + p
	aa = *(*int32)(unsafe.Add(a, _consts[34]))
	ab = 37
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(g)>>4)))) = uint8(ab)
	h = g
c:
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ad+h))) = 0
	q = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	r = ae + h + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(q)
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(af+h)+4)) = 1
	P = 4690901982917951488
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	Fn2337(m, b+288, b+176, b+160, b+144)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, _consts[102])) = aJ
	s = 0
	aK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, _consts[103])) = aK
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	t = Fn3694(m, s, 6)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	u = t + ah
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u))) = d + 106
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(t)
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	aL = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn2338(m, b+224, b+128)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[105])) = aM
	v = 0
	aN = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[106])) = aN
	w = Fn3694(m, v, 6)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	x = w + aj
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(x))) = d + 107
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(w)
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	aO = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	Fn2340(m, b+224, b+112)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[107])) = aP
	y = 0
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[108])) = aQ
	z = Fn3694(m, y, 6)
	a = m.M
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	A = z + al
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A))) = d + 108
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(z)
	T = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	aR = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	Fn2338(m, b+224, b+96)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[109])) = aS
	B = 0
	aT = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[110])) = aT
	C = Fn3694(m, B, 6)
	a = m.M
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	D = C + an
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D))) = d + 109
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(C)
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	aU = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	Fn2338(m, b+224, b+80)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 8
	aV = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[111])) = aV
	aq = 0
	aW = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[112])) = aW
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	aX = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	Fn2474(m, b+224, b+64, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 8
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[115])) = aZ
	E = 0
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[116])) = a0
	at = Fn3794(m, 437904)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[117])) = 72
	*(*float64)(unsafe.Add(a, _consts[118])) = base.F64_convert_i32_u(at)
	F = Fn3694(m, E, 6)
	a = m.M
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	G = F + au
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G))) = d + 110
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(F)
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	Fn2338(m, b+224, b+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[119])) = a2
	H = 0
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[120])) = a3
	I = Fn3694(m, H, 6)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	J = I + aw
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J))) = d + 111
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(I)
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	Fn2338(m, b+224, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[121])) = a5
	ay = 0
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[122])) = a6
	K = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[31]))))
	l = K * 12
	i = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	if uint32(az) <= uint32(i) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32]))) = i + L
	aA = *(*int32)(unsafe.Add(a, _consts[34]))
	aB = 72
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(i)>>4)))) = uint8(aB)
	f = i
e:
	aD = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	j = N + f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	O = f + 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	base.MemoryFill(m, N+O, int32(0), int32(32))
	aE = 8
	n = 72
	*(*int64)(unsafe.Add(a, _consts[123])) = n
	aF = 0
	*(*float64)(unsafe.Add(a, _consts[124])) = base.F64_convert_i32_u(f)
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f+aG))) = aF
	aH = Fn3794(m, 437928)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[125])) = n
	*(*float64)(unsafe.Add(a, _consts[126])) = base.F64_convert_i32_u(aH)
	aI = Fn3794(m, 437984)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[127])) = n
	*(*float64)(unsafe.Add(a, _consts[128])) = base.F64_convert_i32_u(aI)
	m.G0 = b + 304
	return
b:
	ac = Fn3716(m, p, 37)
	a = m.M
	h = ac
	goto c
a:
	return
d:
	aC = Fn3716(m, L, 72)
	a = m.M
	f = aC
	goto e
}
func Fn2413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, x, y, c, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, d, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, q, am int32
	var an, ao, ap int32
	var f, aq, ar, e, as, at, au, k, av, aw, ax, ay, az, aA, aB, aC int64
	var aD, h, aE, aF, r, aG, aH, aI, aJ, aK, s, aL, aM, aN, aO, aP int64
	var aQ, l int64
	var aR, aS, g, aT, n, o, t, aU, i, aV, aW, p, j float64
	_, _ = y, am
	u = m.G0
	b = u - 2288
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(v-(b+208)) < 131073 {
		goto e
	}
	Fn1437(m, b+208)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aS = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = ar
	g = aS
k:
	y = base.B2i32(e&-129 != 67)
	if e&-129 != 67 {
		goto f
	}
	c = base.I32_trunc_sat_f64_u(g)
	z = *(*int32)(unsafe.Add(a, _consts[129]))
	if z != c {
		goto l
	}
	A = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = A
l:
	B = *(*int32)(unsafe.Add(a, _consts[131]))
	if B != c {
		goto m
	}
	C = 0
	*(*int32)(unsafe.Add(a, _consts[132])) = C
m:
	D = *(*int32)(unsafe.Add(a, _consts[133]))
	if D != c {
		goto n
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = E
n:
	F = *(*int32)(unsafe.Add(a, _consts[135]))
	if F != c {
		goto o
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[136])) = G
o:
	H = *(*int32)(unsafe.Add(a, _consts[137]))
	if H != c {
		goto p
	}
	I = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = I
p:
	J = *(*int32)(unsafe.Add(a, _consts[139]))
	if J != c {
		goto q
	}
	K = 0
	*(*int32)(unsafe.Add(a, _consts[140])) = K
q:
	L = *(*int32)(unsafe.Add(a, _consts[141]))
	if L != c {
		goto r
	}
	N = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = N
r:
	O = *(*int32)(unsafe.Add(a, _consts[143]))
	if O != c {
		goto f
	}
	P = 0
	*(*int32)(unsafe.Add(a, _consts[144])) = P
f:
	if aq != 72 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x+base.I32_trunc_sat_f64_u(aR))))
	n = base.F64_convert_i32_u(Q)
	k = 1
t:
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = e
	if e != 1 {
		goto g
	}
	if k != 1 {
		goto g
	}
	if base.F64_lt(g, n) != 0 {
		goto b
	}
h:
	j = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2288
	return
a:
	return
s:
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	Fn2475(m, b+2272, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	n = aT
	k = au
	goto t
b:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = g
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	Fn2406(m, b+192, b+96, b+80)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	Fn2412(m, b+2272, b+64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if h != 1 {
		goto u
	}
	t = float64(0)
	if base.F64_eq(o, t) != 0 {
		j = t
		goto c
	}
	if base.F64_ne(o, float64(230)) != 0 {
		goto d
	}
	j = float64(1)
	goto c
g:
	av = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	S = Fn3820(m, b+128, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != -1 {
		goto h
	}
	if e&-129 != 67 {
		goto b
	}
	d = base.I32_trunc_sat_f64_u(g)
	U = *(*int32)(unsafe.Add(a, _consts[129]))
	if U != d {
		goto v
	}
	V = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = V
v:
	W = *(*int32)(unsafe.Add(a, _consts[131]))
	if W != d {
		goto w
	}
	X = 0
	*(*int32)(unsafe.Add(a, _consts[132])) = X
w:
	Y = *(*int32)(unsafe.Add(a, _consts[133]))
	if Y != d {
		goto x
	}
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = Z
x:
	aa = *(*int32)(unsafe.Add(a, _consts[135]))
	if aa != d {
		goto y
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[136])) = ab
y:
	ac = *(*int32)(unsafe.Add(a, _consts[137]))
	if ac != d {
		goto z
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = ad
z:
	ae = *(*int32)(unsafe.Add(a, _consts[139]))
	if ae != d {
		goto A
	}
	af = 0
	*(*int32)(unsafe.Add(a, _consts[140])) = af
A:
	ag = *(*int32)(unsafe.Add(a, _consts[141]))
	if ag != d {
		goto B
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = ah
B:
	ai = *(*int32)(unsafe.Add(a, _consts[143]))
	if ai != d {
		goto C
	}
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[144])) = aj
C:
	goto b
d:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 4679239875398991872
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = r
	aG = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if aG != r {
		goto D
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_gt(aU, float64(65535)) == 0 {
		goto i
	}
	i = float64(2)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = i
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	aL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if aL != s {
		goto E
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+176))
	l = 1
	p = base.F64_add(aV, i)
F:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l2))) = p
	e = l
	g = p
	goto k
u:
	q = base.I32_trunc_sat_f64_u(o)
	am = base.B2i32(base.I32_wrap_i64(h) != 1)
	if base.I32_wrap_i64(h) != 1 {
		goto G
	}
	if q == 0 {
		goto h
	}
G:
	if base.I32_wrap_i64(h) != 1 {
		goto d
	}
	if q != 230 {
		goto d
	}
	j = float64(1)
	goto c
i:
	i = float64(1)
	goto j
D:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	an = Fn3820(m, b+48, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 1 {
		goto i
	}
	i = float64(2)
	goto j
E:
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn1603(m, b+2272, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	l = aQ
	p = aW
	goto F
}
func Fn2486(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, n, y, z, o, p, q, l, e, A, B, C, d int32
	var f, r, D, E, F, G, H, s, t, I, J, K, g, L, N, O int32
	var h, i, P, Q, R, S, T, U, u, j, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, c, ai, aj, ak, al, am, an, k, ao int64
	var ap, aq, ar int64
	var as float64
	_ = N
	v = m.G0
	b = v - 2512
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(w-(b+416)) < 131073 {
		goto c
	}
	Fn1437(m, b+416)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch n + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto g
	default:
	}
	if n == 195 {
		goto h
	}
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	Fn3826(m, b+400, b+128, 497496, 1724416)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if F == 6 {
		goto i
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn2473(m, b+320, b+112, b+96, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
b:
	m.G0 = b + 2512
	return
a:
	return
h:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	Fn1676(m, l0, b+304, b+288, b+272)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	p = 72
	q = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[31]))))
	l = o * 12
	e = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	A = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	if uint32(A) <= uint32(e) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32]))) = e + q
	B = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(B+int32(uint32(e)>>4)))) = uint8(p)
	d = e
k:
	f = z + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	r = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	Fn3788(m, d, r, b+256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(d)
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	Z = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	Fn1933(m, l0, b+240, b+224, b+208, b+192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	Fn2017(m, l0, b+176, b+160, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
j:
	C = Fn3716(m, q, p)
	a = m.M
	d = C
	goto k
l:
	K = m.G0
	g = K - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(g))) = 33561850
	L = *(*int32)(unsafe.Add(a, _consts[69]))
	N = Fn3688(m, L, 33561868, g)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*float64)(unsafe.Add(a, uint32(b)+400))
	s = base.I32_trunc_sat_f64_u(as)
	t = *(*int32)(unsafe.Add(a, uint32(H+s)))
	if 2656 <= uint32(t) {
		goto l
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	I = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[146])))
	m.T0[I].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+320, base.I64_extend_i32_u(s)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, j, v, w, k, l, n, i, e, x, y, z, d int32
	var f, o, A, B, C, D, E, p, q, F, G, H, g, I, J, K int32
	var h, L, N, O, P, Q, R, S, T, U, V, r, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, c, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	var aB float64
	_ = J
	s = m.G0
	b = s - 2480
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(t-(b+400)) < 131073 {
		goto c
	}
	Fn1437(m, b+400)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch j + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto g
	default:
	}
	if j == 195 {
		goto h
	}
f:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	Fn3826(m, b+384, b+144, 497496, 1726144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if C == 6 {
		goto i
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	Fn2478(m, b+352, b+128, b+112, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
b:
	m.G0 = b + 2480
	return
a:
	return
h:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	Fn1676(m, l0, b+336, b+320, b+304)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	k = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	l = 72
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[31]))))
	i = k * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	x = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	if uint32(x) <= uint32(e) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32]))) = e + n
	y = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(e)>>4)))) = uint8(l)
	d = e
k:
	f = w + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	o = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	Fn3788(m, d, o, b+288)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	Fn3788(m, d, 1, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(d)
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	ac = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	Fn1933(m, l0, b+256, b+240, b+224, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	Fn2017(m, l0, b+192, b+176, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
j:
	z = Fn3716(m, n, l)
	a = m.M
	d = z
	goto k
l:
	H = m.G0
	g = H - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(g))) = 33561850
	I = *(*int32)(unsafe.Add(a, _consts[69]))
	J = Fn3688(m, I, 33561868, g)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+384))
	p = base.I32_trunc_sat_f64_u(aB)
	q = *(*int32)(unsafe.Add(a, uint32(E+p)))
	if 2656 <= uint32(q) {
		goto l
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	F = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[146])))
	m.T0[F].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+352, base.I64_extend_i32_u(p)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3714(m, 42, 0)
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
	Fn3717(m, 33561723)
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
	B = *(*int32)(unsafe.Add(a, _consts[65]))
	if B == ag {
		goto e
	}
	if uint32(h) < uint32(B) {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, _consts[147]))
	C = int32(uint32(h) >> 5)
	D = ah + C&134217472 + C&224
	aV = *(*int64)(unsafe.Add(a, uint32(D)))
	aW = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if aV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(aW^-1) == 0 {
		goto e
	}
u:
	ai = *(*int32)(unsafe.Add(a, _consts[148]))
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
	Fn3714(m, 42, 0)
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
	F = *(*int32)(unsafe.Add(a, _consts[65]))
	if F == al {
		goto f
	}
	if uint32(i) < uint32(F) {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, _consts[147]))
	G = int32(uint32(i) >> 5)
	H = am + G&134217472 + G&224
	aZ = *(*int64)(unsafe.Add(a, uint32(H)))
	a0 = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if aZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(a0^-1) == 0 {
		goto f
	}
y:
	an = *(*int32)(unsafe.Add(a, _consts[148]))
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
	Fn3712(m, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto c
j:
	aq = 0
	j = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = j + 1
	ar = *(*int32)(unsafe.Add(a, _consts[17]))
	if j < ar {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	as = 0
	J = *(*int32)(unsafe.Add(a, _consts[16]))
	t = *(*int32)(unsafe.Add(a, _consts[17]))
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
	*(*int32)(unsafe.Add(a, _consts[17])) = k
	K = k
z:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[18]))
	L = Fn1433(m, au, K*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[18])) = L
	if L != 0 {
		goto l
	}
	Fn2099(m)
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
	av = *(*int32)(unsafe.Add(a, _consts[18]))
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
	*(*int32)(unsafe.Add(a, _consts[16])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	aD = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, _consts[149])) = aD
	a9 = *(*int64)(unsafe.Add(a, _consts[150]))
	ba = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, _consts[150])) = ba
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = a9
	bb = *(*int64)(unsafe.Add(a, _consts[151]))
	bc = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, _consts[151])) = bc
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bb
	aE = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, _consts[152])) = aE
	o = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if o == aC {
		goto g
	}
	aF = 0
	T = *(*int32)(unsafe.Add(a, _consts[65]))
	if T == aF {
		goto g
	}
	if uint32(o) < uint32(T) {
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, _consts[147]))
	U = int32(uint32(o) >> 5)
	V = aG + U&134217472 + U&224
	bd = *(*int64)(unsafe.Add(a, uint32(V)))
	be = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if bd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(be^-1) == 0 {
		goto g
	}
E:
	aH = *(*int32)(unsafe.Add(a, _consts[148]))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(o)>>9)))) = uint8(aI)
g:
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 3
	bf = *(*int64)(unsafe.Add(a, _consts[22]))
	if bf != 38 {
		goto F
	}
	aJ = 0
	aS = *(*float64)(unsafe.Add(a, _consts[21]))
	if base.I32_trunc_sat_f64_u(aS) == aJ {
		x = 1
		goto d
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	bg = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	Fn3712(m, b+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto c
G:
	*(*int32)(unsafe.Add(a, _consts[16])) = g
	x = aB
	goto d
a:
	aB = Fn3836(m, c)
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
	Q = *(*int32)(unsafe.Add(a, _consts[65]))
	if Q == ax {
		goto a
	}
	if uint32(n) < uint32(Q) {
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, _consts[147]))
	R = int32(uint32(n) >> 5)
	S = ay + R&134217472 + R&224
	a7 = *(*int64)(unsafe.Add(a, uint32(S)))
	a8 = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if a7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(a8^-1) == 0 {
		goto a
	}
H:
	az = *(*int32)(unsafe.Add(a, _consts[148]))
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
	Fn21(m, v, X)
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
func Fn3713(m *base.Module) {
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
	V = *(*int64)(unsafe.Add(a, _consts[22]))
	Z = *(*float64)(unsafe.Add(a, _consts[21]))
	ad = *(*int32)(unsafe.Add(a, _consts[151]))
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
	Fn1599(m, b+32, b+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto n
	}
	n = d
	o = c
c:
	az = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = q
	aA = *(*int32)(unsafe.Add(a, _consts[151]))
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
	*(*int64)(unsafe.Add(a, _consts[22])) = y
	*(*float64)(unsafe.Add(a, _consts[21])) = A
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
	aK = *(*int64)(unsafe.Add(a, _consts[22]))
	aP = *(*float64)(unsafe.Add(a, _consts[21]))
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
	*(*int32)(unsafe.Add(a, _consts[17])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	ar = *(*int32)(unsafe.Add(a, _consts[18]))
	l = Fn1433(m, ar, k*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[18])) = l
	if l == aq {
		goto q
	}
	L = l
	N = l
	goto f
l:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[152]))
	z = float64(0)
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*float64)(unsafe.Add(a, _consts[150]))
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
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	if af+base.I32_trunc_sat_f64_s(j) < e {
		y = d
		A = c
		goto b
	}
	aj = 0
	aC = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[151]))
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
	*(*int64)(unsafe.Add(a, _consts[151])) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, _consts[150])) = aF
	*(*int32)(unsafe.Add(a, _consts[16])) = e + 1
	K = *(*int32)(unsafe.Add(a, _consts[17]))
	if K <= e {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn21(m, w, R)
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
func Fn3729(m *base.Module, l0 float64, l1 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[65]))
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
	bd = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(bd) <= uint32(b) {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, _consts[147]))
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
	S = *(*int32)(unsafe.Add(a, _consts[153]))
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
	bh = *(*int32)(unsafe.Add(a, _consts[154]))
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
	bi = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(b) < uint32(bi) {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, _consts[155]))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj+int32(uint32(b)>>3)&536870910))))
	Fn1498(m, bk)
	a = m.M
x:
	bt = *(*int32)(unsafe.Add(a, _consts[34]))
	Z = bt + q
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bu != c&255 {
		goto y
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[156]))
	bx = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[156])) = bw | bx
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
	bI = Fn3746(m, b)
	a = m.M
	if bI == 0 {
		goto a
	}
C:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a0 | e
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = bK | S
	af = *(*int32)(unsafe.Add(a, _consts[154]))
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
	bL = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(b) < uint32(bL) {
		goto D
	}
	bM = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*uint16)(unsafe.Add(a, uint32(bM+int32(uint32(b)>>3)&536870910))) = uint16(af)
j:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[147]))
	ah = 3
	ai = bP + o<<(uint(ah)%32) + p<<(uint(ah)%32)
	cD = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = cD | e
	bQ = *(*int32)(unsafe.Add(a, _consts[34]))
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
	aj = *(*int32)(unsafe.Add(a, _consts[157]))
	h = *(*int32)(unsafe.Add(a, _consts[158]))
	bS = *(*int32)(unsafe.Add(a, _consts[159]))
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
	y = Fn1433(m, aj, x<<3)
	a = m.M
	if y == 0 {
		goto I
	}
	bT = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = x
	*(*int32)(unsafe.Add(a, _consts[157])) = y
	bU = *(*int32)(unsafe.Add(a, _consts[158]))
	ak = y
	z = bU
F:
	*(*int32)(unsafe.Add(a, _consts[158])) = z + 1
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
	T = *(*int32)(unsafe.Add(a, _consts[160]))
	if T == bl {
		goto b
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[161]))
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
	Fn1498(m, bp)
	a = m.M
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[160]))
	bs = *(*int32)(unsafe.Add(a, _consts[161]))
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
	by = Fn3746(m, b)
	a = m.M
	if by == 0 {
		goto a
	}
L:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[156]))
	bB = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[156])) = bA | bB
	bC = Fn3760(m, b, c)
	a = m.M
	if bC == bz {
		goto a
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[147]))
	aa = 3
	ab = bE + o<<(uint(aa)%32) + p<<(uint(aa)%32)
	cC = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = cC | e
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(c)
	ac = *(*int32)(unsafe.Add(a, _consts[157]))
	g = *(*int32)(unsafe.Add(a, _consts[158]))
	bF = *(*int32)(unsafe.Add(a, _consts[159]))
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
	v = Fn1433(m, ac, u<<3)
	a = m.M
	if v == 0 {
		goto P
	}
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = u
	*(*int32)(unsafe.Add(a, _consts[157])) = v
	bH = *(*int32)(unsafe.Add(a, _consts[158]))
	ad = v
	w = bH
M:
	*(*int32)(unsafe.Add(a, _consts[158])) = w + 1
	ae = ad + w<<3
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ae))) = b
	return
P:
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	u = g << 1
	goto O
Q:
	ag = 34165784
	Fn1499(m, ag, b)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, _consts[154]))
	Fn1499(m, ag, bN)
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
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	x = h << 1
	goto H
f:
	cd = 0
	j = *(*int32)(unsafe.Add(a, _consts[162]))
	if j == cd {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, _consts[163]))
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
	aN = *(*int32)(unsafe.Add(a, _consts[154]))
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
	cj = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(b) < uint32(cj) {
		goto U
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[155]))
	aO = cl + int32(uint32(b)>>3)&536870910
	if aM == ck {
		goto V
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	Fn1498(m, cm)
	a = m.M
h:
	if D == 0 {
		goto a
	}
	cw = 0
	aW = *(*int32)(unsafe.Add(a, _consts[157]))
	k = *(*int32)(unsafe.Add(a, _consts[158]))
	cx = *(*int32)(unsafe.Add(a, _consts[159]))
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
	I = Fn1433(m, aW, H<<3)
	a = m.M
	if I == 0 {
		goto z
	}
	cy = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = H
	*(*int32)(unsafe.Add(a, _consts[157])) = I
	cz = *(*int32)(unsafe.Add(a, _consts[158]))
	J = cz
	aX = I
W:
	*(*int32)(unsafe.Add(a, _consts[158])) = J + 1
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
	bV = Fn3746(m, b)
	a = m.M
	if bV != 0 {
		goto f
	}
	goto a
Z:
	bW = 0
	am = *(*int32)(unsafe.Add(a, _consts[147]))
	an = int32(uint32(b) >> 5)
	cE = *(*int64)(unsafe.Add(a, uint32(am+an&67108608+an&224)))
	if int64(uint64(cE)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto aa
	}
	bX = *(*int32)(unsafe.Add(a, _consts[164]))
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
	ap = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(ap) <= uint32(b) {
		aw = b3
		goto l
	}
	l = base.I64_extend_i32_u(ap) - base.I64_extend_i32_u(b)
	goto k
ac:
	b1 = *(*int32)(unsafe.Add(a, _consts[165]))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+A*12)+8))
	ao = b2 << 13
	goto ad
ab:
	bZ = *(*int32)(unsafe.Add(a, _consts[165]))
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
	b7 = *(*int32)(unsafe.Add(a, _consts[164]))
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
	av = *(*int32)(unsafe.Add(a, _consts[65]))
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
	cb = *(*int32)(unsafe.Add(a, _consts[165]))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+C*12)+8))
	au = cc << 13
	goto ak
ai:
	b9 = *(*int32)(unsafe.Add(a, _consts[165]))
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
	ce = *(*int32)(unsafe.Add(a, _consts[166]))
	if ce<<1 < j {
		aC = j
		goto ap
	}
	Fn3751(m)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, _consts[162]))
	aC = cf
ap:
	aD = *(*int32)(unsafe.Add(a, _consts[163]))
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
	ch = *(*int32)(unsafe.Add(a, _consts[166]))
	aL = 1
	*(*int32)(unsafe.Add(a, _consts[166])) = ch + aL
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
	aV = 34165784
	Fn1499(m, aV, b)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, _consts[154]))
	Fn1499(m, aV, cv)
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
	aP = *(*int32)(unsafe.Add(a, _consts[160]))
	if aP == cn {
		goto c
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[161]))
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
	Fn1498(m, cr)
	a = m.M
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[160]))
	cu = *(*int32)(unsafe.Add(a, _consts[161]))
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
func Fn3736(m *base.Module, l0 int32) int32 {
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
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if al == 0 {
		goto f
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[165]))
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
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	if uint32(z) <= uint32(y) {
		j = y
		f = z
		goto a
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[31]))))
	br = *(*int32)(unsafe.Add(a, _consts[147]))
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
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167]))) = f
	by = 0
	co = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, _consts[71])) = co + base.I64_extend_i32_u(f-j)
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167]))) = ay
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = 0
	az = 1
	D = x << 13
	bz = *(*int32)(unsafe.Add(a, _consts[165]))
	k = bz + x*12
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	aA = b << (uint(az) % 32)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+uint32(_consts[168]))))
	P = Fn3734(m, D, b, bA, E, ay)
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
	aK = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[169])))
	if aK == 0 {
		goto l
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[164]))
	bJ = *(*int32)(unsafe.Add(a, _consts[165]))
	aL = aK
	l = bI
	n = bJ
m:
	o = aL + -1
	p = n + o*12
	bK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[169]))) = bK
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
	bP = *(*int32)(unsafe.Add(a, _consts[165]))
	q = bP + o*12
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	aO = b << (uint(aN) % 32)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+uint32(_consts[168]))))
	W = Fn3734(m, G, b, bQ, H, bO)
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
	bY = *(*int32)(unsafe.Add(a, _consts[164]))
	bZ = *(*int32)(unsafe.Add(a, _consts[165]))
	J = bY
	K = bZ
b:
	aY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[169])))
	if aY != 0 {
		aL = aY
		l = J
		n = K
		goto m
	}
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))))
	c = Fn3723(m, ac)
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
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	if uint32(h) <= uint32(e) {
		j = e
		f = h
		goto a
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[165]))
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
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[171]))))
	bx = *(*int32)(unsafe.Add(a, _consts[147]))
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
	cm = *(*int64)(unsafe.Add(a, uint32(bw<<3+34152224+int32(uint32(i-ar<<9&268434944)>>3)&536870904)))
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
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+uint32(_consts[31]))))
	Q = 4
	aB = 1
	aC = Fn3734(m, D, b, P+int32(uint32(bB)>>(uint(Q)%32)), E, aB)
	a = m.M
	R = b * 12
	aD = P<<(uint(Q)%32) + D
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[167]))) = aD
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[32]))) = aD
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[33]))) = aC<<(uint(Q)%32) + D
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if aE&aB != 0 {
		aI = az
		goto v
	}
	aF = 1
	bC = aE | aF
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(bC)
	bD = 0
	aG = *(*int32)(unsafe.Add(a, _consts[172]))
	F = *(*int32)(unsafe.Add(a, _consts[173]))
	bE = *(*int32)(unsafe.Add(a, _consts[174]))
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
	*(*int32)(unsafe.Add(a, _consts[174])) = S
	bF = 0
	T = Fn1433(m, aG, S<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[172])) = T
	if T == bF {
		goto z
	}
	bG = *(*int32)(unsafe.Add(a, _consts[173]))
	U = bG
	aH = T
w:
	*(*int32)(unsafe.Add(a, _consts[173])) = U + 1
	*(*int32)(unsafe.Add(a, uint32(aH+U<<2))) = x
	aI = aF
v:
	aJ = aI
	goto k
z:
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	S = F << 1
	goto y
n:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+uint32(_consts[31]))))
	X = 4
	aP = 1
	aQ = Fn3734(m, G, b, W+int32(uint32(bR)>>(uint(X)%32)), H, aP)
	a = m.M
	Y = b * 12
	aR = W<<(uint(X)%32) + G
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[167]))) = aR
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[32]))) = aR
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[33]))) = aQ<<(uint(X)%32) + G
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if aS&aP != 0 {
		aW = aN
		goto A
	}
	aT = 1
	bS = aS | aT
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(bS)
	bT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[172]))
	I = *(*int32)(unsafe.Add(a, _consts[173]))
	bU = *(*int32)(unsafe.Add(a, _consts[174]))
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
	*(*int32)(unsafe.Add(a, _consts[174])) = Z
	bV = 0
	aa = Fn1433(m, aU, Z<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[172])) = aa
	if aa == bV {
		goto E
	}
	bW = *(*int32)(unsafe.Add(a, _consts[173]))
	ab = bW
	aV = aa
B:
	*(*int32)(unsafe.Add(a, _consts[173])) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(aV+ab<<2))) = o
	aW = aT
A:
	aX = aW
	goto o
E:
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Z = I << 1
	goto D
p:
	aZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[165]))
	a0 = c * 12
	r = b0 + a0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aZ
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(aZ)
	ad = 1
	a1 = b << (uint(ad) % 32)
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+uint32(_consts[168]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(b1)
	s = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(s)
	b2 = *(*int32)(unsafe.Add(a, _consts[164]))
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
	b3 = *(*int32)(unsafe.Add(a, _consts[165]))
	u = b3 + L
	*(*int32)(unsafe.Add(a, uint32(u+20))) = c
	*(*uint16)(unsafe.Add(a, uint32(u+16))) = uint16(a5)
	*(*uint8)(unsafe.Add(a, uint32(u+15))) = uint8(b)
	a6 = 8
	*(*uint8)(unsafe.Add(a, uint32(u+14))) = uint8(a6)
	*(*uint16)(unsafe.Add(a, uint32(u+12))) = uint16(s)
	b4 = *(*int32)(unsafe.Add(a, _consts[164]))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(b4+c+t+ae))) = uint8(ae)
	b5 = *(*int32)(unsafe.Add(a, _consts[165]))
	v = b5 + L
	*(*int32)(unsafe.Add(a, uint32(v+32))) = c
	*(*uint16)(unsafe.Add(a, uint32(v+28))) = uint16(a5)
	*(*uint8)(unsafe.Add(a, uint32(v+27))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(v+26))) = uint8(a6)
	a7 = 24
	*(*uint16)(unsafe.Add(a, uint32(v+a7))) = uint16(s)
	b6 = *(*int32)(unsafe.Add(a, _consts[164]))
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
	b8 = *(*int32)(unsafe.Add(a, _consts[165]))
	bb = ba + c
	w = b8 + bb*12
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(b7)
	*(*uint8)(unsafe.Add(a, uint32(w)+3)) = uint8(b)
	b9 = 8
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(b9)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(s)
	ca = *(*int32)(unsafe.Add(a, _consts[164]))
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(ca+bb))) = uint8(cb)
e:
	af = c << 13
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167]))) = af
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = af
	ag = 1
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(ag)%32))+uint32(_consts[175]))))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))) = cc*s + af
	cd = *(*int32)(unsafe.Add(a, _consts[165]))
	bc = cd + a0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+2)))
	if bd&ag != 0 {
		bh = ag
		goto d
	}
	ce = bd | 1
	*(*uint8)(unsafe.Add(a, uint32(bc)+2)) = uint8(ce)
	cf = 0
	be = *(*int32)(unsafe.Add(a, _consts[172]))
	N = *(*int32)(unsafe.Add(a, _consts[173]))
	cg = *(*int32)(unsafe.Add(a, _consts[174]))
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
	*(*int32)(unsafe.Add(a, _consts[174])) = ah
	ch = 0
	ai = Fn1433(m, be, ah<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[172])) = ai
	if ai == ch {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, _consts[173]))
	aj = ci
	bf = ai
J:
	bg = 1
	*(*int32)(unsafe.Add(a, _consts[173])) = aj + bg
	*(*int32)(unsafe.Add(a, uint32(bf+aj<<2))) = c
	return bg
G:
	a3 = ac
	goto H
K:
	ah = N << 1
	goto L
}
func Fn3774(m *base.Module) int32 {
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
	ai = *(*int32)(unsafe.Add(a, _consts[176]))
	if ai < 1 {
		a2 = bo
		goto s
	}
	aj = 0
	u = aj
	B = ai
	P = aj
t:
	bq = *(*int32)(unsafe.Add(a, _consts[177]))
	q = *(*int32)(unsafe.Add(a, uint32(bq+P<<2)))
	if q < 1 {
		z = u
		A = B
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, _consts[147]))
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
	bs = *(*int32)(unsafe.Add(a, _consts[153]))
	if bs == br {
		goto w
	}
	bV = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if bV&L == 0 {
		f = k
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[156])) = 1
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
	bu = *(*int32)(unsafe.Add(a, _consts[153]))
	if bu == bt {
		goto z
	}
	bX = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if bX&N == 0 {
		g = n
		o = e
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[156])) = 1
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
	bv = *(*int32)(unsafe.Add(a, _consts[153]))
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
	bx = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(az) < uint32(bx) {
		aA = ay
		goto I
	}
i:
	by = Fn3753(m, O, ax)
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
	bz = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(bz) <= uint32(s) {
		goto k
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[162]))
	if aD == aC {
		h = aC
		goto a
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[163]))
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
	bE = *(*int32)(unsafe.Add(a, _consts[154]))
	ab = *(*int32)(unsafe.Add(a, _consts[155]))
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
	aN = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(H) < uint32(aN) {
		I = bG
		goto n
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(bI) <= uint32(H) {
		I = bH
		goto n
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(ab+int32(uint32(H)>>3)&536870910))))
	I = bJ
n:
	*(*int32)(unsafe.Add(a, _consts[154])) = I
	if uint32(q) < uint32(aN) {
		goto g
	}
	if I != 0 {
		goto g
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(ab+int32(uint32(q)>>3)&536870910))))
	*(*int32)(unsafe.Add(a, _consts[154])) = bK
g:
	cc = *(*float64)(unsafe.Add(a, uint32(b)))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn3729(m, cc, bL)
	a = m.M
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[155]))
	if bN == bM {
		goto Q
	}
	Fn3765(m)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, _consts[154])) = bE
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
	bO = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(bO) <= uint32(t) {
		goto o
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[162]))
	if aQ == aP {
		i = aP
		goto b
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[163]))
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
	bS = *(*int32)(unsafe.Add(a, _consts[176]))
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
	bA = *(*int32)(unsafe.Add(a, _consts[147]))
	Z = bA + int32(uint32(s)>>5)&134217696
	b1 = *(*int64)(unsafe.Add(a, uint32(Z)))
	aK = int32(uint32(s) >> 4)
	bc = int64(1) << (uint(base.I64_extend_i32_u(aK)) % 64)
	if b1&bc == 0 {
		h = 0
		goto a
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[153]))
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
	bP = *(*int32)(unsafe.Add(a, _consts[147]))
	ac = bP + int32(uint32(t)>>5)&134217696
	b8 = *(*int64)(unsafe.Add(a, uint32(ac)))
	aX = int32(uint32(t) >> 4)
	bi = int64(1) << (uint(base.I64_extend_i32_u(aX)) % 64)
	if b8&bi == 0 {
		i = 0
		goto b
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[153]))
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
