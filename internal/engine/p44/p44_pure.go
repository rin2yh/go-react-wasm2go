package p44

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p43"
	"unsafe"
)

func Fn71(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var p, a, q, r, s, t, u, e, f, g, v, w int32
	var h, i, j, x, y, z, A, B, k, C, D, E, l int64
	var c, n, d, o float64
	p = m.G0
	a = p - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(q-(a+160)) < 131073 {
		goto b
	}
	Fn935(m, a+160)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	s = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if s == 0 {
		goto c
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	j = 4674740811257085952
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = j
	x = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	Fn1170(m, a+144, a+64, a+48, -1554927784)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+152))
	if z == 1 {
		e = a + 144
		goto d
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	Fn1032(m, a+80, a+32)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = a + 80
d:
	c = *(*float64)(unsafe.Add(b, uint32(e)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	g = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	k = 1
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = k
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = base.F64_convert_i32_s(g | 4)
	C = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = E
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = k
	Fn1562(m, a+112, a+16, 32800, a, 1375856, 1)
	b = m.M
	v = m.ExcPending
	if v == 0 {
		l = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(b, uint32(l0))) = l
		m.G0 = a + 2208
		return
	}
a:
	return
c:
	Fn2532(m, 42, 67560)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		f = 0
		goto g
	}
	n = float64(4.294967296e+09)
	d = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), n)), c)
	if base.F64_lt(d, float64(0)) != 0 {
		goto h
	}
	o = d
i:
	f = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
g:
	g = f
	goto f
h:
	o = base.F64_add(d, n)
	goto i
}
func Fn117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var I, b, J, K, L, N, O, P, Q, j, k, R, S, T, U, l int32
	var n, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, o, p, h int32
	var e, ah, ai, aj, ak, d, al, q, f, r, am, an, ao, ap int32
	var c, aq, ar, as, at, au, s, t, av, aw, ax, ay, u, v, az, aA int64
	var aB, aC, aD, aE, w, x, y, z, aF, aG, i, aH, A, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, g, B, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh int64
	var bi, bj, C, D, E, F, G, H float64
	I = m.G0
	b = I - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+448)) < 131073 {
		goto f
	}
	Fn935(m, b+448)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L != 7 {
		goto h
	}
	bi = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bi) == 0 {
		goto b
	}
h:
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ar
	Fn2643(m, b+432, b+352, 87784, 1126808)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if as != 1 {
		goto b
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_ne(bj, float64(4)) != 0 {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	Fn2643(m, b+368, b+336, 87856, 1126880)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	Fn2643(m, b+416, b+320, 72688, 1126952)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	Fn2643(m, b+384, b+304, 72688, 1127024)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	u = *(*int64)(unsafe.Add(a, uint32(b)+392))
	D = *(*float64)(unsafe.Add(a, uint32(b)+384))
	v = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if v != 1 {
		goto i
	}
	if u != 1 {
		goto b
	}
	if base.F64_eq(C, D) != 0 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l1)
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	Fn2643(m, b+400, b+80, 88000, 1127312)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+l1)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	aT = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	Fn779(m, l3, Y, b+64, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa == 0 {
		goto j
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	Fn1562(m, b+368, b+16, 4488, b, 1127384, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
k:
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	m.G0 = b + 2496
	return
a:
	return
l:
	Fn2532(m, 42, 67560)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	Fn2643(m, b+368, b+176, 69488, 1127456)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	B = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	if 1 < uint64(g+-1) {
		goto m
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+416))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) != 1 {
		goto e
	}
g:
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	Fn115(m, b+368, l1, b+144, b+128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bb
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an == 0 {
		goto l
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	Fn1562(m, b+368, b+112, 4488, b+96, 1127528, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto k
c:
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	Fn2643(m, b+368, b+256, 87856, 1127096)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	Fn2643(m, b+368, b+240, 72712, 1127168)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	Fn2643(m, b+368, b+224, 72712, 1127240)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	E = *(*float64)(unsafe.Add(a, uint32(b)+416))
	F = *(*float64)(unsafe.Add(a, uint32(b)+384))
	A = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if A != 1 {
		goto n
	}
	if i != 1 {
		goto b
	}
	if base.F64_eq(E, F) != 0 {
		goto d
	}
	goto b
i:
	j = base.I32_wrap_i64(u)
	k = base.I32_wrap_i64(v)
	if k&-129 != 67 {
		goto o
	}
	if j&-129 == 67 {
		goto p
	}
o:
	if k != j {
		goto b
	}
	if base.I32_trunc_sat_f64_u(C) == base.I32_trunc_sat_f64_u(D) {
		goto c
	}
	goto b
p:
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	R = Fn2625(m, b+288, b+272)
	a = m.M
	if R == 0 {
		goto b
	}
	goto c
n:
	l = base.I32_wrap_i64(i)
	n = base.I32_wrap_i64(A)
	if n&-129 != 67 {
		goto q
	}
	if l&-129 == 67 {
		goto r
	}
q:
	if n != l {
		goto b
	}
	if base.I32_trunc_sat_f64_u(E) != base.I32_trunc_sat_f64_u(F) {
		goto b
	}
	goto d
r:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	V = Fn2625(m, b+208, b+192)
	a = m.M
	if V != 0 {
		goto d
	}
	goto b
j:
	Fn2532(m, 42, 67560)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[3]))))
	h = o * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	if uint32(ah) <= uint32(e) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4]))) = e + p
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	aj = 72
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(e)>>4)))) = uint8(aj)
	d = e
t:
	al = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	f = q + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	r = d + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	base.MemoryFill(m, q+r, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(ag+d))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(d)
	goto g
m:
	if g == 0 {
		goto e
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	ae = Fn2518(m, b+160)
	a = m.M
	if ae != 0 {
		goto g
	}
	goto e
s:
	ak = Fn2534(m, p, 72)
	a = m.M
	d = ak
	goto t
}
func Fn127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, b, au, av, u, c, aw, v, ax, ay, az, aA, aB, w, aC, x int32
	var y, aD, aE, aF, aG, z, aH, A, B, aI, aJ, aK, aL, C, aM, D int32
	var E, aN, aO, aP, aQ, aR, aS, F, aT, G, H, aU, aV, aW, aX, aY int32
	var aZ, I, a0, a1, a2, a3, J, K, L, k, h, a4, a5, a6, g, i int32
	var N, a7, O, a8, l, P, Q, a9, ba, R, bb, bc, bd int32
	var n, S, be, bf, bg, bh, bi, o, bj, T, bk, bl, bm, bn, bo, bp int64
	var bq, br, p, bs, bt, U, bu, bv, bw, V, bx, by, bz, bA, W, bB int64
	var bC, q, bD, bE, X, Y, Z, aa, ab, ac, ad, ae, j, af, f, ag int64
	var ah, ai, bF, d, bG, bH, bI, bJ int64
	var bK, bL, aj, ak, bM, al, am, bN, r, an, bO, ao, ap, aq, s, ar float64
	var t, as, e float64
	at = m.G0
	b = at - 2560
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(au-(b+496)) < 131073 {
		goto f
	}
	Fn935(m, b+496)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = n
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	c = u + l1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	bK = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bK
	be = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2832)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = be
	bL = *(*float64)(unsafe.Add(a, uint32(c)+2824))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bL
	if S == n {
		goto n
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bi
	Fn1562(m, b+2544, b+272, 67832, b+256, 1401776, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(c)+2840))
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2848)))
	if o != 7 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	v = base.I32_trunc_sat_f64_u(aj)
	if v != 0 {
		goto p
	}
	ak = float64(0)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ak
	if v == 0 {
		goto r
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	bj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bj
	Fn2643(m, b+2544, b+240, 4208, 1401848)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	ay = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	bM = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(base.B2i32(ay != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bM) != 0))
r:
	az = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2736)) = uint8(az)
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2728)) = T
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2720)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(c)+2712)) = T
	bk = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bl
	aB = 0
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	if w == aB {
		goto g
	}
	if uint32(l1) < uint32(w) {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	x = int32(uint32(l1) >> 5)
	y = aC + x&134217472 + x&224
	bm = *(*int64)(unsafe.Add(a, uint32(y)))
	bn = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if bm&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bn^-1) == 0 {
		goto g
	}
s:
	aD = *(*int32)(unsafe.Add(a, _consts[9]))
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(l1)>>9)))) = uint8(aE)
g:
	aF = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2848)) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(c)+2840)) = 0
	aG = 0
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	if z == aG {
		goto h
	}
	if uint32(l1) < uint32(z) {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	A = int32(uint32(l1) >> 5)
	B = aH + A&134217472 + A&224
	bo = *(*int64)(unsafe.Add(a, uint32(B)))
	bp = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if bo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bp^-1) == 0 {
		goto h
	}
t:
	aI = *(*int32)(unsafe.Add(a, _consts[9]))
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(l1)>>9)))) = uint8(aJ)
h:
	aK = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2864)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(c)+2856)) = 0
	aL = 0
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	if C == aL {
		goto i
	}
	if uint32(l1) < uint32(C) {
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, _consts[8]))
	D = int32(uint32(l1) >> 5)
	E = aM + D&134217472 + D&224
	bq = *(*int64)(unsafe.Add(a, uint32(E)))
	br = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if bq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(br^-1) == 0 {
		goto i
	}
u:
	aN = *(*int32)(unsafe.Add(a, _consts[9]))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(l1)>>9)))) = uint8(aO)
i:
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2896)) = uint8(aP)
	aQ = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2880)) = uint8(aQ)
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2888)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+2872)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	aR = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2912)) = uint8(aR)
	*(*int64)(unsafe.Add(a, uint32(c)+2904)) = p
	aS = 0
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	if F == aS {
		goto j
	}
	if uint32(l1) < uint32(F) {
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	G = int32(uint32(l1) >> 5)
	H = aT + G&134217472 + G&224
	bs = *(*int64)(unsafe.Add(a, uint32(H)))
	bt = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if bs&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bt^-1) == 0 {
		goto j
	}
v:
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(l1)>>9)))) = uint8(aV)
j:
	U = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(U+-1) {
		goto w
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+432))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) != 1 {
		goto c
	}
x:
	J = 72
	K = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[3]))))
	k = K * 12
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	if uint32(a4) <= uint32(h) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4]))) = h + L
	a5 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(h)>>4)))) = uint8(J)
	g = h
z:
	i = u + g
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	Y = 4643985272004935680
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	N = b + 208
	e = *(*float64)(unsafe.Add(a, uint32(N)))
	aa = *(*int64)(unsafe.Add(a, uint32(N)+8))
	ab = aa + -1
	if 3 < uint64(ab) {
		goto d
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto A
	}
	ac = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ac) {
		goto B
	}
	ad = ac
C:
	j = ad
k:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	R = ba + g
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	if j == 0 {
		goto D
	}
	af = j
E:
	*(*int64)(unsafe.Add(a, uint32(R+a9)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	ag = 4643985272004935680
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(g)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	bF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bF
	Fn798(m, b+480, b+192, b+176, b+160, b+144)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	bG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bH
	Fn1015(m, b+336, b+128, b+112, b+96, b+80)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	Fn2530(m, b+64)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	Fn2532(m, 42, 67560)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ak = float64(1)
	goto q
c:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bN = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = base.F64_convert_i32_u(base.B2i32(aX == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bN) == 0))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = r
	an = float64(0)
	if base.F64_gt(r, an)|base.F64_lt(r, an) != 0 {
		goto F
	}
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2928)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bw
	bO = *(*float64)(unsafe.Add(a, uint32(c)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bO
F:
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(V+-1) {
		goto G
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+480))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		goto e
	}
b:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 2560
	return
w:
	if U == 0 {
		goto c
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bv
	aW = Fn2518(m, b+224)
	a = m.M
	if aW != 0 {
		goto x
	}
	goto c
e:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	Fn2643(m, b+2544, b+32, 87920, 1401920)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	W = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = W
	*(*float64)(unsafe.Add(a, uint32(l2))) = aq
	if base.I32_wrap_i64(W) == 7 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4607182418800017408
I:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	Fn110(m, b+448, l1, b+16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+448))
	q = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = ar
	if 2 <= uint64(q+-1) {
		goto J
	}
	t = ar
K:
	as = float64(0)
	if base.F64_gt(t, as)|base.F64_lt(t, as) == 1 {
		goto l
	}
	goto b
G:
	if V == 0 {
		goto e
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	aY = Fn2518(m, b+48)
	a = m.M
	if aY != 0 {
		goto b
	}
	goto e
l:
	a2 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2928)) = uint8(a2)
	*(*int64)(unsafe.Add(a, uint32(c)+2920)) = 4607182418800017408
	goto b
J:
	if q == 0 {
		goto b
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	a1 = Fn2518(m, b)
	a = m.M
	if a1 == 0 {
		goto b
	}
	goto l
H:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 2
	I = base.I32_trunc_sat_f64_u(aq)
	if I != 0 {
		goto L
	}
	s = float64(0)
M:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = s
	if I == 0 {
		t = s
		goto K
	}
	goto I
L:
	s = float64(1)
	goto M
y:
	a6 = Fn2534(m, L, J)
	a = m.M
	g = a6
	goto z
d:
	j = aa<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
A:
	if base.F64_ge(e, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	Q = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
O:
	j = base.I64_extend_i32_u(Q) | -2212217395085312
	goto k
B:
	ad = 9221120237041090560
	goto C
m:
	a7 = 0
	O = Fn2512(m, a7, 4)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	l = O + a8
	ae = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l))) = base.F64_lt(e, float64(0))
	if uint64(ae) < 4294967296 {
		goto P
	}
	P = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	Q = O
	goto O
P:
	P = 1
	goto Q
D:
	af = -2243003720663040
	goto E
}
func Fn132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var D, b, E, F, G, H, d, I, J, K, L, h, i, N, O, P int32
	var Q, R, S, T, U, j, k, l, V, W, X, Y, Z, aa, ab, ac int32
	var c, n, ad, ae, o, f, p, af, ag, ah, ai, q, aj, ak, al, am int64
	var an, ao, ap, r, s, aq, ar, as, at, au, av, aw, t, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, aG, u, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, v, w, bh, x, y, z, A, e, B, g, C float64
	D = m.G0
	b = D - 2656
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+592)) < 131073 {
		goto c
	}
	Fn935(m, b+592)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if n != 7 {
		goto h
	}
	be = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(be) == 0 {
		goto b
	}
h:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	Fn2643(m, b+2640, b+448, 87976, 1441808)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bf
	o = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	d = H + l1
	bg = *(*float64)(unsafe.Add(a, uint32(d)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bg
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = o
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	af = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	ag = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	Fn1720(m, b+480, b+432, b+416, b+400, b+384)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(q+-1) {
		goto i
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	Fn788(m, l0, l1, b+64, b+48, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
j:
	m.G0 = b + 2656
	return
a:
	return
d:
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	Fn2643(m, b+2640, b+352, 68440, 1441880)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = an
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bh
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	Fn2643(m, b+528, b+336, 68440, 1441952)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+544))
	r = *(*int64)(unsafe.Add(a, uint32(b)+536))
	y = *(*float64)(unsafe.Add(a, uint32(b)+528))
	s = *(*int64)(unsafe.Add(a, uint32(b)+552))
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
	O = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+2928)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(d)+2920)) = 0
	au = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l5))) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aw
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	if base.I32_wrap_i64(t) == 0 {
		goto l
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	Fn1562(m, b+2640, b+288, 87904, b+272, 1442024, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	Fn133(m, b+2640, l1, b+256, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if 1 < uint64(u+-1) {
		goto m
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto f
	}
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aT
	Fn2643(m, b+496, b+160, 88040, 1442168)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if Y == 0 {
		goto n
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	Fn1562(m, b+2640, b+144, 88040, b+128, 1442240, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	Fn134(m, l0, l1, b+112, b+96, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto j
i:
	if q == 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	J = Fn2518(m, b+368)
	a = m.M
	if J == 0 {
		goto b
	}
	goto d
k:
	h = base.I32_wrap_i64(r)
	i = base.I32_wrap_i64(s)
	if i&-129 != 67 {
		goto o
	}
	if h&-129 == 67 {
		goto p
	}
o:
	if i != h {
		goto b
	}
	if base.I32_trunc_sat_f64_u(x) != base.I32_trunc_sat_f64_u(y) {
		goto b
	}
	goto e
p:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	N = Fn2625(m, b+320, b+304)
	a = m.M
	if N == 0 {
		goto b
	}
	goto e
l:
	Fn2532(m, 42, 67560)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if n != 9 {
		goto q
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	Fn1130(m, b+512, b+192)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
r:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aN == 1 {
		j = b + 512
		goto s
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	Fn1032(m, b+2640, b+176)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = b + 2640
s:
	e = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
u:
	if l&131072 == 0 {
		goto b
	}
	V = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+2928)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(d)+2920)) = 4607182418800017408
	goto b
m:
	if u == 0 {
		goto g
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	R = Fn2518(m, b+224)
	a = m.M
	if R == 0 {
		goto g
	}
	goto f
q:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	Fn2643(m, b+512, b+208, 32800, 1442096)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto r
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		k = 0
		goto v
	}
	B = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), B)), e)
	if base.F64_lt(g, float64(0)) != 0 {
		goto w
	}
	C = g
x:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
v:
	l = k
	goto u
w:
	C = base.F64_add(g, B)
	goto x
n:
	Fn2532(m, 42, 67560)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn170(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var by, b, bz, bA, bB, g, l, H, bC, ao, bD, ap, aq, I, r, bE int32
	var bF, bG, bH, s, bI, bJ, t, ar, as, at, e, bK, bL, bM, au, bN int32
	var bO, h, bP, n, J, av, K, bQ, bR, bS, L, N, O, bT, bU, aw int32
	var ax, bV, ay, bW, az, aA, P, u, bX, bY, bZ, b0, v, b1, b2, w int32
	var aB, aC, aD, c, aE, b3, aF, b4, b5, i, b6, o, Q, aG, R, b7 int32
	var b8, b9, S, T, U, ca, cb, aH, aI, cc, aJ, cd, aK, aL, V, x int32
	var ce, cf, cg, ch, y, ci, cj, z, aM, aN, aO, ck, aP, cl, aQ, aR int32
	var W, A, cm, cn, co, cp, B, cq, cr, C, aS, aT, aU, f, cs, ct int32
	var cu, aV, aW, cv, cw, j, cx, p, X, aX, Y, cy, cz, cA, Z, aa int32
	var ab, cB, cC, aY, aZ, cD, a0, cE, a1, a2, ac, D, cF, cG, cH, cI int32
	var E, cJ, cK, F, a3, a4, a5, d, a6, cL, a7, cM, cN, k, cO, q int32
	var ad, a8, ae, cP, cQ, cR, af, ag, ah, cS, cT, a9, ba, cU, cV, cW int32
	var cX, cY, bb, cZ, c0, c1 int32
	var G, c2, c3, bc, c4, bd, ai, be, bf, c5, bg, c6, c7, c8, c9, bh int64
	var bi, bj, da, bk, db, dc, dd, de, df, aj, dg, dh, di, ak, bl, bm int64
	var dj, bn, dk, dl, dm, dn, do, dp, bo, bp, bq, dq, br, dr, ds, dt int64
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, al, bs, bt, dG int64
	var dH, dI, dJ int64
	var dK, bu, am, dL, bv, dM, an, dN, bw, dO, dP, bx float64
	by = m.G0
	b = by - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bz-(b+400)) < 131073 {
		goto c
	}
	Fn935(m, b+400)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
c:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = G
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c3
	Fn2643(m, b+384, b+240, 87936, 1176488)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c4
	if base.I32_wrap_i64(bc) != 7 {
		goto b
	}
	dK = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(dK) != 0 {
		goto b
	}
	bd = 37
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bd
	bu = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bu
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	l = g + l1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l)+480)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3072)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bd
	am = *(*float64)(unsafe.Add(a, uint32(l)+472))
	dL = *(*float64)(unsafe.Add(a, uint32(l)+3064))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bu
	ao = b + 352
	bD = 5
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[3]))))
	I = ap * 12
	r = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	bE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	if uint32(bE) <= uint32(r) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4]))) = r + aq
	bF = *(*int32)(unsafe.Add(a, _consts[6]))
	bG = 7
	*(*uint8)(unsafe.Add(a, uint32(bF+int32(uint32(r)>>4)))) = uint8(bG)
	s = r
f:
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_convert_i32_u(s)
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	t = bJ + s
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(bD)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bI)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 65536
	ar = s + 16
	as = 2147483647
	if uint32(ar) < uint32(as) {
		goto g
	}
	at = as
h:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = at
	bv = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = g + base.I32_trunc_sat_f64_u(bv)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(bC)
	bK = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bK)
	bL = 1793
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(bL)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(H)
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ai
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = dL
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = am
	bM = 5
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bM)
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	if au != 0 {
		goto i
	}
	bN = 0
	bO = m.G0
	h = bO - 32
	m.G0 = h
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[13])))
	J = Fn2603(m, n, n)
	a = m.M
	av = n << 3
	if av == bN {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = *(*int32)(unsafe.Add(a, uint32(K+J)+4))
	base.MemoryCopy(m, K+bQ, K+95976, av)
j:
	if n < 1 {
		goto k
	}
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	L = 95976
	N = bR
	O = bS
l:
	be = *(*int64)(unsafe.Add(a, uint32(O+L)))
	if be&-8796093022208 != -1618481116086272 {
		aw = O
		goto m
	}
	bT = Fn2612(m, base.I32_wrap_i64(be))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_convert_i32_u(bT)
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bf
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bf
	c5 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = c5
	Fn2609(m, J, N, h)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = bU
m:
	ax = N + 1
	if n != ax {
		L = L + 8
		N = ax
		O = aw
		goto l
	}
k:
	m.G0 = h + 32
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(J)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bg
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c8
	Fn1487(m, b+304, b+224, 1061720, b+208)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
n:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	ay = b + 336
	bW = 5
	az = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[3]))))
	P = az * 12
	u = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	bX = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	if uint32(bX) <= uint32(u) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4]))) = u + aA
	bY = *(*int32)(unsafe.Add(a, _consts[6]))
	bZ = 7
	*(*uint8)(unsafe.Add(a, uint32(bY+int32(uint32(u)>>4)))) = uint8(bZ)
	v = u
p:
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ay))) = base.F64_convert_i32_u(v)
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	w = b2 + v
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(bW)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(b1)
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = 65536
	aB = v + 16
	aC = 2147483647
	if uint32(aB) < uint32(aC) {
		goto q
	}
	aD = aC
r:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aD
	dM = *(*float64)(unsafe.Add(a, uint32(b)+336))
	c = g + base.I32_trunc_sat_f64_u(dM)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(c9)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(H)
	aE = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = am
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = am
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bh
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bv
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bh
	b3 = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(b3)
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if aF != 0 {
		goto s
	}
	b4 = 0
	b5 = m.G0
	i = b5 - 32
	m.G0 = i
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[15])))
	Q = Fn2603(m, o, o)
	a = m.M
	aG = o << 3
	if aG == b4 {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = *(*int32)(unsafe.Add(a, uint32(R+Q)+4))
	base.MemoryCopy(m, R+b7, R+96032, aG)
t:
	if o < 1 {
		goto u
	}
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	S = 96032
	T = b8
	U = b9
v:
	bi = *(*int64)(unsafe.Add(a, uint32(U+S)))
	if bi&-8796093022208 != -1618481116086272 {
		aH = U
		goto w
	}
	ca = Fn2612(m, base.I32_wrap_i64(bi))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_convert_i32_u(ca)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bj
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bj
	da = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = da
	Fn2609(m, Q, T, i)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = cb
w:
	aI = T + 1
	if o != aI {
		S = S + 8
		T = aI
		U = aH
		goto v
	}
u:
	m.G0 = i + 32
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(Q)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bk
	db = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dd
	Fn1487(m, b+304, b+192, 1061792, b+176)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
x:
	de = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = df
	aJ = b + 304
	cd = 2
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[3]))))
	V = aK * 12
	x = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	ce = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	if uint32(ce) <= uint32(x) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4]))) = x + aL
	cf = *(*int32)(unsafe.Add(a, _consts[6]))
	cg = 7
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(x)>>4)))) = uint8(cg)
	y = x
z:
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_convert_i32_u(y)
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	z = cj + y
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(cd)
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(ci)
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = 65536
	aM = y + 16
	aN = 2147483647
	if uint32(aM) < uint32(aN) {
		goto A
	}
	aO = aN
B:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aO
	aj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	dg = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dh
	an = *(*float64)(unsafe.Add(a, uint32(b)+384))
	di = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = di
	dN = *(*float64)(unsafe.Add(a, uint32(l)+3064))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3072)))
	aP = b + 368
	cl = 5
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[3]))))
	W = aQ * 12
	A = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	cm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5])))
	if uint32(cm) <= uint32(A) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4]))) = A + aR
	cn = *(*int32)(unsafe.Add(a, _consts[6]))
	co = 7
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(A)>>4)))) = uint8(co)
	B = A
D:
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_convert_i32_u(B)
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[1]))
	C = cr + B
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(cl)
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(cq)
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 65536
	aS = B + 16
	aT = 2147483647
	if uint32(aS) < uint32(aT) {
		goto E
	}
	aU = aT
F:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aU
	bw = *(*float64)(unsafe.Add(a, uint32(b)+368))
	f = g + base.I32_trunc_sat_f64_u(bw)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ck)
	cs = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cs)
	ct = 1793
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(ct)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aj)
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ak
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = dN
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = an
	cu = 5
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cu)
	aV = base.I32_wrap_i64(aj)
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	if aW != 0 {
		goto G
	}
	cv = 0
	cw = m.G0
	j = cw - 32
	m.G0 = j
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[18])))
	X = Fn2603(m, p, p)
	a = m.M
	aX = p << 3
	if aX == cv {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	cy = *(*int32)(unsafe.Add(a, uint32(Y+X)+4))
	base.MemoryCopy(m, Y+cy, Y+96088, aX)
H:
	if p < 1 {
		goto I
	}
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = 96088
	aa = cz
	ab = cA
J:
	bl = *(*int64)(unsafe.Add(a, uint32(ab+Z)))
	if bl&-8796093022208 != -1618481116086272 {
		aY = ab
		goto K
	}
	cB = Fn2612(m, base.I32_wrap_i64(bl))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_convert_i32_u(cB)
	bm = 72
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bm
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bm
	dj = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = dj
	Fn2609(m, X, aa, j)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = cC
K:
	aZ = aa + 1
	if p != aZ {
		Z = Z + 8
		aa = aZ
		ab = aY
		goto J
	}
I:
	m.G0 = j + 32
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(X)
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	dk = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dm
	Fn1487(m, b+304, b+160, 1061864, b+144)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
L:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+376))
	a0 = b + 304
	cE = 5
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[3]))))
	ac = a1 * 12
	D = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
	cF = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5])))
	if uint32(cF) <= uint32(D) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4]))) = D + a2
	cG = *(*int32)(unsafe.Add(a, _consts[6]))
	cH = 7
	*(*uint8)(unsafe.Add(a, uint32(cG+int32(uint32(D)>>4)))) = uint8(cH)
	E = D
N:
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_convert_i32_u(E)
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[1]))
	F = cK + E
	*(*uint16)(unsafe.Add(a, uint32(F)+2)) = uint16(cE)
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(cJ)
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = 65536
	a3 = E + 16
	a4 = 2147483647
	if uint32(a3) < uint32(a4) {
		goto O
	}
	a5 = a4
P:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a5
	do = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dp
	dO = *(*float64)(unsafe.Add(a, uint32(b)+352))
	d = g + base.I32_trunc_sat_f64_u(dO)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(dn)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aV)
	a6 = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(a6)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = an
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = an
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bo
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = bw
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = bo
	cL = 5
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cL)
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	if a7 != 0 {
		goto Q
	}
	cM = 0
	cN = m.G0
	k = cN - 32
	m.G0 = k
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[20])))
	ad = Fn2603(m, q, q)
	a = m.M
	a8 = q << 3
	if a8 == cM {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	cP = *(*int32)(unsafe.Add(a, uint32(ae+ad)+4))
	base.MemoryCopy(m, ae+cP, ae+96144, a8)
R:
	if q < 1 {
		goto S
	}
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[1]))
	af = 96144
	ag = cQ
	ah = cR
T:
	bp = *(*int64)(unsafe.Add(a, uint32(ah+af)))
	if bp&-8796093022208 != -1618481116086272 {
		a9 = ah
		goto U
	}
	cS = Fn2612(m, base.I32_wrap_i64(bp))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = base.F64_convert_i32_u(cS)
	bq = 72
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bq
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bq
	dq = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = dq
	Fn2609(m, ad, ag, k)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = cT
U:
	ba = ag + 1
	if q != ba {
		af = af + 8
		ag = ba
		ah = a9
		goto T
	}
S:
	m.G0 = k + 32
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(ad)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	dr = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dt
	Fn1487(m, b+304, b+128, 1061936, b+112)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
V:
	du = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dx
	Fn1562(m, b+304, b+96, 4208, b+80, 1062008, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cW == 0 {
		goto W
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	Fn1562(m, b+304, b+64, 87936, b+48, 1176560, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dF
	Fn2643(m, b+304, b+32, 87824, 1176632)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	bs = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bs
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l2))) = bs
	bt = al & 4294967295
	if bt != 7 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	dP = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = base.I32_trunc_sat_f64_u(dP)
	if bb != 0 {
		goto Y
	}
	bx = float64(0)
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bx
	if bb != 0 {
		goto d
	}
b:
	m.G0 = b + 2448
	return
a:
	return
aa:
	Fn2532(m, 42, 67560)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn2532(m, 42, 67560)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bH = Fn2534(m, aq, 7)
	a = m.M
	s = bH
	goto f
g:
	at = ar
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(au)
	goto n
o:
	b0 = Fn2534(m, aA, 7)
	a = m.M
	v = b0
	goto p
q:
	aD = aB
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(aF)
	goto x
y:
	ch = Fn2534(m, aL, 7)
	a = m.M
	y = ch
	goto z
A:
	aO = aM
	goto B
C:
	cp = Fn2534(m, aR, 7)
	a = m.M
	B = cp
	goto D
E:
	aU = aS
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aW)
	goto L
M:
	cI = Fn2534(m, a2, 7)
	a = m.M
	E = cI
	goto N
O:
	a5 = a3
	goto P
Q:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(a7)
	goto V
d:
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dJ
	Fn1562(m, b+304, b+16, 87936, b, 1176704, 1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
X:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	if bt == 0 {
		goto aa
	}
	goto d
Y:
	bx = float64(1)
	goto Z
}
func Fn206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aX, b, aY, aZ, e, d, a0, y, j, a1, a2, c, L, z, a3, a4 int32
	var a5, N, a6, O, k, o, P, Q, A, p, a7, a8, a9, ba, l, bb int32
	var R, q, S, T, bc, U, bd, B, V, W, be, bf, X, bg, bh, Y int32
	var bi, Z, aa, bj, bk, bl, bm, ab, r, bn, s, C, bo, ac, ad, ae int32
	var bp, bq, af, br, ag, ah, D, t, bs, bt, bu, bv, u, bw, bx, v int32
	var ai, aj, ak, w, al, am, by, an, bz, bA, g, bB, n, E, ao, F int32
	var bC, bD, bE, G, H, I, bF, bG, ap, aq, bH, bI, bJ int32
	var h, ar, as, at, bK, bL, bM, bN, bO, au, i, av, aw, bP, bQ, bR int64
	var bS, bT, bU, ax, ay, J, bV, bW, az, aA, aB, aC, aD, x, aE, aF int64
	var aG, aH, aI, aJ, bX, K, bY, bZ, b0, b1, b2, aK, b3, b4, aL, b5 int64
	var b6, b7, aM, aN, aO, b8, b9, ca, aP, aQ, cb, aR, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, aS int64
	var cp, cq, cr, cs, ct, cu, cv, aT, f, aU, cw, cx, aV, cy, cz, cA float64
	var aW float64
	aX = m.G0
	b = aX - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aY-(b+512)) < 131073 {
		goto e
	}
	Fn935(m, b+512)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	cp = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	as = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	cq = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = cq
	at = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	cr = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	bK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bM
	Fn204(m, b+384, b+304, b+288, b+272)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cs = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = cs
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = base.I64_extend_i32_u(y)
	if y != 33 {
		goto l
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bO
	j = b + 368
	a1 = 0
	a2 = m.G0
	c = a2 - 48
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	ct = *(*float64)(unsafe.Add(a, uint32(b+256)))
	z = L + base.I32_trunc_sat_f64_u(ct)
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a3 == a1 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if a4 != 0 {
		goto n
	}
m:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = au
b:
	aw = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw
	bP = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bP
	N = base.I32_wrap_i64(aw)
	if N == 33 {
		goto o
	}
	if N != 6 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665034322607079424
f:
	m.G0 = c + 48
	bS = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bT
	a6 = Fn2624(m, b+240, 7560, 8)
	a = m.M
	O = base.B2i32(a6 == 0)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(O)
	bU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bU
	ax = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ax
	cv = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_eq(cv, float64(0)) != 0 {
		goto g
	}
	ay = 37
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ay
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(l1)
	o = e + k
	aT = *(*float64)(unsafe.Add(a, uint32(o)+3336))
	J = int64(*(*uint8)(unsafe.Add(a, uint32(o)+3344)))
	if J != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(aT) != 0 {
		goto h
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[3]))))
	A = P * 12
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if uint32(a7) <= uint32(p) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4]))) = p + Q
	a8 = *(*int32)(unsafe.Add(a, _consts[6]))
	a9 = 72
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(p)>>4)))) = uint8(a9)
	l = p
s:
	bb = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	q = R + l
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 4
	S = l + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	base.MemoryFill(m, R+S, int32(0), int32(32))
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bW
	T = b + 192
	f = *(*float64)(unsafe.Add(a, uint32(T)))
	az = *(*int64)(unsafe.Add(a, uint32(T)+8))
	aA = az + -1
	if 3 < uint64(aA) {
		goto c
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	aB = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aB) {
		goto u
	}
	aC = aB
v:
	x = aC
i:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	X = bf + l
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	if x == 0 {
		goto w
	}
	aE = x
x:
	*(*int64)(unsafe.Add(a, uint32(X+be)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(e+l))) = 1
	aF = 4678158093396213760
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(l)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aH
	aI = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aI
	aJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	bX = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	Fn1400(m, b+384, b+176, b+160, b+144)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+384))
	K = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(o)+3344)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(o)+3336)) = aU
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto d
	}
	bh = 0
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	if Y == bh {
		goto d
	}
	if uint32(k) < uint32(Y) {
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, _consts[8]))
	Z = int32(uint32(k) >> 5)
	aa = bi + Z&134217472 + Z&224
	bY = *(*int64)(unsafe.Add(a, uint32(aa)))
	bZ = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if bY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(bZ^-1) == 0 {
		goto d
	}
y:
	bj = *(*int32)(unsafe.Add(a, _consts[9]))
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(bj+int32(uint32(k)>>9)))) = uint8(bk)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aU
g:
	cw = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = cw
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b3
	Fn2643(m, b+480, b+128, 90864, 1150568)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ab = 0
	cx = *(*float64)(unsafe.Add(a, uint32(l3)))
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b4 == 7 {
		goto z
	}
	r = ab
A:
	if r == 0 {
		s = ab
		goto B
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(e+r)+6)))
	s = bn
B:
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+488)))
	aV = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if s == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(e+s<<2&28)+uint32(_consts[21])))
	if int32(uint32(C)>>16) != s {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e+r)+12))
	ac = e + bo
	ad = C & 65535
	ae = ad << 3
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b5
	cy = *(*float64)(unsafe.Add(a, uint32(ac+ae+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = cy
C:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aM
	cz = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = cz
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aO
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b8
	Fn2643(m, b+432, b+96, 4392, 1150712)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ca
	af = b + 400
	br = 2
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[3]))))
	D = ag * 12
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	bs = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	if uint32(bs) <= uint32(t) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4]))) = t + ah
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	bu = 7
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(t)>>4)))) = uint8(bu)
	u = t
E:
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_convert_i32_u(u)
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	v = bx + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(br)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bw)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	ai = u + 16
	aj = 2147483647
	if uint32(ai) < uint32(aj) {
		goto F
	}
	ak = aj
G:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ak
	cA = *(*float64)(unsafe.Add(a, uint32(b)+400))
	w = e + base.I32_trunc_sat_f64_u(cA)
	al = base.B2i32(aL == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aV) == 0)
	if al != 0 {
		goto H
	}
	am = base.I32_wrap_i64(aL)
I:
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(am)
	if al != 0 {
		goto J
	}
	aW = aV
K:
	*(*float64)(unsafe.Add(a, uint32(w)+24)) = aW
	by = 1
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(by)
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	if an != 0 {
		goto L
	}
	bz = 0
	bA = m.G0
	g = bA - 32
	m.G0 = g
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[23])))
	E = Fn2603(m, n, n)
	a = m.M
	ao = n << 3
	if ao == bz {
		goto M
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = *(*int32)(unsafe.Add(a, uint32(F+E)+4))
	base.MemoryCopy(m, F+bC, F+91744, ao)
M:
	if n < 1 {
		goto N
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	G = 91744
	H = bD
	I = bE
O:
	aP = *(*int64)(unsafe.Add(a, uint32(I+G)))
	if aP&-8796093022208 != -1618481116086272 {
		ap = I
		goto P
	}
	bF = Fn2612(m, base.I32_wrap_i64(aP))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(bF)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aQ
	cb = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = cb
	Fn2609(m, E, H, g)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = bG
P:
	aq = H + 1
	if n != aq {
		G = G + 8
		H = aq
		I = ap
		goto O
	}
N:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(E)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	cc = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ce
	Fn1487(m, b+384, b+80, 1060280, b+64)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
Q:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ch
	Fn1720(m, b+384, b+48, b+32, b+16, b)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bJ == 0 {
		goto R
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = co
S:
	m.G0 = b + 2560
	return
a:
	return
l:
	O = base.B2i32(y != 6)
	goto q
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i = *(*int64)(unsafe.Add(a, uint32(L+a5)))
	if i == 0 {
		av = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = av
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = av
		goto b
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		goto b
	}
	if i&4398046511104 != 0 {
		Fn2513(m, c+32, i)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665051914793123840
	goto f
o:
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bR
	Fn1314(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	cu = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cu))
	goto f
h:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b2
	Fn1738(m, b+416, b+224, b+208)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto g
r:
	ba = Fn2534(m, Q, 72)
	a = m.M
	l = ba
	goto s
c:
	x = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto i
t:
	if base.F64_ge(f, float64(0)) == 0 {
		goto T
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
T:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	W = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
U:
	x = base.I64_extend_i32_u(W) | -2212217395085312
	goto i
u:
	aC = 9221120237041090560
	goto v
k:
	bc = 0
	U = Fn2512(m, bc, 4)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	B = U + bd
	aD = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(f, float64(0))
	if uint64(aD) < 4294967296 {
		goto V
	}
	V = 2
W:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = V
	W = U
	goto U
V:
	V = 1
	goto W
w:
	aE = -2243003720663040
	goto x
z:
	r = base.I32_trunc_sat_f64_u(cx)
	goto A
j:
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b7
	Fn1556(m, b+384, b+112, 91624, 1150640)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto C
D:
	bv = Fn2534(m, ah, 7)
	a = m.M
	u = bv
	goto E
F:
	ak = ai
	goto G
H:
	am = -61
	goto I
J:
	aW = float64(0)
	goto K
L:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(an)
	goto Q
R:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto S
}
func Fn286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aq, b, ar, as, l, d, at, au, av, aw, q, ax, ay, az, aA, aB int32
	var r, s, t, n, h, aC, aD, aE, g, i, u, aF, v, aG, o, w int32
	var x, aH, aI, y, z, aJ, A, aK, p, B, C, aL, D, aM, aN, aO int32
	var aP, aQ, aR int32
	var c, E, aS, aT, aU, F, aV, aW, G, aX, aY, aZ, H, a0, a1, I int64
	var a2, a3, a4, a5, J, K, L, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var N, O, P, Q, bf, bg, bh, bi, bj, bk, bl, bm, bn, R, S, T int64
	var U, V, j, W, bo, bp, X, Y, Z, aa, ab, k, ac, ad, ae, af int64
	var bq, br, bs, bt, bu, bv, bw, ag, ah, bx, by, ai, bz, bA, bB, aj int64
	var ak, bC, bD, al int64
	var bE, am, an, bF, bG, ao, ap, bH, bI, bJ, bK, e, f, bL float64
	aq = m.G0
	b = aq - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ar-(b+752)) < 131073 {
		goto f
	}
	Fn935(m, b+752)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	d = l + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	aS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aU
	Fn1717(m, b+608, b+496, b+480)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(F+-1) {
		goto m
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+608))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) != 1 {
		goto b
	}
c:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aR == 0 {
		goto n
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
o:
	m.G0 = b + 2800
	return
a:
	return
b:
	bF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bF
	G = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	aX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aZ
	Fn1738(m, b+592, b+448, b+432)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	q = l + aw
	H = int64(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = H
	bG = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bG
	if H != 6 {
		goto p
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a1
	Fn1538(m, b+576, b+320)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(I+-1) {
		goto q
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto g
	}
h:
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bl
	bK = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bK
	r = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	s = 72
	t = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[3]))))
	n = r * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	if uint32(aC) <= uint32(h) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4]))) = h + t
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(h)>>4)))) = uint8(s)
	g = h
s:
	i = l + g
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bn
	u = b + 192
	e = *(*float64)(unsafe.Add(a, uint32(u)))
	R = *(*int64)(unsafe.Add(a, uint32(u)+8))
	S = R + -1
	if 3 < uint64(S) {
		goto d
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto t
	}
	T = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(T) {
		goto u
	}
	U = T
v:
	j = U
i:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	y = aI + g
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	if j == 0 {
		goto w
	}
	W = j
x:
	*(*int64)(unsafe.Add(a, uint32(y+aH)+16)) = W
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bp
	z = b + 176
	f = *(*float64)(unsafe.Add(a, uint32(z)))
	X = *(*int64)(unsafe.Add(a, uint32(z)+8))
	Y = X + -1
	if 3 < uint64(Y) {
		goto e
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto y
	}
	Z = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(Z) {
		goto z
	}
	aa = Z
A:
	k = aa
j:
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	D = aL + g
	*(*int32)(unsafe.Add(a, uint32(D))) = 2
	if k == 0 {
		goto B
	}
	ac = k
C:
	*(*int64)(unsafe.Add(a, uint32(D+8)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(g)
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ae
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	bq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	bs = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	Fn1169(m, b+672, b+160, b+144, b+128)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
D:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bu
E:
	aN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aN != 32 {
		goto F
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bw
	ag = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn1452(m, b+592, b+32, b+16, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
m:
	if F == 0 {
		goto b
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aW
	au = Fn2518(m, b+464)
	a = m.M
	if au != 0 {
		goto c
	}
	goto b
p:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	Fn2643(m, b+592, b+416, 69336, 1474064)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bI
	N = *(*int64)(unsafe.Add(a, uint32(b)+600))
	bJ = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bJ
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = O
	P = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = N
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	bf = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = N
	bg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	bi = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bk
	Fn2470(m, b+688, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto E
g:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a5
	Fn2643(m, b+656, b+288, 69336, 1218320)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bH
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = K
	L = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	ba = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	Fn2470(m, b+672, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto D
q:
	if I == 0 {
		goto h
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	ax = Fn2518(m, b+304)
	a = m.M
	if ax == 0 {
		goto h
	}
	goto g
r:
	aE = Fn2534(m, t, s)
	a = m.M
	g = aE
	goto s
d:
	j = R<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto i
t:
	if base.F64_ge(e, float64(0)) == 0 {
		goto G
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
G:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	x = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
H:
	j = base.I64_extend_i32_u(x) | -2212217395085312
	goto i
u:
	U = 9221120237041090560
	goto v
k:
	aF = 0
	v = Fn2512(m, aF, 4)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	o = v + aG
	V = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(o))) = base.F64_lt(e, float64(0))
	if uint64(V) < 4294967296 {
		goto I
	}
	w = 2
J:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	x = v
	goto H
I:
	w = 1
	goto J
w:
	W = -2243003720663040
	goto x
e:
	k = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
y:
	if base.F64_ge(f, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
K:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	C = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
L:
	k = base.I64_extend_i32_u(C) | -2212217395085312
	goto j
z:
	aa = 9221120237041090560
	goto A
l:
	aJ = 0
	A = Fn2512(m, aJ, 4)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	p = A + aK
	ab = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(p))) = base.F64_lt(f, float64(0))
	if uint64(ab) < 4294967296 {
		goto M
	}
	B = 2
N:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	C = A
	goto L
M:
	B = 1
	goto N
B:
	ac = -2243003720663040
	goto C
F:
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	Fn2643(m, b+592, b+112, 31232, 1474136)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bL
	ai = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	bz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	Fn1720(m, b+592, b+96, b+80, b+64, b+48)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
n:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto o
}
func Fn298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, b, ae, af, l, z, n, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, A, au, B, C, o, g, av, aw, ax, ay, h int32
	var az, aA, i, D, E, F, e, aB, aC, G, aD, aE, d, aF, f, p int32
	var H, q, aG, aH, aI, r, s, t, aJ, aK, I, J, aL, aM, aN int32
	var c, aO, aP, K, L, aQ, aR, u, aS, aT, N, O, P, Q, j, aU int64
	var aV, aW, aX, aY, R, v, aZ, a0, S, T, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, U, V, bc, W, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, X int64
	var w, Y, x, Z, bq, aa, ab, br, y, bs, k, ac, bt, bu float64
	ad = m.G0
	b = ad - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+512)) < 131073 {
		goto e
	}
	Fn935(m, b+512)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	z = l + l1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(z)+32)))
	w = *(*float64)(unsafe.Add(a, uint32(z)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = base.I64_extend_i32_u(n) & 255
	if 1 < uint32((n+-1)&255) {
		goto i
	}
	Y = float64(0)
	if base.F64_gt(w, Y)|base.F64_lt(w, Y) != 1 {
		goto c
	}
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aN == 0 {
		goto j
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
k:
	m.G0 = b + 2576
	return
a:
	return
c:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	L = 4682012981163196416
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	Fn1541(m, b+496, b+304, -731454806)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	Fn2643(m, b+2560, b+288, 86768, 1314152)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = x
	if 1 < uint64(u+-1) {
		goto l
	}
	Z = float64(0)
	if base.F64_gt(x, Z)|base.F64_lt(x, Z) != 1 {
		goto d
	}
	goto b
i:
	if n&255 == 0 {
		goto c
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aP
	ag = Fn2518(m, b+320)
	a = m.M
	if ag != 0 {
		goto b
	}
	goto c
d:
	N = 4682012981163196416
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	Fn1541(m, b+2560, b+256, -731454806)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Fn2643(m, b+2560, b+240, 106096, 1314224)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bq
	j = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	aU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aU
	if 1 < uint64(j+-1) {
		goto m
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+480))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto f
	}
g:
	bs = *(*float64)(unsafe.Add(a, uint32(b)+496))
	k = bs
n:
	v = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = k
	if 1 < uint64(v+-1) {
		goto o
	}
	ac = float64(0)
	if base.F64_gt(k, ac)|base.F64_lt(k, ac) == 1 {
		goto h
	}
	goto b
l:
	if u == 0 {
		goto d
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	aj = Fn2518(m, b+272)
	a = m.M
	if aj != 0 {
		goto b
	}
	goto d
f:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	Fn2643(m, b+2560, b+208, 86024, 1314296)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if base.B2i32(R == 0) == 0 {
		goto p
	}
	y = float64(0)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = y
	k = y
	goto n
m:
	if j == 0 {
		goto g
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	am = Fn2518(m, b+224)
	a = m.M
	if am == 0 {
		goto g
	}
	goto f
p:
	br = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	y = base.F64_convert_i32_u(base.B2i32(R != 7) | base.B2i32(base.I32_trunc_sat_f64_u(br) != 0))
	goto q
h:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	T = 4682012981163196416
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	Fn1541(m, b+464, b+176, -731454806)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	Fn2643(m, b+448, b+160, 105904, 1314368)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	Fn2643(m, b+432, b+144, 86024, 1314440)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	Fn2643(m, b+416, b+128, 106112, 1314512)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	Fn1724(m, b+2560, b+112, b+96)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	A = b + 400
	au = 3
	B = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[3]))))
	o = B * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if uint32(av) <= uint32(g) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4]))) = g + C
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = 7
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(g)>>4)))) = uint8(ax)
	h = g
s:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(h)
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	i = aA + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(au)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(az)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	D = h + 16
	E = 2147483647
	if uint32(D) < uint32(E) {
		goto t
	}
	F = E
u:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	bu = *(*float64)(unsafe.Add(a, uint32(b)+400))
	e = l + base.I32_trunc_sat_f64_u(bu)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bb)
	aB = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(aB)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bt
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4682016829453893632
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4682029473837613056
	aC = 3
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aC)
	G = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	if G != 0 {
		goto v
	}
	aD = 0
	aE = m.G0
	d = aE - 32
	m.G0 = d
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[27])))
	p = Fn2603(m, f, f)
	a = m.M
	H = f << 3
	if H == aD {
		goto w
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = *(*int32)(unsafe.Add(a, uint32(q+p)+4))
	base.MemoryCopy(m, q+aG, q+106176, H)
w:
	if f < 1 {
		goto x
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	r = 106176
	s = aH
	t = aI
y:
	U = *(*int64)(unsafe.Add(a, uint32(t+r)))
	if U&-8796093022208 != -1618481116086272 {
		I = t
		goto z
	}
	aJ = Fn2612(m, base.I32_wrap_i64(U))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aJ)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = V
	bc = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bc
	Fn2609(m, p, s, d)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	I = aK
z:
	J = s + 1
	if f != J {
		r = r + 8
		s = J
		t = I
		goto y
	}
x:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(p)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	bd = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	Fn1487(m, b+2560, b+80, 1068920, b+64)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
A:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	Fn1720(m, b+2560, b+48, b+32, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
o:
	if v == 0 {
		goto b
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	ao = Fn2518(m, b+192)
	a = m.M
	if ao == 0 {
		goto b
	}
	goto h
r:
	ay = Fn2534(m, C, 7)
	a = m.M
	h = ay
	goto s
t:
	F = D
	goto u
v:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(G)
	goto A
j:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto k
}
func Fn303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ay, b, az, aA, aB, aC, aD, r, B, C, s, j, aE, aF, aG, aH int32
	var g, aI, D, k, E, aJ, h, t, aK, c, F, aL, G, u, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, l, H, I, J, aU, aV, K, aW, L, N int32
	var aX, aY, aZ, O, a0, P, Q, v, n, a1, a2, a3, a4, o, a5, a6 int32
	var p, R, S, T, q, a7, a8, U, a9, ba, d, bb, i, w, V, x int32
	var bc, bd, be, y, z, A, bf, bg, W, X, bh, bi, bj, bk int32
	var f, Y, bl, bm, bn, bo, Z, bp, bq, br, bs, bt, aa, e, ab, ac int64
	var ad, ae, bu, bv, bw, bx, af, by, bz, bA, bB, bC, ag, ah, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, ai, aj, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, ak, al, bZ, am, b0, b1, b2, an, ao, b3 int64
	var b4, b5, b6, b7, b8 int64
	var ap, aq, ar, b9, ca, as, at, cb, au, av, aw, ax, cc float64
	ay = m.G0
	b = ay - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(az-(b+560)) < 131073 {
		goto g
	}
	Fn935(m, b+560)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(Y+-1) {
		goto m
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto h
	}
i:
	Fn2532(m, 42, 106728)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	Fn1297(m, b+544, b+352)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[3]))))
	s = B * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if uint32(aE) <= uint32(j) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = j + C
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	aG = 72
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(j)>>4)))) = uint8(aG)
	g = j
o:
	aI = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	k = D + g
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	E = g + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	base.MemoryFill(m, D+E, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(r+g))) = 0
	ar = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ar
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	bp = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = br
	Fn1116(m, b+480, b+336, b+320)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bt
	h = b + 464
	t = b + 304
	aK = m.G0
	c = aK - 48
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if F == 6 {
		goto p
	}
	if F != 33 {
		goto q
	}
	aL = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	b9 = *(*float64)(unsafe.Add(a, uint32(t)))
	u = G + base.I32_trunc_sat_f64_u(b9)
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if aM == aL {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aN != 0 {
		goto s
	}
r:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aa
f:
	ac = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	Fn1252(m, h, c)
	a = m.M
j:
	m.G0 = c + 48
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(ae+-1) {
		goto t
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+464))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto k
	}
l:
	Fn2532(m, 42, 106440)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if Y == 0 {
		goto i
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	aB = Fn2518(m, b+368)
	a = m.M
	if aB == 0 {
		goto i
	}
	goto h
n:
	aH = Fn2534(m, C, 72)
	a = m.M
	g = aH
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	ca = *(*float64)(unsafe.Add(a, uint32(t)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+base.I32_trunc_sat_f64_u(ca))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[28]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(aR)>>4) & 1)
	goto j
q:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto j
s:
	aO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = *(*int64)(unsafe.Add(a, uint32(G+aO)))
	if e == 0 {
		ab = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ab
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab
		goto f
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto f
	}
	if e&4398046511104 != 0 {
		Fn2513(m, c+32, e)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto f
k:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ar
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	Fn2477(m, b+528, b+272, b+256, b+240, b+224)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if l < 6 {
		goto b
	}
	if l&2147483519 == 67 {
		goto b
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+528))
	H = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cb) != H) == H {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	au = *(*float64)(unsafe.Add(a, uint32(l3)))
	av = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if ah != 1 {
		goto u
	}
	if ag != 1 {
		goto c
	}
	if base.F64_ne(av, au) != 0 {
		goto c
	}
b:
	O = b + 480
	a0 = 2
	P = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[3]))))
	v = P * 12
	n = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	if uint32(a1) <= uint32(n) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4]))) = n + Q
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	a3 = 7
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(n)>>4)))) = uint8(a3)
	o = n
w:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_convert_i32_u(o)
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	p = a6 + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(a0)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(a5)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	R = o + 16
	S = 2147483647
	if uint32(R) < uint32(S) {
		goto x
	}
	T = S
y:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = T
	bX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bY
	cc = *(*float64)(unsafe.Add(a, uint32(b)+544))
	q = r + base.I32_trunc_sat_f64_u(cc)
	a7 = 7
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 0
	a8 = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(a8)
	U = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29])))
	if U != 0 {
		goto z
	}
	a9 = 0
	ba = m.G0
	d = ba - 32
	m.G0 = d
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[30])))
	w = Fn2603(m, i, i)
	a = m.M
	V = i << 3
	if V == a9 {
		goto A
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = *(*int32)(unsafe.Add(a, uint32(x+w)+4))
	base.MemoryCopy(m, x+bc, x+106800, V)
A:
	if i < 1 {
		goto B
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	y = 106800
	z = bd
	A = be
C:
	ak = *(*int64)(unsafe.Add(a, uint32(A+y)))
	if ak&-8796093022208 != -1618481116086272 {
		W = A
		goto D
	}
	bf = Fn2612(m, base.I32_wrap_i64(ak))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(bf)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = al
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = al
	bZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bZ
	Fn2609(m, w, z, d)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	W = bg
D:
	X = z + 1
	if i != X {
		y = y + 8
		z = X
		A = W
		goto C
	}
B:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(w)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b2
	Fn1487(m, b+480, b+64, 1069424, b+48)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
E:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	ao = 4681419794640011264
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ao
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	Fn1296(m, b+480, b+32, b+16, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	m.G0 = b + 2608
	return
t:
	if ae == 0 {
		goto l
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	aS = Fn2518(m, b+288)
	a = m.M
	if aS == 0 {
		goto l
	}
	goto k
c:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bI
	Fn2643(m, b+512, b+176, 328, 1317176)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	K = l + -6
	if 27 < uint32(K) {
		goto d
	}
	if int32(1)<<(uint(K)%32)&134217731 == 0 {
		goto d
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	Fn1282(m, b+432, b+160)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+520))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if aj != 1 {
		goto F
	}
	if ai != 1 {
		goto e
	}
	if base.F64_eq(aw, ax) != 0 {
		goto d
	}
e:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bW
	goto b
u:
	I = base.I32_wrap_i64(ag)
	J = base.I32_wrap_i64(ah)
	if J&-129 != 67 {
		goto G
	}
	if I&-129 == 67 {
		goto H
	}
G:
	if J != I {
		goto c
	}
	if base.I32_trunc_sat_f64_u(av) != base.I32_trunc_sat_f64_u(au) {
		goto c
	}
	goto b
H:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bG
	aU = Fn2625(m, b+208, b+192)
	a = m.M
	if aU != 0 {
		goto b
	}
	goto c
d:
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	Fn1282(m, b+416, b+112)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	Fn1164(m, b+480, b+96, b+80)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto e
F:
	L = base.I32_wrap_i64(ai)
	N = base.I32_wrap_i64(aj)
	if N&-129 != 67 {
		goto I
	}
	if L&-129 == 67 {
		goto J
	}
I:
	if N != L {
		goto e
	}
	if base.I32_trunc_sat_f64_u(aw) == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
	goto e
J:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bO
	aX = Fn2625(m, b+144, b+128)
	a = m.M
	if aX == 0 {
		goto e
	}
	goto d
v:
	a4 = Fn2534(m, Q, 7)
	a = m.M
	o = a4
	goto w
x:
	T = R
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(U)
	goto E
}
func Fn320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, V, k, c, W, X, Y, Z, r, aa, s, t, ab, ac int32
	var u, l, ad, ae, h, af, ag, v, ah, w, x, ai, aj, ak, al, am int32
	var y, an, z, A, ao, ap, B, i, aq, ar, as, at, au, av, C, e int32
	var aw, ax, ay, D, az, aA, aB, aC, aD int32
	var g, E, aE, aF, aG, aH, aI, aJ, F, G, H, aK, aL, aM, aN, I int64
	var aO, aP, aQ, aR, J, K, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6, a7, f, a8, n, L, a9, ba, o, bb, bc, bd int64
	var be, j, bf, bg, bh, bi, N int64
	var bj, bk, O, bl, P, p, Q, d, R, bm, S, bn, q float64
	T = m.G0
	b = T - 2416
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(U-(b+336)) < 131073 {
		goto e
	}
	Fn935(m, b+336)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = k + l1
	bj = *(*float64)(unsafe.Add(a, uint32(c)+2232))
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2240)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = bj
	if E != 1 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aF
n:
	bk = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2240)) = uint8(X)
	O = base.F64_add(bk, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(c)+2232)) = O
	if base.F64_ne(O, float64(0)) != 0 {
		goto b
	}
	Y = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2304)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(c)+2296)) = 0
	Z = 0
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	if r == Z {
		goto f
	}
	if uint32(l1) < uint32(r) {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	s = int32(uint32(l1) >> 5)
	t = aa + s&134217472 + s&224
	aI = *(*int64)(unsafe.Add(a, uint32(t)))
	aJ = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if aI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aJ^-1) == 0 {
		goto f
	}
o:
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(l1)>>9)))) = uint8(ac)
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2224)))
	if u != 7 {
		goto p
	}
	bl = *(*float64)(unsafe.Add(a, uint32(c)+2216))
	if base.I32_trunc_sat_f64_u(bl) == 0 {
		goto b
	}
p:
	P = base.F64_convert_i32_u(l1)
	p = *(*float64)(unsafe.Add(a, uint32(c)+2264))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2272)))
	F = base.I64_extend_i32_u(l)
	if l != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		h = u
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = p
s:
	G = 4679447270779781120
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	aK = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	Fn1562(m, b+2400, b+208, 68536, b+192, 1111256, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2224)))
	h = ae
r:
	af = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2224)) = uint8(af)
	Q = *(*float64)(unsafe.Add(a, uint32(c)+2216))
	*(*int64)(unsafe.Add(a, uint32(c)+2216)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(h) & 255
	ag = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	if v == ag {
		goto g
	}
	if uint32(l1) < uint32(v) {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	w = int32(uint32(l1) >> 5)
	x = ah + w&134217472 + w&224
	aM = *(*int64)(unsafe.Add(a, uint32(x)))
	aN = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if aM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aN^-1) == 0 {
		goto g
	}
t:
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(l1)>>9)))) = uint8(aj)
g:
	ak = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2272)) = uint8(ak)
	I = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2264)) = I
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2256)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c)+2248)) = I
	am = 0
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	if y == am {
		goto h
	}
	if uint32(l1) < uint32(y) {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	z = int32(uint32(l1) >> 5)
	A = an + z&134217472 + z&224
	aO = *(*int64)(unsafe.Add(a, uint32(A)))
	aP = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if aO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aP^-1) == 0 {
		goto h
	}
u:
	ao = *(*int32)(unsafe.Add(a, _consts[9]))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(l1)>>9)))) = uint8(ap)
h:
	B = base.I32_trunc_sat_f64_u(Q)
	i = k + B
	d = float64(0)
v:
	if h&255 == 72 {
		goto w
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	Fn1721(m, b+2400, b+176)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	J = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = R
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = K
	if J != K {
		goto x
	}
	if base.F64_lt(d, R) != 0 {
		goto i
	}
b:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto y
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
z:
	m.G0 = b + 2416
	return
a:
	return
m:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	Fn1020(m, b+2384, b+224)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto n
A:
	Fn2532(m, 42, 67560)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = p
	if l == 0 {
		goto A
	}
	goto s
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	bf = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn1724(m, b+2400, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto v
w:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(d, base.F64_convert_i32_u(av)) == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto j
	}
	e = base.I32_trunc_sat_f64_u(d)
B:
	if 2147483646 < uint32(e) {
		goto k
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aw) <= uint32(e) {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(ax) <= uint32(e) {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = *(*int64)(unsafe.Add(a, uint32(k+ay+e<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto C
	}
	o = 1
	q = base.F64_reinterpret_i64(f)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = q
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = d
	if h&127 != 67 {
		goto D
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	Fn1117(m, b+2400, b+96, b+80)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a1
	goto c
x:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	ar = Fn2637(m, b+160, b+144)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != -1 {
		goto b
	}
	goto i
D:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	Fn1714(m, b+2400, b+128, b+112)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a7
	goto c
j:
	if base.F64_gt(d, float64(0)) != 0 {
		goto E
	}
	C = 0
F:
	e = C
	goto B
E:
	C = -1
	goto F
k:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	Fn1714(m, b+304, b+64, b+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
d:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(B)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	Fn1614(m, b+2400, b+32, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	o = ba
	q = bn
	goto l
C:
	if f&4398046511104 == 0 {
		goto G
	}
	D = b + 2400
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	n = a8
	S = bm
H:
	if base.I32_wrap_i64(n) != 0 {
		o = n
		q = S
		goto l
	}
	goto d
G:
	n = int64(uint64(f)>>43) & 255
	S = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto H
y:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto z
}
func Fn327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, b, ad, ae, af, e, ag, ah, ai, aj, ak, q, f, al, am, c int32
	var r, i, an, ao, ap, s, aq, ar, as, at, au, av, t, u, aw, ax int32
	var ay, v, w, x, az, aA, j, k, l, aB int32
	var g, y, aC, z, aD, aE, aF, aG, aH, A, B, aI, aJ, aK, aL, C int64
	var aM, aN, aO, D, d, E, F, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var G, aY, aZ, H, I, a0, a1, J, K, L, N, n, a2, a3, a4, O int64
	var P, a5, a6, a7, a8, Q, R, a9, ba, S, bb, bc, bd, T, be, bf int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var U, bp, bq, br, bs, V, o, bt, bu, W, X, Y, Z, bv, h, aa float64
	var p, ab, bw float64
	ac = m.G0
	b = ac - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ad-(b+624)) < 131073 {
		goto e
	}
	Fn935(m, b+624)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	U = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	e = af + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2752)))
	bp = *(*float64)(unsafe.Add(a, uint32(e)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	aC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	Fn2643(m, b+560, b+384, 67832, 1454984)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bq
	z = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	aD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	Fn2643(m, b+592, b+368, 70488, 1455056)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aH
	Fn1724(m, b+576, b+352, b+336)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	Fn1714(m, b+560, b+320, b+304)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aL
	Fn2643(m, b+480, b+288, 31232, 1455128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = C
	aM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aM
	q = base.I32_wrap_i64(C)
	if q != 33 {
		goto h
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	f = b + 464
	al = 0
	am = m.G0
	c = am - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	br = *(*float64)(unsafe.Add(a, uint32(b+272)))
	i = r + base.I32_trunc_sat_f64_u(br)
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if an == al {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ao != 0 {
		goto j
	}
i:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
c:
	F = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	aP = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aP
	s = base.I32_wrap_i64(F)
	if s == 33 {
		goto k
	}
	if s != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665034322607079424
f:
	m.G0 = c + 48
	aS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	aq = Fn2624(m, b+256, 7560, 8)
	a = m.M
	o = base.F64_convert_i32_s(aq)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = o
	if base.F64_eq(o, float64(0)) != 0 {
		goto n
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	Fn328(m, b+480, l1, b+240)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+488))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+480))
	G = aW
	W = bt
o:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = W
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aZ
	Fn2643(m, b+480, b+224, 70488, 1455200)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	Fn1724(m, b+480, b+208, b+192)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	Fn1714(m, b+608, b+176, b+160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = U
	X = *(*float64)(unsafe.Add(a, uint32(e)+2840))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2848)))
	if n != 7 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto q
	}
p:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	Fn2643(m, b+528, b+144, 87936, 1455272)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a4
r:
	Y = *(*float64)(unsafe.Add(a, uint32(b)+576))
	O = *(*int64)(unsafe.Add(a, uint32(b)+616))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+608))
	P = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if P != 1 {
		goto s
	}
	if O != 1 {
		goto b
	}
	if base.F64_ne(Y, Z) != 0 {
		goto b
	}
d:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA == 0 {
		goto t
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	j = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k < 6 {
		goto g
	}
	if k&2147483519 == 67 {
		goto g
	}
	bw = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bw) != 0) != 0 {
		l = j
		goto u
	}
g:
	l = b
u:
	bl = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
v:
	m.G0 = b + 2672
	return
a:
	return
h:
	if q == 6 {
		goto w
	}
	V = float64(0)
x:
	o = V
	goto m
j:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int64)(unsafe.Add(a, uint32(r+ap)))
	if d == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		Fn2513(m, c+32, d)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665051914793123840
	goto f
k:
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aR
	Fn1314(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	bs = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bs))
	goto f
w:
	V = float64(1)
	goto x
n:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+560))
	G = aX
	W = bu
	goto o
q:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 0
	goto r
y:
	Fn2532(m, 42, 67560)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	bv = *(*float64)(unsafe.Add(a, uint32(e)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bv
	if Q == 0 {
		goto y
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = R
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	S = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn1170(m, b+512, b+96, b+80, -1554927784)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if bb == 1 {
		v = b + 512
		goto z
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	Fn1032(m, b+400, b+64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	v = b + 400
z:
	h = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
B:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(x | 1024)
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	be = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	bg = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	Fn1562(m, b+480, b+48, 32800, b+32, 1455344, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
s:
	t = base.I32_wrap_i64(O)
	u = base.I32_wrap_i64(P)
	if u&-129 != 67 {
		goto C
	}
	if t&-129 == 67 {
		goto D
	}
C:
	if u != t {
		goto b
	}
	if base.I32_trunc_sat_f64_u(Y) != base.I32_trunc_sat_f64_u(Z) {
		goto b
	}
	goto d
D:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	aw = Fn2625(m, b+128, b+112)
	a = m.M
	if aw != 0 {
		goto d
	}
	goto b
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		w = 0
		goto E
	}
	aa = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aa)), h)
	if base.F64_lt(p, float64(0)) != 0 {
		goto F
	}
	ab = p
G:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
E:
	x = w
	goto B
F:
	ab = base.F64_add(p, aa)
	goto G
t:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	goto v
}
func Fn378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, b, Q, R, S, T, U, i, j, k, V, c, f, r, W, s int32
	var t, l, X, Y, Z, aa, ab, ac, ad, u, ae, af, ag, ah, ai, v int32
	var aj, ak, al, w, am, x, y, an, ao, ap, n, o, p int32
	var d, z, A, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, B int64
	var C, aC, aD, aE, aF, D, aG, aH, aI, aJ, aK, aL, aM, aN, E, F int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, G, aW, aX, aY, aZ, a0, a1, a2 int64
	var H, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, e, g, I, J, bg, h, K, L, bh, bi, N, bj, bk, bl float64
	var bm, O, bn, q, bo, bp, bq float64
	_ = W
	P = m.G0
	b = P - 2560
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+496)) < 131073 {
		goto f
	}
	Fn935(m, b+496)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	A = 4680424186861060096
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	Fn1121(m, b+2544, b+304, b+288)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.F64_eq(be, float64(0)) != 0 {
		goto l
	}
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	Fn2643(m, b+480, b+32, 82768, 1106432)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto m
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto g
	}
	if j&2147483519 == 67 {
		goto g
	}
	bf = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bf) != 0) != 0 {
		k = i
		goto n
	}
g:
	k = b
n:
	ay = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
d:
	m.G0 = b + 2560
	return
a:
	return
l:
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	c = V + l1
	e = *(*float64)(unsafe.Add(a, uint32(c)+1144))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1152)))
	B = base.I64_extend_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = e
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if C != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	if f != 1 {
		goto b
	}
	if base.F64_ne(g, e) != 0 {
		goto b
	}
c:
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a5
	bp = *(*float64)(unsafe.Add(a, uint32(c)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bp
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		goto p
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	n = b + 64
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o < 6 {
		goto h
	}
	if o&2147483519 == 67 {
		goto h
	}
	bq = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bq) != 0) != 0 {
		p = n
		goto q
	}
h:
	p = b + 48
q:
	ba = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	goto d
m:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = h
	if 1 < uint32((l+-1)&255) {
		goto r
	}
	K = float64(0)
	if base.F64_gt(h, K)|base.F64_lt(h, K) == 1 {
		goto j
	}
e:
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1168)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(c)+1160)) = 0
	q = float64(0)
s:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1184)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(c)+1176)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = q
	bo = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+1144)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+1152)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto c
	}
	al = 0
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	if w == al {
		goto k
	}
	if uint32(l1) < uint32(w) {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	x = int32(uint32(l1) >> 5)
	y = am + x&134217472 + x&224
	a3 = *(*int64)(unsafe.Add(a, uint32(y)))
	a4 = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if a3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(a4^-1) == 0 {
		goto k
	}
t:
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(l1)>>9)))) = uint8(ao)
k:
	goto c
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1152)))
	bg = *(*float64)(unsafe.Add(a, uint32(c)+1144))
	h = bg
	l = t
	D = base.I64_extend_i32_u(t) & 255
	goto i
o:
	r = base.I32_wrap_i64(C)
	if r&-129 != 67 {
		goto u
	}
	if f&127 == 67 {
		goto v
	}
u:
	if r == f {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4607182418800017408
	h = e
	l = f
	D = B
	goto i
v:
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	s = Fn2625(m, b+272, b+256)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	if s != 0 {
		goto x
	}
	J = float64(1)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = J
	if s != 0 {
		goto c
	}
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	W = base.B2i32(base.I32_trunc_sat_f64_u(g) != base.I32_trunc_sat_f64_u(e))
	if base.I32_trunc_sat_f64_u(g) != base.I32_trunc_sat_f64_u(e) {
		goto z
	}
	I = float64(0)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = I
	if base.I32_trunc_sat_f64_u(g) != base.I32_trunc_sat_f64_u(e) {
		goto b
	}
	goto c
z:
	I = float64(1)
	goto A
x:
	J = float64(0)
	goto y
j:
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	Fn2643(m, b+448, b+224, 68448, 1106504)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	Z = Fn2624(m, b+208, 82784, 9)
	a = m.M
	if Z == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	Fn2643(m, b+2544, b+192, 82800, 1106576)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	E = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	bh = *(*float64)(unsafe.Add(a, uint32(c)+1144))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = L
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	Fn2643(m, b+400, b+176, 82800, 1106648)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if E == 1 {
		N = L
		goto B
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	Fn1032(m, b+2544, b+160)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	N = bi
B:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if aR == 1 {
		u = b + 400
		goto C
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	Fn1032(m, b+320, b+144)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = b + 320
C:
	bj = *(*float64)(unsafe.Add(a, uint32(u)))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1168)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+1160)) = base.F64_sub(N, bj)
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	Fn2643(m, b+384, b+128, 82816, 1106720)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(c)+1144))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bk
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	aW = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	bl = *(*float64)(unsafe.Add(a, uint32(b)+384))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Fn2643(m, b+352, b+112, 82816, 1106792)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if aX == 1 {
		O = bl
		goto D
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	Fn1032(m, b+2544, b+96)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	O = bm
D:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if a0 == 1 {
		v = b + 352
		goto E
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	Fn1032(m, b+320, b+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	v = b + 320
E:
	bn = *(*float64)(unsafe.Add(a, uint32(v)))
	q = base.F64_sub(O, bn)
	goto s
r:
	if l&255 == 0 {
		goto e
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	X = Fn2518(m, b+240)
	a = m.M
	if X == 0 {
		goto e
	}
	goto j
p:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	goto d
}
func Fn389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, T, U, d, e, c, V, W, X, g, Y, Z, aa, h, ab int32
	var ac, i, ad, ae, j, af, ag, ah, ai, k, aj, ak, al, l, am, n int32
	var an, ao, ap, aq, o, ar, as, at, p, au, q, av, aw, ax, r, ay int32
	var az, s, aA, aB, t, aC, u, v, aD, aE int32
	var f, w, x, aF, aG, y, z, aH, aI, A, B, aJ, aK, C, D, aL int64
	var aM, E, F, aN, aO, G, H, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var I, J, aY, aZ, K, L, a0, a1, a2, a3, a4, a5, a6, a7, a8, N int64
	var O, a9, ba, P, Q, bb, bc, bd, be, R int64
	var bf, bg, bh float64
	S = m.G0
	b = S - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+624)) < 131073 {
		goto d
	}
	Fn935(m, b+624)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d|128 != 195 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = e + base.I32_trunc_sat_f64_u(bf)
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	switch V + -7 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
	case 10:
		goto o
	case 11:
		goto p
	}
a:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 2672
	return
b:
	return
c:
	aB = 0
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	if t == aB {
		goto e
	}
	if uint32(l1) < uint32(t) {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	u = int32(uint32(l1) >> 5)
	v = aC + u&134217472 + u&224
	bd = *(*int64)(unsafe.Add(a, uint32(v)))
	be = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if bd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(be^-1) == 0 {
		goto e
	}
q:
	aD = *(*int32)(unsafe.Add(a, _consts[9]))
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(l1)>>9)))) = uint8(aE)
e:
	goto a
f:
	s = e + l1
	aA = 7
	*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[33]))) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[34]))) = 0
	goto c
r:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	Q = 4680911820267978752
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Q
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	az = Fn2625(m, b+80, b+64)
	a = m.M
	if az == 0 {
		goto a
	}
	goto f
g:
	r = e + l1
	ay = 7
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[31]))) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[32]))) = 0
	goto c
s:
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	O = 4680906322709839872
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = O
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	ax = Fn2625(m, b+48, b+32)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto g
h:
	q = e + l1
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a2
	bh = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bh
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a4
	Fn2643(m, b+592, b+336, 85016, 1179080)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a8
	Fn1732(m, b+416, b+320, b+304)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto a
p:
	if d != 195 {
		goto t
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = as
u:
	if p != 108 {
		goto a
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	L = 4681225730837708800
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = L
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	au = Fn2625(m, b+400, b+384)
	a = m.M
	if au == 0 {
		goto a
	}
	goto h
o:
	if d != 195 {
		goto v
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = ap
w:
	if o != 103 {
		goto a
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	J = 4681224081570267136
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = J
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	ar = Fn2625(m, b+368, b+352)
	a = m.M
	if ar != 0 {
		goto h
	}
	goto a
i:
	n = e + l1
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aR
	bg = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bg
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	Fn2643(m, b+592, b+224, 85016, 1179008)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	Fn1732(m, b+416, b+208, b+192)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
m:
	if d != 195 {
		goto x
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = ak
y:
	if l != 112 {
		goto a
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	H = 4680933260744720384
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = H
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	am = Fn2625(m, b+288, b+272)
	a = m.M
	if am == 0 {
		goto a
	}
	goto i
n:
	if d != 195 {
		goto z
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = ah
A:
	if k != 112 {
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	F = 4680899725640073216
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = F
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	aj = Fn2625(m, b+256, b+240)
	a = m.M
	if aj != 0 {
		goto i
	}
	goto a
l:
	if d != 195 {
		goto B
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = ab
C:
	switch i&65535 + -100 {
	case 0:
		goto D
	default:
		goto a
	case 9:
		goto E
	}
k:
	if d != 195 {
		goto F
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = Z
G:
	switch h&65535 + -102 {
	case 0:
		goto s
	default:
		goto a
	case 7:
		goto r
	}
j:
	if d != 195 {
		goto H
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	g = W
I:
	if g != 102 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	x = 4680914019291234304
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = x
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Y = Fn2625(m, b+16, b)
	a = m.M
	if Y != 0 {
		goto g
	}
	goto a
H:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	g = X
	goto I
F:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	h = aa
	goto G
B:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = ac
	goto C
E:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	D = 4680925014407512064
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = D
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	ag = Fn2625(m, b+176, b+160)
	a = m.M
	if ag != 0 {
		goto f
	}
	goto a
D:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	z = 4680922815384256512
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = z
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	ad = Fn2625(m, b+144, b+128)
	a = m.M
	if ad != 0 {
		goto J
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	B = 4680923914895884288
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = B
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	ae = Fn2625(m, b+112, b+96)
	a = m.M
	if ae == 0 {
		goto a
	}
J:
	j = e + l1
	af = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[39]))) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[40]))) = 0
	goto c
z:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = ai
	goto A
x:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = al
	goto y
v:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = aq
	goto w
t:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = at
	goto u
}
func Fn441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, b, am, an, ao, t, ap, aq, u, v, w, ar, x, as, at, au int32
	var y, z, A, av, aw, ax, ay, B, C, D, az, E, F, aA, aB, j int32
	var aC, G, H, aD, I, J, aE, aF, aG int32
	var c, aH, K, L, N, aI, aJ, aK, aL, aM, O, aN, aO, aP, P, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, Q, a1, R, a2, k, S int64
	var T, a3, a4, a5, a6, a7, a8, a9, U, ba, bb, bc, V, bd, be, bf int64
	var bg, W int64
	var bh, X, g, Y, n, Z, h, aa, o, ab, bi, bj, l, i, ac, p float64
	var ad, bk, d, ae, q, af, ag, bl, e, ah, r, ai, bm, f, aj, s float64
	var ak float64
	al = m.G0
	b = al - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+448)) < 131073 {
		goto b
	}
	Fn935(m, b+448)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao == 7 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4607182418800017408
d:
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if K == 0 {
		goto e
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	N = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	Fn1170(m, b+416, b+256, b+240, -1554927784)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if aK == 1 {
		u = b + 416
		goto f
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Fn1032(m, b+320, b+224)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	u = b + 320
f:
	g = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
h:
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_s(w | 4)
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	Fn1562(m, b+352, b+208, 32800, b+192, 1389176, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	P = K
i:
	x = base.I32_wrap_i64(P)
	if x != 9 {
		goto j
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	Fn1130(m, b+432, b+160)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if aW == 1 {
		y = b + 432
		goto l
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	Fn1032(m, b+352, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = b + 352
l:
	h = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
n:
	if A&16384 == 0 {
		goto o
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a0
	Fn2643(m, b+352, b+128, 87784, 1389320)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Q
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a1
	R = 1
	if Q != R {
		goto p
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_eq(bi, float64(22)) != 0 {
		k = R
		l = float64(5.36870912e+08)
		goto q
	}
p:
	Fn426(m, b+352, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+352))
	k = a2
	l = bj
q:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l3))) = l
	if x == 0 {
		goto r
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	T = 4680786475942412288
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn1170(m, b+400, b+112, b+96, -1595575382)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if a5 == 1 {
		B = b + 400
		goto s
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	Fn1032(m, b+320, b+80)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	B = b + 320
s:
	i = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
u:
	if k == 1 {
		d = l
		goto v
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	Fn1032(m, b+272, b+64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = bk
v:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
x:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(F | D)
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn1562(m, b+352, b+48, 88040, b+32, 1389392, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(l1)
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	j = aB + l1
	V = int64(*(*uint8)(unsafe.Add(a, uint32(j)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	ag = *(*float64)(unsafe.Add(a, uint32(j)+3528))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ag
	if V == 1 {
		e = ag
		goto y
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	Fn1032(m, b+352, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = bl
y:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
A:
	if k == 1 {
		f = l
		goto B
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	Fn1032(m, b+320, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+320))
	f = bm
B:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
D:
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+3536)) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(j)+3528)) = base.F64_convert_i32_s(J | H)
o:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2496
	return
a:
	return
r:
	Fn2532(m, 42, 67560)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2532(m, 42, 67560)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	bh = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = base.I32_trunc_sat_f64_u(bh)
	if t != 0 {
		goto E
	}
	X = float64(0)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = X
	if t != 0 {
		goto d
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	P = aH
	goto i
E:
	X = float64(1)
	goto F
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		v = 0
		goto G
	}
	Y = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), Y)), g)
	if base.F64_lt(n, float64(0)) != 0 {
		goto H
	}
	Z = n
I:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
G:
	w = v
	goto h
H:
	Z = base.F64_add(n, Y)
	goto I
j:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	Fn2643(m, b+352, b+176, 32800, 1389248)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aV
	goto k
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		z = 0
		goto J
	}
	aa = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aa)), h)
	if base.F64_lt(o, float64(0)) != 0 {
		goto K
	}
	ab = o
L:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
J:
	A = z
	goto n
K:
	ab = base.F64_add(o, aa)
	goto L
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		C = 0
		goto M
	}
	ac = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ac)), i)
	if base.F64_lt(p, float64(0)) != 0 {
		goto N
	}
	ad = p
O:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
M:
	D = C
	goto u
N:
	ad = base.F64_add(p, ac)
	goto O
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		E = 0
		goto P
	}
	ae = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ae)), d)
	if base.F64_lt(q, float64(0)) != 0 {
		goto Q
	}
	af = q
R:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(af))
P:
	F = E
	goto x
Q:
	af = base.F64_add(q, ae)
	goto R
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		G = 0
		goto S
	}
	ah = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), ah)), e)
	if base.F64_lt(r, float64(0)) != 0 {
		goto T
	}
	ai = r
U:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ai))
S:
	H = G
	goto A
T:
	ai = base.F64_add(r, ah)
	goto U
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		I = 0
		goto V
	}
	aj = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aj)), f)
	if base.F64_lt(s, float64(0)) != 0 {
		goto W
	}
	ak = s
X:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ak))
V:
	J = I
	goto D
W:
	ak = base.F64_add(s, aj)
	goto X
}
func Fn484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a9, b, ba, bb, c, l, bc, bd, aa, be, ab, ac, D, r, bf, bg int32
	var bh, bi, s, bj, bk, t, ad, ae, af, e, bl, ag, bm, bn, f, bo int32
	var n, E, ah, F, bp, bq, br, G, H, I, bs, bt, ai, aj, bu, bv int32
	var ak, bw, al, am, J, u, bx, by, bz, bA, v, bB, bC, w, an, ao int32
	var ap, g, bD, aq, bE, bF, h, bG, o, K, ar, L, bH, bI, bJ, N int32
	var O, P, bK, bL, as, at, bM, au, av, aw, Q, x, bN, bO, bP, p int32
	var y, ax, bQ, ay, bR, R, az, aA, bS, bT, aB, bU, bV, aC, bW, aD int32
	var aE, S, z, bX, bY, bZ, b0, A, b1, b2, B, aF, aG, aH, i, b3 int32
	var aI, b4, b5, j, b6, q, T, aJ, U, b7, b8, b9, V, W, X, ca int32
	var cb, aK, aL, cc, cd, Y, ce, cf, cg, ch, aM, ci, aN, cj int32
	var k, aO, ck, cl, cm, cn, co, cp, cq, cr, aP, aQ, cs, aR, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, aS, aT, cH, aU int64
	var cI, cJ, cK, cL, cM, aV, aW, aX, aY, aZ, C, a0, a1, cN, cO, cP int64
	var cQ, cR, cS, cT, cU, cV, cW, a2, a3, cX, a4, cY, cZ, c0, c1, c2 int64
	var c3, c4, c5, c6, c7, c8, a5, c9, a6 int64
	var a7, da, db, dc, dd, de, df, dg, dh, di, d, dj, dk, dl, dm, Z float64
	var a8 float64
	a9 = m.G0
	b = a9 - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ba-(b+480)) < 131073 {
		goto d
	}
	Fn935(m, b+480)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	l = c + l1
	a7 = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[41])))
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a7
	if aO != 72 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(a7))+12))
	if bc == 0 {
		goto j
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cl
	Fn2643(m, b+368, b+192, 68512, 1153088)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cm
	da = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = da
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = co
	db = *(*float64)(unsafe.Add(a, uint32(l4)))
	dc = *(*float64)(unsafe.Add(a, uint32(l3)))
	cp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aa = b + 400
	be = 3
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[3]))))
	D = ab * 12
	r = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	bf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	if uint32(bf) <= uint32(r) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4]))) = r + ac
	bg = *(*int32)(unsafe.Add(a, _consts[6]))
	bh = 7
	*(*uint8)(unsafe.Add(a, uint32(bg+int32(uint32(r)>>4)))) = uint8(bh)
	s = r
l:
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_convert_i32_u(s)
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	t = bk + s
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(be)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bj)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 65536
	ad = s + 16
	ae = 2147483647
	if uint32(ad) < uint32(ae) {
		goto m
	}
	af = ae
n:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = af
	dd = *(*float64)(unsafe.Add(a, uint32(b)+400))
	e = c + base.I32_trunc_sat_f64_u(dd)
	de = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = de
	cr = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cq)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cr)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(cp)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = dc
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = db
	bl = 3
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bl)
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	if ag != 0 {
		goto o
	}
	bm = 0
	bn = m.G0
	f = bn - 32
	m.G0 = f
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[45])))
	E = Fn2603(m, n, n)
	a = m.M
	ah = n << 3
	if ah == bm {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = *(*int32)(unsafe.Add(a, uint32(F+E)+4))
	base.MemoryCopy(m, F+bp, F+92032, ah)
p:
	if n < 1 {
		goto q
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	G = 92032
	H = bq
	I = br
r:
	aP = *(*int64)(unsafe.Add(a, uint32(I+G)))
	if aP&-8796093022208 != -1618481116086272 {
		ai = I
		goto s
	}
	bs = Fn2612(m, base.I32_wrap_i64(aP))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(bs)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aQ
	cs = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cs
	Fn2609(m, E, H, f)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = bt
s:
	aj = H + 1
	if n != aj {
		G = G + 8
		H = aj
		I = ai
		goto r
	}
q:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(E)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	ct = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cv
	Fn1487(m, b+368, b+176, 1060424, b+160)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
t:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cB
	Fn1713(m, b+448, b+144, b+128, b+112)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
e:
	Z = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = Z
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_extend_i32_u(Y) & 255
	if 1 < uint32((Y+-1)&255) {
		goto u
	}
	a8 = float64(0)
	if base.F64_gt(Z, a8)|base.F64_lt(Z, a8) != 1 {
		goto b
	}
f:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	m.G0 = b + 2528
	return
a:
	return
i:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cR
	Fn2643(m, b+416, b+288, 68512, 1469024)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cT
	dj = *(*float64)(unsafe.Add(a, uint32(l4)))
	cU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dk = *(*float64)(unsafe.Add(a, uint32(l2)))
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aC = b + 384
	bW = 3
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[3]))))
	S = aD * 12
	z = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	bX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	if uint32(bX) <= uint32(z) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))) = z + aE
	bY = *(*int32)(unsafe.Add(a, _consts[6]))
	bZ = 7
	*(*uint8)(unsafe.Add(a, uint32(bY+int32(uint32(z)>>4)))) = uint8(bZ)
	A = z
w:
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_convert_i32_u(A)
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	B = b2 + A
	*(*uint16)(unsafe.Add(a, uint32(B)+2)) = uint16(bW)
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(b1)
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 65536
	aF = A + 16
	aG = 2147483647
	if uint32(aF) < uint32(aG) {
		goto x
	}
	aH = aG
y:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aH
	dl = *(*float64)(unsafe.Add(a, uint32(b)+384))
	i = c + base.I32_trunc_sat_f64_u(dl)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(cV)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = dk
	dm = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = dm
	cW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cW)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(cU)
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = dj
	b3 = 3
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(b3)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if aI != 0 {
		goto z
	}
	b4 = 0
	b5 = m.G0
	j = b5 - 32
	m.G0 = j
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[48])))
	T = Fn2603(m, q, q)
	a = m.M
	aJ = q << 3
	if aJ == b4 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = *(*int32)(unsafe.Add(a, uint32(U+T)+4))
	base.MemoryCopy(m, U+b7, U+111984, aJ)
A:
	if q < 1 {
		goto B
	}
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	V = 111984
	W = b8
	X = b9
C:
	a2 = *(*int64)(unsafe.Add(a, uint32(X+V)))
	if a2&-8796093022208 != -1618481116086272 {
		aK = X
		goto D
	}
	ca = Fn2612(m, base.I32_wrap_i64(a2))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_convert_i32_u(ca)
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = a3
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a3
	cX = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = cX
	Fn2609(m, T, W, j)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = cb
D:
	aL = W + 1
	if q != aL {
		V = V + 8
		W = aL
		X = aK
		goto C
	}
B:
	m.G0 = j + 32
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(T)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a4
	cY = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c0
	Fn1487(m, b+432, b+272, 1153160, b+256)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
E:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c6
	Fn1713(m, b+432, b+240, b+224, b+208)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto e
j:
	cC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cD
	df = *(*float64)(unsafe.Add(a, uint32(l2)))
	dg = *(*float64)(unsafe.Add(a, uint32(l3)))
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ak = b + 416
	bw = 3
	al = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[3]))))
	J = al * 12
	u = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	bx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5])))
	if uint32(bx) <= uint32(u) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4]))) = u + am
	by = *(*int32)(unsafe.Add(a, _consts[6]))
	bz = 7
	*(*uint8)(unsafe.Add(a, uint32(by+int32(uint32(u)>>4)))) = uint8(bz)
	v = u
G:
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_convert_i32_u(v)
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	w = bC + v
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(bw)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bB)
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = 65536
	an = v + 16
	ao = 2147483647
	if uint32(an) < uint32(ao) {
		goto H
	}
	ap = ao
I:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ap
	dh = *(*float64)(unsafe.Add(a, uint32(b)+416))
	g = c + base.I32_trunc_sat_f64_u(dh)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cF)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cE)
	cG = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(cG)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = dg
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = df
	di = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = di
	bD = 3
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bD)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	if aq != 0 {
		goto J
	}
	bE = 0
	bF = m.G0
	h = bF - 32
	m.G0 = h
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[50])))
	K = Fn2603(m, o, o)
	a = m.M
	ar = o << 3
	if ar == bE {
		goto K
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*int32)(unsafe.Add(a, uint32(L+K)+4))
	base.MemoryCopy(m, L+bH, L+92072, ar)
K:
	if o < 1 {
		goto L
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	N = 92072
	O = bI
	P = bJ
M:
	aS = *(*int64)(unsafe.Add(a, uint32(P+N)))
	if aS&-8796093022208 != -1618481116086272 {
		as = P
		goto N
	}
	bK = Fn2612(m, base.I32_wrap_i64(aS))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_convert_i32_u(bK)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aT
	cH = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = cH
	Fn2609(m, K, O, h)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	as = bL
N:
	at = O + 1
	if o != at {
		N = N + 8
		O = at
		P = as
		goto M
	}
L:
	m.G0 = h + 32
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(K)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	cI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cK
	Fn1487(m, b+368, b+96, 1060496, b+80)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
O:
	au = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	av = 72
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[3]))))
	Q = au * 12
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	if uint32(bN) <= uint32(x) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))) = x + aw
	bO = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(x)>>4)))) = uint8(av)
	p = x
Q:
	y = c + p
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	cL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cM
	ax = b + 64
	d = *(*float64)(unsafe.Add(a, uint32(ax)))
	aV = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	aW = aV + -1
	if 3 < uint64(aW) {
		goto c
	}
	switch base.I32_wrap_i64(aW) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto R
	}
	aX = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aX) {
		goto S
	}
	aY = aX
T:
	C = aY
g:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = bT + p
	*(*int32)(unsafe.Add(a, uint32(aB))) = 1
	if C == 0 {
		goto U
	}
	a0 = C
V:
	*(*int64)(unsafe.Add(a, uint32(aB+bS)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(p)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	cN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cP
	Fn1167(m, b+448, b+48, b+32)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto e
k:
	bi = Fn2534(m, ac, 7)
	a = m.M
	s = bi
	goto l
m:
	af = ad
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ag)
	goto t
F:
	bA = Fn2534(m, am, 7)
	a = m.M
	v = bA
	goto G
H:
	ap = an
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(aq)
	goto O
P:
	bP = Fn2534(m, aw, av)
	a = m.M
	p = bP
	goto Q
c:
	C = aV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
R:
	if base.F64_ge(d, float64(0)) == 0 {
		goto W
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
W:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	aA = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
X:
	C = base.I64_extend_i32_u(aA) | -2212217395085312
	goto g
S:
	aY = 9221120237041090560
	goto T
h:
	bQ = 0
	ay = Fn2512(m, bQ, 4)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	R = ay + bR
	aZ = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(R))) = base.F64_lt(d, float64(0))
	if uint64(aZ) < 4294967296 {
		goto Y
	}
	az = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = az
	aA = ay
	goto X
Y:
	az = 1
	goto Z
U:
	a0 = -2243003720663040
	goto V
v:
	b0 = Fn2534(m, aE, 7)
	a = m.M
	A = b0
	goto w
x:
	aH = aF
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aI)
	goto E
b:
	cf = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[47]))) = uint8(cf)
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[46]))) = 4607182418800017408
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[51]))
	aM = Fn2512(m, cg, 6)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = aM + ci
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ch + 758
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(aM)
	a5 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = c9
	Fn485(m, b+368, l1, b)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto f
u:
	if Y&255 == 0 {
		goto b
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c8
	ce = Fn2518(m, b+16)
	a = m.M
	if ce != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn570(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, b, ae, af, x, d, h, ag, i, q, ah, y, z, A, ai, aj int32
	var B, j, ak, k, r, al, C, D, E, am, an, ao, ap, aq, ar, as int32
	var F, G, H, s, l, at, au, av, g, n, I, aw, J, ax, t, K int32
	var L, ay, az, N, aA, aB, aC, aD int32
	var c, aE, aF, aG, aH, u, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, v int64
	var aR, aS, aT, aU, aV, aW, aX, aY, O, aZ, a0, a1, a2, P, Q, R int64
	var a3, a4, S, w, a5, a6, a7, a8, a9, ba, T, U, V, W, X, o int64
	var Y, f, Z, bb, bc, bd, be, bf, p, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, aa, ab, br, ac, e float64
	ad = m.G0
	b = ad - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+448)) < 131073 {
		goto c
	}
	Fn935(m, b+448)
	a = m.M
	af = m.ExcPending
	if af != 0 {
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
	x = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*float64)(unsafe.Add(a, uint32(l1)))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aE == 7 {
		goto o
	}
	h = x
p:
	if h == 0 {
		i = x
		goto q
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = ag
q:
	if i == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[52])))
	if int32(uint32(q)>>16) != i {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	y = d + ah
	z = q & 65535
	A = z << 3
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aF
	bl = *(*float64)(unsafe.Add(a, uint32(y+A+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bl
r:
	u = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	aI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	if u == 0 {
		goto e
	}
	if u != 7 {
		goto s
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		goto e
	}
s:
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	Fn2643(m, b+416, b+256, 68008, 1317536)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aM
	B = 0
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN == 7 {
		goto t
	}
	j = B
u:
	if j == 0 {
		k = B
		goto v
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = ak
v:
	if k == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[53])))
	if int32(uint32(r)>>16) != k {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	C = d + al
	D = r & 65535
	E = D << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aO
	bo = *(*float64)(unsafe.Add(a, uint32(C+E+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bo
w:
	v = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	aR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	if v == 0 {
		goto g
	}
	if v != 7 {
		goto x
	}
	bp = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(bp) == 0 {
		goto g
	}
x:
	aS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	Fn2643(m, b+368, b+224, 106704, 1317680)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	Fn2643(m, b+368, b+208, 69488, 1317752)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+376))
	bq = *(*float64)(unsafe.Add(a, uint32(b)+368))
	O = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(O+-1) {
		goto y
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*float64)(unsafe.Add(a, uint32(l0))) = bq
z:
	m.G0 = b + 2496
	return
a:
	return
o:
	h = base.I32_trunc_sat_f64_u(bk)
	goto p
d:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	Fn1556(m, b+368, b+272, 97256, 1317464)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto r
g:
	Fn2532(m, 42, 106656)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2532(m, 42, 106656)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	j = base.I32_trunc_sat_f64_u(bn)
	goto u
f:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	Fn1556(m, b+368, b+240, 67544, 1317608)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto w
h:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	Fn2643(m, b+400, b+176, 106600, 1317824)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if P == 0 {
		goto A
	}
	if P != 7 {
		goto j
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(br) != 0 {
		goto j
	}
A:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Q
k:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	Fn2643(m, b+368, b+128, 106600, 1317896)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a8
	F = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	G = 72
	H = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[3]))))
	s = F * 12
	l = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if uint32(at) <= uint32(l) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = l + H
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(l)>>4)))) = uint8(G)
	g = l
C:
	n = d + g
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	I = b + 112
	e = *(*float64)(unsafe.Add(a, uint32(I)))
	T = *(*int64)(unsafe.Add(a, uint32(I)+8))
	U = T + -1
	if 3 < uint64(U) {
		goto b
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto D
	}
	V = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(V) {
		goto E
	}
	W = V
F:
	o = W
l:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	N = az + g
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	if o == 0 {
		goto G
	}
	Y = o
H:
	*(*int64)(unsafe.Add(a, uint32(N+ay)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(g)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	bb = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	bd = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	Fn1097(m, b+368, b+96, b+80, b+64, b+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
m:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	bg = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	bi = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	Fn1713(m, l0, b+32, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto z
y:
	if O == 0 {
		goto i
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	ap = Fn2518(m, b+192)
	a = m.M
	if ap == 0 {
		goto i
	}
	goto h
j:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	S = 4682070155767840768
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	Fn1152(m, b+384, b+160, b+144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	ac = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ac
	if w == 0 {
		goto k
	}
	if w != 7 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(ac) != 0 {
		goto m
	}
	goto k
B:
	av = Fn2534(m, H, G)
	a = m.M
	g = av
	goto C
b:
	o = T<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto l
D:
	if base.F64_ge(e, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
I:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	L = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
J:
	o = base.I64_extend_i32_u(L) | -2212217395085312
	goto l
E:
	W = 9221120237041090560
	goto F
n:
	aw = 0
	J = Fn2512(m, aw, 4)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	t = J + ax
	X = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(e, float64(0))
	if uint64(X) < 4294967296 {
		goto K
	}
	K = 2
L:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = K
	L = J
	goto J
K:
	K = 1
	goto L
G:
	Y = -2243003720663040
	goto H
}
func Fn602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, h, c, Q, R, S, T, k, o, f, p, l, U int32
	var V, W, q, X, Y, Z, aa, ab, ac, ad, i, r, ae, af, ag, ah int32
	var ai int32
	var d, s, aj, ak, t, u, al, am, an, ao, g, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, v, w, aF, x, aG int64
	var aH, aI, aJ, aK, y, z, aL, aM, A, aN, B, aO, aP, aQ, aR, C int64
	var D, E, aS, aT, aU, aV, j, F, aW, aX, aY, G int64
	var e, H, I, J, K, aZ, n, L, a0, a1 float64
	N = m.G0
	b = N - 2544
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+464)) < 131073 {
		goto g
	}
	Fn935(m, b+464)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	e = float64(0)
k:
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	H = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = H
	if s != 72 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(H))))
	J = base.F64_convert_i32_u(Q)
m:
	if base.F64_lt(e, J) != 0 {
		goto h
	}
n:
	aZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aZ
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	Fn2643(m, b+432, b+256, 107240, 1349864)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+120))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = n
	L = *(*float64)(unsafe.Add(a, uint32(b)+432))
	B = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if B != 1 {
		goto o
	}
	if i != 1 {
		goto b
	}
	if base.F64_eq(L, n) != 0 {
		goto c
	}
b:
	a1 = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = a1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	aW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	Fn1724(m, b+2528, b+176, b+160)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah == 0 {
		goto p
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
q:
	m.G0 = b + 2544
	return
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = e
	K = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = K
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = base.I64_extend_i32_u(k)
	if k != 72 {
		goto r
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto i
	}
	f = base.I32_trunc_sat_f64_u(e)
s:
	if 2147483646 < uint32(f) {
		goto j
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto j
	}
	p = base.I32_trunc_sat_f64_u(K)
	l = h + p
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(U) <= uint32(f) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(V) <= uint32(f) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g = *(*int64)(unsafe.Add(a, uint32(h+W+f<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = g
e:
	w = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	if base.I32_wrap_i64(w) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(p)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	Fn1614(m, b+368, b+48, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
u:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aI
f:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	Fn2643(m, b+2528, b+32, 89352, 1349792)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	aL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn1724(m, b+2528, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = base.F64_add(e, float64(1))
	goto k
v:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	S = Fn2637(m, b+288, b+272)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != -1 {
		goto n
	}
	goto h
l:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	Fn1721(m, b+2528, b+304)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	t = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = I
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = u
	if t != u {
		goto v
	}
	J = I
	goto m
d:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = v
	goto e
r:
	if k&127 != 67 {
		goto w
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	Fn1117(m, b+2528, b+112, b+96)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ay
	goto f
i:
	if base.F64_gt(e, float64(0)) != 0 {
		goto x
	}
	o = 0
y:
	f = o
	goto s
x:
	o = -1
	goto y
j:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	Fn1714(m, b+384, b+80, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
t:
	if g&4398046511104 != 0 {
		q = b + 2528
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
w:
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	Fn1714(m, b+2528, b+144, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aE
	goto f
z:
	Fn2532(m, 42, 67560)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = a0
	if C == 0 {
		goto z
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	aS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	Fn1562(m, b+2528, b+208, 107240, b+192, 1349936, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	goto b
o:
	r = base.I32_wrap_i64(B)
	if r&-129 != 67 {
		goto A
	}
	if i&127 == 67 {
		goto B
	}
A:
	if r != i {
		goto b
	}
	if base.I32_trunc_sat_f64_u(L) == base.I32_trunc_sat_f64_u(n) {
		goto c
	}
	goto b
B:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	ae = Fn2625(m, b+240, b+224)
	a = m.M
	if ae == 0 {
		goto b
	}
	goto c
p:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto q
}
func Fn648(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, av, b, H, k, l, q, x, I, aw, ax, ay, e, y, n, az int32
	var aA, c, J, z, aB, aC, aD, K, aE, f, aF, A, g, h, aG, aH int32
	var L, o, aI, aJ, d, N, B, aK, aL, aM, O, aN, aO, P, Q, aP int32
	var aQ, R, C, D, r, S, aR, aS, T, aT, U, aU, V, W, t, u int32
	var v, s, X, aV, aW, aX, Y, Z, E, aa, ab, aY, F, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7 int32
	var ac, a8, a9, ad, i, ae, af, ba, bb, bc, bd, be, bf, ag, w, ah int64
	var bg, bh, bi, bj, bk, ai, bl, bm, bn, aj, j, ak, al, bo, bp, bq int64
	var br, bs, bt, bu, bv, am, an, ao, bw, bx, by, bz, bA, bB, ap int64
	var bC, bD, bE, aq, ar, bF, bG, G, as, bH, bI, bJ, at, au, bK, bL float64
	_, _, _, _, _ = aO, aQ, aR, a4, a6
	p = 0
	av = m.G0
	b = av - 2496
	m.G0 = b
	H = -1
	k = p
	l = p
	q = p
	x = p
	I = p
l:
	if H == 1 {
		t = k
		u = l
		v = q
		s = x
		X = I
		goto e
	}
	if 33030144 <= uint32(b+416) {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aw-(b+416)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = x
	Fn935(m, b+416)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	e = ay + l1
	bC = *(*float64)(unsafe.Add(a, uint32(e)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bC
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+544)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = base.I64_extend_i32_u(y)
	if y != 33 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = e
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a9
	n = b + 320
	az = 0
	aA = m.G0
	c = aA - 48
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = *(*float64)(unsafe.Add(a, uint32(b+216)))
	z = J + base.I32_trunc_sat_f64_u(bD)
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if aB == az {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if aC != 0 {
		goto o
	}
n:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ad
c:
	af = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = af
	ba = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ba
	K = base.I32_wrap_i64(af)
	if K == 33 {
		goto p
	}
	if K != 6 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665034322607079424
g:
	m.G0 = c + 48
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = e
	bd = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = be
	aE = Fn2624(m, b+200, 7560, 8)
	a = m.M
	ar = base.F64_convert_i32_s(aE)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ar
	bf = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bf
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
	f = b + 392
	bF = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(bF, float64(0)) != 0 {
		goto s
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = e
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(e)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	bG = *(*float64)(unsafe.Add(a, uint32(e)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	bg = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	Fn1713(m, b+288, b+184, b+168, b+152)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
s:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+576)))
	G = *(*float64)(unsafe.Add(a, uint32(e)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = base.I64_extend_i32_u(A) & 255
	g = e + 576
	h = e + 568
	if 1 < uint32((A+-1)&255) {
		goto t
	}
	as = float64(0)
	if base.F64_gt(G, as)|base.F64_lt(G, as) == 1 {
		goto h
	}
b:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = b + 2496
	return
u:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = a7 + -1
	goto b
v:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = a5 + -1
	goto b
a:
	aX = int32(m.ExcTag)
	bB = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aX == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	return
e:
	if X != 0 {
		goto v
	}
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int64)(unsafe.Add(a, uint32(v))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = t
	bK = *(*float64)(unsafe.Add(a, uint32(t)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = s
	bu = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	Fn2643(m, b+256, b+72, 89128, 1135952)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = s
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(s)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	bL = *(*float64)(unsafe.Add(a, uint32(s)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = v
	bw = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	bx = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	Fn1720(m, b+240, b+56, b+40, b+24, b+8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto u
m:
	if y == 6 {
		goto y
	}
	aq = float64(0)
z:
	ar = aq
	goto r
o:
	aD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i = *(*int64)(unsafe.Add(a, uint32(J+aD)))
	if i == 0 {
		ae = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ae
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ae
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		Fn2513(m, c+32, i)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
q:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665051914793123840
	goto g
p:
	bb = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bc
	Fn1314(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	bE = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bE))
	goto g
y:
	aq = float64(1)
	goto z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = g
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = h
	bH = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	bl = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	Fn2643(m, b+368, b+120, 89128, 1135880)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if L != 33 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = e
	bm = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bn
	o = b + 272
	aI = 0
	aJ = m.G0
	d = aJ - 48
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = *(*float64)(unsafe.Add(a, uint32(b+104)))
	B = N + base.I32_trunc_sat_f64_u(bI)
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if aK == aI {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aL != 0 {
		goto C
	}
B:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aj
d:
	al = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = al
	bo = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bo
	O = base.I32_wrap_i64(al)
	if O == 33 {
		goto D
	}
	if O != 6 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665034322607079424
i:
	m.G0 = d + 48
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = e
	br = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	aN = Fn2624(m, b+88, 7560, 8)
	a = m.M
	au = base.F64_convert_i32_s(aN)
F:
	if base.F64_eq(au, float64(0)) != 0 {
		goto b
	}
	aO = 0
	P = *(*int32)(unsafe.Add(a, _consts[54]))
	Q = P + 1
	*(*int32)(unsafe.Add(a, _consts[54])) = Q
	aP = *(*int32)(unsafe.Add(a, _consts[55]))
	if P < aP {
		U = Q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = e
	aQ = 0
	R = *(*int32)(unsafe.Add(a, _consts[54]))
	C = *(*int32)(unsafe.Add(a, _consts[55]))
	if R <= C {
		S = C
		goto G
	}
	D = C
H:
	if D != 0 {
		goto I
	}
	r = 8
J:
	if r < R {
		D = r
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = r
	S = r
G:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[56]))
	T = Fn931(m, aS, S*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[56])) = T
	if T != 0 {
		goto K
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if A&255 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = e
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	aG = Fn2518(m, b+136)
	a = m.M
	if aG == 0 {
		goto b
	}
	goto h
A:
	if L == 6 {
		goto L
	}
	at = float64(0)
M:
	au = at
	goto F
C:
	aM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = *(*int64)(unsafe.Add(a, uint32(N+aM)))
	if j == 0 {
		ak = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ak
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ak
		goto d
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
		goto d
	}
	if j&4398046511104 != 0 {
		Fn2513(m, d+32, j)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
E:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665051914793123840
	goto i
D:
	bp = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bq
	Fn1314(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	bJ = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bJ))
	goto i
L:
	at = float64(1)
	goto M
j:
	aU = *(*int32)(unsafe.Add(a, _consts[56]))
	V = aU + U*164 + -164
	W = b + 236
	if W == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	t = h
	u = g
	v = f
	s = e
	X = 0
	goto e
K:
	aT = *(*int32)(unsafe.Add(a, _consts[54]))
	U = aT
	goto j
I:
	r = D << 1
	goto J
N:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Y = int32(bB)
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	E = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = b + 236
	ab = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ab == 0 {
		goto k
	}
	if aa == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if aY == aa {
		goto O
	}
	F = 0
P:
	if F != 0 {
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+2492))
		a0 = *(*int32)(unsafe.Add(a, uint32(b)+2488))
		a1 = *(*int32)(unsafe.Add(a, uint32(b)+2484))
		a2 = *(*int32)(unsafe.Add(a, uint32(b)+2480))
		H = F
		k = a1
		l = a2
		q = a0
		x = aZ
		I = Z
		goto l
	}
	Fn21(m, E, Z)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	F = ab
	goto P
}
func Fn682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var as, b, at, au, av, aw, w, e, ax, ay, az, aA, aB, x, y, z int32
	var p, i, aC, aD, aE, g, j, A, aF, B, aG, q, C, D, aH, aI int32
	var E, F, aJ, G, aK, r, H, I, aL, J, aM, aN, aO, aP, K, L int32
	var s, k, aQ, aR, aS, aT, h, N, aU, l, aV, O, aW, t, u, v int32
	var aX int32
	var f, aY, aZ, a0, P, a1, a2, a3, Q, a4, a5, R, a6, a7, a8, a9 int64
	var S, T, U, ba, bb, bc, bd, be, bf, bg, bh, bi, V, W, X, Y int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, Z, aa, ab, ac, ad, n, ae int64
	var bs, bt, af, ag, ah, ai, aj, o, ak, al, am, an, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, ao, ap, bH, bI, bJ, bK, bL int64
	var bM, bN, bO, bP, bQ int64
	var bR, aq, ar, bS, bT, bU, bV, c, d, bW float64
	as = m.G0
	b = as - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(at-(b+672)) < 131073 {
		goto d
	}
	Fn935(m, b+672)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aZ
	Fn656(m, b+656, l1, b+432)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = a0
	P = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l4))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = P
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a1
	Fn2643(m, b+640, b+416, 88816, 1262960)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a3
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	e = w + l1
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3104)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	bR = *(*float64)(unsafe.Add(a, uint32(e)+3096))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bR
	if Q != 6 {
		goto l
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a5
	Fn1538(m, b+528, b+304)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(R+-1) {
		goto m
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto e
	}
f:
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bp
	bV = *(*float64)(unsafe.Add(a, uint32(e)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bV
	x = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	y = 72
	z = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[3]))))
	p = x * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	if uint32(aC) <= uint32(i) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4]))) = i + z
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(i)>>4)))) = uint8(y)
	g = i
o:
	j = w + g
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	bq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = br
	A = b + 176
	c = *(*float64)(unsafe.Add(a, uint32(A)))
	Z = *(*int64)(unsafe.Add(a, uint32(A)+8))
	aa = Z + -1
	if 3 < uint64(aa) {
		goto b
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto p
	}
	ab = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ab) {
		goto q
	}
	ac = ab
r:
	n = ac
g:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aI + g
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	if n == 0 {
		goto s
	}
	ae = n
t:
	*(*int64)(unsafe.Add(a, uint32(E+aH)+16)) = ae
	bs = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bt
	F = b + 160
	d = *(*float64)(unsafe.Add(a, uint32(F)))
	af = *(*int64)(unsafe.Add(a, uint32(F)+8))
	ag = af + -1
	if 3 < uint64(ag) {
		goto c
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	ah = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ah) {
		goto v
	}
	ai = ah
w:
	o = ai
h:
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	J = aL + g
	*(*int32)(unsafe.Add(a, uint32(J))) = 2
	if o == 0 {
		goto x
	}
	ak = o
y:
	*(*int64)(unsafe.Add(a, uint32(J+8)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(g)
	am = 7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	bu = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	bw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	Fn1169(m, b+592, b+144, b+128, b+112)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
z:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = by
A:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if aN == 0 {
		goto B
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	Fn1562(m, b+448, b+96, 89152, b+80, 1263464, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bE
	aP = 2
	K = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[3]))))
	s = K * 12
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if uint32(aQ) <= uint32(k) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = k + L
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	aS = 72
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(k)>>4)))) = uint8(aS)
	h = k
D:
	N = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	l = aU + h
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	Fn2643(m, b+448, b+64, 87936, 1263536)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	O = 0
	Fn2609(m, h, O, b+48)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	Fn2609(m, h, 1, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(h)
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aW == O {
		goto E
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	t = b + 16
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u < 6 {
		goto i
	}
	if u&2147483519 == 67 {
		goto i
	}
	bW = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bW) != 0) != 0 {
		v = t
		goto F
	}
i:
	v = b
F:
	bN = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
G:
	m.G0 = b + 2720
	return
a:
	return
l:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bi
	Fn2643(m, b+544, b+400, 69336, 1475360)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bT
	V = *(*int64)(unsafe.Add(a, uint32(b)+552))
	bU = *(*float64)(unsafe.Add(a, uint32(e)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bU
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = W
	X = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2736)))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Y
	bm = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	Fn2470(m, b+608, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto A
e:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	Fn2643(m, b+576, b+272, 69336, 1263392)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bS = *(*float64)(unsafe.Add(a, uint32(e)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bS
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = S
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	U = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	ba = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	be = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	Fn2470(m, b+592, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto z
m:
	if R == 0 {
		goto f
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	ax = Fn2518(m, b+288)
	a = m.M
	if ax == 0 {
		goto f
	}
	goto e
n:
	aE = Fn2534(m, z, y)
	a = m.M
	g = aE
	goto o
b:
	n = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto g
p:
	if base.F64_ge(c, float64(0)) == 0 {
		goto H
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
H:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	D = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
I:
	n = base.I64_extend_i32_u(D) | -2212217395085312
	goto g
q:
	ac = 9221120237041090560
	goto r
j:
	aF = 0
	B = Fn2512(m, aF, 4)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	q = B + aG
	ad = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(q))) = base.F64_lt(c, float64(0))
	if uint64(ad) < 4294967296 {
		goto J
	}
	C = 2
K:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = C
	D = B
	goto I
J:
	C = 1
	goto K
s:
	ae = -2243003720663040
	goto t
c:
	o = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
u:
	if base.F64_ge(d, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	I = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
M:
	o = base.I64_extend_i32_u(I) | -2212217395085312
	goto h
v:
	ai = 9221120237041090560
	goto w
k:
	aJ = 0
	G = Fn2512(m, aJ, 4)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	r = G + aK
	aj = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(r))) = base.F64_lt(d, float64(0))
	if uint64(aj) < 4294967296 {
		goto N
	}
	H = 2
O:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = H
	I = G
	goto M
N:
	H = 1
	goto O
x:
	ak = -2243003720663040
	goto y
B:
	Fn2532(m, 42, 67560)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aT = Fn2534(m, L, 72)
	a = m.M
	h = aT
	goto D
E:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	goto G
}
func Fn753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, f, N, O, P, h, i, Q, R, S, T, j int32
	var k, l, U, n, V, W, X, g, Y, Z, aa, ab, ac, ad, ae int32
	var c, o, af, ag, p, ah, ai, q, aj, ak, r, s, al, am, an, ao int64
	var ap, aq, t, u, ar, as, at, au, av, aw, ax, ay, v, az, aA, w int64
	var x, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, y, aL, aM, z, A int64
	var aN, aO, aP, aQ, aR, aS, B, C, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var D int64
	var a1, a2, E, F, a3, d, e, G, H, a4, a5 float64
	_ = U
	I = m.G0
	b = I - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+496)) < 131073 {
		goto i
	}
	Fn935(m, b+496)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if o == c {
		goto c
	}
	if o != 7 {
		goto k
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(a1) == 0 {
		goto c
	}
k:
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	Fn746(m, b+480, b+336)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if f < 6 {
		goto f
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a2) == 0) != 0 {
		goto f
	}
	if f|128 == 195 {
		goto f
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	q = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	Fn1158(m, b+464, b+320, b+304)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
l:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	al = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	Fn1199(m, l3, b+288, b+272)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	Fn2643(m, b+432, b+256, 4392, 1165544)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = *(*int64)(unsafe.Add(a, uint32(b)+440))
	F = *(*float64)(unsafe.Add(a, uint32(b)+432))
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if u != 1 {
		goto m
	}
	if t != 1 {
		goto b
	}
	if base.F64_ne(E, F) != 0 {
		goto b
	}
g:
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if v == 0 {
		goto n
	}
	if v != 7 {
		goto c
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(a3) != 0 {
		goto c
	}
n:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	Fn2643(m, b+480, b+176, 93024, 1165688)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	d = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = *(*float64)(unsafe.Add(a, uint32(b)+480))
	x = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if x != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	j = base.B2i32(w != 1) | base.F64_ne(e, d)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(j)
	if j != 0 {
		goto d
	}
e:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 2544
	return
a:
	return
p:
	Fn2532(m, 42, 67560)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2532(m, 42, 67560)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2532(m, 42, 67560)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aK
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if y == 0 {
		goto j
	}
	if y != 7 {
		goto s
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(a4) == 0 {
		goto j
	}
s:
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	Fn746(m, b+448, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if g < 6 {
		goto h
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a5) == 0) != 0 {
		goto h
	}
	if g|128 == 195 {
		goto h
	}
	z = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	Fn1158(m, b+384, b+80, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aQ
t:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	aT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	Fn1199(m, b+384, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aW
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if aa == 0 {
		goto p
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	Fn1562(m, b+448, b+16, 93024, b, 1165832, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
f:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ak
	goto l
b:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto r
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ay
	Fn1562(m, b+384, b+208, 4392, b+192, 1165616, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto g
m:
	h = base.I32_wrap_i64(t)
	i = base.I32_wrap_i64(u)
	if i&-129 != 67 {
		goto v
	}
	if h&-129 == 67 {
		goto w
	}
v:
	if i != h {
		goto b
	}
	if base.I32_trunc_sat_f64_u(E) != base.I32_trunc_sat_f64_u(F) {
		goto b
	}
	goto g
w:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	Q = Fn2625(m, b+240, b+224)
	a = m.M
	if Q != 0 {
		goto g
	}
	goto b
d:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto q
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	Fn1562(m, b+448, b+128, 93024, b+112, 1165760, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
o:
	k = base.I32_wrap_i64(w)
	l = base.I32_wrap_i64(x)
	if l&-129 != 67 {
		goto x
	}
	if k&-129 == 67 {
		goto y
	}
x:
	if l == k {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4607182418800017408
	goto d
y:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	n = Fn2625(m, b+160, b+144)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	if n != 0 {
		goto A
	}
	H = float64(1)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = H
	if n != 0 {
		goto e
	}
	goto d
z:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	U = base.B2i32(base.I32_trunc_sat_f64_u(e) != base.I32_trunc_sat_f64_u(d))
	if base.I32_trunc_sat_f64_u(e) != base.I32_trunc_sat_f64_u(d) {
		goto C
	}
	G = float64(0)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = G
	if base.I32_trunc_sat_f64_u(e) != base.I32_trunc_sat_f64_u(d) {
		goto d
	}
	goto e
C:
	G = float64(1)
	goto D
A:
	H = float64(0)
	goto B
j:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 0
	goto u
h:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aS
	goto t
}
func Fn806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, Q, R, S, T, U, V, q, r, W, X, Y, s int32
	var t, Z, aa, ab int32
	var ac, ad, u, ae, af, f, ag, ah, ai, aj, ak, al, am, an, v, ao int64
	var ap, g, aq, ar, as, at, au, av, h, aw, ax, ay, az, aA, aB, i int64
	var aC, aD, aE, aF, aG, aH, w, x, aI, aJ, aK, aL, aM, aN, l, y int64
	var aO, aP, aQ, aR, aS, aT, j, aU, aV, aW, aX, aY, aZ, k, a0, a1 int64
	var a2, a3, a4, a5 int64
	var e, z, A, c, B, C, D, n, d, E, F, G, H, I, J, a6 float64
	var o, K, p, L float64
	N = m.G0
	b = N - 2592
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+528)) < 131073 {
		goto e
	}
	Fn935(m, b+528)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ad
	e = float64(0)
k:
	u = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(u+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+512))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto f
	}
g:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	c = float64(0)
m:
	v = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(v+-1) {
		goto n
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+496))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto h
	}
i:
	if base.F64_gt(e, c) == 0 {
		d = e
		goto o
	}
	D = e
p:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	Fn1713(m, b+2576, b+256, b+240, b+224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aB
	n = base.F64_add(D, float64(-1))
	if base.F64_gt(n, c) != 0 {
		D = n
		goto p
	}
	d = n
o:
	if base.F64_gt(c, d) == 0 {
		goto q
	}
	E = c
r:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	Fn1713(m, b+2576, b+208, b+192, b+176)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aH
	F = base.F64_add(E, float64(-1))
	if base.F64_gt(F, d) != 0 {
		E = F
		goto r
	}
q:
	G = float64(0)
	if base.F64_gt(d, G)|base.F64_lt(d, G) != 1 {
		goto j
	}
	H = d
s:
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x != 1 {
		goto t
	}
	if w != 1 {
		goto d
	}
	if base.F64_ne(I, J) != 0 {
		goto d
	}
b:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
u:
	m.G0 = b + 2592
	return
a:
	return
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	Fn1713(m, b+2576, b+368, b+352, b+336)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = al
	e = base.F64_add(e, float64(1))
	goto k
l:
	if u == 0 {
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
	Q = Fn2518(m, b+384)
	a = m.M
	if Q == 0 {
		goto g
	}
	goto f
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	as = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	Fn1713(m, b+2576, b+304, b+288, b+272)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = av
	c = base.F64_add(c, float64(1))
	goto m
n:
	if v == 0 {
		goto i
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	S = Fn2518(m, b+320)
	a = m.M
	if S == 0 {
		goto i
	}
	goto h
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto u
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	Fn1713(m, b+2576, b+80, b+64, b+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aZ
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	Fn1713(m, b+2576, b+32, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a5
	p = base.F64_add(H, float64(-1))
	L = float64(0)
	if base.F64_gt(p, L)|base.F64_lt(p, L) != 0 {
		H = p
		goto s
	}
	goto j
d:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X != 7 {
		goto v
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(a6) == 0 {
		goto c
	}
v:
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	Fn2643(m, b+2576, b+128, 87824, 1168712)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	l = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = o
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y != 1 {
		goto w
	}
	if l != 1 {
		goto c
	}
	if base.F64_ne(K, o) != 0 {
		goto c
	}
	goto b
t:
	q = base.I32_wrap_i64(w)
	r = base.I32_wrap_i64(x)
	if r&-129 != 67 {
		goto x
	}
	if q&-129 == 67 {
		goto y
	}
x:
	if r != q {
		goto d
	}
	if base.I32_trunc_sat_f64_u(I) != base.I32_trunc_sat_f64_u(J) {
		goto d
	}
	goto b
y:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	W = Fn2625(m, b+160, b+144)
	a = m.M
	if W != 0 {
		goto b
	}
	goto d
w:
	s = base.I32_wrap_i64(l)
	t = base.I32_wrap_i64(y)
	if t&-129 != 67 {
		goto z
	}
	if s&-129 == 67 {
		goto A
	}
z:
	if t != s {
		goto c
	}
	if base.I32_trunc_sat_f64_u(K) == base.I32_trunc_sat_f64_u(o) {
		goto b
	}
	goto c
A:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	Z = Fn2625(m, b+112, b+96)
	a = m.M
	if Z == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ac, b, ad, ae, u, d, g, af, h, p, ag, v, w, x, ah, ai int32
	var aj, y, e, ak, i, q, al, z, A, B, C, am, D, an, E, F int32
	var ao, ap, aq, G, j, ar, k, r, as, H, I, J, at, au, K, l int32
	var av, n, s, aw, L, N, O, ax, ay, P, az, aA, aB, aC, Q, aD int32
	var aE, aF int32
	var o, aG, aH, aI, aJ, R, aK, aL, aM, S, T, f, U, t, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, V, W, a0, a1, a2 int64
	var a3, a4, a5, X, Y, a6, a7, c, Z, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, aa int64
	var bi, bj, bk, ab, bl, bm, bn, bo, bp, bq, br float64
	ac = m.G0
	b = ac - 2592
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ad-(b+512)) < 131073 {
		goto c
	}
	Fn935(m, b+512)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	u = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = *(*float64)(unsafe.Add(a, uint32(l3)))
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aG == 7 {
		goto i
	}
	g = u
j:
	if g == 0 {
		h = u
		goto k
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = af
k:
	if h == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[57])))
	if int32(uint32(p)>>16) != h {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	v = d + ag
	w = p & 65535
	x = w << 3
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aH
	bj = *(*float64)(unsafe.Add(a, uint32(v+x+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = bj
l:
	R = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = R
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aK
	if base.I32_wrap_i64(R) != 7 {
		goto e
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bk) != 0 {
		goto e
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aM
	S = 4678158093396213760
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = S
	T = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	Fn1400(m, b+2576, b+288, b+272, b+256)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if aj == 0 {
		goto m
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	t = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = ab
	y = 0
	bl = *(*float64)(unsafe.Add(a, uint32(l3)))
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aN == 7 {
		goto n
	}
	e = y
o:
	if e == 0 {
		i = y
		goto p
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	i = ak
p:
	if i == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[58])))
	if int32(uint32(q)>>16) != i {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	z = d + al
	A = q & 65535
	B = 3
	C = A << (uint(B) % 32)
	*(*float64)(unsafe.Add(a, uint32(z+C+q&65528)+8)) = ab
	*(*uint8)(unsafe.Add(a, uint32(z+A+C&524224))) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < uint32(B) {
		goto b
	}
	am = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	if D == am {
		goto b
	}
	if uint32(e) < uint32(D) {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	E = int32(uint32(e) >> 5)
	F = an + E&134217472 + E&224
	aO = *(*int64)(unsafe.Add(a, uint32(F)))
	aP = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if aO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(aP^-1) == 0 {
		goto b
	}
q:
	ao = *(*int32)(unsafe.Add(a, _consts[9]))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(e)>>9)))) = uint8(ap)
b:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aV
e:
	G = 0
	bm = *(*float64)(unsafe.Add(a, uint32(l3)))
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aW == 7 {
		goto r
	}
	j = G
s:
	if j == 0 {
		k = G
		goto t
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = ar
t:
	if k == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[59])))
	if int32(uint32(r)>>16) != k {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	H = d + as
	I = r & 65535
	J = I << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aX
	bn = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = bn
u:
	V = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a1
	Fn1738(m, b+2576, b+192, b+176)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	K = 0
	bo = *(*float64)(unsafe.Add(a, uint32(l3)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a2 == 7 {
		goto v
	}
	l = K
w:
	if l == 0 {
		n = K
		goto x
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = av
x:
	if n == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[60])))
	if int32(uint32(s)>>16) != n {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	L = d + aw
	N = s & 65535
	O = N << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = a3
	bp = *(*float64)(unsafe.Add(a, uint32(L+O+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = bp
y:
	X = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Fn2643(m, b+2576, b+144, 87840, 1291112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a6
	bq = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bq
	P = d + l1
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[61]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	br = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = br
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[51]))
	aB = Fn2512(m, az, 6)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = aB + aC
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aA + 136
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	Z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	bc = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn800(m, b+320, b+128, l1, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aE == 0 {
		goto z
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
A:
	m.G0 = b + 2592
	return
a:
	return
i:
	g = base.I32_trunc_sat_f64_u(bi)
	goto j
d:
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	Fn1556(m, b+2576, b+304, 91928, 1290824)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto l
m:
	Fn2532(m, 42, 67560)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e = base.I32_trunc_sat_f64_u(bl)
	goto o
f:
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	Fn1562(m, b+2576, b+240, 91928, b+224, 1290896, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
r:
	j = base.I32_trunc_sat_f64_u(bm)
	goto s
g:
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	Fn1556(m, b+2576, b+208, 91928, 1290968)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto u
v:
	l = base.I32_trunc_sat_f64_u(bo)
	goto w
h:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	Fn1556(m, b+2576, b+160, 98544, 1291040)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto y
z:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto A
}
func Fn847(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, G, g, H, I, d, J, K, L, N, e, O, P int32
	var Q, f, R, S, T, U int32
	var c, h, V, W, i, X, Y, j, k, l, n, Z, aa, ab, ac, o int64
	var p, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, q, r, ap int64
	var aq, ar, as, s, t, at, au, av, aw, ax, ay, az, aA, u, v, aB int64
	var aC, aD, aE, w, x, aF, aG, aH, aI, aJ, aK, aL, aM, y, aN, aO int64
	var aP, aQ int64
	var aR, z, A, aS, aT, aU, B, C float64
	D = m.G0
	b = D - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+640)) < 131073 {
		goto f
	}
	Fn935(m, b+640)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	g = G + l1
	aR = *(*float64)(unsafe.Add(a, uint32(g)+968))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(g)+976)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aR
	if h != 9 {
		goto j
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
	Fn1538(m, b+496, b+256)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(i+-1) {
		goto k
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+496))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f < 6 {
		goto b
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aU) == 0) != 0 {
		goto b
	}
	if f|128 == 195 {
		goto b
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	v = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = v
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Fn1158(m, b+592, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
l:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	aF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	Fn1199(m, b+576, b+64, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	Fn1578(m, l0, b+32, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
m:
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aM
n:
	y = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(y+-1) {
		goto o
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+608))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto c
	}
i:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
p:
	m.G0 = b + 2688
	return
a:
	return
j:
	al = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	Fn2643(m, b+560, b+384, 82136, 1469456)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ao
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e < 6 {
		goto d
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aT) == 0) != 0 {
		goto d
	}
	if e|128 == 195 {
		goto d
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	r = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	Fn1158(m, b+528, b+368, b+352)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
q:
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	at = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	Fn1199(m, b+512, b+336, b+320)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	Fn1713(m, b+608, b+304, b+288, b+272)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto n
g:
	j = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	Fn2643(m, b+576, b+224, 82136, 1155464)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d < 6 {
		goto e
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aS) == 0) != 0 {
		goto e
	}
	if d|128 == 195 {
		goto e
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	n = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = n
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	Fn1158(m, b+560, b+208, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
r:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	ad = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	Fn1199(m, b+544, b+176, b+160)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	Fn1713(m, l0, b+144, b+128, b+112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto m
k:
	if i == 0 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	H = Fn2518(m, b+240)
	a = m.M
	if H == 0 {
		goto h
	}
	goto g
e:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ac
	goto r
d:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = as
	goto q
b:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aE
	goto l
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4681160309895856128
	goto p
o:
	if y == 0 {
		goto i
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	U = Fn2518(m, b)
	a = m.M
	if U == 0 {
		goto i
	}
	goto c
	goto c
}
func Fn882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var S, b, T, U, V, W, t, u, v, X, w, Y, Z, aa, ab, ac int32
	var ad, ae, x, y, z, af, ag, ah, ai, aj, ak, al, am, A, an, ao int32
	var ap, aq, B, ar, as, at, au int32
	var f, av, aw, ax, ay, az, aA, aB, C, D, E, n, d, i, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, o, p, F, aV, G, H, aW, aX, aY, aZ, c, I, a0, a1, a2 int64
	var a3, j, e, a4, a5, a6, a7, k, l, a8, a9, J, q, ba, bb, K int64
	var g, L, r, N, O, bc, bd, be, h, P, s, Q, bf, R float64
	S = m.G0
	b = S - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+592)) < 131073 {
		goto c
	}
	Fn935(m, b+592)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	av = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	Fn2643(m, b+576, b+368, 88008, 1253096)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if ax == 1 {
		t = b + 576
		goto h
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = az
	Fn1032(m, b+512, b+352)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = b + 512
h:
	g = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
j:
	if v&18874368 == 0 {
		goto d
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	Fn2643(m, b+512, b+336, 87840, 1253168)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+512))
	C = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l5))) = O
	D = C & 4294967295
	if D != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto d
	}
k:
	w = *(*int32)(unsafe.Add(a, _consts[51]))
	E = 0
	n = D
	d = E
	i = E
e:
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	Fn2643(m, b+480, b+320, 87784, 1253240)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if aE != 1 {
		goto f
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_ne(bc, float64(22)) != 0 {
		goto f
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	Fn2643(m, b+480, b+304, 87936, 1253312)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if aa != 7 {
		k = d
		l = i
		goto g
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(bd) != 0 {
		k = d
		l = i
		goto g
	}
f:
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	Fn2643(m, b+480, b+288, 87784, 1253384)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if aJ != 1 {
		j = d
		goto b
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_ne(be, float64(30)) != 0 {
		j = d
		goto b
	}
	if n != 9 {
		goto l
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aL
	Fn1130(m, b+560, b+256)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
m:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if aQ == 1 {
		x = b + 560
		goto n
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	Fn1032(m, b+480, b+240)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = b + 480
n:
	h = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
p:
	if z&18874368 == 0 {
		j = d
		goto b
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	Fn2643(m, b+480, b+224, 87856, 1253528)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	Fn2643(m, b+480, b+208, 88296, 1253600)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	aV = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aV
	if base.I32_wrap_i64(F) != 7 {
		goto q
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(bf) == 0 {
		j = d
		goto b
	}
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if ah == 0 {
		goto r
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = G
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	aW = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	Fn1562(m, b+480, b+192, 88296, b+176, 1253672, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	Fn2643(m, b+528, b+160, 87840, 1253744)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if d != 6 {
		ak = 0
		al = Fn2512(m, ak, 6)
		a = m.M
		am = *(*int32)(unsafe.Add(a, _consts[1]))
		A = al + am
		*(*int32)(unsafe.Add(a, uint32(A)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(A))) = w + 580
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	Fn876(m, b+480, b+144, l2, b+128, b+112, b+96, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	j = 6
b:
	if i != 6 {
		ao = 0
		ap = Fn2512(m, ao, 6)
		a = m.M
		aq = *(*int32)(unsafe.Add(a, _consts[1]))
		B = ap + aq
		*(*int32)(unsafe.Add(a, uint32(B)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(B))) = w + 586
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	Fn882(m, b+480, b+64, l2, b+48, b+32, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	k = j
	l = 6
g:
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	Fn2643(m, b+480, b, 87808, 1253816)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+480))
	J = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = J
	*(*float64)(unsafe.Add(a, uint32(l5))) = R
	q = J & 4294967295
	if q != 7 {
		n = q
		d = k
		i = l
		goto e
	}
	if base.I32_trunc_sat_f64_u(R) != 0 {
		n = q
		d = k
		i = l
		goto e
	}
d:
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at == 0 {
		goto s
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
t:
	m.G0 = b + 2640
	return
a:
	return
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		u = 0
		goto u
	}
	L = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), L)), g)
	if base.F64_lt(r, float64(0)) != 0 {
		goto v
	}
	N = r
w:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
u:
	v = u
	goto j
v:
	N = base.F64_add(r, L)
	goto w
r:
	Fn2532(m, 42, 67560)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	Fn2643(m, b+480, b+272, 32800, 1253456)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aP
	goto m
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		y = 0
		goto x
	}
	P = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), P)), h)
	if base.F64_lt(s, float64(0)) != 0 {
		goto y
	}
	Q = s
z:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
x:
	z = y
	goto p
y:
	Q = base.F64_add(s, P)
	goto z
s:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto t
}
func Fn883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, b, F, G, H, I, J, K, L, N, k, O, P, l, Q, R int32
	var S, T, n, U, V, W, o, p, q, X, Y, Z, aa, ab, r, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, s, al, am, an int32
	var h, ao, ap, aq, ar, as, t, at, au, u, av, aw, c, v, ax, ay int64
	var az, aA, d, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, w, aM int64
	var e, aN, aO, aP, aQ, aR, aS, x, y, f, aT, aU, aV, aW, aX, aY int64
	var z, A, g, aZ, a0, a1, a2, a3, a4, B int64
	var a5, i, C, j, D, a6, a7 float64
	E = m.G0
	b = E - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+752)) < 131073 {
		goto c
	}
	Fn935(m, b+752)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	Fn2643(m, b+688, b+480, 87784, 1250720)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if aq != 1 {
		goto d
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_ne(a5, float64(30)) != 0 {
		goto d
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = as
	Fn2643(m, b+736, b+464, 87856, 1250792)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if J == 0 {
		goto e
	}
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	at = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	Fn1562(m, b+720, b+448, 88296, b+432, 1250864, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	Fn2643(m, b+704, b+416, 87840, 1253024)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	k = *(*int32)(unsafe.Add(a, _consts[51]))
	O = Fn2512(m, N, 6)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	l = O + P
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l))) = k + 580
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	ax = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	Fn876(m, b+672, b+400, l2, b+384, b+368, b+352, b+336)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = Fn2512(m, R, 6)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	n = S + T
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(n))) = k + 586
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	aB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	Fn882(m, b+560, b+320, l2, b+304, b+288, b+272)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am == 0 {
		goto f
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
g:
	m.G0 = b + 2800
	return
a:
	return
e:
	Fn2532(m, 42, 67560)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	Fn2643(m, b+736, b+256, 88008, 1253888)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if aH == 1 {
		o = b + 736
		goto h
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	Fn1032(m, b+688, b+240)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = b + 688
h:
	i = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
j:
	if q&33554432 == 0 {
		goto k
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	Fn2643(m, b+720, b+224, 87840, 1253960)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = w
	aM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aM
	if base.I32_wrap_i64(w) != 7 {
		goto l
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(a6) == 0 {
		goto b
	}
l:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[51]))
	aa = Fn2512(m, Y, 6)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	r = aa + ab
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(r))) = Z + 587
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	aN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	Fn883(m, b+672, b+208, l2, b+192, b+176, b+160)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	Fn2643(m, b+672, b+144, 87808, 1254032)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = y
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l5))) = y
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ae != 7 {
		goto n
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(a7) == 0 {
		goto b
	}
n:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	aT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	aV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	Fn883(m, b+672, b+128, l2, b+112, b+96, b+80)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	Fn2643(m, b+672, b+64, 87808, 1254032)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = A
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l5))) = A
	goto m
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		p = 0
		goto o
	}
	C = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), C)), i)
	if base.F64_lt(j, float64(0)) != 0 {
		goto p
	}
	D = j
q:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
o:
	q = p
	goto j
p:
	D = base.F64_add(j, C)
	goto q
k:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[51]))
	aj = Fn2512(m, ah, 6)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	s = aj + ak
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(s))) = ai + 586
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	Fn882(m, b+688, b+48, l2, b+32, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
f:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto g
}
func Fn888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, b, K, L, N, O, P, Q, R, S, d, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var e, al, am, f, g, h, i, an, ao, c, ap, aq, ar, as, j, k int64
	var at, au, l, n, av, aw, o, p, ax, ay, az, aA, aB, aC, aD, q int64
	var aE, aF, aG, r, s, aH, aI, t, u, aJ, aK, v, w, aL, aM, x int64
	var y, aN, aO, z, A, aP, aQ, B, C, aR, aS, D, E, aT, aU, F int64
	var G, aV, aW, aX, aY, H int64
	var I, aZ, a0 float64
	J = m.G0
	b = J - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+800)) < 131073 {
		goto c
	}
	Fn935(m, b+800)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	Fn2643(m, b+768, b+496, 87824, 1247336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f
	I = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = I
	g = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if base.I32_wrap_i64(f) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto e
	}
d:
	if g == 0 {
		goto f
	}
	h = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = an
	Fn1562(m, b+768, b+480, 87824, b+464, 1247408, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[51]))
	R = Fn2512(m, P, 6)
	a = m.M
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	d = R + S
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 597
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	ap = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = as
	Fn888(m, b+688, b+448, l2, b+432, b+416, b+400)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	if g == 0 {
		goto g
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	at = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	Fn1562(m, b+688, b+384, 87840, b+368, 1247480, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = n
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	Fn1562(m, b+688, b+352, 87792, b+336, 1247552, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = p
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	Fn1562(m, b+688, b+320, 87808, b+304, 1247624, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	Fn2643(m, b+688, b+288, 87784, 1247696)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if aB != 1 {
		goto b
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_ne(aZ, float64(5)) != 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	Fn2643(m, b+752, b+272, 87856, 1247768)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	aE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aE
	if base.I32_wrap_i64(q) != 7 {
		goto h
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.I32_trunc_sat_f64_u(a0) == 0 {
		goto b
	}
h:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	Fn871(m, b+688, l2, b+256)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = r
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = s
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	Fn1562(m, b+688, b+240, 87856, b+224, 1247840, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = u
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	Fn1562(m, b+688, b+208, 4488, b+192, 1247912, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = w
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	Fn1562(m, b+688, b+176, 87920, b+160, 1247984, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	aN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	Fn1562(m, b+688, b+144, 87976, b+128, 1248056, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	Fn1562(m, b+688, b+112, 87936, b+96, 1248128, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = C
	aR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn1562(m, b+688, b+80, 87904, b+64, 1248200, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn1562(m, b+688, b+48, 87856, b+32, 1248272, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = G
	aV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn1562(m, b+688, b+16, 87960, b, 1248344, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai == 0 {
		goto i
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
j:
	m.G0 = b + 2848
	return
a:
	return
g:
	Fn2532(m, 42, 67560)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2532(m, 42, 67560)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto j
}
func Fn891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, G, H, I, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, g, h, X, Y, Z, aa, i, ab, ac int32
	var c, ad, ae, af, ag, ah, ai, aj, ak, j, k, al, am, an, ao, ap int64
	var aq, ar, as, l, n, at, o, au, av, p, q, r, s, t, u, v int64
	var aw, ax, ay, az, aA, w, aB, aC, x, aD, aE, aF, aG, aH, aI, y int64
	var aJ, aK, aL, aM, aN, aO, z, aP, aQ, A int64
	var aR, aS, aT, d, f, aU, aV, e, B, C, aW, aX, aY, aZ, a0 float64
	D = m.G0
	b = D - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+400)) < 131073 {
		goto d
	}
	Fn935(m, b+400)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G != 7 {
		goto e
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aR) != 0 {
		goto e
	}
	d = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = d
	f = float64(0)
	if base.F64_gt(d, f)|base.F64_lt(d, f) != 1 {
		goto i
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	Fn2643(m, b+304, b+240, 87936, 1257920)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	Fn2643(m, b+336, b+224, 99552, 1257992)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	Fn2643(m, b+320, b+208, 99568, 1258064)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ao
i:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	Fn2643(m, b+304, b+192, 87936, 1258136)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if R != 7 {
		goto j
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(aU) == 0 {
		e = f
		goto k
	}
j:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	Fn2643(m, b+304, b+176, 87936, 1258208)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	Fn2643(m, b+304, b+160, 99552, 1258280)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = at
	o = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	aV = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(o) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aV) != 0))
k:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = e
	B = float64(0)
	if base.F64_gt(e, B)|base.F64_lt(e, B) != 1 {
		goto l
	}
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	Fn2643(m, b+304, b+144, 87936, 1258352)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	Fn2643(m, b+304, b+128, 99552, 1258424)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	Fn2643(m, b+304, b+112, 99568, 1258496)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l2))) = u
l:
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if v != 1 {
		goto m
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if aw != 1 {
		goto b
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_ne(C, aW) != 0 {
		goto b
	}
c:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2448
	return
a:
	return
e:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	Fn2643(m, b+304, b+288, 87936, 1257704)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if I != 7 {
		goto n
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(aS) == 0 {
		d = float64(0)
		goto f
	}
n:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	Fn2643(m, b+368, b+272, 87936, 1257776)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	Fn2643(m, b+352, b+256, 99552, 1257848)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+360))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+352))
	d = base.F64_convert_i32_u(base.B2i32(L != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aT) != 0))
	goto f
o:
	Fn2532(m, 42, 67560)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto g
	}
	if w != 7 {
		goto p
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aY) == 0 {
		goto g
	}
p:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	Fn2643(m, b+304, b+64, 99432, 1258568)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	if base.I32_wrap_i64(x) != 1 {
		goto q
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
h:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_add(aZ, float64(1))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aI
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	if base.I32_wrap_i64(y) == 0 {
		goto o
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	Fn1562(m, b+304, b+32, 99432, b+16, 1258640, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
g:
	z = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if z == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 2
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	i = base.B2i32(z != 7) | base.B2i32(base.I32_trunc_sat_f64_u(a0) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(i)
	if i != 1 {
		goto c
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	Fn873(m, b+368, l1, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
m:
	g = *(*int32)(unsafe.Add(a, uint32(b)+392))
	h = base.I32_wrap_i64(v)
	if h&-129 != 67 {
		goto r
	}
	if g&-129 == 67 {
		goto s
	}
r:
	if h != g {
		goto b
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(C) != base.I32_trunc_sat_f64_u(aX) {
		goto b
	}
	goto c
s:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	X = Fn2625(m, b+96, b+80)
	a = m.M
	if X != 0 {
		goto c
	}
	goto b
q:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	Fn1020(m, b+304, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, ap, b, g, u, v, f, w, x, aq, ar, as, at, au, av, y int32
	var q, z, A, B, C, r, D, E, F, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, G, j, h, aF, d, H, I, aG, n, aH, k, i, aI, e int32
	var J, K, aJ, o, aK, aL, c int32
	var p, L, N, O, P, Q, R, S, aM, aN, T, aO, aP, aQ, U, aR int64
	var aS, V, aT, aU, aV, W, X, Y, aW, aX, aY, aZ, Z, aa, a0, a1 int64
	var ab, ac, a2, a3, a4, a5, a6, a7, ad, ae, a8, a9, af, ag, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, ah, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, ai, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, aj, ak, s, al, am, t, an, ao, bG, bH, bI, bJ, bK, bL float64
	var bM, bN float64
	l = 0
	p = 0
	ap = m.G0
	b = ap - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	g = base.I32_wrap_i64(L)
	N = 4294967295
	O = L & N
	P = 7
	bE = *(*float64)(unsafe.Add(a, uint32(l0)))
	u = base.I32_trunc_sat_f64_u(bE)
	v = base.B2i32(g == l) | base.B2i32(O == P)&base.B2i32(u == l)
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f = base.I32_wrap_i64(Q)
	R = Q & N
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = base.I32_trunc_sat_f64_u(bF)
	x = base.B2i32(f == l) | base.B2i32(R == P)&base.B2i32(w == l)
	if x != 0 {
		goto k
	}
	if v == 0 {
		goto l
	}
k:
	c = v & x
a:
	m.G0 = b + 496
	return c
l:
	if g != 2 {
		goto m
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(S+-1) {
		goto n
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l0)))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != 1 {
		goto d
	}
	s = float64(1)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = s
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	ar = Fn1034(m, b+16, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	c = ar
	goto a
m:
	if f != 2 {
		goto o
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(U+-1) {
		goto p
	}
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) != 1 {
		goto e
	}
	t = float64(1)
i:
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = t
	aT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	au = Fn1034(m, b+64, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	c = au
	goto a
d:
	s = float64(0)
	goto h
n:
	if S == 0 {
		goto d
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aq = Fn2518(m, b+32)
	a = m.M
	if aq == 0 {
		goto d
	}
	s = float64(1)
	goto h
b:
	return 0
o:
	y = -129
	q = f & y
	z = 67
	A = 5
	W = 7
	B = 0
	C = base.B2i32(q != z) & (base.B2i32(A < f) & (base.B2i32(R != W) | base.B2i32(w != B)))
	r = g & y
	D = base.B2i32(r != z) & (base.B2i32(A < g) & (base.B2i32(O != W) | base.B2i32(u != B)))
	if D != 1 {
		goto j
	}
	if C == 0 {
		goto j
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if Y != 1 {
		goto q
	}
	if X != 1 {
		goto c
	}
	if base.F64_ne(an, ao) != 0 {
		goto c
	}
	c = 1
	goto a
e:
	t = float64(0)
	goto i
p:
	if U == 0 {
		goto e
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	at = Fn2518(m, b+80)
	a = m.M
	if at == 0 {
		goto e
	}
	t = float64(1)
	goto i
j:
	if D == 0 {
		goto r
	}
	if g != 10 {
		goto s
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Z
	aa = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aa
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	Fn1158(m, b+464, b+176, b+160)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
t:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	az = Fn1034(m, b+144, b+128)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	c = az
	goto a
c:
	c = 0
	goto a
q:
	E = base.I32_wrap_i64(X)
	F = base.I32_wrap_i64(Y)
	if F&-129 != 67 {
		goto u
	}
	if E&-129 == 67 {
		goto v
	}
u:
	if F != E {
		goto c
	}
	if base.I32_trunc_sat_f64_u(an) != base.I32_trunc_sat_f64_u(ao) {
		goto c
	}
	c = 1
	goto a
v:
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	aw = Fn2625(m, b+112, b+96)
	a = m.M
	if aw == 0 {
		goto c
	}
	c = 1
	goto a
r:
	if C == 0 {
		goto w
	}
	if f != 10 {
		goto x
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ad
	ae = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ae
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	Fn1158(m, b+448, b+272, b+256)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
y:
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	aD = Fn1034(m, b+240, b+224)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	c = aD
	goto a
s:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ab
	ac = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ac
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	Fn1158(m, b+464, b+208, b+192)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto t
w:
	G = 67
	if base.B2i32(r == G)&base.B2i32(q == G) != 0 {
		goto z
	}
	if g != f {
		goto A
	}
z:
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	j = b + 336
	h = b + 320
	aF = m.G0
	d = aF - 32
	m.G0 = d
	ah = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if ah != 1 {
		goto B
	}
	bk = *(*int64)(unsafe.Add(a, uint32(h)+8))
	bG = *(*float64)(unsafe.Add(a, uint32(j)))
	bH = *(*float64)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(bk == 1) & base.F64_eq(bG, bH)
f:
	m.G0 = d + 32
	c = base.B2i32(n != 0)
	goto a
x:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = af
	ag = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ag
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	Fn1158(m, b+448, b+304, b+288)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto y
A:
	if r != 67 {
		goto C
	}
	if f == 1 {
		goto D
	}
	c = 0
	goto a
B:
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	I = base.I32_wrap_i64(ah)
	if I&-129 != 67 {
		goto E
	}
	if H&-129 == 67 {
		bl = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = bl
		bm = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = bm
		bn = *(*int64)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(d))) = bn
		bo = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = bo
		aG = Fn2625(m, d+16, d)
		a = m.M
		n = aG
		goto f
	}
E:
	if I != H {
		n = 0
		goto f
	}
	bI = *(*float64)(unsafe.Add(a, uint32(j)))
	bJ = *(*float64)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(base.I32_trunc_sat_f64_u(bI) == base.I32_trunc_sat_f64_u(bJ))
	goto f
C:
	if q == 67 {
		goto F
	}
	c = 0
	goto a
D:
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bq
	Fn1150(m, b+432, b+384)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bu
	k = b + 368
	i = b + 352
	aI = m.G0
	e = aI - 32
	m.G0 = e
	ai = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if ai != 1 {
		goto G
	}
	bv = *(*int64)(unsafe.Add(a, uint32(i)+8))
	bK = *(*float64)(unsafe.Add(a, uint32(k)))
	bL = *(*float64)(unsafe.Add(a, uint32(i)))
	o = base.B2i32(bv == 1) & base.F64_eq(bK, bL)
g:
	m.G0 = e + 32
	c = base.B2i32(o != 0)
	goto a
G:
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = base.I32_wrap_i64(ai)
	if K&-129 != 67 {
		goto H
	}
	if J&-129 == 67 {
		bw = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = bw
		bx = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = bx
		by = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(e))) = by
		bz = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bz
		aJ = Fn2625(m, e+16, e)
		a = m.M
		o = aJ
		goto g
	}
H:
	if K != J {
		o = 0
		goto g
	}
	bM = *(*float64)(unsafe.Add(a, uint32(k)))
	bN = *(*float64)(unsafe.Add(a, uint32(i)))
	o = base.B2i32(base.I32_trunc_sat_f64_u(bM) == base.I32_trunc_sat_f64_u(bN))
	goto g
F:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bD
	aK = Fn1034(m, b+416, b+400)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	c = aK
	goto a
}
func Fn1055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, r, G, ax, ay, H, s, c, g, I, az, aA, aB, J, aC, aD int64
	var K, L, aE, aF, aG, aH, aI, aJ, aK, q, aL, aM, N, O, P, Q int64
	var aN, z, h, R, aO, aP, aQ, S, aR, aS, aT, aU, i, t int64
	var aV, b, T, U, aW, aX, aY, V, A, j, W, aZ, n, X, f, B int32
	var a0, Y, o, a1, a2, a3, Z, a4, aa, a5, ab, a6, ac, a7, a8, ad int32
	var ae, af, ag, ah, a9, ai, aj, ak, ba, al, am, an, C, u, bb, bc int32
	var bd, be, v, bf, ao, w, ap, aq, p, bg, bh, bi, ar, bj, as, D int32
	var bk int32
	var bl, bm, bn, at, au, k, d, av, E, F, x, l, aw, y float64
	_, _, _ = a0, a7, a8
	e = 0
	aV = m.G0
	b = aV - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	T = Fn2638(m, b+224, b+208)
	a = m.M
	if T != 2 {
		V = T
		goto i
	}
	if G == 2 {
		goto b
	}
	if G&4294967167 != 67 {
		goto b
	}
	U = base.I32_trunc_sat_f64_u(bl)
	if U != 0 {
		goto r
	}
	t = r
	y = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 368
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 72
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(bm)
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(A)
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	W = j + A
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if aZ != 0 {
		goto s
	}
	t = 1
	y = float64(0)
	goto c
i:
	if V == 0 {
		goto b
	}
	t = r
	y = float64(0)
	goto c
r:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+U)))
	V = base.B2i32(aY == aW)
	goto i
s:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	n = j + A
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = base.I32_trunc_sat_f64_u(bn)
	at = *(*float64)(unsafe.Add(a, uint32(l3)))
	au = float64(0)
	f = 0
	c = 1
	k = au
	d = au
	B = W
t:
	a0 = base.B2i32(-1 < f)
	if -1 < f {
		o = f
		goto u
	}
	if base.F64_gt(k, float64(0)) != 0 {
		goto v
	}
	Y = 0
w:
	o = Y
u:
	if 2147483646 < uint32(o) {
		goto j
	}
	if base.F64_ne(k, base.F64_convert_i32_u(o)) != 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(a1) <= uint32(o) {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(a2) <= uint32(o) {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+a3+o<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
e:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
y:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	aa = Fn2638(m, b+160, b+144)
	a = m.M
	if aa != 2 {
		ab = aa
		goto z
	}
	if base.B2i32(base.I32_wrap_i64(H) != 2)&base.B2i32(H&4294967167 == 67) == 0 {
		goto k
	}
	if X == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+X)))
	ab = base.B2i32(a5 == 0)
z:
	if ab == 0 {
		goto k
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
B:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	av = *(*float64)(unsafe.Add(a, uint32(b)+256))
	ac = Fn2638(m, b+96, b+80)
	a = m.M
	if ac != 2 {
		ai = ac
		goto l
	}
	a7 = base.B2i32(s&4294967295 == 2)
	if s&4294967295 == 2 {
		goto C
	}
	E = at
D:
	a8 = base.B2i32(base.I32_wrap_i64(q) == 2)
	if base.I32_wrap_i64(q) == 2 {
		goto E
	}
	F = av
F:
	if s&4294967295 == 2 {
		goto G
	}
	N = s
H:
	ad = base.I32_wrap_i64(N)
	if base.I32_wrap_i64(q) == 2 {
		goto I
	}
	O = q
J:
	ae = base.I32_wrap_i64(O)
	if ae&-129 != 67 {
		goto m
	}
	if ad != 1 {
		goto m
	}
	if base.F64_ne(E, float64(0)) != 0 {
		i = c
		l = d
		goto a
	}
	af = base.I32_trunc_sat_f64_u(F)
	if af != 0 {
		ah = af
		goto n
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
	aN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aj = Fn2638(m, b+64, b+48)
	a = m.M
	if aj != 2 {
		al = aj
		goto K
	}
	if c&4294967167 != 67 {
		z = c
		x = d
		goto p
	}
	ak = base.I32_trunc_sat_f64_u(d)
	if ak == 0 {
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+ak)))
	al = base.B2i32(ba == 0)
K:
	if al == 0 {
		z = c
		x = d
		goto p
	}
L:
	am = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[3]))))
	C = am * 12
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	bb = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	if uint32(bb) <= uint32(u) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4]))) = u + an
	bc = *(*int32)(unsafe.Add(a, _consts[6]))
	bd = 72
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(u)>>4)))) = uint8(bd)
	v = u
N:
	bf = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	w = ao + v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 4
	ap = v + 16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	base.MemoryFill(m, ao+ap, int32(0), int32(32))
	z = 72
	x = base.F64_convert_i32_u(v)
p:
	if -1 < f {
		p = f
		goto O
	}
	if base.F64_gt(k, float64(0)) != 0 {
		goto P
	}
	aq = 0
Q:
	p = aq
O:
	if 2147483646 < uint32(p) {
		goto q
	}
	if base.F64_ne(k, base.F64_convert_i32_u(p)) != 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bg) <= uint32(p) {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(bh) <= uint32(p) {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+bi+p<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
g:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
S:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn2617(m, b+352, base.I32_trunc_sat_f64_u(x), b)
	a = m.M
	i = z
	l = x
a:
	as = f + 1
	if as < f {
		goto T
	}
	D = as
U:
	aw = base.F64_convert_i32_s(D)
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(aw, base.F64_convert_i32_u(bk)) != 0 {
		f = D
		c = i
		k = aw
		d = l
		B = n
		goto t
	}
	t = i
	y = l
	goto c
v:
	Y = -1
	goto w
d:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	goto e
j:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = k
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	aB = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	Fn1152(m, b+304, b+192, b+176)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto h
	}
	goto y
x:
	if g&4398046511104 != 0 {
		Z = b + 352
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
h:
	return
k:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	Fn1632(m, b+256, b+128, b+112)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto h
	}
	goto B
l:
	if ai == 0 {
		i = c
		l = d
		goto a
	}
	goto o
C:
	E = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(at))
	goto D
E:
	F = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(av))
	goto F
G:
	N = 1
	goto H
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(j+ah)))
	ai = base.B2i32(a9 == 0)
	goto l
m:
	if ae != 1 {
		i = c
		l = d
		goto a
	}
	if ad&-129 != 67 {
		i = c
		l = d
		goto a
	}
	if base.F64_ne(F, float64(0)) != 0 {
		i = c
		l = d
		goto a
	}
	ag = base.I32_trunc_sat_f64_u(E)
	if ag == 0 {
		goto o
	}
	ah = ag
	goto n
I:
	O = 1
	goto J
M:
	be = Fn2534(m, an, 72)
	a = m.M
	v = be
	goto N
P:
	aq = -1
	goto Q
f:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	goto g
q:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = k
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	aO = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	Fn1152(m, b+288, b+32, b+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto h
	}
	goto S
R:
	if h&4398046511104 != 0 {
		ar = b + 352
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
T:
	D = 2147483647
	goto U
}
func Fn1126(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var gp, l, c, aQ, cr, cs, gq, ct, ah, gr, ai, aj, cu, L, cv, cw int32
	var N, aR, gs, aS, aT, gt, cx, r, ak, cy, cz, gu, C, O, gv, gw int32
	var gx, aU, gy, cA, aV, al, gz, gA, cB, gB, gC, gD, gE, cC, cD, aW int32
	var am, gF, gG, gH, cE, gI, D, P, gJ, gK, gL, aX, gM, cF, aY, an int32
	var gN, gO, cG, gP, gQ, gR, gS, s, t, gT, f, cH, cI, cJ, cK, gU int32
	var gV, gW, cL, cM, gX, gY, gZ, cN, cO, aZ, i, ao, cP, cQ, cR, cS int32
	var cT, ap, a0, cU, g0, cV, cW, cX, a1, cY, a2, a3, a4, cZ, c0, c1 int32
	var c2, a5, a6, a7, c3, c4, c5, c6, c7, c8, g1, g, c9, da, db, dc int32
	var g2, g3, g4, dd, de, g5, g6, g7, df, dg, a8, j, aq, dh, di, dj int32
	var dk, dl, ar, a9, x, dm, dn, do, dp, ba, dq, Q, dr, n, ds, bb int32
	var bc, b, h, y, g8, g9, d, dt, du, dv, dw, dx, dy, bd, dz, dA int32
	var as, be, bf, E, dB, dC, at, R, au, S, dD, T, z, av, bg, bh int32
	var dE, bi, dF, bj, dG, dH, dI, dJ, dK, bk, bl, dL, bm, dM, dN, dO int32
	var bn, bo, dP, bp, dQ, dR, dS, dT, dU, dV, aw, F, bq, br, dW, bs int32
	var dX, bt, dY, dZ, d0, d1, d2, bu, bv, d3, bw, d4, d5, d6, bx, by int32
	var d7, bz, d8, d9, ea, eb, ec, ed, ee, ax, ef, U, V, eg, W, A int32
	var ay, bA, bB, eh, bC, ei, bD, ej, ek, el, em, en, bE, bF, eo, bG int32
	var ep, eq, er, bH, bI, es, bJ, et, eu, ev, ew, ex, ey, az, bK, bL int32
	var ez, bM, eA, bN, eB, eC, eD, eE, eF, bO, eG, bP, bQ, eH, eI, eJ int32
	var bR, bS, eK, bT, eL, eM, eN, eO, eP, eQ, bU, eR, eS, eT, eU, bV int32
	var eV, e, X, ha, bW, hb, eW, hc, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var hd, e5, bX, bY, e6, bZ, b0, he, aA, b1, hf, hg, e7, e8, aB, e9 int32
	var b2, hh, b3, hi, hj, Y, fa, u, G, fb, fc, fd, fe, ff, fg, hk int32
	var H, Z, hl, hm, hn, b4, ho, fh, b5, aC, hp, hq, fi, hr, hs, ht int32
	var hu, fj, fk, b6, aD, hv, hw, hx, fl, hy, I, aa, hz, hA, hB, b7 int32
	var hC, fm, b8, aE, hD, hE, fn, hF, hG, hH, hI, aF, b9, fo, ab, fp int32
	var hJ, ca, cb, ac, fq, hK, fr, cc, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, hL, hM, o, p, v, fB, cd, fC, fD int32
	var hN, aG, hO, aH, w, ce, ad, aI, ae, af, aJ, ag, k, J, hP, B float64
	var hQ, hR, fE, fF, hS, fG, K, q, fH, fI float64
	var hT, hU, hV, fJ, hW, hX, fK, cf, hY, hZ, fL, fM, cg, fN, ch, fO int64
	var fP, aK, fQ, fR, fS, h0, h1, h2, fT, ci, h3, h4, fU, fV, cj, fW int64
	var ck, fX, fY, aL, fZ, f0, f1, h5, aM, f2, f3, h6, aN, f4, f5, h7 int64
	var h8, h9, ia, ib, f6, cl, ic, id, f7, f8, cm, f9, cn, ga, gb, aO int64
	var gc, gd, ge, ie, ig, ih, gf, co, ii, ij, gg, gh, cp, gi, cq, gj int64
	var gk, aP, gl, gm, gn, ik int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gw, gB, gE, gK, gP, gS, hb, hc, he, hm, hr, hu, hA, hF, hI
	gp = m.G0
	l = gp - 48
	m.G0 = l
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	hN = *(*float64)(unsafe.Add(a, uint32(l1)))
	aQ = base.I32_trunc_sat_f64_u(hN)
	cr = *(*int32)(unsafe.Add(a, uint32(c+aQ)))
	if cr != -1 {
		r = cr
		goto I
	}
	hT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = hU
	cs = l + 16
	aG = float64(0)
	gq = 0
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	hO = *(*float64)(unsafe.Add(a, uint32(cs)))
	ah = ct + base.I32_trunc_sat_f64_u(hO)
	gr = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ct+(gr-ai)+-4)))
	if aj < gq {
		w = aG
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if -1 < cu {
		aT = cu
		goto o
	}
	hV = *(*int64)(unsafe.Add(a, uint32(cs)+8))
	L = base.I32_wrap_i64(hV)
	if 83 <= L {
		goto J
	}
	N = 1
h:
	aR = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if -1 < aR {
		goto K
	}
	if aj < ai {
		w = aG
		goto e
	}
	aH = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aj-ai), base.F64_convert_i32_u(N)))
	if base.F64_gt(aH, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(aH, float64(2.147483648e+09)) == 0 {
		goto p
	}
	aS = base.I32_trunc_sat_f64_s(aH)
L:
	if aS < 0 {
		w = aG
		goto e
	}
	aT = aS
o:
	w = base.F64_convert_i32_u(aT)
e:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto q
	}
	cx = base.I32_trunc_sat_f64_s(w)
M:
	r = cx
I:
	fJ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	ak = r << 1
	cy = ak + 6
	if uint32(cy) < 8193 {
		goto N
	}
	cz = 67
	gu = m.G0
	C = gu - 32
	m.G0 = C
	O = cy
r:
	gv = *(*int32)(unsafe.Add(a, _consts[7]))
	if gv != 0 {
		goto O
	}
	Fn2536(m)
	a = m.M
	goto r
J:
	if !(85 <= uint32(L)) {
		N = 2
		goto h
	}
	if !(87 <= uint32(L)) {
		N = 4
		goto h
	}
	if L == 90 {
		goto P
	}
	cv = 8
Q:
	if L == 89 {
		goto R
	}
	cw = cv
S:
	N = cw
	goto h
P:
	cv = 4
	goto Q
R:
	cw = 2
	goto S
p:
	gs = Fn2521(m, aH)
	a = m.M
	aS = gs
	goto L
K:
	if aR*N+ai <= aj {
		aT = aR
		goto o
	}
	w = aG
	goto e
q:
	gt = Fn2521(m, w)
	a = m.M
	cx = gt
	goto M
i:
	if uint32(aQ) < 2147483647 {
		goto T
	}
	t = 2147483647
U:
	ce = base.F64_convert_i32_u(s)
	if fJ == 67 {
		goto V
	}
	gT = m.G0
	f = gT - 64
	m.G0 = f
	if l2 != 0 {
		goto W
	}
	cH = 33777616
X:
	aM = *(*int64)(unsafe.Add(a, uint32(cH)))
	if l2 != 0 {
		goto Y
	}
	cI = 33777608
Z:
	ad = *(*float64)(unsafe.Add(a, uint32(cI)))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ad
	f2 = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = f2
	f3 = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = f3
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aM
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = f3
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = f2
	h6 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = h6
	cJ = Fn2638(m, f+16, f)
	a = m.M
	if cJ != 2 {
		cL = cJ
		goto aa
	}
	if base.I32_wrap_i64(aM) == 2 {
		ae = ad
		goto c
	}
	if aM&4294967167 != 67 {
		ae = ad
		goto c
	}
	cK = base.I32_trunc_sat_f64_u(ad)
	if cK == 0 {
		goto ab
	}
	gU = 0
	gV = *(*int32)(unsafe.Add(a, _consts[1]))
	gW = *(*int32)(unsafe.Add(a, uint32(gV+cK)))
	cL = base.B2i32(gW == gU)
aa:
	if cL == 0 {
		ae = ad
		goto c
	}
ab:
	if l2 != 0 {
		goto ac
	}
	cM = 3
ad:
	gX = 0
	gY = *(*int32)(unsafe.Add(a, _consts[1]))
	gZ = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	cN = Fn2512(m, gZ, gX)
	a = m.M
	cO = 2147483647
	if uint32(cN) < uint32(cO) {
		goto ae
	}
	aZ = cO
af:
	i = 0
	ao = gY + aZ
ag:
	if 127 < uint32(i) {
		goto ah
	}
	if l2 != 0 {
		goto ai
	}
	if uint32(i+-65) < 26 {
		goto aj
	}
	cP = i
ak:
	cT = cP
al:
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(cT)
am:
	i = i + 1
	ao = ao + 2
	goto ag
N:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak+13)>>3))+uint32(_consts[64]))))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(cC<<1)+uint32(_consts[3]))))
	aW = cC * 12
	am = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[4])))
	gF = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[5])))
	if uint32(gF) <= uint32(am) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[4]))) = am + cD
	gG = *(*int32)(unsafe.Add(a, _consts[6]))
	gH = 67
	*(*uint8)(unsafe.Add(a, uint32(gG+int32(uint32(am)>>4)))) = uint8(gH)
	s = am
	goto i
ao:
	s = cB
	goto i
ap:
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = gC
	*(*int32)(unsafe.Add(a, uint32(C))) = O
	h0 = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(h0) >> 20)
	gD = *(*int32)(unsafe.Add(a, _consts[67]))
	gE = Fn2506(m, gD, 33561962, C)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = C + 32
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4]))) = al + cA
	gA = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(gA+int32(uint32(al)>>4)))) = uint8(cz)
	cB = al
	goto s
O:
	gw = 0
	hW = *(*int64)(unsafe.Add(a, _consts[68]))
	hX = *(*int64)(unsafe.Add(a, _consts[69]))
	fK = hW + hX
	cf = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	hY = *(*int64)(unsafe.Add(a, _consts[71]))
	if hY < 51 {
		ch = cf
		goto ar
	}
	hZ = *(*int64)(unsafe.Add(a, _consts[72]))
	fL = hZ << 1
	fM = 134217728
	if fL < fM {
		goto as
	}
	cg = fM
at:
	if cf < cg {
		goto au
	}
	fN = cf
av:
	ch = fN
ar:
	fO = 134217728
	fP = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(fP) < uint64(fO) {
		goto aw
	}
	aK = 0
ax:
	fQ = 1048576
	if uint64(fQ) < uint64(aK) {
		goto ay
	}
	fR = fQ
az:
	if uint64(aK) < uint64(ch) {
		goto aA
	}
	fS = ch
aB:
	if fK < fS {
		goto aC
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn2555(m, fK)
	a = m.M
aC:
	if uint32(O) < 8193 {
		goto aD
	}
	gx = Fn2556(m, O, cz)
	a = m.M
	cB = gx
	goto s
as:
	cg = fL
	goto at
au:
	fN = cg
	goto av
aw:
	aK = int64(uint64(fO-fP) >> 2)
	goto ax
ay:
	fR = aK
	goto az
aA:
	fS = fR
	goto aB
aD:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[64]))))
	gy = Fn2554(m, aU)
	a = m.M
	if gy == 0 {
		goto ap
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[3]))))
	aV = aU * 12
	al = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	gz = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[5])))
	if uint32(gz) <= uint32(al) {
		O = cA
		goto r
	}
	goto aq
an:
	cE = 67
	gI = m.G0
	D = gI - 32
	m.G0 = D
	P = cD
t:
	gJ = *(*int32)(unsafe.Add(a, _consts[7]))
	if gJ != 0 {
		goto aE
	}
	Fn2536(m)
	a = m.M
	goto t
aF:
	s = cG
	goto i
aG:
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = gQ
	*(*int32)(unsafe.Add(a, uint32(D))) = P
	h5 = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(h5) >> 20)
	gR = *(*int32)(unsafe.Add(a, _consts[67]))
	gS = Fn2506(m, gR, 33561962, D)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = D + 32
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[4]))) = an + cF
	gO = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(gO+int32(uint32(an)>>4)))) = uint8(cE)
	cG = an
	goto u
aE:
	gK = 0
	h1 = *(*int64)(unsafe.Add(a, _consts[68]))
	h2 = *(*int64)(unsafe.Add(a, _consts[69]))
	fT = h1 + h2
	ci = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	h3 = *(*int64)(unsafe.Add(a, _consts[71]))
	if h3 < 51 {
		ck = ci
		goto aI
	}
	h4 = *(*int64)(unsafe.Add(a, _consts[72]))
	fU = h4 << 1
	fV = 134217728
	if fU < fV {
		goto aJ
	}
	cj = fV
aK:
	if ci < cj {
		goto aL
	}
	fW = ci
aM:
	ck = fW
aI:
	fX = 134217728
	fY = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(fY) < uint64(fX) {
		goto aN
	}
	aL = 0
aO:
	fZ = 1048576
	if uint64(fZ) < uint64(aL) {
		goto aP
	}
	f0 = fZ
aQ:
	if uint64(aL) < uint64(ck) {
		goto aR
	}
	f1 = ck
aS:
	if fT < f1 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn2555(m, fT)
	a = m.M
aT:
	if uint32(P) < 8193 {
		goto aU
	}
	gL = Fn2556(m, P, cE)
	a = m.M
	cG = gL
	goto u
aJ:
	cj = fU
	goto aK
aL:
	fW = cj
	goto aM
aN:
	aL = int64(uint64(fX-fY) >> 2)
	goto aO
aP:
	f0 = aL
	goto aQ
aR:
	f1 = f0
	goto aS
aU:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[64]))))
	gM = Fn2554(m, aX)
	a = m.M
	if gM == 0 {
		goto aG
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[3]))))
	aY = aX * 12
	an = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[4])))
	gN = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[5])))
	if uint32(gN) <= uint32(an) {
		P = cF
		goto t
	}
	goto aH
T:
	t = aQ
	goto U
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = fI
	m.G0 = l + 48
	return
w:
	if r <= Q {
		fC = Q
		fH = ce
		goto aV
	}
	if l2 != 0 {
		goto aW
	}
	n = 3
aX:
	if l2 != 0 {
		goto aY
	}
	ds = 36208
aZ:
	bb = c + ds
	bc = c + t
	b = Q
	h = Q
	k = ce
	y = r
a0:
	if fJ != 67 {
		goto a1
	}
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(bc+h<<1)+4)))
	d = g8
a2:
	if 127 < uint32(d) {
		goto a3
	}
	if l2 == 0 {
		goto a4
	}
	if uint32(d+-97) < 26 {
		goto a5
	}
	dt = d
a6:
	dv = dt
a7:
	dw = 1
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k)+b<<(uint(dw)%32))+4)) = uint16(dv)
	dx = b + dw
	if dx < b {
		goto a8
	}
	dy = dx
a9:
	o = dy
	p = h
	q = k
	v = y
a:
	fB = p + 1
	if fB < p {
		goto ba
	}
	cd = fB
bb:
	if cd < r {
		b = o
		h = cd
		k = q
		y = v
		goto a0
	}
	fC = o
	fH = q
aV:
	fD = base.I32_trunc_sat_f64_u(fH)
	*(*int32)(unsafe.Add(a, uint32(c+fD))) = fC
	fI = base.F64_convert_i32_u(fD)
	goto v
V:
	if ak < 1 {
		goto x
	}
	ap = ak + t
	a0 = t
	cU = 0
bc:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+4+a0))))
	cV = cU | g0
	cW = a0 + 2
	if cW < ap {
		a0 = cW
		cU = cV
		goto bc
	}
	if 127 < cV {
		goto bd
	}
	cX = 2147483647
	if uint32(s) < uint32(cX) {
		goto be
	}
	a1 = cX
bf:
	if l2 == 0 {
		goto bg
	}
	cY = c + 4
	a2 = cY + a1
	a3 = t
bh:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(cY+a3))))
	if uint32((a4+-97)&65535) < 26 {
		goto bi
	}
	cZ = a4
bj:
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(cZ)
	c0 = 2
	c1 = a3 + c0
	if c1 < ap {
		a2 = a2 + c0
		a3 = c1
		goto bh
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c+s))) = r
	fI = ce
	goto v
bk:
	Q = 0
	dr = base.I32_trunc_sat_f64_u(ae)
	goto w
W:
	cH = 33777600
	goto X
Y:
	cI = 33777592
	goto Z
c:
	m.G0 = f + 64
	goto bk
ac:
	cM = 2
	goto ad
ae:
	aZ = cN
	goto af
ah:
	cR = Fn1620(m, cM, i)
	a = m.M
	if 1114111 < cR {
		goto bl
	}
	cS = cR
bm:
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(cS)
	if i != 1535 {
		goto am
	}
	aI = base.F64_convert_i32_u(aZ)
	if l2 == 0 {
		goto bn
	}
	*(*int64)(unsafe.Add(a, _consts[73])) = 195
	*(*float64)(unsafe.Add(a, _consts[74])) = aI
	ae = aI
	goto c
ai:
	if uint32(i+-97) < 26 {
		goto bo
	}
	cQ = i
bp:
	cT = cQ
	goto al
aj:
	cP = i + 32
	goto ak
bo:
	cQ = i + -32
	goto bp
bl:
	cS = 0
	goto bm
bn:
	*(*int64)(unsafe.Add(a, _consts[75])) = 195
	*(*float64)(unsafe.Add(a, _consts[76])) = aI
	ae = aI
	goto c
bd:
	c6 = c + 4
	c7 = 2147483647
	if uint32(s) < uint32(c7) {
		goto bq
	}
	c8 = c7
br:
	g1 = m.G0
	g = g1 - 64
	m.G0 = g
	if l2 != 0 {
		goto bs
	}
	c9 = 33777616
bt:
	aN = *(*int64)(unsafe.Add(a, uint32(c9)))
	if l2 != 0 {
		goto bu
	}
	da = 33777608
bv:
	af = *(*float64)(unsafe.Add(a, uint32(da)))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = af
	f4 = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = f4
	f5 = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = f5
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aN
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aN
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = f5
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = f4
	h7 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = h7
	db = Fn2638(m, g+16, g)
	a = m.M
	if db != 2 {
		dd = db
		goto bw
	}
	if base.I32_wrap_i64(aN) == 2 {
		ag = af
		goto d
	}
	if aN&4294967167 != 67 {
		ag = af
		goto d
	}
	dc = base.I32_trunc_sat_f64_u(af)
	if dc == 0 {
		goto bx
	}
	g2 = 0
	g3 = *(*int32)(unsafe.Add(a, _consts[1]))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+dc)))
	dd = base.B2i32(g4 == g2)
bw:
	if dd == 0 {
		ag = af
		goto d
	}
bx:
	if l2 != 0 {
		goto by
	}
	de = 3
bz:
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[1]))
	g7 = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	df = Fn2512(m, g7, g5)
	a = m.M
	dg = 2147483647
	if uint32(df) < uint32(dg) {
		goto bA
	}
	a8 = dg
bB:
	j = 0
	aq = g6 + a8
bC:
	if 127 < uint32(j) {
		goto bD
	}
	if l2 != 0 {
		goto bE
	}
	if uint32(j+-65) < 26 {
		goto bF
	}
	dh = j
bG:
	dl = dh
bH:
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(dl)
bI:
	j = j + 1
	aq = aq + 2
	goto bC
be:
	a1 = s
	goto bf
bg:
	c2 = c + 4
	a5 = c2 + a1
	a6 = t
bJ:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c2+a6))))
	if uint32((a7+-65)&65535) < 26 {
		goto bK
	}
	c3 = a7
bL:
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(c3)
	c4 = 2
	c5 = a6 + c4
	if c5 < ap {
		a5 = a5 + c4
		a6 = c5
		goto bJ
	}
	goto x
bi:
	cZ = a4 + -32
	goto bj
bK:
	c3 = a7 | 32
	goto bL
bq:
	c8 = s
	goto br
bM:
	ar = t
	a9 = c6 + c8
bN:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c6+ar))))
	if 127 < uint32(x) {
		dq = ar
		goto bO
	}
	if l2 == 0 {
		goto bP
	}
	if uint32((x+-97)&65535) < 26 {
		goto bQ
	}
	dm = x
bR:
	do = dm
bS:
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(do)
	dp = 2
	ba = ar + dp
	if ba < ap {
		ar = ba
		a9 = a9 + dp
		goto bN
	}
	dq = ba
bO:
	Q = (dq - t) >> 1
	dr = base.I32_trunc_sat_f64_u(ag)
	goto w
bs:
	c9 = 33777600
	goto bt
bu:
	da = 33777592
	goto bv
d:
	m.G0 = g + 64
	goto bM
by:
	de = 2
	goto bz
bA:
	a8 = df
	goto bB
bD:
	dj = Fn1620(m, de, j)
	a = m.M
	if 1114111 < dj {
		goto bT
	}
	dk = dj
bU:
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(dk)
	if j != 1535 {
		goto bI
	}
	aJ = base.F64_convert_i32_u(a8)
	if l2 == 0 {
		goto bV
	}
	*(*int64)(unsafe.Add(a, _consts[73])) = 195
	*(*float64)(unsafe.Add(a, _consts[74])) = aJ
	ag = aJ
	goto d
bE:
	if uint32(j+-97) < 26 {
		goto bW
	}
	di = j
bX:
	dl = di
	goto bH
bF:
	dh = j + 32
	goto bG
bW:
	di = j + -32
	goto bX
bT:
	dk = 0
	goto bU
bV:
	*(*int64)(unsafe.Add(a, _consts[75])) = 195
	*(*float64)(unsafe.Add(a, _consts[76])) = aJ
	ag = aJ
	goto d
bP:
	if uint32((x+-65)&65535) < 26 {
		goto bY
	}
	dn = x
bZ:
	do = dn
	goto bS
bQ:
	dm = x + -32
	goto bR
bY:
	dn = x | 32
	goto bZ
aW:
	n = 2
	goto aX
aY:
	ds = 35384
	goto aZ
a1:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc+h)+4)))
	d = g9
	goto a2
a3:
	if 1535 < uint32(d) {
		goto b0
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+dr+d<<1))))
	if l2 != 0 {
		goto y
	}
	if d != 931 {
		goto y
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l))) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = h9
	dz = l + 32
	J = float64(0)
	dA = h + -1
	if dA < 0 {
		B = J
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	hP = *(*float64)(unsafe.Add(a, uint32(l)))
	be = base.I32_trunc_sat_f64_u(hP)
	bf = *(*int32)(unsafe.Add(a, uint32(as+be)))
	E = as + 34388
	dB = 2147483647
	if uint32(be) < uint32(dB) {
		goto b1
	}
	dC = dB
b2:
	at = as + dC
	R = dA
b3:
	au = R + -1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(at+R<<1)+4)))
	if R != 0 {
		goto b4
	}
	T = au
	z = S
j:
	av = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = av
	bg = av
	bh = av
	dE = av
b5:
	bi = bg + 1
	dF = int32(*(*int8)(unsafe.Add(a, uint32(E+bg))))
	bj = int32(int64(dF&127<<(uint(bh)%32)) | int64(dE))
	if dF < 0 {
		bg = bi
		bh = bh + 7
		dE = bj
		goto b5
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = bi
	if bj < 1 {
		goto z
	}
	dG = 0
	dH = bi
	dI = dG
	dJ = dG
b6:
	dK = 0
	bk = dH
	bl = dK
	dL = dK
b7:
	bm = bk + 1
	dM = int32(*(*int8)(unsafe.Add(a, uint32(E+bk))))
	dN = int32(int64(dM&127<<(uint(bl)%32)) | int64(dL))
	if dM < 0 {
		bk = bm
		bl = bl + 7
		dL = dN
		goto b7
	}
	dO = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = bm
	bn = bm
	bo = dO
	dP = dO
b8:
	bp = bn + 1
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(E+bn))))
	dR = int32(int64(dQ&127<<(uint(bo)%32)) | int64(dP))
	if dQ < 0 {
		bn = bp
		bo = bo + 7
		dP = dR
		goto b8
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = bp
	dS = dN + dJ
	if z < dS {
		goto z
	}
	dT = dR + dS
	if z <= dT {
		goto b9
	}
	dU = 1
	dV = dI + dU
	if dV != bj {
		dH = bp
		dI = dV
		dJ = dT + dU
		goto b6
	}
z:
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = aw
	F = as + 34028
	bq = aw
	br = aw
	dW = aw
ca:
	bs = bq + 1
	dX = int32(*(*int8)(unsafe.Add(a, uint32(F+bq))))
	bt = int32(int64(dX&127<<(uint(br)%32)) | int64(dW))
	if dX < 0 {
		bq = bs
		br = br + 7
		dW = bt
		goto ca
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = bs
	if bt < 1 {
		B = J
		goto b
	}
	dY = 0
	dZ = bs
	d0 = dY
	d1 = dY
cb:
	d2 = 0
	bu = dZ
	bv = d2
	d3 = d2
cc:
	bw = bu + 1
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(F+bu))))
	d5 = int32(int64(d4&127<<(uint(bv)%32)) | int64(d3))
	if d4 < 0 {
		bu = bw
		bv = bv + 7
		d3 = d5
		goto cc
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = bw
	bx = bw
	by = d6
	d7 = d6
cd:
	bz = bx + 1
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(F+bx))))
	d9 = int32(int64(d8&127<<(uint(by)%32)) | int64(d7))
	if d8 < 0 {
		bx = bz
		by = by + 7
		d7 = d9
		goto cd
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = bz
	ea = d5 + d1
	if z < ea {
		B = J
		goto b
	}
	eb = d9 + ea
	if z <= eb {
		goto ce
	}
	ec = 1
	ed = d0 + ec
	if ed != bt {
		dZ = bz
		d0 = ed
		d1 = eb + ec
		goto cb
	}
	B = J
b:
	*(*int64)(unsafe.Add(a, uint32(dz)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(dz))) = B
	hQ = *(*float64)(unsafe.Add(a, uint32(l)+32))
	if base.F64_ne(hQ, float64(0)) != 0 {
		eR = 962
		goto cf
	}
y:
	if bd != 0 {
		goto cg
	}
	bU = 1114112
ch:
	if 1535 < uint32(bU) {
		fa = d
		u = h
		G = bU
		goto A
	}
	eR = bd
cf:
	eS = 1
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k)+b<<(uint(eS)%32))+4)) = uint16(eR)
	eT = b + eS
	if eT < b {
		goto ci
	}
	eU = eT
cj:
	o = eU
	p = h
	q = k
	v = y
	goto a
a4:
	if uint32(d+-65) < 26 {
		goto ck
	}
	du = d
cl:
	dv = du
	goto a7
a5:
	dt = d + -32
	goto a6
ck:
	du = d | 32
	goto cl
a8:
	dy = 2147483647
	goto a9
cm:
	fA = c + base.I32_trunc_sat_f64_u(k) + b<<1
	hL = G&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(fA)+6)) = uint16(hL)
	hM = int32(uint32(G+67043328)>>10) + -10240
	*(*uint16)(unsafe.Add(a, uint32(fA)+4)) = uint16(hM)
	o = b + 2
	p = u
	q = k
	v = y
	goto a
B:
	fx = 1
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k)+b<<(uint(fx)%32))+4)) = uint16(fv)
	fy = b + fx
	if fy < b {
		goto cn
	}
	fz = fy
co:
	o = fz
	p = fw
	q = k
	v = y
	goto a
A:
	if G < 1114112 {
		goto cp
	}
	fb = r + (u ^ -1)
	fc = b + 3
	if y < fb+fc {
		goto cq
	}
	K = k
	ab = y
	fp = b << 1
cr:
	hJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	ca = hJ >> 2
	if ca < 1 {
		goto k
	}
	cb = bb + 4
	ac = bb + 8 + ca<<1
	fq = ca
cs:
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	if fa != hK {
		goto ct
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(ac+-4))))
	if fr == 0 {
		goto k
	}
	cc = c + base.I32_trunc_sat_f64_u(K) + fp + 4
	*(*uint16)(unsafe.Add(a, uint32(cc))) = uint16(fr)
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(ac+-2))))
	if fs != 0 {
		goto cu
	}
	o = 1 + b
	p = u
	q = K
	v = ab
	goto a
b0:
	bV = h + 1
	if bV < r {
		goto cv
	}
	e = d
	X = h
l:
	if e&-2048 != 55296 {
		goto cw
	}
	fv = e
	fw = X
	goto B
b1:
	dC = be
	goto b2
cx:
	B = J
	goto b
b4:
	if S&64512 != 56320 {
		T = au
		z = S
		goto j
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(at+au<<1)+4)))
	if dD&64512 != 55296 {
		T = au
		z = S
		goto j
	}
	T = R + -2
	z = S + dD<<10 + -56613888
	goto j
b9:
	if 0 <= T {
		R = T
		goto b3
	}
	goto cx
ce:
	ee = h + 1
	if bf <= ee {
		goto f
	}
	ax = ee
cy:
	ef = 1
	U = int32(*(*uint16)(unsafe.Add(a, uint32(at+ax<<(uint(ef)%32))+4)))
	V = ax + ef
	if V < bf {
		goto cz
	}
	W = V
	A = U
m:
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = ay
	bA = ay
	bB = ay
	eh = ay
cA:
	bC = bA + 1
	ei = int32(*(*int8)(unsafe.Add(a, uint32(E+bA))))
	bD = int32(int64(ei&127<<(uint(bB)%32)) | int64(eh))
	if ei < 0 {
		bA = bC
		bB = bB + 7
		eh = bD
		goto cA
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = bC
	if bD < 1 {
		goto C
	}
	ej = 0
	ek = bC
	el = ej
	em = ej
cB:
	en = 0
	bE = ek
	bF = en
	eo = en
cC:
	bG = bE + 1
	ep = int32(*(*int8)(unsafe.Add(a, uint32(E+bE))))
	eq = int32(int64(ep&127<<(uint(bF)%32)) | int64(eo))
	if ep < 0 {
		bE = bG
		bF = bF + 7
		eo = eq
		goto cC
	}
	er = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = bG
	bH = bG
	bI = er
	es = er
cD:
	bJ = bH + 1
	et = int32(*(*int8)(unsafe.Add(a, uint32(E+bH))))
	eu = int32(int64(et&127<<(uint(bI)%32)) | int64(es))
	if et < 0 {
		bH = bJ
		bI = bI + 7
		es = eu
		goto cD
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = bJ
	ev = eq + em
	if A < ev {
		goto C
	}
	ew = eu + ev
	if A <= ew {
		goto cE
	}
	ex = 1
	ey = el + ex
	if ey != bD {
		ek = bJ
		el = ey
		em = ew + ex
		goto cB
	}
C:
	az = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = az
	bK = az
	bL = az
	ez = az
cF:
	bM = bK + 1
	eA = int32(*(*int8)(unsafe.Add(a, uint32(F+bK))))
	bN = int32(int64(eA&127<<(uint(bL)%32)) | int64(ez))
	if eA < 0 {
		bK = bM
		bL = bL + 7
		ez = bN
		goto cF
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = bM
	if bN < 1 {
		goto f
	}
	eB = 0
	eC = bM
	eD = eB
	eE = eB
cG:
	eF = 0
	bO = eC
	eG = eF
	bP = eF
cH:
	bQ = bO + 1
	eH = int32(*(*int8)(unsafe.Add(a, uint32(F+bO))))
	eI = int32(int64(eH&127<<(uint(bP)%32)) | int64(eG))
	if eH < 0 {
		bO = bQ
		eG = eI
		bP = bP + 7
		goto cH
	}
	eJ = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = bQ
	bR = bQ
	bS = eJ
	eK = eJ
cI:
	bT = bR + 1
	eL = int32(*(*int8)(unsafe.Add(a, uint32(F+bR))))
	eM = int32(int64(eL&127<<(uint(bS)%32)) | int64(eK))
	if eL < 0 {
		bR = bT
		bS = bS + 7
		eK = eM
		goto cI
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = bT
	eN = eI + eE
	if A < eN {
		goto f
	}
	eO = eM + eN
	if A <= eO {
		B = J
		goto b
	}
	eP = 1
	eQ = eD + eP
	if eQ != bN {
		eC = bT
		eD = eQ
		eE = eO + eP
		goto cG
	}
f:
	B = float64(1)
	goto b
cz:
	if U&64512 != 55296 {
		W = V
		A = U
		goto m
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(at+V<<1)+4)))
	if eg&64512 != 56320 {
		W = V
		A = U
		goto m
	}
	W = ax + 2
	A = U<<10 + eg + -56613888
	goto m
cE:
	if W < bf {
		ax = W
		goto cy
	}
	goto f
cg:
	bU = bd
	goto ch
ci:
	eU = 2147483647
	goto cj
cv:
	if d&64512 != 55296 {
		e = d
		X = h
		goto l
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(bc+bV<<1)+4)))
	if eV&64512 != 56320 {
		e = d
		X = h
		goto l
	}
	e = d<<10 + eV + -56613888
	X = bV
	goto l
cw:
	ha = m.G0
	bW = ha - 16
	m.G0 = bW
	Fn1058(m, bW, n)
	a = m.M
	hb = base.B2i32(n == 2)
	if n == 2 {
		goto cJ
	}
	eW = 33777304
cK:
	hc = base.B2i32(n == 1)
	if n == 1 {
		goto cL
	}
	eX = eW
cM:
	if n != 0 {
		goto cN
	}
	eY = 33777256
cO:
	hR = *(*float64)(unsafe.Add(a, uint32(eY)))
	eZ = base.I32_trunc_sat_f64_u(hR)
	if n == 2 {
		goto cP
	}
	e0 = 33778152
cQ:
	if n == 1 {
		goto cR
	}
	e1 = e0
cS:
	if n != 0 {
		goto cT
	}
	e2 = 33778140
cU:
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = e3 + -1
	if e4 < 1 {
		goto cV
	}
	hd = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[1]))
	bX = hd
	bY = e4
cW:
	e6 = 1
	bZ = int32(uint32(bY+bX+e6) >> (uint(e6) % 32))
	b0 = *(*int32)(unsafe.Add(a, uint32(e5+eZ+bZ<<4)))
	he = base.B2i32(e < b0)
	if e < b0 {
		goto cX
	}
	aA = bZ
cY:
	if e < b0 {
		goto cZ
	}
	b1 = bY
c0:
	if aA < b1 {
		bX = aA
		bY = b1
		goto cW
	}
	e7 = aA << 4
	e8 = e5
c1:
	aB = e8 + eZ + e7
	e9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if e < e9 {
		Y = e
		goto g
	}
	b2 = e - e9
	fE = base.F64_convert_i32_s(b2)
	hh = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	fF = base.F64_convert_i32_s(b3)
	if b2 < 1 {
		goto D
	}
	if b3 < 1 {
		goto D
	}
	hi = base.I32_rem_u_s(b2, b3)
	fG = base.F64_convert_i32_u(hi)
c2:
	if base.F64_ne(fG, float64(0)) != 0 {
		Y = e
		goto g
	}
	if base.F64_ge(base.F64_div(fE, fF), base.F64_convert_i32_s(hh)) != 0 {
		Y = e
		goto g
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	Y = hj + e
g:
	m.G0 = bW + 16
	fa = e
	u = X
	G = Y
	goto A
cJ:
	eW = 33777288
	goto cK
cL:
	eX = 33777272
	goto cM
cN:
	eY = eX
	goto cO
cV:
	if e3 == 0 {
		Y = e
		goto g
	}
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[1]))
	e7 = hf
	e8 = hg
	goto c1
cP:
	e0 = 33778148
	goto cQ
cR:
	e1 = 33778144
	goto cS
cT:
	e2 = e1
	goto cU
cX:
	aA = bX
	goto cY
cZ:
	b1 = bZ + -1
	goto c0
D:
	hS = Fn2679(m, fE, fF)
	a = m.M
	fG = hS
	goto c2
cp:
	if 65536 <= G {
		goto cm
	}
	fv = G
	fw = u
	goto B
cq:
	fd = fb*3 + fc
	fe = fd << 1
	ff = fe + 6
	if uint32(ff) < 8193 {
		goto c3
	}
	fg = 67
	hk = m.G0
	H = hk - 32
	m.G0 = H
	Z = ff
E:
	hl = *(*int32)(unsafe.Add(a, _consts[7]))
	if hl != 0 {
		goto c4
	}
	Fn2536(m)
	a = m.M
	goto E
n:
	b9 = b << 1
	if b9 == 0 {
		goto c5
	}
	fo = 4
	base.MemoryCopy(m, c+aF+fo, c+base.I32_trunc_sat_f64_u(k)+fo, b9)
c5:
	K = base.F64_convert_i32_u(aF)
	ab = fd
	fp = b9
	goto cr
c3:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(fe+13)>>3))+uint32(_consts[64]))))
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(fj<<1)+uint32(_consts[3]))))
	b6 = fj * 12
	aD = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[4])))
	hv = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[5])))
	if uint32(hv) <= uint32(aD) {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[4]))) = aD + fk
	hw = *(*int32)(unsafe.Add(a, _consts[6]))
	hx = 67
	*(*uint8)(unsafe.Add(a, uint32(hw+int32(uint32(aD)>>4)))) = uint8(hx)
	aF = aD
	goto n
c7:
	aF = fi
	goto n
c8:
	hr = 0
	hs = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(H+16))) = hs
	*(*int32)(unsafe.Add(a, uint32(H))) = Z
	ie = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = int64(uint64(ie) >> 20)
	ht = *(*int32)(unsafe.Add(a, _consts[67]))
	hu = Fn2506(m, ht, 33561962, H)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = H + 32
	goto c7
c9:
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[4]))) = aC + fh
	hq = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(hq+int32(uint32(aC)>>4)))) = uint8(fg)
	fi = aC
	goto F
c4:
	hm = 0
	ia = *(*int64)(unsafe.Add(a, _consts[68]))
	ib = *(*int64)(unsafe.Add(a, _consts[69]))
	f6 = ia + ib
	cl = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	ic = *(*int64)(unsafe.Add(a, _consts[71]))
	if ic < 51 {
		cn = cl
		goto da
	}
	id = *(*int64)(unsafe.Add(a, _consts[72]))
	f7 = id << 1
	f8 = 134217728
	if f7 < f8 {
		goto db
	}
	cm = f8
dc:
	if cl < cm {
		goto dd
	}
	f9 = cl
de:
	cn = f9
da:
	ga = 134217728
	gb = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(gb) < uint64(ga) {
		goto df
	}
	aO = 0
dg:
	gc = 1048576
	if uint64(gc) < uint64(aO) {
		goto dh
	}
	gd = gc
di:
	if uint64(aO) < uint64(cn) {
		goto dj
	}
	ge = cn
dk:
	if f6 < ge {
		goto dl
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn2555(m, f6)
	a = m.M
dl:
	if uint32(Z) < 8193 {
		goto dm
	}
	hn = Fn2556(m, Z, fg)
	a = m.M
	fi = hn
	goto F
db:
	cm = f7
	goto dc
dd:
	f9 = cm
	goto de
df:
	aO = int64(uint64(ga-gb) >> 2)
	goto dg
dh:
	gd = aO
	goto di
dj:
	ge = gd
	goto dk
dm:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z+7)>>3))+uint32(_consts[64]))))
	ho = Fn2554(m, b4)
	a = m.M
	if ho == 0 {
		goto c8
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<1)+uint32(_consts[3]))))
	b5 = b4 * 12
	aC = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[4])))
	hp = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[5])))
	if uint32(hp) <= uint32(aC) {
		Z = fh
		goto E
	}
	goto c9
c6:
	fl = 67
	hy = m.G0
	I = hy - 32
	m.G0 = I
	aa = fk
G:
	hz = *(*int32)(unsafe.Add(a, _consts[7]))
	if hz != 0 {
		goto dn
	}
	Fn2536(m)
	a = m.M
	goto G
do:
	aF = fn
	goto n
dp:
	hF = 0
	hG = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(I+16))) = hG
	*(*int32)(unsafe.Add(a, uint32(I))) = aa
	ik = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = int64(uint64(ik) >> 20)
	hH = *(*int32)(unsafe.Add(a, _consts[67]))
	hI = Fn2506(m, hH, 33561962, I)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.G0 = I + 32
	goto do
dq:
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[4]))) = aE + fm
	hE = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(hE+int32(uint32(aE)>>4)))) = uint8(fl)
	fn = aE
	goto H
dn:
	hA = 0
	ig = *(*int64)(unsafe.Add(a, _consts[68]))
	ih = *(*int64)(unsafe.Add(a, _consts[69]))
	gf = ig + ih
	co = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	ii = *(*int64)(unsafe.Add(a, _consts[71]))
	if ii < 51 {
		cq = co
		goto dr
	}
	ij = *(*int64)(unsafe.Add(a, _consts[72]))
	gg = ij << 1
	gh = 134217728
	if gg < gh {
		goto ds
	}
	cp = gh
dt:
	if co < cp {
		goto du
	}
	gi = co
dv:
	cq = gi
dr:
	gj = 134217728
	gk = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(gk) < uint64(gj) {
		goto dw
	}
	aP = 0
dx:
	gl = 1048576
	if uint64(gl) < uint64(aP) {
		goto dy
	}
	gm = gl
dz:
	if uint64(aP) < uint64(cq) {
		goto dA
	}
	gn = cq
dB:
	if gf < gn {
		goto dC
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn2555(m, gf)
	a = m.M
dC:
	if uint32(aa) < 8193 {
		goto dD
	}
	hB = Fn2556(m, aa, fl)
	a = m.M
	fn = hB
	goto H
ds:
	cp = gg
	goto dt
du:
	gi = cp
	goto dv
dw:
	aP = int64(uint64(gj-gk) >> 2)
	goto dx
dy:
	gm = aP
	goto dz
dA:
	gn = gm
	goto dB
dD:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[64]))))
	hC = Fn2554(m, b7)
	a = m.M
	if hC == 0 {
		goto dp
	}
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(b7<<1)+uint32(_consts[3]))))
	b8 = b7 * 12
	aE = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[4])))
	hD = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[5])))
	if uint32(hD) <= uint32(aE) {
		aa = fm
		goto G
	}
	goto dq
k:
	o = 0 + b
	p = u
	q = K
	v = ab
	goto a
ct:
	fu = fq + -1
	if fu != 0 {
		cb = cb + 2
		ac = ac + 6
		fq = fu
		goto cs
	}
	goto k
cu:
	*(*uint16)(unsafe.Add(a, uint32(cc)+2)) = uint16(fs)
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if ft == 0 {
		o = 2 + b
		p = u
		q = K
		v = ab
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(cc)+4)) = uint16(ft)
	o = 3 + b
	p = u
	q = K
	v = ab
	goto a
cn:
	fz = 2147483647
	goto co
ba:
	cd = 2147483647
	goto bb
}
func Fn1181(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, d, R, h, o, t, e, u, S, T, v, w, U, V, p, x int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, y, ah, ai, i, aj int64
	var ak, z, al, am, an, ao, A, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, B, az, aA, q, C, D, aB, aC int64
	var aD, b, j, g, aE, aF, aG, E, aH, aI, aJ, F, aK, aL, aM, aN int32
	var aO, aP, l, c, aQ, aR, aS, G, aT, aU, aV, H, I, aW, aX, aY int32
	var aZ, a0 int32
	var a1, a2, n, r, J, K, L, s, N, O, a3, k, P, a4, a5, Q float64
	var a6 float64
	f = 0
	aD = m.G0
	b = aD - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = j + base.I32_trunc_sat_f64_u(a1)
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aE) < 2 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aF) < 2 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+aG)+8))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto p
	}
	r = base.F64_reinterpret_i64(d)
	o = 1
g:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = r
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if aH == 0 {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aI != 0 {
		goto r
	}
q:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
c:
	S = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	v = 4675455493815140352
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	Fn1302(m, b+384, b+240, b+224)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+384))
	p = *(*int64)(unsafe.Add(a, uint32(b)+392))
	x = p & 4294967295
	if x != 0 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(J) != 0 {
		goto h
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn1192(m, l0, b+16, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
d:
	m.G0 = b + 400
	return
s:
	Fn2532(m, 42, 46064)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2532(m, 42, 5720)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	s = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = base.I32_trunc_sat_f64_u(s)
	i = *(*int64)(unsafe.Add(a, uint32(b)+328))
	c = base.I32_wrap_i64(i)
	if c&-129 == 67 {
		goto e
	}
	if c < 6 {
		goto e
	}
	if base.B2i32(c == 7)&base.B2i32(l == 0) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = s
	if c == 7 {
		G = l
		goto k
	}
	if c != 33 {
		goto t
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	Fn1276(m, b+384, b+128)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(z+-1) {
		goto u
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+384))
	O = float64(0)
	k = base.F64_convert_i32_u(base.F64_gt(N, O) | base.F64_lt(N, O) ^ 1)
f:
	P = float64(0)
	if base.F64_gt(k, P)|base.F64_lt(k, P) != 1 {
		goto l
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
v:
	if i != 7 {
		goto w
	}
	if l == 0 {
		goto i
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = s
	if c == 7 {
		H = l
		goto m
	}
	if c != 33 {
		goto x
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn1162(m, b+352, b+80)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	q = aw
	Q = a4
y:
	if base.I32_wrap_i64(q) == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = Q
z:
	C = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1113(m, b+384, b+48, b+32)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_eq(a6, float64(0)) != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
A:
	Fn2532(m, 42, 45992)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2532(m, 42, 7248)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if d&4398046511104 == 0 {
		goto B
	}
	E = b + 384
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	n = a2
	h = R
C:
	if h == 0 {
		goto b
	}
	if h != 7 {
		r = n
		o = h
		goto g
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto b
	}
	r = n
	o = h
	goto g
B:
	n = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	h = int64(uint64(d)>>43) & 255
	goto C
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+aJ)))
	if e == 0 {
		u = 0
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		F = b + 384
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
a:
	return
h:
	if x != 6 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	Fn1720(m, b+304, b+208, b+192, b+176, b+160)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(y+-1) {
		goto D
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+304))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto j
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
D:
	if y == 0 {
		goto o
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aN = Fn2518(m, b+144)
	a = m.M
	if aN != 0 {
		goto j
	}
	goto o
e:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	if i == 0 {
		goto i
	}
	goto v
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
k:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(j+G)+4)))
	k = base.F64_convert_i32_u(aT & 1)
	goto f
t:
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	Fn1160(m, b+368, b+96)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = A
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	if base.I32_wrap_i64(A) != 7 {
		goto l
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	G = base.I32_trunc_sat_f64_u(a3)
	goto k
u:
	if base.B2i32(z == 0) != 0 {
		k = base.F64_convert_i32_u(int32(1))
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	aR = Fn2518(m, b+112)
	a = m.M
	k = base.F64_convert_i32_u(base.B2i32(aR == 0))
	goto f
n:
	Fn1443(m, b+256, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto z
m:
	I = j + H
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	aW = *(*int32)(unsafe.Add(a, uint32(I)+8))
	q = aA
	Q = base.F64_convert_i32_s(aW)
	goto y
x:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn1160(m, b+384, b+64)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	if base.I32_wrap_i64(B) != 7 {
		goto n
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	H = base.I32_trunc_sat_f64_u(a5)
	goto m
}
func Fn1200(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, e, B, C, D, E, F, l, n, G, H, I, J, o, K int32
	var L, N, p, q, O, h, P, Q int32
	var i, R, r, s, d, t, S, T, u, U, f, v, c, V float64
	var W, X, Y, Z, aa, ab, ac, j, w, ad, ae, af, ag, ah, ai, aj int64
	var k, ak, g, x, al, am, an, ao, y, ap, aq, ar, as, at, au, av int64
	var aw, z, ax, ay, az, aA, aB, aC, aD, aE int64
	A = m.G0
	b = A - 288
	m.G0 = b
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(W)
	switch e {
	case 0:
		goto j
	default:
	case 7:
		goto k
	}
d:
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Fn1196(m, b+272, b+192)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_eq(R, float64(0)) != 0 {
		goto l
	}
	d = float64(32160)
b:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	Fn1152(m, b+272, b+176, b+160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+272))
	j = *(*int64)(unsafe.Add(a, uint32(b)+280))
	l = base.I32_wrap_i64(j)
	if l|128 == 195 {
		goto m
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	n = base.I32_wrap_i64(w)
	if n == 7 {
		goto e
	}
	if n != 33 {
		goto n
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	Fn1162(m, b+256, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	S = *(*float64)(unsafe.Add(a, uint32(b)+256))
	k = ag
	u = S
o:
	if base.I32_wrap_i64(k) != 0 {
		g = k
		f = u
		goto p
	}
q:
	Fn1443(m, b+272, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	U = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = ak
	f = U
p:
	Fn1443(m, b+224, 7)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	x = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if g != 1 {
		goto r
	}
	h = base.B2i32(x == 1) & base.F64_eq(f, v)
f:
	if base.B2i32(l|base.I32_trunc_sat_f64_u(t) == 0)&h != 1 {
		c = d
		goto a
	}
	switch e + -4 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		c = d
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 24:
		goto z
	case 25:
		goto A
	case 26:
		goto B
	case 27:
		goto C
	case 28:
		goto D
	case 45:
		goto E
	case 46:
		goto F
	}
a:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4674674840559419392
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = c
g:
	at = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	Fn1198(m, b+208, b+64, b+48)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(b)+208))
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4664515353118769152
	if z&4294967167 == 67 {
		goto G
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn1013(m, b+272, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
G:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn1198(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 288
	return
k:
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4674558292326875136
	goto h
j:
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4674551695257108480
	goto h
c:
	return
l:
	if e != 6 {
		goto H
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(i))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[28]))))
	if E&7 == 1 {
		goto I
	}
	r = float64(32200)
J:
	d = r
	goto b
H:
	if 9 <= uint32(e+-40) {
		goto K
	}
	d = float64(32216)
	goto b
I:
	r = float64(32176)
	goto J
K:
	if e&-33 == 2 {
		d = float64(32232)
		goto b
	}
	s = float64(32144)
	switch e + -1 {
	case 0, 34:
		goto L
	case 1, 2, 3, 4, 5, 6, 7, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33:
		d = s
		goto b
	case 8:
		goto M
	case 9:
		goto N
	case 35:
		goto i
	default:
	}
	if e == 67 {
		goto i
	}
	if e != 195 {
		d = s
		goto b
	}
i:
	d = float64(32264)
	goto b
L:
	d = float64(32248)
	goto b
M:
	d = float64(32288)
	goto b
N:
	d = float64(32280)
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4674674840559419392
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	if j&4294967167 == 67 {
		goto g
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	Fn1013(m, b+272, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	goto g
e:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*float64)(unsafe.Add(a, uint32(b)+272))
	o = J + base.I32_trunc_sat_f64_u(T)
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	K = *(*int32)(unsafe.Add(a, uint32(o)+8))
	k = aj
	u = base.F64_convert_i32_s(K)
	goto o
n:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	Fn1160(m, b+272, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if I != 7 {
		goto q
	}
	goto e
r:
	p = base.I32_wrap_i64(x)
	q = base.I32_wrap_i64(g)
	if q&-129 != 67 {
		goto O
	}
	if p&-129 == 67 {
		al = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
		am = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
		an = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
		ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
		O = Fn2625(m, b+96, b+80)
		a = m.M
		h = base.B2i32(O != 0)
		goto f
	}
O:
	if q != p {
		c = d
		goto a
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(f) == base.I32_trunc_sat_f64_u(v))
	goto f
F:
	c = float64(32520)
	goto a
E:
	c = float64(32496)
	goto a
A:
	c = float64(32472)
	goto a
y:
	c = float64(32456)
	goto a
x:
	c = float64(32432)
	goto a
w:
	c = float64(32416)
	goto a
s:
	c = float64(32400)
	goto a
t:
	c = float64(32384)
	goto a
D:
	c = float64(32368)
	goto a
z:
	c = float64(32352)
	goto a
B:
	c = float64(32336)
	goto a
C:
	c = float64(32320)
	goto a
u:
	c = float64(32312)
	goto a
v:
	c = float64(32304)
	goto a
}
func Fn1276(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, W, k, z, d, A, X, Y, B, C, Z, aa, o, D, E int64
	var ab, ac, ad, F, ae, af, ag, ah, ai, aj, ak, al, am, p, an, ao int64
	var G, ap, aq, ar, H, as, at, au, av, l, aw, ax int64
	var ay, b, h, e, az, aA, aB, I, aC, aD, aE, J, aF, q, K, aG int32
	var aH, aI, aJ, aK, aL, aM, r, s, L, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV int32
	var aW, aX, t, N, u, aY, O, P, aZ, f, v, Q, w, R, S, x float64
	var a0, T, U, a1, g, y, V, n, i float64
	j = 0
	ay = m.G0
	b = ay - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = h + base.I32_trunc_sat_f64_u(aW)
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(az) < 2 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(aA) < 2 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(h+aB)+8))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
m:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aD != 0 {
		goto n
	}
o:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
c:
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	B = 4675426906512818176
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	Fn1302(m, b+304, b+208, b+192)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+304))
	o = *(*int64)(unsafe.Add(a, uint32(b)+312))
	D = o & 4294967295
	if D != 0 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto h
	}
	u = float64(0)
	q = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if q&-129 == 67 {
		i = u
		goto d
	}
	if q < 6 {
		i = u
		goto d
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aY) == 0) != 0 {
		i = u
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	K = base.I32_wrap_i64(E)
	if K == 7 {
		goto i
	}
	if K != 33 {
		goto p
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	Fn1276(m, b+304, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(F+-1) {
		goto q
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+304))
	P = float64(0)
	f = base.F64_convert_i32_u(base.F64_gt(O, P) | base.F64_lt(O, P) ^ 1)
e:
	v = float64(0)
	if base.F64_gt(f, v)|base.F64_lt(f, v) != 0 {
		goto r
	}
	Q = float64(1)
s:
	i = Q
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 320
	return
b:
	Fn2532(m, 42, 7248)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+aE)))
	if d != 0 {
		goto t
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	goto c
l:
	if c&4398046511104 == 0 {
		goto u
	}
	I = b + 304
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+304))
	k = W
	t = aX
v:
	if k == 0 {
		goto b
	}
	if k != 7 {
		goto w
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto b
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = t
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC == 0 {
		goto o
	}
	goto m
u:
	k = int64(uint64(c)>>43) & 255
	t = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto v
t:
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		J = b + 304
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
a:
	return
h:
	if D != 6 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	Fn1713(m, b+304, b+176, b+160, b+144)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+304))
	p = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = w
	if 1 < uint64(p+-1) {
		goto y
	}
	R = float64(0)
	r = base.F64_gt(w, R) | base.F64_lt(w, R)
j:
	S = base.F64_convert_i32_s(r)
	x = float64(0)
	s = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if s&-129 == 67 {
		n = x
		goto g
	}
	if s < 6 {
		n = x
		goto g
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.B2i32(s == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a0) == 0) != 0 {
		n = x
		goto g
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	L = base.I32_wrap_i64(G)
	if L == 7 {
		goto k
	}
	if L != 33 {
		goto z
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	Fn1276(m, b+304, b+112)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(H+-1) {
		goto A
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+304))
	U = float64(0)
	g = base.F64_convert_i32_u(base.F64_gt(T, U) | base.F64_lt(T, U) ^ 1)
f:
	y = float64(0)
	if base.F64_gt(g, y)|base.F64_lt(g, y) != 0 {
		goto B
	}
	V = float64(1)
C:
	n = V
g:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = n
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	aw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	aS = Fn2638(m, b+64, b+48)
	a = m.M
	switch aS {
	case 0, 2:
		goto D
	default:
		i = S
		goto d
	}
i:
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(aZ))+4)))
	f = base.F64_convert_i32_u(aK & 1)
	goto e
p:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	Fn1160(m, b+288, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aJ != 7 {
		f = float64(0)
		goto e
	}
	goto i
q:
	if base.B2i32(F == 0) != 0 {
		f = base.F64_convert_i32_u(int32(1))
		goto e
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	aH = Fn2518(m, b+16)
	a = m.M
	f = base.F64_convert_i32_u(base.B2i32(aH == 0))
	goto e
r:
	Q = v
	goto s
D:
	Fn2532(m, 42, 46808)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2532(m, 42, 46736)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if base.B2i32(p == 0) != 0 {
		r = 0
		goto j
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	aM = Fn2518(m, b+128)
	a = m.M
	r = aM
	goto j
k:
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(a1))+4)))
	g = base.F64_convert_i32_u(aR & 1)
	goto f
z:
	au = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn1160(m, b+288, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aQ != 7 {
		g = float64(0)
		goto f
	}
	goto k
A:
	if base.B2i32(H == 0) != 0 {
		g = base.F64_convert_i32_u(int32(1))
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	aO = Fn2518(m, b+96)
	a = m.M
	g = base.F64_convert_i32_u(base.B2i32(aO == 0))
	goto f
B:
	V = y
	goto C
}
func Fn1354(m *base.Module) int32 {
	b := m.M
	var aa, a, h, ab, i, j, k, f, d, ac, ad, ae, c, g, l, n int32
	var o, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, p int32
	var q, r, s, t, u, e, at, v, w, x, y, au, av, z, A, B int64
	var C, aw, ax, D, E, F, G, ay, az, H, I, J, K, aA, aB, L int64
	var N, O, P, aC, aD, Q, R, S, T, aE, aF, U, V, aG, aH, aI int64
	var aJ, W, X, aK, aL, aM, aN, Y, Z, aO, aP, aQ, aR int64
	_ = ao
	aa = m.G0
	a = aa - 832
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, _consts[80]))
	if h != 0 {
		p = h
		goto b
	}
	ab = *(*int32)(unsafe.Add(b, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[81])))
	j = 7
	k = int32(*(*uint16)(unsafe.Add(b, uint32(i<<1)+uint32(_consts[3]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[4])))
	ac = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[5])))
	if uint32(ac) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[4]))) = d + k
	ad = *(*int32)(unsafe.Add(b, _consts[6]))
	*(*uint8)(unsafe.Add(b, uint32(ad+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	g = ab + c
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 281474978283520
	l = c + 16
	n = 2147483647
	if uint32(l) < uint32(n) {
		goto e
	}
	o = n
f:
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(b, _consts[80])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = base.F64_convert_i32_u(c)
	q = 4676224052442955776
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = q
	r = 4678247153838063616
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = r
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = u
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = u
	at = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = e
	Fn1550(m, a+752, a+480, a+464, a+448, a+432, 3)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = 4675406015791890432
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = w
	x = 4678244954814808064
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = y
	au = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = av
	Fn1343(m, a+752, a+416, a+400, a+384, 10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = 4663626947723526144
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = A
	B = 4678243855303180288
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = C
	aw = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ax
	Fn1343(m, a+752, a+368, a+352, a+336, 10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = 4663635743816548352
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = E
	F = 4678246054326435840
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = G
	ay = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = az
	Fn1343(m, a+752, a+320, a+304, a+288, 10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = 4676225151954583552
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = I
	J = 4678241656279924736
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = K
	aA = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aB
	Fn1343(m, a+752, a+272, a+256, a+240, 10)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	L = 4676156982233661440
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = N
	O = 4678242755791552512
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = P
	aC = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aD
	Fn1343(m, a+752, a+224, a+208, a+192, 10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Q = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = R
	S = 4678248253349691392
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = T
	aE = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aF
	Fn1343(m, a+752, a+176, a+160, a+144, 10)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	U = 4678240556768296960
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = U
	V = 6
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = V
	aG = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aH
	aI = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aI
	aJ = *(*int64)(unsafe.Add(b, _consts[83]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aJ
	Fn1343(m, a+752, a+128, a+112, a+96, 10)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = 4625196817309499392
	an = *(*int32)(unsafe.Add(b, _consts[84]))
	if an != 0 {
		goto g
	}
	ao = Fn1353(m)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
g:
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = W
	X = 4678149297303191552
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = X
	aK = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = W
	Fn1343(m, a+752, a+80, a+64, a+48, 10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Y = 4674608869861752832
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = Y
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = Z
	*(*int64)(unsafe.Add(b, uint32(a))) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Z
	aO = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aP
	aQ = *(*int64)(unsafe.Add(b, _consts[78]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aQ
	aR = *(*int64)(unsafe.Add(b, _consts[79]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aR
	Fn1343(m, a+752, a+32, a+16, a, 2)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(b, _consts[80]))
	p = as
b:
	m.G0 = a + 832
	return p
c:
	ae = Fn2534(m, k, j)
	b = m.M
	c = ae
	goto d
e:
	o = l
	goto f
a:
	return 0
}
func Fn1392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, F, ax, ay, G, H, az, aA, aB, aC, aD, aE, I, d, J, aF int64
	var aG, K, e, L, aH, aI, N, aJ, aK, O, P, aL, aM, aN, aO, aP int64
	var aQ, Q, aR, aS, R, S, aT, aU, aV, aW, aX, aY int64
	var aZ, b, s, T, g, a0, U, V, t, i, a1, a2, a3, a4, j, a5 int32
	var W, k, X, a6, a7, u, Y, a8, a9, ba, Z, bb, bc, bd, be, aa int32
	var ab, ac, ad, v, w, l, ae, n, o, af, bf, ag, ah, x, p, bg int32
	var bh, bi, bj, f, ai, aj, q, ak, al, h, r, y, z, A, am, an int32
	var bk, bl, B, bm, bn, C, ao, bo, bp, bq, D, ap, br, bs int32
	var bt, aq, ar, bu, bv, c, as, at, au, bw, bx, av, aw, by, bz float64
	E = 0
	aZ = m.G0
	b = aZ - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	bt = *(*float64)(unsafe.Add(a, uint32(l3)))
	T = base.I32_trunc_sat_f64_u(bt)
	g = s + T
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	switch a0 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(T)
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(Q+-1) {
		goto p
	}
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto e
	}
a:
	m.G0 = b + 288
	return
q:
	Fn2532(m, 45, 5960)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a9 != 0 {
		goto r
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
c:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bb != 1 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bd != 0 {
		goto t
	}
s:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
d:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	as = float64(0)
	if base.F64_gt(c, as) == 0 {
		goto f
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto f
	}
	if base.F64_eq(c, base.F64_trunc(c)) != 0 {
		ab = 0
		goto u
	}
f:
	ab = base.F64_ne(base.F64_sub(c, base.F64_trunc(c)), float64(0))
u:
	if base.F64_lt(c, as)|base.F64_gt(c, float64(4.294967295e+09))|ab == 1 {
		goto q
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	v = base.I32_trunc_sat_f64_s(c)
v:
	w = 0
	if w < v {
		goto w
	}
	l = w
x:
	ae = 4
	if ae < l {
		goto y
	}
	n = ae
z:
	if 16777217 <= l {
		goto A
	}
	o = n << 3
	af = o + 16
	if uint32(af) < 8193 {
		goto B
	}
	bf = Fn2534(m, af, 72)
	a = m.M
	f = bf
h:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	q = aj + f
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	ak = f + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	if o == ai {
		goto C
	}
	base.MemoryFill(m, aj+ak, int32(0), o)
C:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto i
	}
	h = base.I32_trunc_sat_f64_u(c)
D:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	y = r + f
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(z) <= uint32(h) {
		B = r
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(A) <= uint32(h) {
		B = r
		goto j
	}
	if uint32(z) < uint32(A) {
		goto E
	}
	am = A
F:
	an = (am - h) << 3
	if an == 0 {
		goto G
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	base.MemoryFill(m, r+bk+h<<3, int32(0), an)
G:
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	B = bl
j:
	*(*int32)(unsafe.Add(a, uint32(B+f))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(N+-1) {
		goto H
	}
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto k
	}
	goto a
m:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[3]))))
	t = U * 12
	i = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if uint32(a1) <= uint32(i) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4]))) = i + V
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	a3 = 72
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(i)>>4)))) = uint8(a3)
	j = i
J:
	a5 = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	k = W + j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	X = j + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	base.MemoryFill(m, W+X, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(F+-1) {
		goto K
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l1)))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto l
	}
	goto a
I:
	a4 = Fn2534(m, V, 72)
	a = m.M
	j = a4
	goto J
l:
	bu = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bu) == 57552 {
		goto a
	}
	G = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	Fn1170(m, b+272, b+128, b+112, 132808088)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if u&-129 == 67 {
		goto a
	}
	if u < 6 {
		goto a
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+272))
	Y = 0
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bv) != Y) == Y {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	Fn1179(m, b+240, b+96, b+80)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	goto a
K:
	if F == 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	a6 = Fn2518(m, b+144)
	a = m.M
	if a6 == 0 {
		goto a
	}
	goto l
b:
	return
r:
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(s+ba)))
	if d == 0 {
		J = 0
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		Z = b + 272
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
t:
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(s+be)))
	if e == 0 {
		L = 0
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		aa = b + 272
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto L
	}
	ac = 2147483647
M:
	if base.F64_ne(c, c) != 0 {
		goto N
	}
	ad = ac
O:
	v = ad
	goto v
L:
	ac = -2147483648
	goto M
N:
	ad = 0
	goto O
w:
	l = v
	goto x
y:
	n = l
	goto z
A:
	Fn2602(m, base.I64_extend_i32_u(n))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+23)>>3))+uint32(_consts[64]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[3]))))
	x = ag * 12
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if !(uint32(bg) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))) = p + ah
		bh = *(*int32)(unsafe.Add(a, _consts[6]))
		bi = 72
		*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(p)>>4)))) = uint8(bi)
		f = p
		goto h
	}
	bj = Fn2534(m, ah, 72)
	a = m.M
	f = bj
	goto h
i:
	if base.F64_gt(c, float64(0)) != 0 {
		goto P
	}
	al = 0
Q:
	h = al
	goto D
P:
	al = -1
	goto Q
E:
	am = z
	goto F
k:
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bw) == 57552 {
		goto a
	}
	O = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Fn1170(m, b+272, b+208, b+192, 132808088)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if C&-129 == 67 {
		goto a
	}
	if C < 6 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+272))
	ao = 0
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bx) != ao) == ao {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	Fn1179(m, b+240, b+176, b+160)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	goto a
H:
	if N == 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	bm = Fn2518(m, b+224)
	a = m.M
	if bm == 0 {
		goto a
	}
	goto k
e:
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(by) == 57552 {
		goto a
	}
	R = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn1170(m, b+272, b+48, b+32, 132808088)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if D&-129 == 67 {
		goto a
	}
	if D < 6 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+272))
	ap = 0
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bz) != ap) == ap {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	Fn1179(m, b+240, b+16, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	goto a
p:
	if Q == 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	bp = Fn2518(m, b+64)
	a = m.M
	if bp == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1523(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, q, e, r, U, V, s, f, t, u, v, W, X, g, w, n int64
	var Y, Z, aa, x, y, z, ab, ac, ad, ae, h, A, B, C, af, ag int64
	var ah, ai, aj, ak, al, am, i, D, E, F, G, o, an, ao, ap, aq int64
	var H, ar, as, at, au int64
	var av, b, j, I, d, k, aw, ax, J, ay, l, K, az, aA, L, p int32
	var aB, aC, aD, aE, N, aF, aG, aH, aI, O, aJ, aK, aL, aM, P, aN int32
	var aO, aP, Q, R, aQ, S, T float64
	c = 0
	av = m.G0
	b = av - 352
	m.G0 = b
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
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = base.I32_trunc_sat_f64_u(aO)
	d = j + I
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(k) < 3 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2 < uint32(aw) {
		goto o
	}
n:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	l = k
a:
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 72
	aP = *(*float64)(unsafe.Add(a, uint32(b)+320))
	K = base.I32_trunc_sat_f64_u(aP)
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(K)
	if uint32(l) < 4 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 3 < uint32(az) {
		goto q
	}
p:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
b:
	u = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	p = j + K
c:
	W = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Fn1119(m, b+288, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(aC) < 3 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(aD) <= 2 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+aE)+16))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
e:
	n = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	if 1 < uint64(n+-1) {
		goto s
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+320))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto k
	}
l:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(aG) < 5 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aH) <= 4 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+aI)+32))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
g:
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn1499(m, b+256, b+112, b+96, b+80, b+64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto j
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(aK) < 5 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aL) <= 4 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int64)(unsafe.Add(a, uint32(j+aM)+32))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
i:
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	G = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn2635(m, b+240, b+48, b+32)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+320))
	Fn2609(m, base.I32_trunc_sat_f64_u(aQ), 4, b+16)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	H = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if uint64(o) < uint64(H+-1) {
		goto v
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+256))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto c
	}
m:
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
w:
	m.G0 = b + 352
	return
o:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+ax)+16))
	if e == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
		l = k
		goto a
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
		l = k
		goto a
	}
	if e&4398046511104 != 0 {
		J = b + 208
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		ay = *(*int32)(unsafe.Add(a, uint32(d)))
		l = ay
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	l = k
	goto a
q:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+aA)+24))
	if f == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
		goto b
	}
	if f&4398046511104 != 0 {
		L = b + 208
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
j:
	return
d:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	goto e
r:
	if g&4398046511104 != 0 {
		N = b + 208
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
k:
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn2609(m, I, 0, b+128)
	a = m.M
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto w
s:
	if n == 0 {
		goto l
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	aF = Fn2518(m, b+144)
	a = m.M
	if aF == 0 {
		goto l
	}
	goto k
f:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	goto g
t:
	if h&4398046511104 != 0 {
		O = b + 208
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
h:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	goto i
u:
	if i&4398046511104 != 0 {
		P = b + 208
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
v:
	if H == 0 {
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	aN = Fn2518(m, b)
	a = m.M
	if aN == 0 {
		goto c
	}
	goto m
	goto m
}
func Fn1524(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, p, e, q, V, W, r, X, s, f, t, n, Y, Z, aa, u int64
	var v, w, ab, ac, x, g, y, z, A, B, h, C, D, E, ad, ae int64
	var af, ag, ah, ai, aj, ak, F, i, G, H, I, J, K, al, am, an int64
	var ao int64
	var ap, b, j, L, c, aq, ar, as, N, O, at, o, au, av, aw, P int32
	var ax, k, ay, az, Q, aA, l, aB, aC, R, aD, aE, aF, aG, S int32
	var aH, aI, T, U, aJ float64
	d = 0
	ap = m.G0
	b = ap - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = base.I32_trunc_sat_f64_u(aH)
	c = j + L
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aq) < 3 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(ar) {
		goto j
	}
i:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
a:
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	aI = *(*float64)(unsafe.Add(a, uint32(b)+288))
	O = base.I32_trunc_sat_f64_u(aI)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(O)
	W = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Fn1119(m, b+272, b+144)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto f
	}
	o = j + O
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(au) < 3 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 2 < uint32(av) {
		goto l
	}
k:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
b:
	n = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	if 1 < uint64(n+-1) {
		goto m
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+288))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto g
	}
h:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(k) < 4 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 3 < uint32(ay) {
		goto o
	}
n:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	l = k
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	if uint32(l) < 5 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 4 < uint32(aB) {
		goto q
	}
p:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn1499(m, b+240, b+96, b+80, b+64, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto f
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aE) < 5 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 4 < uint32(aF) {
		goto s
	}
r:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
e:
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	J = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	Fn2635(m, b+224, b+32, b+16)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+288))
	Fn2609(m, base.I32_trunc_sat_f64_u(aJ), 4, b)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
t:
	m.G0 = b + 320
	return
j:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+as)+16))
	if e == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
		goto a
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
		goto a
	}
	if e&4398046511104 != 0 {
		N = b + 192
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto a
f:
	return
l:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+aw)+16))
	if f == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
		goto b
	}
	if f&4398046511104 != 0 {
		P = b + 192
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
g:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	v = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	Fn2609(m, L, 0, b+112)
	a = m.M
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto t
m:
	if n == 0 {
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ax = Fn2518(m, b+128)
	a = m.M
	if ax == 0 {
		goto h
	}
	goto g
o:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+az)+24))
	if g == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
		l = k
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
		l = k
		goto c
	}
	if g&4398046511104 != 0 {
		Q = b + 192
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		aA = *(*int32)(unsafe.Add(a, uint32(c)))
		l = aA
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	l = k
	goto c
q:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+aC)+32))
	if h == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		R = b + 192
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
s:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int64)(unsafe.Add(a, uint32(j+aG)+32))
	if i == 0 {
		G = 0
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
		goto e
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
		goto e
	}
	if i&4398046511104 != 0 {
		S = b + 192
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
}
