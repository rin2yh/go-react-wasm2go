package p275

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p274"
	"math"
	"unsafe"
)

func Fn794(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, aj, ak, t, u, v, w, g, e, al int32
	var h, n, am, x, y, z, A, an, ao, ap, aq, ar, as, B, C, D int32
	var E, i, f, at, j, o, au, F, G, H, I, av, aw int32
	var J, K, ax, ay, L, N, az, aA, O, P, Q, aB, aC, aD, aE, aF int64
	var k, aG, aH, aI, aJ, aK, R, S, aL, aM, T, U, V, aN, aO, aP int64
	var aQ, aR, l, aS, aT, aU, aV, aW, W int64
	var X, Y, aX, c, Z, p, aa, q, aY, aZ, d, ab, r, ac, s, a0 float64
	ad = m.G0
	b = ad - 2400
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto i
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9303(m, b+304, b+96, b+80, -1554927784)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(T) != 4 {
		goto j
	}
	U = -4609434218613702656
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9070(m, b+2384, 6, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	l = aP
	s = aZ
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = s
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto l
	}
	f = E
m:
	if f == 0 {
		j = E
		goto n
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i+f)+6)))
	j = at
n:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+j<<2&28)+uint32(_consts[2])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+f)+12))
	F = i + au
	G = o & 65535
	H = 3
	I = G << (uint(H) % 32)
	*(*float64)(unsafe.Add(a, uint32(F+I+o&65528)+8)) = s
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(H) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2400
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto o
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9303(m, b+304, b+208, b+192, -1554927784)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(O) != 4 {
		goto p
	}
	P = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn9070(m, b+2384, 7, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	k = aD
	q = aX
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = q
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto r
	}
	e = w
s:
	if e == 0 {
		h = w
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g+e)+6)))
	h = al
t:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+e)+12))
	x = g + am
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(z) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
	goto b
h:
	if K == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	ag = Fn10003(m, b+224)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if O == 1 {
		t = b + 304
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn9067(m, b+2384, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = b + 2384
u:
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
w:
	k = 1
	q = base.F64_convert_i32_s(v | 2)
	goto q
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto x
	}
	Z = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	aa = p
z:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
x:
	v = u
	goto w
y:
	aa = base.F64_add(p, Z)
	goto z
r:
	e = base.I32_trunc_sat_f64_u(aY)
	goto s
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9166(m, b+2384, b+128, 46304, b+112, 2998392, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	if T == 1 {
		B = b + 304
		goto A
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn9067(m, b+2384, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = b + 2384
A:
	d = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	l = 1
	s = base.F64_convert_i32_s(D & -3)
	goto k
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		C = 0
		goto D
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ab)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto E
	}
	ac = r
F:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
D:
	D = C
	goto C
E:
	ac = base.F64_add(r, ab)
	goto F
l:
	f = base.I32_trunc_sat_f64_u(a0)
	goto m
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+2384, b+16, 46304, b, 2998464, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, F, G, H, h, d, e, I, f int32
	var g, J, i, j, k, K, L, N, O, P, Q, l, R, S, T, U int32
	var V int32
	var c, n, W, X, Y, Z, aa, ab, ac, ad, o, p, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, q, r, ao, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, az, s, aA, aB, aC, t, u, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, v int64
	var w, x, aP, aQ, aR float64
	y = m.G0
	b = y - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+496)) < 131073 {
		goto d
	}
	Fn8678(m, b+496)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	B = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if B != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
g:
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(n+-1) {
		goto h
	}
	w = *(*float64)(unsafe.Add(a, uint32(l4)))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	l = Q + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	aR = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	Fn10157(m, b+448, b+128, 376, 3199272)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	Fn8763(m, b+368, b+112)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	u = 4687670243366010880
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	aD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	Fn9218(m, b+432, b+96, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	Fn9876(m, b+384, b+48, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2544
		return
	}
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	Fn10157(m, b+480, b+320, 97528, 3198840)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	E = Fn10129(m, b+304, 97912, 20)
	a = m.M
	if E == 0 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	Fn10157(m, b+384, b+288, 127160, 3198912)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	Fn10157(m, b+464, b+272, 97528, 3198984)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	H = Fn10129(m, b+256, 102184, 18)
	a = m.M
	if H == 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aj
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = *(*float64)(unsafe.Add(a, uint32(l2)))
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ak == 7 {
		goto j
	}
	e = h
k:
	if e == 0 {
		f = h
		goto l
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = I
l:
	if f == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[4])))
	if int32(uint32(g)>>16) != f {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + J
	j = g & 65535
	k = j << 3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	aQ = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aQ
f:
	q = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	Fn10157(m, b+416, b+224, 127160, 3199128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	Fn9870(m, b+400, b+208, b+192, b+176)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if O == 0 {
		goto i
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	Fn9166(m, b+384, b+160, 127160, b+144, 3199200, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
h:
	if n == 0 {
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	C = Fn10003(m, b+336)
	a = m.M
	if C != 0 {
		goto b
	}
	goto c
j:
	e = base.I32_trunc_sat_f64_u(aP)
	goto k
e:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	Fn9162(m, b+384, b+240, 279488, 3199056)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1005(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, n, d, e, H, f, i, I, o, p, q, J, r int32
	var g, K, h, j, L, s, t, u, N, O, P, Q, R, S, T, k int32
	var l, U, V int32
	var c, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, v, ai, aj int64
	var ak, w, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, x, aD, aE, aF, aG, aH, aI, aJ, y, z, A, aK int64
	var aL, aM, aN, B, aO, aP int64
	var aQ, aR, aS, aT, C, D float64
	E = m.G0
	b = E - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	G = m.ExcPending
	if G != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = X
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Y == 7 {
		goto g
	}
	e = n
h:
	if e == 0 {
		f = n
		goto i
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = H
i:
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[5])))
	if int32(uint32(i)>>16) != f {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	o = d + I
	p = i & 65535
	q = p << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	aR = *(*float64)(unsafe.Add(a, uint32(o+q+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aR
j:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ad
	r = 0
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ae == 7 {
		goto k
	}
	g = r
l:
	if g == 0 {
		h = r
		goto m
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = K
m:
	if h == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[6])))
	if int32(uint32(j)>>16) != h {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	s = d + L
	t = j & 65535
	u = t << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	aT = *(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aT
n:
	v = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
	if base.I32_wrap_i64(v) != 6 {
		goto o
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	Fn8778(m, b+368, b+208)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(w+-1) {
		goto p
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+368))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto b
	}
f:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	k = Fn10049(m, T, 72)
	a = m.M
	l = d + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(k)
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9302(m, b+432, b+112, b+96, b+80)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
q:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aJ
r:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	z = 4631248529308778496
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	aK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	B = 4682306001011998720
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	aO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		m.G0 = b + 2560
		return
	}
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(aQ)
	goto h
d:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	Fn9162(m, b+384, b+304, 307240, 3523776)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto j
k:
	g = base.I32_trunc_sat_f64_u(aS)
	goto l
e:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	Fn9162(m, b+384, b+288, 307280, 3523848)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto n
o:
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	Fn10157(m, b+400, b+272, 207472, 6207936)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aC
	Fn9870(m, b+448, b+256, b+240, b+224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto r
b:
	an = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	Fn10157(m, b+416, b+176, 207472, 3523920)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	Fn9870(m, b+432, b+160, b+144, b+128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto q
p:
	if w == 0 {
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	O = Fn10003(m, b+192)
	a = m.M
	if O == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn1046(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, aj, ak, t, u, v, w, g, e, al int32
	var h, n, am, x, y, z, A, an, ao, ap, aq, ar, as, B, C, D int32
	var E, i, f, at, j, o, au, F, G, H, I, av, aw int32
	var J, K, ax, ay, L, N, az, aA, O, P, Q, aB, aC, aD, aE, aF int64
	var k, aG, aH, aI, aJ, aK, R, S, aL, aM, T, U, V, aN, aO, aP int64
	var aQ, aR, l, aS, aT, aU, aV, aW, W int64
	var X, Y, aX, c, Z, p, aa, q, aY, aZ, d, ab, r, ac, s, a0 float64
	ad = m.G0
	b = ad - 2400
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto i
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9303(m, b+304, b+96, b+80, -1554927784)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(T) != 4 {
		goto j
	}
	U = -4571149223734542336
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9070(m, b+2384, 6, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	l = aP
	s = aZ
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = s
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto l
	}
	f = E
m:
	if f == 0 {
		j = E
		goto n
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i+f)+6)))
	j = at
n:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+j<<2&28)+uint32(_consts[8])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+f)+12))
	F = i + au
	G = o & 65535
	H = 3
	I = G << (uint(H) % 32)
	*(*float64)(unsafe.Add(a, uint32(F+I+o&65528)+8)) = s
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(H) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2400
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto o
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9303(m, b+304, b+208, b+192, -1554927784)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(O) != 4 {
		goto p
	}
	P = 4652218415073722368
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn9070(m, b+2384, 7, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	k = aD
	q = aX
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = q
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto r
	}
	e = w
s:
	if e == 0 {
		h = w
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g+e)+6)))
	h = al
t:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+h<<2&28)+uint32(_consts[9])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+e)+12))
	x = g + am
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(z) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
	goto b
h:
	if K == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	ag = Fn10003(m, b+224)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if O == 1 {
		t = b + 304
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn9067(m, b+2384, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = b + 2384
u:
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
w:
	k = 1
	q = base.F64_convert_i32_s(v | 1024)
	goto q
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto x
	}
	Z = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	aa = p
z:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
x:
	v = u
	goto w
y:
	aa = base.F64_add(p, Z)
	goto z
r:
	e = base.I32_trunc_sat_f64_u(aY)
	goto s
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9166(m, b+2384, b+128, 46304, b+112, 3000336, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	if T == 1 {
		B = b + 304
		goto A
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn9067(m, b+2384, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = b + 2384
A:
	d = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	l = 1
	s = base.F64_convert_i32_s(D & -1025)
	goto k
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		C = 0
		goto D
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ab)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto E
	}
	ac = r
F:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
D:
	D = C
	goto C
E:
	ac = base.F64_add(r, ab)
	goto F
l:
	f = base.I32_trunc_sat_f64_u(a0)
	goto m
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+2384, b+16, 46304, b, 3000408, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1094(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, aj, ak, t, u, v, w, g, e, al int32
	var h, n, am, x, y, z, A, an, ao, ap, aq, ar, as, B, C, D int32
	var E, i, f, at, j, o, au, F, G, H, I, av, aw int32
	var J, K, ax, ay, L, N, az, aA, O, P, Q, aB, aC, aD, aE, aF int64
	var k, aG, aH, aI, aJ, aK, R, S, aL, aM, T, U, V, aN, aO, aP int64
	var aQ, aR, l, aS, aT, aU, aV, aW, W int64
	var X, Y, aX, c, Z, p, aa, q, aY, aZ, d, ab, r, ac, s, a0 float64
	ad = m.G0
	b = ad - 2400
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto i
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9303(m, b+304, b+96, b+80, -1554927784)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(T) != 4 {
		goto j
	}
	U = -4584629236291076096
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9070(m, b+2384, 6, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	l = aP
	s = aZ
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = s
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto l
	}
	f = E
m:
	if f == 0 {
		j = E
		goto n
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i+f)+6)))
	j = at
n:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+j<<2&28)+uint32(_consts[10])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+f)+12))
	F = i + au
	G = o & 65535
	H = 3
	I = G << (uint(H) % 32)
	*(*float64)(unsafe.Add(a, uint32(F+I+o&65528)+8)) = s
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(H) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2400
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto o
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9303(m, b+304, b+208, b+192, -1554927784)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(O) != 4 {
		goto p
	}
	P = 4638707616191610880
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn9070(m, b+2384, 7, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	k = aD
	q = aX
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = q
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto r
	}
	e = w
s:
	if e == 0 {
		h = w
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g+e)+6)))
	h = al
t:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+h<<2&28)+uint32(_consts[11])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+e)+12))
	x = g + am
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(z) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
	goto b
h:
	if K == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	ag = Fn10003(m, b+224)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if O == 1 {
		t = b + 304
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn9067(m, b+2384, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = b + 2384
u:
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
w:
	k = 1
	q = base.F64_convert_i32_s(v | 128)
	goto q
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto x
	}
	Z = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	aa = p
z:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
x:
	v = u
	goto w
y:
	aa = base.F64_add(p, Z)
	goto z
r:
	e = base.I32_trunc_sat_f64_u(aY)
	goto s
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9166(m, b+2384, b+128, 46304, b+112, 2999688, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	if T == 1 {
		B = b + 304
		goto A
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn9067(m, b+2384, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = b + 2384
A:
	d = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	l = 1
	s = base.F64_convert_i32_s(D & -129)
	goto k
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		C = 0
		goto D
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ab)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto E
	}
	ac = r
F:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
D:
	D = C
	goto C
E:
	ac = base.F64_add(r, ab)
	goto F
l:
	f = base.I32_trunc_sat_f64_u(a0)
	goto m
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+2384, b+16, 46304, b, 2999760, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1406(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, l, T, U, V, W, X, Y, Z, aa, ab, s, ac int32
	var ad, i, g, ae, d, t, af, n, u, o, v, ag, ah, ai, f, w int32
	var x, y, c, aj, z, ak, al, am int32
	var j, A, p, B, an, ao, ap, aq, ar, as, at, au, C, av, aw, ax int64
	var ay, D, E, az, aA, aB, aC, F, h, aD, aE, aF, G, q, aG, aH int64
	var aI, H, aJ, aK, aL, aM, aN, aO, aP, r, aQ, aR, aS, aT int64
	var e, aU, aV, aW, I, J, K, L, k, N, aX, O, aY, P float64
	_ = af
	Q = m.G0
	b = Q - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+304)) < 131073 {
		goto f
	}
	Fn8678(m, b+304)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	l = base.I32_wrap_i64(A)
	switch l {
	case 0:
		goto k
	case 1:
		e = float64(216)
		goto b
	case 2:
		goto l
	case 3:
		goto g
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	default:
	}
	if l == 67 {
		goto p
	}
	if l != 195 {
		goto g
	}
p:
	e = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = e
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	T = Fn10129(m, b+192, 216, 6)
	a = m.M
	if T != 0 {
		goto q
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	U = Fn10129(m, b+160, 111656, 6)
	a = m.M
	if U == 0 {
		goto d
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	Fn8719(m, b+240, b+144)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_eq(aU, float64(0)) != 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695046660718329856
e:
	m.G0 = b + 2352
	return
a:
	return
l:
	e = float64(96584)
	goto b
g:
	e = float64(111656)
	goto b
m:
	e = float64(96632)
	goto b
n:
	e = float64(96616)
	goto b
o:
	e = float64(96600)
	goto b
k:
	e = float64(536)
	goto b
d:
	x = 6
	Fn9120(m, b+240, x)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = y + base.I32_trunc_sat_f64_u(aY)
	aj = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(c)+18)) = 1136903107
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695047004315713536
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695046798157283328
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4647925921678884864
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4681376913686528000
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4681375814174900224
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4695047210474143744
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	if z != 0 {
		goto s
	}
	ak = Fn10115(m, 791648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ak)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	Fn9394(m, b+240, b+48, 2517576, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
t:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn9290(m, b+240, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if r == 0 {
		goto h
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if r != 7 {
		goto u
	}
	if base.I32_trunc_sat_f64_u(P) == 0 {
		goto h
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = P
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	goto e
q:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	i = b + 240
	g = b + 176
	ae = m.G0
	d = ae - 32
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	F = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
	if F == 1 {
		goto w
	}
	K = float64(0)
x:
	*(*float64)(unsafe.Add(a, uint32(i))) = K
	if F != 1 {
		goto y
	}
	L = *(*float64)(unsafe.Add(a, uint32(g)))
	h = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	aD = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aF
	t = Fn10151(m, d+16, d)
	a = m.M
	if t != 2 {
		f = t
		goto c
	}
	af = base.B2i32(base.I32_wrap_i64(h) == 2)
	if base.I32_wrap_i64(h) == 2 {
		goto z
	}
	k = L
A:
	if base.I32_wrap_i64(h) == 2 {
		goto B
	}
	G = h
C:
	n = base.I32_wrap_i64(G)
	u = n & -129
	if u != 67 {
		goto i
	}
	if n != 1 {
		goto i
	}
	if base.F64_eq(k, float64(0)) != 0 {
		goto j
	}
	f = 0
c:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	if f != 0 {
		goto D
	}
	N = float64(1)
E:
	*(*float64)(unsafe.Add(a, uint32(i))) = N
y:
	m.G0 = d + 32
	aX = *(*float64)(unsafe.Add(a, uint32(b)+240))
	w = base.F64_ne(aX, float64(0))
	if w != 0 {
		goto F
	}
	q = 67
G:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	if w != 0 {
		goto H
	}
	O = float64(791544)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = O
	aG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	goto e
r:
	if A&4294967295 != 7 {
		goto J
	}
	aV = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aV) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
J:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	Fn8763(m, b+224, b+128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn9364(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Z != 7 {
		goto K
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if X == base.I32_trunc_sat_f64_u(aW) {
		goto d
	}
K:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	Fn10157(m, b+272, b+112, 80, 5708256)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(C+-1) {
		goto L
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+272))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) != 1 {
		goto d
	}
M:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	s = 80
	Fn10157(m, b+240, b+s, s, 5708328)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn10157(m, b+256, b+64, 368, 5708400)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto e
L:
	if C == 0 {
		goto d
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ab = Fn10003(m, b+96)
	a = m.M
	if ab == 0 {
		goto d
	}
	goto M
w:
	K = float64(1)
	goto x
z:
	k = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(L))
	goto A
j:
	v = base.I32_trunc_sat_f64_u(k)
	if v != 0 {
		goto N
	}
	f = 1
	goto c
i:
	o = 0
	if n != 1 {
		f = o
		goto c
	}
	if u != 67 {
		f = o
		goto c
	}
	if base.F64_ne(k, float64(0)) != 0 {
		f = o
		goto c
	}
	goto j
B:
	G = 1
	goto C
N:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+v)))
	f = base.B2i32(ai == ag)
	goto c
D:
	N = float64(0)
	goto E
F:
	q = 195
	goto G
H:
	O = float64(432352)
	goto I
s:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
	goto t
h:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	goto v
}
func Fn2060(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, aj, ak, t, u, v, w, g, e, al int32
	var h, n, am, x, y, z, A, an, ao, ap, aq, ar, as, B, C, D int32
	var E, i, f, at, j, o, au, F, G, H, I, av, aw int32
	var J, K, ax, ay, L, N, az, aA, O, P, Q, aB, aC, aD, aE, aF int64
	var k, aG, aH, aI, aJ, aK, R, S, aL, aM, T, U, V, aN, aO, aP int64
	var aQ, aR, l, aS, aT, aU, aV, aW, W int64
	var X, Y, aX, c, Z, p, aa, q, aY, aZ, d, ab, r, ac, s, a0 float64
	ad = m.G0
	b = ad - 2400
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto i
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9303(m, b+304, b+96, b+80, -1554927784)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(T) != 4 {
		goto j
	}
	U = -4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9070(m, b+2384, 6, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	l = aP
	s = aZ
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = s
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto l
	}
	f = E
m:
	if f == 0 {
		j = E
		goto n
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i+f)+6)))
	j = at
n:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+j<<2&28)+uint32(_consts[13])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+f)+12))
	F = i + au
	G = o & 65535
	H = 3
	I = G << (uint(H) % 32)
	*(*float64)(unsafe.Add(a, uint32(F+I+o&65528)+8)) = s
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(H) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2400
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto o
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9303(m, b+304, b+208, b+192, -1554927784)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(O) != 4 {
		goto p
	}
	P = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn9070(m, b+2384, 7, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	k = aD
	q = aX
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = q
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto r
	}
	e = w
s:
	if e == 0 {
		h = w
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g+e)+6)))
	h = al
t:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+h<<2&28)+uint32(_consts[14])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+e)+12))
	x = g + am
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(z) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
	goto b
h:
	if K == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	ag = Fn10003(m, b+224)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if O == 1 {
		t = b + 304
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn9067(m, b+2384, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = b + 2384
u:
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
w:
	k = 1
	q = base.F64_convert_i32_s(v | 1)
	goto q
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto x
	}
	Z = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	aa = p
z:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
x:
	v = u
	goto w
y:
	aa = base.F64_add(p, Z)
	goto z
r:
	e = base.I32_trunc_sat_f64_u(aY)
	goto s
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9166(m, b+2384, b+128, 46304, b+112, 2997312, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	if T == 1 {
		B = b + 304
		goto A
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn9067(m, b+2384, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = b + 2384
A:
	d = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	l = 1
	s = base.F64_convert_i32_s(D & -2)
	goto k
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		C = 0
		goto D
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ab)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto E
	}
	ac = r
F:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
D:
	D = C
	goto C
E:
	ac = base.F64_add(r, ab)
	goto F
l:
	f = base.I32_trunc_sat_f64_u(a0)
	goto m
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+2384, b+16, 46304, b, 2997384, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2112(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, aj, ak, t, u, v, w, g, e, al int32
	var h, n, am, x, y, z, A, an, ao, ap, aq, ar, as, B, C, D int32
	var E, i, f, at, j, o, au, F, G, H, I, av, aw int32
	var J, K, ax, ay, L, N, az, aA, O, P, Q, aB, aC, aD, aE, aF int64
	var k, aG, aH, aI, aJ, aK, R, S, aL, aM, T, U, V, aN, aO, aP int64
	var aQ, aR, l, aS, aT, aU, aV, aW, W int64
	var X, Y, aX, c, Z, p, aa, q, aY, aZ, d, ab, r, ac, s, a0 float64
	ad = m.G0
	b = ad - 2400
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto i
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9303(m, b+304, b+96, b+80, -1554927784)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(T) != 4 {
		goto j
	}
	U = -4606056518893174784
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9070(m, b+2384, 6, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	l = aP
	s = aZ
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = s
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto l
	}
	f = E
m:
	if f == 0 {
		j = E
		goto n
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i+f)+6)))
	j = at
n:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+j<<2&28)+uint32(_consts[15])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+f)+12))
	F = i + au
	G = o & 65535
	H = 3
	I = G << (uint(H) % 32)
	*(*float64)(unsafe.Add(a, uint32(F+I+o&65528)+8)) = s
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(H) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2400
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto o
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9303(m, b+304, b+208, b+192, -1554927784)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(O) != 4 {
		goto p
	}
	P = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn9070(m, b+2384, 7, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	k = aD
	q = aX
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = q
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto r
	}
	e = w
s:
	if e == 0 {
		h = w
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g+e)+6)))
	h = al
t:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+h<<2&28)+uint32(_consts[16])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+e)+12))
	x = g + am
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(z) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
	goto b
h:
	if K == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	ag = Fn10003(m, b+224)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if O == 1 {
		t = b + 304
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn9067(m, b+2384, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = b + 2384
u:
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
w:
	k = 1
	q = base.F64_convert_i32_s(v | 4)
	goto q
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto x
	}
	Z = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	aa = p
z:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
x:
	v = u
	goto w
y:
	aa = base.F64_add(p, Z)
	goto z
r:
	e = base.I32_trunc_sat_f64_u(aY)
	goto s
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9166(m, b+2384, b+128, 46304, b+112, 2998608, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	if T == 1 {
		B = b + 304
		goto A
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn9067(m, b+2384, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = b + 2384
A:
	d = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	l = 1
	s = base.F64_convert_i32_s(D & -5)
	goto k
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		C = 0
		goto D
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ab)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto E
	}
	ac = r
F:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
D:
	D = C
	goto C
E:
	ac = base.F64_add(r, ab)
	goto F
l:
	f = base.I32_trunc_sat_f64_u(a0)
	goto m
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+2384, b+16, 46304, b, 2998680, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2174(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, aj, ak, t, u, v, w, g, e, al int32
	var h, n, am, x, y, z, A, an, ao, ap, aq, ar, as, B, C, D int32
	var E, i, f, at, j, o, au, F, G, H, I, av, aw int32
	var J, K, ax, ay, L, N, az, aA, O, P, Q, aB, aC, aD, aE, aF int64
	var k, aG, aH, aI, aJ, aK, R, S, aL, aM, T, U, V, aN, aO, aP int64
	var aQ, aR, l, aS, aT, aU, aV, aW, W int64
	var X, Y, aX, c, Z, p, aa, q, aY, aZ, d, ab, r, ac, s, a0 float64
	ad = m.G0
	b = ad - 2400
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto i
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = 4691558941115547648
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9303(m, b+304, b+96, b+80, 141616142)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(T) != 4 {
		goto j
	}
	U = -4609434218613702656
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9070(m, b+2384, 6, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	l = aP
	s = aZ
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = s
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto l
	}
	f = E
m:
	if f == 0 {
		j = E
		goto n
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i+f)+6)))
	j = at
n:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+j<<2&28)+uint32(_consts[17])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+f)+12))
	F = i + au
	G = o & 65535
	H = 3
	I = G << (uint(H) % 32)
	*(*float64)(unsafe.Add(a, uint32(F+I+o&65528)+8)) = s
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(H) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2400
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto o
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4691558941115547648
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9303(m, b+304, b+208, b+192, 141616142)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(O) != 4 {
		goto p
	}
	P = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn9070(m, b+2384, 7, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	k = aD
	q = aX
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = q
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto r
	}
	e = w
s:
	if e == 0 {
		h = w
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g+e)+6)))
	h = al
t:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+h<<2&28)+uint32(_consts[18])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+e)+12))
	x = g + am
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(z) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
	goto b
h:
	if K == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	ag = Fn10003(m, b+224)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if O == 1 {
		t = b + 304
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn9067(m, b+2384, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = b + 2384
u:
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
w:
	k = 1
	q = base.F64_convert_i32_s(v | 2)
	goto q
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto x
	}
	Z = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	aa = p
z:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
x:
	v = u
	goto w
y:
	aa = base.F64_add(p, Z)
	goto z
r:
	e = base.I32_trunc_sat_f64_u(aY)
	goto s
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9166(m, b+2384, b+128, 454912, b+112, 4169328, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	if T == 1 {
		B = b + 304
		goto A
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn9067(m, b+2384, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = b + 2384
A:
	d = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	l = 1
	s = base.F64_convert_i32_s(D & -3)
	goto k
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		C = 0
		goto D
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ab)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto E
	}
	ac = r
F:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
D:
	D = C
	goto C
E:
	ac = base.F64_add(r, ab)
	goto F
l:
	f = base.I32_trunc_sat_f64_u(a0)
	goto m
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+2384, b+16, 454912, b, 4169400, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2588(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, aj, ak, t, u, v, w, g, e, al int32
	var h, n, am, x, y, z, A, an, ao, ap, aq, ar, as, B, C, D int32
	var E, i, f, at, j, o, au, F, G, H, I, av, aw int32
	var J, K, ax, ay, L, N, az, aA, O, P, Q, aB, aC, aD, aE, aF int64
	var k, aG, aH, aI, aJ, aK, R, S, aL, aM, T, U, V, aN, aO, aP int64
	var aQ, aR, l, aS, aT, aU, aV, aW, W int64
	var X, Y, aX, c, Z, p, aa, q, aY, aZ, d, ab, r, ac, s, a0 float64
	ad = m.G0
	b = ad - 2400
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto i
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9303(m, b+304, b+96, b+80, -1554927784)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(T) != 4 {
		goto j
	}
	U = -4580143228849750016
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9070(m, b+2384, 6, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	l = aP
	s = aZ
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = s
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto l
	}
	f = E
m:
	if f == 0 {
		j = E
		goto n
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i+f)+6)))
	j = at
n:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+j<<2&28)+uint32(_consts[19])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+f)+12))
	F = i + au
	G = o & 65535
	H = 3
	I = G << (uint(H) % 32)
	*(*float64)(unsafe.Add(a, uint32(F+I+o&65528)+8)) = s
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(H) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2400
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto o
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9303(m, b+304, b+208, b+192, -1554927784)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(O) != 4 {
		goto p
	}
	P = 4643211215818981376
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn9070(m, b+2384, 7, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	k = aD
	q = aX
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = q
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto r
	}
	e = w
s:
	if e == 0 {
		h = w
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g+e)+6)))
	h = al
t:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+h<<2&28)+uint32(_consts[20])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+e)+12))
	x = g + am
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(z) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
	goto b
h:
	if K == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	ag = Fn10003(m, b+224)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if O == 1 {
		t = b + 304
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn9067(m, b+2384, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = b + 2384
u:
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
w:
	k = 1
	q = base.F64_convert_i32_s(v | 256)
	goto q
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto x
	}
	Z = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	aa = p
z:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
x:
	v = u
	goto w
y:
	aa = base.F64_add(p, Z)
	goto z
r:
	e = base.I32_trunc_sat_f64_u(aY)
	goto s
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9166(m, b+2384, b+128, 46304, b+112, 2999904, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	if T == 1 {
		B = b + 304
		goto A
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn9067(m, b+2384, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = b + 2384
A:
	d = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	l = 1
	s = base.F64_convert_i32_s(D & -257)
	goto k
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		C = 0
		goto D
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ab)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto E
	}
	ac = r
F:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
D:
	D = C
	goto C
E:
	ac = base.F64_add(r, ab)
	goto F
l:
	f = base.I32_trunc_sat_f64_u(a0)
	goto m
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+2384, b+16, 46304, b, 2999976, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3024(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, R, S, p, c, h, q, e, T, f, i, U, r, s, t int32
	var V, u, W, X, Y, Z, aa, ab, ac, ad, ae, af, v, d, ag, g int32
	var j, ah, w, x, y, z, ai, aj, ak int32
	var A, B, al, am, an, ao, ap, aq, ar, C, D, as, at, au, av, aw int64
	var ax, ay, E, az, aA, aB, aC, k, aD, aE, F, aF, aG, l, aH, aI int64
	var aJ, n, aK, aL, G, aM, aN, aO, aP, aQ, aR, H, I int64
	var aS, aT, aU, J, K, o, L, N, O, P, aV float64
	Q = m.G0
	b = Q - 2368
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+288)) < 131073 {
		goto e
	}
	Fn8678(m, b+288)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Fn10114(m, p, 1)
	a = m.M
	q = c + h
	aS = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = aS
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto j
	}
	Fn10056(m, h)
	a = m.M
j:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	aT = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an == 7 {
		goto k
	}
	e = 0
l:
	if e == 0 {
		f = p
		goto m
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = T
m:
	if f == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[22])))
	if int32(uint32(i)>>16) != f {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + U
	s = i & 65535
	t = s << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	u = r + t + i&65528 + 8
	C = ao
n:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	aU = *(*float64)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aU
	W = *(*int32)(unsafe.Add(a, _consts[21]))
	X = Fn10113(m, W+2323, h)
	a = m.M
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(X)
	at = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	aw = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	Fn9870(m, b+272, b+192, b+176, b+160)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	Fn10157(m, b+256, b+144, 268408, 3547032)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(E+-1) {
		goto o
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+256))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		goto d
	}
c:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
p:
	m.G0 = b + 2368
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(aT)
	goto l
f:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	Fn9162(m, b+2352, b+208, 268336, 3546960)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	u = b + 2352
	C = ar
	goto n
q:
	Fn10017(m, 42, 96824)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+2352, b+80, 268376, 3547176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	if 1 < uint64(l+-1) {
		goto r
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+256))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto h
	}
b:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn10157(m, b+2352, b, 214592, 3547392)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto p
d:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	Fn10157(m, b+2352, b+112, 214592, 3547104)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	k = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = o
	if 1 < uint64(k+-1) {
		goto s
	}
	L = float64(0)
	if base.F64_gt(o, L)|base.F64_lt(o, L) != 1 {
		goto c
	}
	goto g
o:
	if E == 0 {
		goto d
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aa = Fn10003(m, b+128)
	a = m.M
	if aa != 0 {
		goto c
	}
	goto d
s:
	if k == 0 {
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	ac = Fn10003(m, b+96)
	a = m.M
	if ac != 0 {
		goto g
	}
	goto c
h:
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	Fn10157(m, b+240, b+48, 268424, 3547248)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if base.I32_wrap_i64(n) == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = P
	v = 0
	if n == 7 {
		goto t
	}
	d = v
u:
	if d == 0 {
		g = v
		goto v
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	g = ag
v:
	if g == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[23])))
	if int32(uint32(j)>>16) != g {
		goto i
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	ah = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	w = c + ah
	x = j & 65535
	y = 3
	z = x << (uint(y) % 32)
	aV = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*float64)(unsafe.Add(a, uint32(w+z+j&65528)+8)) = aV
	*(*uint8)(unsafe.Add(a, uint32(w+x+z&524224))) = uint8(G)
	if uint32(base.I32_wrap_i64(G)) < uint32(y) {
		goto b
	}
	Fn10056(m, d)
	a = m.M
	goto b
r:
	if l == 0 {
		goto b
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	ae = Fn10003(m, b+64)
	a = m.M
	if ae == 0 {
		goto b
	}
	goto h
t:
	d = base.I32_trunc_sat_f64_u(P)
	goto u
i:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	Fn9166(m, b+2352, b+32, 245536, b+16, 3547320, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3166(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, V, b, u, l, v, W, X, Y, w, x, y, Z, aa, z, n int32
	var o, f, A, ab, ac, B, ad, C, ae, D, E, c, F, af, ag, ah int32
	var G, H, g, h, ai, i, p, aj, I, J, K, ak, L, al, am, an int32
	var ao, ap, N, j, k, O, aq, ar, as, at, P, Q, q, R, S, au int32
	var r, av, aw int32
	var d, ax, ay, az, aA, T, aB, aC, aD, aE, aF, s, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, e, U, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6 float64
	_, _, _ = Y, aa, ab
	t = 0
	V = m.G0
	b = V - 2480
	m.G0 = b
	u = -1
	l = t
	v = t
g:
	if u == 1 {
		c = l
		F = v
		goto b
	}
	if 33030144 <= uint32(b+416) {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+416)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = l
	Fn8678(m, b+416)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	Y = 0
	w = *(*int32)(unsafe.Add(a, _consts[24]))
	x = w + 1
	*(*int32)(unsafe.Add(a, _consts[24])) = x
	y = b + 408
	Z = *(*int32)(unsafe.Add(a, _consts[25]))
	if w < Z {
		C = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = y
	aa = 0
	z = *(*int32)(unsafe.Add(a, _consts[24]))
	n = *(*int32)(unsafe.Add(a, _consts[25]))
	if z <= n {
		A = n
		goto h
	}
	o = n
i:
	if o != 0 {
		goto j
	}
	f = 8
k:
	if f < z {
		o = f
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = f
	A = f
h:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[26]))
	B = Fn8674(m, ac, A*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[26])) = B
	if B != 0 {
		goto l
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = b + 2480
	return
a:
	at = int32(m.ExcTag)
	a1 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if at == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
b:
	if F != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = c
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	Fn9064(m, b+336, b+216)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aA
	ag = *(*int32)(unsafe.Add(a, _consts[24]))
	G = ag
q:
	H = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = G + -1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aB == 7 {
		goto r
	}
	h = H
s:
	if h == 0 {
		i = H
		goto t
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(g+h)+6)))
	i = ai
t:
	if i == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+i<<2&28)+uint32(_consts[27])))
	if int32(uint32(p)>>16) != i {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g+h)+12))
	I = g + aj
	J = p & 65535
	K = J << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	L = I + K + p&65528 + 8
	s = aC
u:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = c
	a5 = *(*float64)(unsafe.Add(a, uint32(L)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	aG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	Fn9870(m, l0, b+184, b+168, b+152)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = c
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	Fn10157(m, b+304, b+136, 3152, 2960232)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if an != 7 {
		goto v
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(a6) == 0 {
		goto w
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = c
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	Fn10157(m, b+368, b+120, 3152, 2960304)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = c
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	N = 72
	j = Fn10049(m, ap, N)
	a = m.M
	k = g + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	O = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = c
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	Fn10109(m, j, O, b+104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	aS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn9185(m, b+384, b+88, b+N, b+56, b+40)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
x:
	if aL != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = c
	Fn10017(m, 42, 96824)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = *(*int32)(unsafe.Add(a, _consts[26]))
	D = ae + C*164 + -164
	E = b + 236
	if E == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	c = y
	F = 0
	goto b
l:
	ad = *(*int32)(unsafe.Add(a, _consts[24]))
	C = ad
	goto d
j:
	f = o << 1
	goto k
z:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ah = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 0
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = T
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = a3
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	G = ah
	goto q
r:
	h = base.I32_trunc_sat_f64_u(a4)
	goto s
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = c
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	Fn9162(m, b+320, b+200, 244096, 2960160)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	L = b + 320
	s = aF
	goto u
w:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = c
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	Fn9166(m, b+240, b+24, 96632, b+8, 2960376, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto m
n:
	P = int32(a1)
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(P+4)))
	q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = b + 236
	S = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if S == 0 {
		goto f
	}
	if R == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if au == R {
		goto A
	}
	r = 0
B:
	if r != 0 {
		av = *(*int32)(unsafe.Add(a, uint32(b)+2476))
		u = r
		l = av
		v = Q
		goto g
	}
	Fn66(m, q, Q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	r = S
	goto B
}
func Fn3864(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, aj, ak, t, u, v, w, g, e, al int32
	var h, n, am, x, y, z, A, an, ao, ap, aq, ar, as, B, C, D int32
	var E, i, f, at, j, o, au, F, G, H, I, av, aw int32
	var J, K, ax, ay, L, N, az, aA, O, P, Q, aB, aC, aD, aE, aF int64
	var k, aG, aH, aI, aJ, aK, R, S, aL, aM, T, U, V, aN, aO, aP int64
	var aQ, aR, l, aS, aT, aU, aV, aW, W int64
	var X, Y, aX, c, Z, p, aa, q, aY, aZ, d, ab, r, ac, s, a0 float64
	ad = m.G0
	b = ad - 2400
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto i
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9303(m, b+304, b+96, b+80, -1554927784)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(T) != 4 {
		goto j
	}
	U = -4602115869219225600
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9070(m, b+2384, 6, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	l = aP
	s = aZ
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = s
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto l
	}
	f = E
m:
	if f == 0 {
		j = E
		goto n
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i+f)+6)))
	j = at
n:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+j<<2&28)+uint32(_consts[28])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+f)+12))
	F = i + au
	G = o & 65535
	H = 3
	I = G << (uint(H) % 32)
	*(*float64)(unsafe.Add(a, uint32(F+I+o&65528)+8)) = s
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(H) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2400
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto o
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9303(m, b+304, b+208, b+192, -1554927784)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(O) != 4 {
		goto p
	}
	P = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn9070(m, b+2384, 7, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	k = aD
	q = aX
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = q
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto r
	}
	e = w
s:
	if e == 0 {
		h = w
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g+e)+6)))
	h = al
t:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+h<<2&28)+uint32(_consts[29])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+e)+12))
	x = g + am
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(z) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
	goto b
h:
	if K == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	ag = Fn10003(m, b+224)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if O == 1 {
		t = b + 304
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn9067(m, b+2384, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = b + 2384
u:
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
w:
	k = 1
	q = base.F64_convert_i32_s(v | 8)
	goto q
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto x
	}
	Z = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	aa = p
z:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
x:
	v = u
	goto w
y:
	aa = base.F64_add(p, Z)
	goto z
r:
	e = base.I32_trunc_sat_f64_u(aY)
	goto s
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9166(m, b+2384, b+128, 46304, b+112, 2998824, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	if T == 1 {
		B = b + 304
		goto A
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn9067(m, b+2384, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = b + 2384
A:
	d = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	l = 1
	s = base.F64_convert_i32_s(D & -9)
	goto k
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		C = 0
		goto D
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ab)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto E
	}
	ac = r
F:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
D:
	D = C
	goto C
E:
	ac = base.F64_add(r, ab)
	goto F
l:
	f = base.I32_trunc_sat_f64_u(a0)
	goto m
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+2384, b+16, 46304, b, 2998896, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, n, d, e, I, f, i, J, o, p, q, K, L int32
	var r, g, N, h, j, O, s, t, u, P, Q, v, R, S, T, U int32
	var V, W, X int32
	var c, Y, Z, aa, ab, ac, ad, k, l, w, x, ae, af, ag, ah, ai int64
	var aj, y, z, ak, al, A, am, an, B, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, C int64
	var aS, aT, aU, aV, aW, D, E float64
	F = m.G0
	b = F - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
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
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*float64)(unsafe.Add(a, uint32(l3)))
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aa == 7 {
		goto h
	}
	e = n
i:
	if e == 0 {
		f = n
		goto j
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = I
j:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[30])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	o = d + J
	p = i & 65535
	q = p << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ab
	aT = *(*float64)(unsafe.Add(a, uint32(o+q+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aT
k:
	k = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	w = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	Fn9870(m, b+384, b+320, b+304, b+288)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	aU = *(*float64)(unsafe.Add(a, uint32(l3)))
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ag == 7 {
		goto l
	}
	g = r
m:
	if g == 0 {
		h = r
		goto n
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = N
n:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[31])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	s = d + O
	t = j & 65535
	u = t << 3
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	aV = *(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aV
o:
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	Fn9881(m, b+384, b+256, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = d + l1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(v)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	aW = *(*float64)(unsafe.Add(a, uint32(v)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aW
	if A != 6 {
		goto p
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	Fn8778(m, b+352, b+144)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(B+-1) {
		goto q
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+352))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn9870(m, b+432, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto r
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
s:
	m.G0 = b + 2544
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aS)
	goto i
c:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad
	Fn9162(m, b+384, b+336, 444072, 3924600)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
l:
	g = base.I32_trunc_sat_f64_u(aU)
	goto m
d:
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aj
	Fn9162(m, b+384, b+272, 444040, 3924672)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto o
p:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	Fn10157(m, b+400, b+224, 96720, 6224064)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	Fn9876(m, b+448, b+208, b+192, b+176, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto g
e:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	Fn10157(m, b+416, b+112, 96720, 3924960)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	Fn9876(m, b+432, b+96, b+80, b+64, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto g
q:
	if B == 0 {
		goto f
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	R = Fn10003(m, b+128)
	a = m.M
	if R == 0 {
		goto f
	}
	goto e
r:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto s
}
func Fn4547(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, n, d, e, H, f, i, I, o, p, q, J, r int32
	var g, K, h, j, L, s, t, u, N, O, P, Q, R, S, T, k int32
	var l, U, V int32
	var c, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, v, ai, aj int64
	var ak, w, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, x, aD, aE, aF, aG, aH, aI, aJ, y, z, A, aK int64
	var aL, aM, aN, B, aO, aP int64
	var aQ, aR, aS, aT, C, D float64
	E = m.G0
	b = E - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	G = m.ExcPending
	if G != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = X
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Y == 7 {
		goto g
	}
	e = n
h:
	if e == 0 {
		f = n
		goto i
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = H
i:
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[32])))
	if int32(uint32(i)>>16) != f {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	o = d + I
	p = i & 65535
	q = p << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	aR = *(*float64)(unsafe.Add(a, uint32(o+q+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aR
j:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ad
	r = 0
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ae == 7 {
		goto k
	}
	g = r
l:
	if g == 0 {
		h = r
		goto m
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = K
m:
	if h == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[33])))
	if int32(uint32(j)>>16) != h {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	s = d + L
	t = j & 65535
	u = t << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	aT = *(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aT
n:
	v = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
	if base.I32_wrap_i64(v) != 6 {
		goto o
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	Fn8778(m, b+368, b+208)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(w+-1) {
		goto p
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+368))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto b
	}
f:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	k = Fn10049(m, T, 72)
	a = m.M
	l = d + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(k)
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9302(m, b+432, b+112, b+96, b+80)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
q:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aJ
r:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	z = 4631530004285489152
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	aK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	B = 4682238930802704384
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	aO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		m.G0 = b + 2560
		return
	}
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(aQ)
	goto h
d:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	Fn9162(m, b+384, b+304, 307240, 3523560)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto j
k:
	g = base.I32_trunc_sat_f64_u(aS)
	goto l
e:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	Fn9162(m, b+384, b+288, 307064, 3523632)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto n
o:
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	Fn10157(m, b+400, b+272, 207472, 6207864)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aC
	Fn9870(m, b+448, b+256, b+240, b+224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto r
b:
	an = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	Fn10157(m, b+416, b+176, 207472, 3523704)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	Fn9870(m, b+432, b+160, b+144, b+128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto q
p:
	if w == 0 {
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	O = Fn10003(m, b+192)
	a = m.M
	if O == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn4998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, b, C, D, l, e, h, E, F, o, G, H, I, J, f, i int32
	var K, c, p, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var d, Z, aa, q, ab, ac, ad, j, r, ae, af, ag, k, ah, ai, aj int64
	var ak, al, am, an, ao, s, ap, aq, ar, as, t, at, au, av, aw, ax int64
	var ay, az, aA, u, v, w, aB, n, x, y, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, g, aU, z, A float64
	B = m.G0
	b = B - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+592)) < 131073 {
		goto c
	}
	Fn8678(m, b+592)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	e = l + l1
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))))
	aQ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Z
	aR = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aR
	Fn9120(m, b+512, 2)
	a = m.M
	aS = *(*float64)(unsafe.Add(a, uint32(b)+512))
	h = l + base.I32_trunc_sat_f64_u(aS)
	E = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694448182795436032
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(F)
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	if o != 0 {
		goto h
	}
	G = Fn10115(m, 726360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(G)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	ab = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	Fn9394(m, b+416, b+344, 2483664, b+328)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	aT = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aT
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	ae = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	Fn9870(m, b+480, b+312, b+296, b+280)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	ah = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	Fn9876(m, b+416, b+264, b+248, b+232, b+216)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	s = *(*int64)(unsafe.Add(a, uint32(b)+424))
	g = *(*float64)(unsafe.Add(a, uint32(b)+416))
	f = b + 368
	i = b + 200
	K = m.G0
	c = K - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	ap = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(t+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+368))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aU))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[39]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+464, 4)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	Fn10157(m, b+448, b+168, 376, 5496936)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	Fn9306(m, b+416, b+152, b+136)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = s + -1
	if 3 < uint64(u) {
		goto b
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	v = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	n = w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	x = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	aC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	Fn9895(m, b+576, b+120, b+104, b+88, 1, b+360)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	Fn10157(m, b+560, b+72, 721928, 5497008)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if U == 0 {
		goto p
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	Fn9166(m, b+544, b+56, 721656, b+40, 5497080, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto q
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	Fn10004(m, l0, b+24, b+8)
	a = m.M
r:
	m.G0 = b + 2640
	return
l:
	if t == 0 {
		goto f
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	P = Fn10003(m, b+184)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	n = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
s:
	aB = Fn9997(m, g)
	a = m.M
	n = aB
	goto g
n:
	w = 9221120237041090560
	goto o
p:
	Fn10017(m, 42, 96824)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	goto r
}
func Fn5226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, n, d, e, I, f, i, J, o, p, q, K, L int32
	var r, g, N, h, j, O, s, t, u, P, Q, v, R, S, T, U int32
	var V, W, X int32
	var c, Y, Z, aa, ab, ac, ad, k, l, w, x, ae, af, ag, ah, ai int64
	var aj, y, z, ak, al, A, am, an, B, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, C int64
	var aS, aT, aU, aV, aW, D, E float64
	F = m.G0
	b = F - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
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
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*float64)(unsafe.Add(a, uint32(l3)))
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aa == 7 {
		goto h
	}
	e = n
i:
	if e == 0 {
		f = n
		goto j
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = I
j:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[40])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	o = d + J
	p = i & 65535
	q = p << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ab
	aT = *(*float64)(unsafe.Add(a, uint32(o+q+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aT
k:
	k = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	w = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	Fn9870(m, b+384, b+320, b+304, b+288)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	aU = *(*float64)(unsafe.Add(a, uint32(l3)))
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ag == 7 {
		goto l
	}
	g = r
m:
	if g == 0 {
		h = r
		goto n
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = N
n:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[41])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	s = d + O
	t = j & 65535
	u = t << 3
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	aV = *(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aV
o:
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	Fn9881(m, b+384, b+256, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = d + l1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(v)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	aW = *(*float64)(unsafe.Add(a, uint32(v)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aW
	if A != 6 {
		goto p
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	Fn8778(m, b+352, b+144)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(B+-1) {
		goto q
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+352))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn9870(m, b+432, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto r
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
s:
	m.G0 = b + 2544
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aS)
	goto i
c:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad
	Fn9162(m, b+384, b+336, 444072, 3928200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
l:
	g = base.I32_trunc_sat_f64_u(aU)
	goto m
d:
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aj
	Fn9162(m, b+384, b+272, 444040, 3928272)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto o
p:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	Fn10157(m, b+400, b+224, 96720, 6224208)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	Fn9876(m, b+448, b+208, b+192, b+176, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto g
e:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	Fn10157(m, b+416, b+112, 96720, 3929208)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	Fn9876(m, b+432, b+96, b+80, b+64, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto g
q:
	if B == 0 {
		goto f
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	R = Fn10003(m, b+128)
	a = m.M
	if R == 0 {
		goto f
	}
	goto e
r:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto s
}
func Fn5269(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, aj, ak, t, u, v, w, g, e, al int32
	var h, n, am, x, y, z, A, an, ao, ap, aq, ar, as, B, C, D int32
	var E, i, f, at, j, o, au, F, G, H, I, av, aw int32
	var J, K, ax, ay, L, N, az, aA, O, P, Q, aB, aC, aD, aE, aF int64
	var k, aG, aH, aI, aJ, aK, R, S, aL, aM, T, U, V, aN, aO, aP int64
	var aQ, aR, l, aS, aT, aU, aV, aW, W int64
	var X, Y, aX, c, Z, p, aa, q, aY, aZ, d, ab, r, ac, s, a0 float64
	ad = m.G0
	b = ad - 2400
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto i
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9303(m, b+304, b+96, b+80, -1554927784)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(T) != 4 {
		goto j
	}
	U = -4597893744568565760
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9070(m, b+2384, 6, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	l = aP
	s = aZ
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = s
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto l
	}
	f = E
m:
	if f == 0 {
		j = E
		goto n
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i+f)+6)))
	j = at
n:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+j<<2&28)+uint32(_consts[42])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+f)+12))
	F = i + au
	G = o & 65535
	H = 3
	I = G << (uint(H) % 32)
	*(*float64)(unsafe.Add(a, uint32(F+I+o&65528)+8)) = s
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(H) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2400
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto o
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9303(m, b+304, b+208, b+192, -1554927784)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(O) != 4 {
		goto p
	}
	P = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn9070(m, b+2384, 7, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	k = aD
	q = aX
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = q
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto r
	}
	e = w
s:
	if e == 0 {
		h = w
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g+e)+6)))
	h = al
t:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+h<<2&28)+uint32(_consts[43])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+e)+12))
	x = g + am
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(z) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
	goto b
h:
	if K == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	ag = Fn10003(m, b+224)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if O == 1 {
		t = b + 304
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn9067(m, b+2384, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = b + 2384
u:
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
w:
	k = 1
	q = base.F64_convert_i32_s(v | 16)
	goto q
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto x
	}
	Z = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	aa = p
z:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
x:
	v = u
	goto w
y:
	aa = base.F64_add(p, Z)
	goto z
r:
	e = base.I32_trunc_sat_f64_u(aY)
	goto s
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9166(m, b+2384, b+128, 46304, b+112, 2999040, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	if T == 1 {
		B = b + 304
		goto A
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn9067(m, b+2384, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = b + 2384
A:
	d = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	l = 1
	s = base.F64_convert_i32_s(D & -17)
	goto k
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		C = 0
		goto D
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ab)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto E
	}
	ac = r
F:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
D:
	D = C
	goto C
E:
	ac = base.F64_add(r, ab)
	goto F
l:
	f = base.I32_trunc_sat_f64_u(a0)
	goto m
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+2384, b+16, 46304, b, 2999112, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5423(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, aj, ak, t, u, v, w, g, e, al int32
	var h, n, am, x, y, z, A, an, ao, ap, aq, ar, as, B, C, D int32
	var E, i, f, at, j, o, au, F, G, H, I, av, aw int32
	var J, K, ax, ay, L, N, az, aA, O, P, Q, aB, aC, aD, aE, aF int64
	var k, aG, aH, aI, aJ, aK, R, S, aL, aM, T, U, V, aN, aO, aP int64
	var aQ, aR, l, aS, aT, aU, aV, aW, W int64
	var X, Y, aX, c, Z, p, aa, q, aY, aZ, d, ab, r, ac, s, a0 float64
	ad = m.G0
	b = ad - 2400
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto i
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9303(m, b+304, b+96, b+80, -1554927784)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(T) != 4 {
		goto j
	}
	U = -4566647823130427392
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9070(m, b+2384, 6, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	l = aP
	s = aZ
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = s
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto l
	}
	f = E
m:
	if f == 0 {
		j = E
		goto n
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i+f)+6)))
	j = at
n:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+j<<2&28)+uint32(_consts[44])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+f)+12))
	F = i + au
	G = o & 65535
	H = 3
	I = G << (uint(H) % 32)
	*(*float64)(unsafe.Add(a, uint32(F+I+o&65528)+8)) = s
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(H) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2400
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto o
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9303(m, b+304, b+208, b+192, -1554927784)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(O) != 4 {
		goto p
	}
	P = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn9070(m, b+2384, 7, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	k = aD
	q = aX
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = q
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto r
	}
	e = w
s:
	if e == 0 {
		h = w
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g+e)+6)))
	h = al
t:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+h<<2&28)+uint32(_consts[45])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+e)+12))
	x = g + am
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(z) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
	goto b
h:
	if K == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	ag = Fn10003(m, b+224)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if O == 1 {
		t = b + 304
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn9067(m, b+2384, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = b + 2384
u:
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
w:
	k = 1
	q = base.F64_convert_i32_s(v | 2048)
	goto q
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto x
	}
	Z = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	aa = p
z:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
x:
	v = u
	goto w
y:
	aa = base.F64_add(p, Z)
	goto z
r:
	e = base.I32_trunc_sat_f64_u(aY)
	goto s
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9166(m, b+2384, b+128, 46304, b+112, 3000552, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	if T == 1 {
		B = b + 304
		goto A
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn9067(m, b+2384, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = b + 2384
A:
	d = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	l = 1
	s = base.F64_convert_i32_s(D & -2049)
	goto k
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		C = 0
		goto D
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ab)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto E
	}
	ac = r
F:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
D:
	D = C
	goto C
E:
	ac = base.F64_add(r, ab)
	goto F
l:
	f = base.I32_trunc_sat_f64_u(a0)
	goto m
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+2384, b+16, 46304, b, 3000624, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, O, P, Q, R, p, S, T, g, i, U, c, q int32
	var V, W, X, Y, Z, aa, ab, ac, ad int32
	var d, r, ae, af, s, ag, ah, ai, aj, ak, al, t, am, u, an, ao int64
	var ap, aq, ar, as, j, at, au, av, aw, ax, k, ay, az, aA, aB, aC int64
	var aD, v, aE, aF, aG, aH, aI, aJ, aK, aL, w, x, y, aM, l, z int64
	var A, B, aN, n, C, D, E, aO, o, F, G, aP, aQ int64
	var aR, h, H, aS, aT, aU, aV, e, aW, aX, f, aY, I, J float64
	K = m.G0
	b = K - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+384)) < 131073 {
		goto e
	}
	Fn8678(m, b+384)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if r == d {
		goto f
	}
	if r != 7 {
		goto o
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aR) == 0 {
		goto f
	}
o:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	Fn10157(m, b+368, b+232, 222232, 3047280)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	h = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	Fn10157(m, b+352, b+216, 222240, 3047352)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	Fn10157(m, b+288, b+200, 45288, 3047424)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	H = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = H
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	p = R + l1
	am = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	aS = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	an = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if an != 1 {
		goto g
	}
	if u != 1 {
		goto g
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aU = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = base.F64_add(aT, aU)
	j = 1
p:
	if t != 1 {
		goto h
	}
	if u != 1 {
		goto h
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l3)))
	k = 1
	f = base.F64_add(H, aW)
q:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	g = b + 272
	i = b + 120
	U = m.G0
	c = U - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto r
	}
	if q != 33 {
		goto s
	}
	aA = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB
	Fn8721(m, c+32, c+16)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aD
	Fn8779(m, g, c)
	a = m.M
i:
	m.G0 = c + 48
	v = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(v+-1) {
		goto t
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+272))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243456)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	Fn10017(m, 42, 96968)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9558(m, b+288, b+184, b+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aV = *(*float64)(unsafe.Add(a, uint32(b)+288))
	e = aV
	j = as
	goto p
h:
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	Fn9558(m, b+288, b+152, b+136)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+288))
	k = ax
	f = aX
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(V+base.I32_trunc_sat_f64_u(aY))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[39]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(X)>>4) & 1)
	goto i
s:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto i
j:
	Fn9120(m, b+320, 3)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	Fn10157(m, b+304, b+88, 376, 3047496)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	Fn9306(m, b+288, b+72, b+56)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = s + -1
	if 3 < uint64(w) {
		goto b
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto u
	}
	x = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(x) {
		goto v
	}
	y = x
w:
	l = y
l:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	z = j + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto x
	}
	A = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(A) {
		goto y
	}
	B = A
z:
	n = B
m:
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	C = k + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto A
	}
	D = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(D) {
		goto B
	}
	E = D
C:
	o = E
n:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	F = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	aP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	Fn9895(m, l0, b+40, b+24, b+8, 3, b+248)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.G0 = b + 2432
	return
t:
	if v == 0 {
		goto k
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Y = Fn10003(m, b+104)
	a = m.M
	if Y == 0 {
		goto k
	}
	goto j
b:
	l = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
u:
	if base.F64_ge(h, float64(0)) == 0 {
		goto D
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
D:
	aM = Fn9997(m, h)
	a = m.M
	l = aM
	goto l
v:
	y = 9221120237041090560
	goto w
c:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto m
x:
	if base.F64_ge(e, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
E:
	aN = Fn9997(m, e)
	a = m.M
	n = aN
	goto m
y:
	B = 9221120237041090560
	goto z
d:
	o = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto n
A:
	if base.F64_ge(f, float64(0)) == 0 {
		goto F
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
F:
	aO = Fn9997(m, f)
	a = m.M
	o = aO
	goto n
B:
	E = 9221120237041090560
	goto C
}
func Fn5625(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, L, i, f, j, N, d, o, O, P, Q, R, S int32
	var T, U, V, W, g, k, X, e, p, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah int32
	var c, q, ai, aj, ak, al, am, r, an, ao, ap, aq, ar, as, at, au int64
	var s, t, av, aw, l, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, u, aM, aN, aO, aP, aQ, aR, aS, aT, v, w, x int64
	var y, aU, n, z, A, aV, aW, B, C, aX, aY, aZ, a0, D int64
	var a1, a2, E, F, a3, a4, G, H, h float64
	I = m.G0
	b = I - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+576)) < 131073 {
		goto c
	}
	Fn8678(m, b+576)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	i = L + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[46]))))
	a1 = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = q
	ai = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	f = b + 448
	j = b + 352
	N = m.G0
	d = N - 48
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if o == 6 {
		goto k
	}
	if o != 33 {
		goto l
	}
	aj = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ak
	Fn8721(m, d+32, d+16)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = am
	Fn8779(m, f, d)
	a = m.M
d:
	m.G0 = d + 48
	r = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(r+-1) {
		goto m
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+448))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = *(*float64)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(a2))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[39]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(Q)>>4) & 1)
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+528, 4)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	Fn10157(m, b+512, b+320, 376, 5269632)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	Fn9306(m, b+432, b+304, b+288)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = -2251799813685248
	s = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	av = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	Fn9895(m, b+560, b+272, b+256, b+240, 0, b+424)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	Fn5620(m, b+432, b+224, b+208, b+192)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aB
	a3 = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a3
	aC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	Fn10157(m, b+432, b+176, 693408, 5269704)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	g = b + 392
	k = b + 160
	X = m.G0
	e = X - 48
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if p == 6 {
		goto n
	}
	if p != 33 {
		goto o
	}
	aI = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aJ
	Fn8721(m, e+32, e+16)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = aL
	Fn8779(m, g, e)
	a = m.M
g:
	m.G0 = e + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+400))
	if 1 < uint64(u+-1) {
		goto p
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+392))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243456)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if r == 0 {
		goto f
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	R = Fn10003(m, b+336)
	a = m.M
	if R == 0 {
		goto f
	}
	goto e
n:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = *(*float64)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(a4))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[39]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(aa)>>4) & 1)
	goto g
o:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto g
h:
	Fn9120(m, b+496, 4)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	Fn10157(m, b+480, b+128, 376, 5269776)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	Fn9306(m, b+432, b+112, b+96)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+512))
	v = *(*int64)(unsafe.Add(a, uint32(b)+520))
	w = v + -1
	if 3 < uint64(w) {
		goto b
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	x = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(x) {
		goto r
	}
	y = x
s:
	n = y
j:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	z = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	aV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	Fn9895(m, b+464, b+80, b+64, b+48, 1, b+384)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = C
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn5620(m, b+432, b+32, b+16, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 2624
	return
p:
	if u == 0 {
		goto i
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	ab = Fn10003(m, b+144)
	a = m.M
	if ab == 0 {
		goto i
	}
	goto h
b:
	n = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto j
q:
	if base.F64_ge(h, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aU = Fn9997(m, h)
	a = m.M
	n = aU
	goto j
r:
	y = 9221120237041090560
	goto s
}
func Fn5690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, e, f, C, D, E, g, F, h, c, G, H, i int32
	var I, J, j, d, k, K, L, N, O, P, Q, R, S, T, U, V int32
	var W int32
	var l, n, X, Y, Z, o, aa, ab, ac, ad, ae, p, q, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var r, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, s, t, aK int64
	var aL, u int64
	var aM, aN, v, w, aO, aP, aQ, x, y float64
	z = m.G0
	b = z - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1120)))
	aM = *(*float64)(unsafe.Add(a, uint32(f)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	X = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	Fn10157(m, b+464, b+336, 487464, 5271432)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	Fn10157(m, b+432, b+320, 368, 5271504)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 2
	aN = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(aN) != 0 {
		goto e
	}
	v = float64(1)
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if E == 7 {
		goto g
	}
	w = float64(0)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = w
	g = Fn10106(m, 0, 2)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[51]))))
	h = 3
	Fn9120(m, b+432, h)
	a = m.M
	aP = *(*float64)(unsafe.Add(a, uint32(b)+432))
	c = e + base.I32_trunc_sat_f64_u(aP)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(F)
	G = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(G)
	H = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aO
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	if i != 0 {
		goto i
	}
	I = Fn10115(m, 694040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(I)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	aa = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	Fn9394(m, b+384, b+304, 2456016, b+288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
j:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	Fn10112(m, g, 0, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+g))) = 1
	j = 4
	Fn9120(m, b+416, j)
	a = m.M
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	d = e + base.I32_trunc_sat_f64_u(aQ)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 122161091
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694208351821627392
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = p
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	if k != 0 {
		goto k
	}
	K = Fn10115(m, 694080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(K)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	af = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	Fn9394(m, b+384, b+256, 2456088, b+240)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
l:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	Fn9876(m, b+384, b+224, b+208, b+192, b+176)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	Fn10157(m, b+496, b+160, 693920, 5271576)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	Fn10157(m, b+480, b+144, 593888, 5271648)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	Fn9886(m, b+352, b+128, b+112)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(r+-1) {
		goto m
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+352))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto b
	}
d:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	Fn5680(m, b+384, l1, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
n:
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	Fn10157(m, b+384, b+48, 593864, 5271720)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	Fn10157(m, b+384, b+32, 593888, 5271792)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	aK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn9887(m, b+384, b+16, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		u = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
		*(*int64)(unsafe.Add(a, uint32(l0))) = u
		m.G0 = b + 2560
		return
	}
a:
	return
e:
	v = float64(0)
	goto f
g:
	w = v
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(k)
	goto l
b:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	Fn5681(m, b+384, l1, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto n
m:
	if r == 0 {
		goto d
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	R = Fn10003(m, b+96)
	a = m.M
	if R == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn6132(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, aj, ak, t, u, v, w, g, e, al int32
	var h, n, am, x, y, z, A, an, ao, ap, aq, ar, as, B, C, D int32
	var E, i, f, at, j, o, au, F, G, H, I, av, aw int32
	var J, K, ax, ay, L, N, az, aA, O, P, Q, aB, aC, aD, aE, aF int64
	var k, aG, aH, aI, aJ, aK, R, S, aL, aM, T, U, V, aN, aO, aP int64
	var aQ, aR, l, aS, aT, aU, aV, aW, W int64
	var X, Y, aX, c, Z, p, aa, q, aY, aZ, d, ab, r, ac, s, a0 float64
	ad = m.G0
	b = ad - 2400
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto i
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = 4691558941115547648
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9303(m, b+304, b+96, b+80, 141616142)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(T) != 4 {
		goto j
	}
	U = -4606056518893174784
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9070(m, b+2384, 6, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	l = aP
	s = aZ
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = s
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto l
	}
	f = E
m:
	if f == 0 {
		j = E
		goto n
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i+f)+6)))
	j = at
n:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+j<<2&28)+uint32(_consts[54])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+f)+12))
	F = i + au
	G = o & 65535
	H = 3
	I = G << (uint(H) % 32)
	*(*float64)(unsafe.Add(a, uint32(F+I+o&65528)+8)) = s
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(H) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2400
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto o
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4691558941115547648
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9303(m, b+304, b+208, b+192, 141616142)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(O) != 4 {
		goto p
	}
	P = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn9070(m, b+2384, 7, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	k = aD
	q = aX
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = q
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto r
	}
	e = w
s:
	if e == 0 {
		h = w
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g+e)+6)))
	h = al
t:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+h<<2&28)+uint32(_consts[55])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+e)+12))
	x = g + am
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(z) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
	goto b
h:
	if K == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	ag = Fn10003(m, b+224)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if O == 1 {
		t = b + 304
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn9067(m, b+2384, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = b + 2384
u:
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
w:
	k = 1
	q = base.F64_convert_i32_s(v | 4)
	goto q
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto x
	}
	Z = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	aa = p
z:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
x:
	v = u
	goto w
y:
	aa = base.F64_add(p, Z)
	goto z
r:
	e = base.I32_trunc_sat_f64_u(aY)
	goto s
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9166(m, b+2384, b+128, 454912, b+112, 4169544, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	if T == 1 {
		B = b + 304
		goto A
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn9067(m, b+2384, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = b + 2384
A:
	d = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	l = 1
	s = base.F64_convert_i32_s(D & -5)
	goto k
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		C = 0
		goto D
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ab)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto E
	}
	ac = r
F:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
D:
	D = C
	goto C
E:
	ac = base.F64_add(r, ab)
	goto F
l:
	f = base.I32_trunc_sat_f64_u(a0)
	goto m
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+2384, b+16, 454912, b, 4169616, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, B, C, d, g, D, E, F, G, H, I, J, K, k, e int32
	var L, f, h, N, l, n, o, O, P, p, Q, R, S, T, U, V int32
	var c, q, W, X, Y, r, s, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, i, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var t, u, v, ax, ay, az, w, x, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, y int64
	var aO, j, z, aP, aQ, aR float64
	A = m.G0
	b = A - 2624
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+560)) < 131073 {
		goto c
	}
	Fn8678(m, b+560)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	g = d + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	aO = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = q
	W = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	Fn10157(m, b+528, b+352, 376, 3567120)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	Fn8763(m, b+400, b+336)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	s = 4688564421197299712
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	Fn9218(m, b+512, b+320, b+304, b+288)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	Fn9870(m, b+2608, b+272, b+256, b+240)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	Fn10157(m, b+2608, b+224, 139328, 3567192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = j
	if 1 < uint64(i+-1) {
		goto g
	}
	z = float64(0)
	if base.F64_gt(j, z)|base.F64_lt(j, z) == 1 {
		goto d
	}
b:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2624
	return
a:
	return
d:
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	Fn10157(m, b+544, b+192, 148536, 3567264)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	K = Fn10129(m, b+176, 3152, 5)
	a = m.M
	if K != 0 {
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = as
	k = 0
	aP = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if at == 7 {
		goto h
	}
	e = k
i:
	if e == 0 {
		f = k
		goto j
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = L
j:
	if f == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[56])))
	if int32(uint32(h)>>16) != f {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	l = d + N
	n = h & 65535
	o = n << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = au
	aQ = *(*float64)(unsafe.Add(a, uint32(l+o+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = aQ
f:
	t = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	p = d + P
	aR = *(*float64)(unsafe.Add(a, uint32(p)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aR
	v = int64(*(*uint8)(unsafe.Add(a, uint32(p)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	ax = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	Fn10157(m, b+480, b+144, 275416, 3567408)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	Fn10157(m, b+464, b+128, 146936, 3567480)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	Fn9878(m, b+448, b+112, b+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	Fn10157(m, b+432, b+80, 128032, 3567552)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	Fn10157(m, b+416, b+64, 128016, 3567624)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	Fn9876(m, b+2608, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
g:
	if i == 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	I = Fn10003(m, b+208)
	a = m.M
	if I == 0 {
		goto b
	}
	goto d
h:
	e = base.I32_trunc_sat_f64_u(aP)
	goto i
e:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	Fn9162(m, b+2608, b+160, 245448, 3567336)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6671(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, aj, ak, t, u, v, w, g, e, al int32
	var h, n, am, x, y, z, A, an, ao, ap, aq, ar, as, B, C, D int32
	var E, i, f, at, j, o, au, F, G, H, I, av, aw int32
	var J, K, ax, ay, L, N, az, aA, O, P, Q, aB, aC, aD, aE, aF int64
	var k, aG, aH, aI, aJ, aK, R, S, aL, aM, T, U, V, aN, aO, aP int64
	var aQ, aR, l, aS, aT, aU, aV, aW, W int64
	var X, Y, aX, c, Z, p, aa, q, aY, aZ, d, ab, r, ac, s, a0 float64
	ad = m.G0
	b = ad - 2400
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto i
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = 4691558941115547648
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9303(m, b+304, b+96, b+80, 141616142)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(T) != 4 {
		goto j
	}
	U = -4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9070(m, b+2384, 6, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	l = aP
	s = aZ
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = s
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto l
	}
	f = E
m:
	if f == 0 {
		j = E
		goto n
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i+f)+6)))
	j = at
n:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+j<<2&28)+uint32(_consts[57])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+f)+12))
	F = i + au
	G = o & 65535
	H = 3
	I = G << (uint(H) % 32)
	*(*float64)(unsafe.Add(a, uint32(F+I+o&65528)+8)) = s
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(H) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2400
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto o
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4691558941115547648
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9303(m, b+304, b+208, b+192, 141616142)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(O) != 4 {
		goto p
	}
	P = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn9070(m, b+2384, 7, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	k = aD
	q = aX
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = q
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto r
	}
	e = w
s:
	if e == 0 {
		h = w
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g+e)+6)))
	h = al
t:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+h<<2&28)+uint32(_consts[58])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+e)+12))
	x = g + am
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(z) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
	goto b
h:
	if K == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	ag = Fn10003(m, b+224)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if O == 1 {
		t = b + 304
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn9067(m, b+2384, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = b + 2384
u:
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
w:
	k = 1
	q = base.F64_convert_i32_s(v | 1)
	goto q
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto x
	}
	Z = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	aa = p
z:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
x:
	v = u
	goto w
y:
	aa = base.F64_add(p, Z)
	goto z
r:
	e = base.I32_trunc_sat_f64_u(aY)
	goto s
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9166(m, b+2384, b+128, 454912, b+112, 4169112, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	if T == 1 {
		B = b + 304
		goto A
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn9067(m, b+2384, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = b + 2384
A:
	d = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	l = 1
	s = base.F64_convert_i32_s(D & -2)
	goto k
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		C = 0
		goto D
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ab)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto E
	}
	ac = r
F:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
D:
	D = C
	goto C
E:
	ac = base.F64_add(r, ab)
	goto F
l:
	f = base.I32_trunc_sat_f64_u(a0)
	goto m
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+2384, b+16, 454912, b, 4169184, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, I, J, K, L, e, h, c, N, O, P, i, Q, R int32
	var S, j, T, U, V, k, W, X, Y, l, Z, aa, n, ab, ac, ad int32
	var d, o, ae, af, p, q, ag, ah, ai, aj, r, ak, al, s, t, am int64
	var an, u, v, ao, ap, w, x, aq, ar, y, z, A, as, at, B, C int64
	var au, f, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var D, E, aJ, aK, g, F, aL float64
	G = m.G0
	b = G - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(o+-1) {
		goto g
	}
	D = *(*float64)(unsafe.Add(a, uint32(l4)))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) != 1 {
		goto e
	}
h:
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	Fn10157(m, b+496, b+304, 97528, 2646600)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if e|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+496))
	c = h + base.I32_trunc_sat_f64_u(aJ)
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	switch N + -17 {
	case 0:
		goto i
	default:
	case 3:
		goto j
	case 5:
		goto k
	case 7:
		goto l
	}
a:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa == 0 {
		goto m
	}
	z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	Fn10004(m, l0, b+48, b+32)
	a = m.M
b:
	m.G0 = b + 2560
	return
c:
	return
e:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto n
	}
	p = 2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
g:
	if o == 0 {
		goto e
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	J = Fn10003(m, b+320)
	a = m.M
	if J != 0 {
		goto h
	}
	goto e
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d:
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(B == 0) == 0 {
		goto o
	}
	g = float64(1)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = g
	F = float64(0)
	if base.F64_gt(g, F)|base.F64_lt(g, F) != 0 {
		goto q
	}
	n = h + l1
	aL = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aL
	C = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	au = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn10157(m, b+464, b+160, 6328, 2646672)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9876(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aC
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto r
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
i:
	if e != 195 {
		goto s
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = X
t:
	if l != 73 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	aq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	y = 4681608910639988736
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	Z = Fn10130(m, b+288, b+272)
	a = m.M
	if Z != 0 {
		goto d
	}
	goto a
k:
	if e != 195 {
		goto u
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = U
v:
	if k != 69 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	ao = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	w = 4681602313570222080
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	W = Fn10130(m, b+256, b+240)
	a = m.M
	if W == 0 {
		goto a
	}
	goto d
l:
	if e != 195 {
		goto w
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = R
x:
	if j != 69 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	am = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	u = 4681597915523710976
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	T = Fn10130(m, b+224, b+208)
	a = m.M
	if T != 0 {
		goto d
	}
	goto a
j:
	if e != 195 {
		goto y
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = O
z:
	if i != 69 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	s = 4681592967721385984
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	Q = Fn10130(m, b+192, b+176)
	a = m.M
	if Q != 0 {
		goto d
	}
	goto a
y:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = P
	goto z
w:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = S
	goto x
u:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = V
	goto v
s:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = Y
	goto t
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
o:
	aK = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(B == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aK) == 0))
	goto p
r:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto b
}
func Fn6861(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var E, a, F, G, f, g, d, H, h, I, J, K, L, N, c, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var i, j, ad, ae, af, k, l, ag, ah, ai, aj, n, ak, e, al, am int64
	var an, ao, o, ap, p, q, aq, ar, as, at, r, s, t, au, av, aw int64
	var u, v, w, ax, ay, az, x, y, z, aA, aB, aC, A, B, C, aD int64
	var aE, aF, aG, aH, aI, aJ, D int64
	var aK float64
	E = m.G0
	a = E - 2704
	m.G0 = a
	if 33030144 <= uint32(a+656) {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(F-(a+656)) < 131073 {
		goto b
	}
	Fn8678(m, a+656)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = i
	f = 2
	Fn9120(m, a+624, f)
	b = m.M
	g = *(*int32)(unsafe.Add(b, _consts[1]))
	aK = *(*float64)(unsafe.Add(b, uint32(a)+624))
	d = g + base.I32_trunc_sat_f64_u(aK)
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(f)
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = 4607182418800017408
	H = 1
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(H)
	h = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[59])))
	if h != 0 {
		goto c
	}
	I = Fn10115(m, 464752)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = base.F64_convert_i32_u(I)
	j = 72
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = j
	ad = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = af
	Fn9394(m, a+640, a+384, 2278464, a+368)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = k
	l = 4681387359046991872
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = l
	ag = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	ai = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aj
	Fn9304(m, a+640, a+352, a+336, a+320)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = n
	ak = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ak
	if base.I32_wrap_i64(n) == 0 {
		goto e
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = e
	al = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = al
	am = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e
	Fn9166(m, a+560, a+304, 6328, a+288, 4181496, 1)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ao
	N = 0
	c = *(*int32)(unsafe.Add(b, _consts[21]))
	O = Fn10113(m, c+8623, N)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(O)
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = o
	ap = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ap
	Fn10157(m, a+640, a+272, 376, 4181568)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = p
	q = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = p
	aq = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = at
	Fn9136(m, a+560, a+256, a+240, a+224, 0)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn10113(m, c+3697, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(R)
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = r
	s = 4691678513005068288
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = t
	au = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aw
	Fn9430(m, a+560, a+208, a+192, a+176)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn10113(m, c+3698, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = base.F64_convert_i32_u(T)
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = u
	v = 4691704488967274496
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = v
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = w
	ax = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = az
	Fn9430(m, a+560, a+160, a+144, a+128)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn10113(m, c+3699, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = base.F64_convert_i32_u(V)
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = x
	y = 4691225926531284992
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = z
	aA = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aC
	Fn9430(m, a+560, a+112, a+96, a+80)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn10113(m, c+3700, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = base.F64_convert_i32_u(X)
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = A
	B = 4691202149592334336
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	aD = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aF
	Fn9430(m, a+560, a+64, a+48, a+32)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if Z == 0 {
		goto f
	}
	aG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a))) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aJ
	Fn9166(m, a+560, a+16, 6328, a, 4181712, 1)
	b = m.M
	aa = m.ExcPending
	if aa == 0 {
		D = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = D
		*(*int64)(unsafe.Add(b, uint32(l0))) = D
		m.G0 = a + 2704
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(h)
	goto d
f:
	Fn10017(m, 42, 96824)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var G, b, H, I, h, i, J, K, p, n, q, r, e, L, s, N int32
	var O, P, Q, f, j, R, d, t, S, T, U, V, W, X, Y, Z int32
	var aa int32
	var c, ab, ac, ad, ae, af, ag, ah, u, ai, aj, ak, k, v, al, am int64
	var an, l, ao, ap, aq, ar, as, at, w, au, av, aw, ax, ay, az, x int64
	var aA, aB, aC, aD, aE, aF, aG, aH, y, z, A, aI, o, B, C, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, D, aU, aV, g, aW, E, F float64
	G = m.G0
	b = G - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+560)) < 131073 {
		goto c
	}
	Fn8678(m, b+560)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ac
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + l1
	aR = *(*float64)(unsafe.Add(a, uint32(i)+1608))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aR
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	Fn8719(m, b+416, b+328)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_eq(aS, float64(0)) != 0 {
		goto h
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	aT = *(*float64)(unsafe.Add(a, uint32(l5)))
	D = aT
	q = K
i:
	r = 2
	Fn9120(m, b+512, r)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(b)+512))
	e = h + base.I32_trunc_sat_f64_u(aU)
	L = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4685220531459325952
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	if s != 0 {
		goto j
	}
	N = Fn10115(m, 732432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(N)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ak
	Fn9394(m, b+416, b+296, 2487120, b+280)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
k:
	aV = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aV
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	v = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	al = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	Fn9870(m, b+480, b+264, b+248, b+232)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	Fn9876(m, b+416, b+216, b+200, b+184, b+168)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+424))
	g = *(*float64)(unsafe.Add(a, uint32(b)+416))
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	f = b + 352
	j = b + 152
	R = m.G0
	d = R - 48
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t == 6 {
		goto l
	}
	if t != 33 {
		goto m
	}
	aw = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ax
	Fn8721(m, d+32, d+16)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = az
	Fn8779(m, f, d)
	a = m.M
d:
	m.G0 = d + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(x+-1) {
		goto n
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+352))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	p = 0
	n = Fn10106(m, p, 2)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	Fn10109(m, n, p, b+312)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+n))) = 1
	D = base.F64_convert_i32_u(n)
	q = 72
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(s)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*float64)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(aW))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[39]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(U)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+464, 4)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	Fn10157(m, b+448, b+120, 376, 5505936)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	Fn9306(m, b+416, b+104, b+88)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = w + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	z = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(z) {
		goto p
	}
	A = z
q:
	o = A
g:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	B = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn9895(m, b+432, b+72, b+56, b+40, 1, b+344)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto r
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2608
	return
n:
	if x == 0 {
		goto f
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	V = Fn10003(m, b+136)
	a = m.M
	if V == 0 {
		goto f
	}
	goto e
b:
	o = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
o:
	if base.F64_ge(g, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aI = Fn9997(m, g)
	a = m.M
	o = aI
	goto g
p:
	A = 9221120237041090560
	goto q
r:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto s
}
func Fn7467(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, aj, ak, t, u, v, w, g, e, al int32
	var h, n, am, x, y, z, A, an, ao, ap, aq, ar, as, B, C, D int32
	var E, i, f, at, j, o, au, F, G, H, I, av, aw int32
	var J, K, ax, ay, L, N, az, aA, O, P, Q, aB, aC, aD, aE, aF int64
	var k, aG, aH, aI, aJ, aK, R, S, aL, aM, T, U, V, aN, aO, aP int64
	var aQ, aR, l, aS, aT, aU, aV, aW, W int64
	var X, Y, aX, c, Z, p, aa, q, aY, aZ, d, ab, r, ac, s, a0 float64
	ad = m.G0
	b = ad - 2400
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto i
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9303(m, b+304, b+96, b+80, -1554927784)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(T) != 4 {
		goto j
	}
	U = -4589097651546357760
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9070(m, b+2384, 6, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	l = aP
	s = aZ
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = s
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto l
	}
	f = E
m:
	if f == 0 {
		j = E
		goto n
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i+f)+6)))
	j = at
n:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+j<<2&28)+uint32(_consts[61])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+f)+12))
	F = i + au
	G = o & 65535
	H = 3
	I = G << (uint(H) % 32)
	*(*float64)(unsafe.Add(a, uint32(F+I+o&65528)+8)) = s
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(H) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2400
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto o
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9303(m, b+304, b+208, b+192, -1554927784)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(O) != 4 {
		goto p
	}
	P = 4634204016564240384
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn9070(m, b+2384, 7, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	k = aD
	q = aX
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = q
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto r
	}
	e = w
s:
	if e == 0 {
		h = w
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g+e)+6)))
	h = al
t:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+h<<2&28)+uint32(_consts[62])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+e)+12))
	x = g + am
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(z) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
	goto b
h:
	if K == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	ag = Fn10003(m, b+224)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if O == 1 {
		t = b + 304
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn9067(m, b+2384, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = b + 2384
u:
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
w:
	k = 1
	q = base.F64_convert_i32_s(v | 64)
	goto q
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto x
	}
	Z = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	aa = p
z:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
x:
	v = u
	goto w
y:
	aa = base.F64_add(p, Z)
	goto z
r:
	e = base.I32_trunc_sat_f64_u(aY)
	goto s
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9166(m, b+2384, b+128, 46304, b+112, 2999472, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	if T == 1 {
		B = b + 304
		goto A
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn9067(m, b+2384, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = b + 2384
A:
	d = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	l = 1
	s = base.F64_convert_i32_s(D & -65)
	goto k
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		C = 0
		goto D
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ab)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto E
	}
	ac = r
F:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
D:
	D = C
	goto C
E:
	ac = base.F64_add(r, ab)
	goto F
l:
	f = base.I32_trunc_sat_f64_u(a0)
	goto m
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+2384, b+16, 46304, b, 2999544, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7580(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, aj, ak, t, u, v, w, g, e, al int32
	var h, n, am, x, y, z, A, an, ao, ap, aq, ar, as, B, C, D int32
	var E, i, f, at, j, o, au, F, G, H, I, av, aw int32
	var J, K, ax, ay, L, N, az, aA, O, P, Q, aB, aC, aD, aE, aF int64
	var k, aG, aH, aI, aJ, aK, R, S, aL, aM, T, U, V, aN, aO, aP int64
	var aQ, aR, l, aS, aT, aU, aV, aW, W int64
	var X, Y, aX, c, Z, p, aa, q, aY, aZ, d, ab, r, ac, s, a0 float64
	ad = m.G0
	b = ad - 2400
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto i
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9303(m, b+304, b+96, b+80, -1554927784)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(T) != 4 {
		goto j
	}
	U = -4593530882429550592
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9070(m, b+2384, 6, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	l = aP
	s = aZ
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = s
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto l
	}
	f = E
m:
	if f == 0 {
		j = E
		goto n
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i+f)+6)))
	j = at
n:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+j<<2&28)+uint32(_consts[63])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+f)+12))
	F = i + au
	G = o & 65535
	H = 3
	I = G << (uint(H) % 32)
	*(*float64)(unsafe.Add(a, uint32(F+I+o&65528)+8)) = s
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(H) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2400
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto o
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9303(m, b+304, b+208, b+192, -1554927784)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(O) != 4 {
		goto p
	}
	P = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn9070(m, b+2384, 7, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	k = aD
	q = aX
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = q
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto r
	}
	e = w
s:
	if e == 0 {
		h = w
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g+e)+6)))
	h = al
t:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+h<<2&28)+uint32(_consts[64])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+e)+12))
	x = g + am
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(z) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
	goto b
h:
	if K == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	ag = Fn10003(m, b+224)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if O == 1 {
		t = b + 304
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn9067(m, b+2384, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = b + 2384
u:
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
w:
	k = 1
	q = base.F64_convert_i32_s(v | 32)
	goto q
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto x
	}
	Z = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	aa = p
z:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
x:
	v = u
	goto w
y:
	aa = base.F64_add(p, Z)
	goto z
r:
	e = base.I32_trunc_sat_f64_u(aY)
	goto s
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9166(m, b+2384, b+128, 46304, b+112, 2999256, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	if T == 1 {
		B = b + 304
		goto A
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn9067(m, b+2384, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = b + 2384
A:
	d = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	l = 1
	s = base.F64_convert_i32_s(D & -33)
	goto k
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		C = 0
		goto D
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ab)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto E
	}
	ac = r
F:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
D:
	D = C
	goto C
E:
	ac = base.F64_add(r, ab)
	goto F
l:
	f = base.I32_trunc_sat_f64_u(a0)
	goto m
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+2384, b+16, 46304, b, 2999328, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, b, I, J, K, L, j, N, O, k, P, e, f, Q, R, S int32
	var T, U, V, W, d, l, X, Y, Z int32
	var c, aa, n, o, ab, ac, p, ad, ae, q, af, g, ag, ah, ai, aj int64
	var r, ak, al, s, am, h, t, u, an, ao, ap, aq, v, ar, as, w int64
	var x, at, au, y, av, z, A, i, aw, ax, ay, az, aA, aB, aC, aD int64
	var B, C, aE, D, E, aF, F, G, aG float64
	H = m.G0
	b = H - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+576)) < 131073 {
		goto f
	}
	Fn8678(m, b+576)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	K = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if K != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l5))) = 4607182418800017408
g:
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aa&4294967167 == 67 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto i
	}
	n = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	Fn10004(m, l0, b+336, b+320)
	a = m.M
c:
	m.G0 = b + 2624
	return
a:
	return
h:
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(p+-1) {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*float64)(unsafe.Add(a, uint32(l5)))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		d = j
		goto b
	}
	e = j
k:
	f = e + l1
	aE = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aE
	q = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	af = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	Fn10157(m, b+544, b+288, 123464, 2694552)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	ag = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	Fn9870(m, b+464, b+272, b+256, b+240)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(r+-1) {
		goto l
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+464))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) != 1 {
		goto d
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto m
	}
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
b:
	l = d + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	aG = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	av = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn10157(m, b+368, b+80, 112680, 2694696)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = A
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	Fn9870(m, b+528, b+64, b+48, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto n
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
j:
	if p == 0 {
		N = *(*int32)(unsafe.Add(a, _consts[1]))
		d = N
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	O = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	P = Fn10003(m, b+304)
	a = m.M
	if P == O {
		d = k
		goto b
	}
	e = k
	goto k
d:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	aF = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aF
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	Fn10157(m, b+496, b+208, 123592, 2694624)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	t = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = t
	u = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	an = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	Fn9876(m, b+432, b+192, b+176, b+160, b+144)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(v+-1) {
		goto o
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+432))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		d = e
		goto b
	}
	goto e
l:
	if r == 0 {
		goto d
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	S = Fn10003(m, b+224)
	a = m.M
	if S != 0 {
		goto e
	}
	goto d
o:
	if v == 0 {
		d = e
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	V = Fn10003(m, b+128)
	a = m.M
	if V == 0 {
		d = e
		goto b
	}
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
n:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto c
}
func Fn7716(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, aj, ak, t, u, v, w, g, e, al int32
	var h, n, am, x, y, z, A, an, ao, ap, aq, ar, as, B, C, D int32
	var E, i, f, at, j, o, au, F, G, H, I, av, aw int32
	var J, K, ax, ay, L, N, az, aA, O, P, Q, aB, aC, aD, aE, aF int64
	var k, aG, aH, aI, aJ, aK, R, S, aL, aM, T, U, V, aN, aO, aP int64
	var aQ, aR, l, aS, aT, aU, aV, aW, W int64
	var X, Y, aX, c, Z, p, aa, q, aY, aZ, d, ab, r, ac, s, a0 float64
	ad = m.G0
	b = ad - 2400
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto i
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9303(m, b+304, b+96, b+80, -1554927784)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(T) != 4 {
		goto j
	}
	U = -4575648425315401728
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9070(m, b+2384, 6, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	l = aP
	s = aZ
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = s
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto l
	}
	f = E
m:
	if f == 0 {
		j = E
		goto n
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i+f)+6)))
	j = at
n:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+j<<2&28)+uint32(_consts[65])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+f)+12))
	F = i + au
	G = o & 65535
	H = 3
	I = G << (uint(H) % 32)
	*(*float64)(unsafe.Add(a, uint32(F+I+o&65528)+8)) = s
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(H) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2400
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto o
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9303(m, b+304, b+208, b+192, -1554927784)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(O) != 4 {
		goto p
	}
	P = 4647714815446351872
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn9070(m, b+2384, 7, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	k = aD
	q = aX
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = q
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto r
	}
	e = w
s:
	if e == 0 {
		h = w
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g+e)+6)))
	h = al
t:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+h<<2&28)+uint32(_consts[66])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+e)+12))
	x = g + am
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(z) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
	goto b
h:
	if K == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	ag = Fn10003(m, b+224)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if O == 1 {
		t = b + 304
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn9067(m, b+2384, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = b + 2384
u:
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
w:
	k = 1
	q = base.F64_convert_i32_s(v | 512)
	goto q
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto x
	}
	Z = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	aa = p
z:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
x:
	v = u
	goto w
y:
	aa = base.F64_add(p, Z)
	goto z
r:
	e = base.I32_trunc_sat_f64_u(aY)
	goto s
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9166(m, b+2384, b+128, 46304, b+112, 3000120, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	if T == 1 {
		B = b + 304
		goto A
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn9067(m, b+2384, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = b + 2384
A:
	d = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	l = 1
	s = base.F64_convert_i32_s(D & -513)
	goto k
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		C = 0
		goto D
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ab)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto E
	}
	ac = r
F:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
D:
	D = C
	goto C
E:
	ac = base.F64_add(r, ab)
	goto F
l:
	f = base.I32_trunc_sat_f64_u(a0)
	goto m
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+2384, b+16, 46304, b, 3000192, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, n, d, e, I, f, i, J, o, p, q, K, L int32
	var r, g, N, h, j, O, s, t, u, P, Q, v, R, S, T, U int32
	var V, W, X int32
	var c, Y, Z, aa, ab, ac, ad, k, l, w, x, ae, af, ag, ah, ai int64
	var aj, y, z, ak, al, A, am, an, B, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, C int64
	var aS, aT, aU, aV, aW, D, E float64
	F = m.G0
	b = F - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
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
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*float64)(unsafe.Add(a, uint32(l3)))
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aa == 7 {
		goto h
	}
	e = n
i:
	if e == 0 {
		f = n
		goto j
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = I
j:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[67])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	o = d + J
	p = i & 65535
	q = p << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ab
	aT = *(*float64)(unsafe.Add(a, uint32(o+q+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aT
k:
	k = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	w = 4683276320023511040
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	Fn9870(m, b+384, b+320, b+304, b+288)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	aU = *(*float64)(unsafe.Add(a, uint32(l3)))
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ag == 7 {
		goto l
	}
	g = r
m:
	if g == 0 {
		h = r
		goto n
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = N
n:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[68])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	s = d + O
	t = j & 65535
	u = t << 3
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	aV = *(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aV
o:
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	Fn9881(m, b+384, b+256, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = d + l1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(v)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	aW = *(*float64)(unsafe.Add(a, uint32(v)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aW
	if A != 6 {
		goto p
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	Fn8778(m, b+352, b+144)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(B+-1) {
		goto q
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+352))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn9870(m, b+432, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto r
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
s:
	m.G0 = b + 2544
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aS)
	goto i
c:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad
	Fn9162(m, b+384, b+336, 444072, 3924744)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
l:
	g = base.I32_trunc_sat_f64_u(aU)
	goto m
d:
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aj
	Fn9162(m, b+384, b+272, 444040, 3924816)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto o
p:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	Fn10157(m, b+400, b+224, 96720, 6223992)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	Fn9876(m, b+448, b+208, b+192, b+176, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto g
e:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	Fn10157(m, b+416, b+112, 96720, 3924888)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	Fn9876(m, b+432, b+96, b+80, b+64, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto g
q:
	if B == 0 {
		goto f
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	R = Fn10003(m, b+128)
	a = m.M
	if R == 0 {
		goto f
	}
	goto e
r:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto s
}
func Fn8171(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, aj, ak, t, u, v, w, g, e, al int32
	var h, n, am, x, y, z, A, an, ao, ap, aq, ar, as, B, C, D int32
	var E, i, f, at, j, o, au, F, G, H, I, av, aw int32
	var J, K, ax, ay, L, N, az, aA, O, P, Q, aB, aC, aD, aE, aF int64
	var k, aG, aH, aI, aJ, aK, R, S, aL, aM, T, U, V, aN, aO, aP int64
	var aQ, aR, l, aS, aT, aU, aV, aW, W int64
	var X, Y, aX, c, Z, p, aa, q, aY, aZ, d, ab, r, ac, s, a0 float64
	ad = m.G0
	b = ad - 2400
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto i
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9303(m, b+304, b+96, b+80, -1554927784)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(T) != 4 {
		goto j
	}
	U = -4557642273143128064
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9070(m, b+2384, 6, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	l = aP
	s = aZ
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = s
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto l
	}
	f = E
m:
	if f == 0 {
		j = E
		goto n
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i+f)+6)))
	j = at
n:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+j<<2&28)+uint32(_consts[69])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+f)+12))
	F = i + au
	G = o & 65535
	H = 3
	I = G << (uint(H) % 32)
	*(*float64)(unsafe.Add(a, uint32(F+I+o&65528)+8)) = s
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(H) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2400
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto o
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9303(m, b+304, b+208, b+192, -1554927784)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(O) != 4 {
		goto p
	}
	P = 4665729213955833856
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn9070(m, b+2384, 7, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	k = aD
	q = aX
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = q
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto r
	}
	e = w
s:
	if e == 0 {
		h = w
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g+e)+6)))
	h = al
t:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+h<<2&28)+uint32(_consts[70])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+e)+12))
	x = g + am
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(z) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
	goto b
h:
	if K == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	ag = Fn10003(m, b+224)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if O == 1 {
		t = b + 304
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn9067(m, b+2384, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = b + 2384
u:
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
w:
	k = 1
	q = base.F64_convert_i32_s(v | 8192)
	goto q
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto x
	}
	Z = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	aa = p
z:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
x:
	v = u
	goto w
y:
	aa = base.F64_add(p, Z)
	goto z
r:
	e = base.I32_trunc_sat_f64_u(aY)
	goto s
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9166(m, b+2384, b+128, 46304, b+112, 3000984, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	if T == 1 {
		B = b + 304
		goto A
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn9067(m, b+2384, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = b + 2384
A:
	d = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	l = 1
	s = base.F64_convert_i32_s(D & -8193)
	goto k
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		C = 0
		goto D
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ab)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto E
	}
	ac = r
F:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
D:
	D = C
	goto C
E:
	ac = base.F64_add(r, ab)
	goto F
l:
	f = base.I32_trunc_sat_f64_u(a0)
	goto m
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+2384, b+16, 46304, b, 3001056, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8228(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, aj, ak, t, u, v, w, g, e, al int32
	var h, n, am, x, y, z, A, an, ao, ap, aq, ar, as, B, C, D int32
	var E, i, f, at, j, o, au, F, G, H, I, av, aw int32
	var J, K, ax, ay, L, N, az, aA, O, P, Q, aB, aC, aD, aE, aF int64
	var k, aG, aH, aI, aJ, aK, R, S, aL, aM, T, U, V, aN, aO, aP int64
	var aQ, aR, l, aS, aT, aU, aV, aW, W int64
	var X, Y, aX, c, Z, p, aa, q, aY, aZ, d, ab, r, ac, s, a0 float64
	ad = m.G0
	b = ad - 2400
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(K+-1) {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto i
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9303(m, b+304, b+96, b+80, -1554927784)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(T) != 4 {
		goto j
	}
	U = -4562145323014684672
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9070(m, b+2384, 6, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	l = aP
	s = aZ
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = s
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto l
	}
	f = E
m:
	if f == 0 {
		j = E
		goto n
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i+f)+6)))
	j = at
n:
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+j<<2&28)+uint32(_consts[71])))
	if int32(uint32(o)>>16) != j {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+f)+12))
	F = i + au
	G = o & 65535
	H = 3
	I = G << (uint(H) % 32)
	*(*float64)(unsafe.Add(a, uint32(F+I+o&65528)+8)) = s
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(H) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2400
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto o
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn9303(m, b+304, b+208, b+192, -1554927784)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(O) != 4 {
		goto p
	}
	P = 4661225614328463360
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn9070(m, b+2384, 7, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	k = aD
	q = aX
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = q
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto r
	}
	e = w
s:
	if e == 0 {
		h = w
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g+e)+6)))
	h = al
t:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+h<<2&28)+uint32(_consts[72])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+e)+12))
	x = g + am
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < uint32(z) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
	goto b
h:
	if K == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	ag = Fn10003(m, b+224)
	a = m.M
	if ag == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if O == 1 {
		t = b + 304
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn9067(m, b+2384, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = b + 2384
u:
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
w:
	k = 1
	q = base.F64_convert_i32_s(v | 4096)
	goto q
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto x
	}
	Z = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto y
	}
	aa = p
z:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
x:
	v = u
	goto w
y:
	aa = base.F64_add(p, Z)
	goto z
r:
	e = base.I32_trunc_sat_f64_u(aY)
	goto s
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn9166(m, b+2384, b+128, 46304, b+112, 3000768, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	if T == 1 {
		B = b + 304
		goto A
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn9067(m, b+2384, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = b + 2384
A:
	d = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	l = 1
	s = base.F64_convert_i32_s(D & -4097)
	goto k
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		C = 0
		goto D
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ab)), d)
	if base.F64_lt(r, float64(0)) != 0 {
		goto E
	}
	ac = r
F:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
D:
	D = C
	goto C
E:
	ac = base.F64_add(r, ab)
	goto F
l:
	f = base.I32_trunc_sat_f64_u(a0)
	goto m
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9166(m, b+2384, b+16, 46304, b, 3000840, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, B, C, d, g, D, E, F, G, H, I, J, K, k, e int32
	var L, f, h, N, l, n, o, O, P, p, Q, R, S, T, U, V int32
	var c, q, W, X, Y, r, s, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, i, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var t, u, v, ax, ay, az, w, x, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, y int64
	var aO, j, z, aP, aQ, aR float64
	A = m.G0
	b = A - 2624
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+560)) < 131073 {
		goto c
	}
	Fn8678(m, b+560)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	g = d + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	aO = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = q
	W = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	Fn10157(m, b+528, b+352, 376, 3209424)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	Fn8763(m, b+400, b+336)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	s = 4688564421197299712
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	Fn9218(m, b+512, b+320, b+304, b+288)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	Fn9870(m, b+2608, b+272, b+256, b+240)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	Fn10157(m, b+2608, b+224, 139328, 3209496)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = j
	if 1 < uint64(i+-1) {
		goto g
	}
	z = float64(0)
	if base.F64_gt(j, z)|base.F64_lt(j, z) == 1 {
		goto d
	}
b:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2624
	return
a:
	return
d:
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	Fn10157(m, b+544, b+192, 148536, 3209568)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	K = Fn10129(m, b+176, 3152, 5)
	a = m.M
	if K != 0 {
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = as
	k = 0
	aP = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if at == 7 {
		goto h
	}
	e = k
i:
	if e == 0 {
		f = k
		goto j
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = L
j:
	if f == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[73])))
	if int32(uint32(h)>>16) != f {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	l = d + N
	n = h & 65535
	o = n << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = au
	aQ = *(*float64)(unsafe.Add(a, uint32(l+o+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = aQ
f:
	t = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	p = d + P
	aR = *(*float64)(unsafe.Add(a, uint32(p)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aR
	v = int64(*(*uint8)(unsafe.Add(a, uint32(p)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	ax = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	Fn10157(m, b+480, b+144, 275416, 3209712)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	Fn10157(m, b+464, b+128, 146936, 3209784)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	Fn9878(m, b+448, b+112, b+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	Fn10157(m, b+432, b+80, 128032, 3209856)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	Fn10157(m, b+416, b+64, 128016, 3209928)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	Fn9876(m, b+2608, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
g:
	if i == 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	I = Fn10003(m, b+208)
	a = m.M
	if I == 0 {
		goto b
	}
	goto d
h:
	e = base.I32_trunc_sat_f64_u(aP)
	goto i
e:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	Fn9162(m, b+2608, b+160, 245448, 3209640)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn8716(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var av, aw, b, c, F, G, s, g, H, ax, I, ay, J, az, K, t int32
	var h, aA, aB, aC, aD, i, e, j, L, u, N, O, k, v, aE, P int32
	var Q, R, S, w, T, x, aF, y, U, z, V, W, X, l, A, aG int32
	var Y, Z, aa, ab, ac, B, ad, aH, C, ae, D, af, aI, aJ int32
	var f, aK, aL, aM, aN, n, ag, aO, aP, aQ, o, ah, aR, aS, aT int64
	var p, ai, aj, ak, al, am, q, an, aU, ao, ap, d, aq, ar, as, at float64
	var E, r, aV, au float64
	_, _ = aH, aJ
	av = 0
	aw = m.G0
	b = aw - 224
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	G = 195
	s = Fn10049(m, F, G)
	a = m.M
	g = c + s
	H = 3
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	ai = float64(8.64e+07)
	aj = base.F64_add(base.F64_floor(base.F64_div(p, ai)), float64(4))
	ak = float64(7)
	al = float64(3)
	am = base.F64_add(base.F64_mul(base.F64_sub(aj, base.F64_mul(base.F64_floor(base.F64_div(aj, ak)), ak)), al), float64(59024))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(am))+4)))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(ax)
	I = 5
	q = float64(1)
	an = base.F64_add(am, q)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(an))+4)))
	*(*uint8)(unsafe.Add(a, uint32(g+I))) = uint8(ay)
	J = 6
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(base.F64_add(an, q)))+4)))
	*(*uint8)(unsafe.Add(a, uint32(g+J))) = uint8(az)
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	K = b + 208
	Fn9636(m, K, b+112)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(b)+208))
	t = Fn10049(m, F, G)
	a = m.M
	h = c + t
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	ao = base.F64_add(base.F64_mul(aU, al), float64(59056))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ao))+4)))
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(aA)
	ap = base.F64_add(ao, q)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ap))+4)))
	*(*uint8)(unsafe.Add(a, uint32(h+I))) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(base.F64_add(ap, q)))+4)))
	*(*uint8)(unsafe.Add(a, uint32(h+J))) = uint8(aC)
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	Fn9633(m, K, b+96)
	a = m.M
	d = base.F64_add(base.F64_floor(base.F64_div(p, float64(3.1556952e+10))), float64(1970))
	aq = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(d, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(d, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(d, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(d, float64(-1901)), float64(100))))), ai)
	if base.F64_gt(aq, p) == av {
		goto c
	}
	r = base.F64_add(d, float64(-1))
a:
	aV = *(*float64)(unsafe.Add(a, uint32(b)+208))
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	i = Fn10049(m, aD, 195)
	a = m.M
	e = c + i
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	au = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = au
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j < 1 {
		goto d
	}
	L = 2147483647
	if uint32(s) < uint32(L) {
		goto e
	}
	u = L
f:
	N = 2147483647
	if uint32(i) < uint32(N) {
		goto g
	}
	O = N
h:
	k = O
	v = u
i:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+v))))
	*(*uint8)(unsafe.Add(a, uint32(c+k)+4)) = uint8(aE)
	P = k + 1
	if P < k {
		goto j
	}
	Q = P
k:
	R = v + 1
	if R < j+u {
		k = Q
		v = R
		goto i
	}
d:
	S = 0
	if S < j {
		goto l
	}
	w = S
m:
	T = 1
	x = w + T
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	aF = 32
	*(*uint8)(unsafe.Add(a, uint32(e+w)+4)) = uint8(aF)
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if y < T {
		goto n
	}
	U = 2147483647
	if uint32(t) < uint32(U) {
		goto o
	}
	z = U
p:
	V = x + i
	W = 2147483647
	if uint32(V) < uint32(W) {
		goto q
	}
	X = W
r:
	l = X
	A = z
s:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+A))))
	*(*uint8)(unsafe.Add(a, uint32(c+l)+4)) = uint8(aG)
	Y = l + 1
	if Y < l {
		goto t
	}
	Z = Y
u:
	aa = A + 1
	if aa < y+z {
		l = Z
		A = aa
		goto s
	}
n:
	ab = y + x
	ac = 0
	if ac < ab {
		goto v
	}
	B = ac
w:
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	ad = 32
	*(*uint8)(unsafe.Add(a, uint32(e+B)+4)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aV
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	ag = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	aO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	aH = Fn9089(m, b+80, b+64, b+48)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(e+C)+4)) = uint8(ad)
	ae = -1
	if ae < C {
		goto x
	}
	D = ae
y:
	af = D + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if base.F64_lt(r, float64(0)) == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 2
	aI = 45
	*(*uint8)(unsafe.Add(a, uint32(e+af)+4)) = uint8(aI)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_abs(r)
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	ah = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	aR = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	aT = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aJ = Fn9089(m, b+32, b+16, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = au
	m.G0 = b + 224
	return
c:
	ar = float64(366)
	as = float64(400)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, as)), as)), float64(0)) != 0 {
		E = ar
		goto b
	}
	at = float64(100)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, at)), at)), float64(0)) != 0 {
		goto A
	}
	if base.F64_eq(base.F64_add(d, base.F64_mul(base.F64_floor(base.F64_mul(d, float64(0.25))), float64(-4))), float64(0)) != 0 {
		E = ar
		goto b
	}
A:
	E = float64(365)
b:
	if base.F64_le(base.F64_add(base.F64_mul(E, float64(8.64e+07)), aq), p) == 0 {
		r = d
		goto a
	}
	r = base.F64_add(d, float64(1))
	goto a
e:
	u = s
	goto f
g:
	O = i
	goto h
j:
	Q = 2147483647
	goto k
l:
	w = j
	goto m
o:
	z = t
	goto p
q:
	X = V
	goto r
t:
	Z = 2147483647
	goto u
v:
	B = ab
	goto w
x:
	D = C
	goto y
}
func Fn8844(m *base.Module) int32 {
	a := m.M
	var bj, bk, b, ae, af, d, ag, bl, bm, k, e, ah, ai, L, bn, aj int32
	var l, ak, al, bo, bp, bq, am, an, ao, n, br, c, ap, bs, o, bt int32
	var y, bu, bv, aq, ar, N, bw, as, z, bx, by, bz, at, bA, bB, bC int32
	var au, bD, av, g, A, O, P, Q, aw, ax, bE, bF, R, bG, bH, bI int32
	var p, h, ay, az, S, bJ, aA, q, aB, aC, bK, bL, bM, aD, aE, aF int32
	var r, aG, aH, B, bN, bO, bP, aI, bQ, C, aJ, bR, aK, bS, bT, aL int32
	var bU, bV, aM, D, T, bW, bX, bY, bZ, s, f, aN, aO, U, b0, aP int32
	var t, aQ, aR, b1, b2, b3, aS, aT, aU, u, b4, aV, b5, V, b6, aW int32
	var b7, b8, aX, aY, W, b9, aZ, E, ca, cb, cc, a0, cd, a1, F, ce int32
	var cf, cg, a2, ch, ci, a3, i, G, X, Y, Z, a4, a5, cj, ck, aa int32
	var a6, a7, a8 int32
	var H, I, cl, cm, cn, a9, co, ba, cp, cq, cr, cs, ct, cu int64
	var cv, cw, v, ab, bb, bc, cx, bd, cy, J, cz, w, ac, be, bf, cA float64
	var cB, cC, bg, j, cD, x, ad, bh, bi, cE, cF, cG, cH, K float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bo, bp, br, bt, bz, bK, bL, bP, bR, b1, b2, b4, b6, cc, cg
	bj = 0
	bk = m.G0
	b = bk - 192
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, _consts[76]))
	af = 1
	*(*int32)(unsafe.Add(a, _consts[76])) = ae + af
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 72
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	cv = *(*float64)(unsafe.Add(a, _consts[77]))
	d = base.I32_trunc_sat_f64_u(cv)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(ae)
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	cl = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	ag = b + 176
	Fn10120(m, ag, d, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn10120(m, ag, d, b+64)
	a = m.M
	bl = 9
	bm = m.G0
	k = bm - 16
	m.G0 = k
	e = *(*int32)(unsafe.Add(a, _consts[78]))
	ah = e + af
	ai = ah * 24
	L = *(*int32)(unsafe.Add(a, _consts[79]))
	if L < ai {
		goto r
	}
	cw = *(*float64)(unsafe.Add(a, _consts[80]))
	bc = cw
s:
	bp = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = ah
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	am = e*24 + base.I32_trunc_sat_f64_u(bc)
	an = 2147483647
	if uint32(am) < uint32(an) {
		goto t
	}
	ao = an
u:
	n = bq + ao
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bl)
	m.G0 = k + 16
	br = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*int32)(unsafe.Add(a, _consts[81]))
	bs = *(*int32)(unsafe.Add(a, _consts[82]))
	if bs <= ap {
		goto c
	}
	o = ap
v:
	bt = 0
	cx = *(*float64)(unsafe.Add(a, _consts[83]))
	y = c + base.I32_trunc_sat_f64_u(cx)
	bd = *(*float64)(unsafe.Add(a, _consts[84]))
	if base.F64_eq(bd, float64(0)) != 0 {
		goto w
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(y+o<<1)+4)))
	aq = bu
x:
	ar = aq & 65535
	if ar == 41 {
		goto d
	}
	if ar == 124 {
		goto d
	}
	N = Fn9280(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cy = *(*float64)(unsafe.Add(a, _consts[80]))
	as = base.I32_trunc_sat_f64_u(cy)
	z = c + e*24 + as
	bx = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bx != -1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = N
z:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = N
	bz = 0
	at = *(*int32)(unsafe.Add(a, _consts[81]))
	bA = *(*int32)(unsafe.Add(a, _consts[82]))
	if at < bA {
		o = at
		goto v
	}
c:
	bD = *(*int32)(unsafe.Add(a, uint32(c+d)))
	J = base.F64_add(base.F64_convert_i32_u(bD), float64(-2))
	if base.F64_gt(J, float64(-1)) == 0 {
		goto e
	}
	if base.F64_lt(J, float64(4.294967296e+09)) == 0 {
		goto e
	}
	g = base.I32_trunc_sat_f64_u(J)
A:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	O = A + d
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(P) <= uint32(g) {
		R = A
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(Q) <= uint32(g) {
		R = A
		goto f
	}
	if uint32(P) < uint32(Q) {
		goto B
	}
	aw = Q
C:
	ax = (aw - g) << 3
	if ax == 0 {
		goto D
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	base.MemoryFill(m, A+bE+g<<3, int32(0), ax)
D:
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	R = bF
f:
	*(*int32)(unsafe.Add(a, uint32(R+d))) = g
	a8 = e
E:
	m.G0 = b + 192
	return a8
r:
	if L != 0 {
		goto F
	}
	v = float64(8192)
G:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto g
	}
	aj = base.I32_trunc_sat_f64_s(v)
H:
	l = aj
I:
	if l < ai {
		l = l << 1
		goto I
	}
	Fn8829(m, k, l)
	a = m.M
	cm = *(*int64)(unsafe.Add(a, uint32(k)+8))
	ab = *(*float64)(unsafe.Add(a, uint32(k)))
	bb = *(*float64)(unsafe.Add(a, _consts[80]))
	if base.F64_eq(bb, float64(0)) != 0 {
		goto h
	}
	ak = e * 24
	if ak == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, al+base.I32_trunc_sat_f64_u(ab), al+base.I32_trunc_sat_f64_u(bb), ak)
h:
	*(*int64)(unsafe.Add(a, _consts[85])) = cm
	bo = 0
	*(*float64)(unsafe.Add(a, _consts[80])) = ab
	*(*int32)(unsafe.Add(a, _consts[79])) = l
	bc = ab
	goto s
g:
	bn = Fn10005(m, v)
	a = m.M
	aj = bn
	goto H
F:
	v = base.F64_convert_i32_s(L)
	goto G
t:
	ao = am
	goto u
J:
	bG = 8
	bH = 0
	bI = m.G0
	p = bI - 16
	m.G0 = p
	h = *(*int32)(unsafe.Add(a, _consts[78]))
	ay = h + 1
	az = ay * 24
	S = *(*int32)(unsafe.Add(a, _consts[79]))
	if S < az {
		goto K
	}
	cz = *(*float64)(unsafe.Add(a, _consts[80]))
	bf = cz
L:
	bL = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = ay
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = h*24 + base.I32_trunc_sat_f64_u(bf)
	aE = 2147483647
	if uint32(aD) < uint32(aE) {
		goto M
	}
	aF = aE
N:
	r = bM + aF
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(bH)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bG)
	m.G0 = p + 16
	aG = c + h*24
	cA = *(*float64)(unsafe.Add(a, _consts[80]))
	aH = base.I32_trunc_sat_f64_u(cA)
	B = aG + aH
	bN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bN != -1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = e
P:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = e
	bP = 0
	aI = *(*int32)(unsafe.Add(a, _consts[81]))
	bQ = *(*int32)(unsafe.Add(a, _consts[82]))
	if bQ <= aI {
		goto i
	}
	C = aI
	aJ = 0
Q:
	bR = 0
	cB = *(*float64)(unsafe.Add(a, _consts[83]))
	aK = c + base.I32_trunc_sat_f64_u(cB)
	cC = *(*float64)(unsafe.Add(a, _consts[84]))
	if base.F64_eq(cC, float64(0)) != 0 {
		goto R
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(aK+C<<1)+4)))
	aL = bS
S:
	if aL != 124 {
		goto i
	}
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = C + 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	bV = *(*int32)(unsafe.Add(a, uint32(c+d)))
	bg = float64(-1)
	j = base.F64_add(base.F64_convert_i32_u(bV), bg)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = j
	if base.F64_gt(j, bg) == bU {
		goto j
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto j
	}
	D = base.I32_trunc_sat_f64_u(j)
T:
	T = aJ + 1
	if 2147483646 < uint32(D) {
		goto k
	}
	if base.F64_ne(j, base.F64_convert_i32_u(D)) != 0 {
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(T)
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	co = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = co
	Fn10112(m, d, D, b)
	a = m.M
U:
	bX = 9
	bY = 0
	bZ = m.G0
	s = bZ - 16
	m.G0 = s
	f = *(*int32)(unsafe.Add(a, _consts[78]))
	aN = f + 1
	aO = aN * 24
	U = *(*int32)(unsafe.Add(a, _consts[79]))
	if U < aO {
		goto V
	}
	cD = *(*float64)(unsafe.Add(a, _consts[80]))
	bi = cD
W:
	b2 = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = aN
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = f*24 + base.I32_trunc_sat_f64_u(bi)
	aT = 2147483647
	if uint32(aS) < uint32(aT) {
		goto X
	}
	aU = aT
Y:
	u = b3 + aU
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(bY)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bX)
	m.G0 = s + 16
	b4 = 0
	aV = *(*int32)(unsafe.Add(a, _consts[81]))
	b5 = *(*int32)(unsafe.Add(a, _consts[82]))
	if b5 <= aV {
		goto b
	}
	V = aV
Z:
	b6 = 0
	cE = *(*float64)(unsafe.Add(a, _consts[83]))
	aW = c + base.I32_trunc_sat_f64_u(cE)
	cF = *(*float64)(unsafe.Add(a, _consts[84]))
	if base.F64_eq(cF, float64(0)) != 0 {
		goto aa
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aW+V<<1)+4)))
	aX = b7
ab:
	aY = aX & 65535
	if aY == 41 {
		goto b
	}
	if aY == 124 {
		goto b
	}
	W = Fn9280(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	cG = *(*float64)(unsafe.Add(a, _consts[80]))
	aZ = base.I32_trunc_sat_f64_u(cG)
	E = c + f*24 + aZ
	ca = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ca != -1 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = W
ad:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = W
	cc = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[81]))
	cd = *(*int32)(unsafe.Add(a, _consts[82]))
	if a0 < cd {
		V = a0
		goto Z
	}
b:
	cH = *(*float64)(unsafe.Add(a, _consts[80]))
	a1 = base.I32_trunc_sat_f64_u(cH)
	F = aG + a1
	ce = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if ce != -1 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = f
af:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = f
	cg = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[81]))
	ch = *(*int32)(unsafe.Add(a, _consts[82]))
	if a2 < ch {
		C = a2
		aJ = T
		goto Q
	}
i:
	ci = *(*int32)(unsafe.Add(a, uint32(c+d)))
	K = base.F64_add(base.F64_convert_i32_u(ci), float64(-2))
	if base.F64_gt(K, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(K, float64(4.294967296e+09)) == 0 {
		goto l
	}
	i = base.I32_trunc_sat_f64_u(K)
ag:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	X = G + d
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(Y) <= uint32(i) {
		aa = G
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(Z) <= uint32(i) {
		aa = G
		goto m
	}
	if uint32(Y) < uint32(Z) {
		goto ah
	}
	a4 = Z
ai:
	a5 = (a4 - i) << 3
	if a5 == 0 {
		goto aj
	}
	cj = *(*int32)(unsafe.Add(a, uint32(X)+4))
	base.MemoryFill(m, G+cj+i<<3, int32(0), a5)
aj:
	ck = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = ck
m:
	*(*int32)(unsafe.Add(a, uint32(aa+d))) = i
	a6 = Fn9264(m, h)
	a = m.M
	if a6 == -1 {
		goto ak
	}
	a7 = a6
al:
	a8 = a7
	goto E
am:
	if base.F64_eq(bd, float64(0)) != 0 {
		goto an
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(y+o<<1)+4)))
	au = bB
ao:
	if au == 124 {
		goto J
	}
	goto c
w:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(y+o)+4)))
	aq = bv
	goto x
d:
	goto am
a:
	return 0
y:
	by = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(c+by*24+as)+16)) = N
	goto z
an:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(y+o)+4)))
	au = bC
	goto ao
e:
	if base.F64_gt(J, float64(0)) != 0 {
		goto ap
	}
	av = 0
aq:
	g = av
	goto A
ap:
	av = -1
	goto aq
B:
	aw = P
	goto C
O:
	bO = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(c+bO*24+aH)+16)) = e
	goto P
K:
	if S != 0 {
		goto ar
	}
	w = float64(8192)
as:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aA = base.I32_trunc_sat_f64_s(w)
at:
	q = aA
au:
	if q < az {
		q = q << 1
		goto au
	}
	Fn8829(m, p, q)
	a = m.M
	cn = *(*int64)(unsafe.Add(a, uint32(p)+8))
	ac = *(*float64)(unsafe.Add(a, uint32(p)))
	be = *(*float64)(unsafe.Add(a, _consts[80]))
	if base.F64_eq(be, float64(0)) != 0 {
		goto o
	}
	aB = h * 24
	if aB == 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aC+base.I32_trunc_sat_f64_u(ac), aC+base.I32_trunc_sat_f64_u(be), aB)
o:
	*(*int64)(unsafe.Add(a, _consts[85])) = cn
	bK = 0
	*(*float64)(unsafe.Add(a, _consts[80])) = ac
	*(*int32)(unsafe.Add(a, _consts[79])) = q
	bf = ac
	goto L
n:
	bJ = Fn10005(m, w)
	a = m.M
	aA = bJ
	goto at
ar:
	w = base.F64_convert_i32_s(S)
	goto as
M:
	aF = aD
	goto N
R:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aK+C)+4)))
	aL = bT
	goto S
j:
	if base.F64_gt(j, float64(0)) != 0 {
		goto av
	}
	aM = 0
aw:
	D = aM
	goto T
av:
	aM = -1
	goto aw
k:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(T)
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	cp = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	ct = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ct
	Fn9292(m, b+176, b+48, b+32, b+16)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto U
V:
	if U != 0 {
		goto ax
	}
	x = float64(8192)
ay:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto p
	}
	aP = base.I32_trunc_sat_f64_s(x)
az:
	t = aP
aA:
	if t < aO {
		t = t << 1
		goto aA
	}
	Fn8829(m, s, t)
	a = m.M
	cu = *(*int64)(unsafe.Add(a, uint32(s)+8))
	ad = *(*float64)(unsafe.Add(a, uint32(s)))
	bh = *(*float64)(unsafe.Add(a, _consts[80]))
	if base.F64_eq(bh, float64(0)) != 0 {
		goto q
	}
	aQ = f * 24
	if aQ == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aR+base.I32_trunc_sat_f64_u(ad), aR+base.I32_trunc_sat_f64_u(bh), aQ)
q:
	*(*int64)(unsafe.Add(a, _consts[85])) = cu
	b1 = 0
	*(*float64)(unsafe.Add(a, _consts[80])) = ad
	*(*int32)(unsafe.Add(a, _consts[79])) = t
	bi = ad
	goto W
p:
	b0 = Fn10005(m, x)
	a = m.M
	aP = b0
	goto az
ax:
	x = base.F64_convert_i32_s(U)
	goto ay
X:
	aU = aS
	goto Y
aa:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aW+V)+4)))
	aX = b8
	goto ab
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(E)+20))
	*(*int32)(unsafe.Add(a, uint32(c+cb*24+aZ)+16)) = W
	goto ad
ae:
	cf = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(c+cf*24+a1)+16)) = f
	goto af
l:
	if base.F64_gt(K, float64(0)) != 0 {
		goto aB
	}
	a3 = 0
aC:
	i = a3
	goto ag
aB:
	a3 = -1
	goto aC
ah:
	a4 = Y
	goto ai
ak:
	a7 = h
	goto al
}
func Fn9017(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, c float64
	var i, b, j, h, k int32
	d = float64(0)
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	b = i + l1
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch j {
	case 0:
		c = d
		goto a
	case 1:
		e = d
		goto b
	case 2:
		goto c
	default:
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	c = base.F64_add(base.F64_convert_i32_u(l1), float64(2.251799813685248e+15))
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = base.F64_add(e, base.F64_convert_i32_u(k))
	if l2 != 0 {
		goto e
	}
	g = f
f:
	c = g
	goto a
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 524287 < uint32(h) {
		goto d
	}
	e = base.F64_mul(base.F64_convert_i32_u(h), float64(4.294967296e+09))
	goto b
e:
	g = base.F64_neg(f)
	goto f
}
func Fn9203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, aF, Z, aG, b7, b8, y, aH, b9, ca, cb, aI, cc, cd, ce, cf int64
	var aJ, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, s, aa, h, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, ab, ac, ad, ae, aV, aW, af, ag, z, ah, aX, ai, aY int64
	var cy, b, d, A, e, cz, cA, aZ, a0, i, a1, a2, B, a3, cB, j int32
	var t, cC, cD, cE, aj, cF, a4, ak, C, cG, cH, a5, cI, cJ, cK, cL int32
	var a6, a7, al, D, cM, cN, cO, a8, cP, k, u, cQ, cR, cS, am, cT int32
	var a9, an, E, cU, cV, ba, cW, cX, cY, cZ, l, bb, ao, bc, ap, aq int32
	var F, c0, bd, ar, be, as, G, bf, c1, bg, bh, bi, c2, c3, bj, bk int32
	var bl, H, bm, bn, c4, bo, bp, at, I, c5, c6, c7, c8, J, bq, br int32
	var au, av, bs, c9, bt, da, bu, bv, db, bw, K, dc, L, N, bx, v int32
	var by, bz, w, aw, dd, ax, ay, de, bA, O, bB, az, P, aA, bC, bD int32
	var Q, aB, bE, bF, bG, R, bH, bI, bJ, bK, aC, S, T, bL, bM, aD int32
	var bN, bO, U, df, bP, bQ, bR, bS, bT, bU, bV, bW, bX, V int32
	var dg, dh, di, n, aE, bY, bZ, W, b0, b1, c, b2, o, b3, p, dj float64
	var X, dk, Y, f, q, g, b4, b5, x, b6 float64
	_, _, _, _, _, _ = cD, cI, cL, cR, cW, cZ
	r = 0
	cy = m.G0
	b = cy - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if aF != r {
		aG = aF
		goto y
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l3))) = Z
	aG = Z
y:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	dg = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(dg)
	e = *(*int32)(unsafe.Add(a, uint32(d+A)))
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cz != 1 {
		goto z
	}
	dh = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = dh
A:
	aE = float64(0)
	if base.F64_gt(n, aE)|base.F64_lt(n, aE) != 1 {
		c = aE
		goto a
	}
	if base.F64_eq(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		W = n
		goto B
	}
	bY = float64(0)
	bZ = base.F64_trunc(n)
	if base.F64_eq(bZ, bY) != 0 {
		c = bY
		goto a
	}
	W = bZ
B:
	b0 = float64(0)
	if base.F64_le(W, b0) != 0 {
		c = b0
		goto a
	}
	b1 = float64(9.007199254740991e+15)
	if base.F64_gt(W, b1) != 0 {
		c = b1
		goto a
	}
	c = W
a:
	b2 = base.F64_convert_i32_s(e)
	o = base.F64_sub(c, b2)
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto h
	}
	i = base.I32_trunc_sat_f64_s(o)
C:
	if 0 < i {
		goto D
	}
	b3 = b2
E:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = b3
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	aH = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b9
	Fn10147(m, b+144, b+96, b+80)
	a = m.M
	p = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto i
	}
	B = base.I32_trunc_sat_f64_s(p)
F:
	if uint32(B) < 8193 {
		goto G
	}
	a3 = 195
	cB = m.G0
	j = cB - 32
	m.G0 = j
	t = B
j:
	cC = *(*int32)(unsafe.Add(a, _consts[86]))
	if cC != 0 {
		goto H
	}
	Fn10023(m)
	a = m.M
	goto j
z:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b8
	Fn9062(m, b+176, b+112)
	a = m.M
	cA = m.ExcPending
	if cA == 0 {
		di = *(*float64)(unsafe.Add(a, uint32(b)+176))
		n = di
		goto A
	}
k:
	return
h:
	if base.F64_lt(o, float64(0)) != 0 {
		goto I
	}
	aZ = 2147483647
J:
	if base.F64_ne(o, o) != 0 {
		goto K
	}
	a0 = aZ
L:
	i = a0
	goto C
I:
	aZ = -2147483648
	goto J
K:
	a0 = 0
	goto L
D:
	b3 = base.F64_convert_i32_s(i + e)
	goto E
i:
	if base.F64_lt(p, float64(0)) != 0 {
		goto M
	}
	a1 = 2147483647
N:
	if base.F64_ne(p, p) != 0 {
		goto O
	}
	a2 = a1
P:
	B = a2
	goto F
M:
	a1 = -2147483648
	goto N
O:
	a2 = 0
	goto P
e:
	bb = 2147483647
	if uint32(l) < uint32(bb) {
		goto Q
	}
	ao = bb
R:
	if e < 1 {
		as = ao
		goto S
	}
	bc = 2147483647
	if uint32(A) < uint32(bc) {
		goto T
	}
	ap = bc
U:
	aq = ap
	F = ao
V:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+4+aq))))
	*(*uint8)(unsafe.Add(a, uint32(d+F)+4)) = uint8(c0)
	bd = F + 1
	if bd < F {
		goto W
	}
	ar = bd
X:
	be = aq + 1
	if be < ap+e {
		aq = be
		F = ar
		goto V
	}
	as = ar
S:
	if i < 1 {
		goto Y
	}
	if base.I32_wrap_i64(aG) != 0 {
		goto Z
	}
	G = as
	bf = i
aa:
	c1 = 32
	*(*uint8)(unsafe.Add(a, uint32(d+G)+4)) = uint8(c1)
	bg = G + 1
	if bg < G {
		goto ab
	}
	bh = bg
ac:
	bi = bf + -1
	if bi != 0 {
		G = bh
		bf = bi
		goto aa
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto b
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto b
	}
ad:
	V = base.I32_trunc_sat_f64_u(c)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	*(*int32)(unsafe.Add(a, uint32(d+l))) = V
ae:
	m.G0 = b + 192
	return
G:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B+7)>>3))+uint32(_consts[87]))))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[88]))))
	al = a6 * 12
	D = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[89])))
	cM = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[90])))
	if uint32(cM) <= uint32(D) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[89]))) = D + a7
	cN = *(*int32)(unsafe.Add(a, _consts[91]))
	cO = 195
	*(*uint8)(unsafe.Add(a, uint32(cN+int32(uint32(D)>>4)))) = uint8(cO)
	l = D
	goto e
ag:
	l = a5
	goto e
ah:
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cJ
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	cd = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cd) >> 20)
	cK = *(*int32)(unsafe.Add(a, _consts[94]))
	cL = Fn9991(m, cK, 33555012, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = j + 32
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[89]))) = C + a4
	cH = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*uint8)(unsafe.Add(a, uint32(cH+int32(uint32(C)>>4)))) = uint8(a3)
	a5 = C
	goto l
H:
	cD = 0
	ca = *(*int64)(unsafe.Add(a, _consts[95]))
	cb = *(*int64)(unsafe.Add(a, _consts[96]))
	aI = ca + cb
	cc = Fn10050(m)
	a = m.M
	if aI < cc {
		goto aj
	}
	*(*int64)(unsafe.Add(a, _consts[95])) = 0
	Fn10051(m, aI)
	a = m.M
aj:
	if !(uint32(t) < 8193) {
		cE = Fn10052(m, t, a3)
		a = m.M
		a5 = cE
		goto l
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[87]))))
	cF = Fn10048(m, aj)
	a = m.M
	if cF == 0 {
		goto ah
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[88]))))
	ak = aj * 12
	C = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[89])))
	cG = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[90])))
	if uint32(cG) <= uint32(C) {
		t = a4
		goto j
	}
	goto ai
af:
	a8 = 195
	cP = m.G0
	k = cP - 32
	m.G0 = k
	u = a7
m:
	cQ = *(*int32)(unsafe.Add(a, _consts[86]))
	if cQ != 0 {
		goto ak
	}
	Fn10023(m)
	a = m.M
	goto m
al:
	l = ba
	goto e
am:
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = cX
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	ch = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(ch) >> 20)
	cY = *(*int32)(unsafe.Add(a, _consts[94]))
	cZ = Fn9991(m, cY, 33555012, k)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = k + 32
	goto al
an:
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[89]))) = E + a9
	cV = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(E)>>4)))) = uint8(a8)
	ba = E
	goto n
ak:
	cR = 0
	ce = *(*int64)(unsafe.Add(a, _consts[95]))
	cf = *(*int64)(unsafe.Add(a, _consts[96]))
	aJ = ce + cf
	cg = Fn10050(m)
	a = m.M
	if aJ < cg {
		goto ao
	}
	*(*int64)(unsafe.Add(a, _consts[95])) = 0
	Fn10051(m, aJ)
	a = m.M
ao:
	if !(uint32(u) < 8193) {
		cS = Fn10052(m, u, a8)
		a = m.M
		ba = cS
		goto n
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[87]))))
	cT = Fn10048(m, am)
	a = m.M
	if cT == 0 {
		goto am
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[88]))))
	an = am * 12
	E = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[89])))
	cU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[90])))
	if uint32(cU) <= uint32(E) {
		u = a9
		goto m
	}
	goto an
Q:
	ao = l
	goto R
T:
	ap = A
	goto U
W:
	ar = 2147483647
	goto X
Y:
	bW = 0
	if bW < e {
		goto ap
	}
	bX = bW
aq:
	V = bX
	goto f
ar:
	bU = 0
	if bU < e {
		goto as
	}
	bV = bU
at:
	V = bV
	goto f
b:
	if base.F64_gt(c, float64(0)) != 0 {
		goto au
	}
	bT = 0
av:
	V = bT
	goto f
Z:
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ci&4294967167 != 67 {
		goto aw
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ck
ax:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l3))) = co
	c3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c3 == 195 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = c
	bj = b + 144
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = bk + A
	H = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = H << 1
	bn = bm + 6
	if uint32(bn) < 8193 {
		goto az
	}
	c4 = Fn10019(m, bn, 67)
	a = m.M
	J = c4
o:
	bq = bk + J
	*(*int32)(unsafe.Add(a, uint32(bq))) = H
	if H == 0 {
		goto aA
	}
	br = 4
	au = bq + br
	av = bl + br
	bs = H
aB:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(c9)
	bt = bs + -1
	if bt != 0 {
		au = au + 2
		av = av + 1
		bs = bt
		goto aB
	}
aA:
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(bj))) = base.F64_convert_i32_u(J)
	cp = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	Fn9614(m, l0, b+48, b+32, b+16)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto k
	}
	goto ae
ab:
	bh = 2147483647
	goto ac
aw:
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	Fn9072(m, b+176, b+64)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto k
	}
	goto ax
ay:
	dj = *(*float64)(unsafe.Add(a, uint32(l3)))
	bu = base.I32_trunc_sat_f64_u(dj)
	bv = *(*int32)(unsafe.Add(a, uint32(d+bu)))
	if bv != -1 {
		O = bv
		goto aC
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cw
	X = float64(0)
	db = 0
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	dk = *(*float64)(unsafe.Add(a, uint32(b)))
	K = bw + base.I32_trunc_sat_f64_u(dk)
	dc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	N = *(*int32)(unsafe.Add(a, uint32(bw+(dc-L)+-4)))
	if N < db {
		f = X
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if -1 < bx {
		ay = bx
		goto p
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = base.I32_wrap_i64(cx)
	if 83 <= v {
		goto aD
	}
	w = 1
g:
	aw = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if -1 < aw {
		goto aE
	}
	if N < L {
		f = X
		goto c
	}
	Y = base.F64_floor(base.F64_div(base.F64_convert_i32_s(N-L), base.F64_convert_i32_u(w)))
	if base.F64_gt(Y, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(Y, float64(2.147483648e+09)) == 0 {
		goto q
	}
	ax = base.I32_trunc_sat_f64_s(Y)
aF:
	if ax < 0 {
		f = X
		goto c
	}
	ay = ax
p:
	f = base.F64_convert_i32_u(ay)
c:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto r
	}
	bA = base.I32_trunc_sat_f64_s(f)
aG:
	O = bA
aC:
	if O < 1 {
		goto ar
	}
	q = base.F64_convert_i32_u(O)
	bB = 0
	az = bB
	P = as
	g = float64(0)
	aA = bB
aH:
	bC = P + 1
	if az == 0 {
		goto s
	}
	if base.F64_ne(q, q) != 0 {
		goto s
	}
	b6 = base.F64_convert_i32_u(aA)
aI:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(base.F64_add(b6, base.F64_convert_i32_u(bu))))+4)))
	*(*uint8)(unsafe.Add(a, uint32(d+P)+4)) = uint8(df)
	bP = aA + 1
	if bP == O {
		goto aJ
	}
	bQ = bP
aK:
	if bC < P {
		goto aL
	}
	bR = bC
aM:
	bS = az + 1
	if i != bS {
		az = bS
		P = bR
		g = base.F64_add(g, float64(1))
		aA = bQ
		goto aH
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto b
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto ad
	}
	goto b
az:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bm+13)>>3))+uint32(_consts[87]))))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bo<<1)+uint32(_consts[88]))))
	at = bo * 12
	I = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[89])))
	c5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[90])))
	if !(uint32(c5) <= uint32(I)) {
		*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[89]))) = I + bp
		c6 = *(*int32)(unsafe.Add(a, _consts[91]))
		c7 = 67
		*(*uint8)(unsafe.Add(a, uint32(c6+int32(uint32(I)>>4)))) = uint8(c7)
		J = I
		goto o
	}
	c8 = Fn10019(m, bp, 67)
	a = m.M
	J = c8
	goto o
aD:
	if !(85 <= uint32(v)) {
		w = 2
		goto g
	}
	if !(87 <= uint32(v)) {
		w = 4
		goto g
	}
	if v == 90 {
		goto aN
	}
	by = 8
aO:
	if v == 89 {
		goto aP
	}
	bz = by
aQ:
	w = bz
	goto g
aN:
	by = 4
	goto aO
aP:
	bz = 2
	goto aQ
q:
	dd = Fn10005(m, Y)
	a = m.M
	ax = dd
	goto aF
aE:
	if aw*w+L <= N {
		ay = aw
		goto p
	}
	f = X
	goto c
r:
	de = Fn10005(m, f)
	a = m.M
	bA = de
	goto aG
s:
	s = base.I64_reinterpret_f64(q)
	aa = s << 1
	if aa == 0 {
		goto t
	}
	if base.F64_ne(q, q) != 0 {
		goto t
	}
	h = base.I64_reinterpret_f64(g)
	bD = 2047
	Q = base.I32_wrap_i64(int64(uint64(h)>>52)) & bD
	if Q != bD {
		goto aR
	}
t:
	b4 = base.F64_mul(g, q)
	x = base.F64_div(b4, b4)
d:
	b6 = x
	goto aI
aR:
	aK = h << 1
	if uint64(aa) < uint64(aK) {
		goto aS
	}
	if aK == aa {
		goto aT
	}
	b5 = g
aU:
	x = b5
	goto d
aS:
	aB = base.I32_wrap_i64(int64(uint64(s)>>52)) & 2047
	if Q != 0 {
		goto aV
	}
	bE = 0
	aL = h << 12
	if aL < 0 {
		R = bE
		goto aW
	}
	aM = aL
	bF = bE
aX:
	bG = bF + -1
	aN = aM << 1
	if -1 < aN {
		aM = aN
		bF = bG
		goto aX
	}
	R = bG
aW:
	aO = h << (uint(base.I64_extend_i32_u(1-R)) % 64)
	if aB != 0 {
		aQ = aO
		bH = R
		goto u
	}
	aR = aO
	bI = R
aY:
	aS = s << 12
	if 0 <= aS {
		goto aZ
	}
	aC = 0
a0:
	ab = s << (uint(base.I64_extend_i32_u(1-aC)) % 64)
	ac = aR
	S = bI
	T = aC
a1:
	if S <= T {
		af = ac
		aD = S
		goto v
	}
	ad = ac
	bL = S
a2:
	ae = ad - ab
	if ae <= -1 {
		aV = ad
		goto w
	}
	if ae != 0 {
		aV = ae
		goto w
	}
	x = base.F64_mul(g, float64(0))
	goto d
aT:
	b5 = base.F64_mul(g, float64(0))
	goto aU
u:
	ab = s&4503599627370495 | 4503599627370496
	ac = aQ
	S = bH
	T = aB
	goto a1
aV:
	aP = h&4503599627370495 | 4503599627370496
	if aB == 0 {
		aR = aP
		bI = Q
		goto aY
	}
	aQ = aP
	bH = Q
	goto u
aZ:
	aT = aS
	bJ = 0
a3:
	bK = bJ + -1
	aU = aT << 1
	if -1 < aU {
		aT = aU
		bJ = bK
		goto a3
	}
	aC = bK
	goto a0
v:
	ag = af - ab
	if ag <= -1 {
		z = af
		goto x
	}
	if ag != 0 {
		z = ag
		goto x
	}
	x = base.F64_mul(g, float64(0))
	goto d
a4:
	af = aW
	aD = T
	goto v
w:
	aW = aV << 1
	bM = bL + -1
	if T < bM {
		ad = aW
		bL = bM
		goto a2
	}
	goto a4
x:
	if 4503599627370495 < uint64(z) {
		ai = z
		U = aD
		goto a5
	}
	ah = z
	bN = aD
a6:
	bO = bN + -1
	aX = ah << 1
	if uint64(ah) < 2251799813685248 {
		ah = aX
		bN = bO
		goto a6
	}
	ai = aX
	U = bO
a5:
	if U <= 0 {
		goto a7
	}
	aY = ai + -4503599627370496 | base.I64_extend_i32_u(U)<<52
a8:
	x = base.F64_reinterpret_i64(aY | h&int64(-9223372036854775807-1))
	goto d
a7:
	aY = int64(uint64(ai) >> (uint(base.I64_extend_i32_u(1-U)) % 64))
	goto a8
aJ:
	bQ = 0
	goto aK
aL:
	bR = 2147483647
	goto aM
au:
	bT = -1
	goto av
as:
	bV = e
	goto at
ap:
	bX = e
	goto aq
}
func Fn9204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, aH, ae, aI, b9, ca, B, aJ, cb, cc, cd, aK, ce, cf, cg, ch int64
	var aL, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int64
	var cx, cy, cz, s, af, h, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, ag, ah, ai, aj, aX, aY, ak, al, C, am, aZ, an, a0 int64
	var cA, b, d, D, e, cB, cC, a1, a2, i, a3, a4, E, a5, cD, j int32
	var t, cE, cF, cG, ao, cH, a6, ap, F, cI, cJ, a7, cK, cL, cM, cN int32
	var a8, a9, aq, G, cO, cP, cQ, ba, cR, k, u, cS, cT, cU, ar, cV int32
	var bb, as, H, cW, cX, bc, cY, cZ, c0, c1, l, bd, v, be, I, c2 int32
	var bf, w, bg, c3, c4, bh, bi, bj, J, bk, bl, c5, bm, bn, at, K int32
	var c6, c7, c8, c9, L, bo, bp, au, av, bq, da, br, db, bs, bt, dc int32
	var bu, N, dd, O, P, bv, x, bw, bx, y, aw, de, ax, ay, df, by int32
	var Q, bz, R, az, aA, bA, bB, S, aB, bC, bD, bE, T, bF, bG, bH int32
	var bI, aC, U, V, bJ, bK, aD, bL, bM, W, dg, bN, bO, z, bP, X int32
	var bQ, bR, bS, bT, bU, bV, Y, Z, bW, aE, aF, aa, dh, bX, bY, bZ int32
	var di, dj, dk, n, aG, b0, b1, ab, b2, b3, c, b4, o, b5, p, dl float64
	var ac, dm, ad, f, q, g, b6, b7, A, b8 float64
	_, _, _, _, _, _ = cF, cK, cN, cT, cY, c1
	r = 0
	cA = m.G0
	b = cA - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	aH = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if aH != r {
		aI = aH
		goto y
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l3))) = ae
	aI = ae
y:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	di = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = base.I32_trunc_sat_f64_u(di)
	e = *(*int32)(unsafe.Add(a, uint32(d+D)))
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cB != 1 {
		goto z
	}
	dj = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = dj
A:
	aG = float64(0)
	if base.F64_gt(n, aG)|base.F64_lt(n, aG) != 1 {
		c = aG
		goto a
	}
	if base.F64_eq(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		ab = n
		goto B
	}
	b0 = float64(0)
	b1 = base.F64_trunc(n)
	if base.F64_eq(b1, b0) != 0 {
		c = b0
		goto a
	}
	ab = b1
B:
	b2 = float64(0)
	if base.F64_le(ab, b2) != 0 {
		c = b2
		goto a
	}
	b3 = float64(9.007199254740991e+15)
	if base.F64_gt(ab, b3) != 0 {
		c = b3
		goto a
	}
	c = ab
a:
	b4 = base.F64_convert_i32_s(e)
	o = base.F64_sub(c, b4)
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto h
	}
	i = base.I32_trunc_sat_f64_s(o)
C:
	if 0 < i {
		goto D
	}
	b5 = b4
E:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = b5
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aJ = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	cb = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	Fn10147(m, b+144, b+96, b+80)
	a = m.M
	p = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto i
	}
	E = base.I32_trunc_sat_f64_s(p)
F:
	if uint32(E) < 8193 {
		goto G
	}
	a5 = 195
	cD = m.G0
	j = cD - 32
	m.G0 = j
	t = E
j:
	cE = *(*int32)(unsafe.Add(a, _consts[86]))
	if cE != 0 {
		goto H
	}
	Fn10023(m)
	a = m.M
	goto j
z:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ca
	Fn9062(m, b+176, b+112)
	a = m.M
	cC = m.ExcPending
	if cC == 0 {
		dk = *(*float64)(unsafe.Add(a, uint32(b)+176))
		n = dk
		goto A
	}
k:
	return
h:
	if base.F64_lt(o, float64(0)) != 0 {
		goto I
	}
	a1 = 2147483647
J:
	if base.F64_ne(o, o) != 0 {
		goto K
	}
	a2 = a1
L:
	i = a2
	goto C
I:
	a1 = -2147483648
	goto J
K:
	a2 = 0
	goto L
D:
	b5 = base.F64_convert_i32_s(i + e)
	goto E
i:
	if base.F64_lt(p, float64(0)) != 0 {
		goto M
	}
	a3 = 2147483647
N:
	if base.F64_ne(p, p) != 0 {
		goto O
	}
	a4 = a3
P:
	E = a4
	goto F
M:
	a3 = -2147483648
	goto N
O:
	a4 = 0
	goto P
e:
	bd = 2147483647
	if uint32(l) < uint32(bd) {
		goto Q
	}
	v = bd
R:
	if i < 1 {
		goto S
	}
	if base.I32_wrap_i64(aI) != 0 {
		goto T
	}
	be = i
	I = v
U:
	c2 = 32
	*(*uint8)(unsafe.Add(a, uint32(d+I)+4)) = uint8(c2)
	bf = I + 1
	if bf < I {
		goto V
	}
	w = bf
W:
	bg = be + -1
	if bg != 0 {
		be = bg
		I = w
		goto U
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		X = w
		goto b
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		X = w
		goto b
	}
	bV = w
X:
	Y = base.I32_trunc_sat_f64_u(c)
	Z = bV
f:
	*(*int32)(unsafe.Add(a, uint32(d+l))) = Y
	if e < 1 {
		goto Y
	}
	bW = 2147483647
	if uint32(D) < uint32(bW) {
		goto Z
	}
	aE = bW
aa:
	aF = aE
	aa = Z
ab:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d+4+aF))))
	*(*uint8)(unsafe.Add(a, uint32(d+aa)+4)) = uint8(dh)
	bX = aa + 1
	if bX < aa {
		goto ac
	}
	bY = bX
ad:
	bZ = aF + 1
	if bZ < aE+e {
		aF = bZ
		aa = bY
		goto ab
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
ae:
	m.G0 = b + 192
	return
G:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+7)>>3))+uint32(_consts[87]))))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<1)+uint32(_consts[88]))))
	aq = a8 * 12
	G = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[89])))
	cO = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[90])))
	if uint32(cO) <= uint32(G) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[89]))) = G + a9
	cP = *(*int32)(unsafe.Add(a, _consts[91]))
	cQ = 195
	*(*uint8)(unsafe.Add(a, uint32(cP+int32(uint32(G)>>4)))) = uint8(cQ)
	l = G
	goto e
ag:
	l = a7
	goto e
ah:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cL
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	cf = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cf) >> 20)
	cM = *(*int32)(unsafe.Add(a, _consts[94]))
	cN = Fn9991(m, cM, 33555012, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = j + 32
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[89]))) = F + a6
	cJ = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*uint8)(unsafe.Add(a, uint32(cJ+int32(uint32(F)>>4)))) = uint8(a5)
	a7 = F
	goto l
H:
	cF = 0
	cc = *(*int64)(unsafe.Add(a, _consts[95]))
	cd = *(*int64)(unsafe.Add(a, _consts[96]))
	aK = cc + cd
	ce = Fn10050(m)
	a = m.M
	if aK < ce {
		goto aj
	}
	*(*int64)(unsafe.Add(a, _consts[95])) = 0
	Fn10051(m, aK)
	a = m.M
aj:
	if !(uint32(t) < 8193) {
		cG = Fn10052(m, t, a5)
		a = m.M
		a7 = cG
		goto l
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[87]))))
	cH = Fn10048(m, ao)
	a = m.M
	if cH == 0 {
		goto ah
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[88]))))
	ap = ao * 12
	F = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[89])))
	cI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[90])))
	if uint32(cI) <= uint32(F) {
		t = a6
		goto j
	}
	goto ai
af:
	ba = 195
	cR = m.G0
	k = cR - 32
	m.G0 = k
	u = a9
m:
	cS = *(*int32)(unsafe.Add(a, _consts[86]))
	if cS != 0 {
		goto ak
	}
	Fn10023(m)
	a = m.M
	goto m
al:
	l = bc
	goto e
am:
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = cZ
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	cj = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(cj) >> 20)
	c0 = *(*int32)(unsafe.Add(a, _consts[94]))
	c1 = Fn9991(m, c0, 33555012, k)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = k + 32
	goto al
an:
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[89]))) = H + bb
	cX = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*uint8)(unsafe.Add(a, uint32(cX+int32(uint32(H)>>4)))) = uint8(ba)
	bc = H
	goto n
ak:
	cT = 0
	cg = *(*int64)(unsafe.Add(a, _consts[95]))
	ch = *(*int64)(unsafe.Add(a, _consts[96]))
	aL = cg + ch
	ci = Fn10050(m)
	a = m.M
	if aL < ci {
		goto ao
	}
	*(*int64)(unsafe.Add(a, _consts[95])) = 0
	Fn10051(m, aL)
	a = m.M
ao:
	if !(uint32(u) < 8193) {
		cU = Fn10052(m, u, ba)
		a = m.M
		bc = cU
		goto n
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[87]))))
	cV = Fn10048(m, ar)
	a = m.M
	if cV == 0 {
		goto am
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[88]))))
	as = ar * 12
	H = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[89])))
	cW = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[90])))
	if uint32(cW) <= uint32(H) {
		u = bb
		goto m
	}
	goto an
Q:
	v = l
	goto R
S:
	bT = 0
	if bT < e {
		goto ap
	}
	bU = bT
aq:
	Y = bU
	Z = v
	goto f
ar:
	bR = 0
	if bR < e {
		goto as
	}
	bS = bR
at:
	Y = bS
	Z = v
	goto f
b:
	if base.F64_gt(c, float64(0)) != 0 {
		goto au
	}
	bQ = 0
av:
	Y = bQ
	Z = X
	goto f
T:
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ck&4294967167 != 67 {
		goto aw
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
ax:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cq
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c4 == 195 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = c
	bh = b + 144
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = bi + D
	J = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = J << 1
	bl = bk + 6
	if uint32(bl) < 8193 {
		goto az
	}
	c5 = Fn10019(m, bl, 67)
	a = m.M
	L = c5
o:
	bo = bi + L
	*(*int32)(unsafe.Add(a, uint32(bo))) = J
	if J == 0 {
		goto aA
	}
	bp = 4
	au = bo + bp
	av = bj + bp
	bq = J
aB:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(da)
	br = bq + -1
	if br != 0 {
		au = au + 2
		av = av + 1
		bq = br
		goto aB
	}
aA:
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(bh))) = base.F64_convert_i32_u(L)
	cr = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cw
	Fn9615(m, l0, b+48, b+32, b+16)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto k
	}
	goto ae
V:
	w = 2147483647
	goto W
aw:
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	Fn9072(m, b+176, b+64)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto k
	}
	goto ax
ay:
	dl = *(*float64)(unsafe.Add(a, uint32(l3)))
	bs = base.I32_trunc_sat_f64_u(dl)
	bt = *(*int32)(unsafe.Add(a, uint32(d+bs)))
	if bt != -1 {
		Q = bt
		goto aC
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cy
	ac = float64(0)
	dc = 0
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	dm = *(*float64)(unsafe.Add(a, uint32(b)))
	N = bu + base.I32_trunc_sat_f64_u(dm)
	dd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	P = *(*int32)(unsafe.Add(a, uint32(bu+(dd-O)+-4)))
	if P < dc {
		f = ac
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(N)))
	if -1 < bv {
		ay = bv
		goto p
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	x = base.I32_wrap_i64(cz)
	if 83 <= x {
		goto aD
	}
	y = 1
g:
	aw = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if -1 < aw {
		goto aE
	}
	if P < O {
		f = ac
		goto c
	}
	ad = base.F64_floor(base.F64_div(base.F64_convert_i32_s(P-O), base.F64_convert_i32_u(y)))
	if base.F64_gt(ad, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(ad, float64(2.147483648e+09)) == 0 {
		goto q
	}
	ax = base.I32_trunc_sat_f64_s(ad)
aF:
	if ax < 0 {
		f = ac
		goto c
	}
	ay = ax
p:
	f = base.F64_convert_i32_u(ay)
c:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto r
	}
	by = base.I32_trunc_sat_f64_s(f)
aG:
	Q = by
aC:
	if Q < 1 {
		goto ar
	}
	q = base.F64_convert_i32_u(Q)
	bz = 0
	R = v
	g = float64(0)
	az = bz
	aA = bz
aH:
	bA = R + 1
	if az == 0 {
		goto s
	}
	if base.F64_ne(q, q) != 0 {
		goto s
	}
	b8 = base.F64_convert_i32_u(aA)
aI:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(base.F64_add(b8, base.F64_convert_i32_u(bs))))+4)))
	*(*uint8)(unsafe.Add(a, uint32(d+R)+4)) = uint8(dg)
	bN = aA + 1
	if bN == Q {
		goto aJ
	}
	bO = bN
aK:
	if bA < R {
		goto aL
	}
	z = bA
aM:
	bP = az + 1
	if i != bP {
		R = z
		g = base.F64_add(g, float64(1))
		az = bP
		aA = bO
		goto aH
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		X = z
		goto b
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		bV = z
		goto X
	}
	X = z
	goto b
az:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bk+13)>>3))+uint32(_consts[87]))))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(bm<<1)+uint32(_consts[88]))))
	at = bm * 12
	K = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[89])))
	c6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[90])))
	if !(uint32(c6) <= uint32(K)) {
		*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[89]))) = K + bn
		c7 = *(*int32)(unsafe.Add(a, _consts[91]))
		c8 = 67
		*(*uint8)(unsafe.Add(a, uint32(c7+int32(uint32(K)>>4)))) = uint8(c8)
		L = K
		goto o
	}
	c9 = Fn10019(m, bn, 67)
	a = m.M
	L = c9
	goto o
aD:
	if !(85 <= uint32(x)) {
		y = 2
		goto g
	}
	if !(87 <= uint32(x)) {
		y = 4
		goto g
	}
	if x == 90 {
		goto aN
	}
	bw = 8
aO:
	if x == 89 {
		goto aP
	}
	bx = bw
aQ:
	y = bx
	goto g
aN:
	bw = 4
	goto aO
aP:
	bx = 2
	goto aQ
q:
	de = Fn10005(m, ad)
	a = m.M
	ax = de
	goto aF
aE:
	if aw*y+O <= P {
		ay = aw
		goto p
	}
	f = ac
	goto c
r:
	df = Fn10005(m, f)
	a = m.M
	by = df
	goto aG
s:
	s = base.I64_reinterpret_f64(q)
	af = s << 1
	if af == 0 {
		goto t
	}
	if base.F64_ne(q, q) != 0 {
		goto t
	}
	h = base.I64_reinterpret_f64(g)
	bB = 2047
	S = base.I32_wrap_i64(int64(uint64(h)>>52)) & bB
	if S != bB {
		goto aR
	}
t:
	b6 = base.F64_mul(g, q)
	A = base.F64_div(b6, b6)
d:
	b8 = A
	goto aI
aR:
	aM = h << 1
	if uint64(af) < uint64(aM) {
		goto aS
	}
	if aM == af {
		goto aT
	}
	b7 = g
aU:
	A = b7
	goto d
aS:
	aB = base.I32_wrap_i64(int64(uint64(s)>>52)) & 2047
	if S != 0 {
		goto aV
	}
	bC = 0
	aN = h << 12
	if aN < 0 {
		T = bC
		goto aW
	}
	aO = aN
	bD = bC
aX:
	bE = bD + -1
	aP = aO << 1
	if -1 < aP {
		aO = aP
		bD = bE
		goto aX
	}
	T = bE
aW:
	aQ = h << (uint(base.I64_extend_i32_u(1-T)) % 64)
	if aB != 0 {
		aS = aQ
		bF = T
		goto u
	}
	aT = aQ
	bG = T
aY:
	aU = s << 12
	if 0 <= aU {
		goto aZ
	}
	aC = 0
a0:
	ag = s << (uint(base.I64_extend_i32_u(1-aC)) % 64)
	ah = aT
	U = bG
	V = aC
a1:
	if U <= V {
		ak = ah
		aD = U
		goto v
	}
	ai = ah
	bJ = U
a2:
	aj = ai - ag
	if aj <= -1 {
		aX = ai
		goto w
	}
	if aj != 0 {
		aX = aj
		goto w
	}
	A = base.F64_mul(g, float64(0))
	goto d
aT:
	b7 = base.F64_mul(g, float64(0))
	goto aU
u:
	ag = s&4503599627370495 | 4503599627370496
	ah = aS
	U = bF
	V = aB
	goto a1
aV:
	aR = h&4503599627370495 | 4503599627370496
	if aB == 0 {
		aT = aR
		bG = S
		goto aY
	}
	aS = aR
	bF = S
	goto u
aZ:
	aV = aU
	bH = 0
a3:
	bI = bH + -1
	aW = aV << 1
	if -1 < aW {
		aV = aW
		bH = bI
		goto a3
	}
	aC = bI
	goto a0
v:
	al = ak - ag
	if al <= -1 {
		C = ak
		goto x
	}
	if al != 0 {
		C = al
		goto x
	}
	A = base.F64_mul(g, float64(0))
	goto d
a4:
	ak = aY
	aD = V
	goto v
w:
	aY = aX << 1
	bK = bJ + -1
	if V < bK {
		ai = aY
		bJ = bK
		goto a2
	}
	goto a4
x:
	if 4503599627370495 < uint64(C) {
		an = C
		W = aD
		goto a5
	}
	am = C
	bL = aD
a6:
	bM = bL + -1
	aZ = am << 1
	if uint64(am) < 2251799813685248 {
		am = aZ
		bL = bM
		goto a6
	}
	an = aZ
	W = bM
a5:
	if W <= 0 {
		goto a7
	}
	a0 = an + -4503599627370496 | base.I64_extend_i32_u(W)<<52
a8:
	A = base.F64_reinterpret_i64(a0 | h&int64(-9223372036854775807-1))
	goto d
a7:
	a0 = int64(uint64(an) >> (uint(base.I64_extend_i32_u(1-W)) % 64))
	goto a8
aJ:
	bO = 0
	goto aK
aL:
	z = 2147483647
	goto aM
au:
	bQ = -1
	goto av
as:
	bS = e
	goto at
ap:
	bU = e
	goto aq
Z:
	aE = D
	goto aa
ac:
	bY = 2147483647
	goto ad
}
func Fn9920(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, d, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K int32
	var c, L, N, O, P, Q, R, S, T, e, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, f, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, g, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var h, i, j, k, aS, l, n float64
	o = m.G0
	b = o - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+496)) < 131073 {
		goto f
	}
	Fn8678(m, b+496)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch d + -11 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if d == 72 {
		goto m
	}
	if d == 81 {
		goto n
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	Fn10157(m, b+448, b+32, 1236640, 6361448)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn9881(m, l0, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 2544
	return
a:
	return
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	goto b
c:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn9610(m, b+480, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto g
h:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto b
d:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	Fn9539(m, b+480, b+144)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto h
n:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	Fn8778(m, b+400, b+384)
	a = m.M
	g = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(g+-1) {
		goto o
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+400))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto e
	}
i:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	Fn9630(m, b+480, b+304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
p:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	goto b
m:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(aS))+12))
	if B == z {
		goto q
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	Fn10157(m, b+464, b+288, 1236640, 6355328)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	Fn9881(m, b+480, b+272, b+256)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
r:
	au = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	goto b
l:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	Fn8778(m, b+416, b+224)
	a = m.M
	f = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(f+-1) {
		goto s
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+416))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto j
	}
	goto d
k:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	Fn8778(m, b+432, b+128)
	a = m.M
	e = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(e+-1) {
		goto t
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+432))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto c
	}
u:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn10157(m, b+464, b+96, 1236640, 6355184)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	Fn9881(m, b+480, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
t:
	if e == 0 {
		goto c
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	t = Fn10003(m, b+112)
	a = m.M
	if t == 0 {
		goto c
	}
	goto u
j:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	Fn10157(m, b+464, b+192, 1236640, 6355256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	Fn9881(m, b+480, b+176, b+160)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
s:
	if f == 0 {
		goto d
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	w = Fn10003(m, b+208)
	a = m.M
	if w == 0 {
		goto d
	}
	goto j
q:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	Fn9520(m, b+480, b+240)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto r
e:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	Fn10157(m, b+464, b+352, 1236640, 6355400)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	Fn9881(m, b+480, b+336, b+320)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto p
o:
	if g == 0 {
		goto i
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	F = Fn10003(m, b+368)
	a = m.M
	if F == 0 {
		goto i
	}
	goto e
	goto e
}
func Fn9921(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, d, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K int32
	var c, L, N, O, P, Q, R, S, T, e, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, f, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, g, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var h, i, j, k, aS, l, n float64
	o = m.G0
	b = o - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+496)) < 131073 {
		goto f
	}
	Fn8678(m, b+496)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch d + -11 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if d == 72 {
		goto m
	}
	if d == 81 {
		goto n
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	Fn10157(m, b+448, b+32, 1236656, 6361520)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn9881(m, l0, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 2544
	return
a:
	return
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	goto b
c:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn9609(m, b+480, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto g
h:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto b
d:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	Fn9538(m, b+480, b+144)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto h
n:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	Fn8778(m, b+400, b+384)
	a = m.M
	g = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(g+-1) {
		goto o
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+400))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto e
	}
i:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	Fn9628(m, b+480, b+304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
p:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	goto b
m:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(aS))+12))
	if B == z {
		goto q
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	Fn10157(m, b+464, b+288, 1236656, 6355616)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	Fn9881(m, b+480, b+272, b+256)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
r:
	au = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	goto b
l:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	Fn8778(m, b+416, b+224)
	a = m.M
	f = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(f+-1) {
		goto s
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+416))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto j
	}
	goto d
k:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	Fn8778(m, b+432, b+128)
	a = m.M
	e = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(e+-1) {
		goto t
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+432))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto c
	}
u:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn10157(m, b+464, b+96, 1236656, 6355472)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	Fn9881(m, b+480, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
t:
	if e == 0 {
		goto c
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	t = Fn10003(m, b+112)
	a = m.M
	if t == 0 {
		goto c
	}
	goto u
j:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	Fn10157(m, b+464, b+192, 1236656, 6355544)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	Fn9881(m, b+480, b+176, b+160)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
s:
	if f == 0 {
		goto d
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	w = Fn10003(m, b+208)
	a = m.M
	if w == 0 {
		goto d
	}
	goto j
q:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	Fn9519(m, b+480, b+240)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto r
e:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	Fn10157(m, b+464, b+352, 1236656, 6355688)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	Fn9881(m, b+480, b+336, b+320)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto p
o:
	if g == 0 {
		goto i
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	F = Fn10003(m, b+368)
	a = m.M
	if F == 0 {
		goto i
	}
	goto e
	goto e
}
func Fn9934(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, d, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K int32
	var c, L, N, O, P, Q, R, S, T, e, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, f, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, g, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var h, i, j, k, aS, l, n float64
	o = m.G0
	b = o - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+496)) < 131073 {
		goto f
	}
	Fn8678(m, b+496)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch d + -11 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if d == 72 {
		goto m
	}
	if d == 81 {
		goto n
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	Fn10157(m, b+448, b+32, 1236672, 6362024)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn9881(m, l0, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 2544
	return
a:
	return
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	goto b
c:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn9608(m, b+480, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto g
h:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto b
d:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	Fn9537(m, b+480, b+144)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto h
n:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	Fn8778(m, b+400, b+384)
	a = m.M
	g = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(g+-1) {
		goto o
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+400))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto e
	}
i:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	Fn9625(m, b+480, b+304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
p:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	goto b
m:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(aS))+12))
	if B == z {
		goto q
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	Fn10157(m, b+464, b+288, 1236672, 6356408)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	Fn9881(m, b+480, b+272, b+256)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
r:
	au = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	goto b
l:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	Fn8778(m, b+416, b+224)
	a = m.M
	f = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(f+-1) {
		goto s
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+416))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto j
	}
	goto d
k:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	Fn8778(m, b+432, b+128)
	a = m.M
	e = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(e+-1) {
		goto t
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+432))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto c
	}
u:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn10157(m, b+464, b+96, 1236672, 6356264)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	Fn9881(m, b+480, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
t:
	if e == 0 {
		goto c
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	t = Fn10003(m, b+112)
	a = m.M
	if t == 0 {
		goto c
	}
	goto u
j:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	Fn10157(m, b+464, b+192, 1236672, 6356336)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	Fn9881(m, b+480, b+176, b+160)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
s:
	if f == 0 {
		goto d
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	w = Fn10003(m, b+208)
	a = m.M
	if w == 0 {
		goto d
	}
	goto j
q:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	Fn9518(m, b+480, b+240)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto r
e:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	Fn10157(m, b+464, b+352, 1236672, 6356480)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	Fn9881(m, b+480, b+336, b+320)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto p
o:
	if g == 0 {
		goto i
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	F = Fn10003(m, b+368)
	a = m.M
	if F == 0 {
		goto i
	}
	goto e
	goto e
}
