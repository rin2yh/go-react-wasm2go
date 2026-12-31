package p47

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p46"
	"math"
	"unsafe"
)

func Fn35(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, j, D, E, F, G, H, I, c, J, k, K, l, n, L int32
	var N, O, P, o, Q, p, q, R, S, T, U, V, W, r, s, t int32
	var u, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var g, ag, ah, ai, aj, v, w, ak, al, am, an, ao, x, ap, aq, ar int64
	var as, d, e, y, z, at, au, av, aw, ax, ay, az, aA, aB, aC, h int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU int64
	var f, A, i, B, aV, aW, aX float64
	C = m.G0
	b = C - 4560
	m.G0 = b
	j = 33030144
	if uint32(j) <= uint32(b+384) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(D-(b+384)) < 131073 {
		goto b
	}
	Fn937(m, b+384)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	if uint32(j) <= uint32(b+2432) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(F-(b+2432)) < 131073 {
		goto c
	}
	Fn937(m, b+2432)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	c = I + l1
	J = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2016)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(c)+2008)) = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if k == H {
		goto d
	}
	if uint32(l1) < uint32(k) {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	l = int32(uint32(l1) >> 5)
	n = K + l&134217472 + l&224
	ag = *(*int64)(unsafe.Add(a, uint32(n)))
	ah = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if ag&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ah^-1) == 0 {
		goto d
	}
h:
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(l1)>>9)))) = uint8(N)
d:
	O = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2064)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(c)+2056)) = 0
	P = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o == P {
		goto e
	}
	if uint32(l1) < uint32(o) {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	p = int32(uint32(l1) >> 5)
	q = Q + p&134217472 + p&224
	ai = *(*int64)(unsafe.Add(a, uint32(q)))
	aj = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if ai&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aj^-1) == 0 {
		goto e
	}
i:
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(l1)>>9)))) = uint8(S)
e:
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2048)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(c)+2040)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U == 0 {
		goto j
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	w = 4674761701978013696
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	Fn1173(m, b+368, b+320, b+304, -1554927784)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if am == 1 {
		r = b + 368
		goto k
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	Fn1035(m, b+2432, b+288)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = b + 2432
k:
	f = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
m:
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	u = 256
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_s(t | u)
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	Fn1565(m, l0, b+272, 32952, b+u, 1446776, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	as = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	aV = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	if Y != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(aV) != 0 {
		goto f
	}
	aW = *(*float64)(unsafe.Add(a, uint32(c)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aW
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3408)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	Fn2477(m, b+2432, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
g:
	if as == 0 {
		goto n
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	Fn1565(m, b+4480, b+32, 87640, b+16, 1404584, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	Fn2649(m, b+2432, b, 87640, 1446848)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		aT = *(*int64)(unsafe.Add(a, uint32(b)+2440))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
		aU = *(*int64)(unsafe.Add(a, uint32(b)+2432))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aU
		m.G0 = b + 4560
		return
	}
a:
	return
n:
	Fn2538(m, 42, 67144)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2538(m, 42, 67144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		s = 0
		goto o
	}
	A = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), A)), f)
	if base.F64_lt(i, float64(0)) != 0 {
		goto p
	}
	B = i
q:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
o:
	t = s
	goto m
p:
	B = base.F64_add(i, A)
	goto q
f:
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aA
	aX = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aX
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	Fn2649(m, b+4528, b+240, 87640, 1404512)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	Fn2477(m, b+2432, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn38(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, f, u, v, g, w int32
	var x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int64
	var S, T, U, V, W, X, Y, Z, aa, c, d, h, i, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, e, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC int64
	var aD, aE, aF float64
	j = m.G0
	b = j - 2576
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(k-(b+432)) < 131073 {
		goto b
	}
	Fn937(m, b+432)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	Fn2649(m, l0, b+352, 87704, 1443968)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)))
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	Fn2649(m, b+400, b+336, 69568, 1444040)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	Fn2649(m, b+368, b+320, 4392, 1444112)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	Fn28(m, b+2560, l1, b+304, b+288, b+272)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	Fn2649(m, b+384, b+256, 70600, 1444184)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	if s != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aD) != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	f = t + l1
	aE = *(*float64)(unsafe.Add(a, uint32(f)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = aE
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = d
	h = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3408)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	Fn2477(m, b+2560, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	if aa != 0 {
		goto e
	}
	Fn2538(m, 42, 67144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	g = v + l1
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ai
	aF = *(*float64)(unsafe.Add(a, uint32(g)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = aF
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	Fn2649(m, b+2528, b+240, 87640, 1404512)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	al = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ar = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	Fn2477(m, b+2560, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
e:
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	Fn1565(m, b+2480, b+32, 87640, b+16, 1404584, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn2649(m, b+2560, b, 87640, 1444256)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	m.G0 = b + 2576
	return
}
func Fn52(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x, y, z, A, B, C, g, D int32
	var E, F, G, H, h, I, J, K int32
	var f, c, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, i, ag, ah, j, ai, aj, ak, al, d, am int64
	var an, ao, ap, aq, ar, e, as, at, k, au, av, l int64
	var aw, ax, ay, az, aA, aB, n, o, p float64
	q = m.G0
	b = q - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(r-(b+368)) < 131073 {
		goto c
	}
	Fn937(m, b+368)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	t = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if t != 7 {
		goto h
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		goto i
	}
h:
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	c = 0
d:
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	Fn2649(m, b+288, b+240, 87584, 1250432)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if O != 1 {
		goto e
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_ne(ax, float64(5)) != 0 {
		goto e
	}
	P = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	Fn2649(m, b+288, b+224, 87656, 1252016)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	ay = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ay
	S = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	Fn2649(m, b+336, b+208, 87776, 1252088)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Fn620(m, b+288, b+192, b+176)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = c
b:
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn2649(m, b+288, b, 87608, 1252448)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+288))
	k = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l5))) = p
	if base.I32_wrap_i64(k) != 7 {
		c = e
		goto d
	}
	if base.I32_trunc_sat_f64_u(p) != 0 {
		c = e
		goto d
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K == 0 {
		goto j
	}
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
k:
	m.G0 = b + 2416
	return
a:
	return
e:
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	Fn2649(m, b+288, b+160, 87584, 1252160)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if aa != 1 {
		goto f
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_ne(az, float64(22)) != 0 {
		goto f
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	Fn2649(m, b+352, b+144, 87736, 1252232)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if B != 7 {
		e = c
		goto b
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		e = c
		goto b
	}
f:
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	Fn2649(m, b+288, b+128, 87584, 1252304)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	i = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	aB = *(*float64)(unsafe.Add(a, uint32(b)+352))
	g = base.B2i32(i == 1) & base.F64_eq(aB, float64(30))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(g)
	if g != 1 {
		goto l
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
l:
	j = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(j+-1) {
		goto m
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+336))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		e = c
		goto b
	}
g:
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	Fn2649(m, b+320, b+96, 87640, 1252376)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c != 6 {
		F = 0
		G = Fn2518(m, F, 6)
		a = m.M
		H = *(*int32)(unsafe.Add(a, _consts[0]))
		h = G + H
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(h))) = u + 577
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	aq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	Fn52(m, b+288, b+80, l2, b+64, b+48, b+32, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = 6
	goto b
m:
	if j == 0 {
		goto g
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	D = Fn2524(m, b+112)
	a = m.M
	if D != 0 {
		e = c
		goto b
	}
	goto g
j:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto k
}
func Fn68(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, y, z, A, B, C, D, E, g, h, i, F, j int32
	var G, H, I, k, J, K int32
	var c, L, N, O, P, Q, R, S, T, U, V, W, X, l, n, f int64
	var o, Y, Z, aa, ab, ac, ad, p, ae, af, ag, ah, ai, q, aj, ak int64
	var al, am, an, ao, r, ap, aq, s int64
	var ar, d, e, t, u, as, at, au float64
	_ = F
	v = m.G0
	b = v - 2352
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(w-(b+288)) < 131073 {
		goto d
	}
	Fn937(m, b+288)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l2))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	Fn2649(m, b+272, b+192, 87624, 1258280)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if z != 7 {
		goto f
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto g
	}
f:
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Fn2649(m, b+256, b+176, 87624, 1258352)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	Fn2649(m, b+240, b+160, 87736, 1258424)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	Fn2649(m, b+224, b+144, 70456, 1258496)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l2))) = V
g:
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Fn2649(m, b+2336, b+128, 87736, 1258568)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	Fn2649(m, b+2336, b+112, 70456, 1258640)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	f = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l3))) = d
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	if f != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	g = base.B2i32(o != 1) | base.F64_ne(d, e)
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(g)
	if g != 0 {
		goto c
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2352
	return
a:
	return
i:
	Fn2538(m, 42, 67144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	Fn2649(m, b+2336, b+64, 99232, 1258712)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	p = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = as
	if base.I32_wrap_i64(p) != 1 {
		goto j
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
e:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 1
	at = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_add(at, float64(1))
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	if base.I32_wrap_i64(q) == 0 {
		goto i
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn1565(m, b+2336, b+32, 99232, b+16, 1258784, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	au = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.B2i32(r != 7) | base.B2i32(base.I32_trunc_sat_f64_u(au) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(k)
	if k != 1 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	Fn49(m, b+256, l1, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
h:
	h = base.I32_wrap_i64(o)
	i = base.I32_wrap_i64(f)
	if i&-129 != 67 {
		goto k
	}
	if h&-129 == 67 {
		goto l
	}
k:
	if i == h {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4607182418800017408
	goto c
l:
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	j = Fn2631(m, b+96, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	if j != 0 {
		goto n
	}
	u = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = u
	if j != 0 {
		goto b
	}
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	F = base.B2i32(base.I32_trunc_sat_f64_u(d) != base.I32_trunc_sat_f64_u(e))
	if base.I32_trunc_sat_f64_u(d) != base.I32_trunc_sat_f64_u(e) {
		goto p
	}
	t = float64(0)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = t
	if base.I32_trunc_sat_f64_u(d) != base.I32_trunc_sat_f64_u(e) {
		goto c
	}
	goto b
p:
	t = float64(1)
	goto q
n:
	u = float64(0)
	goto o
j:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn1023(m, b+208, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var A, b, B, C, D, c, E, h, F, i, j, G, H, k, I, l int32
	var J, n, o, K, L, N, O, P, p, Q, R, S, T, U, V, W int32
	var f, X, Y, Z, aa, ab int32
	var e, q, ac, ad, r, ae, af, s, t, ag, ah, u, v, ai, aj, ak int64
	var al, w, x, am, an, ao, ap, aq, ar, as, at, au, av, d, aw, ax int64
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR int64
	var aS, g, aT, aU, aV, aW, aX, aY, aZ, y, z float64
	A = m.G0
	b = A - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(B-(b+432)) < 131073 {
		goto f
	}
	Fn937(m, b+432)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	c = D + l1
	aS = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(c)+2712)) = aS
	q = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2720)) = uint8(q)
	g = base.F64_convert_i32_u(l1)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto b
	}
	E = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h == E {
		goto b
	}
	if uint32(l1) < uint32(h) {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	i = int32(uint32(l1) >> 5)
	j = F + i&134217472 + i&224
	ac = *(*int64)(unsafe.Add(a, uint32(j)))
	ad = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if ac&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ad^-1) == 0 {
		goto b
	}
h:
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(l1)>>9)))) = uint8(H)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = g
	aT = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+2728)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2736)) = uint8(r)
	k = base.I32_wrap_i64(r)
	if uint32(k) < 3 {
		goto i
	}
	I = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if l == I {
		goto c
	}
	if uint32(l1) < uint32(l) {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	n = int32(uint32(l1) >> 5)
	o = J + n&134217472 + n&224
	ae = *(*int64)(unsafe.Add(a, uint32(o)))
	af = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if ae&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(af^-1) == 0 {
		goto c
	}
j:
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(l1)>>9)))) = uint8(L)
c:
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	Fn1565(m, b+416, b+288, 87736, b+272, 1440800, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	Fn1565(m, b+352, b+256, 87760, b+240, 1440872, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = al
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	Fn1565(m, b+352, b+224, 87840, b+208, 1440944, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	aU = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aU
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = base.I64_extend_i32_u(p) & 255
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q != 7 {
		goto k
	}
	aV = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aV) == 0 {
		goto l
	}
k:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	Fn2649(m, b+384, b+192, 87736, 1441016)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if S != 7 {
		goto g
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(aW) != 0 {
		goto g
	}
l:
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2768)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aq
	aX = *(*float64)(unsafe.Add(a, uint32(c)+2760))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aX
m:
	if p&255 == 0 {
		goto n
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	Fn1565(m, b+352, b+176, 69016, b+160, 1441088, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2800)) = uint8(U)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	aA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	Fn1723(m, l7, b+144, b+128, b+112, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2800)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(c)+2792)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	aZ = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aZ
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = base.I64_extend_i32_u(f) & 255
	if 1 < uint32((f+-1)&255) {
		goto o
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+400))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto d
	}
e:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn127(m, b+352, l1, b)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		aQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
		aR = *(*int64)(unsafe.Add(a, uint32(l7)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aR
		m.G0 = b + 2480
		return
	}
a:
	return
n:
	Fn2538(m, 42, 67144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2538(m, 42, 67144)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if k == 0 {
		goto p
	}
	goto c
g:
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2784)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ar
	aY = *(*float64)(unsafe.Add(a, uint32(c)+2776))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aY
	goto m
d:
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	Fn126(m, l7, l1, b+64, b+48, b+32, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto e
o:
	if f&255 == 0 {
		goto e
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	X = Fn2524(m, b+80)
	a = m.M
	if X == 0 {
		goto e
	}
	goto d
	goto d
}
func Fn201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, G, c, H, I, J, K, L, N, O, P, Q, R int32
	var S, d, T, e, f, U, V, W, X, g, Y, h, i, Z, aa, ab int32
	var j, ac, k, l, ad, ae int32
	var af, n, ag, ah, ai, aj, o, p, ak, al, am, an, ao, q, ap, aq int64
	var ar, as, r, s, at, au, av, aw, ax, t, ay, az, aA, aB, u, v int64
	var aC, aD, aE, aF, aG, aH, w, aI, aJ, aK, aL, aM, aN, x, aO, aP int64
	var y, aQ, aR, z int64
	var aS, aT, A, aU, aV, aW, B, aX, aY, aZ, C, a0, a1, a2, a3 float64
	D = m.G0
	b = D - 2352
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(E-(b+288)) < 131073 {
		goto e
	}
	Fn937(m, b+288)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	c = G + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	aS = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	aT = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = aT
	if n != 1 {
		goto g
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
h:
	A = *(*float64)(unsafe.Add(a, uint32(b)+256))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1872)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(c)+1864)) = base.F64_add(A, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = A
	aU = *(*float64)(unsafe.Add(a, uint32(c)+1896))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aU
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1904)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	Fn1719(m, b+2336, b+192, b+176, b+160)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	aV = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	aW = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = aW
	if q != 1 {
		goto i
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
j:
	B = *(*float64)(unsafe.Add(a, uint32(b)+224))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1872)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(c)+1864)) = base.F64_add(B, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = B
	aX = *(*float64)(unsafe.Add(a, uint32(c)+1912))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aX
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1920)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	at = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	Fn1719(m, b+2336, b+128, b+112, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	aY = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	aZ = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = aZ
	if t != 1 {
		goto k
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
f:
	C = *(*float64)(unsafe.Add(a, uint32(b)+224))
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1872)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+1864)) = base.F64_add(C, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = C
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+1928))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = a0
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1936)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	aC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	Fn1719(m, b+2336, b+64, b+48, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	Fn2649(m, b+272, b+16, 67288, 1414232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(c)+1896)) = a1
	w = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint8)(unsafe.Add(a, uint32(c)+1904)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto b
	}
	S = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d == S {
		goto b
	}
	if uint32(l1) < uint32(d) {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	e = int32(uint32(l1) >> 5)
	f = T + e&134217472 + e&224
	aI = *(*int64)(unsafe.Add(a, uint32(f)))
	aJ = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if aI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aJ^-1) == 0 {
		goto b
	}
l:
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(l1)>>9)))) = uint8(V)
b:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn2649(m, b+2336, b, 107672, 1414304)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aN
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(c)+1912)) = a2
	x = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint8)(unsafe.Add(a, uint32(c)+1920)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto c
	}
	X = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g == X {
		goto c
	}
	if uint32(l1) < uint32(g) {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	h = int32(uint32(l1) >> 5)
	i = Y + h&134217472 + h&224
	aO = *(*int64)(unsafe.Add(a, uint32(i)))
	aP = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if aO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aP^-1) == 0 {
		goto c
	}
m:
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(l1)>>9)))) = uint8(aa)
c:
	a3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+1928)) = a3
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+1936)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto d
	}
	ab = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j == ab {
		goto d
	}
	if uint32(l1) < uint32(j) {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	k = int32(uint32(l1) >> 5)
	l = ac + k&134217472 + k&224
	aQ = *(*int64)(unsafe.Add(a, uint32(l)))
	aR = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if aQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aR^-1) == 0 {
		goto d
	}
n:
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(l1)>>9)))) = uint8(ae)
d:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2352
	return
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	Fn1023(m, b+256, b+208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
i:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	Fn1023(m, b+224, b+144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto j
k:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	Fn1023(m, b+224, b+80)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn251(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, au, b, D, i, E, av, aw, F, G, r, j, ax, ay, az, aA int32
	var e, aB, H, aC, I, aD, aE, J, K, aF, aG, L, s, t, g, N int32
	var aH, aI, O, aJ, P, aK, Q, R, c, S, aL, aM, aN, T, aO, U int32
	var V, u, k, aP, aQ, aR, aS, l, aT, aU, n, W, X, Y, Z, o int32
	var aV, aa, aW, aX, d, aY, h, v, ab, w, aZ, a0, a1, x, y, z int32
	var a2, a3, ac, ad, a4, a5, a6, a7, a8, a9, ba, ae, bb, af, bc, ag int32
	var ah, bd, be, bf, bg, bh, ai, bi, aj, bj, bk, ak, al, A, am, an int32
	var bl, B, bm, bn int32
	var f, bo, bp, bq, br, bs, bt, bu, ao, ap, bv, aq, bw, bx, by, p int64
	var bz, bA, bB, bC, bD, bE, ar, bF, bG, bH, bI, as, q, bJ, bK, bL int64
	var bM, at int64
	var bN, bO, bP float64
	_, _, _, _, _ = aE, aG, aH, a6, a8
	C = 0
	au = m.G0
	b = au - 2464
	m.G0 = b
	D = -1
	i = C
	E = C
h:
	if D == 1 {
		c = i
		S = E
		goto c
	}
	if 33030144 <= uint32(b+400) {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(av-(b+400)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = i
	Fn937(m, b+400)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	F = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[15]))))
	r = F * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	if uint32(ax) <= uint32(j) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16]))) = j + G
	ay = *(*int32)(unsafe.Add(a, _consts[18]))
	az = 37
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(j)>>4)))) = uint8(az)
	e = j
j:
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aB+e))) = 0
	H = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	I = aC + e + H
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(H)
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aD+e)+4)) = 1
	aE = 0
	J = *(*int32)(unsafe.Add(a, _consts[19]))
	K = J + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = K
	aF = *(*int32)(unsafe.Add(a, _consts[20]))
	if J < aF {
		P = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = e
	aG = 0
	L = *(*int32)(unsafe.Add(a, _consts[19]))
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	if L <= s {
		N = s
		goto k
	}
	t = s
l:
	if t != 0 {
		goto m
	}
	g = 8
n:
	if g < L {
		t = g
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = g
	N = g
k:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[21]))
	O = Fn933(m, aI, N*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[21])) = O
	if O != 0 {
		goto o
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	m.G0 = b + 2464
	return
f:
	goto p
a:
	bk = int32(m.ExcTag)
	bM = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bk == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return
c:
	if S != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	Fn2649(m, b+384, b+136, 91304, 1147616)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	Fn2649(m, b+368, b+120, 4392, 1147688)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	Fn2649(m, b+320, b+104, 90664, 1147760)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	bu = *(*int64)(unsafe.Add(a, uint32(b)+328))
	bN = *(*float64)(unsafe.Add(a, uint32(b)+320))
	T = b + 336
	aO = 2
	U = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[15]))))
	u = U * 12
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	if uint32(aP) <= uint32(k) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16]))) = k + V
	aQ = *(*int32)(unsafe.Add(a, _consts[18]))
	aR = 7
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(k)>>4)))) = uint8(aR)
	l = k
u:
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_convert_i32_u(l)
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	n = aU + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(aO)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aT)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	W = l + 16
	X = 2147483647
	if uint32(W) < uint32(X) {
		goto v
	}
	Y = X
w:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = *(*float64)(unsafe.Add(a, uint32(b)+336))
	o = Z + base.I32_trunc_sat_f64_u(bO)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(bu)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = bN
	aV = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aV)
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[23])))
	if aa != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	aW = 0
	aX = m.G0
	d = aX - 32
	m.G0 = d
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[24])))
	v = Fn2609(m, h, h)
	a = m.M
	ab = h << 3
	if ab == aW {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*int32)(unsafe.Add(a, uint32(w+v)+4))
	base.MemoryCopy(m, w+aZ, w+91368, ab)
y:
	if h < 1 {
		goto z
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	x = 91368
	y = a0
	z = a1
A:
	ao = *(*int64)(unsafe.Add(a, uint32(z+x)))
	if ao&-8796093022208 != -1618481116086272 {
		ac = z
		goto B
	}
	a2 = Fn2618(m, base.I32_wrap_i64(ao))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(a2)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ap
	bv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bv
	Fn2615(m, v, y, d)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = a3
B:
	ad = y + 1
	if h != ad {
		x = x + 8
		y = ad
		z = ac
		goto A
	}
z:
	m.G0 = d + 32
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(v)
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	bw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	Fn1490(m, b+288, b+88, 1059920, b+72)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
C:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	bz = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	bB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	Fn1723(m, b+256, b+56, b+40, b+24, b+8)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = a7 + -1
	goto f
i:
	aA = Fn2540(m, G, 37)
	a = m.M
	e = aA
	goto j
e:
	aK = *(*int32)(unsafe.Add(a, _consts[21]))
	Q = aK + P*164 + -164
	R = b + 220
	if R == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	c = e
	S = 0
	goto c
o:
	aJ = *(*int32)(unsafe.Add(a, _consts[19]))
	P = aJ
	goto e
m:
	g = t << 1
	goto n
D:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = a9 + -1
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = ba + c
	bP = *(*float64)(unsafe.Add(a, _consts[25]))
	*(*float64)(unsafe.Add(a, uint32(ae)+8)) = bP
	ar = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*uint8)(unsafe.Add(a, uint32(ae)+16)) = uint8(ar)
	if uint32(base.I32_wrap_i64(ar)) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	bb = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	if af == bb {
		goto b
	}
	if uint32(c) < uint32(af) {
		goto E
	}
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = int32(uint32(c) >> 5)
	ah = bc + ag&134217472 + ag&224
	bF = *(*int64)(unsafe.Add(a, uint32(ah)))
	bG = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	if bF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bG^-1) == 0 {
		goto b
	}
E:
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(c)>>9)))) = uint8(be)
b:
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	bH = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bI
	Fn2649(m, b+384, b+200, 67208, 1147832)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[13]))
	ai = Fn2518(m, bg, 6)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = ai + bi
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aj))) = bh + 503
	as = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	bL = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn1716(m, b+224, b+184, b+168, b+152)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto f
t:
	aS = Fn2540(m, V, 7)
	a = m.M
	l = aS
	goto u
v:
	Y = W
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(aa)
	goto C
q:
	ak = int32(bM)
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	A = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = b + 220
	an = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if an == 0 {
		goto g
	}
	if am == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if bl == am {
		goto F
	}
	B = 0
G:
	if B != 0 {
		bm = *(*int32)(unsafe.Add(a, uint32(b)+2460))
		D = B
		i = bm
		E = al
		goto h
	}
	Fn21(m, A, al)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	B = an
	goto G
}
func Fn257(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, Q, R, S, c, T, U, V, n, o, p, W, X, Y, Z int32
	var aa, q, ab, r, s, ac, ad, ae, af, t, ag, u, v, ah, ai, aj int32
	var w, ak, x, y, al, am, an, ao int32
	var e, ap, z, g, aq, ar, as, at, au, av, aw, ax, ay, A, az, aA int64
	var aB, aC, aD, B, C, aE, aF, D, E, F, aG, aH, aI, h, aJ, aK int64
	var aL, aM, G, i, j, aN, aO, f, aP, k, aQ, aR, H int64
	var I, d, J, l, K, aS, aT, L, N, O, aU float64
	P = m.G0
	b = P - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(Q-(b+240)) < 131073 {
		goto d
	}
	Fn937(m, b+240)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	c = S + l1
	I = base.F64_convert_i32_u(l1)
	g = z & 4294967295
e:
	if base.I32_wrap_i64(g) != 9 {
		goto i
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	Fn1133(m, b+208, b+144)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
j:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if aw == 1 {
		n = b + 208
		goto k
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	Fn1035(m, b+176, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = b + 176
k:
	d = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
m:
	if p&32768 == 0 {
		goto n
	}
	aS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aS
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	az = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	aB = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	Fn258(m, b+176, l1, b+112, b+96)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2288
	return
a:
	return
f:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3360)))
	if an != 1 {
		goto b
	}
	aU = *(*float64)(unsafe.Add(a, uint32(c)+3352))
	if base.F64_ne(aU, float64(0)) != 0 {
		goto b
	}
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3360)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(c)+3352)) = 4617315517961601024
	goto b
i:
	as = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	Fn2649(m, b+176, b+160, 32952, 1371824)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	goto j
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		o = 0
		goto o
	}
	J = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), J)), d)
	if base.F64_lt(l, float64(0)) != 0 {
		goto p
	}
	K = l
q:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
o:
	p = o
	goto m
p:
	K = base.F64_add(l, J)
	goto q
n:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	Fn2649(m, b+176, b+80, 4488, 1371896)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l2))) = C
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	Fn2649(m, b+176, b+64, 87624, 1401056)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	aT = *(*float64)(unsafe.Add(a, uint32(c)+2616))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aT
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2624)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	aG = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	aI = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	Fn41(m, b+176, l1, b+48, b+32, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+176))
	h = int64(*(*uint32)(unsafe.Add(a, uint32(b)+184)))
	if h != 7 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(L) == 0 {
		goto s
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = I
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = L
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto b
	}
	aa = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if q == aa {
		goto g
	}
	if uint32(l1) < uint32(q) {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	r = int32(uint32(l1) >> 5)
	s = ab + r&134217472 + r&224
	aJ = *(*int64)(unsafe.Add(a, uint32(s)))
	aK = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if aJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aK^-1) == 0 {
		goto g
	}
t:
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(l1)>>9)))) = uint8(ad)
g:
	goto b
s:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn2649(m, b+176, b, 87608, 1401128)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	i = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 37
	N = *(*float64)(unsafe.Add(a, uint32(b)+224))
	j = i & 4294967295
	if j != 7 {
		goto u
	}
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto v
	}
u:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = N
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto b
	}
	af = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if t == af {
		goto h
	}
	if uint32(l1) < uint32(t) {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	u = int32(uint32(l1) >> 5)
	v = ag + u&134217472 + u&224
	aN = *(*int64)(unsafe.Add(a, uint32(v)))
	aO = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if aN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aO^-1) == 0 {
		goto h
	}
w:
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(l1)>>9)))) = uint8(ai)
h:
	goto b
v:
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = uint8(f)
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aP
	O = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	k = f & 4294967295
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto c
	}
	aj = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if w == aj {
		goto c
	}
	if uint32(l1) < uint32(w) {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	x = int32(uint32(l1) >> 5)
	y = ak + x&134217472 + x&224
	aQ = *(*int64)(unsafe.Add(a, uint32(y)))
	aR = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if aQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aR^-1) == 0 {
		goto c
	}
x:
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(l1)>>9)))) = uint8(am)
c:
	if k != 7 {
		g = k
		goto e
	}
	if base.I32_trunc_sat_f64_u(O) != 0 {
		g = k
		goto e
	}
	goto f
	goto f
}
func Fn285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var K, b, L, N, O, P, q, Q, r, s, j, g, R, S, T, U int32
	var h, V, W, i, t, u, v, w, c, X, Y, x, Z, aa, d, ab int32
	var f, k, y, l, ac, ad, ae, n, o, p, af, ag, z, A, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var e, at, au, av, aw, ax, ay, az, aA, aB, B, C, D, aC, E, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, F, G, aO, aP, H, I int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, J int64
	var a8, a9, ba, bb, bc, bd, be float64
	K = m.G0
	b = K - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(L-(b+432)) < 131073 {
		goto b
	}
	Fn937(m, b+432)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	Fn2649(m, b+416, b+288, 87736, 1420064)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+424))
	switch P {
	case 0:
		goto c
	default:
	case 7:
		goto d
	}
e:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	Fn1565(m, b+400, b+208, 109792, b+192, 1420208, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = F
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	Fn1565(m, b+336, b+176, 109464, b+160, 1420280, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	Fn1565(m, b+336, b+144, 109768, b+128, 1420352, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	Fn1565(m, b+336, b+112, 109808, b+96, 1420424, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	Fn1565(m, b+336, b+80, 109480, b+64, 1420496, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	Fn1565(m, b+336, b+48, 109648, b+32, 1420568, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	Fn1565(m, b+384, b+16, 109744, b, 1420640, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2480
	return
a:
	return
g:
	Fn2538(m, 42, 67144)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2538(m, 42, 67144)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(a8) != 0 {
		goto e
	}
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	a9 = *(*float64)(unsafe.Add(a, uint32(l6)))
	ba = *(*float64)(unsafe.Add(a, uint32(l5)))
	bb = *(*float64)(unsafe.Add(a, uint32(l3)))
	bc = *(*float64)(unsafe.Add(a, uint32(l4)))
	bd = *(*float64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	q = b + 384
	Q = 7
	r = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[15]))))
	j = r * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	if uint32(R) <= uint32(g) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16]))) = g + s
	S = *(*int32)(unsafe.Add(a, _consts[18]))
	T = 7
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(g)>>4)))) = uint8(T)
	h = g
i:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(h)
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	i = W + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(Q)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	t = h + 16
	u = 2147483647
	if uint32(t) < uint32(u) {
		goto j
	}
	v = u
k:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*float64)(unsafe.Add(a, uint32(b)+384))
	c = w + base.I32_trunc_sat_f64_u(be)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aA)
	X = 263
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(ax)
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = B
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bd
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = B
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bc
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bb
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = ba
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = a9
	Y = 7
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Y)
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[34])))
	if x != 0 {
		goto l
	}
	Z = 0
	aa = m.G0
	d = aa - 32
	m.G0 = d
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[35])))
	k = Fn2609(m, f, f)
	a = m.M
	y = f << 3
	if y == Z {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(l+k)+4))
	base.MemoryCopy(m, l+ac, l+110504, y)
m:
	if f < 1 {
		goto n
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	n = 110504
	o = ad
	p = ae
o:
	C = *(*int64)(unsafe.Add(a, uint32(p+n)))
	if C&-8796093022208 != -1618481116086272 {
		z = p
		goto p
	}
	af = Fn2618(m, base.I32_wrap_i64(C))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(af)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = D
	aC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aC
	Fn2615(m, k, o, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	z = ag
p:
	A = o + 1
	if f != A {
		n = n + 8
		o = A
		p = z
		goto o
	}
n:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(k)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	Fn1490(m, b+336, b+272, 1072520, b+256)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
q:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if ai == 0 {
		goto g
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	Fn1565(m, b+368, b+240, 87736, b+224, 1420136, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto f
h:
	U = Fn2540(m, s, 7)
	a = m.M
	h = U
	goto i
j:
	v = t
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(x)
	goto q
}
func Fn288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var z, a, A, B, C, e, D, E, h, F, G, f, H, I, J, K int32
	var L, N int32
	var c, i, O, P, Q, j, k, d, l, R, S, T, U, V, W, X int64
	var Y, Z, n, o, aa, ab, ac, ad, p, ae, af, q, ag, ah, ai, aj int64
	var g, ak, al, am, r, s, t, u, an, ao, ap, aq, ar, as, at, au int64
	var v int64
	var av, aw, w, ax, ay, x, y float64
	z = m.G0
	a = z - 2608
	m.G0 = a
	if 33030144 <= uint32(a+560) {
		goto d
	}
	A = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(A-(a+560)) < 131073 {
		goto d
	}
	Fn937(m, a+560)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	C = *(*int32)(unsafe.Add(b, _consts[0]))
	e = C + l1
	av = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = av
	i = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = i
	O = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	P = *(*int64)(unsafe.Add(b, uint32(l3)))
	Q = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = O
	Fn1717(m, a+544, a+320, a+304)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(a)+552))
	if E == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = 0
e:
	f = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if f < 6 {
		goto c
	}
	ay = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ay) == 0) != 0 {
		goto c
	}
	if f|128 == 195 {
		goto c
	}
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = n
	o = 4674136079861809152
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = o
	aa = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	Fn1161(m, a+528, a+192, a+176)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = p
	ae = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = af
	q = 4681177902081900544
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = p
	Fn1202(m, a+464, a+160, a+144)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aj
	Fn1720(m, a+400, a+128, a+112)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = g
	ak = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ak
	if 1 < uint64(g+-1) {
		goto i
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+528))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		goto b
	}
f:
	v = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(b, uint32(l0))) = v
	m.G0 = a + 2608
	return
a:
	return
g:
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = 2
	aw = *(*float64)(unsafe.Add(b, uint32(a)+544))
	h = base.I32_trunc_sat_f64_u(aw)
	if h != 0 {
		goto j
	}
	w = float64(1)
k:
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = w
	if h != 0 {
		goto e
	}
	j = 4678158093396213760
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = j
	k = 6
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = k
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = d
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = d
	R = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = R
	ax = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	Fn1403(m, a+480, a+288, a+272, a+256)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = X
	Fn1719(m, a+400, a+240, a+224, a+208)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = Z
	goto e
j:
	w = float64(0)
	goto k
c:
	ac = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ad
	goto h
b:
	r = 1
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = r
	s = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = s
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = t
	u = 2
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = u
	an = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	Fn289(m, a+400, l1, a+80, a+64, a+48, a+32)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a))) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = au
	Fn1741(m, a+400, a+16, a)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
i:
	if g == 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = am
	K = Fn2524(m, a+96)
	b = m.M
	if K != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn322(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, R, S, o, c, p, d, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, q, r, aj, ak, al, s, am, t int32
	var u, an, ao, v, w, x, i, g, ap, aq, ar, as, f, at, y, h int32
	var z, A, au, B, av, C, D, aw, ax, ay, j, az, aA, aB, aC, E int32
	var aD, aE, aF, aG int32
	var e, F, G, H, I, J, aH, aI, K, aJ, aK, aL, aM, L, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, k, aV, aW, aX, aY, aZ, a0, N, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var l, bc, n, bd, be, O, bf, bg, P, bh, bi, bj, bk, bl, bm float64
	Q = m.G0
	b = Q - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(R-(b+288)) < 131073 {
		goto b
	}
	Fn937(m, b+288)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	c = o + l1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2896)))
	F = base.I64_extend_i32_u(p)
	G = F & 255
	l = *(*float64)(unsafe.Add(a, uint32(c)+2888))
	if F&127 != 67 {
		r = p
		H = G
		n = l
		goto j
	}
	d = base.I32_trunc_sat_f64_u(l)
	T = *(*int32)(unsafe.Add(a, _consts[38]))
	if T != d {
		goto k
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = U
k:
	V = *(*int32)(unsafe.Add(a, _consts[40]))
	if V != d {
		goto l
	}
	W = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = W
l:
	X = *(*int32)(unsafe.Add(a, _consts[42]))
	if X != d {
		goto m
	}
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = Y
m:
	Z = *(*int32)(unsafe.Add(a, _consts[44]))
	if Z != d {
		goto n
	}
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = aa
n:
	ab = *(*int32)(unsafe.Add(a, _consts[46]))
	if ab != d {
		goto o
	}
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = ac
o:
	ad = *(*int32)(unsafe.Add(a, _consts[48]))
	if ad != d {
		goto p
	}
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = ae
p:
	af = *(*int32)(unsafe.Add(a, _consts[50]))
	if af != d {
		goto q
	}
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = ag
q:
	ah = *(*int32)(unsafe.Add(a, _consts[52]))
	if ah != d {
		goto r
	}
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = ai
r:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2896)))
	bc = *(*float64)(unsafe.Add(a, uint32(c)+2888))
	r = q
	H = base.I64_extend_i32_u(q) & 255
	n = bc
j:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = n
	if r&255 != 1 {
		goto s
	}
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2896)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(c)+2888)) = base.F64_add(n, float64(1))
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2912)))
	if v != 7 {
		j = v
		goto d
	}
	be = *(*float64)(unsafe.Add(a, uint32(c)+2904))
	if base.I32_trunc_sat_f64_u(be) != 0 {
		j = 7
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[15]))))
	i = w * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	if uint32(ap) <= uint32(g) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16]))) = g + x
	aq = *(*int32)(unsafe.Add(a, _consts[18]))
	ar = 72
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(g)>>4)))) = uint8(ar)
	f = g
u:
	at = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	h = y + f
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	z = f + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	base.MemoryFill(m, y+z, int32(0), int32(32))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(o+f))) = A
	O = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = O
	*(*float64)(unsafe.Add(a, uint32(c)+2904)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 72
	au = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+2912)) = uint8(au)
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if B == A {
		goto e
	}
	if uint32(l1) < uint32(B) {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	C = int32(uint32(l1) >> 5)
	D = av + C&134217472 + C&224
	aL = *(*int64)(unsafe.Add(a, uint32(D)))
	aM = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if aL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aM^-1) == 0 {
		goto e
	}
v:
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(l1)>>9)))) = uint8(ax)
e:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2912)))
	j = ay
d:
	bf = *(*float64)(unsafe.Add(a, uint32(c)+2904))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = bf
	L = base.I64_extend_i32_u(j) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	aN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	Fn318(m, b+192, l1, b+128, b+112, b+96)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aT
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	bg = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = bg
	P = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
	if k != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(P) != 0 {
		goto f
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	Fn2649(m, b+192, b+64, 87736, 1133792)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
w:
	bh = *(*float64)(unsafe.Add(a, uint32(b)+192))
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+200)))
	if base.I32_wrap_i64(aY) != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(bh) != 0 {
		goto g
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	Fn2649(m, b+240, b+48, 87624, 1133936)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a1
	bi = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = bi
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = base.I64_extend_i32_u(E) & 255
	if base.I32_wrap_i64(N) != 7 {
		goto x
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(bj) == 0 {
		goto y
	}
x:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	Fn2649(m, b+208, b+32, 87736, 1134008)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aE != 7 {
		goto h
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(bk) != 0 {
		goto h
	}
y:
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2768)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	bl = *(*float64)(unsafe.Add(a, uint32(c)+2760))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = bl
z:
	if E&255 == 0 {
		goto A
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	Fn1565(m, b+192, b+16, 69016, b, 1134080, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
g:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	m.G0 = b + 2336
	return
a:
	return
s:
	I = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	aH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn1038(m, b+192, b+160, b+144)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+192))
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(c)+2896)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+2888)) = bd
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto c
	}
	al = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if s == al {
		goto i
	}
	if uint32(l1) < uint32(s) {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	t = int32(uint32(l1) >> 5)
	u = am + t&134217472 + t&224
	aJ = *(*int64)(unsafe.Add(a, uint32(u)))
	aK = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if aJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aK^-1) == 0 {
		goto i
	}
B:
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(l1)>>9)))) = uint8(ao)
i:
	goto c
t:
	as = Fn2540(m, x, 72)
	a = m.M
	f = as
	goto u
f:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	aX = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	Fn2649(m, b+192, b+80, 4208, 1133864)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto w
A:
	Fn2538(m, 42, 67144)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2784)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	bm = *(*float64)(unsafe.Add(a, uint32(c)+2776))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = bm
	goto z
}
func Fn347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, J, K, L, c, N, O, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, g, aa, h, i, ab, ac, ad int32
	var e, ae, af, ag, ah, ai, aj, j float64
	var k, l, ak, al, n, o, p, q, am, an, ao, ap, r, s, t, u int64
	var v, w, x, y, aq, ar, as, at, z, A, B, C, D, E, F, G int64
	var au, av, aw, ax, f, d, ay, az, aA, aB, aC, H int64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(J-(b+512)) < 131073 {
		goto c
	}
	Fn937(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = e
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	c = L + l1
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	k = 4681999237267849216
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	Fn1544(m, b+496, b+304, -731454806)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	Fn2649(m, b+464, b+288, 81944, 1314224)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = ae
	n = *(*int64)(unsafe.Add(a, uint32(b)+472))
	af = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = af
	o = 4682000336779476992
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	am = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	Fn1723(m, b+464, b+272, b+256, b+240, b+224)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 4681999237267849216
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	Fn1544(m, b+464, b+208, -731454806)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	Fn2649(m, b+464, b+192, 81944, 1314296)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = ag
	v = *(*int64)(unsafe.Add(a, uint32(b)+472))
	ah = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = e
	w = 4682011881651568640
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	Fn1723(m, b+368, b+176, b+160, b+144, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	z = 4681999237267849216
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	Fn1544(m, b+368, b+112, -731454806)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	Fn2649(m, b+368, b+96, 81944, 1314368)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = ai
	D = *(*int64)(unsafe.Add(a, uint32(b)+376))
	aj = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aj
	E = 4682020677744590848
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	av = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	Fn1723(m, b+368, b+80, b+64, b+48, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = e
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if f != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto b
	}
d:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	ay = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	Fn1727(m, b+368, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	Z = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g == Z {
		goto b
	}
	if uint32(l1) < uint32(g) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	h = int32(uint32(l1) >> 5)
	i = aa + h&134217472 + h&224
	az = *(*int64)(unsafe.Add(a, uint32(i)))
	aA = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if az&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aA^-1) == 0 {
		goto b
	}
e:
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(l1)>>9)))) = uint8(ac)
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto f
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
g:
	m.G0 = b + 2560
	return
a:
	return
f:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto g
}
func Fn412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, N, O, P, Q, p, R, q, r, i, f, S, T, U, V int32
	var g, W, X, h, s, t, u, v, d, Y, w, Z, aa, c, ab, e int32
	var j, x, k, ac, ad, ae, l, n, o, af, ag, y, z, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var A, az, aA, aB, aC, aD, aE, aF, aG, B, C, aH, D, aI, aJ, aK int64
	var aL, aM, aN, aO, E, F, G, H, aP, aQ, aR, aS, I, J, aT, aU int64
	var aV, K, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be int64
	var bf, bg, bh float64
	L = m.G0
	b = L - 4544
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(N-(b+368)) < 131073 {
		goto b
	}
	Fn937(m, b+368)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	Fn2649(m, b+352, b+272, 87800, 1458512)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	Fn2649(m, b+2496, b+256, 70600, 1458584)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	p = b + 320
	R = 2
	q = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[15]))))
	i = q * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	if uint32(S) <= uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16]))) = f + r
	T = *(*int32)(unsafe.Add(a, _consts[18]))
	U = 7
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(f)>>4)))) = uint8(U)
	g = f
e:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(g)
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	h = X + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(R)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(W)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	s = g + 16
	t = 2147483647
	if uint32(s) < uint32(t) {
		goto f
	}
	u = t
g:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+320))
	d = v + base.I32_trunc_sat_f64_u(bg)
	bh = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bh
	aG = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bf
	Y = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(Y)
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[55])))
	if w != 0 {
		goto h
	}
	Z = 0
	aa = m.G0
	c = aa - 32
	m.G0 = c
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[56])))
	j = Fn2609(m, e, e)
	a = m.M
	x = e << 3
	if x == Z {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(k+j)+4))
	base.MemoryCopy(m, k+ac, k+111688, x)
i:
	if e < 1 {
		goto j
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	l = 111688
	n = ad
	o = ae
k:
	B = *(*int64)(unsafe.Add(a, uint32(o+l)))
	if B&-8796093022208 != -1618481116086272 {
		y = o
		goto l
	}
	af = Fn2618(m, base.I32_wrap_i64(B))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(af)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	aH = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aH
	Fn2615(m, j, n, c)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	y = ag
l:
	z = n + 1
	if e != z {
		l = l + 8
		n = z
		o = y
		goto k
	}
j:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(j)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	aI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	Fn1490(m, b+2496, b+240, 1073888, b+224)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
m:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	Fn2649(m, b+304, b+208, 87800, 1458656)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aO
	if 33030144 <= uint32(b+2496) {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(aj-(b+2496)) < 131073 {
		goto c
	}
	Fn937(m, b+2496)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = E
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = F
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = G
	H = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	aP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	Fn809(m, b+2416, l1, b+192, b+176, b+160, b+144)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if am == 0 {
		goto n
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = J
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	Fn1565(m, b+2448, b+128, 87840, b+112, 1409912, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aV
	K = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(l3))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	Fn2649(m, b+336, b+96, 69560, 1458728)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if ap == 0 {
		goto o
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	Fn1565(m, b+2496, b+80, 69560, b+64, 1458800, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 0 {
		goto p
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	Fn1565(m, b+2496, b+48, 87640, b+32, 1458872, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a8
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at == 0 {
		goto q
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn1565(m, b+2496, b+16, 4488, b, 1458944, 1)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
		be = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = be
		m.G0 = b + 4544
		return
	}
a:
	return
d:
	V = Fn2540(m, r, 7)
	a = m.M
	g = V
	goto e
f:
	u = s
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(w)
	goto m
q:
	Fn2538(m, 42, 67144)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2538(m, 42, 67144)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2538(m, 42, 67144)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2538(m, 42, 67144)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, o, c, g, O, h, k, P, p, q, r, Q, R int32
	var s, d, S, i, l, T, t, u, v, U, V, w, W, x, y, X int32
	var Y, Z, aa, ab, ac, ad, z, ae, af, ag int32
	var j, ah, ai, aj, ak, n, A, B, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, C, D, E, F, e, f, aA, aB, G int64
	var H, I, aC, aD, aE, aF, aG, J int64
	var aH, aI, aJ, aK, aL float64
	K = m.G0
	b = K - 2448
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(L-(b+368)) < 131073 {
		goto c
	}
	Fn937(m, b+368)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*float64)(unsafe.Add(a, uint32(l3)))
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ah == 7 {
		goto f
	}
	g = o
g:
	if g == 0 {
		h = o
		goto h
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = O
h:
	if h == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[57])))
	if int32(uint32(k)>>16) != h {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	p = c + P
	q = k & 65535
	r = q << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ai
	aI = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aI
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	if base.I32_wrap_i64(n) != 7 {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(aJ) == 0 {
		goto k
	}
j:
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 0
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = B
	s = 0
	aK = *(*float64)(unsafe.Add(a, uint32(l3)))
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if al == B {
		goto m
	}
	d = s
n:
	if d == 0 {
		i = s
		goto o
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	i = S
o:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[58])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	t = c + T
	u = l & 65535
	v = u << 3
	*(*int64)(unsafe.Add(a, uint32(t+v+l&65528)+8)) = 0
	U = 7
	*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))) = uint8(U)
	V = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if w == V {
		goto b
	}
	if uint32(d) < uint32(w) {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	x = int32(uint32(d) >> 5)
	y = W + x&134217472 + x&224
	am = *(*int64)(unsafe.Add(a, uint32(y)))
	an = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if am&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(an^-1) == 0 {
		goto b
	}
p:
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(d)>>9)))) = uint8(Y)
b:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	Fn2649(m, b+336, b+160, 72488, 1306448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	Fn2649(m, b+2432, b+144, 70904, 1306520)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	E = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	Fn767(m, b+2432, l1, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn394(m, b+2432, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	z = c + l1
	aL = *(*float64)(unsafe.Add(a, uint32(z)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aL
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	I = int64(*(*uint8)(unsafe.Add(a, uint32(z)+752)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	aE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn1719(m, b+2432, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
k:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto q
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
r:
	m.G0 = b + 2448
	return
a:
	return
f:
	g = base.I32_trunc_sat_f64_u(aH)
	goto g
d:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	Fn1559(m, b+2432, b+208, 105040, 1306304)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto i
l:
	Fn2538(m, 42, 67144)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d = base.I32_trunc_sat_f64_u(aK)
	goto n
e:
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	Fn1565(m, b+2432, b+192, 105040, b+176, 1306376, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
q:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto r
}
func Fn442(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, b, ae, af, ag, t, u, v, w, ah, x, y, ai, z, A, B int32
	var j, aj, C, D, ak, E, F, al, G, H, I, am, J, K, L int32
	var k, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE int64
	var e, N, l, O, aF, aG, c, P, n, Q, R, h, S, o, T, aH float64
	var aI, d, U, p, V, W, i, X, q, Y, f, Z, r, aa, g, ab float64
	var s, ac float64
	ad = m.G0
	b = ad - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(ae-(b+144)) < 131073 {
		goto c
	}
	Fn937(m, b+144)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
c:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if k == 1 {
		t = l1
		goto d
	}
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	Fn1035(m, b+128, b+96)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	t = b + 128
d:
	e = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
f:
	w = v & 42
	if w == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(w)
a:
	m.G0 = b + 2192
	return
b:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		u = 0
		goto h
	}
	N = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), N)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto i
	}
	O = l
j:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
h:
	v = u
	goto f
i:
	O = base.F64_add(l, N)
	goto j
g:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ap != 1 {
		goto k
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = aF
l:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
n:
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	Fn1035(m, b+112, b+64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+112))
	h = base.F64_neg(R)
	if base.F64_lt(base.F64_abs(R), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
p:
	B = A & y
	if base.I32_popcnt(B) != 1 {
		goto q
	}
	j = base.I32_ctz(B)
	switch j {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	default:
	}
	if uint32(j+-8) < 10 {
		goto z
	}
	if uint32(j+-18) < 4 {
		goto A
	}
	switch j + -22 {
	case 0, 1, 2, 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	default:
	}
q:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto a
k:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	Fn1035(m, b+128, b+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = aG
	goto l
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		x = 0
		goto H
	}
	P = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), P)), c)
	if base.F64_lt(n, float64(0)) != 0 {
		goto I
	}
	Q = n
J:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
H:
	y = x
	goto n
I:
	Q = base.F64_add(n, P)
	goto J
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		z = 0
		goto K
	}
	S = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), S)), h)
	if base.F64_lt(o, float64(0)) != 0 {
		goto L
	}
	T = o
M:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
K:
	A = z
	goto p
L:
	T = base.F64_add(o, S)
	goto M
G:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4737786807993761792
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4733283208366391296
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4728779608739020800
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4724276009111650304
	goto a
B:
	if k == 1 {
		J = l1
		goto N
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn1035(m, b+128, b+48)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	J = b + 128
N:
	g = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(L & 62914560)
	goto a
A:
	if k == 1 {
		G = l1
		goto Q
	}
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	Fn1035(m, b+128, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	G = b + 128
Q:
	f = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(I & 3932160)
	goto a
z:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if au != 1 {
		goto T
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = aH
U:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
W:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn1035(m, b+112, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+112))
	i = base.F64_neg(W)
	if base.F64_lt(base.F64_abs(W), float64(9.223372036854776e+18)) == 0 {
		goto X
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(F & D)
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4638707616191610880
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4634204016564240384
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4629700416936869888
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4625196817309499392
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4620693217682128896
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4616189618054758400
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4611686018427387904
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto a
T:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	Fn1035(m, b+128, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+128))
	d = aI
	goto U
V:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		C = 0
		goto Z
	}
	U = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), U)), d)
	if base.F64_lt(p, float64(0)) != 0 {
		goto aa
	}
	V = p
ab:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
Z:
	D = C
	goto W
aa:
	V = base.F64_add(p, U)
	goto ab
X:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		E = 0
		goto ac
	}
	X = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), X)), i)
	if base.F64_lt(q, float64(0)) != 0 {
		goto ad
	}
	Y = q
ae:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
ac:
	F = E
	goto Y
ad:
	Y = base.F64_add(q, X)
	goto ae
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		H = 0
		goto af
	}
	Z = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), Z)), f)
	if base.F64_lt(r, float64(0)) != 0 {
		goto ag
	}
	aa = r
ah:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
af:
	I = H
	goto S
ag:
	aa = base.F64_add(r, Z)
	goto ah
O:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		K = 0
		goto ai
	}
	ab = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ab)), g)
	if base.F64_lt(s, float64(0)) != 0 {
		goto aj
	}
	ac = s
ak:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
ai:
	L = K
	goto P
aj:
	ac = base.F64_add(s, ab)
	goto ak
}
func Fn468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ak, b, al, am, x, c, d, an, k, r, ao, y, z, A, B, ap int32
	var C, aq, D, E, ar, as, at, F, e, au, l, s, av, G, H, I int32
	var J, aw, K, ax, L, N, ay, az, aA, n, t, O, f, aB, o, u int32
	var aC, P, Q, R, S, aD, T, aE, U, V, aF, aG, aH, aI, W, g int32
	var aJ, p, v, aK, X, Y, Z, aa, aL, ab, aM, ac, ad, aN, aO, aP int32
	var aQ, aR int32
	var w, aS, ae, aT, aU, aV, aW, aX, aY, aZ, af, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, h, bd, be, bf, i, bg, bh, bi int64
	var bj, bk, bl, bm, bn, ag int64
	var bo, bp, bq, br, ah, bs, ai, j, aj, bt, q float64
	ak = m.G0
	b = ak - 2240
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(al-(b+144)) < 131073 {
		goto g
	}
	Fn937(m, b+144)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
g:
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(w) == 0 {
		goto m
	}
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = *(*float64)(unsafe.Add(a, uint32(l3)))
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aS == 7 {
		goto n
	}
	d = x
o:
	if d == 0 {
		k = x
		goto p
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = an
p:
	if k == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[59])))
	if int32(uint32(r)>>16) != k {
		goto h
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	y = c + ao
	z = r & 65535
	A = 3
	B = z << (uint(A) % 32)
	bp = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(y+B+r&65528)+8)) = bp
	*(*uint8)(unsafe.Add(a, uint32(y+z+B&524224))) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < uint32(A) {
		goto b
	}
	ap = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if C == ap {
		goto b
	}
	if uint32(d) < uint32(C) {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	D = int32(uint32(d) >> 5)
	E = aq + D&134217472 + D&224
	aT = *(*int64)(unsafe.Add(a, uint32(E)))
	aU = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if aT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(aU^-1) == 0 {
		goto b
	}
q:
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(d)>>9)))) = uint8(as)
b:
	F = 0
	bq = *(*float64)(unsafe.Add(a, uint32(l3)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aZ == 7 {
		goto r
	}
	e = F
s:
	if e == 0 {
		l = F
		goto t
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	l = au
t:
	if l == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[60])))
	if int32(uint32(s)>>16) != l {
		goto i
	}
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	av = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	G = c + av
	H = s & 65535
	I = 3
	J = H << (uint(I) % 32)
	br = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(G+J+s&65528)+8)) = br
	*(*uint8)(unsafe.Add(a, uint32(G+H+J&524224))) = uint8(af)
	if uint32(base.I32_wrap_i64(af)) < uint32(I) {
		goto c
	}
	aw = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if K == aw {
		goto c
	}
	if uint32(e) < uint32(K) {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	L = int32(uint32(e) >> 5)
	N = ax + L&134217472 + L&224
	a0 = *(*int64)(unsafe.Add(a, uint32(N)))
	a1 = *(*int64)(unsafe.Add(a, uint32(N)+16))
	if a0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(a1^-1) == 0 {
		goto c
	}
u:
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(e)>>9)))) = uint8(az)
c:
	n = c + l1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+32)))
	ah = *(*float64)(unsafe.Add(a, uint32(n)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(t) & 255
	O = 0
	bs = *(*float64)(unsafe.Add(a, uint32(l3)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a6 == 7 {
		goto v
	}
	f = O
w:
	if f == 0 {
		o = O
		goto x
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	o = aB
x:
	if o == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[61])))
	if int32(uint32(u)>>16) != o {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	P = c + aC
	Q = u & 65535
	R = 3
	S = Q << (uint(R) % 32)
	*(*float64)(unsafe.Add(a, uint32(P+S+u&65528)+8)) = ah
	*(*uint8)(unsafe.Add(a, uint32(P+Q+S&524224))) = uint8(t)
	if uint32(t&255) < uint32(R) {
		goto d
	}
	aD = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if T == aD {
		goto d
	}
	if uint32(f) < uint32(T) {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	U = int32(uint32(f) >> 5)
	V = aE + U&134217472 + U&224
	a7 = *(*int64)(unsafe.Add(a, uint32(V)))
	a8 = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if a7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(a8^-1) == 0 {
		goto d
	}
y:
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(f)>>9)))) = uint8(aG)
d:
	ai = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = *(*float64)(unsafe.Add(a, uint32(l6)))
	h = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = j
	if 1 < uint64(h+-1) {
		goto z
	}
	aj = float64(0)
	if base.F64_gt(j, aj)|base.F64_lt(j, aj) != 1 {
		goto f
	}
	i = h
	q = j
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = ai
	W = 0
	if w == 7 {
		goto A
	}
	g = W
B:
	if g == 0 {
		p = W
		goto C
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	p = aJ
C:
	if p == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[62])))
	if int32(uint32(v)>>16) != p {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	X = c + aK
	Y = v & 65535
	Z = 3
	aa = Y << (uint(Z) % 32)
	*(*float64)(unsafe.Add(a, uint32(X+aa+v&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(X+Y+aa&524224))) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < uint32(Z) {
		goto e
	}
	aL = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	if ab == aL {
		goto e
	}
	if uint32(g) < uint32(ab) {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = int32(uint32(g) >> 5)
	ad = aM + ac&134217472 + ac&224
	bg = *(*int64)(unsafe.Add(a, uint32(ad)))
	bh = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if bg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(bh^-1) == 0 {
		goto e
	}
D:
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(g)>>9)))) = uint8(aO)
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 0 {
		goto E
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
F:
	m.G0 = b + 2240
	return
a:
	return
m:
	Fn2538(m, 42, 67144)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d = base.I32_trunc_sat_f64_u(bo)
	goto o
h:
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	Fn1565(m, b+2224, b+128, 68768, b+112, 1080296, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
r:
	e = base.I32_trunc_sat_f64_u(bq)
	goto s
i:
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	Fn1565(m, b+2224, b+96, 68784, b+80, 1080368, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
v:
	f = base.I32_trunc_sat_f64_u(bs)
	goto w
j:
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	Fn1565(m, b+2224, b+64, 68800, b+48, 1080440, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
f:
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(n)+48)))
	bt = *(*float64)(unsafe.Add(a, uint32(n)+40))
	i = bf
	q = bt
	goto k
z:
	if h == 0 {
		goto f
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	aI = Fn2524(m, b+32)
	a = m.M
	if aI != 0 {
		i = h
		q = j
		goto k
	}
	goto f
A:
	g = base.I32_trunc_sat_f64_u(ai)
	goto B
l:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	Fn1565(m, b+2224, b+16, 68808, b, 1080512, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
E:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto F
}
func Fn469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, s, t, d, e, u, v, w, x, y, z, A, B int32
	var C, D, f, g, h int32
	var c, E, i, F, G, H, I, J, K, j, L, N, O, P, Q, R int64
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, aA, aB, aC, aD int64
	var k, aE, aF, l, n, o, aG float64
	p = m.G0
	b = p - 2544
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(q-(b+480)) < 131073 {
		goto b
	}
	Fn937(m, b+480)
	a = m.M
	r = m.ExcPending
	if r != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	d = t + l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	k = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_extend_i32_u(e)
	if e == s {
		goto c
	}
	if e != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		goto c
	}
g:
	E = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	aE = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aE
	aF = *(*float64)(unsafe.Add(a, uint32(d)+40))
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = aF
	if i != 1 {
		goto h
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = G
i:
	l = *(*float64)(unsafe.Add(a, uint32(b)+352))
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_add(l, float64(1))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = l
	if e != 6 {
		goto j
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	Fn1541(m, b+336, b+208)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(j+-1) {
		goto k
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+336))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto d
	}
e:
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	Fn1723(m, b+400, b+80, b+64, b+48, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
l:
	au = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
m:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto n
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto f
	}
	if g&2147483519 == 67 {
		goto f
	}
	aG = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aG) != 0) != 0 {
		h = f
		goto o
	}
f:
	h = b
o:
	aA = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
p:
	m.G0 = b + 2544
	return
a:
	return
c:
	Fn2538(m, 42, 69496)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	H = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	Fn1023(m, b+352, b+320)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto i
j:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	Fn2649(m, b+368, b+304, 67064, 1467512)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	Fn2476(m, b+416, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto m
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Fn2649(m, b+384, b+176, 67064, 1084184)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	Fn2476(m, b+400, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto l
k:
	if j == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	w = Fn2524(m, b+192)
	a = m.M
	if w == 0 {
		goto e
	}
	goto d
n:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto p
}
func Fn583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, I, J, n, o, p, K, L, N, g, O, P, Q int32
	var q, R, S, r, T, U, V, s, t, u, W, X, Y, Z, aa, ab int32
	var ac int32
	var d, ad, ae, af, ag, ah, ai, aj, v, ak, j, c, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, w, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, h, aL, aM, x int64
	var e, y, k, z, A, aN, f, B, l, C, i, D, E float64
	F = m.G0
	b = F - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(G-(b+384)) < 131073 {
		goto b
	}
	Fn937(m, b+384)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	Fn2649(m, b+368, b+240, 87808, 1215872)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if af == 1 {
		n = b + 368
		goto e
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	Fn1035(m, b+352, b+224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = b + 352
e:
	e = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
g:
	if p&1024 == 0 {
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	Fn2649(m, b+352, b+208, 87640, 1215944)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+352))
	v = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(l5))) = A
	if base.I32_wrap_i64(v) != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto c
	}
h:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	g = N + l2
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	O = *(*int32)(unsafe.Add(a, _consts[13]))
	P = Fn2518(m, L, 6)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	q = P + Q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 605
	j = ak
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	Fn583(m, b+256, b+192, l2, b+176, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	Fn2649(m, b+256, b+128, 87584, 1216016)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+256))
	r = base.B2i32(ar == 1) & base.F64_eq(aN, float64(5))
	if r == 1 {
		goto i
	}
	i = base.F64_convert_i32_u(r)
	w = 2
j:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = i
	D = float64(0)
	if base.F64_gt(i, D)|base.F64_lt(i, D) != 1 {
		goto k
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	Fn2649(m, b+320, b+64, 87656, 1216160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+3920)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(g)+3912)) = 4607182418800017408
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn2649(m, b+304, b+48, 89344, 1216232)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	Fn1727(m, b+256, b+32, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+3920)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(g)+3912)) = 0
k:
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn2649(m, b+256, b, 87608, 1216304)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+256))
	h = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l5))) = E
	if base.I32_wrap_i64(h) != 7 {
		j = h
		goto d
	}
	if base.I32_trunc_sat_f64_u(E) != 0 {
		j = h
		goto d
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac == 0 {
		goto l
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
m:
	m.G0 = b + 2432
	return
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		o = 0
		goto n
	}
	y = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), y)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto o
	}
	z = k
p:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
n:
	p = o
	goto g
o:
	z = base.F64_add(k, y)
	goto p
i:
	if base.I32_wrap_i64(j) != 9 {
		goto q
	}
	as = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn1133(m, b+336, b+96)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
r:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if ay == 1 {
		s = b + 336
		goto s
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	Fn1035(m, b+256, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = b + 256
s:
	f = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
u:
	i = base.F64_convert_i32_u(u & 1024)
	w = 1
	goto j
q:
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	Fn2649(m, b+256, b+112, 32952, 1216088)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	goto r
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		t = 0
		goto v
	}
	B = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), B)), f)
	if base.F64_lt(l, float64(0)) != 0 {
		goto w
	}
	C = l
x:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
v:
	u = t
	goto u
w:
	C = base.F64_add(l, B)
	goto x
l:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto m
}
func Fn584(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, b, Z, aa, ab, c, ac, ad, t, u, v, l, ae, i, j, af int32
	var w, x, y, z, A, B, ag, ah, C, ai, D, E, aj, ak, al, am int32
	var an, ao, ap, aq, F, G, H, ar int32
	var f, I, as, at, au, av, aw, ax, ay, az, J, aA, K, aB, aC, L int64
	var aD, aE, aF, N, aG, aH, aI, aJ int64
	var aK, k, O, aL, d, P, n, Q, o, R, p, aM, e, S, q, T float64
	var g, U, r, V, aN, aO, h, W, s, X, aP float64
	Y = m.G0
	b = Y - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(Z-(b+240)) < 131073 {
		goto d
	}
	Fn937(m, b+240)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	c = ab + l1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	if ac != 1 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	if base.F64_ne(aK, float64(0)) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 37
	k = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = k
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	O = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = O
	if I == 1 {
		d = O
		goto e
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	Fn1035(m, b+2288, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	d = aL
e:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
g:
	v = u & 536870912
	if v != 0 {
		goto h
	}
	i = int32(uint32(v)>>29) ^ 1
c:
	if i == 0 {
		goto i
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(j)
	if j == 1 {
		e = p
		goto j
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	Fn1035(m, b+2288, b+96)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	e = aM
j:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
l:
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = uint8(y)
	z = x << (uint(y) % 32)
	g = base.F64_convert_i32_s(z)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = g
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		B = z
		goto m
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		A = 0
		goto n
	}
	U = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), U)), g)
	if base.F64_lt(r, float64(0)) != 0 {
		goto o
	}
	V = r
p:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
n:
	B = A
m:
	if B&3932160 != 0 {
		goto q
	}
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = uint8(ag)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = 4688247212092686336
q:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*uint8)(unsafe.Add(a, uint32(c)+3472)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+3464)) = p
	if uint32(j) < 3 {
		goto b
	}
	ah = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if C == ah {
		goto b
	}
	if uint32(l1) < uint32(C) {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	D = int32(uint32(l1) >> 5)
	E = ai + D&134217472 + D&224
	ay = *(*int64)(unsafe.Add(a, uint32(E)))
	az = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if ay&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(az^-1) == 0 {
		goto b
	}
r:
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(l1)>>9)))) = uint8(ak)
b:
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	aN = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	aA = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	Fn2649(m, b+208, b+80, 70904, 1263248)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch an {
	case 0:
		goto s
	default:
	case 7:
		goto t
	}
u:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	aB = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	L = 4674761701978013696
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	Fn1173(m, b+192, b+64, b+48, -1554927784)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if aD == 1 {
		F = b + 192
		goto v
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	Fn1035(m, b+2288, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	F = b + 2288
v:
	h = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
x:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(H | 32)
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	aG = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	aI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	Fn1565(m, b+224, b+16, 32952, b, 1263320, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
y:
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aP = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(l0))) = aP
	m.G0 = b + 2304
	return
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		t = 0
		goto z
	}
	P = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), P)), d)
	if base.F64_lt(n, float64(0)) != 0 {
		goto A
	}
	Q = n
B:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
z:
	u = t
	goto g
A:
	Q = base.F64_add(n, P)
	goto B
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	o = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = base.I64_extend_i32_u(l) & 255
	if !(1 < uint32((l+-1)&255)) {
		R = float64(0)
		i = base.F64_gt(o, R) | base.F64_lt(o, R)
		goto c
	}
	if l&255 == 0 {
		i = 0
		goto c
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	ae = Fn2524(m, b+112)
	a = m.M
	i = ae
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = k
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3472)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c)+3464)) = 4737786807993761792
	goto b
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		w = 0
		goto C
	}
	S = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), S)), e)
	if base.F64_lt(q, float64(0)) != 0 {
		goto D
	}
	T = q
E:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
C:
	x = w
	goto l
D:
	T = base.F64_add(q, S)
	goto E
o:
	V = base.F64_add(r, U)
	goto p
t:
	aO = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(aO) == 0 {
		goto y
	}
	goto u
s:
	Fn2538(m, 42, 67144)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		G = 0
		goto F
	}
	W = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), W)), h)
	if base.F64_lt(s, float64(0)) != 0 {
		goto G
	}
	X = s
H:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(X))
F:
	H = G
	goto x
G:
	X = base.F64_add(s, W)
	goto H
}
func Fn712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var az, b, A, B, aA, aB, aC, aD, aE, aF, C, o, aG, aH, aI, D int32
	var E, aJ, aK, F, p, q, g, G, aL, aM, H, aN, I, aO, J, K int32
	var L, aP, aQ, aR, aS, aT, aU, aV, aW, aX, N, O, r, h, aY, aZ int32
	var a0, a1, e, P, a2, i, Q, a3, R, a4, s, S, T, a5, a6, U int32
	var V, a7, W, a8, t, X, Y, a9, Z, ba, bb, bc, u, v, w, bd int32
	var aa, ab, x, ac, ad, be, y, bf int32
	var f, bg, ae, j, bh, bi, bj, bk, af, ag, k, bl, bm, ah, ai, aj int64
	var ak, bn, bo, bp, bq, br, bs, bt, al, am, an, ao, ap, l, aq, bu int64
	var bv, ar, as, at, au, av, n, aw, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI int64
	var bJ, bK, ax, z, ay, c, d, bL float64
	_, _, _, _, _ = aI, aK, aL, aQ, aT
	az = m.G0
	b = az - 2512
	m.G0 = b
	A = -1
	B = 0
q:
	if A == 1 {
		L = B
		goto e
	}
	if 33030144 <= uint32(b+448) {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(aA-(b+448)) < 131073 {
		goto f
	}
	Fn937(m, b+448)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	Fn683(m, b+432, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aD != 0 {
		goto g
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bJ) != 0 {
		goto g
	}
	ax = float64(0)
	ae = 7
r:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ae
	*(*float64)(unsafe.Add(a, uint32(l5))) = ax
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	Fn1727(m, b+416, b+232, b+216)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	C = aF + l1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2800)))
	z = *(*float64)(unsafe.Add(a, uint32(C)+2792))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = base.I64_extend_i32_u(o) & 255
	if 1 < uint32((o+-1)&255) {
		goto s
	}
	ay = float64(0)
	if base.F64_gt(z, ay)|base.F64_lt(z, ay) == 1 {
		goto h
	}
b:
	br = int64(*(*uint32)(unsafe.Add(a, uint32(b)+440)))
	aX = 2
	N = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[15]))))
	r = N * 12
	h = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	aY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	if uint32(aY) <= uint32(h) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16]))) = h + O
	aZ = *(*int32)(unsafe.Add(a, _consts[18]))
	a0 = 72
	*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(h)>>4)))) = uint8(a0)
	e = h
u:
	P = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	i = a2 + e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	bs = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	Q = b + 88
	c = *(*float64)(unsafe.Add(a, uint32(Q)))
	al = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	am = al + -1
	if 3 < uint64(am) {
		goto c
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto v
	}
	an = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(an) {
		goto w
	}
	ao = an
x:
	l = ao
i:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	U = a6 + e
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	if l == 0 {
		goto y
	}
	aq = l
z:
	*(*int64)(unsafe.Add(a, uint32(U+a5)+16)) = aq
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	V = b + 72
	d = *(*float64)(unsafe.Add(a, uint32(V)))
	ar = *(*int64)(unsafe.Add(a, uint32(V)+8))
	as = ar + -1
	if 3 < uint64(as) {
		goto d
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto A
	}
	at = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(at) {
		goto B
	}
	au = at
C:
	n = au
j:
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = a9 + e
	*(*int32)(unsafe.Add(a, uint32(Z))) = 2
	if n == 0 {
		goto D
	}
	aw = n
E:
	*(*int64)(unsafe.Add(a, uint32(Z+8)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(e)
	if br != 0 {
		goto F
	}
	Fn2538(m, 42, 67144)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = b + 2512
	return
H:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
	goto k
a:
	bd = int32(m.ExcTag)
	bG = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bd == 0 {
		goto I
	}
	m.ExcPending = 1
J:
	return
F:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	Fn1565(m, b+256, b+56, 87736, b+40, 1135520, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bc == 0 {
		goto H
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	u = b + 24
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto l
	}
	if v&2147483519 == 67 {
		goto l
	}
	bL = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bL) != 0) != 0 {
		w = u
		goto K
	}
l:
	w = b + 8
K:
	bE = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto k
e:
	if L != 0 {
		goto L
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	Fn1727(m, b+304, b+136, b+120)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = aR + -1
	ah = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	Fn681(m, b+272, l1, b+104)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
g:
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bK = *(*float64)(unsafe.Add(a, uint32(l5)))
	ax = bK
	ae = bg
	goto r
h:
	af = 2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	ag = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	Fn681(m, b+336, l1, b+184)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 0
	D = *(*int32)(unsafe.Add(a, _consts[19]))
	E = D + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = E
	aJ = *(*int32)(unsafe.Add(a, _consts[20]))
	if D < aJ {
		I = E
		goto m
	}
	aK = 0
	F = *(*int32)(unsafe.Add(a, _consts[19]))
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	if F <= p {
		G = p
		goto M
	}
	q = p
N:
	if q != 0 {
		goto O
	}
	g = 8
P:
	if g < F {
		q = g
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = g
	G = g
M:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[21]))
	H = Fn933(m, aM, G*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[21])) = H
	if H != 0 {
		goto Q
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if o&255 == 0 {
		goto b
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	aG = Fn2524(m, b+200)
	a = m.M
	if aG == 0 {
		goto b
	}
	goto h
m:
	aO = *(*int32)(unsafe.Add(a, _consts[21]))
	J = aO + I*164 + -164
	K = b + 252
	if K == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	L = 0
	goto e
Q:
	aN = *(*int32)(unsafe.Add(a, _consts[19]))
	I = aN
	goto m
O:
	g = q << 1
	goto P
R:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = aU + -1
	aj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	bn = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	Fn681(m, b+272, l1, b+168)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	Fn2536(m, b+152)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto G
t:
	a1 = Fn2540(m, O, 72)
	a = m.M
	e = a1
	goto u
c:
	l = al<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto i
v:
	if base.F64_ge(c, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
S:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	T = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
T:
	l = base.I64_extend_i32_u(T) | -2212217395085312
	goto i
w:
	ao = 9221120237041090560
	goto x
n:
	a3 = 0
	R = Fn2518(m, a3, 4)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	s = R + a4
	ap = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(c, float64(0))
	if uint64(ap) < 4294967296 {
		goto U
	}
	S = 2
V:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = S
	T = R
	goto T
U:
	S = 1
	goto V
y:
	aq = -2243003720663040
	goto z
d:
	n = ar<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
A:
	if base.F64_ge(d, float64(0)) == 0 {
		goto W
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
W:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	Y = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
X:
	n = base.I64_extend_i32_u(Y) | -2212217395085312
	goto j
B:
	au = 9221120237041090560
	goto C
o:
	a7 = 0
	W = Fn2518(m, a7, 4)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	t = W + a8
	av = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(d, float64(0))
	if uint64(av) < 4294967296 {
		goto Y
	}
	X = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = X
	Y = W
	goto X
Y:
	X = 1
	goto Z
D:
	aw = -2243003720663040
	goto E
I:
	aa = int32(bG)
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	x = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = b + 252
	ad = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ad == 0 {
		goto p
	}
	if ac == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if be == ac {
		goto aa
	}
	y = 0
ab:
	if y != 0 {
		goto ac
	}
	Fn21(m, x, ab)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	A = y
	B = ab
	goto q
p:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	y = ad
	goto ab
}
func Fn721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, V, W, p, d, X, Y, Z, aa, ab, q, r, s, j int32
	var g, ac, ad, ae, f, h, t, af, u, ag, k, v, w, ah, ai, x int32
	var aj, ak, al, am, l, n, o, an int32
	var e, y, ao, ap, z, aq, ar, as, at, A, B, C, au, av, aw, ax int64
	var ay, az, aA, D, E, F, G, aB, aC, aD, aE, aF, aG, aH, H, I int64
	var J, K, L, i, N, O, P, Q, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, R, S, a2, a3, a4, a5, c, a6 float64
	T = m.G0
	b = T - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(U-(b+528)) < 131073 {
		goto c
	}
	Fn937(m, b+528)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	Fn683(m, b+512, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	d = p + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3280)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	a1 = *(*float64)(unsafe.Add(a, uint32(d)+3272))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a1
	if y != 6 {
		goto i
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	Fn1541(m, b+400, b+224)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(z+-1) {
		goto j
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+400))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto d
	}
e:
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aF
	a5 = *(*float64)(unsafe.Add(a, uint32(d)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = a5
	q = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	r = 72
	s = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[15]))))
	j = q * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	if uint32(ac) <= uint32(g) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16]))) = g + s
	ad = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(g)>>4)))) = uint8(r)
	f = g
l:
	h = p + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	aG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	t = b + 112
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	H = *(*int64)(unsafe.Add(a, uint32(t)+8))
	I = H + -1
	if 3 < uint64(I) {
		goto b
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	J = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(J) {
		goto n
	}
	K = J
o:
	i = K
f:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	x = ai + f
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	if i == 0 {
		goto p
	}
	N = i
q:
	*(*int64)(unsafe.Add(a, uint32(x+ah)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(f)
	P = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	aI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	aK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	Fn1172(m, b+464, b+96, b+80, b+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
r:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aM
s:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if ak == 0 {
		goto t
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn1565(m, b+320, b+48, 87736, b+32, 1271312, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aS
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am == 0 {
		goto u
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	l = b + 16
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n < 6 {
		goto g
	}
	if n&2147483519 == 67 {
		goto g
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a6) != 0) != 0 {
		o = l
		goto v
	}
g:
	o = b
v:
	aX = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
w:
	m.G0 = b + 2576
	return
a:
	return
i:
	az = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	Fn2649(m, b+416, b+304, 70448, 1476800)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a3
	D = *(*int64)(unsafe.Add(a, uint32(b)+424))
	a4 = *(*float64)(unsafe.Add(a, uint32(d)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a4
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = E
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	G = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2736)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	Fn1723(m, b+480, b+288, b+272, b+256, b+240)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto s
d:
	as = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	Fn2649(m, b+448, b+192, 70448, 1271240)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(d)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a2
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = A
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	Fn1723(m, b+464, b+176, b+160, b+144, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto r
j:
	if z == 0 {
		goto e
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	X = Fn2524(m, b+208)
	a = m.M
	if X == 0 {
		goto e
	}
	goto d
k:
	ae = Fn2540(m, s, r)
	a = m.M
	f = ae
	goto l
b:
	i = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto f
m:
	if base.F64_ge(c, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
x:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	w = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
y:
	i = base.I64_extend_i32_u(w) | -2212217395085312
	goto f
n:
	K = 9221120237041090560
	goto o
h:
	af = 0
	u = Fn2518(m, af, 4)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	k = u + ag
	L = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(L) < 4294967296 {
		goto z
	}
	v = 2
A:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	w = u
	goto y
z:
	v = 1
	goto A
p:
	N = -2243003720663040
	goto q
t:
	Fn2538(m, 42, 67144)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	goto w
}
func Fn728(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, J, K, L, N, O, P, Q, R, o, S, T, U int32
	var V, W int32
	var d, X, Y, p, i, Z, aa, ab, ac, ad, ae, af, q, r, ag, ah int64
	var ai, aj, s, t, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var u int64
	var v, j, c, w, aw, k, l, e, x, y, f, z, A, g, B, C float64
	var n, D, E, h, F float64
	G = m.G0
	b = G - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(H-(b+272)) < 131073 {
		goto c
	}
	Fn937(m, b+272)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Fn2649(m, b+224, b+208, 96808, 1375496)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+224))
	p = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l2))) = v
	j = v
	i = p
	c = float64(0)
f:
	if 1 < uint64(i+-1) {
		goto g
	}
	w = float64(0)
	if base.F64_gt(j, w)|base.F64_lt(j, w) == 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
h:
	m.G0 = b + 2320
	return
a:
	return
d:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	Fn2649(m, b+224, b+176, 72472, 1375568)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if ad != 1 {
		h = c
		goto b
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ne(aw, float64(8)) != 0 {
		h = c
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	Fn2649(m, b+240, b+160, 73696, 1375640)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	O = Fn2630(m, b+144, 93840, 2)
	a = m.M
	if O != 0 {
		goto i
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	P = Fn2630(m, b+128, 93848, 2)
	a = m.M
	if P == 0 {
		goto j
	}
i:
	if base.F64_ne(c, float64(0)) != 0 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	Fn2649(m, b+224, b+112, 96808, 1375712)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	Fn691(m, l0, b+96)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
g:
	if i == 0 {
		goto e
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	K = Fn2524(m, b+192)
	a = m.M
	if K == 0 {
		goto e
	}
	goto d
b:
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn2649(m, b+224, b, 96808, 1375784)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(l2))) = F
	j = F
	i = u
	c = h
	goto f
j:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	o = Fn2630(m, b+80, 69488, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 2
	if o != 0 {
		goto l
	}
	k = float64(1)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = k
	if o != 0 {
		e = k
		goto n
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	S = Fn2630(m, b+64, 93808, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 2
	if S != 0 {
		goto o
	}
	l = float64(1)
p:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = l
	e = l
n:
	x = float64(0)
	if base.F64_gt(e, x)|base.F64_lt(e, x) != 1 {
		f = e
		goto q
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	T = Fn2630(m, b+48, 93816, 2)
	a = m.M
	if T != 0 {
		goto r
	}
	y = float64(1)
s:
	f = y
q:
	z = float64(0)
	if base.F64_gt(f, z)|base.F64_lt(f, z) != 1 {
		g = f
		goto t
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	U = Fn2630(m, b+32, 93824, 2)
	a = m.M
	if U != 0 {
		goto u
	}
	A = float64(1)
v:
	g = A
t:
	B = float64(0)
	if base.F64_gt(g, B)|base.F64_lt(g, B) != 1 {
		n = g
		goto w
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	V = Fn2630(m, b+16, 93832, 1)
	a = m.M
	if V != 0 {
		goto x
	}
	C = float64(1)
y:
	n = C
w:
	D = float64(0)
	if base.F64_gt(n, D)|base.F64_lt(n, D) != 0 {
		goto z
	}
	E = base.F64_add(c, float64(1))
A:
	h = E
	goto b
k:
	h = base.F64_add(c, float64(-1))
	goto b
l:
	k = float64(0)
	goto m
o:
	l = float64(0)
	goto p
r:
	y = float64(0)
	goto s
u:
	A = float64(0)
	goto v
x:
	C = float64(0)
	goto y
z:
	E = c
	goto A
}
func Fn738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aH, b, aI, aJ, c, G, H, y, o, aK, aL, aM, aN, d, aO, I int32
	var aP, J, aQ, f, j, p, aR, K, L, z, q, aS, aT, aU, aV, k int32
	var aW, N, r, O, P, aX, Q, aY, R, S, aZ, a0, a1, a2, T, a3 int32
	var U, V, a4, a5, a6, W, a7, i, a8, X, a9, Y, ba, Z, aa, bb int32
	var bc, l, bd, be, ab, bf, ac, ad, bg, ae, af, A, s, bh, bi, bj int32
	var bk, t, bl, bm, u, ag, ah, ai, h, bn, bo, bp, aj, bq, br, g int32
	var bs, n, B, ak, C, bt, bu, bv, D, E, F, bw, bx, al, am, by int32
	var an, bz, ao, bA, ap, aq, bB, bC, bD, v, bE, bF, bG, ar, as, bH int32
	var bI, bJ, at, bK int32
	var e, bL, bM, bN, bO, au, bP, bQ, av, aw, bR, ax, bS, bT, bU, ay int64
	var bV, bW, az, bX, bY, bZ, b0, w, b1, b2, b3, b4, b5, b6, aA, aB int64
	var x, b7, b8, b9, ca, cb, cc int64
	var cd, aC, ce, aD, aE, cf, cg, aF, aG float64
	aH = m.G0
	b = aH - 2352
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(aI-(b+288)) < 131073 {
		goto d
	}
	Fn937(m, b+288)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[15]))))
	y = G * 12
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[17])))
	if uint32(aK) <= uint32(o) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16]))) = o + H
	aL = *(*int32)(unsafe.Add(a, _consts[18]))
	aM = 37
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(o)>>4)))) = uint8(aM)
	d = o
i:
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aO+d))) = l1
	I = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aP + d + I
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+16)) = uint8(I)
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aQ+d)+4)) = 1
	f = c + d
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	p = c + j
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2224)))
	if aR != 7 {
		goto b
	}
	cd = *(*float64)(unsafe.Add(a, uint32(p)+2216))
	if base.I32_trunc_sat_f64_u(cd) != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[15]))))
	z = K * 12
	q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	aS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17])))
	if uint32(aS) <= uint32(q) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16]))) = q + L
	aT = *(*int32)(unsafe.Add(a, _consts[18]))
	aU = 72
	*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(q)>>4)))) = uint8(aU)
	k = q
k:
	aW = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	r = N + k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	O = k + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	base.MemoryFill(m, N+O, int32(0), int32(32))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c+k))) = P
	aC = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(p)+2216)) = aC
	aX = 72
	*(*uint8)(unsafe.Add(a, uint32(p)+2224)) = uint8(aX)
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q == P {
		goto e
	}
	if uint32(j) < uint32(Q) {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, _consts[3]))
	R = int32(uint32(j) >> 5)
	S = aY + R&134217472 + R&224
	bL = *(*int64)(unsafe.Add(a, uint32(S)))
	bM = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if bL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(bM^-1) == 0 {
		goto e
	}
l:
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(j)>>9)))) = uint8(a0)
e:
	a1 = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(a1)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = aC
	a2 = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if T == a2 {
		goto f
	}
	if uint32(d) < uint32(T) {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[3]))
	U = int32(uint32(d) >> 5)
	V = a3 + U&134217472 + U&224
	bN = *(*int64)(unsafe.Add(a, uint32(V)))
	bO = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if bN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(bO^-1) == 0 {
		goto f
	}
m:
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(d)>>9)))) = uint8(a5)
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	W = c + a6
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+2240)) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(W)+2232)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn739(m, b+272, i)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	X = c + i
	ce = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(X)+2248)) = ce
	au = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint8)(unsafe.Add(a, uint32(X)+2256)) = uint8(au)
	if uint32(base.I32_wrap_i64(au)) < 3 {
		goto c
	}
	a9 = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	if Y == a9 {
		goto c
	}
	if uint32(i) < uint32(Y) {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = int32(uint32(i) >> 5)
	aa = ba + Z&134217472 + Z&224
	bP = *(*int64)(unsafe.Add(a, uint32(aa)))
	bQ = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if bP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(bQ^-1) == 0 {
		goto c
	}
n:
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(bb+int32(uint32(i)>>9)))) = uint8(bc)
c:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = Fn2518(m, bd, 6)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = ab + bf
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(ac))) = be + 324
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 6
	aD = base.F64_convert_i32_u(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aD
	ad = b + 256
	bg = 3
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[15]))))
	A = ae * 12
	s = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[16])))
	bh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[17])))
	if uint32(bh) <= uint32(s) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[16]))) = s + af
	bi = *(*int32)(unsafe.Add(a, _consts[18]))
	bj = 7
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(s)>>4)))) = uint8(bj)
	t = s
p:
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_convert_i32_u(t)
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	u = bm + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(bg)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bl)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	ag = t + 16
	ah = 2147483647
	if uint32(ag) < uint32(ah) {
		goto q
	}
	ai = ah
r:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ai
	aE = *(*float64)(unsafe.Add(a, uint32(b)+256))
	h = c + base.I32_trunc_sat_f64_u(aE)
	bn = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bn)
	bo = 1536
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(bo)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4679526985372794880
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = aD
	bp = 3
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bp)
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if aj != 0 {
		goto s
	}
	bq = 0
	br = m.G0
	g = br - 32
	m.G0 = g
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[67])))
	B = Fn2609(m, n, n)
	a = m.M
	ak = n << 3
	if ak == bq {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = *(*int32)(unsafe.Add(a, uint32(C+B)+4))
	base.MemoryCopy(m, C+bt, C+87496, ak)
t:
	if n < 1 {
		goto u
	}
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	D = 87496
	E = bu
	F = bv
v:
	av = *(*int64)(unsafe.Add(a, uint32(F+D)))
	if av&-8796093022208 != -1618481116086272 {
		al = F
		goto w
	}
	bw = Fn2618(m, base.I32_wrap_i64(av))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(bw)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aw
	bR = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = bR
	Fn2615(m, B, E, g)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	al = bx
w:
	am = E + 1
	if n != am {
		D = D + 8
		E = am
		F = al
		goto v
	}
u:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(B)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	bS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bU
	Fn1490(m, b+2336, b+160, 1057904, b+144)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
x:
	an = c + l
	*(*float64)(unsafe.Add(a, uint32(an)+2264)) = aE
	ay = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(an)+2272)) = uint8(ay)
	if uint32(base.I32_wrap_i64(ay)) < 3 {
		goto b
	}
	bz = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	if ao == bz {
		goto b
	}
	if uint32(l) < uint32(ao) {
		goto y
	}
	bA = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = int32(uint32(l) >> 5)
	aq = bA + ap&134217472 + ap&224
	bV = *(*int64)(unsafe.Add(a, uint32(aq)))
	bW = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	if bV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l)>>4)))%64))&(bW^-1) == 0 {
		goto b
	}
y:
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(l)>>9)))) = uint8(bC)
b:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	v = c + bD
	cf = *(*float64)(unsafe.Add(a, uint32(v)+2232))
	az = int64(*(*uint8)(unsafe.Add(a, uint32(v)+2240)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = cf
	if az != 1 {
		goto z
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
A:
	cg = *(*float64)(unsafe.Add(a, uint32(b)+176))
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+2240)) = uint8(bF)
	*(*float64)(unsafe.Add(a, uint32(v)+2232)) = base.F64_add(cg, float64(1))
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG != 32 {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	as = c + ar
	w = int64(*(*uint8)(unsafe.Add(a, uint32(as)+2288)))
	aF = *(*float64)(unsafe.Add(a, uint32(as)+2280))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(ar)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn1455(m, b+2336, b+32, b+16, b)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
g:
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc
	m.G0 = b + 2352
	return
a:
	return
h:
	aN = Fn2540(m, H, 37)
	a = m.M
	d = aN
	goto i
j:
	aV = Fn2540(m, L, 72)
	a = m.M
	k = aV
	goto k
o:
	bk = Fn2540(m, af, 7)
	a = m.M
	t = bk
	goto p
q:
	ai = ag
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aj)
	goto x
z:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	Fn1023(m, b+176, b+128)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto A
B:
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b6
	Fn2649(m, b+272, b+112, 31320, 1468520)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	at = c + bJ
	aG = *(*float64)(unsafe.Add(a, uint32(at)+2280))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aG
	x = int64(*(*uint8)(unsafe.Add(a, uint32(at)+2288)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	ca = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn1723(m, b+2336, b+96, b+80, b+64, b+48)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var O, b, P, Q, R, S, s, T, U, V, W, X, Y, Z, aa, t int32
	var ab, u, v, k, e, ac, ad, ae, af, f, ag, ah, g, w, x, y int32
	var z, h, ai, A, aj, ak, c, al, d, l, B, n, am, an, ao, o int32
	var p, q, ap, aq, C, D, ar, as, at, au, av, aw, ax int32
	var i, ay, az, E, aA, aB, j, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, F, G, aX, H int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, I, a7, a8, J, a9, ba, K int64
	var L, r, bb, bc, bd, N float64
	_ = T
	O = m.G0
	b = O - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(P-(b+368)) < 131073 {
		goto e
	}
	Fn937(m, b+368)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = az
	Fn2649(m, b+336, b+256, 4488, 1270520)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	L = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = L
	if base.I32_wrap_i64(E) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(L) == 0 {
		goto g
	}
c:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	Fn2649(m, b+336, b+240, 87584, 1270592)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+336))
	j = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if j != 1 {
		goto h
	}
	if base.F64_eq(r, float64(24)) != 0 {
		goto b
	}
	if base.F64_eq(r, float64(3)) != 0 {
		goto b
	}
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a8
	Fn2649(m, b+336, b+224, 4488, 1271168)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	N = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = N
	if base.I32_wrap_i64(J) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto c
	}
g:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto i
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
d:
	m.G0 = b + 2416
	return
a:
	return
b:
	Fn747(m, b+336, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	Fn741(m, l4, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	Fn742(m, b+320, l1, b+192, b+176, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if X != 7 {
		goto j
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(bb) == 0 {
		goto k
	}
j:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	Fn750(m, b+288, l1, b+144, b+128, b+112)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	Fn743(m, b+288, l1, b+96, b+80, b+64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
k:
	Fn737(m, b+288, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+296))
	t = b + 304
	ab = 2
	u = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[15]))))
	k = u * 12
	e = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	if uint32(ac) <= uint32(e) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16]))) = e + v
	ad = *(*int32)(unsafe.Add(a, _consts[18]))
	ae = 7
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(e)>>4)))) = uint8(ae)
	f = e
m:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(f)
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	g = ah + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	w = f + 16
	x = 2147483647
	if uint32(w) < uint32(x) {
		goto n
	}
	y = x
o:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = *(*float64)(unsafe.Add(a, uint32(b)+304))
	h = z + base.I32_trunc_sat_f64_u(bd)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = bc
	ai = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ai)
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[68])))
	if A != 0 {
		goto p
	}
	aj = 0
	ak = m.G0
	c = ak - 32
	m.G0 = c
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[69])))
	l = Fn2609(m, d, d)
	a = m.M
	B = d << 3
	if B == aj {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*int32)(unsafe.Add(a, uint32(n+l)+4))
	base.MemoryCopy(m, n+am, n+100448, B)
q:
	if d < 1 {
		goto r
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	o = 100448
	p = an
	q = ao
s:
	F = *(*int64)(unsafe.Add(a, uint32(q+o)))
	if F&-8796093022208 != -1618481116086272 {
		C = q
		goto t
	}
	ap = Fn2618(m, base.I32_wrap_i64(F))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(ap)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	aX = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aX
	Fn2615(m, l, p, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	C = aq
t:
	D = p + 1
	if d != D {
		o = o + 8
		p = D
		q = C
		goto s
	}
r:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(l)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	aY = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	Fn1490(m, b+288, b+48, 1065248, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
u:
	as = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if as == 0 {
		goto v
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn1565(m, b+288, b+16, 91192, b, 1271096, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if au == 0 {
		goto w
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	goto d
h:
	s = base.I32_trunc_sat_f64_u(r)
	T = base.B2i32(base.I32_wrap_i64(j) != 1)
	if base.I32_wrap_i64(j) != 1 {
		goto x
	}
	if s == 24 {
		goto b
	}
x:
	if base.I32_wrap_i64(j) != 1 {
		goto f
	}
	if s != 3 {
		goto f
	}
	goto b
l:
	af = Fn2540(m, v, 7)
	a = m.M
	f = af
	goto m
n:
	y = w
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(A)
	goto u
v:
	Fn2538(m, 42, 67144)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto d
i:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto d
}
func Fn772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, H, I, J, K, L, N, g, h, i, j, O, P int32
	var Q, R, S, T int32
	var c, k, l, n, U, V, W, X, o, Y, Z, p, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, al, am, an, q, r, ao, ap, s, t int64
	var aq, ar, e, as, at, au, av, aw, ax, ay, az, aA, u, aB, aC, aD int64
	var v, w, x, y, d, z, f, A, B, C, D, aE float64
	E = m.G0
	b = E - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(F-(b+272)) < 131073 {
		goto c
	}
	Fn937(m, b+272)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(n+-1) {
		goto j
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+240))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto d
	}
b:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	Fn2649(m, b+192, b+48, 4488, 1157552)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	if 1 < uint64(e+-1) {
		goto k
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+224))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto e
	}
f:
	az = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn2649(m, b+192, b, 87584, 1157696)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	aB = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	if u != 1 {
		goto g
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ne(aE, float64(3)) != 0 {
		goto g
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
l:
	m.G0 = b + 2320
	return
a:
	return
d:
	W = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Fn2649(m, b+224, b+160, 87624, 1157264)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(o+-1) {
		goto m
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+224))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto b
	}
h:
	p = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	if base.I32_wrap_i64(p) != 9 {
		goto n
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	Fn1133(m, b+192, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
o:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if aj == 1 {
		g = b + 224
		goto p
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	Fn1035(m, b+192, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = b + 192
p:
	d = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	j = i & 4098
	if j != 0 {
		goto s
	}
	B = float64(0)
t:
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
	if j == 0 {
		goto u
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	Fn2649(m, b+208, b+80, 4488, 1157408)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l1))) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
u:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	Fn2649(m, b+192, b+64, 4488, 1157480)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	goto i
j:
	if n == 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	H = Fn2524(m, b+176)
	a = m.M
	if H == 0 {
		goto b
	}
	goto d
m:
	if o == 0 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	J = Fn2524(m, b+144)
	a = m.M
	if J != 0 {
		goto b
	}
	goto h
n:
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn2649(m, b+192, b+128, 32952, 1157336)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	goto o
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		h = 0
		goto v
	}
	z = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), z)), d)
	if base.F64_lt(f, float64(0)) != 0 {
		goto w
	}
	A = f
x:
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
v:
	i = h
	goto r
w:
	A = base.F64_add(f, z)
	goto x
s:
	B = float64(1)
	goto t
e:
	av = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	Fn2649(m, l0, b+16, 4488, 1157624)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	goto b
k:
	if e == 0 {
		goto f
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	R = Fn2524(m, b+32)
	a = m.M
	if R == 0 {
		goto f
	}
	goto e
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto l
}
func Fn777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, R, b, u, j, k, l, v, S, T, U, n, V, h, o, p int32
	var W, X, w, x, Y, Z, y, q, r, f, z, aa, ab, A, ac, B int32
	var ad, C, D, c, d, e, E, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, F, G, s, H, I, aq, t, ar, as, at, au, av int32
	var J, K, aw, ax, ay, L, az, aA, aB, aC, aD, aE, i, aF, aG, aH int64
	var aI, N, O, P, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, Q int64
	var aU, aV, aW float64
	_, _, _, _ = Z, aa, ah, aj
	g = 0
	R = m.G0
	b = R - 2352
	m.G0 = b
	u = -1
	j = g
	k = g
	l = g
	v = g
h:
	if u == 1 {
		c = j
		d = k
		e = l
		E = v
		goto c
	}
	if 33030144 <= uint32(b+288) {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(S-(b+288)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = l
	Fn937(m, b+288)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = U
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	n = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = n
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	h = V + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(h)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	aU = *(*float64)(unsafe.Add(a, uint32(h)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aU
	o = h + 672
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = o
	p = h + 664
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	Fn2649(m, b+240, b+112, 72216, 1186424)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	w = *(*int32)(unsafe.Add(a, _consts[19]))
	x = w + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = x
	ax = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[20]))
	if w < Y {
		B = x
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = p
	Z = 0
	y = *(*int32)(unsafe.Add(a, _consts[19]))
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	if y <= q {
		z = q
		goto i
	}
	r = q
j:
	if r != 0 {
		goto k
	}
	f = 8
l:
	if f < y {
		r = f
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = f
	z = f
i:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[21]))
	A = Fn933(m, ab, z*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[21])) = A
	if A != 0 {
		goto m
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	av = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if av != 2 {
		goto o
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
p:
	m.G0 = b + 2352
	return
a:
	ap = int32(m.ExcTag)
	aR = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ap == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return
c:
	if E != 0 {
		goto s
	}
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(d))) = L
	aV = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aV
	if L != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = e
	Fn2538(m, 42, 67144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
e:
	ad = *(*int32)(unsafe.Add(a, _consts[21]))
	C = ad + B*164 + -164
	D = b + 132
	if D == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	c = o
	d = n
	e = p
	E = 0
	goto c
m:
	ac = *(*int32)(unsafe.Add(a, _consts[19]))
	B = ac
	goto e
k:
	f = r << 1
	goto l
u:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(d))) = P
	aW = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aW
	if P != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = e
	Fn2538(m, 42, 67144)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
s:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = ak + -1
	N = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 1
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = e
	az = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	Fn1565(m, b+200, b+96, 72216, b+80, 1186496, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = e
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	Fn1727(m, b+184, b+64, b+48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = ai + -1
	aH = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 2
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = e
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	Fn1565(m, b+136, b+32, 72216, b+16, 1186568, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	an = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if an != 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = e
	aP = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	Fn2536(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
q:
	F = int32(aR)
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	H = b + 132
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if I == 0 {
		goto g
	}
	if H == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if aq == H {
		goto w
	}
	t = 0
x:
	if t != 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(b)+2348))
		as = *(*int32)(unsafe.Add(a, uint32(b)+2344))
		at = *(*int32)(unsafe.Add(a, uint32(b)+2340))
		u = t
		j = as
		k = at
		l = ar
		v = G
		goto h
	}
	Fn21(m, s, G)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	t = I
	goto x
o:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto p
}
func Fn779(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, b, L, N, j, g, O, P, c, k, i, Q, R, S, l, n int32
	var h, T, e, U, V, W, o, X, Y, Z, aa, p, ab, ac, ad, q int32
	var ae, af, ag int32
	var r, ah, ai, s, f, t, u, aj, ak, al, v, w, am, an, x, y int64
	var ao, ap, z, A, aq, ar, B, C, as, at, D, E, au, av, F, aw int64
	var ax, G, ay, az, H, aA, aB int64
	var aC, aD, I, d, J float64
	K = m.G0
	b = K - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(L-(b+336)) < 131073 {
		goto e
	}
	Fn937(m, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto i
	}
e:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch j {
	case 0:
		goto j
	case 1:
		d = float64(2784)
		goto b
	case 2:
		goto k
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 33:
		goto o
	case 67:
		goto f
	default:
	}
	if j == 195 {
		goto f
	}
l:
	d = float64(7664)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = d
	J = d
	h = 1
p:
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	e = T + base.I32_trunc_sat_f64_u(J)
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	switch U + -6 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	case 3:
		goto s
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = b + 2384
	return
i:
	return
c:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto g
f:
	d = float64(240)
	goto b
o:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	g = b + 304
	O = 0
	P = m.G0
	c = P - 48
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*float64)(unsafe.Add(a, uint32(b+192)))
	i = k + base.I32_trunc_sat_f64_u(aC)
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q == O {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if R != 0 {
		goto u
	}
t:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
d:
	u = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	aj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	l = base.I32_wrap_i64(u)
	if l == 33 {
		goto v
	}
	if l != 6 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665131079630323712
h:
	m.G0 = c + 48
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	I = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = I
	n = base.I32_wrap_i64(v)
	if n|128 != 195 {
		goto a
	}
	J = I
	h = base.B2i32(n == 195)
	goto p
m:
	d = float64(69160)
	goto b
n:
	d = float64(7648)
	goto b
j:
	d = float64(2584)
	goto b
k:
	d = float64(69144)
	goto b
u:
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = *(*int64)(unsafe.Add(a, uint32(k+S)))
	if f == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
		goto d
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto d
	}
	if f&4398046511104 != 0 {
		Fn2519(m, c+32, f)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
w:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665148671816368128
	goto h
v:
	ak = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
	Fn1317(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	aD = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aD))
	goto h
x:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	H = 4679501696605356032
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = H
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	ag = Fn2631(m, b+16, b)
	a = m.M
	if ag != 0 {
		goto c
	}
	goto a
y:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	au = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	F = 4665148671816368128
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	af = Fn2631(m, b+112, b+96)
	a = m.M
	if af == 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto g
s:
	if h == 0 {
		goto z
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	q = ac
A:
	if q != 117 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	as = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	D = 4657900691166068736
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	ae = Fn2631(m, b+176, b+160)
	a = m.M
	if ae == 0 {
		goto a
	}
	goto c
r:
	if h == 0 {
		goto B
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	p = Z
C:
	if p != 98 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	aq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	B = 4679487952710008832
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	ab = Fn2631(m, b+144, b+128)
	a = m.M
	if ab != 0 {
		goto c
	}
	goto a
q:
	if h == 0 {
		goto D
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	o = V
E:
	switch o&65535 + -98 {
	case 0:
		goto x
	default:
		goto a
	case 12:
		goto F
	case 13:
		goto y
	case 17:
		goto G
	}
D:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	o = W
	goto E
G:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	z = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	Y = Fn2631(m, b+80, b+64)
	a = m.M
	if Y != 0 {
		goto c
	}
	goto a
F:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	am = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	x = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	X = Fn2631(m, b+48, b+32)
	a = m.M
	if X != 0 {
		goto c
	}
	goto a
B:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	p = aa
	goto C
z:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	q = ad
	goto A
}
func Fn788(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, G, f, H, d, I, J, K, g, L, N, O, P int32
	var h, Q, R, S, T, U, V, i, W, X, Y, j, Z int32
	var k, l, aa, ab, ac, n, o, ad, ae, p, q, af, ag, r, s, ah int64
	var ai, t, u, aj, ak, v, w, al, am, x, y, an, ao, z, A, ap int64
	var aq, B, C, ar, as int64
	var e, at, au, c float64
	D = m.G0
	b = D - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(E-(b+448)) < 131073 {
		goto c
	}
	Fn937(m, b+448)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
c:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	l = 4681265313256308736
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	Fn1730(m, b+432, b+272, b+256)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	e = float64(0)
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if ac != 1 {
		goto e
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_eq(at, float64(-1)) != 0 {
		c = e
		goto b
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f|128 != 195 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = H + base.I32_trunc_sat_f64_u(au)
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	switch I + -9 {
	case 0:
		goto f
	default:
	case 4:
		goto g
	case 5:
		goto h
	case 7:
		goto i
	}
a:
	c = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2496
	return
d:
	return
i:
	if f != 195 {
		goto j
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	j = X
k:
	if j != 102 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	C = 4681275208860958720
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	Z = Fn2631(m, b+240, b+224)
	a = m.M
	if Z != 0 {
		c = e
		goto b
	}
	goto a
f:
	if f != 195 {
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	i = U
m:
	if i != 102 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	A = 4681274109349330944
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	W = Fn2631(m, b+208, b+192)
	a = m.M
	if W == 0 {
		goto a
	}
	c = e
	goto b
g:
	if f != 195 {
		goto n
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	h = O
o:
	switch h&65535 + -99 {
	case 0:
		goto p
	default:
		goto a
	case 3:
		goto q
	case 10:
		goto r
	}
h:
	if f != 195 {
		goto s
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	g = J
t:
	switch g&65535 + -97 {
	case 0:
		goto u
	default:
		goto a
	case 5:
		goto v
	}
s:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	g = K
	goto t
v:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	q = 4681267512279564288
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	N = Fn2631(m, b+48, b+32)
	a = m.M
	if N == 0 {
		goto a
	}
	c = e
	goto b
u:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	o = 4681265863012122624
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = o
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	L = Fn2631(m, b+16, b)
	a = m.M
	if L == 0 {
		goto a
	}
	c = e
	goto b
n:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	h = P
	goto o
r:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	y = 4681272460081889280
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = y
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	T = Fn2631(m, b+176, b+160)
	a = m.M
	if T == 0 {
		goto a
	}
	c = e
	goto b
q:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	u = 4681269161547005952
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	R = Fn2631(m, b+144, b+128)
	a = m.M
	if R != 0 {
		c = e
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	w = 4681270810814447616
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = w
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	S = Fn2631(m, b+112, b+96)
	a = m.M
	if S == 0 {
		goto a
	}
	c = e
	goto b
p:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	s = 4679951396861116416
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	Q = Fn2631(m, b+80, b+64)
	a = m.M
	if Q == 0 {
		goto a
	}
	c = e
	goto b
l:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	i = V
	goto m
j:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	j = Y
	goto k
}
func Fn881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, u, i, am, an, c, v, q, ao, ap, aq, w, ar int32
	var as, x, y, z, r, l, at, au, av, j, n, A, aw, B, ax, s int32
	var C, D, ay, az, E, F, aA, G, aB, t, H, I, aC, J, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL int32
	var k, aM, aN, K, h, L, N, aO, aP, aQ, aR, aS, O, P, Q, R int64
	var S, T, U, o, V, aT, aU, W, X, Y, Z, aa, p, ab, g, ac int64
	var ad, ae, aV, d, aW, aX, aY, aZ, a0, a1, af, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, ag int64
	var bo, bp, e, f, ah, ai float64
	aj = m.G0
	b = aj - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(ak-(b+640)) < 131073 {
		goto h
	}
	Fn937(m, b+640)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
h:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 6 {
		goto n
	}
	if u != 33 {
		goto o
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	i = b + 576
	am = 0
	an = m.G0
	c = an - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = *(*float64)(unsafe.Add(a, uint32(b+256)))
	q = v + base.I32_trunc_sat_f64_u(bo)
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if ao == am {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ap != 0 {
		goto q
	}
p:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = K
b:
	N = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = N
	aO = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aO
	w = base.I32_wrap_i64(N)
	if w == 33 {
		goto r
	}
	if w != 6 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665131079630323712
i:
	m.G0 = c + 48
	aR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	ar = Fn2630(m, b+240, 7648, 8)
	a = m.M
	if ar != 0 {
		goto t
	}
o:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	x = 72
	y = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[15]))))
	r = y * 12
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	at = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	if uint32(at) <= uint32(l) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16]))) = l + z
	au = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(l)>>4)))) = uint8(x)
	j = l
v:
	n = as + j
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	O = 4640924231633207296
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = O
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	A = b + 160
	e = *(*float64)(unsafe.Add(a, uint32(A)))
	Q = *(*int64)(unsafe.Add(a, uint32(A)+8))
	R = Q + -1
	if 3 < uint64(R) {
		goto c
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto w
	}
	S = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(S) {
		goto x
	}
	T = S
y:
	o = T
j:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	E = az + j
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	if o == 0 {
		goto z
	}
	V = o
A:
	*(*int64)(unsafe.Add(a, uint32(E+ay)+16)) = V
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	F = b + 144
	f = *(*float64)(unsafe.Add(a, uint32(F)))
	W = *(*int64)(unsafe.Add(a, uint32(F)+8))
	X = W + -1
	if 3 < uint64(X) {
		goto d
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto B
	}
	Y = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(Y) {
		goto C
	}
	Z = Y
D:
	p = Z
k:
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aC + j
	*(*int32)(unsafe.Add(a, uint32(J))) = 2
	if p == 0 {
		goto E
	}
	ab = p
F:
	*(*int64)(unsafe.Add(a, uint32(J+8)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	ac = 4640924231633207296
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(j)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	aV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	Fn831(m, b+624, b+128, b+112, b+96, b+80)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	aW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	Fn1018(m, b+480, b+64, b+48, b+32, b+16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	Fn2536(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 2688
	return
f:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	Fn1727(m, b+624, b+288, b+272)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto e
t:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bd
	Fn2649(m, b+592, b+224, 67064, 1474856)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bj
	Fn1716(m, b+400, b+208, b+192, b+176)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto e
n:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	Fn1541(m, b+416, b+384)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(af+-1) {
		goto G
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+416))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto g
	}
	goto f
q:
	aq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h = *(*int64)(unsafe.Add(a, uint32(v+aq)))
	if h == 0 {
		L = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = L
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = L
		goto b
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
		goto b
	}
	if h&4398046511104 != 0 {
		Fn2519(m, c+32, h)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665148671816368128
	goto i
r:
	aP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aQ
	Fn1317(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	bp = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bp))
	goto i
u:
	av = Fn2540(m, z, x)
	a = m.M
	j = av
	goto v
c:
	o = Q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto j
w:
	if base.F64_ge(e, float64(0)) == 0 {
		goto H
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
H:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	D = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
I:
	o = base.I64_extend_i32_u(D) | -2212217395085312
	goto j
x:
	T = 9221120237041090560
	goto y
l:
	aw = 0
	B = Fn2518(m, aw, 4)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	s = B + ax
	U = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(e, float64(0))
	if uint64(U) < 4294967296 {
		goto J
	}
	C = 2
K:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	D = B
	goto I
J:
	C = 1
	goto K
z:
	V = -2243003720663040
	goto A
d:
	p = W<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
B:
	if base.F64_ge(f, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
L:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	I = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
M:
	p = base.I64_extend_i32_u(I) | -2212217395085312
	goto k
C:
	Z = 9221120237041090560
	goto D
m:
	aA = 0
	G = Fn2518(m, aA, 4)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	t = G + aB
	aa = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(f, float64(0))
	if uint64(aa) < 4294967296 {
		goto N
	}
	H = 2
O:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = H
	I = G
	goto M
N:
	H = 1
	goto O
E:
	ab = -2243003720663040
	goto F
g:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a5
	Fn2649(m, b+608, b+352, 67064, 1232864)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bb
	Fn1716(m, b+624, b+336, b+320, b+304)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
G:
	if af == 0 {
		goto f
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a3
	aG = Fn2524(m, b+368)
	a = m.M
	if aG == 0 {
		goto f
	}
	goto g
	goto g
}
func Fn882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, B, C, D, h, E, F, o, f, g, G, H, I, J, K int32
	var p, d, L, N, O, q, P, Q, R, S, T, U int32
	var r, V, W, X, s, t, u, v, Y, Z, w, aa, ab, ac, ad, i int64
	var ae, af, ag, ah, e, ai, j, x, aj, ak, k, al, am, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, y int64
	var aH, c, aI, l, aJ, z, aK, n, aL float64
	_ = G
	A = m.G0
	b = A - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(B-(b+320)) < 131073 {
		goto d
	}
	Fn937(m, b+320)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	Fn2649(m, b+288, b+224, 97144, 1232720)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	s = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	aH = *(*float64)(unsafe.Add(a, uint32(b)+304))
	h = base.I32_trunc_sat_f64_u(aH)
	t = s & 4294967295
	if t != 7 {
		goto j
	}
	if h == 0 {
		goto e
	}
j:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto k
	}
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Fn1565(m, b+2368, b+208, 97144, b+192, 1232792, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	f = o + h
	g = base.I32_wrap_i64(t)
	G = base.B2i32(g != 72)
	c = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(l2))) = c
	w = 1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	if g != 72 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	i = 1
	l = base.F64_convert_i32_u(H)
n:
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = i
	if i != 1 {
		goto o
	}
	if base.F64_lt(c, l) != 0 {
		goto f
	}
e:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2384
	return
a:
	return
k:
	Fn2538(m, 42, 67144)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	Fn1724(m, b+2368, b+176)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aI = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	i = ad
	l = aI
	goto n
f:
	if g != 72 {
		goto p
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	d = base.I32_trunc_sat_f64_u(c)
q:
	if 2147483646 < uint32(d) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(L) <= uint32(d) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(N) <= uint32(d) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(o+O+d<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto r
	}
	k = 1
	n = base.F64_reinterpret_i64(e)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = n
c:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn881(m, b+2368, b, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	aL = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = base.F64_add(aL, float64(1))
	goto l
o:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	J = Fn2643(m, b+160, b+144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != -1 {
		goto e
	}
	goto f
p:
	if g&-129 != 67 {
		goto s
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	Fn1120(m, b+2368, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	goto c
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto t
	}
	p = 0
u:
	d = p
	goto q
t:
	p = -1
	goto u
h:
	al = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn1717(m, b+272, b+64, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(h)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	Fn1617(m, b+2368, b+32, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aK = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	k = ak
	n = aK
	goto i
r:
	if e&4398046511104 == 0 {
		goto v
	}
	q = b + 2368
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	j = ai
	z = aJ
w:
	if base.I32_wrap_i64(j) != 0 {
		k = j
		n = z
		goto i
	}
	goto b
v:
	j = int64(uint64(e)>>43) & 255
	z = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto w
s:
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	Fn1717(m, b+2368, b+128, b+112)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	goto c
}
func Fn896(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, Q, R, S, T, l, n, i, f, U, V, W, X, c, Y int32
	var g, o, p, Z, q, aa, r, j, ab, ac, s, ad, e, ae, t, af int32
	var u, v, ag, ah, ai, aj, w, ak, x, y, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, z, ay, A, az, aA, B, aB, C, D int32
	var aC, aD, aE, aF, aG, aH, aI, aJ int32
	var d, E, F, aK, aL, aM, aN, aO, k, aP, aQ, aR, aS, G, H, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, h, a5, a6, a7, a8 int64
	var I, J, K, L, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, N int64
	var bj, bk, O float64
	P = m.G0
	b = P - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(Q-(b+432)) < 131073 {
		goto e
	}
	Fn937(m, b+432)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[15]))))
	i = l * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	if uint32(U) <= uint32(f) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16]))) = f + n
	V = *(*int32)(unsafe.Add(a, _consts[18]))
	W = 37
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(f)>>4)))) = uint8(W)
	c = f
h:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Y+c))) = S
	g = c + 32
	o = 0
i:
	p = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Z + g
	*(*uint8)(unsafe.Add(a, uint32(q+-16))) = uint8(p)
	E = 0
	*(*int64)(unsafe.Add(a, uint32(q+-24))) = E
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	r = aa + g
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = E
	j = o + 2
	if 2 != j {
		g = g + 32
		o = j
		goto i
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	s = ac + c + j<<4
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(ab)
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ad+c)+4)) = 3
	e = T + c
	bj = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bj
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(F)
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto b
	}
	ae = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if t == ae {
		goto b
	}
	if uint32(c) < uint32(t) {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	u = int32(uint32(c) >> 5)
	v = af + u&134217472 + u&224
	aK = *(*int64)(unsafe.Add(a, uint32(v)))
	aL = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if aK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aL^-1) == 0 {
		goto b
	}
j:
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(c)>>9)))) = uint8(ah)
b:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aN
	Fn2649(m, b+400, b+272, 94616, 1239632)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+400))
	k = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aO
	bk = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	aj = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if w == aj {
		goto c
	}
	if uint32(c) < uint32(w) {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	x = int32(uint32(c) >> 5)
	y = ak + x&134217472 + x&224
	aP = *(*int64)(unsafe.Add(a, uint32(y)))
	aQ = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if aP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aQ^-1) == 0 {
		goto c
	}
k:
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(c)>>9)))) = uint8(am)
c:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	Fn2649(m, b+320, b+256, 73696, 1239704)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	ao = Fn2630(m, b+240, 93824, 2)
	a = m.M
	if ao == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto m
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	Fn1565(m, b+384, b+224, 99136, b+208, 1239776, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
d:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 2480
	return
a:
	return
g:
	X = Fn2540(m, n, 37)
	a = m.M
	c = X
	goto h
n:
	Fn2538(m, 42, 67144)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2538(m, 42, 67144)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	Fn2649(m, b+384, b+192, 73696, 1239848)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	as = Fn2630(m, b+176, 93816, 2)
	a = m.M
	if as == 0 {
		goto o
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	Fn2649(m, b+368, b+160, 99152, 1239920)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	au = Fn2630(m, b+144, 98064, 7)
	a = m.M
	if au != 0 {
		goto p
	}
o:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn1727(m, b+320, b+16, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto d
p:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[13]))
	z = Fn2518(m, aw, 6)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	A = z + ay
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(A))) = ax + 776
	az = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(az)
	O = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = O
	aA = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if B == aA {
		goto f
	}
	if uint32(c) < uint32(B) {
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	C = int32(uint32(c) >> 5)
	D = aB + C&134217472 + C&224
	a7 = *(*int64)(unsafe.Add(a, uint32(D)))
	a8 = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if a7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(a8^-1) == 0 {
		goto f
	}
q:
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(c)>>9)))) = uint8(aD)
f:
	I = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	Fn2649(m, b+336, b+128, 81912, 1240064)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	L = 4681551186279530496
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	Fn1723(m, b+320, b+112, b+96, b+80, b+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aG == 0 {
		goto n
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	Fn1565(m, b+320, b+48, 99136, b+32, 1240136, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn948(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, S, T, U, V, q, r, W, X, Y, Z, aa, ab, s, t int32
	var u, l, h, ac, ad, ae, g, i, v, af, w, ag, n, x, y, ah int32
	var ai, z, aj, ak, al, am, an int32
	var d, ao, ap, aq, ar, A, as, at, au, av, B, aw, ax, ay, az, aA int64
	var aB, aC, aD, f, C, aE, aF, aG, aH, j, aI, aJ, aK, aL, aM, aN int64
	var D, E, F, G, H, k, I, e, J, aO, aP, aQ, K, L, aR, aS int64
	var aT, o, aU, aV, aW, aX, aY, aZ int64
	var N, O, P, Q, c, a0, p float64
	_, _ = W, X
	R = m.G0
	b = R - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(S-(b+592)) < 131073 {
		goto d
	}
	Fn937(m, b+592)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	ar = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	Fn1155(m, b+576, b+352, b+336)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+576))
	A = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	if base.I32_wrap_i64(A) != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto e
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	au = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	av = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	Fn1155(m, b+576, b+320, b+304)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+576))
	B = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if B != 1 {
		goto i
	}
	q = base.F64_ne(O, float64(0))
	if q != 0 {
		goto b
	}
	if q != 0 {
		goto j
	}
	P = float64(0)
k:
	p = P
	o = 2
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if al == 0 {
		goto l
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	Fn1160(m, b+384, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	m.G0 = b + 2640
	return
a:
	return
l:
	Fn2538(m, 42, 64120)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	W = 0
	aw = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aw
	X = 8
	ax = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	aC = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	Fn1155(m, b+544, b+288, b+272)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	aE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	Fn1723(m, b+528, b+256, b+240, b+224, b+208)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	Fn1716(m, b+512, b+192, b+176, b+160)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	t = 72
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[15]))))
	l = s * 12
	h = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17])))
	if uint32(ac) <= uint32(h) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16]))) = h + u
	ad = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(h)>>4)))) = uint8(t)
	g = h
n:
	i = ab + g
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	v = b + 144
	c = *(*float64)(unsafe.Add(a, uint32(v)))
	D = *(*int64)(unsafe.Add(a, uint32(v)+8))
	E = D + -1
	if 3 < uint64(E) {
		goto c
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto o
	}
	F = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(F) {
		goto p
	}
	G = F
q:
	k = G
g:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	z = ai + g
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	if k == 0 {
		goto r
	}
	I = k
s:
	*(*int64)(unsafe.Add(a, uint32(z+ah)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	aO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	Fn1100(m, b+496, b+128, b+112, b+96, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	K = 4679042100744945664
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	Fn1718(m, b+384, b+64, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+392))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	p = a0
	o = aT
	goto f
i:
	if base.I32_wrap_i64(B) != 1 {
		goto b
	}
	r = base.I32_trunc_sat_f64_u(O)
	if r != 0 {
		goto b
	}
	if r != 0 {
		goto t
	}
	Q = float64(0)
u:
	p = Q
	o = 2
	goto f
j:
	P = float64(1)
	goto k
t:
	Q = float64(1)
	goto u
m:
	ae = Fn2540(m, u, t)
	a = m.M
	g = ae
	goto n
c:
	k = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto g
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
v:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	y = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
w:
	k = base.I64_extend_i32_u(y) | -2212217395085312
	goto g
p:
	G = 9221120237041090560
	goto q
h:
	af = 0
	w = Fn2518(m, af, 4)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	n = w + ag
	H = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(n))) = base.F64_lt(c, float64(0))
	if uint64(H) < 4294967296 {
		goto x
	}
	x = 2
y:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	y = w
	goto w
x:
	x = 1
	goto y
r:
	I = -2243003720663040
	goto s
}
func Fn964(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, L, q, r, s, n, h, N, O, P, Q, g, R int32
	var t, i, u, S, T, U, v, f, V, W, c, w, o, X, Y, Z int32
	var x, aa, ab, ac, ad, ae, y, af, z, ag, A, ah, ai, aj, ak, al int32
	var d, am, an, ao, ap, aq, ar, as, at, au, av, B, e, C, D, aw int64
	var ax, ay, az, aA, E, j, aB, aC, aD, aE, aF, k, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, l, aY int64
	var aZ, a0, a1, F, a2, a3, a4 int64
	var a5, a6, G, H, p, a7 float64
	_ = T
	I = m.G0
	b = I - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(J-(b+640)) < 131073 {
		goto c
	}
	Fn937(m, b+640)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	L = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[15]))))
	n = r * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16])))
	N = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	if uint32(N) <= uint32(h) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16]))) = h + s
	O = *(*int32)(unsafe.Add(a, _consts[18]))
	P = 72
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(h)>>4)))) = uint8(P)
	g = h
g:
	R = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	i = t + g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	u = g + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	base.MemoryFill(m, t+u, int32(0), int32(32))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(q+g))) = S
	am = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = am
	T = 8
	an = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	at = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aq
	Fn1155(m, b+592, b+352, b+336)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 33 {
		goto h
	}
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	f = b + 480
	V = 0
	W = m.G0
	c = W - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*float64)(unsafe.Add(a, uint32(b+320)))
	o = w + base.I32_trunc_sat_f64_u(a5)
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if X == V {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if Y != 0 {
		goto j
	}
i:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = B
b:
	D = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D
	aw = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw
	x = base.I32_wrap_i64(D)
	if x == 33 {
		goto k
	}
	if x != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665131079630323712
d:
	m.G0 = c + 48
	az = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	aa = Fn2630(m, b+304, 64280, 8)
	a = m.M
	H = base.F64_convert_i32_s(aa)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = H
	E = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	aB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	aD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	aF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aF
	Fn1723(m, b+560, b+288, b+272, b+256, b+240)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 72
	p = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = p
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	aG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	Fn1716(m, b+432, b+224, b+208, b+192)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	Fn1119(m, b+400, b+176, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	Fn1520(m, b+544, b+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = 0
	af = *(*int32)(unsafe.Add(a, _consts[81]))
	z = Fn2518(m, y, 6)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	A = z + ag
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A))) = af + 35
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(z)
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ah = *(*int32)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(a7))+12))
	if ah == 0 {
		goto n
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	Fn2649(m, b+496, b+128, 64352, 1050912)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	Fn1716(m, b+512, b+112, b+96, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = p
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	Fn1119(m, b+400, b+16, b)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
		*(*float64)(unsafe.Add(a, uint32(l0))) = p
		m.G0 = b + 2688
		return
	}
a:
	return
f:
	Q = Fn2540(m, s, 72)
	a = m.M
	g = Q
	goto g
h:
	if v == 6 {
		goto o
	}
	G = float64(0)
p:
	H = G
	goto m
j:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = *(*int64)(unsafe.Add(a, uint32(w+Z)))
	if e == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn2519(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665148671816368128
	goto d
k:
	ax = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ay
	Fn1317(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a6))
	goto d
o:
	G = float64(1)
	goto p
n:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	aY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn1253(m, b+512, b+64, b+48, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1108(m *base.Module, l0 int32, l1 int32) {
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
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	if ay != 0 {
		goto p
	}
	Fn2542(m)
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
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[82]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[15]))))
	A = U * 12
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[16])))
	aI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[17])))
	if uint32(aI) <= uint32(p) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[16]))) = p + V
	aJ = *(*int32)(unsafe.Add(a, _consts[18]))
	aK = 195
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(p)>>4)))) = uint8(aK)
	r = p
	goto c
w:
	r = T
	goto c
x:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aF
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	a1 = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a1) >> 20)
	aG = *(*int32)(unsafe.Add(a, _consts[85]))
	aH = Fn2512(m, aG, 33561962, g)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = g + 32
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16]))) = o + S
	aD = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(o)>>4)))) = uint8(R)
	T = o
	goto h
p:
	az = 0
	aX = *(*int64)(unsafe.Add(a, _consts[86]))
	aY = *(*int64)(unsafe.Add(a, _consts[87]))
	ae = aX + aY
	D = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	aZ = *(*int64)(unsafe.Add(a, _consts[89]))
	if aZ < 51 {
		F = D
		goto z
	}
	a0 = *(*int64)(unsafe.Add(a, _consts[90]))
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
	aj = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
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
	*(*int64)(unsafe.Add(a, _consts[86])) = 0
	Fn2561(m, ae)
	a = m.M
K:
	if uint32(i) < 8193 {
		goto L
	}
	aA = Fn2562(m, i, R)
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[82]))))
	aB = Fn2560(m, y)
	a = m.M
	if aB == 0 {
		goto x
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[15]))))
	z = y * 12
	o = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	aC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17])))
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
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	if aM != 0 {
		goto M
	}
	Fn2542(m)
	a = m.M
	goto i
N:
	r = Y
	goto c
O:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = aT
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	a6 = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(a6) >> 20)
	aU = *(*int32)(unsafe.Add(a, _consts[85]))
	aV = Fn2512(m, aU, 33561962, h)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = h + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[16]))) = q + X
	aR = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(q)>>4)))) = uint8(W)
	Y = q
	goto j
M:
	aN = 0
	a2 = *(*int64)(unsafe.Add(a, _consts[86]))
	a3 = *(*int64)(unsafe.Add(a, _consts[87]))
	an = a2 + a3
	G = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	a4 = *(*int64)(unsafe.Add(a, _consts[89]))
	if a4 < 51 {
		I = G
		goto Q
	}
	a5 = *(*int64)(unsafe.Add(a, _consts[90]))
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
	as = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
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
	*(*int64)(unsafe.Add(a, _consts[86])) = 0
	Fn2561(m, an)
	a = m.M
ab:
	if uint32(j) < 8193 {
		goto ac
	}
	aO = Fn2562(m, j, W)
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[82]))))
	aP = Fn2560(m, B)
	a = m.M
	if aP == 0 {
		goto O
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[15]))))
	C = B * 12
	q = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[16])))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[17])))
	if uint32(aQ) <= uint32(q) {
		j = X
		goto i
	}
	goto P
t:
	ac = f
	goto u
}
func Fn1117(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, ap, aq, ar, as, at, au, av, aw, ax, O, ay, az, P, aA, aB int64
	var aC, aD, Q, aE, aF int64
	var aG, b, k, A, R, B, l, S, T, aH, U, q, aI, r, s, V int32
	var n, W, X, o, C, aJ, D, E, aK, Y, p, F, aL, aM, Z, aa int32
	var aN, aO, aP, aQ, ab, ac, f, ad, G, t, H, u, aR, aS, aT, aU int32
	var aV, I, ae, af, v, J, ag, d, aW int32
	var aX, w, aY, x, e, ah, c, ai, K, aj, aZ, g, L, ak, al, i float64
	var am, an, y, ao, a0, z, j, a1, h float64
	N = 0
	aG = m.G0
	b = aG - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&-129 != 67 {
		d = -1
		goto a
	}
	A = -1
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(l0)))
	B = base.I32_trunc_sat_f64_u(aX)
	l = R + B
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if S != A {
		p = S
		goto p
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	T = b + 112
	w = float64(0)
	aH = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*float64)(unsafe.Add(a, uint32(T)))
	q = U + base.I32_trunc_sat_f64_u(aY)
	aI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	s = *(*int32)(unsafe.Add(a, uint32(U+(aI-r)+-4)))
	if s < aH {
		e = w
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if -1 < V {
		E = V
		goto h
	}
	ar = *(*int64)(unsafe.Add(a, uint32(T)+8))
	n = base.I32_wrap_i64(ar)
	if 83 <= n {
		goto q
	}
	o = 1
d:
	C = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if -1 < C {
		goto r
	}
	if s < r {
		e = w
		goto c
	}
	x = base.F64_floor(base.F64_div(base.F64_convert_i32_s(s-r), base.F64_convert_i32_u(o)))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto i
	}
	D = base.I32_trunc_sat_f64_s(x)
s:
	if D < 0 {
		e = w
		goto c
	}
	E = D
h:
	e = base.F64_convert_i32_u(E)
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto j
	}
	Y = base.I32_trunc_sat_f64_s(e)
t:
	p = Y
p:
	if p == 0 {
		d = A
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	if k != 195 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if F < 1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	ah = base.F64_convert_i32_u(aL)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ah
	z = ah
e:
	j = base.F64_add(z, float64(-48))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto k
	}
	f = base.I32_trunc_sat_f64_s(j)
w:
	if 9 < uint32(f) {
		d = A
		goto a
	}
	if f != 0 {
		goto x
	}
	ad = -1
y:
	if 1 < p {
		goto z
	}
	G = f
A:
	if f == 0 {
		d = G
		goto a
	}
	if p < 2 {
		d = G
		goto a
	}
	t = f
	H = 0
B:
	u = H + 1
	if k != 195 {
		goto C
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if aR <= u {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l+5+H))))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(aS)
	I = b + 160
l:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	a1 = *(*float64)(unsafe.Add(a, uint32(I)))
	h = base.F64_add(a1, float64(-48))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = h
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto m
	}
	v = base.I32_trunc_sat_f64_s(h)
E:
	J = -1
	if 9 < uint32(v) {
		d = J
		goto a
	}
	if 214748364 < t {
		d = J
		goto a
	}
	if base.B2i32(t == 214748364)&base.B2i32(6 < uint32(v)) != 0 {
		d = J
		goto a
	}
	ag = v + t*10
	if p+-1 != u {
		t = ag
		H = u
		goto B
	}
	d = ag
a:
	m.G0 = b + 192
	return d
F:
	Fn2538(m, 42, 2800)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if !(85 <= uint32(n)) {
		o = 2
		goto d
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto d
	}
	if n == 90 {
		goto G
	}
	W = 8
H:
	if n == 89 {
		goto I
	}
	X = W
J:
	o = X
	goto d
G:
	W = 4
	goto H
I:
	X = 2
	goto J
i:
	aJ = Fn2527(m, x)
	a = m.M
	D = aJ
	goto s
r:
	if C*o+r <= s {
		E = C
		goto h
	}
	e = w
	goto c
j:
	aK = Fn2527(m, e)
	a = m.M
	Y = aK
	goto t
u:
	if k != 67 {
		goto F
	}
	au = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	Fn1097(m, b+176, b+96, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	ao = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ao
	if O == 1 {
		z = ao
		goto e
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	Fn1035(m, b+176, b+64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+176))
	z = a0
	goto e
v:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aM != 1 {
		goto K
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_ge(c, float64(0)) == 0 {
		g = c
		goto f
	}
	if base.F64_lt(c, base.F64_convert_i32_s(F)) == 0 {
		g = c
		goto f
	}
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
M:
	an = base.F64_add(base.F64_convert_i32_u(B), base.F64_convert_i32_s(aa))
N:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(an))+4)))
	y = base.F64_convert_i32_u(aO)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = y
	z = y
	goto e
f:
	L = float64(0)
	if base.F64_gt(g, L)|base.F64_lt(g, L) != 1 {
		i = L
		goto g
	}
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto O
	}
	i = g
g:
	am = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(i, float64(0)) != 0 {
		y = am
		goto n
	}
	if base.F64_ge(i, base.F64_convert_i32_s(F)) != 0 {
		y = am
		goto n
	}
	an = base.F64_add(i, base.F64_convert_i32_u(B))
	goto N
K:
	as = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	Fn1023(m, b+176, b+48)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+176))
	g = aZ
	goto f
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		Z = 0
		goto P
	}
	ai = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), ai)), c)
	if base.F64_lt(K, float64(0)) != 0 {
		goto Q
	}
	aj = K
R:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aj))
P:
	aa = Z
	goto M
Q:
	aj = base.F64_add(K, ai)
	goto R
b:
	return 0
O:
	ak = float64(0)
	al = base.F64_trunc(g)
	if base.F64_eq(al, ak) != 0 {
		i = ak
		goto g
	}
	i = al
	goto g
k:
	if base.F64_lt(j, float64(0)) != 0 {
		goto S
	}
	ab = 2147483647
T:
	if base.F64_ne(j, j) != 0 {
		goto U
	}
	ac = ab
V:
	f = ac
	goto w
S:
	ab = -2147483648
	goto T
U:
	ac = 0
	goto V
x:
	ad = f
	goto y
z:
	G = ad
	goto A
o:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	Q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	if Q == 1 {
		I = b + 160
		goto l
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	Fn1035(m, b+176, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	I = b + 176
	goto l
D:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 9221120237041090560
	goto o
C:
	if k != 67 {
		goto W
	}
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(u)
	aA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Fn1097(m, b+144, b+32, b+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	goto o
W:
	Fn2538(m, 42, 2800)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if base.F64_lt(h, float64(0)) != 0 {
		goto X
	}
	ae = 2147483647
Y:
	if base.F64_ne(h, h) != 0 {
		goto Z
	}
	af = ae
aa:
	v = af
	goto E
X:
	ae = -2147483648
	goto Y
Z:
	af = 0
	goto aa
}
func Fn1212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var eL, c, bH, bI, bJ, az, eM, d, b, bK, O, P, Q, eN, j, x int32
	var aA, eO, R, bL, aB, aC, aD, aE, eP, bM, S, aF, bN, bO, bP, T int32
	var bQ, bR, bS, bT, aG, U, V, bU, bV, aH, bW, bX, W, aI, bY, bZ int32
	var aJ, b0, b1, aK, eQ, eR, b2, aL, eS, b3, e, eT, b4, X, aM, k int32
	var eU, eV, eW, eX, eY, eZ, e0, y, b5, aN, e1, e2, b6, b7, e3, e4 int32
	var e5, b8, b9, ca, cb, cc, e6, e7, cd, ce, aO, cf, aP, e8, cg, ch int32
	var ci, e9, fa, cj, aQ, fb, ck, f, fc, cl, Y, aR, l, fd, fe, ff int32
	var fg, fh, fi, fj, z, cm, aS, fk, fl, cn, co, fm, cp, fn, cq, fo int32
	var fp, fq, aT, cr, fr, aU, aV, cs, n, aW, ct, fs, cu, A, cv, cw int32
	var cx, cy, cz, cA, cB, ft, cC, cD, aX, cE, cF, cG, cH, cI, aY, fu int32
	var Z, aa, cJ, ab, o, cK, aZ, a0, cL, cM, cN, fv, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, ac, cW, a1, ad, cX, ae, af, fw, p, B, a2, cY int32
	var ag, cZ, fx, a3, fy, a4, a5, a6, fz, c0, ah, a7, c1, c2, c3, ai int32
	var c4, c5, c6, c7, a8, aj, ak, c8, c9, a9, da, db, al, ba, dc, dd int32
	var bb, de, df, am, fA, fB, dg, bc, fC, dh, g, fD, di, an, bd, q int32
	var fE, fF, fG, fH, fI, fJ, fK, C, dj, be, fL, fM, dk, dl, fN, fO int32
	var fP, dm, dn, do, dp, fQ, fR, dq, dr, bf, ds, bg, fS, dt, du, ao int32
	var dv, dw, dx, fT, bh, bi, dy, r, bj, dz, fU, dA, D, dB, dC, dD int32
	var dE, dF, dG, dH, fV, dI, dJ, bk, dK, dL, dM, dN, dO, bl, fW, ap int32
	var aq, dP, ar, s, dQ, bm, bn, dR, dS, dT, fX, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, as, d2, bo int32
	var fY, fZ, at, E, t, d3, d4, F, h, f0, d5, G, d6, d7, au, H float64
	var d8, f1, f2, f3, f4, av, I, u, d9, ea, J, i, f5, eb, K, ec float64
	var ed, aw, f6, f7, f8 float64
	var L, bp, v, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, bq, br int64
	var bs, bt, ep, eq, bu, bv, ax, bw, er, bx, es, et, eu, N, by, w int64
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, bz, bA, bB, bC, eG int64
	var eH, bD, bE, ay, bF, eI, bG, eJ, eK int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eM, eQ, e3, e4, e6, e9, fm, fn, fp, fr, fu, fA, fN, fO, fQ, fT
	_ = fW
	eL = m.G0
	c = eL - 16
	m.G0 = c
	Fn1061(m, c, l2)
	a = m.M
	if l2 != 0 {
		goto H
	}
	bH = 33777368
I:
	fY = *(*float64)(unsafe.Add(a, uint32(bH)))
	bI = base.I32_trunc_sat_f64_u(fY)
	bJ = 2147483647
	if uint32(bI) < uint32(bJ) {
		goto J
	}
	az = bJ
K:
	eM = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	b = *(*int32)(unsafe.Add(a, _consts[91]))
	if l2 != 0 {
		goto L
	}
	bK = 33778252
M:
	O = *(*int32)(unsafe.Add(a, uint32(bK)))
	if O < 1 {
		cg = b
		goto N
	}
	P = 0
O:
	if l1 < 1 {
		goto P
	}
	Q = d + az + P<<4
	eN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	j = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	x = *(*int32)(unsafe.Add(a, uint32(Q)))
	aA = (eN+-1)*j + x
	eO = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fZ = *(*float64)(unsafe.Add(a, _consts[92]))
	at = base.F64_convert_i32_s(j)
	E = fZ
	R = l0
Q:
	bL = d + base.I32_trunc_sat_f64_u(E) + R<<3
	aB = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if aB < x {
		au = E
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(bL)))
	if aA < aC {
		au = E
		goto c
	}
	if x < aC {
		goto R
	}
	aD = x
S:
	aE = aD - x
	if j < 1 {
		goto h
	}
	if aE < 1 {
		goto h
	}
	eP = base.I32_rem_u_s(aE, j)
	h = base.F64_convert_i32_u(eP)
T:
	if aB < aA {
		goto U
	}
	aI = aA
V:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto i
	}
	aJ = base.I32_trunc_sat_f64_s(h)
	d5 = E
W:
	if aJ != 0 {
		goto X
	}
	b0 = 0
Y:
	b1 = b0 + aD
	if aI < b1 {
		au = d5
		goto c
	}
	aK = b1
Z:
	eQ = 0
	eR = *(*int32)(unsafe.Add(a, _consts[91]))
	b2 = (eR + 1) << 3
	aL = *(*int32)(unsafe.Add(a, _consts[93]))
	if b2 <= aL {
		goto aa
	}
	if aL != 0 {
		goto ab
	}
	G = float64(4096)
ac:
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto j
	}
	b3 = base.I32_trunc_sat_f64_s(G)
ad:
	e = b3
ae:
	if e < b2 {
		e = e << 1
		goto ae
	}
	if uint32(e) < 8193 {
		goto af
	}
	eT = Fn2540(m, e, 0)
	a = m.M
	y = eT
d:
	b5 = 2147483647
	if uint32(y) < uint32(b5) {
		goto ag
	}
	aN = b5
ah:
	d6 = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(d6, float64(0)) != 0 {
		goto k
	}
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[91]))
	b6 = e2 << 3
	if b6 == e1 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, b7+aN, b7+base.I32_trunc_sat_f64_u(d6), b6)
k:
	*(*int64)(unsafe.Add(a, _consts[94])) = 195
	e3 = 0
	*(*float64)(unsafe.Add(a, _consts[92])) = base.F64_convert_i32_u(aN)
	*(*int32)(unsafe.Add(a, _consts[93])) = e
aa:
	et = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(c))) = et
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[91]))
	d7 = *(*float64)(unsafe.Add(a, _consts[92]))
	b8 = e5<<3 + base.I32_trunc_sat_f64_u(d7)
	b9 = 2147483647
	if uint32(b8) < uint32(b9) {
		goto ai
	}
	ca = b9
aj:
	cb = d + ca
	cc = eO + aK
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	e6 = 0
	e7 = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = e7 + 1
	cd = aK + j
	if cd <= aI {
		aK = cd
		goto Z
	}
	au = d7
c:
	ce = R + 1
	if ce < R {
		goto ak
	}
	aO = ce
al:
	if aO < l1+l0 {
		E = au
		R = aO
		goto Q
	}
P:
	cf = P + 1
	if cf < P {
		goto am
	}
	aP = cf
an:
	if aP < O {
		P = aP
		goto O
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[91]))
	cg = e8
N:
	ch = 3
	ci = l0 << (uint(ch) % 32)
	e9 = 0
	fa = *(*int32)(unsafe.Add(a, _consts[91]))
	cj = (fa + l1) << (uint(ch) % 32)
	aQ = *(*int32)(unsafe.Add(a, _consts[93]))
	if cj <= aQ {
		goto ao
	}
	if aQ != 0 {
		goto ap
	}
	H = float64(4096)
aq:
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto l
	}
	ck = base.I32_trunc_sat_f64_s(H)
ar:
	f = ck
as:
	if f < cj {
		f = f << 1
		goto as
	}
	if uint32(f) < 8193 {
		goto at
	}
	fc = Fn2540(m, f, 0)
	a = m.M
	z = fc
e:
	cm = 2147483647
	if uint32(z) < uint32(cm) {
		goto au
	}
	aS = cm
av:
	d8 = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(d8, float64(0)) != 0 {
		goto m
	}
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[91]))
	cn = fl << 3
	if cn == fk {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, co+aS, co+base.I32_trunc_sat_f64_u(d8), cn)
m:
	*(*int64)(unsafe.Add(a, _consts[94])) = 195
	fm = 0
	*(*float64)(unsafe.Add(a, _consts[92])) = base.F64_convert_i32_u(aS)
	*(*int32)(unsafe.Add(a, _consts[93])) = f
ao:
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eu
	*(*int64)(unsafe.Add(a, uint32(c))) = eu
	cp = l1 << 3
	if cp == 0 {
		goto aw
	}
	fn = 0
	f1 = *(*float64)(unsafe.Add(a, _consts[92]))
	cq = d + base.I32_trunc_sat_f64_u(f1)
	fo = *(*int32)(unsafe.Add(a, _consts[91]))
	base.MemoryCopy(m, cq+fo<<3, cq+ci, cp)
aw:
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = fq + l1
	aT = l1 - b + cg
	cr = aT + b
	if aT < 2 {
		goto ax
	}
	fr = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	f2 = *(*float64)(unsafe.Add(a, _consts[92]))
	aV = base.I32_trunc_sat_f64_u(f2)
	cs = aU + aV
	n = b + 1
ay:
	aW = n << 3
	ct = cs + aW
	fs = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if n <= b {
		aX = aW
		goto n
	}
	A = aW
	cv = n + -1
az:
	cw = cs + A
	cx = *(*int32)(unsafe.Add(a, uint32(cw+-8)))
	if cx <= cu {
		aX = A
		goto n
	}
	cy = aV + A
	cz = 2147483647
	if uint32(cy) < uint32(cz) {
		goto aA
	}
	cA = cz
aB:
	cB = aU + cA
	ft = *(*int32)(unsafe.Add(a, uint32(cw+-4)))
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(cB))) = cx
	cC = A + -8
	cD = cv + -1
	if b <= cD {
		A = cC
		cv = cD
		goto az
	}
	aX = cC
n:
	cE = aX + aV
	cF = 2147483647
	if uint32(cE) < uint32(cF) {
		goto aC
	}
	cG = cF
aD:
	cH = aU + cG
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = fs
	*(*int32)(unsafe.Add(a, uint32(cH))) = cu
	cI = n + 1
	if cI < n {
		goto aE
	}
	aY = cI
aF:
	if aY < cr {
		n = aY
		goto ay
	}
ax:
	if aT < 1 {
		a1 = b
		goto aG
	}
	fu = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	f3 = *(*float64)(unsafe.Add(a, _consts[92]))
	aa = base.I32_trunc_sat_f64_u(f3)
	cJ = Z + aa
	ab = Z + (aa + b<<3)
	o = b
	cK = b
aH:
	aZ = o << 3
	a0 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if o <= b {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(cJ+aZ+-4)))
	if cM+1 < cL {
		goto o
	}
	if a0 <= cM {
		ac = o
		goto p
	}
	cN = aZ + -8
	fv = *(*int32)(unsafe.Add(a, uint32(cJ+cN)))
	cO = cN + aa
	cP = 2147483647
	if uint32(cO) < uint32(cP) {
		goto aI
	}
	cQ = cP
aJ:
	cR = Z + cQ
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(cR))) = fv
	ac = o
p:
	cW = cK + 1
	if cW < cr {
		ab = ab + 8
		o = ac
		cK = cW
		goto aH
	}
	a1 = ac
aG:
	*(*int32)(unsafe.Add(a, _consts[91])) = a1
	ad = a1 - b
	cX = *(*int32)(unsafe.Add(a, _consts[91]))
	if O < 1 {
		dt = cX
		goto aK
	}
	ae = 0
aL:
	if ad < 1 {
		goto aM
	}
	af = d + az + ae<<4
	fw = *(*int32)(unsafe.Add(a, uint32(af)+4))
	p = *(*int32)(unsafe.Add(a, uint32(af)+8))
	B = *(*int32)(unsafe.Add(a, uint32(af)))
	a2 = (fw+-1)*p + B
	cY = *(*int32)(unsafe.Add(a, uint32(af)+12))
	f4 = *(*float64)(unsafe.Add(a, _consts[92]))
	av = base.F64_convert_i32_s(p)
	I = f4
	ag = b
aN:
	cZ = d + base.I32_trunc_sat_f64_u(I) + ag<<3
	fx = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	a3 = fx - cY
	if a3 < B {
		aw = I
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a4 = fy - cY
	if a2 < a4 {
		aw = I
		goto f
	}
	if B < a4 {
		goto aO
	}
	a5 = B
aP:
	a6 = a5 - B
	if p < 1 {
		goto q
	}
	if a6 < 1 {
		goto q
	}
	fz = base.I32_rem_u_s(a6, p)
	i = base.F64_convert_i32_u(fz)
aQ:
	if a3 < a2 {
		goto aR
	}
	ba = a2
aS:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto r
	}
	bb = base.I32_trunc_sat_f64_s(i)
	eb = I
aT:
	if bb != 0 {
		goto aU
	}
	de = 0
aV:
	df = de + a5
	if ba < df {
		aw = eb
		goto f
	}
	am = df
aW:
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[91]))
	dg = (fB + 1) << 3
	bc = *(*int32)(unsafe.Add(a, _consts[93]))
	if dg <= bc {
		goto aX
	}
	if bc != 0 {
		goto aY
	}
	K = float64(4096)
aZ:
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto s
	}
	dh = base.I32_trunc_sat_f64_s(K)
a0:
	g = dh
a1:
	if g < dg {
		g = g << 1
		goto a1
	}
	if uint32(g) < 8193 {
		goto a2
	}
	fD = Fn2540(m, g, 0)
	a = m.M
	C = fD
g:
	dj = 2147483647
	if uint32(C) < uint32(dj) {
		goto a3
	}
	be = dj
a4:
	ec = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(ec, float64(0)) != 0 {
		goto t
	}
	fL = 0
	fM = *(*int32)(unsafe.Add(a, _consts[91]))
	dk = fM << 3
	if dk == fL {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dl+be, dl+base.I32_trunc_sat_f64_u(ec), dk)
t:
	*(*int64)(unsafe.Add(a, _consts[94])) = 195
	fN = 0
	*(*float64)(unsafe.Add(a, _consts[92])) = base.F64_convert_i32_u(be)
	*(*int32)(unsafe.Add(a, _consts[93])) = g
aX:
	eK = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eK
	*(*int64)(unsafe.Add(a, uint32(c))) = eK
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[91]))
	ed = *(*float64)(unsafe.Add(a, _consts[92]))
	dm = fP<<3 + base.I32_trunc_sat_f64_u(ed)
	dn = 2147483647
	if uint32(dm) < uint32(dn) {
		goto a5
	}
	do = dn
a6:
	dp = d + do
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(dp))) = am
	fQ = 0
	fR = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = fR + 1
	dq = am + p
	if dq <= ba {
		am = dq
		goto aW
	}
	aw = ed
f:
	dr = ag + 1
	if dr < ag {
		goto a7
	}
	bf = dr
a8:
	if bf < ad+b {
		I = aw
		ag = bf
		goto aN
	}
aM:
	ds = ae + 1
	if ds < ae {
		goto a9
	}
	bg = ds
ba:
	if bg < O {
		ae = bg
		goto aL
	}
	fS = *(*int32)(unsafe.Add(a, _consts[91]))
	dt = fS
aK:
	du = dt - cX
	ao = du + ad
	dv = ao << 3
	if dv == 0 {
		goto bb
	}
	f6 = *(*float64)(unsafe.Add(a, _consts[92]))
	dw = d + base.I32_trunc_sat_f64_u(f6)
	base.MemoryCopy(m, dw+ci, dw+b<<3, dv)
bb:
	*(*int32)(unsafe.Add(a, _consts[91])) = ad + l0 + du
	dx = ao + l0
	if ao < 2 {
		goto bc
	}
	fT = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	f7 = *(*float64)(unsafe.Add(a, _consts[92]))
	bi = base.I32_trunc_sat_f64_u(f7)
	dy = bh + bi
	r = l0 + 1
bd:
	bj = r << 3
	dz = dy + bj
	fU = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	if r <= l0 {
		bk = bj
		goto u
	}
	D = bj
	dB = r + -1
be:
	dC = dy + D
	dD = *(*int32)(unsafe.Add(a, uint32(dC+-8)))
	if dD <= dA {
		bk = D
		goto u
	}
	dE = bi + D
	dF = 2147483647
	if uint32(dE) < uint32(dF) {
		goto bf
	}
	dG = dF
bg:
	dH = bh + dG
	fV = *(*int32)(unsafe.Add(a, uint32(dC+-4)))
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = fV
	*(*int32)(unsafe.Add(a, uint32(dH))) = dD
	dI = D + -8
	dJ = dB + -1
	if l0 <= dJ {
		D = dI
		dB = dJ
		goto be
	}
	bk = dI
u:
	dK = bk + bi
	dL = 2147483647
	if uint32(dK) < uint32(dL) {
		goto bh
	}
	dM = dL
bi:
	dN = bh + dM
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = fU
	*(*int32)(unsafe.Add(a, uint32(dN))) = dA
	dO = r + 1
	if dO < r {
		goto bj
	}
	bl = dO
bk:
	if bl < dx {
		r = bl
		goto bd
	}
bc:
	if ao < 1 {
		bo = l0
		goto bl
	}
	fW = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	f8 = *(*float64)(unsafe.Add(a, _consts[92]))
	aq = base.I32_trunc_sat_f64_u(f8)
	dP = ap + aq
	ar = ap + (aq + l0<<3)
	s = l0
	dQ = l0
bm:
	bm = s << 3
	bn = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	dR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if s <= l0 {
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dP+bm+-4)))
	if dS+1 < dR {
		goto v
	}
	if bn <= dS {
		as = s
		goto w
	}
	dT = bm + -8
	fX = *(*int32)(unsafe.Add(a, uint32(dP+dT)))
	dU = dT + aq
	dV = 2147483647
	if uint32(dU) < uint32(dV) {
		goto bn
	}
	dW = dV
bo:
	dX = ap + dW
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(dX))) = fX
	as = s
w:
	d2 = dQ + 1
	if d2 < dx {
		ar = ar + 8
		s = as
		dQ = d2
		goto bm
	}
	bo = as
bl:
	*(*int32)(unsafe.Add(a, _consts[91])) = bo
	m.G0 = c + 16
	return bo - l0
H:
	bH = 33777384
	goto I
J:
	az = bI
	goto K
L:
	bK = 33778256
	goto M
R:
	aD = aC
	goto S
h:
	t = base.F64_convert_i32_s(aE)
	L = base.I64_reinterpret_f64(at)
	bp = L << 1
	if bp == 0 {
		goto x
	}
	if base.F64_ne(at, at) != 0 {
		goto x
	}
	v = base.I64_reinterpret_f64(t)
	bM = 2047
	S = base.I32_wrap_i64(int64(uint64(v)>>52)) & bM
	if S != bM {
		goto bp
	}
x:
	d3 = base.F64_mul(t, at)
	F = base.F64_div(d3, d3)
a:
	h = F
	goto T
bp:
	ee = v << 1
	if uint64(bp) < uint64(ee) {
		goto bq
	}
	if ee == bp {
		goto br
	}
	d4 = t
bs:
	F = d4
	goto a
bq:
	aF = base.I32_wrap_i64(int64(uint64(L)>>52)) & 2047
	if S != 0 {
		goto bt
	}
	bN = 0
	ef = v << 12
	if ef < 0 {
		T = bN
		goto bu
	}
	eg = ef
	bO = bN
bv:
	bP = bO + -1
	eh = eg << 1
	if -1 < eh {
		eg = eh
		bO = bP
		goto bv
	}
	T = bP
bu:
	ei = v << (uint(base.I64_extend_i32_u(1-T)) % 64)
	if aF != 0 {
		ek = ei
		bQ = T
		goto y
	}
	el = ei
	bR = T
bw:
	em = L << 12
	if 0 <= em {
		goto bx
	}
	aG = 0
by:
	bq = L << (uint(base.I64_extend_i32_u(1-aG)) % 64)
	br = el
	U = bR
	V = aG
bz:
	if U <= V {
		bu = br
		aH = U
		goto z
	}
	bs = br
	bU = U
bA:
	bt = bs - bq
	if bt <= -1 {
		ep = bs
		goto A
	}
	if bt != 0 {
		ep = bt
		goto A
	}
	F = base.F64_mul(t, float64(0))
	goto a
br:
	d4 = base.F64_mul(t, float64(0))
	goto bs
y:
	bq = L&4503599627370495 | 4503599627370496
	br = ek
	U = bQ
	V = aF
	goto bz
bt:
	ej = v&4503599627370495 | 4503599627370496
	if aF == 0 {
		el = ej
		bR = S
		goto bw
	}
	ek = ej
	bQ = S
	goto y
bx:
	en = em
	bS = 0
bB:
	bT = bS + -1
	eo = en << 1
	if -1 < eo {
		en = eo
		bS = bT
		goto bB
	}
	aG = bT
	goto by
z:
	bv = bu - bq
	if bv <= -1 {
		ax = bu
		goto B
	}
	if bv != 0 {
		ax = bv
		goto B
	}
	F = base.F64_mul(t, float64(0))
	goto a
bC:
	bu = eq
	aH = V
	goto z
A:
	eq = ep << 1
	bV = bU + -1
	if V < bV {
		bs = eq
		bU = bV
		goto bA
	}
	goto bC
B:
	if 4503599627370495 < uint64(ax) {
		bx = ax
		W = aH
		goto bD
	}
	bw = ax
	bW = aH
bE:
	bX = bW + -1
	er = bw << 1
	if uint64(bw) < 2251799813685248 {
		bw = er
		bW = bX
		goto bE
	}
	bx = er
	W = bX
bD:
	if W <= 0 {
		goto bF
	}
	es = bx + -4503599627370496 | base.I64_extend_i32_u(W)<<52
bG:
	F = base.F64_reinterpret_i64(es | v&int64(-9223372036854775807-1))
	goto a
bF:
	es = int64(uint64(bx) >> (uint(base.I64_extend_i32_u(1-W)) % 64))
	goto bG
U:
	aI = aB
	goto V
i:
	if base.F64_lt(h, float64(0)) != 0 {
		goto bH
	}
	bY = 2147483647
bI:
	if base.F64_ne(h, h) != 0 {
		goto bJ
	}
	bZ = bY
bK:
	f0 = *(*float64)(unsafe.Add(a, _consts[92]))
	aJ = bZ
	d5 = f0
	goto W
bH:
	bY = -2147483648
	goto bI
bJ:
	bZ = 0
	goto bK
X:
	b0 = j - aJ
	goto Y
j:
	eS = Fn2527(m, G)
	a = m.M
	b3 = eS
	goto ad
ab:
	G = base.F64_convert_i32_s(aL)
	goto ac
af:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[82]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<1)+uint32(_consts[15]))))
	aM = b4 * 12
	k = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[16])))
	eU = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[17])))
	if uint32(eU) <= uint32(k) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[16]))) = k + X
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[18]))
	eX = 254
	*(*uint8)(unsafe.Add(a, uint32(eW+int32(uint32(k)>>4)))) = uint8(eX)
	if X == eV {
		y = k
		goto d
	}
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, eZ+k, eY, X)
	y = k
	goto d
bL:
	e0 = Fn2540(m, X, 0)
	a = m.M
	y = e0
	goto d
ag:
	aN = y
	goto ah
ai:
	ca = b8
	goto aj
ak:
	aO = 2147483647
	goto al
am:
	aP = 2147483647
	goto an
l:
	fb = Fn2527(m, H)
	a = m.M
	ck = fb
	goto ar
ap:
	H = base.F64_convert_i32_s(aQ)
	goto aq
at:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[82]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(cl<<1)+uint32(_consts[15]))))
	aR = cl * 12
	l = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[16])))
	fd = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[17])))
	if uint32(fd) <= uint32(l) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[16]))) = l + Y
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[18]))
	fg = 254
	*(*uint8)(unsafe.Add(a, uint32(ff+int32(uint32(l)>>4)))) = uint8(fg)
	if Y == fe {
		z = l
		goto e
	}
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, fi+l, fh, Y)
	z = l
	goto e
bM:
	fj = Fn2540(m, Y, 0)
	a = m.M
	z = fj
	goto e
au:
	aS = z
	goto av
aA:
	cA = cy
	goto aB
aC:
	cG = cE
	goto aD
aE:
	aY = 2147483647
	goto aF
o:
	cS = aZ + aa
	cT = 2147483647
	if uint32(cS) < uint32(cT) {
		goto bN
	}
	cU = cT
bO:
	cV = Z + cU
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(cV))) = cL
	ac = o + 1
	goto p
aI:
	cQ = cO
	goto aJ
bN:
	cU = cS
	goto bO
aO:
	a5 = a4
	goto aP
q:
	u = base.F64_convert_i32_s(a6)
	N = base.I64_reinterpret_f64(av)
	by = N << 1
	if by == 0 {
		goto C
	}
	if base.F64_ne(av, av) != 0 {
		goto C
	}
	w = base.I64_reinterpret_f64(u)
	c0 = 2047
	ah = base.I32_wrap_i64(int64(uint64(w)>>52)) & c0
	if ah != c0 {
		goto bP
	}
C:
	d9 = base.F64_mul(u, av)
	J = base.F64_div(d9, d9)
b:
	i = J
	goto aQ
bP:
	ev = w << 1
	if uint64(by) < uint64(ev) {
		goto bQ
	}
	if ev == by {
		goto bR
	}
	ea = u
bS:
	J = ea
	goto b
bQ:
	a7 = base.I32_wrap_i64(int64(uint64(N)>>52)) & 2047
	if ah != 0 {
		goto bT
	}
	c1 = 0
	ew = w << 12
	if ew < 0 {
		ai = c1
		goto bU
	}
	ex = ew
	c2 = c1
bV:
	c3 = c2 + -1
	ey = ex << 1
	if -1 < ey {
		ex = ey
		c2 = c3
		goto bV
	}
	ai = c3
bU:
	ez = w << (uint(base.I64_extend_i32_u(1-ai)) % 64)
	if a7 != 0 {
		eB = ez
		c4 = ai
		goto D
	}
	eC = ez
	c5 = ai
bW:
	eD = N << 12
	if 0 <= eD {
		goto bX
	}
	a8 = 0
bY:
	bz = N << (uint(base.I64_extend_i32_u(1-a8)) % 64)
	bA = eC
	aj = c5
	ak = a8
bZ:
	if aj <= ak {
		bD = bA
		a9 = aj
		goto E
	}
	bB = bA
	c8 = aj
b0:
	bC = bB - bz
	if bC <= -1 {
		eG = bB
		goto F
	}
	if bC != 0 {
		eG = bC
		goto F
	}
	J = base.F64_mul(u, float64(0))
	goto b
bR:
	ea = base.F64_mul(u, float64(0))
	goto bS
D:
	bz = N&4503599627370495 | 4503599627370496
	bA = eB
	aj = c4
	ak = a7
	goto bZ
bT:
	eA = w&4503599627370495 | 4503599627370496
	if a7 == 0 {
		eC = eA
		c5 = ah
		goto bW
	}
	eB = eA
	c4 = ah
	goto D
bX:
	eE = eD
	c6 = 0
b1:
	c7 = c6 + -1
	eF = eE << 1
	if -1 < eF {
		eE = eF
		c6 = c7
		goto b1
	}
	a8 = c7
	goto bY
E:
	bE = bD - bz
	if bE <= -1 {
		ay = bD
		goto G
	}
	if bE != 0 {
		ay = bE
		goto G
	}
	J = base.F64_mul(u, float64(0))
	goto b
b2:
	bD = eH
	a9 = ak
	goto E
F:
	eH = eG << 1
	c9 = c8 + -1
	if ak < c9 {
		bB = eH
		c8 = c9
		goto b0
	}
	goto b2
G:
	if 4503599627370495 < uint64(ay) {
		bG = ay
		al = a9
		goto b3
	}
	bF = ay
	da = a9
b4:
	db = da + -1
	eI = bF << 1
	if uint64(bF) < 2251799813685248 {
		bF = eI
		da = db
		goto b4
	}
	bG = eI
	al = db
b3:
	if al <= 0 {
		goto b5
	}
	eJ = bG + -4503599627370496 | base.I64_extend_i32_u(al)<<52
b6:
	J = base.F64_reinterpret_i64(eJ | w&int64(-9223372036854775807-1))
	goto b
b5:
	eJ = int64(uint64(bG) >> (uint(base.I64_extend_i32_u(1-al)) % 64))
	goto b6
aR:
	ba = a3
	goto aS
r:
	if base.F64_lt(i, float64(0)) != 0 {
		goto b7
	}
	dc = 2147483647
b8:
	if base.F64_ne(i, i) != 0 {
		goto b9
	}
	dd = dc
ca:
	f5 = *(*float64)(unsafe.Add(a, _consts[92]))
	bb = dd
	eb = f5
	goto aT
b7:
	dc = -2147483648
	goto b8
b9:
	dd = 0
	goto ca
aU:
	de = p - bb
	goto aV
s:
	fC = Fn2527(m, K)
	a = m.M
	dh = fC
	goto a0
aY:
	K = base.F64_convert_i32_s(bc)
	goto aZ
a2:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[82]))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(di<<1)+uint32(_consts[15]))))
	bd = di * 12
	q = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[16])))
	fE = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[17])))
	if uint32(fE) <= uint32(q) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[16]))) = q + an
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[18]))
	fH = 254
	*(*uint8)(unsafe.Add(a, uint32(fG+int32(uint32(q)>>4)))) = uint8(fH)
	if an == fF {
		C = q
		goto g
	}
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, fJ+q, fI, an)
	C = q
	goto g
cb:
	fK = Fn2540(m, an, 0)
	a = m.M
	C = fK
	goto g
a3:
	be = C
	goto a4
a5:
	do = dm
	goto a6
a7:
	bf = 2147483647
	goto a8
a9:
	bg = 2147483647
	goto ba
bf:
	dG = dE
	goto bg
bh:
	dM = dK
	goto bi
bj:
	bl = 2147483647
	goto bk
v:
	dY = bm + aq
	dZ = 2147483647
	if uint32(dY) < uint32(dZ) {
		goto cc
	}
	d0 = dZ
cd:
	d1 = ap + d0
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(d1))) = dR
	as = s + 1
	goto w
bn:
	dW = dU
	goto bo
cc:
	d0 = dY
	goto cd
}
func Fn1225(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, am, b, c, z, e, an, r, A, B, o, C, D, E, F, ao int32
	var ap, s, G, p, H, d, t, I, j, J, K, L, N, aq, O, ar int32
	var P, k, Q, R, S, T, as, U, at, u, V, W, X, Y, au, av int32
	var Z, v, aa, w, ab, ac, x, ad, aw, ax, ay int32
	var q, az, f, aA, aB, aC, aD, aE, ae, af, aF, y, aG, aH, aI, l float64
	var ag, aJ, ah, g, h float64
	var ai, aj, ak, n, aK, aL, i int64
	_ = al
	al = 0
	am = m.G0
	b = am - 32
	m.G0 = b
	q = float64(1)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = c + l1*24
	az = *(*float64)(unsafe.Add(a, _consts[95]))
	e = z + base.I32_trunc_sat_f64_u(az)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch an + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		h = q
		i = 2
	case 4:
		goto k
	case 5, 8:
		goto l
	case 7:
		goto m
	case 9:
		goto n
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 32
	return
a:
	h = g
	i = 2
	goto b
d:
	g = float64(0)
	goto a
n:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn1225(m, b+16, aw)
	a = m.M
	l = *(*float64)(unsafe.Add(a, uint32(b)+16))
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = l
	if 1 < uint64(n+-1) {
		goto o
	}
	ag = float64(0)
	if base.F64_gt(l, ag)|base.F64_lt(l, ag) != 1 {
		goto c
	}
	h = l
	i = n
	goto b
l:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ac == -1 {
		g = q
		goto a
	}
	x = ac
p:
	Fn1225(m, b+16, x)
	a = m.M
	aH = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_eq(aH, float64(0)) != 0 {
		goto d
	}
	aI = *(*float64)(unsafe.Add(a, _consts[95]))
	ad = *(*int32)(unsafe.Add(a, uint32(c+x*24+base.I32_trunc_sat_f64_u(aI))+16))
	if ad != -1 {
		x = ad
		goto p
	}
	g = q
	goto a
m:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa == -1 {
		goto d
	}
	w = aa
	af = float64(0)
q:
	Fn1225(m, b+16, w)
	a = m.M
	aF = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_ne(aF, float64(0)) != 0 {
		goto r
	}
	y = af
s:
	aG = *(*float64)(unsafe.Add(a, _consts[95]))
	ab = *(*int32)(unsafe.Add(a, uint32(c+w*24+base.I32_trunc_sat_f64_u(aG))+16))
	if ab != -1 {
		w = ab
		af = y
		goto q
	}
	g = y
	goto a
k:
	ak = 2
	*(*int64)(unsafe.Add(a, _consts[96])) = ak
	*(*int64)(unsafe.Add(a, _consts[97])) = 4607182418800017408
	h = q
	i = ak
	goto b
j:
	aj = 2
	*(*int64)(unsafe.Add(a, _consts[96])) = aj
	*(*int64)(unsafe.Add(a, _consts[97])) = 4607182418800017408
	h = float64(0)
	i = aj
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s < 1 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = G
t:
	aB = *(*float64)(unsafe.Add(a, _consts[92]))
	H = c + base.I32_trunc_sat_f64_u(aB) + p<<3
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	if d < 256 {
		goto u
	}
	*(*int64)(unsafe.Add(a, _consts[98])) = 2
	*(*int64)(unsafe.Add(a, _consts[99])) = 4607182418800017408
e:
	if s != 0 {
		goto v
	}
	ae = float64(1)
w:
	g = ae
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if r < 65536 {
		goto x
	}
	f = base.F64_convert_i32_u(int32(uint32(r+-65536)>>10) + 55296)
y:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto f
	}
	o = base.I32_trunc_sat_f64_s(f)
z:
	if o < 256 {
		goto A
	}
	ai = 2
	*(*int64)(unsafe.Add(a, _consts[98])) = ai
	*(*int64)(unsafe.Add(a, _consts[99])) = 4607182418800017408
	h = float64(0)
	i = ai
	goto b
x:
	f = base.F64_convert_i32_s(r)
	goto y
f:
	if base.F64_lt(f, float64(0)) != 0 {
		goto B
	}
	A = 2147483647
C:
	if base.F64_ne(f, f) != 0 {
		goto D
	}
	B = A
E:
	o = B
	goto z
B:
	A = -2147483648
	goto C
D:
	B = 0
	goto E
A:
	aA = *(*float64)(unsafe.Add(a, _consts[100]))
	C = o>>3 + base.I32_trunc_sat_f64_u(aA)
	D = 2147483647
	if uint32(C) < uint32(D) {
		goto F
	}
	E = D
G:
	F = c + E
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ap = int32(int64(ao) | int64(int32(1)<<(uint(o&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ap)
	g = float64(0)
	goto a
F:
	E = C
	goto G
u:
	t = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = 255
	if t < I {
		goto H
	}
	j = I
I:
	if t < 256 {
		goto J
	}
	*(*int64)(unsafe.Add(a, _consts[98])) = 2
	*(*int64)(unsafe.Add(a, _consts[99])) = 4607182418800017408
J:
	if j < d {
		goto g
	}
	if (j+d)&1 != 0 {
		P = d
		goto K
	}
	aC = *(*float64)(unsafe.Add(a, _consts[100]))
	J = d>>3 + base.I32_trunc_sat_f64_u(aC)
	K = 2147483647
	if uint32(J) < uint32(K) {
		goto L
	}
	L = K
M:
	N = c + L
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	O = 1
	ar = int32(int64(aq) | int64(O<<(uint(d&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ar)
	P = d + O
K:
	if j == d {
		goto g
	}
	k = P
N:
	aD = *(*float64)(unsafe.Add(a, _consts[100]))
	Q = k>>3 + base.I32_trunc_sat_f64_u(aD)
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto O
	}
	S = R
P:
	T = c + S
	as = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = 1
	at = int32(int64(as) | int64(U<<(uint(k&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(at)
	u = k + U
	aE = *(*float64)(unsafe.Add(a, _consts[100]))
	V = u>>3 + base.I32_trunc_sat_f64_u(aE)
	W = 2147483647
	if uint32(V) < uint32(W) {
		goto Q
	}
	X = W
R:
	Y = c + X
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	av = int32(int64(au) | int64(int32(1)<<(uint(u&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(av)
	if u < j {
		k = k + 2
		goto N
	}
g:
	Z = p + 1
	if Z < p {
		goto S
	}
	v = Z
T:
	if v < s+G {
		p = v
		goto t
	}
	goto e
H:
	j = t
	goto I
L:
	L = J
	goto M
O:
	S = Q
	goto P
Q:
	X = V
	goto R
S:
	v = 2147483647
	goto T
v:
	ae = float64(0)
	goto w
r:
	y = float64(1)
	goto s
c:
	aJ = *(*float64)(unsafe.Add(a, _consts[95]))
	ay = *(*int32)(unsafe.Add(a, uint32(z+base.I32_trunc_sat_f64_u(aJ))+4))
	if ay != 0 {
		goto U
	}
	ah = float64(1)
V:
	g = ah
	goto a
o:
	if n == 0 {
		goto c
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	ax = Fn2524(m, b)
	a = m.M
	if ax != 0 {
		h = l
		i = n
		goto b
	}
	goto c
U:
	ah = float64(0)
	goto V
}
func Fn1235(m *base.Module) int32 {
	a := m.M
	var bN, bO, b, j, an, bP, bQ, bR, bS, bT, bU, ao, ap, q, bV, c int32
	var bW, aq, r, D, bX, ar, bY, bZ, as, d, b0, b1, E, at, b2, F int32
	var au, b3, b4, av, s, b5, b6, aw, b7, ax, b8, ay, R, b9, az, e int32
	var ca, aA, G, S, k, cb, cc, cd, ce, cf, cg, ch, t, aB, T, ci int32
	var cj, aC, aD, ck, cl, H, aE, cm, I, aF, cn, co, aG, J, cp, cq int32
	var aH, U, cr, aI, cs, ct, aJ, V, cu, aK, f, cv, aL, K, W, l int32
	var cw, cx, cy, cz, cA, cB, cC, u, aM, X, cD, cE, aN, aO, cF, cG int32
	var cH, aP, aQ, aR, aS, cI, aT, aU, aV, Y, cJ, aW, g, cK, aX, L int32
	var Z, n, cL, cM, cN, cO, cP, cQ, cR, v, aY, aa, cS, cT, aZ, a0 int32
	var cU, a1, cV, cW, a2, ab, cX, a3, h, cY, a4, N, ac, o, cZ, c0 int32
	var c1, c2, c3, c4, c5, w, a5, ad, c6, c7, a6, a7, c8, a8, c9, da int32
	var a9, ae, db, ba, i, dc, bb, O, af, p, dd, de, df, dg, dh, di int32
	var dj, x, bc, ag, dk, dl, bd, be, dm, dn, do, P, bf, dp, Q, dq int32
	var dr, bg, bh, ah, bi, bj, bk, ai, aj, bl, ds, dt, du, dv, dw, bm int32
	var bn, bo, dx, dy, dz, bp, ak, al, dA, dB, bq, br, bs, bt, dC, dD int32
	var dE, am, dF, bu, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, y, bv, dO, dP, z, bw, dQ, A, bx float64
	var B, by, C, bz, dR, dS, dT, dU, dV float64
	var bA, bB, bC, bD, bE, dW, dX, bF, bG, bH, bI, bJ, bK, bL, bM int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bN, bP, bS, bV, bX, b1, b2, b7, ck, cl, cm, cs, cF, cG, cI, cU
	_, _, _, _, _, _, _ = cV, c8, c9, dm, dA, dC, dE
	bN = 0
	bO = m.G0
	b = bO - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	j = *(*int32)(unsafe.Add(a, _consts[101]))
	an = *(*int32)(unsafe.Add(a, _consts[102]))
	if an <= j {
		q = j
		goto j
	}
	dH = *(*float64)(unsafe.Add(a, _consts[103]))
	if base.F64_eq(dH, float64(0)) != 0 {
		goto w
	}
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	dI = *(*float64)(unsafe.Add(a, _consts[104]))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+base.I32_trunc_sat_f64_u(dI)+j<<1)+4)))
	ao = bR
x:
	if ao != 94 {
		q = j
		goto j
	}
	ap = j + 1
	*(*int32)(unsafe.Add(a, _consts[101])) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4607182418800017408
	q = ap
j:
	if an <= q {
		bu = q
		goto y
	}
	bV = 0
	c = *(*int32)(unsafe.Add(a, _consts[91]))
	bW = *(*int32)(unsafe.Add(a, _consts[105]))
	aq = bW & 16
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	D = q
z:
	bX = 0
	dK = *(*float64)(unsafe.Add(a, _consts[104]))
	ar = r + base.I32_trunc_sat_f64_u(dK)
	dL = *(*float64)(unsafe.Add(a, _consts[103]))
	if base.F64_eq(dL, float64(0)) != 0 {
		goto A
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(ar+D<<1)+4)))
	as = bY
B:
	if as == 93 {
		goto C
	}
	d = Fn1236(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if d != -2 {
		goto D
	}
	b1 = 0
	E = *(*int32)(unsafe.Add(a, _consts[101]))
	at = *(*int32)(unsafe.Add(a, _consts[102]))
	if at <= E {
		goto b
	}
	b2 = 0
	dM = *(*float64)(unsafe.Add(a, _consts[104]))
	F = r + base.I32_trunc_sat_f64_u(dM)
	dN = *(*float64)(unsafe.Add(a, _consts[103]))
	au = base.F64_eq(dN, float64(0))
	if au != 0 {
		goto E
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(F+E<<1)+4)))
	av = b3
F:
	if av != 45 {
		goto b
	}
	s = E + 1
	if at <= s {
		goto b
	}
	if au != 0 {
		goto G
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(F+s<<1)+4)))
	aw = b5
H:
	if aw == 93 {
		goto b
	}
	if aq != 0 {
		goto I
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = s
	ax = b + 160
	b8 = *(*int32)(unsafe.Add(a, _consts[91]))
	ay = (b8 + 1) << 3
	R = *(*int32)(unsafe.Add(a, _consts[93]))
	if ay <= R {
		goto J
	}
	if R != 0 {
		goto K
	}
	y = float64(4096)
L:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto k
	}
	az = base.I32_trunc_sat_f64_s(y)
M:
	e = az
N:
	if e < ay {
		e = e << 1
		goto N
	}
	if uint32(e) < 8193 {
		goto O
	}
	ca = Fn2540(m, e, 0)
	a = m.M
	t = ca
d:
	aB = 2147483647
	if uint32(t) < uint32(aB) {
		goto P
	}
	T = aB
Q:
	bv = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(bv, float64(0)) != 0 {
		goto l
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[91]))
	aC = cj << 3
	if aC == ci {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aD+T, aD+base.I32_trunc_sat_f64_u(bv), aC)
l:
	*(*int64)(unsafe.Add(a, _consts[94])) = 195
	ck = 0
	*(*float64)(unsafe.Add(a, _consts[92])) = base.F64_convert_i32_u(T)
	*(*int32)(unsafe.Add(a, _consts[93])) = e
J:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(ax))) = bA
R:
	bp = 45
	ak = bp
	al = bp
m:
	dA = 0
	dB = *(*int32)(unsafe.Add(a, _consts[91]))
	dV = *(*float64)(unsafe.Add(a, _consts[92]))
	bq = dB<<3 + base.I32_trunc_sat_f64_u(dV)
	br = 2147483647
	if uint32(bq) < uint32(br) {
		goto S
	}
	bs = br
T:
	bt = r + bs
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak
	dC = 0
	dD = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = dD + 1
b:
	dE = 0
	am = *(*int32)(unsafe.Add(a, _consts[101]))
	dF = *(*int32)(unsafe.Add(a, _consts[102]))
	if am < dF {
		D = am
		goto z
	}
	bu = am
y:
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bL
	bM = 4673828216606031872
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	Fn1208(m, bu, b+16)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	dJ = *(*float64)(unsafe.Add(a, _consts[104]))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+base.I32_trunc_sat_f64_u(dJ)+j)+4)))
	ao = bU
	goto x
A:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ar+D)+4)))
	as = bZ
	goto B
U:
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	bK = 4673861201954865152
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	Fn1208(m, d, b+64)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bH
	bI = 4673850206838587392
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	Fn1208(m, d, b+48)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bF
	bG = 4673850206838587392
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	Fn1208(m, s, b+32)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dn = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = D + 1
	dW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dX
	do = *(*int32)(unsafe.Add(a, _consts[91]))
	P = Fn1213(m, c, do-c)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, _consts[105]))
	if bf&2 == dn {
		Q = P
		goto n
	}
	if P < 1 {
		Q = P
		goto n
	}
	dp = Fn1212(m, c, P, base.B2i32(bf&144 == 0))
	a = m.M
	Q = dp
n:
	dR = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(dR, float64(0)) != 0 {
		goto W
	}
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = Q
	aj = dq
X:
	if ai != 1 {
		goto e
	}
	dT = *(*float64)(unsafe.Add(a, _consts[92]))
	bl = aj + base.I32_trunc_sat_f64_u(dT) + c<<3
	ds = *(*int32)(unsafe.Add(a, uint32(bl)))
	if ds != 0 {
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if dt < 1114111 {
		goto e
	}
	du = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = c
	dv = Fn1052(m, 3, du)
	a = m.M
	bo = dv
Y:
	m.G0 = b + 176
	return bo
D:
	if d < 0 {
		goto b
	}
	cl = 0
	H = *(*int32)(unsafe.Add(a, _consts[101]))
	aE = *(*int32)(unsafe.Add(a, _consts[102]))
	if aE <= H {
		goto c
	}
	cm = 0
	dO = *(*float64)(unsafe.Add(a, _consts[104]))
	I = r + base.I32_trunc_sat_f64_u(dO)
	dP = *(*float64)(unsafe.Add(a, _consts[103]))
	aF = base.F64_eq(dP, float64(0))
	if aF != 0 {
		goto Z
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(I+H<<1)+4)))
	aG = cn
aa:
	if aG != 45 {
		goto c
	}
	J = H + 1
	if aE <= J {
		goto c
	}
	if aF != 0 {
		goto ab
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(I+J<<1)+4)))
	aH = cp
ac:
	if aH == 93 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = J
	U = Fn1236(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if U != -2 {
		goto ad
	}
	if aq != 0 {
		goto V
	}
	aI = b + 160
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[91]))
	aJ = (ct + 1) << 3
	V = *(*int32)(unsafe.Add(a, _consts[93]))
	if aJ <= V {
		goto ae
	}
	if V != 0 {
		goto af
	}
	z = float64(4096)
ag:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aK = base.I32_trunc_sat_f64_s(z)
ah:
	f = aK
ai:
	if f < aJ {
		f = f << 1
		goto ai
	}
	if uint32(f) < 8193 {
		goto aj
	}
	cv = Fn2540(m, f, 0)
	a = m.M
	u = cv
f:
	aM = 2147483647
	if uint32(u) < uint32(aM) {
		goto ak
	}
	X = aM
al:
	bw = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(bw, float64(0)) != 0 {
		goto p
	}
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[91]))
	aN = cE << 3
	if aN == cD {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aO+X, aO+base.I32_trunc_sat_f64_u(bw), aN)
p:
	*(*int64)(unsafe.Add(a, _consts[94])) = 195
	cF = 0
	*(*float64)(unsafe.Add(a, _consts[92])) = base.F64_convert_i32_u(X)
	*(*int32)(unsafe.Add(a, _consts[93])) = f
ae:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(aI))) = bB
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[91]))
	dQ = *(*float64)(unsafe.Add(a, _consts[92]))
	aP = cH<<3 + base.I32_trunc_sat_f64_u(dQ)
	aQ = 2147483647
	if uint32(aP) < uint32(aQ) {
		goto am
	}
	aR = aQ
an:
	aS = r + aR
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aS))) = d
	cI = 0
	aT = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = aT + 1
	aU = b + 160
	aV = (aT + 2) << 3
	Y = *(*int32)(unsafe.Add(a, _consts[93]))
	if aV <= Y {
		goto ao
	}
	if Y != 0 {
		goto ap
	}
	A = float64(4096)
aq:
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto q
	}
	aW = base.I32_trunc_sat_f64_s(A)
ar:
	g = aW
as:
	if g < aV {
		g = g << 1
		goto as
	}
	if uint32(g) < 8193 {
		goto at
	}
	cK = Fn2540(m, g, 0)
	a = m.M
	v = cK
g:
	aY = 2147483647
	if uint32(v) < uint32(aY) {
		goto au
	}
	aa = aY
av:
	bx = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(bx, float64(0)) != 0 {
		goto r
	}
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[91]))
	aZ = cT << 3
	if aZ == cS {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, a0+aa, a0+base.I32_trunc_sat_f64_u(bx), aZ)
r:
	*(*int64)(unsafe.Add(a, _consts[94])) = 195
	cU = 0
	*(*float64)(unsafe.Add(a, _consts[92])) = base.F64_convert_i32_u(aa)
	*(*int32)(unsafe.Add(a, _consts[93])) = g
ao:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(aU))) = bC
	goto R
a:
	return 0
E:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(F+E)+4)))
	av = b4
	goto F
G:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(F+s)+4)))
	aw = b6
	goto H
k:
	b9 = Fn2527(m, y)
	a = m.M
	az = b9
	goto M
K:
	y = base.F64_convert_i32_s(R)
	goto L
O:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[82]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[15]))))
	S = aA * 12
	k = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[16])))
	cb = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[17])))
	if uint32(cb) <= uint32(k) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[16]))) = k + G
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[18]))
	ce = 254
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(k)>>4)))) = uint8(ce)
	if G == cc {
		t = k
		goto d
	}
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cg+k, cf, G)
	t = k
	goto d
aw:
	ch = Fn2540(m, G, 0)
	a = m.M
	t = ch
	goto d
P:
	T = t
	goto Q
c:
	a8 = b + 160
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[91]))
	a9 = (da + 1) << 3
	ae = *(*int32)(unsafe.Add(a, _consts[93]))
	if a9 <= ae {
		goto ax
	}
	if ae != 0 {
		goto ay
	}
	C = float64(4096)
az:
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto s
	}
	ba = base.I32_trunc_sat_f64_s(C)
aA:
	i = ba
aB:
	if i < a9 {
		i = i << 1
		goto aB
	}
	if uint32(i) < 8193 {
		goto aC
	}
	dc = Fn2540(m, i, 0)
	a = m.M
	x = dc
h:
	bc = 2147483647
	if uint32(x) < uint32(bc) {
		goto aD
	}
	ag = bc
aE:
	bz = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(bz, float64(0)) != 0 {
		goto t
	}
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[91]))
	bd = dl << 3
	if bd == dk {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, be+ag, be+base.I32_trunc_sat_f64_u(bz), bd)
t:
	*(*int64)(unsafe.Add(a, _consts[94])) = 195
	dm = 0
	*(*float64)(unsafe.Add(a, _consts[92])) = base.F64_convert_i32_u(ag)
	*(*int32)(unsafe.Add(a, _consts[93])) = i
ax:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(a8))) = bE
	ak = d
	al = d
	goto m
Z:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(I+H)+4)))
	aG = co
	goto aa
ab:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(I+J)+4)))
	aH = cq
	goto ac
ad:
	if U < d {
		goto U
	}
	a1 = b + 160
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[91]))
	a2 = (cW + 1) << 3
	ab = *(*int32)(unsafe.Add(a, _consts[93]))
	if a2 <= ab {
		goto aF
	}
	if ab != 0 {
		goto aG
	}
	B = float64(4096)
aH:
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto u
	}
	a3 = base.I32_trunc_sat_f64_s(B)
aI:
	h = a3
aJ:
	if h < a2 {
		h = h << 1
		goto aJ
	}
	if uint32(h) < 8193 {
		goto aK
	}
	cY = Fn2540(m, h, 0)
	a = m.M
	w = cY
i:
	a5 = 2147483647
	if uint32(w) < uint32(a5) {
		goto aL
	}
	ad = a5
aM:
	by = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(by, float64(0)) != 0 {
		goto v
	}
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[91]))
	a6 = c7 << 3
	if a6 == c6 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, a7+ad, a7+base.I32_trunc_sat_f64_u(by), a6)
v:
	*(*int64)(unsafe.Add(a, _consts[94])) = 195
	c8 = 0
	*(*float64)(unsafe.Add(a, _consts[92])) = base.F64_convert_i32_u(ad)
	*(*int32)(unsafe.Add(a, _consts[93])) = h
aF:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(a1))) = bD
	ak = d
	al = U
	goto m
o:
	cu = Fn2527(m, z)
	a = m.M
	aK = cu
	goto ah
af:
	z = base.F64_convert_i32_s(V)
	goto ag
aj:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[82]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[15]))))
	W = aL * 12
	l = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[16])))
	cw = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[17])))
	if uint32(cw) <= uint32(l) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[16]))) = l + K
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[18]))
	cz = 254
	*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(l)>>4)))) = uint8(cz)
	if K == cx {
		u = l
		goto f
	}
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cB+l, cA, K)
	u = l
	goto f
aN:
	cC = Fn2540(m, K, 0)
	a = m.M
	u = cC
	goto f
ak:
	X = u
	goto al
am:
	aR = aP
	goto an
q:
	cJ = Fn2527(m, A)
	a = m.M
	aW = cJ
	goto ar
ap:
	A = base.F64_convert_i32_s(Y)
	goto aq
at:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[82]))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[15]))))
	Z = aX * 12
	n = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[16])))
	cL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[17])))
	if uint32(cL) <= uint32(n) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[16]))) = n + L
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[18]))
	cO = 254
	*(*uint8)(unsafe.Add(a, uint32(cN+int32(uint32(n)>>4)))) = uint8(cO)
	if L == cM {
		v = n
		goto g
	}
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cQ+n, cP, L)
	v = n
	goto g
aO:
	cR = Fn2540(m, L, 0)
	a = m.M
	v = cR
	goto g
au:
	aa = v
	goto av
u:
	cX = Fn2527(m, B)
	a = m.M
	a3 = cX
	goto aI
aG:
	B = base.F64_convert_i32_s(ab)
	goto aH
aK:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[82]))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[15]))))
	ac = a4 * 12
	o = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[16])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[17])))
	if uint32(cZ) <= uint32(o) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[16]))) = o + N
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[18]))
	c2 = 254
	*(*uint8)(unsafe.Add(a, uint32(c1+int32(uint32(o)>>4)))) = uint8(c2)
	if N == c0 {
		w = o
		goto i
	}
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, c4+o, c3, N)
	w = o
	goto i
aP:
	c5 = Fn2540(m, N, 0)
	a = m.M
	w = c5
	goto i
aL:
	ad = w
	goto aM
s:
	db = Fn2527(m, C)
	a = m.M
	ba = db
	goto aA
ay:
	C = base.F64_convert_i32_s(ae)
	goto az
aC:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[82]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[15]))))
	af = bb * 12
	p = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[16])))
	dd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[17])))
	if uint32(dd) <= uint32(p) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[16]))) = p + O
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[18]))
	dg = 254
	*(*uint8)(unsafe.Add(a, uint32(df+int32(uint32(p)>>4)))) = uint8(dg)
	if O == de {
		x = p
		goto h
	}
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, di+p, dh, O)
	x = p
	goto h
aQ:
	dj = Fn2540(m, O, 0)
	a = m.M
	x = dj
	goto h
aD:
	ag = x
	goto aE
W:
	dr = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = Fn1213(m, c, Q)
	a = m.M
	ah = Fn1215(m, c, bh, 1114111)
	a = m.M
	bi = ah << 3
	if bi == dr {
		goto aR
	}
	dS = *(*float64)(unsafe.Add(a, _consts[92]))
	bj = bg + base.I32_trunc_sat_f64_u(dS)
	bk = 3
	base.MemoryCopy(m, bj+c<<(uint(bk)%32), bj+(bh+c)<<(uint(bk)%32), bi)
aR:
	*(*int32)(unsafe.Add(a, _consts[91])) = ah + c
	ai = ah
	aj = bg
	goto X
e:
	dw = 0
	bm = Fn1052(m, 2, dw)
	a = m.M
	dU = *(*float64)(unsafe.Add(a, _consts[95]))
	bn = aj + bm*24 + base.I32_trunc_sat_f64_u(dU)
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = c
	bo = bm
	goto Y
S:
	bs = bq
	goto T
}
func Fn1316(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, F, g, i, q, e, r, G, H, s, t, I, J, j, u int64
	var K, L, N, O, P, Q, R, S, T, U, V, v, W, X, Y, Z int64
	var aa, ab, w, x, ac, ad, y, ae, af, ag int64
	var ah, b, k, f, ai, aj, ak, z, al, am, an, A, ao, ap, aq, ar int32
	var l, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, h, n, B, C, D, E, o, aC, aD, aE, p float64
	c = 0
	ah = m.G0
	b = ah - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = k + base.I32_trunc_sat_f64_u(aA)
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(ai) < 2 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(aj) < 2 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(k+ak)+8))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto g
	}
	n = base.F64_reinterpret_i64(d)
	i = 1
d:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = n
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if al == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if am != 0 {
		goto i
	}
h:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
c:
	G = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	s = 4675418110419795968
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	Fn1305(m, b+336, b+208, b+192)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+336))
	j = *(*int64)(unsafe.Add(a, uint32(b)+344))
	u = j & 4294967295
	if u != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(B) != 0 {
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn1124(m, l0, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
j:
	m.G0 = b + 352
	return
k:
	Fn2538(m, 42, 47056)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2538(m, 42, 46992)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2538(m, 42, 46920)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2538(m, 42, 7248)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if d&4398046511104 == 0 {
		goto n
	}
	z = b + 336
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	F = *(*int64)(unsafe.Add(a, uint32(b)+344))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+336))
	h = aB
	g = F
o:
	if g == 0 {
		goto b
	}
	if g != 7 {
		n = h
		i = g
		goto d
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		goto b
	}
	n = h
	i = g
	goto d
n:
	h = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	g = int64(uint64(d)>>43) & 255
	goto o
i:
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(k+an)))
	if e == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		A = b + 336
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
a:
	return
e:
	if u != 6 {
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	P = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	Fn1723(m, b+288, b+176, b+160, b+144, b+128)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(v+-1) {
		goto p
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+288))
	D = float64(0)
	l = base.F64_gt(C, D) | base.F64_lt(C, D)
q:
	E = base.F64_convert_i32_s(l)
	if l != 0 {
		p = E
		goto f
	}
	o = E
r:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	Fn1175(m, b+256, b+96, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if at != 0 {
		goto s
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(aC) == 0 {
		p = o
		goto f
	}
s:
	w = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn1173(m, b+336, b+64, b+48, 378559351)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	ae = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	if base.I32_wrap_i64(y) != 2 {
		goto t
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(aD) == 0 {
		goto l
	}
t:
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn1275(m, b+336, b+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_eq(aE, float64(0)) != 0 {
		goto k
	}
	p = o
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	goto j
p:
	if base.B2i32(v == 0) != 0 {
		o = float64(0)
		goto r
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	ar = Fn2524(m, b+112)
	a = m.M
	l = ar
	goto q
}
func Fn1325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, G, H, k, o, p, I, J, K, g, L, N, O, P, q, r int64
	var Q, R, S, T, s, t, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var u, d, v, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, w, x int64
	var aw, b, ax, e, y, ay, z, az, aA, A, B, aB, aC, aD, aE, C int32
	var f, c, D, l, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, n, aN, j, E, F, h float64
	i = 0
	aw = m.G0
	b = aw - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax != 0 {
		goto m
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = H
m:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e&-129 == 67 {
		goto d
	}
	if e < 6 {
		goto d
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = base.I32_trunc_sat_f64_u(aM)
	if base.B2i32(e == 7)&base.B2i32(y == 0) != 0 {
		goto d
	}
	if e != 33 {
		goto n
	}
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(k) != 7 {
		j = n
		g = k
		goto g
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		j = n
		g = k
		goto g
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	p = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn1161(m, b+336, b+80, b+64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+336))
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	j = aN
	g = K
g:
	z = base.I32_wrap_i64(g)
	if z != 5 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = j
h:
	q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn1162(m, l0, b+32, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
i:
	m.G0 = b + 368
	return
e:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aE != 1 {
		goto p
	}
	switch e + -67 {
	case 0:
		goto j
	case 1, 2, 3, 4:
		goto q
	case 5:
		goto r
	default:
	}
	if e == 195 {
		goto j
	}
q:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	Fn1155(m, b+320, b+160, b+144)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	w = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	goto i
d:
	Fn2538(m, 42, 37536)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if t != 1 {
		goto s
	}
	if s != 1 {
		goto c
	}
	if base.F64_eq(E, F) != 0 {
		goto e
	}
c:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	Fn1301(m, l0, b+128, b+112, b+96)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		goto i
	}
a:
	return
o:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = j
	if z&-129 == 67 {
		L = *(*int64)(unsafe.Add(a, uint32(b)+360))
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
		N = *(*int64)(unsafe.Add(a, uint32(b)+352))
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
		goto h
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Fn1016(m, b+336, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto h
s:
	A = base.I32_wrap_i64(s)
	B = base.I32_wrap_i64(t)
	if B&-129 != 67 {
		goto t
	}
	if A&-129 == 67 {
		goto u
	}
t:
	if B != A {
		goto c
	}
	if base.I32_trunc_sat_f64_u(E) != base.I32_trunc_sat_f64_u(F) {
		goto c
	}
	goto e
u:
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	aB = Fn2631(m, b+288, b+272)
	a = m.M
	if aB != 0 {
		goto e
	}
	goto c
j:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	Fn1120(m, b+320, b+224, b+208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto f
p:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	Fn1155(m, b+320, b+256, b+240)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto f
r:
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(h, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto k
	}
	f = base.I32_trunc_sat_f64_u(h)
v:
	if 2147483646 < uint32(f) {
		goto l
	}
	if base.F64_ne(h, base.F64_convert_i32_u(f)) != 0 {
		goto l
	}
	c = b + 304
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	l = D + y
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(aF) <= uint32(f) {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(f) < uint32(aG) {
		goto x
	}
w:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = u
b:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aj
	goto f
k:
	if base.F64_gt(h, float64(0)) != 0 {
		goto y
	}
	C = 0
z:
	f = C
	goto v
y:
	C = -1
	goto z
l:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	Fn1155(m, b+304, b+192, b+176)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
x:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = *(*int64)(unsafe.Add(a, uint32(D+aH+f<<3)))
	if d == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(c))) = v
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn2519(m, c, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
}
func Fn1355(m *base.Module) int32 {
	b := m.M
	var R, a, i, S, j, k, l, g, d, T, U, V, c, h, n, o int32
	var p, W, X, Y, Z, aa, ab, ac, ad, ae, q int32
	var r, s, t, af, ag, ah, u, e, v, ai, aj, ak, al, w, x, y int64
	var f, z, am, an, A, B, C, D, ao, ap, E, F, G, H, aq, ar int64
	var I, J, K, L, as, at, N, O, P, Q, au, av int64
	_ = W
	R = m.G0
	a = R - 624
	m.G0 = a
	i = *(*int32)(unsafe.Add(b, _consts[106]))
	if i != 0 {
		q = i
		goto b
	}
	S = *(*int32)(unsafe.Add(b, _consts[0]))
	j = int32(*(*uint8)(unsafe.Add(b, _consts[107])))
	k = 7
	l = int32(*(*uint16)(unsafe.Add(b, uint32(j<<1)+uint32(_consts[15]))))
	g = j * 12
	d = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[16])))
	T = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[17])))
	if uint32(T) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[16]))) = d + l
	U = *(*int32)(unsafe.Add(b, _consts[18]))
	*(*uint8)(unsafe.Add(b, uint32(U+int32(uint32(d)>>4)))) = uint8(k)
	c = d
d:
	h = S + c
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(h))) = 281474978283520
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = p
	W = 0
	*(*int32)(unsafe.Add(b, _consts[106])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(c)
	r = 4678229561652019200
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = r
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = t
	af = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = af
	ag = *(*int64)(unsafe.Add(b, _consts[108]))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ag
	ah = *(*int64)(unsafe.Add(b, _consts[109]))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = r
	Fn1346(m, a+576, a+352, a+336, a+320, 10)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = 4678230661163646976
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = u
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = e
	v = 4678231760675274752
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = v
	ai = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aj
	ak = *(*int64)(unsafe.Add(b, _consts[110]))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ak
	al = *(*int64)(unsafe.Add(b, _consts[111]))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = al
	Fn1553(m, a+576, a+304, a+288, a+272, a+256, 3)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = x
	y = 4678232860186902528
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = y
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = f
	z = 4678233959698530304
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	am = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = an
	Fn1553(m, a+576, a+240, a+224, a+208, a+192, 3)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = 4676161380280172544
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = B
	C = 4678237258233413632
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = C
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = D
	ao = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ap
	Fn1346(m, a+576, a+176, a+160, a+144, 10)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	E = 4676159181256916992
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = F
	G = 4678235059210158080
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	aq = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ar
	Fn1346(m, a+576, a+128, a+112, a+96, 10)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	I = 4676163579303428096
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = J
	K = 4678238357745041408
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = L
	as = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = at
	Fn1346(m, a+576, a+80, a+64, a+48, 10)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	N = 4676156982233661440
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = O
	P = 4678236158721785856
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = O
	*(*int64)(unsafe.Add(b, uint32(a))) = P
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Q
	au = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = av
	Fn1346(m, a+576, a+32, a+16, a, 10)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, _consts[106]))
	q = ae
b:
	m.G0 = a + 624
	return q
c:
	V = Fn2540(m, l, k)
	b = m.M
	c = V
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn1364(m *base.Module) int32 {
	b := m.M
	var P, a, g, Q, h, i, j, e, d, R, S, T, c, f, k, l int32
	var n, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, o int32
	var p, q, r, s, t, af, u, v, w, x, ag, ah, y, z, A, B int64
	var ai, aj, C, D, E, F, ak, al, G, H, I, J, am, an, K, L int64
	var ao, ap, aq, ar, N, O, as, at, au, av int64
	_ = aa
	P = m.G0
	a = P - 576
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[112]))
	if g != 0 {
		o = g
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[33])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[15]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[16])))
	R = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[17])))
	if uint32(R) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[16]))) = d + j
	S = *(*int32)(unsafe.Add(b, _consts[18]))
	*(*uint8)(unsafe.Add(b, uint32(S+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = Q + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474977169408
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(b, _consts[112])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(c)
	p = 4674338390001319936
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = p
	q = 4678829895000784896
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = t
	af = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = q
	Fn1346(m, a+512, a+320, a+304, a+288, 10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = 4676077817396461568
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = v
	w = 4678827695977529344
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = x
	ag = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ah
	Fn1346(m, a+512, a+272, a+256, a+240, 10)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 4676080016419717120
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = z
	A = 4678828795489157120
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = B
	ai = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aj
	Fn1346(m, a+512, a+224, a+208, a+192, 10)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = D
	E = 4678832094024040448
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	ak = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = al
	Fn1346(m, a+512, a+176, a+160, a+144, 10)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	G = 4675932681861595136
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = H
	I = 4678830994512412672
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = J
	am = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = an
	Fn1346(m, a+512, a+128, a+112, a+96, 10)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = 4625196817309499392
	Z = *(*int32)(unsafe.Add(b, _consts[113]))
	if Z != 0 {
		goto g
	}
	aa = Fn1363(m)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = K
	L = 4678152595838074880
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = L
	ao = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = K
	Fn1346(m, a+512, a+80, a+64, a+48, 10)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	N = 4674668243489652736
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = O
	*(*int64)(unsafe.Add(b, uint32(a))) = N
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = O
	as = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = at
	au = *(*int64)(unsafe.Add(b, _consts[110]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = au
	av = *(*int64)(unsafe.Add(b, _consts[111]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = av
	Fn1346(m, a+512, a+32, a+16, a, 2)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, _consts[112]))
	o = ae
b:
	m.G0 = a + 576
	return o
c:
	T = Fn2540(m, j, i)
	b = m.M
	c = T
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1388(m *base.Module) int32 {
	b := m.M
	var O, a, g, P, h, i, j, e, d, Q, R, S, c, f, k, l int32
	var n, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, o int32
	var p, q, r, s, t, af, u, v, w, x, ag, ah, y, z, A, B int64
	var ai, aj, C, D, E, F, ak, al, G, H, I, am, an, ao, ap, aq int64
	var J, K, ar, as, at, au, L, N, av, aw, ax, ay int64
	O = m.G0
	a = O - 624
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[114]))
	if g != 0 {
		o = g
		goto b
	}
	P = *(*int32)(unsafe.Add(b, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[33])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[15]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[16])))
	Q = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[17])))
	if uint32(Q) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[16]))) = d + j
	R = *(*int32)(unsafe.Add(b, _consts[18]))
	*(*uint8)(unsafe.Add(b, uint32(R+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = P + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474977169408
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(b, _consts[114])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = base.F64_convert_i32_u(c)
	p = 4675418110419795968
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = p
	q = 4678935448117051392
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = t
	af = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = q
	Fn1346(m, a+608, a+336, a+320, a+304, 10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = 4674876051187302400
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = v
	w = 4678933249093795840
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = x
	ag = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ah
	Fn1346(m, a+608, a+288, a+272, a+256, 10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = 4676225151954583552
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = z
	A = 4678934348605423616
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = B
	ai = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aj
	Fn1346(m, a+608, a+240, a+224, a+208, 10)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = D
	E = 4678936547628679168
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = F
	ak = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = al
	Fn1346(m, a+608, a+192, a+176, a+160, 10)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = 4625196817309499392
	X = *(*int32)(unsafe.Add(b, _consts[115]))
	if X != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, _consts[115])) = 1
	G = 4678166889489235968
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = H
	Fn1163(m, a+608, a+144)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = 4644477853214179328
	Z = Fn1388(m)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(Z)
	I = 7
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = I
	am = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aq
	Fn1550(m, a+544, a+128, a+112, a+96, 0)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = J
	K = 4678166889489235968
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = K
	ar = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = J
	Fn1346(m, a+608, a+80, a+64, a+48, 10)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	L = 4674659447396630528
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = N
	*(*int64)(unsafe.Add(b, uint32(a))) = L
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = N
	av = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aw
	ax = *(*int64)(unsafe.Add(b, _consts[110]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ax
	ay = *(*int64)(unsafe.Add(b, _consts[111]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ay
	Fn1346(m, a+608, a+32, a+16, a, 2)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, _consts[114]))
	o = ae
b:
	m.G0 = a + 624
	return o
c:
	S = Fn2540(m, j, i)
	b = m.M
	c = S
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1410(m *base.Module, l0 int32) int32 {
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
	Y = Fn2644(m, b+64, b+48)
	a = m.M
	if Y != 2 {
		ab = Y
		goto d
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
		goto e
	}
	if x != 1 {
		goto e
	}
	if base.F64_eq(o, float64(0)) != 0 {
		goto f
	}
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
w:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(j+f+2))))
	N = int32(int64(L&255<<(uint(s)%32)) | int64(K))
	O = s + 8
	if O != 32 {
		k = O
		u = N
		g = t
		goto x
	}
	P = 0
	k = P
	u = P
	g = base.I32_rotl(N*-1028477379+t, int32(17)) * 668265263
x:
	Q = int32(uint32(L) >> 8)
	if Q == 0 {
		v = k
		w = u
		goto y
	}
	R = int32(int64(Q<<(uint(k)%32)) | int64(u))
	S = k + 8
	if S == 32 {
		goto z
	}
	v = S
	w = R
y:
	if I <= f {
		goto A
	}
	V = v
	W = w
	X = g
B:
	s = V
	f = f + 2
	K = W
	t = X
	goto w
A:
	if v == 0 {
		h = g
		goto b
	}
	h = base.I32_rotl(w*-1028477379+g, int32(17)) * 668265263
	goto b
z:
	T = base.I32_rotl(R*-1028477379+g, int32(17)) * 668265263
	U = 0
	if f < I {
		V = U
		W = U
		X = T
		goto B
	}
	h = T
	goto b
r:
	aU = *(*float64)(unsafe.Add(a, uint32(l0)))
	aj = base.I32_trunc_sat_f64_u(aU)
	ak = 2147483647
	if uint32(aj) < uint32(ak) {
		goto C
	}
	A = ak
D:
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
	ac = Fn2644(m, b+32, b+16)
	a = m.M
	if ac != 2 {
		ae = ac
		goto h
	}
	if ay == 2 {
		goto c
	}
	if ay&4294967167 != 67 {
		goto c
	}
	ad = base.I32_trunc_sat_f64_u(aT)
	if ad != 0 {
		goto E
	}
	c = 0
	goto a
d:
	if ab != 0 {
		goto g
	}
	c = 32760
	goto a
s:
	o = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(az))
	goto t
f:
	aa = base.I32_trunc_sat_f64_u(o)
	if aa == 0 {
		goto g
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+aa)))
	ab = base.B2i32(aE == aC)
	goto d
e:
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
	goto f
u:
	av = 1
	goto v
c:
	if au == 1 {
		af = l0
		goto F
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	Fn1035(m, b+80, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto G
	}
	af = b + 80
F:
	E = *(*float64)(unsafe.Add(a, uint32(af)))
	e = base.F64_copysign(base.F64_add(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(4.656612873077393e-10))), float64(-2.147483648e+09))), E)
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto i
	}
	z = base.I32_trunc_sat_f64_s(e)
H:
	ai = (int32(uint32(z)>>16) ^ z) * 2146121005
	c = int32(uint32(ai)>>15) ^ ai
	goto a
h:
	if ae == 0 {
		goto c
	}
	c = 0
	goto a
E:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+ad)))
	ae = base.B2i32(aH == aF)
	goto h
G:
	return 0
i:
	if base.F64_lt(e, float64(0)) != 0 {
		goto I
	}
	ag = 2147483647
J:
	if base.F64_ne(e, e) != 0 {
		goto K
	}
	ah = ag
L:
	z = ah
	goto H
I:
	ag = -2147483648
	goto J
K:
	ah = 0
	goto L
C:
	A = aj
	goto D
}
func Fn1531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, ax, b, P, Q, R, q, r, s, t, u, y, S, ay, v, az int32
	var T, z, w, A, aA, aB, U, e, V, f, g, h, j, W, B, l int32
	var n, C, c, D, o, E, X, F, aC, Y, aD, aE, Z, G, H, p int32
	var aa, aF, aG, ab, aH, ac, aI, ad, ae, I, aJ, aK, aL, af, aM, aN int32
	var aO, aP, ag, aQ, aR, J, x, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aS, K, L, aT, aq, ar, N, as, at, aU, O, aV, aW, aX, aY, aZ int32
	var a0, a1 int32
	var au, i, av, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var aw int64
	var bf, k, bg, bh, bi float64
	_, _, _, _, _ = aC, aE, aF, aO, aQ
	d = 0
	ax = m.G0
	b = ax - 160
	m.G0 = b
	P = -1
	Q = d
	R = d
	q = d
	r = d
	s = d
	t = d
	u = d
	y = d
	S = d
j:
	if P == 1 {
		goto k
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	ay = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*float64)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(bf))))
	k = base.F64_add(base.F64_convert_i32_u(az), float64(-1))
	if base.F64_gt(k, float64(-2.147483649e+09)) == ay {
		goto c
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto c
	}
	w = base.I32_trunc_sat_f64_s(k)
	A = u
l:
	if w < 0 {
		ai = v
		aj = w
		ak = q
		al = r
		am = s
		an = t
		ao = A
		ap = y
		goto d
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[19]))
	U = aA
	e = v
	V = w
	f = b + 112
	g = b + 96
	h = l2 + 8
	j = A
	W = aB
m:
	l = U
	C = V
	D = r
	E = W
	F = S
	B = l
	n = C
	c = D
	o = E
	X = F
e:
	switch B {
	case 0:
		goto n
	default:
	}
	if X != 0 {
		goto o
	}
	if c == 2147483647 {
		goto p
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = e + base.I32_trunc_sat_f64_u(bg)
	aJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(aJ) <= uint32(c) {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(aK) <= uint32(c) {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aL+c<<3)))
	if i != 0 {
		goto q
	}
f:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
a:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
r:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	Fn1017(m, b+72, b+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		K = n
		L = o
		goto b
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[19]))
	ag = aP + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = ag
	x = ag
g:
	ah = c + -1
	if c <= 0 {
		ai = e
		aj = ah
		ak = f
		al = c
		am = g
		an = h
		ao = j
		ap = x
		goto d
	}
	l = 0
	C = ah
	E = x
	B = l
	n = C
	o = E
	goto e
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	m.G0 = b + 160
	return
b:
	aT = int32(m.ExcTag)
	be = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aT == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
d:
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(bi, float64(0)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	Fn2536(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		K = aj
		L = ap
		goto b
	}
	goto s
k:
	U = 1
	e = Q
	V = R
	f = q
	g = s
	h = t
	j = u
	W = y
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = v
	if base.F64_lt(k, float64(0)) != 0 {
		goto w
	}
	T = 2147483647
x:
	if base.F64_ne(k, k) != 0 {
		goto y
	}
	z = T
z:
	w = z
	A = z
	goto l
w:
	T = -2147483648
	goto x
y:
	z = 0
	goto z
n:
	aC = 0
	Y = o + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = Y
	aD = *(*int32)(unsafe.Add(a, _consts[20]))
	if o < aD {
		ac = Y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	aE = 0
	Z = *(*int32)(unsafe.Add(a, _consts[19]))
	G = *(*int32)(unsafe.Add(a, _consts[20]))
	if Z <= G {
		aa = G
		goto A
	}
	H = G
B:
	if H != 0 {
		goto C
	}
	p = 8
D:
	if p < Z {
		H = p
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = p
	aa = p
A:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[21]))
	ab = Fn933(m, aG, aa*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[21])) = ab
	if ab != 0 {
		goto E
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aI = *(*int32)(unsafe.Add(a, _consts[21]))
	ad = aI + ac*164 + -164
	ae = b + 68
	if ae == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	l = 1
	D = n
	F = 0
	B = l
	c = D
	X = F
	goto e
E:
	aH = *(*int32)(unsafe.Add(a, _consts[19]))
	ac = aH
	goto h
C:
	p = H << 1
	goto D
F:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[19]))
	J = aR + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = J
	bh = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ne(bh, float64(0)) != 0 {
		x = J
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 2
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4607182418800017408
	ba = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ba
	bb = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bb
	x = J
	goto g
p:
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = base.F64_convert_i32_u(c)
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	Fn1155(m, b+120, b+48, b+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		K = n
		L = o
		goto b
	}
	goto r
q:
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(f))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
		goto a
	}
	if i&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
		af = b + 104
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto a
u:
	aq = int32(be)
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = b + 68
	at = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if at == 0 {
		goto i
	}
	if as == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if aU == as {
		goto G
	}
	O = 0
H:
	if O != 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(b)+156))
		aW = *(*int32)(unsafe.Add(a, uint32(b)+152))
		aX = *(*int32)(unsafe.Add(a, uint32(b)+148))
		aY = *(*int32)(unsafe.Add(a, uint32(b)+144))
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
		a0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
		P = O
		Q = aV
		R = K
		q = aZ
		r = a0
		s = aY
		t = aX
		u = aW
		y = L
		S = ar
		goto j
	}
	Fn21(m, N, ar)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	O = at
	goto H
}
func Fn1598(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	d = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	w = Fn2644(m, b+240, b+224)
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
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+240))
	x = base.B2i32(ak == ai)
e:
	if x == 0 {
		goto c
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	k = 4657548847445180416
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	Fn1173(m, b+320, b+208, b+192, 1769632442)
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
	Fn1727(m, l0, b+144, b+128)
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
	q = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	e = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	y = Fn2644(m, b+112, b+96)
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
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+240))
	z = base.B2i32(aq == ao)
j:
	if z == 0 {
		goto d
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	s = 4657584031817269248
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn1173(m, b+352, b+80, b+64, -1308455042)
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
	Fn1727(m, b+352, b+16, b)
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
	Fn2538(m, 42, 2456)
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
	n = 4657584031817269248
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	Fn1173(m, b+320, b+176, b+160, -1308455042)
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
	u = 4657548847445180416
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn1173(m, b+352, b+48, b+32, 1769632442)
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
func Fn1602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, t, u, Q, d, v, R, S, T, w, U, V, e, x, W, X int64
	var Y, y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, ap, aq, z int64
	var ar, b, as, at, au, av, f, k, p, A, B, C, aw, q, D, c int32
	var l, ax, ay, E, i, az, aA, aB, F, aC, G, j, aD, aE, aF, H int32
	var aG, aH, aI, aJ, aK, aL, n, I, r, J, K, aM, aN, aO int32
	var aP, L, N, s, g, O, o, P float64
	_ = ay
	h = 0
	ar = m.G0
	b = ar - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if as != 12 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at != 0 {
		goto j
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l3))) = t
j:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if au != 6 {
		goto k
	}
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	av = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = f + base.I32_trunc_sat_f64_u(aP)
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	L = base.F64_convert_i32_s(p)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = L
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(A)
	B = *(*int32)(unsafe.Add(a, uint32(k)+20))
	N = base.F64_convert_i32_s(B)
	C = f + p
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(N, base.F64_convert_i32_u(aw)) == av {
		goto l
	}
	q = f + A
	D = p
	s = L
	c = B
	g = N
	l = C
m:
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = *(*int64)(unsafe.Add(a, uint32(f+ax+c<<3)))
	if Q == -1 {
		o = s
		n = c
		goto f
	}
	ay = base.B2i32(-1 < c)
	if -1 < c {
		i = c
		goto n
	}
	if base.F64_gt(g, float64(0)) != 0 {
		goto o
	}
	E = 0
p:
	i = E
n:
	if 2147483646 < uint32(i) {
		goto g
	}
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(az) <= uint32(i) {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aA) <= uint32(i) {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = *(*int64)(unsafe.Add(a, uint32(f+aB+i<<3)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
c:
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
r:
	if -1 < c {
		j = c
		goto s
	}
	if base.F64_gt(g, float64(0)) != 0 {
		goto t
	}
	G = 0
u:
	j = G
s:
	if 2147483646 < uint32(j) {
		goto h
	}
	if base.F64_ne(g, base.F64_convert_i32_u(j)) != 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(aD) <= uint32(j) {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(aE) <= uint32(j) {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = *(*int64)(unsafe.Add(a, uint32(f+aF+j<<3)))
	if e == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(e) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
e:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
w:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn2476(m, b+256, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if aI == D {
		o = s
		n = c
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	aJ = Fn1603(m, b+16, b, c+1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 72
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	O = base.F64_convert_i32_s(aL)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = O
	o = O
	n = aJ + -1
f:
	I = n + 1
	if I < n {
		goto x
	}
	r = I
y:
	P = base.F64_convert_i32_s(r)
	J = base.I32_trunc_sat_f64_u(o)
	K = f + J
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.F64_lt(P, base.F64_convert_i32_u(aM)) != 0 {
		D = J
		s = o
		c = r
		g = P
		l = K
		goto m
	}
l:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 304
	return
i:
	Fn2538(m, 42, 36472)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2538(m, 42, 36528)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	E = -1
	goto p
b:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	goto c
g:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	Fn1155(m, b+240, b+160, b+144)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto r
q:
	if d&4398046511104 != 0 {
		F = b + 208
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
a:
	return
t:
	G = -1
	goto u
d:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	goto e
h:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = g
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn1155(m, b+224, b+128, b+112)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto w
v:
	if e&4398046511104 != 0 {
		H = b + 208
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto e
x:
	r = 2147483647
	goto y
}
func Fn1630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, b, k, R, e, u, S, T, l, n, c, U, aI, V, aJ, W int32
	var X, aK, aL, Y, aM, Z, aa, aN, aO, v, d, ab, o, f, w, ac int32
	var aP, ad, ae, aQ, aR, aS, af, aT, aU, x, aV, ag, ah, ai, aj, aW int32
	var ak, al, aX, aY, am, an, y int32
	var aZ, p, ao, z, g, ap, A, aq, ar, B, C, as, D, h, at, E float64
	var au, av, F, G, aw, H, i, ax, I, ay, az, J, K, a0, a1, aA float64
	var L, j, aB, N, aC, aD, O, P float64
	var Q, q, aE, a2, r, aF, a3, s, a4, a5, t, aG, a6 int64
	_, _, _, _, _ = aJ, aM, aP, aS, aW
	aH = m.G0
	b = aH - 160
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = base.I32_trunc_sat_f64_u(aZ)
	e = k + R
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u < 1 {
		goto b
	}
	S = l1 - l0
	p = base.F64_convert_i32_u(R)
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	T = 0
	l = T
	n = T
q:
	c = l
r:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = base.B2i32(Q == 195)
	V = base.B2i32(-1 < c) & aI
	if V != 0 {
		goto s
	}
	z = base.F64_convert_i32_s(U)
t:
	g = base.F64_convert_i32_s(c)
	aJ = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	if base.F64_gt(z, g) == 0 {
		goto c
	}
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		B = g
		goto d
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		W = 0
		goto u
	}
	ap = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ap)), g)
	if base.F64_lt(A, float64(0)) != 0 {
		goto v
	}
	aq = A
w:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
u:
	B = base.F64_convert_i32_s(W)
d:
	X = k + base.I32_trunc_sat_f64_u(base.F64_add(B, p))
x:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	C = base.F64_convert_i32_u(aK)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = C
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	aE = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	aL = Fn2644(m, b+112, b+96)
	a = m.M
	switch aL {
	case 0, 2:
		goto y
	default:
	}
z:
	d = c
	ab = 1
A:
	if d-l != S {
		goto f
	}
	if S < 1 {
		y = n
		goto a
	}
	o = l0
	f = l
	w = l0<<1 + k + 4
B:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q != 195 {
		goto C
	}
	if -1 < f {
		goto D
	}
C:
	H = base.F64_convert_i32_s(ac)
E:
	i = base.F64_convert_i32_s(f)
	aP = base.B2i32(f < 0)
	if f < 0 {
		goto g
	}
	if base.F64_gt(H, i) == 0 {
		goto g
	}
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) != 0 {
		J = i
		goto h
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		ad = 0
		goto F
	}
	ax = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ax)), i)
	if base.F64_lt(I, float64(0)) != 0 {
		goto G
	}
	ay = I
H:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ay))
F:
	J = base.F64_convert_i32_s(ad)
h:
	ae = k + base.I32_trunc_sat_f64_u(base.F64_add(J, p))
I:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	K = base.F64_convert_i32_u(aQ)
i:
	aR = *(*int32)(unsafe.Add(a, _consts[102]))
	if aR <= o {
		x = -1
		goto j
	}
	aS = 0
	a0 = *(*float64)(unsafe.Add(a, _consts[104]))
	af = base.I32_trunc_sat_f64_u(a0)
	a1 = *(*float64)(unsafe.Add(a, _consts[103]))
	if base.F64_eq(a1, float64(0)) != 0 {
		goto J
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(w+af))))
	x = aT
j:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(x)
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	aV = Fn2644(m, b+48, b+32)
	a = m.M
	switch aV {
	case 0, 2:
		goto f
	default:
	}
	ag = 1
	ah = o + ag
	if l1 == ah {
		y = n
		goto a
	}
	o = ah
	f = f + ag
	w = w + 2
	goto B
a:
	m.G0 = b + 160
	return y
b:
	y = -1
	goto a
K:
	d = v
	ab = 0
	goto A
s:
	ao = base.F64_convert_i32_s(U)
	if base.F64_lt(base.F64_convert_i32_u(c), ao) == 0 {
		z = ao
		goto t
	}
	X = e + c
	goto x
c:
	ar = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < 0 {
		C = ar
		goto e
	}
	if base.F64_le(z, g) != 0 {
		C = ar
		goto e
	}
	B = g
	goto d
v:
	aq = base.F64_add(A, ap)
	goto w
y:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if V != 0 {
		goto L
	}
	D = base.F64_convert_i32_s(Y)
M:
	h = base.F64_convert_i32_s(c)
	aM = base.B2i32(c < 0)
	if c < 0 {
		goto k
	}
	if base.F64_gt(D, h) == 0 {
		goto k
	}
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) != 0 {
		F = h
		goto l
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		Z = 0
		goto N
	}
	at = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), at)), h)
	if base.F64_lt(E, float64(0)) != 0 {
		goto O
	}
	au = E
P:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(au))
N:
	F = base.F64_convert_i32_s(Z)
l:
	aa = k + base.I32_trunc_sat_f64_u(base.F64_add(F, p))
Q:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	G = base.F64_convert_i32_u(aN)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = G
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	aF = 4633500329122463744
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	aO = Fn2644(m, b+80, b+64)
	a = m.M
	switch aO {
	case 0, 2:
		goto R
	default:
		goto z
	}
L:
	as = base.F64_convert_i32_s(Y)
	if base.F64_lt(base.F64_convert_i32_u(c), as) == 0 {
		D = as
		goto M
	}
	aa = e + c
	goto Q
k:
	av = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < 0 {
		G = av
		goto m
	}
	if base.F64_le(D, h) != 0 {
		G = av
		goto m
	}
	F = h
	goto l
O:
	au = base.F64_add(E, at)
	goto P
R:
	v = c + 1
	if v < u {
		c = v
		goto r
	}
	goto K
f:
	ai = 0
	if ab == ai {
		am = ai
		goto S
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = base.B2i32(d < 0)
	if d < 0 {
		goto T
	}
	if Q == 195 {
		goto U
	}
T:
	L = base.F64_convert_i32_s(aj)
V:
	j = base.F64_convert_i32_s(d)
	if d < 0 {
		goto n
	}
	if base.F64_gt(L, j) == 0 {
		goto n
	}
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) != 0 {
		O = j
		goto o
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ak = 0
		goto W
	}
	aB = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aB)), j)
	if base.F64_lt(N, float64(0)) != 0 {
		goto X
	}
	aC = N
Y:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aC))
W:
	O = base.F64_convert_i32_s(ak)
o:
	al = k + base.I32_trunc_sat_f64_u(base.F64_add(O, p))
Z:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	P = base.F64_convert_i32_u(aX)
p:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = P
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	aG = 4633500329122463744
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	aY = Fn2644(m, b+16, b)
	a = m.M
	am = base.B2i32(aY&-3 != 0)
S:
	an = d + 1
	if an < u {
		l = an
		n = am + n
		goto q
	}
	goto b
D:
	aw = base.F64_convert_i32_s(ac)
	if base.F64_lt(base.F64_convert_i32_u(f), aw) == 0 {
		H = aw
		goto E
	}
	ae = e + f
	goto I
g:
	az = math.Float64frombits(uint64(0x7ff8000000000000))
	if f < 0 {
		K = az
		goto i
	}
	if base.F64_le(H, i) != 0 {
		K = az
		goto i
	}
	J = i
	goto h
G:
	ay = base.F64_add(I, ax)
	goto H
J:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(k+(o+af)+4))))
	x = aU
	goto j
U:
	aA = base.F64_convert_i32_s(aj)
	if base.F64_lt(base.F64_convert_i32_u(d), aA) == 0 {
		L = aA
		goto V
	}
	al = e + d
	goto Z
n:
	aD = math.Float64frombits(uint64(0x7ff8000000000000))
	if d < 0 {
		P = aD
		goto p
	}
	if base.F64_le(L, j) != 0 {
		P = aD
		goto p
	}
	O = j
	goto o
X:
	aC = base.F64_add(N, aB)
	goto Y
}
func Fn1639(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, b, h, r, s, i, t, af, ag, u, v, ah, ai, aj, ak, w int32
	var x, j, y, al, z, am, an, ao, A, ap, aq, B, C, D, E, F int32
	var ar, G int32
	var H, I, J, as, at, au, av, aw, ax, K, L, N, l, ay, az, aA int64
	var aB, aC, aD, O, aE, k, aF, g, aG, aH, P, Q, R int64
	var aI, S, c, T, n, U, aJ, e, o, V, W, f, X, Y, aK, d float64
	var Z, aa, ab, ac, ad, p, q float64
	_, _ = ap, aq
	ae = m.G0
	b = ae - 192
	m.G0 = b
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if H&4294967167 == 67 {
		goto n
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
a:
	m.G0 = b + 192
	return
n:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = base.I32_trunc_sat_f64_u(aI)
	s = h + r
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	if i == 0 {
		J = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
		*(*int64)(unsafe.Add(a, uint32(l0))) = J
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	t = base.I32_wrap_i64(H) & 255
	if t == 67 {
		goto o
	}
	if t != 195 {
		goto p
	}
	if i < 1 {
		goto q
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	d = base.F64_convert_i32_u(af)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto h
	}
	j = base.I32_trunc_sat_f64_s(d)
r:
	if 4294967285 < uint32(j+-58) {
		goto e
	}
	switch j + -73 {
	case 0, 5:
		goto e
	case 1, 2, 3, 4:
		goto s
	default:
	}
	if j == 45 {
		goto e
	}
s:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto a
o:
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	Fn1097(m, b+176, b+128, b+112)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+176))
	d = aK
	goto d
p:
	Fn2538(m, 42, 2904)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	S = base.F64_convert_i32_u(r)
	ag = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ag != 1 {
		goto t
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_ge(c, float64(0)) == 0 {
		e = c
		goto f
	}
	if base.F64_lt(c, base.F64_convert_i32_s(i)) == 0 {
		e = c
		goto f
	}
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
v:
	Y = base.F64_add(S, base.F64_convert_i32_s(v))
w:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(Y))+4)))
	d = base.F64_convert_i32_u(ai)
	goto d
f:
	o = float64(0)
	if base.F64_gt(e, o)|base.F64_lt(e, o) != 1 {
		f = o
		goto g
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto x
	}
	f = e
g:
	X = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(f, float64(0)) != 0 {
		d = X
		goto d
	}
	if base.F64_ge(f, base.F64_convert_i32_s(i)) != 0 {
		d = X
		goto d
	}
	Y = base.F64_add(f, S)
	goto w
t:
	as = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	Fn1023(m, b+176, b+96)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+176))
	e = aJ
	goto f
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto y
	}
	T = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), T)), c)
	if base.F64_lt(n, float64(0)) != 0 {
		goto z
	}
	U = n
A:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
y:
	v = u
	goto v
z:
	U = base.F64_add(n, T)
	goto A
b:
	return
x:
	V = float64(0)
	W = base.F64_trunc(e)
	if base.F64_eq(W, V) != 0 {
		f = V
		goto g
	}
	f = W
	goto g
h:
	if base.F64_lt(d, float64(0)) != 0 {
		goto B
	}
	w = 2147483647
C:
	if base.F64_ne(d, d) != 0 {
		goto D
	}
	x = w
E:
	j = x
	goto r
B:
	w = -2147483648
	goto C
D:
	x = 0
	goto E
e:
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	N = 4658762708282245120
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	l = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	y = Fn2644(m, b+80, b+64)
	a = m.M
	if y != 2 {
		z = y
		goto F
	}
	if base.B2i32(l != 2)&base.B2i32(l != 1) != 0 {
		goto i
	}
	if l == 2 {
		goto G
	}
	aa = Z
H:
	if base.F64_ne(aa, float64(0)) != 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+2976))
	z = base.B2i32(al == 0)
F:
	if z != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
		goto a
	}
i:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if am != 1 {
		goto I
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
J:
	ab = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ab
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	aE = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	Fn1016(m, b+144, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	ad = *(*float64)(unsafe.Add(a, uint32(b)+144))
	A = Fn2644(m, b+16, b)
	a = m.M
	if A != 2 {
		G = A
		goto j
	}
	ap = base.B2i32(base.I32_wrap_i64(k) == 2)
	if base.I32_wrap_i64(k) == 2 {
		goto K
	}
	p = ac
L:
	aq = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto M
	}
	q = ad
N:
	if base.I32_wrap_i64(k) == 2 {
		goto O
	}
	P = k
P:
	B = base.I32_wrap_i64(P)
	if base.I32_wrap_i64(g) == 2 {
		goto Q
	}
	Q = g
R:
	C = base.I32_wrap_i64(Q)
	if C&-129 != 67 {
		goto k
	}
	if B != 1 {
		goto k
	}
	if base.F64_ne(p, float64(0)) != 0 {
		goto c
	}
	D = base.I32_trunc_sat_f64_u(q)
	if D != 0 {
		F = D
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = ab
	goto a
G:
	aa = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Z))
	goto H
I:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	Fn1023(m, b+176, b+48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto J
c:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto a
j:
	if G == 0 {
		goto c
	}
	goto m
K:
	p = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ac))
	goto L
M:
	q = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ad))
	goto N
O:
	P = 1
	goto P
l:
	ar = *(*int32)(unsafe.Add(a, uint32(h+F)))
	G = base.B2i32(ar == 0)
	goto j
k:
	if C != 1 {
		goto c
	}
	if B&-129 != 67 {
		goto c
	}
	if base.F64_ne(q, float64(0)) != 0 {
		goto c
	}
	E = base.I32_trunc_sat_f64_u(p)
	if E == 0 {
		goto m
	}
	F = E
	goto l
Q:
	Q = 1
	goto R
}
func Fn2692(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
